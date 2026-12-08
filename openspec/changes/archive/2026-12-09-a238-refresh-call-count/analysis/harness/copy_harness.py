#!/usr/bin/env python3
"""a238 사본 하네스 — 실제 worktree 는 건드리지 않고 git 밖 사본에만 변이를 넣어 두 시험을 돌림.

사용: python3 copy_harness.py <variant> <target-dir> [count]
  variant: none | extra-before-count | extra-after-count | wrong-topic
    none               — 무변이 대조군(사본 그대로)
    extra-before-count — (가) work 가 계수(Refreshes++) 앞에서 Refresh 를 한 번 더 부름
    extra-after-count  — (나) work 가 계수 뒤(잠금을 푼 뒤)에 Refresh 를 한 번 더 부름
    wrong-topic        — (다) work 가 Refresh 에 늘 TopicHoldings 를 넘김
  target-dir 는 ROOT 아래의 비었거나 없는 디렉터리여야 함. count 기본 50.

원본 worktree 는 이 파일 위치에서 `git rev-parse --show-toplevel` 로 유도함 — archive 로 옮겨도 깨지지 않음.
go test 는 메모리 상한 cgroup 안에서만 돎(systemd-run --user --scope … MemoryMax=6G · MemorySwapMax=0 ·
OOMPolicy=continue — docs/WORKFLOW.md). 상한에 걸린 실행(PASS · FAIL 줄 없이 rc != 0)은 KILLED 로 따로 셈.
하네스가 지우는 것은 자기가 만든 target-dir 하나뿐(정확한 경로, glob 없음).
"""
import hashlib
import os
import pathlib
import re
import shutil
import subprocess
import sys

ROOT = pathlib.Path("/tmp/claude-1000/a238-red")
GOCACHE = "/tmp/claude-1000/a238-gocache"
OLD_TEST = "internal/filldetect/a237_live_sse_exact_count_test.go"
NEW_TEST = "internal/filldetect/a238_refresh_call_count_test.go"
PROD = "internal/filldetect/hints.go"
OLD = "TestListenObservesExactlyTheFramesOfALiveSSEStream"
NEW = "TestLiveSSEStreamCallsRefreshExactlyOncePerActionableTopic"
CAP = ["systemd-run", "--user", "--scope", "--quiet", "-p", "MemoryMax=6G", "-p", "MemorySwapMax=0",
       "-p", "OOMPolicy=continue"]

CALL = "\t\terr := h.Refresh(ctx, topic)\n"
AFTER = "\t\th.mu.Unlock()\n\n\t\tif err != nil && h.Logf != nil {\n"
VARIANTS = {
    "none": None,
    "extra-before-count": (CALL, "\t\t_ = h.Refresh(ctx, topic)\n" + CALL),
    "extra-after-count": (AFTER, "\t\th.mu.Unlock()\n\t\t_ = h.Refresh(ctx, topic)\n\n\t\tif err != nil && h.Logf != nil {\n"),
    "wrong-topic": (CALL, "\t\terr := h.Refresh(ctx, TopicHoldings)\n"),
}


def sub(path: pathlib.Path, old: str, new: str) -> None:
    # 앵커가 정확히 한 번 있어야 변이가 의도한 자리에 앉음 — 아니면 멈춤
    s = path.read_text()
    n = s.count(old)
    if n != 1:
        raise SystemExit(f"ABORT: {path}: anchor count {n} != 1: {old!r}")
    path.write_text(s.replace(old, new))


def not_in_git(path: pathlib.Path) -> None:
    # fail-closed: git 이 「저장소 아님」 이라고 말한 경우만 통과(rc 0 · git 실패 · 다른 오류는 모두 멈춤)
    probe = subprocess.run(["git", "-C", str(path), "rev-parse", "--show-toplevel"],
                           capture_output=True, text=True)
    if probe.returncode == 0 or "not a git repository" not in probe.stderr:
        raise SystemExit(f"ABORT: {path} may be inside a git repo: rc={probe.returncode} "
                         f"out={probe.stdout.strip()!r} err={probe.stderr.strip()!r}")


def kind(msg: str) -> str:
    # 실패 문구 분류 — 시한 초과와 수 · 토픽 문구를 가름
    if "timed out" in msg:
        return "timeout"
    if "refresh calls =" in msg:
        return "count"
    if "refresh topics =" in msg:
        return "topic"
    return "other"


