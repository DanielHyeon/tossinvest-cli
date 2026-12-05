#!/usr/bin/env python3
"""a230 D2 창 경계 변이 하네스. 임시 사본만 변이하고 실제 파일은 읽기만 함(a181 mutate_prereg_eval.py 변형).

변이마다 기대 실패 문구(단언 꼬리표)를 확인함 — 다른 예외로 죽으면 CAUGHT 가 아니라 ERROR.
변이 = AST 가 센 창 비교 네 자리(d2_trades · d2_add_compare.in_d2 × 시작·끝)의 <=→< 와, 같은 자리의 창 넓히기(하루씩).
그리고 in_d2 를 쓰는 두 가드(판본 census · 두 출처 겹침)를 각각 창 끝에서만 좁힘, 적대 리뷰 A · B · I · G.
무변이 사본이 GREEN 이 아니면 멈춤 — 사본이 애초에 깨져 있으면 모든 변이가 CAUGHT 로 찍히기 때문임.
git 객체를 주면 그 판(예: base 6bd2f0e5e)의 시험으로 같은 변이를 잼 — 편집 전 시험이 어느 변이를 놓쳤는지 기록용.

사용: TMPDIR=<저장소 밖 디렉터리> python3 -I -B mutate_window_edges.py [git 객체]
"""
import hashlib
import os
import pathlib
import re
import subprocess
import sys
import tempfile

# 저장소 루트는 git 에게 물어 유도함 — 폴더 깊이를 박으면 archive(경로 이동) 뒤에 엉뚱한 곳을 가리킴
ROOT = pathlib.Path(subprocess.run(["git", "-C", str(pathlib.Path(__file__).resolve().parent), "rev-parse", "--show-toplevel"],
                                   capture_output=True, text=True, check=True).stdout.strip())
# primary checkout(worktree 목록 첫 항목) — 사본이 이 안에 생기는 것도 막음
PRIMARY = pathlib.Path(subprocess.run(["git", "-C", str(ROOT), "worktree", "list", "--porcelain"], capture_output=True,
                                      text=True, check=True).stdout.splitlines()[0].split(" ", 1)[1])
REL = "openspec/changes/a128-jev-shadow-judgment-probe/analysis/prereg_eval.py"
TARGET = ROOT / REL
TRADES = "if not (D2_START <= d <= D2_END):"
IN_D2 = "return [j for j in js if D2_START <= session_date(j) <= D2_END]"
SUMMARY = "        inside = in_d2(js)\n"
# (이름, 앵커, 바꿀 글, 기대 실패 문구 정규식). 기대 문구는 그 변이를 잡아야 할 단언의 꼬리표 — 다른 실패는 ERROR 로 셈
MUTATIONS = [
    ("d2_trades 시작 <=→<", TRADES, "if not (D2_START < d <= D2_END):", r"^KeyError: \('KR', '10:00', '2026-10-23', 'X'\)$"),
    ("d2_trades 끝 <=→<", TRADES, "if not (D2_START <= d < D2_END):", r"^AssertionError: \('끝 거래'"),
    ("in_d2 시작 <=→<", IN_D2, IN_D2.replace("D2_START <=", "D2_START <"), r"^AssertionError: \('판본 안', '2026-10-23"),
    ("in_d2 끝 <=→<", IN_D2, IN_D2.replace("<= D2_END", "< D2_END"), r"^AssertionError: \('판본 안', '2026-12-24"),
    ("d2_trades 끝 하루 넓힘(12-25)", TRADES, 'if not (D2_START <= d <= "2026-12-25"):', r"^AssertionError: \('끝 거래'"),
    # 기존 픽스처(k0 · 10-22)의 꼬리표 없는 단언이 잡음
    ("d2_trades 시작 하루 넓힘(10-22)", TRADES, 'if not ("2026-10-22" <= d <= D2_END):', r"^AssertionError$"),
    ("in_d2 끝 하루 넓힘(12-25)", IN_D2, IN_D2.replace("<= D2_END", '<= "2026-12-25"'), r"^AssertionError: \('판본 밖', '2026-12-25"),
    ("in_d2 시작 하루 넓힘(10-22)", IN_D2, IN_D2.replace("D2_START <=", '"2026-10-22" <='), r"^AssertionError: \('판본 밖', '2026-10-22"),
    # in_d2 를 쓰는 두 가드 자리를 따로 좁힘 — 한 가드의 시험이 다른 가드의 경계까지 대신 재지 않는지 봄
    ("판본 census 만 창 끝 제외", "for s in in_d2(seen)", "for s in in_d2(seen) if session_date(s) < D2_END",
     r"^AssertionError: \('판본 안', '2026-12-24"),
    ("겹침만 창 끝 제외", "sessions(in_d2(j2)) & sessions(in_d2(cj2))",
     "sessions([j for j in in_d2(j2) if session_date(j) < D2_END]) & sessions(in_d2(cj2))", r"^AssertionError: \('겹침', '2026-12-24"),
    # 적대 리뷰(2026-12-06) A · B · I · G — 창 끝을 날짜가 아닌 시각으로 바꾸거나, 출처 줄만 좁힘
    ("A in_d2 끝=시각(19:00Z 미만)", IN_D2, 'return [j for j in js if D2_START <= session_date(j) and j["at"] < D2_FINAL_AFTER]',
     r"^AssertionError: \('판본 안', '2026-12-24T23:59:59'"),
    ("B d2_trades 끝=시각(19:00Z 미만)", TRADES, 'if not (D2_START <= d and j["at"] < D2_FINAL_AFTER):',
     r"^AssertionError: \('늦은 행 결측'"),
    ("I in_d2 끝 12-24 US 18:00Z 이후 제외", IN_D2,
     'return [j for j in js if D2_START <= session_date(j) <= D2_END and not (session_date(j) == D2_END and j["at"].hour >= 18)]',
     r"^AssertionError: \('판본 안', '2026-12-24T23:59:59'"),
    ("G summary 만 창 끝 제외", SUMMARY, "        inside = [j for j in in_d2(js) if session_date(j) < D2_END]\n",
     r"^AssertionError: \('출처 줄'"),
    # gstack 리뷰(2026-12-06) 1 — d2_trades 의 세션 날짜를 UTC 가 아닌 시장 현지 날짜로
    ("H d2_trades 날짜=시장 현지 날짜", "        d = session_date(j)\n        if not",
     '        d = j["at"].astimezone(d2_tz(j["market"])).date().isoformat()\n        if not', r"^AssertionError: \('자정 뒤 행 밖'"),
]


