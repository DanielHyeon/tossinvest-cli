#!/usr/bin/env python3
"""prereg_eval.py 의 D2 compare 입력 변이 하네스(a181). 임시 사본만 변이하고 실제 파일은 읽기만 함.

무변이 사본이 GREEN 이 아니면 멈춤 — 사본이 애초에 깨져 있으면 모든 변이가 CAUGHT 로 찍히기 때문임.
사용: TMPDIR=<저장소 밖 디렉터리> python3 -I -B mutate_prereg_eval.py
사본은 tempfile 로 만들고 저장소 안이면 멈춤 — 실수로 실제 트리에 변이 파일이 남지 않게 함.
"""
import hashlib
import pathlib
import subprocess
import sys
import tempfile

# 저장소 루트는 git 에게 물어 유도함 — 폴더 깊이를 박으면 archive(경로 이동) 뒤에 엉뚱한 곳을 가리킴(gstack n8)
ROOT = pathlib.Path(subprocess.run(["git", "-C", str(pathlib.Path(__file__).resolve().parent), "rev-parse", "--show-toplevel"],
                                   capture_output=True, text=True, check=True).stdout.strip())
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
    ("라벨 거름 제거", "labels = {k: v for k, v in labels.items() if k in kept}", "labels = {k: v for k, v in labels.items()}"),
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
    # 적대 리뷰(2026-12-06) 생존 변이 셋 + 새 집합 가드·시장별 요약
    ("요약 창 거름 제거", "inside = in_d2(js)", "inside = list(js)"),
    ("요약 마지막 max→min", "(마지막 {max((d for x, d in ds if x == m)", "(마지막 {min((d for x, d in ds if x == m)"),
    ("원장 가드 isfile→exists", GUARD, "((ledger, os.path.exists), (states_dir, os.path.isdir))"),
    ("state 가드 isdir→exists", GUARD, "((ledger, os.path.isfile), (states_dir, os.path.exists))"),
    ("가드 제거: 알 수 없는 state_rev", "    if odd:\n", "    if False:\n"),
    ("판본 가드가 None(없음) 허용", "if not (isinstance(s[\"state_rev\"], str)", "if s[\"state_rev\"] is not None and not (isinstance(s[\"state_rev\"], str)"),
    ("알려진 집합에서 initial-fields-v1 뺌", 'frozenset({"a128-s3", "initial-fields-v1"})', 'frozenset({"a128-s3"})'),
    ("판본 census 수집 제거", '            seen.append({"at": parse_at(r["at"]), "state_rev": r.get("state_rev")})\n', "            pass\n"),
    ("d2_add_compare 가 seen 을 안 넘김", "state_rev=D2_COMPARE_STATE_REV, seen=seen)", "state_rev=D2_COMPARE_STATE_REV)"),
    ("요약 시장 구분 제거(건수)", "{sum(1 for x, _ in ds if x == m)}개", "{len(ds)}개"),
    ("요약 시장 구분 제거(마지막)", "(d for x, d in ds if x == m), default", "(d for x, d in ds), default"),
    ("요약 고정 시장 목록 제거", 'sorted({"KR", "US"} | {x for x, _ in ds})', "sorted({x for x, _ in ds})"),
    # gstack 리뷰(2026-12-06) G1·G2·n7
    ("창 헬퍼 거름 제거(G1)", "return [j for j in js if D2_START <= session_date(j) <= D2_END]", "return list(js)"),
    ("판본 census 창 한정 제거(G1)", "for s in in_d2(seen)", "for s in seen"),
    ("겹침 창 한정 제거(G1)", "sessions(in_d2(j2)) & sessions(in_d2(cj2))", "sessions(j2) & sessions(cj2)"),
    ("미적재 이중 계산 되돌림(G2)", "len(digests) - len(cstates) - unreadable", "len(digests) - len(cstates)"),
    ("미적재 상수 0(G2)", "미적재 {len(digests) - len(cstates) - unreadable}", "미적재 0"),
    ("읽기 실패 상수 0(G2)", '읽기 실패 {unreadable}), "', '읽기 실패 0), "'),  # main 의 legacy 줄과 갈리게 뒤 따옴표까지
    ("compare 잘린 줄 상수 0(G2)", "compare 잘린 마지막 줄 {skipped}", "compare 잘린 마지막 줄 0"),
    ("판본 가드 str 검사 제거(n7)", "not (isinstance(s[\"state_rev\"], str) and s[\"state_rev\"] in", "not (s[\"state_rev\"] in"),
]


def run(path):
    done = subprocess.run([sys.executable, "-I", "-B", str(path), "--self-test"], capture_output=True, text=True, timeout=120)
    # 시나리오 묶음 실패면 실패한 시나리오 이름을 전부 보여 줌 — 변이가 의도한 시험에 닿았는지 보려는 것임
    err = done.stderr.strip()
    if "시나리오 실패:" in err:
        # 문구는 traceback 의 소스 줄에도 나오므로 마지막 것(실제 예외 문구) 뒤만 씀
        return done.returncode, " | ".join(err.rsplit("시나리오 실패:", 1)[1].strip().splitlines())
    tail = (err.splitlines() or done.stdout.strip().splitlines() or ["(출력 없음)"])[-1]
    return done.returncode, tail


def main():
    source = TARGET.read_text(encoding="utf-8")
    before = hashlib.sha256(TARGET.read_bytes()).hexdigest()
    survived = 0
    with tempfile.TemporaryDirectory() as tmp:
        copy = pathlib.Path(tmp).resolve() / "prereg_eval.py"
        assert ROOT not in copy.parents, f"사본이 저장소 안: {copy}"
        print(f"사본: {copy}, 대상 sha256 {before}")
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
            print(f"{'CAUGHT ' if rc else 'SURVIVED'} {name}: rc={rc} {tail[:400]}")
    assert hashlib.sha256(TARGET.read_bytes()).hexdigest() == before, "실제 파일이 바뀜"
    print(f"변이 {len(MUTATIONS)}개, 생존 {survived}개, 실제 파일 sha256 불변 {before}")
    return 1 if survived else 0


if __name__ == "__main__":
    sys.exit(main())
