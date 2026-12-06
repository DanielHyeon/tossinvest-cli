#!/usr/bin/env python3
"""a234 tasks 3.3 변이 하네스. design.md D5 끝의 변이 4개(+보강 3개)를 훅 **사본**에 하나씩 적용해 시험이 잡는지 잰다.

실행: python3 run_mutations.py <저장소 뿌리> > mutation-3.3.txt
- 사본은 /tmp/a234-mut-<pid>/ 에 `.githooks/pre-commit` 과 `tools/sdd/test_precommit_openspec.py` 만 같은 배치로 둔다.
  시험은 자기 위치에서 ROOT 를 유도하므로 사본의 훅을 잰다. 저장소 원본은 읽기만 함.
- 무변이 대조군이 먼저 GREEN(건너뜀 0)이어야 하고, 아니면 멈춤.
- 변이마다 대상 문자열이 정확히 기대 횟수만큼 있는지, 적용 뒤 바이트가 실제로 바뀌었는지 단언함.
"""

from __future__ import annotations

import difflib
import hashlib
import os
import re
import shutil
import subprocess
import sys
from pathlib import Path

SRC = Path(sys.argv[1]).resolve()
WORK = Path(f"/tmp/a234-mut-{os.getpid()}")
HOOK_REL = Path(".githooks/pre-commit")
TEST_REL = Path("tools/sdd/test_precommit_openspec.py")

# (id, 설명, 바꿀 문자열, 새 문자열, 기대 출현 횟수, 기대로 잡을 시험)
MUTANTS = [
    ("M1", "대상 필터 제거 — 스테이징이 아니라 인덱스의 모든 change 를 대상으로",
     "git diff --cached --no-renames --name-only -z | tr '\\0' '\\n' |",
     "git ls-files -z -- openspec/changes/ | tr '\\0' '\\n' |", 1, "5 · 6"),
    ("M2", "checkout-index 대신 작업 트리 사용 — openspec 을 저장소 뿌리에서 실행",
     '(cd "$tmp" && openspec', '(cd "$REPO" && openspec', 1, "3 · 4 · 5"),
    ("M3", "rc 합치기를 마지막 명령 rc 로 — 두 자리 모두",
     "|| status=1", "; status=$?", 2, "8 · 10"),
    ("M4", "openspec 없음 갈래를 통과로",
     '검증 대상:$ids" >&2\n  exit 1', '검증 대상:$ids" >&2\n  exit 0', 1, "7"),
    # 보강: M1 의 다른 절반(archive · 삭제된 change 거름)과 M3 의 자리별 고정
    ("M1b", "(보강) archive · 인덱스에서 사라진 change 거름 제거",
     '  [ "$id" = archive ] && continue\n  [ -n "$(git ls-files -- ":(literal)openspec/changes/$id/")" ] || continue\n',
     "", 1, "9"),
    # M3a 첫 정의(기억 검사 자리만 `; status=$?`)는 status 가 0 에서 시작해 판정이 같은 동등 변이였음(2026-12-07 첫 판 SURVIVED).
    # 그 자리에서 판정을 바꾸는 변이는 rc 를 버리는 것이라 그것으로 바꿈.
    ("M3a", "(보강) 기억 검사 rc 를 버림 — 옛 훅처럼 뒤 명령이 앞 실패를 덮음",
     '--memory-root "$REPO/docs/memory" || status=1', '--memory-root "$REPO/docs/memory"', 1, "8"),
    ("M3b", "(보강) openspec 루프 자리만 마지막 rc 로",
     "--strict --no-interactive) >&2 || status=1", "--strict --no-interactive) >&2; status=$?", 1, "10"),
]


def sha(p: Path) -> str:
    return hashlib.sha256(p.read_bytes()).hexdigest()


def run_tests() -> tuple[int, str]:
    env = {**os.environ, "OPENSPEC_TELEMETRY": "0", "DO_NOT_TRACK": "1"}
    r = subprocess.run([sys.executable, str(WORK / TEST_REL), "-v"], capture_output=True, text=True, env=env, cwd=WORK)
    return r.returncode, r.stdout + r.stderr


def failed(out: str) -> list[str]:
    return sorted(set(re.findall(r"^(?:FAIL|ERROR): (test_\w+)", out, re.M)))


def main() -> int:
    assert not WORK.exists(), WORK
    for rel in (HOOK_REL, TEST_REL):
        (WORK / rel).parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(SRC / rel, WORK / rel)
        assert sha(WORK / rel) == sha(SRC / rel), rel
    hook = WORK / HOOK_REL
    original = hook.read_text(encoding="utf-8")
    head = subprocess.run(["git", "-C", str(SRC), "rev-parse", "--short", "HEAD"], capture_output=True, text=True).stdout.strip()
    print(f"# a234 3.3 변이 — 원본 {SRC} HEAD {head} · 훅 sha256 {sha(SRC / HOOK_REL)} · 사본 {WORK}")

    try:
        rc, out = run_tests()
        skipped = "skipped" in out
        print(f"\n## 대조군(무변이) rc={rc} 실패={failed(out)} 건너뜀={'있음' if skipped else '없음'}")
        print(out.strip().splitlines()[-1])
        if rc != 0 or skipped:
            print("대조군이 GREEN(건너뜀 0)이 아니다 — 멈춤")
            print(out)
            return 2

        verdicts = []
        for mid, desc, old, new, count, expect in MUTANTS:
            hook.write_text(original, encoding="utf-8")
            n = original.count(old)
            assert n == count, f"{mid}: 대상 {n}회(기대 {count})"
            mutated = original.replace(old, new)
            assert mutated != original, mid
            hook.write_text(mutated, encoding="utf-8")
            assert sha(hook) != sha(SRC / HOOK_REL), f"{mid}: 사본이 바뀌지 않았다"
            rc, out = run_tests()
            fails = failed(out)
            verdict = "CAUGHT" if rc != 0 and fails else "SURVIVED"
            verdicts.append((mid, verdict))
            print(f"\n## {mid} {desc}\n- 기대로 잡을 시험: {expect}\n- rc={rc} 판정={verdict} 실패 시험={fails}")
            print("```diff")
            sys.stdout.writelines(difflib.unified_diff(original.splitlines(True), mutated.splitlines(True), "원본", mid, n=0))
            print("```")
        hook.write_text(original, encoding="utf-8")
        assert sha(hook) == sha(SRC / HOOK_REL)
        print("\n## 요약")
        for mid, v in verdicts:
            print(f"{mid} {v}")
        return 0 if all(v == "CAUGHT" for _, v in verdicts) else 1
    finally:
        shutil.rmtree(WORK, ignore_errors=True)


if __name__ == "__main__":
    sys.exit(main())
