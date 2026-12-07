#!/usr/bin/env python3
"""`make sdd-test` 의 Python 시험 실행기(a236).

손으로 나열한 시험 폴더 목록은 새 도구 폴더가 생겨도 갱신되지 않아 조용히 빠졌음
(2026-12-08 실측: 13곳 중 7곳 누락). 그래서 git 이 추적하는 `test_*.py` 의 폴더를 직접 모아
폴더마다 예전 손 목록과 같은 `unittest discover` 명령을 돎.

사용: `python3 tools/sdd/run_python_suites.py [저장소 경로]` — 경로 생략 시 이 파일이 든 저장소.
"""

from __future__ import annotations

import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
# 증거 재현용 하네스 시험은 착지 커밋 코드에 묶여 HEAD 에서 깨질 수 있어 게이트에서 제외함(design D4)
EXCLUDED_PREFIX = "openspec/"


def collect(root: Path) -> list[str]:
    """추적되는 `test_*.py` 의 부모 폴더(저장소 상대, 정렬). git 실패는 RuntimeError."""
    # 추적 파일만 봄 — 게이트는 커밋될 것을 재고 CI 체크아웃에도 추적 파일만 있음
    try:
        done = subprocess.run(
            ["git", "-C", str(root), "ls-files", "-z", "--", ":(glob)**/test_*.py"],
            capture_output=True,
            text=True,
        )
    except OSError as exc:
        raise RuntimeError(f"git 실행 불가: {exc}") from exc
    if done.returncode != 0:
        raise RuntimeError(done.stderr.strip() or f"git ls-files rc {done.returncode}")
    paths = [p for p in done.stdout.split("\0") if p and not p.startswith(EXCLUDED_PREFIX)]
    return sorted({str(Path(p).parent) for p in paths})


def main(argv: list[str] | None = None) -> int:
    args = sys.argv[1:] if argv is None else argv
    root = Path(args[0]).resolve() if args else ROOT
    try:
        dirs = collect(root)
    except RuntimeError as exc:
        print(f"git ls-files 실패: {exc}", file=sys.stderr, flush=True)
        return 1
    if not dirs:
        # 「검사 0」을 「위반 0」으로 보고하지 않기 위함
        print("검사 0: 추적되는 test_*.py 없음", file=sys.stderr, flush=True)
        return 1

    failed: list[str] = []
    for d in dirs:
        print(f"== {d}", flush=True)
        rc = subprocess.run(
            [sys.executable, "-m", "unittest", "discover", "-s", d, "-p", "test_*.py"],
            cwd=root,
        ).returncode
        # rc 5 는 「Ran 0 tests」(3.12+) — 시험 파일은 있는데 시험이 0 인 결함이라 실패로 셈.
        # 실패해도 멈추지 않고 나머지를 돌아 한 번에 실패 전부를 보이게 함
        if rc != 0:
            failed.append(f"{d} (rc {rc})")

    if failed:
        print(f"실패한 시험 폴더 {len(failed)}/{len(dirs)}곳:", flush=True)
        for line in failed:
            print(f"  {line}", flush=True)
        return 1
    print(f"Python 시험 폴더 {len(dirs)}곳 모두 통과", flush=True)
    return 0


if __name__ == "__main__":
    sys.exit(main())
