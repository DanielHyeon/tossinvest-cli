#!/usr/bin/env python3
"""a237 사본 하네스 — 실제 worktree 는 건드리지 않고 git 밖 사본에만 변이를 넣어 시험을 돌림.

사용: python3 copy_harness.py <variant> <target-dir>
  variant: none | dup-frame | observe-double
    none           — 무변이 대조군(사본 그대로)
    dup-frame      — 서버가 행동 프레임(pending-order-refresh)을 web-push 뒤에 한 번 더 보냄(옛 · 새 시험 서버 둘 다).
                     맨 뒤에 둔 이유: 옛 시험의 대기(Events >= 4)가 web-push 관측 뒤에 풀려 옛 시험이 결정적으로 통과함 —
                     「중복 프레임이 단언 뒤에 도착」하는 가장 불리한 타이밍임.
    observe-double — 생산 Observe 가 share-holdings 프레임 하나를 Events 에 두 번 셈(사본의 hints.go 만).
  target-dir 는 ROOT 아래의 비었거나 없는 디렉터리여야 함.

원본 worktree 는 이 파일 위치에서 `git rev-parse --show-toplevel` 로 유도함 — archive 로 옮겨도 깨지지 않음.
실행: go test ./internal/filldetect/ -run '<옛 시험>|<새 시험>' -count=10 -v
(GOCACHE=ROOT 옆 전용 캐시, GOFLAGS=-trimpath — 사본 경로마다 build 캐시가 자라는 것 방지)
사본은 지우지 않음 — 하네스가 지우는 것은 아무것도 없음.
"""
import hashlib
import os
import pathlib
import shutil
import subprocess
import sys

ROOT = pathlib.Path("/tmp/claude-1000/a237-red")
GOCACHE = "/tmp/claude-1000/a237-gocache"
OLD_TEST = "internal/filldetect/hints_test.go"
NEW_TEST = "internal/filldetect/a237_live_sse_exact_count_test.go"
PROD = "internal/filldetect/hints.go"
TESTS = "^(TestListenConsumesALiveSSEStream|TestListenObservesExactlyTheFramesOfALiveSSEStream)$"
WEB_PUSH = '`{"type":"web-push","msg":{"title":"주문 성공"}}`,\n'
PENDING = '`{"type":"pending-order-refresh","key":"1"}`,\n'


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


def main() -> None:
    if len(sys.argv) != 3:
        raise SystemExit(__doc__)
    variant = sys.argv[1]
    target = pathlib.Path(sys.argv[2]).resolve()
    if variant not in ("none", "dup-frame", "observe-double"):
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

    for name in ("go.mod", "go.sum"):
        shutil.copy2(src / name, target / name)
    shutil.copytree(src / "internal", target / "internal", symlinks=True)

    head = subprocess.run(["git", "-C", str(src), "rev-parse", "HEAD"],
                          capture_output=True, text=True, check=True).stdout.strip()
    print(f"source={src} source-HEAD={head}")
    for rel in (OLD_TEST, NEW_TEST, PROD):
        print(f"source {rel} sha256={hashlib.sha256((src / rel).read_bytes()).hexdigest()}")
    print(f"copy={target} variant={variant}")

    if variant == "dup-frame":
        sub(target / OLD_TEST, "\t\t\t" + WEB_PUSH, "\t\t\t" + WEB_PUSH + "\t\t\t" + PENDING)
        sub(target / NEW_TEST, "\t" + WEB_PUSH, "\t" + WEB_PUSH + "\t" + PENDING)
    elif variant == "observe-double":
        sub(target / PROD, "\th.stats.Events++\n",
            "\th.stats.Events++\n\tif topic == TopicHoldings {\n\t\th.stats.Events++\n\t}\n")

    print("--- copy diff vs source (variant)")
    sys.stdout.flush()
    for rel in (OLD_TEST, NEW_TEST, PROD):
        subprocess.run(["diff", "-u", str(src / rel), str(target / rel)])
    args = ["go", "test", "./internal/filldetect/", "-run", TESTS, "-count=10", "-v"]
    print("--- " + " ".join(args))
    sys.stdout.flush()
    env = dict(os.environ, GOCACHE=GOCACHE, GOFLAGS="-trimpath")
    rc = subprocess.run(args, cwd=target, env=env).returncode
    print(f"go test rc={rc}")


if __name__ == "__main__":
    main()
