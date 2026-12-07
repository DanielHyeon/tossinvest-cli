#!/usr/bin/env python3
"""a236 Manager 독립 변이(task 3.2) — 구현자 하네스(mutate.py)의 사본 · 대조군 · 복원 단언을 그대로 쓰고 변이 목록만 바꿈.

구현자 ①~⑥ 과 겹치지 않는 자리만 잼: 추적 여부 · cwd · 기본 저장소 경로 · discover 패턴 · 요약 rc · 제외 방식 · 중복 제거.

사용: `TMPDIR=<임시> python3 -B <이 파일>`
"""

from __future__ import annotations

import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import mutate  # noqa: E402

mutate.MUTANTS = [
    ("M1 추적 안 된 파일도 후보에 넣음",
     '"ls-files", "-z",', '"ls-files", "-z", "--cached", "--others",'),
    ("M2 discover 의 cwd=저장소 루트 삭제",
     "            cwd=root,\n", ""),
    ("M3 인자 없을 때 기본 저장소 경로를 tools/ 로",
     "ROOT = Path(__file__).resolve().parents[2]", "ROOT = Path(__file__).resolve().parents[1]"),
    ("M4 discover 패턴을 다른 이름으로",
     '"-s", d, "-p", "test_*.py"]', '"-s", d, "-p", "*_test.py"]'),
    ("M5 실패 요약을 찍고도 rc 0",
     '            print(f"  {line}", flush=True)\n        return 1', '            print(f"  {line}", flush=True)\n        return 0'),
    ("M6 openspec/ 제외를 접두가 아니라 포함으로",
     "not p.startswith(EXCLUDED_PREFIX)", "EXCLUDED_PREFIX not in p"),
    ("M7 폴더 중복 제거 삭제",
     "return sorted({str(Path(p).parent) for p in paths})", "return sorted([str(Path(p).parent) for p in paths])"),
]

if __name__ == "__main__":
    sys.exit(mutate.main())