def main() -> None:
    if len(sys.argv) not in (3, 4):
        raise SystemExit(__doc__)
    variant = sys.argv[1]
    target = pathlib.Path(sys.argv[2]).resolve()
    count = int(sys.argv[3]) if len(sys.argv) == 4 else 50
    if variant not in VARIANTS:
        raise SystemExit(f"ABORT: unknown variant {variant}")
    here = pathlib.Path(__file__).resolve().parent
    src = pathlib.Path(subprocess.run(["git", "-C", str(here), "rev-parse", "--show-toplevel"],
                                      capture_output=True, text=True, check=True).stdout.strip())
    # 사본 자리 검사: 정해진 뿌리 아래만, 비어 있지 않은 기존 디렉터리는 거절, 뿌리가 git 밖임을 mkdir 전에 단언
    if ROOT.resolve() not in target.parents:
        raise SystemExit(f"ABORT: target {target} is not under {ROOT}")
    if target.exists() and (not target.is_dir() or any(target.iterdir())):
        raise SystemExit(f"ABORT: target {target} exists and is not an empty directory")
    ROOT.mkdir(parents=True, exist_ok=True)
    not_in_git(ROOT)
    target.mkdir(parents=True, exist_ok=True)
    not_in_git(target)
    try:
        run(src, target, variant, count)
    finally:
        # 중단(앵커 불일치 · 복사 실패 등)에도 자기가 만든 사본 하나만 지움 — 정확한 경로, glob 없음
        shutil.rmtree(target, ignore_errors=True)
        print("copy removed:", not target.exists())


def run(src: pathlib.Path, target: pathlib.Path, variant: str, count: int) -> None:
    for name in ("go.mod", "go.sum"):
        shutil.copy2(src / name, target / name)
    shutil.copytree(src / "internal", target / "internal", symlinks=True)

    head = subprocess.run(["git", "-C", str(src), "rev-parse", "HEAD"],
                          capture_output=True, text=True, check=True).stdout.strip()
    src_sha = {rel: hashlib.sha256((src / rel).read_bytes()).hexdigest() for rel in (OLD_TEST, NEW_TEST, PROD)}
    print(f"source={src} source-HEAD={head}")
    for rel, digest in src_sha.items():
        print(f"source {rel} sha256={digest}")
    print(f"copy={target} variant={variant} count={count}")

    if VARIANTS[variant]:
        sub(target / PROD, *VARIANTS[variant])
    print("--- copy diff vs source (variant)")
    sys.stdout.flush()
    for rel in (OLD_TEST, NEW_TEST, PROD):
        subprocess.run(["diff", "-u", str(src / rel), str(target / rel)])

    args = ["go", "test", "./internal/filldetect/", "-run", f"^({OLD}|{NEW})$", f"-count={count}", "-v"]
    print("--- " + " ".join(CAP + args))
    sys.stdout.flush()
    env = dict(os.environ, GOCACHE=GOCACHE, GOFLAGS="-trimpath")
    p = subprocess.run(CAP + args, cwd=target, env=env, capture_output=True, text=True)
    out = p.stdout + p.stderr
    complete = True
    for name in (OLD, NEW):
        ok = out.count(f"--- PASS: {name} ")
        bad = out.count(f"--- FAIL: {name} ")
        print(f"[{variant}] {name}: PASS {ok} FAIL {bad} /{count}")
        complete = complete and ok + bad == count
    if not complete:
        # 일부 반복만 끝난 실행(상한 kill · panic)은 CAUGHT 로 세지 않음
        print(f"[{variant}] INCOMPLETE (KILLED_OR_PANIC) rc={p.returncode}")
    msgs = [l.strip().split(": ", 1)[-1] for l in out.splitlines() if "_test.go:" in l]
    kinds = {}
    for m in msgs:
        kinds[kind(m)] = kinds.get(kind(m), 0) + 1
    print(f"[{variant}] failure-message kinds: {kinds}")
    for m in sorted(set(re.sub(r"\s+", " ", m) for m in msgs)):
        print(f"      {m}")
    built = ("--- PASS:" in out) or ("--- FAIL:" in out)
    if not built:
        print(f"[{variant}] KILLED_OR_BUILD_FAIL rc={p.returncode}")
        print(out[-3000:])
    print(f"go test rc={p.returncode}")

    # 원본이 그대로인지 확인 — 하네스는 원본을 읽기만 함
    after = {rel: hashlib.sha256((src / rel).read_bytes()).hexdigest() for rel in src_sha}
    print("source sha unchanged:", after == src_sha)


if __name__ == "__main__":
    main()
