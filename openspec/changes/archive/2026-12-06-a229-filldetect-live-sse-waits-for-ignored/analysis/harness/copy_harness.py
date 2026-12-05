#!/usr/bin/env python3
"""a229 사본 하네스 — 실제 worktree 는 건드리지 않고 git 밖 사본에만 변이를 넣어 시험을 돌림.

사용: python3 copy_harness.py <source-worktree> <variant> <target-dir>
  variant: none | delay | falsify
    none    — 무변이 대조군(사본 그대로)
    delay   — 서버가 넷째(web-push) 프레임을 쓰기 전 50 ms 지연: 부하 속 청취 고루틴 지연의 결정적 재현
    falsify — web-push 프레임을 행동 프레임(pending-order-refresh)으로 바꿈: 분류 회귀의 반증
  target-dir 는 /tmp/claude-1000/a229-red/ 아래의 비었거나 없는 디렉터리여야 함.

실행: go test ./internal/filldetect/ -run TestListenConsumesALiveSSEStream -count=5
(GOCACHE=/tmp/claude-1000/a229-gocache, GOFLAGS=-trimpath — 사본 경로마다 build 캐시가 자라는 것 방지)
사본은 지우지 않음 — 하네스가 지우는 것은 아무것도 없음.
"""
import hashlib
import os
import pathlib
import shutil
import subprocess
import sys

ROOT = pathlib.Path("/tmp/claude-1000/a229-red")
GOCACHE = "/tmp/claude-1000/a229-gocache"
TEST = "internal/filldetect/hints_test.go"
WEB_PUSH = '`{"type":"web-push","msg":{"title":"주문 성공"}}`'
WRITE = '\t\t\tfmt.Fprintf(w, "id: %d\\ndata: %s\\n\\n", len(frame), frame)\n'


def sub(path: pathlib.Path, old: str, new: str) -> None:
    # 앵커가 정확히 한 번 있어야 변이가 의도한 자리에 앉음 — 아니면 멈춤
    s = path.read_text()
    n = s.count(old)
    if n != 1:
        raise SystemExit(f"ABORT: {path}: anchor count {n} != 1: {old!r}")
    path.write_text(s.replace(old, new))


def main() -> None:
    if len(sys.argv) != 4:
        raise SystemExit(__doc__)
    src = pathlib.Path(sys.argv[1]).resolve(strict=True)
    variant = sys.argv[2]
    target = pathlib.Path(sys.argv[3]).resolve()
    if variant not in ("none", "delay", "falsify"):
        raise SystemExit(f"ABORT: unknown variant {variant}")
    # 사본 자리 검사: 정해진 뿌리 아래만, 비어 있지 않은 기존 디렉터리는 거절
    if ROOT.resolve() not in target.parents:
        raise SystemExit(f"ABORT: target {target} is not under {ROOT}")
    if target.exists() and (not target.is_dir() or any(target.iterdir())):
        raise SystemExit(f"ABORT: target {target} exists and is not an empty directory")
    target.mkdir(parents=True, exist_ok=True)
    # 사본이 어떤 git 저장소 안에도 있지 않음을 단언 — 실제 저장소로 떨어지는 사고 방지
    probe = subprocess.run(["git", "-C", str(target), "rev-parse", "--show-toplevel"],
                           capture_output=True, text=True)
    if probe.returncode == 0:
        raise SystemExit(f"ABORT: target is inside git repo {probe.stdout.strip()}")

    for name in ("go.mod", "go.sum"):
        shutil.copy2(src / name, target / name)
    shutil.copytree(src / "internal", target / "internal", symlinks=True)

    test = target / TEST
    head = subprocess.run(["git", "-C", str(src), "rev-parse", "HEAD"],
                          capture_output=True, text=True, check=True).stdout.strip()
    print(f"source={src} source-HEAD={head}")
    print(f"source {TEST} sha256={hashlib.sha256((src / TEST).read_bytes()).hexdigest()}")
    print(f"copy={target} variant={variant}")

    if variant == "delay":
        sub(test, WRITE, f"\t\t\tif frame == {WEB_PUSH} {{\n"
                         "\t\t\t\ttime.Sleep(50 * time.Millisecond)\n\t\t\t}\n" + WRITE)
    elif variant == "falsify":
        sub(test, WEB_PUSH, WEB_PUSH.replace("web-push", "pending-order-refresh"))

    print("--- copy diff vs source (variant)")
    sys.stdout.flush()
    subprocess.run(["diff", "-u", str(src / TEST), str(test)])
    # 대기 줄을 그대로 보여 줌 — 어느 판의 시험이 돌았는지 출력에 남김
    for i, line in enumerate(test.read_text().splitlines(), 1):
        if "the three actionable frames" in line or "Events >= 4" in line:
            print(f"copy {TEST}:{i}: {line.strip()}")
    args = ["go", "test", "./internal/filldetect/", "-run", "TestListenConsumesALiveSSEStream", "-count=5"]
    print("--- " + " ".join(args))
    sys.stdout.flush()
    env = dict(os.environ, GOCACHE=GOCACHE, GOFLAGS="-trimpath")
    rc = subprocess.run(args, cwd=target, env=env).returncode
    print(f"go test rc={rc}")


if __name__ == "__main__":
    main()
