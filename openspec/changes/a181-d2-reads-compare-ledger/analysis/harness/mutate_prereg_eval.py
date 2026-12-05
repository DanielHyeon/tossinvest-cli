#!/usr/bin/env python3
"""prereg_eval.py 의 D2 compare 입력 변이 하네스(a181). 임시 사본만 변이하고 실제 파일은 읽기만 함.

무변이 사본이 GREEN 이 아니면 멈춤 — 사본이 애초에 깨져 있으면 모든 변이가 CAUGHT 로 찍히기 때문임.
사용: python3 -I -B mutate_prereg_eval.py
"""
import hashlib
import pathlib
import subprocess
import sys
import tempfile

ROOT = pathlib.Path(__file__).resolve().parents[5]
TARGET = ROOT / "openspec/changes/a128-jev-shadow-judgment-probe/analysis/prereg_eval.py"
GUARD = "((ledger, os.path.isfile), (states_dir, os.path.isdir))"
MUTATIONS = [
    ("state_rev 필터 제거", ' and (state_rev is None or r.get("state_rev") == state_rev)):', "):"),
    ("state_rev 없는 행 허용", 'r.get("state_rev") == state_rev)):', 'r.get("state_rev", state_rev) == state_rev)):'),
    ("state_rev 상수를 initial-fields-v1 로", 'D2_COMPARE_STATE_REV = "a128-s3"', 'D2_COMPARE_STATE_REV = "initial-fields-v1"'),
    ("main 에서 compare 출처 제거", "        j2, states = d2_add_compare(j2, states, D2_COMPARE_LEDGER, D2_COMPARE_STATES)\n", ""),
    ("병합에서 compare 행 제거", "return j2 + cj2, {**states, **cstates}", "return j2, {**states, **cstates}"),
    ("병합에서 compare state 제거", "return j2 + cj2, {**states, **cstates}", "return j2 + cj2, states"),
    ("병합에서 legacy 행 제거", "return j2 + cj2, {**states, **cstates}", "return cj2, {**states, **cstates}"),
    ("state digest 한정 제거", "load_states(states_dir, only=digests)", "load_states(states_dir)"),
    ("legacy 에도 state_rev 필터", "j2, labels, skipped = load_ledger(LEDGER)", "j2, labels, skipped = load_ledger(LEDGER, state_rev=D2_COMPARE_STATE_REV)"),
    ("가드 제거: compare 원장 없음", GUARD, "((states_dir, os.path.isdir),)"),
    ("가드 제거: compare state 폴더 없음", GUARD, "((ledger, os.path.isfile),)"),
    ("가드 제거: a128-s3 행 0", "    if not cj2:\n", "    if False:\n"),
    ("가드 제거: 두 출처 겹침", "    if both:\n", "    if False:\n"),
    ("--window 도 compare 를 읽음", "    evaluate(j2, labels, states, a.window)\n",
     "    j2, states = d2_add_compare(j2, states, D2_COMPARE_LEDGER, D2_COMPARE_STATES)\n    evaluate(j2, labels, states, a.window)\n"),
    ("--calibrate-x 도 compare 를 읽음", "        calibrate_x(j2, states)\n",
     "        j2, states = d2_add_compare(j2, states, D2_COMPARE_LEDGER, D2_COMPARE_STATES)\n        calibrate_x(j2, states)\n"),
    ("출처 요약 줄 제거", 'out(f"D2 입력 출처(창 안)', '(lambda s: None)(f"D2 입력 출처(창 안)'),
]


def run(path):
    done = subprocess.run([sys.executable, "-I", "-B", str(path), "--self-test"], capture_output=True, text=True, timeout=120)
    tail = (done.stderr.strip().splitlines() or done.stdout.strip().splitlines() or ["(출력 없음)"])[-1]
    return done.returncode, tail


def main():
    source = TARGET.read_text(encoding="utf-8")
    before = hashlib.sha256(TARGET.read_bytes()).hexdigest()
    survived = 0
    with tempfile.TemporaryDirectory() as tmp:
        copy = pathlib.Path(tmp) / "prereg_eval.py"
        copy.write_text(source, encoding="utf-8")
        rc, tail = run(copy)
        print(f"대조군(무변이): rc={rc} {tail}")
        if rc != 0:
            return 2
        for name, old, new in MUTATIONS:
            assert source.count(old) == 1, (name, source.count(old))
            copy.write_text(source.replace(old, new), encoding="utf-8")
            rc, tail = run(copy)
            # 문법 오류로 죽은 변이는 시험이 잡은 것이 아니므로 하네스 결함으로 멈춤
            if "SyntaxError" in tail or "IndentationError" in tail:
                print(f"하네스 결함: {name}: {tail}")
                return 2
            survived += rc == 0
            print(f"{'CAUGHT ' if rc else 'SURVIVED'} {name}: rc={rc} {tail[:150]}")
    assert hashlib.sha256(TARGET.read_bytes()).hexdigest() == before, "실제 파일이 바뀜"
    print(f"변이 {len(MUTATIONS)}개, 생존 {survived}개, 실제 파일 sha256 불변 {before}")
    return 1 if survived else 0


if __name__ == "__main__":
    sys.exit(main())