def run(path):
    done = subprocess.run([sys.executable, "-I", "-B", str(path), "--self-test"], capture_output=True, text=True, timeout=300)
    err = done.stderr.strip()
    tail = (err.splitlines() or done.stdout.strip().splitlines() or ["(출력 없음)"])[-1]
    return done.returncode, tail


def main(argv):
    obj = argv[1] if len(argv) > 1 else None
    before = hashlib.sha256(TARGET.read_bytes()).hexdigest()
    source = (subprocess.run(["git", "-C", str(ROOT), "cat-file", "-p", f"{obj}:{REL}"], capture_output=True, text=True,
                             check=True).stdout if obj else TARGET.read_text(encoding="utf-8"))
    bad = 0
    # 실행마다 pid 를 붙인 사본 폴더 — 두 판이 한 사본을 쓰면 서로의 변이가 기준이 됨
    with tempfile.TemporaryDirectory(prefix=f"a230-mut-{os.getpid()}-") as tmp:
        copy = pathlib.Path(tmp).resolve() / "prereg_eval.py"
        assert not ({ROOT, PRIMARY} & set(copy.parents)), f"사본이 저장소 안: {copy}"
        print(f"대상 판: {obj or '작업 트리'} (src sha256 {hashlib.sha256(source.encode()).hexdigest()}), 사본 {copy}")
        copy.write_text(source, encoding="utf-8")
        rc, tail = run(copy)
        print(f"대조군(무변이): rc={rc} {tail}")
        if rc != 0:
            return 2
        for name, old, new, want in MUTATIONS:
            assert source.count(old) == 1, (name, source.count(old))  # 앵커가 정확히 한 자리
            mutated = source.replace(old, new)
            assert mutated != source, name
            copy.write_text(mutated, encoding="utf-8")
            rc, tail = run(copy)
            # 문법 오류로 죽은 변이는 시험이 잡은 것이 아니므로 하네스 결함으로 멈춤
            if "SyntaxError" in tail or "IndentationError" in tail:
                print(f"하네스 결함: {name}: {tail}")
                return 2
            # 기대한 단언이 실패해야 CAUGHT — 엉뚱한 예외로 죽은 것은 시험이 잡은 것이 아님
            verdict = "SURVIVED" if rc == 0 else "CAUGHT " if re.search(want, tail) else "ERROR  "
            bad += verdict != "CAUGHT "
            print(f"{verdict} {name}: rc={rc} {tail[:300]}")
    after = hashlib.sha256(TARGET.read_bytes()).hexdigest()
    assert after == before, f"실제 파일이 바뀜 {before} → {after}"
    print(f"변이 {len(MUTATIONS)}개, CAUGHT 아님(SURVIVED+ERROR) {bad}개, 실제 파일 sha256 불변 {before} = {after}")
    return 1 if bad else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv))
