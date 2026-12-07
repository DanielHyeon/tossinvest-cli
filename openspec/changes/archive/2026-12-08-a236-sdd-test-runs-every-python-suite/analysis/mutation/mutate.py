#!/usr/bin/env python3
"""a236 design D5 변이 ①~⑤ + 리뷰 추가 ⑥ + 외부 리뷰 추가 ⑦ ⑧ 하네스 — 사본(임시 clone)에서만 변이함.

순서: 커밋된 HEAD 를 임시 폴더에 `git clone --shared`(sparse: Makefile · tools/sdd) → 무변이 대조군 GREEN 단언 →
변이마다 원본으로 되돌린 뒤 문자열 1곳 치환(일치 1회 단언) → 시험 실행 → rc≠0 이면 CAUGHT.
끝에 작업 트리 원본 파일 sha256 이 시작과 같은지 단언함.

사용: `TMPDIR=/tmp/claude-1000 python3 -I -B <이 파일>` (저장소 경로는 이 파일 위치에서 유도)
"""

from __future__ import annotations

import hashlib
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

HERE = Path(__file__).resolve().parent
REPO = Path(
    subprocess.run(["git", "-C", str(HERE), "rev-parse", "--show-toplevel"],
                   capture_output=True, text=True, check=True).stdout.strip()
)
TARGET = "tools/sdd/run_python_suites.py"
SUITE = [sys.executable, "-m", "unittest", "discover", "-s", "tools/sdd", "-p", "test_run_python_suites.py"]

MUTANTS = [
    ("① openspec/ 제외 삭제",
     " and not p.startswith(EXCLUDED_PREFIX)", ""),
    ("② 실패 rc 무시",
     'failed.append(f"{d} (rc {rc})")', "pass"),
    ("③ 첫 실패에서 멈춤",
     'failed.append(f"{d} (rc {rc})")', 'failed.append(f"{d} (rc {rc})")\n            break'),
    ("④ 후보 0 검사 삭제",
     "if not dirs:", "if False:"),
    ("⑤ rc 5 를 통과로 침",
     "if rc != 0:", "if rc not in (0, 5):"),
    # 리뷰 추가(2026-12-08): 「검사 0」 가드가 대신 막아 주던 git 실패 가드
    ("⑥ git 실패 가드 삭제",
     '    if done.returncode != 0:\n        raise RuntimeError(done.stderr.strip() or f"git ls-files rc {done.returncode}")\n', ""),
    # 외부 리뷰(Codex, 2026-12-08) #7 · #6: 시험이 안 지나던 자리
    ("⑦ 인자 없을 때 저장소 경로를 cwd 로",
     "if args else ROOT", "if args else Path.cwd()"),
    ("⑧ 머리 줄만 찍고 하위 폴더는 안 돎",
     '        print(f"== {d}", flush=True)\n', '        print(f"== {d}", flush=True)\n        if "/" in d:\n            continue\n'),
]


def sha(path: Path) -> str:
    return hashlib.sha256(path.read_bytes()).hexdigest()


def run_suite(clone: Path) -> subprocess.CompletedProcess[str]:
    return subprocess.run(SUITE, cwd=clone, capture_output=True, text=True, timeout=600)


def last_line(done: subprocess.CompletedProcess[str]) -> str:
    lines = [l for l in done.stderr.splitlines() if l.strip()]
    return lines[-1] if lines else "(출력 없음)"


def main() -> int:
    original = REPO / TARGET
    before = sha(original)
    head = subprocess.run(["git", "-C", str(REPO), "rev-parse", "HEAD"],
                          capture_output=True, text=True, check=True).stdout.strip()
    dirty = subprocess.run(["git", "-C", str(REPO), "status", "--porcelain", "--", TARGET],
                           capture_output=True, text=True, check=True).stdout.strip()
    assert not dirty, f"{TARGET} 이 커밋되지 않은 변경을 가짐 — HEAD 사본과 다름: {dirty}"

    base = Path(tempfile.mkdtemp(prefix="a236-mut-")).resolve()
    clone = base / "clone"
    try:
        subprocess.run(["git", "clone", "-q", "--shared", "--no-checkout", str(REPO), str(clone)], check=True)
        # 디스크 여유가 작아(2026-12-08 / 17M) 시험이 읽는 경로만 펼침 — index 는 전부라 test_7 의 ls-files 는 그대로임
        subprocess.run(["git", "-C", str(clone), "sparse-checkout", "set", "--no-cone", "/Makefile", "/tools/sdd/"], check=True)
        subprocess.run(["git", "-C", str(clone), "checkout", "-q", "--detach", head], check=True)
        top = subprocess.run(["git", "-C", str(clone), "rev-parse", "--show-toplevel"],
                             capture_output=True, text=True, check=True).stdout.strip()
        assert Path(top).resolve() == clone, f"사본 toplevel 불일치: {top}"
        assert clone != REPO
        target = clone / TARGET
        pristine = target.read_text(encoding="utf-8")
        assert sha(target) == before, "사본 대상이 작업 트리 원본과 다름"
        print(f"# a236 변이 — HEAD {head} — 사본 {clone} — {sys.version.split()[0]}")

        control = run_suite(clone)
        print(f"대조군(무변이): rc {control.returncode} — {last_line(control)}")
        if control.returncode != 0:
            print("대조군이 GREEN 이 아님 — 중단", file=sys.stderr)
            print(control.stderr, file=sys.stderr)
            return 2

        survived = 0
        for name, old, new in MUTANTS:
            assert pristine.count(old) == 1, f"{name}: 치환 대상 일치 {pristine.count(old)}회"
            target.write_text(pristine.replace(old, new), encoding="utf-8")
            assert target.read_text(encoding="utf-8") != pristine
            done = run_suite(clone)
            verdict = "CAUGHT" if done.returncode != 0 else "SURVIVED"
            survived += verdict == "SURVIVED"
            failing = [l for l in done.stderr.splitlines() if l.startswith(("FAIL:", "ERROR:"))]
            print(f"{name}: {verdict} — rc {done.returncode} — {last_line(done)}")
            for line in failing:
                print(f"    {line}")
            target.write_text(pristine, encoding="utf-8")
        assert sha(target) == before, "사본 복원 실패"
    finally:
        shutil.rmtree(base, ignore_errors=True)

    after = sha(original)
    assert after == before, f"작업 트리 원본이 바뀜: {before} → {after}"
    print(f"원본 sha256 불변: {before}")
    print(f"결과: CAUGHT {len(MUTANTS) - survived} / SURVIVED {survived}")
    return 1 if survived else 0


if __name__ == "__main__":
    sys.exit(main())
