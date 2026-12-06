#!/usr/bin/env python3
"""a232 2.3 변이 하네스 — 작업 트리 사본(저장소 밖, 실행마다 pid)에 변이를 하나씩 심고 시험이 기대 문구로 실패하는지 봄.

- Go: 변이한 파일 사본을 `go test -overlay` 로 끼움(저장소 파일은 안 건드림). 전용 GOCACHE(사본 폴더 안). -trimpath 안 씀(static_test).
- Python: profile_eval.py · 시험 파일 · prereg_eval.py 를 같은 상대 배치로 사본에 복사해 돌림.
- 순서: 무변이 대조군(모두 GREEN 이어야 진행) → 변이마다 앵커가 원문에 정확히 한 번인지 단언 → 기대 실패 문구가 있으면 CAUGHT,
  rc != 0 인데 문구가 없으면 ERROR(다른 이유로 깨짐), rc 0 이면 SURVIVED.
- 끝에 작업 트리 대상 파일 sha256 이 시작과 같은지 확인(사본 밖 쓰기 0).
사용: python3 -I -B mutate.py
"""
import hashlib
import json
import os
import pathlib
import shutil
import subprocess
import sys
import tempfile

HERE = pathlib.Path(__file__).resolve().parent
ROOT = pathlib.Path(subprocess.run(["git", "-C", str(HERE), "rev-parse", "--show-toplevel"], capture_output=True, text=True,
                                   check=True).stdout.strip())
PRIMARY = pathlib.Path(subprocess.run(["git", "-C", str(ROOT), "worktree", "list", "--porcelain"], capture_output=True,
                                      text=True, check=True).stdout.splitlines()[0].split(" ", 1)[1])
PKG = "tools/a128-jev-shadow-probe"
GO_SPLIT = f"{PKG}/a232_state_rev_split.go"
GO_REPORT = f"{PKG}/compare_report.go"
PE = f"{PKG}/profile_eval.py"
PR = "openspec/changes/a128-jev-shadow-judgment-probe/analysis/prereg_eval.py"
PY_COPY = [PE, f"{PKG}/test_profile_eval.py", f"{PKG}/test_profile_eval_state_rev.py", PR]

# (이름, 종류, 파일, 앵커, 바꿀 글, 기대 실패 문구)
MUTANTS = [
    ("G1 묶음 열쇠 제거(판본 무시)", "go", GO_SPLIT,
     "\tkey := revPair{current.StateRev, initial.StateRev}\n", "\tkey := revPair{}\n",
     "--- FAIL: TestA232ProfileComparisonSplitsByStateRev"),
    ("G1b 묶음 열쇠에서 initial 판본 제거(F1)", "go", GO_SPLIT,
     "\tkey := revPair{current.StateRev, initial.StateRev}\n", "\tkey := revPair{current.StateRev, \"\"}\n",
     "--- FAIL: TestA232ProfileComparisonSplitsByInitialStateRev"),
    ("G2 단일 판본 분기 제거(늘 블록)", "go", GO_REPORT,
     "\ttotal, single := byRev.single()\n", "\ttotal, single := byRev.single()\n\tsingle = false\n",
     "--- FAIL: TestA232SingleStateRevOutputIsUnchanged"),
    ("G3 판본 둘 이상에서도 단일 취급(합계로 되돌림 시도)", "go", GO_SPLIT,
     "\tif len(m) > 1 {\n\t\treturn pairedStats{}, false\n\t}", "\tif len(m) > 99 {\n\t\treturn pairedStats{}, false\n\t}",
     "--- FAIL: TestA232ProfileComparisonSplitsByStateRev"),
    ("G4 블록 정렬 제거(G-a, 맵 순서)", "go", GO_SPLIT,
     "\tsort.Slice(revs, func(i, j int) bool {", "\tsort.Slice(revs[:0], func(i, j int) bool {",
     "--- FAIL: TestA232ProfileComparisonSplitsBy"),
    ("G5 짝 0 에서 single false(G-b)", "go", GO_SPLIT,
     "\treturn pairedStats{}, true\n}", "\treturn pairedStats{}, false\n}",
     "--- FAIL: TestA232ZeroPairOutputIsUnchanged"),
    ("P1 묶음 열쇠 제거(판본 무시)", "py-pe", PE,
     'by_rev[(pair_rev(a.get("state_rev") or ""), pair_rev(b.get("state_rev") or ""))]', 'by_rev[("", "")]',
     "FAIL: test_two_state_revs_are_reported_apart_without_a_total"),
    ("P1b 묶음 열쇠에서 initial 판본 제거(F1)", "py-pe", PE,
     'by_rev[(pair_rev(a.get("state_rev") or ""), pair_rev(b.get("state_rev") or ""))]', 'by_rev[(pair_rev(a.get("state_rev") or ""), "")]',
     "FAIL: test_initial_state_revs_are_reported_apart"),
    ("P2 단일 판본 분기 제거(늘 블록)", "py-pe", PE,
     "    if len(by_rev) <= 1:\n", "    if False:\n",
     "FAIL: test_single_state_rev_result_is_unchanged"),
    ("P3 블록 정렬 제거(G-c)", "py-pe", PE,
     "for rev, stockdays in sorted(by_rev.items())}}", "for rev, stockdays in by_rev.items()}}",
     "FAIL: test_blocks_are_sorted_whatever_the_insertion_order"),
    ("P4 '|' 검사 제거(gstack #2)", "py-pe", PE,
     '    if not isinstance(value, str) or "|" in value:\n', "    if not isinstance(value, str):\n",
     "FAIL: test_unusable_state_rev_exits_naming_the_value"),
    # 비문자열 검사를 빼면 list 열쇠가 dict 에 못 들어가 TypeError — 종료(SystemExit)를 기대하는 시험이 ERROR 로 드러남
    ("P5 비문자열 검사 제거(gstack #2)", "py-pe", PE,
     '    if not isinstance(value, str) or "|" in value:\n', '    if "|" in value:\n',
     ("ERROR: test_unusable_state_rev_exits_naming_the_value", "TypeError: unhashable type: 'list'")),
    # initial 판본 없음을 "" 로 안 바꾸면 pair_rev 가 None 을 밝혀 멈춤 — 그 블록을 기대한 시험이 그 문구로 ERROR
    ("P6 initial 빈 판본 정규화 제거(gstack #6)", "py-pe", PE,
     'pair_rev(b.get("state_rev") or "")', 'pair_rev(b.get("state_rev"))',
     ("ERROR: test_absent_initial_state_rev_is_its_own_block", "state_rev None 는 묶음 열쇠로 쓸 수 없음")),
    ("R1 legacy 가드 제거", "py-pr", PR,
     "    legacy_rev_guard(LEDGER, seen)\n", "    pass\n",
     "l_legacy_unknown_state_rev_stops_every_command: AssertionError"),
    ("R2 알려진 판본 집합에 a128-s5 추가", "py-pr", PR,
     'LEGACY_KNOWN_REVS = frozenset({None, "a128-s2", "a128-s3"})', 'LEGACY_KNOWN_REVS = frozenset({None, "a128-s2", "a128-s3", "a128-s5"})',
     "l_legacy_unknown_state_rev_stops_every_command: AssertionError"),
    ("R3 알려진 판본 집합에 \"\" 추가(G-d)", "py-pr", PR,
     'LEGACY_KNOWN_REVS = frozenset({None, "a128-s2", "a128-s3"})', 'LEGACY_KNOWN_REVS = frozenset({None, "a128-s2", "a128-s3", ""})',
     "l_legacy_unknown_state_rev_stops_every_command: AssertionError"),
    ("R4 알려진 판본 집합에 a128-s4 추가(G-d)", "py-pr", PR,
     'LEGACY_KNOWN_REVS = frozenset({None, "a128-s2", "a128-s3"})', 'LEGACY_KNOWN_REVS = frozenset({None, "a128-s2", "a128-s3", "a128-s4"})',
     "l_legacy_unknown_state_rev_stops_every_command: AssertionError"),
    ("R5 isinstance 앞 검사 제거(gstack #5)", "py-pr", PR,
     "        if not ((v is None or isinstance(v, str)) and v in LEGACY_KNOWN_REVS):\n", "        if v not in LEGACY_KNOWN_REVS:\n",
     "l_legacy_unhashable_state_rev: TypeError"),
]
# G4 는 맵 순서에 기대는 변이라 여러 번 돌려 매번 잡히는지 봄(적대 리뷰 1차 G-a — 앞 판 시험은 4 번에 1 번꼴로 살아남음)
REPEAT = {"G4 블록 정렬 제거(G-a, 맵 순서)": 5}


def sha(p):
    return hashlib.sha256(p.read_bytes()).hexdigest()


def run(kind, tmp, overlay_file=None, text=None):
    """한 판을 돌려 (rc, 출력) 을 돌려줌. text 가 있으면 overlay_file(저장소 상대 경로)을 그 글로 바꾼 사본으로 돎."""
    if kind == "go":
        overlay = {}
        if text is not None:
            dst = tmp / "go" / pathlib.Path(overlay_file).name
            dst.parent.mkdir(exist_ok=True)
            dst.write_text(text, encoding="utf-8")
            overlay[str(ROOT / overlay_file)] = str(dst)
        ov = tmp / "overlay.json"
        ov.write_text(json.dumps({"Replace": overlay}))
        env = {**os.environ, "GOCACHE": str(tmp / "gocache"), "GOFLAGS": "-buildvcs=false", "TMPDIR": str(tmp)}
        p = subprocess.run(["go", "test", f"-overlay={ov}", "-count=1", "-v", f"./{PKG}/"], cwd=ROOT, capture_output=True, text=True,
                           env=env, timeout=1200)
        return p.returncode, p.stdout + p.stderr
    work = tmp / "py"
    if work.exists():
        shutil.rmtree(work)
    for rel in PY_COPY:
        (work / rel).parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(ROOT / rel, work / rel)
    if text is not None:
        (work / overlay_file).write_text(text, encoding="utf-8")
    if kind == "py-pe":
        p = subprocess.run([sys.executable, "-B", "-m", "unittest", "discover", "-s", str(work / PKG), "-p", "test_*.py", "-v"],
                           cwd=work, capture_output=True, text=True, timeout=600)
    else:
        p = subprocess.run([sys.executable, "-I", "-B", str(work / PR), "--self-test"], cwd=work, capture_output=True, text=True,
                           timeout=600)
    return p.returncode, p.stdout + p.stderr


def main():
    targets = sorted({m[2] for m in MUTANTS} | set(PY_COPY))
    before = {t: sha(ROOT / t) for t in targets}
    with tempfile.TemporaryDirectory(prefix=f"a232-mut-{os.getpid()}-", dir=tempfile.gettempdir()) as t:
        tmp = pathlib.Path(t).resolve()
        for guard in (ROOT.resolve(), PRIMARY.resolve()):
            assert guard != tmp and guard not in tmp.parents, f"사본 폴더가 저장소 안: {tmp}"
        print(f"# 사본 {tmp.name} (gettempdir 아래) · ROOT HEAD {subprocess.run(['git', '-C', str(ROOT), 'rev-parse', '--short', 'HEAD'], capture_output=True, text=True).stdout.strip()}")
        ok = True
        for kind in ("go", "py-pe", "py-pr"):
            rc, out = run(kind, tmp)
            print(f"대조군 {kind}: rc={rc} {'GREEN' if rc == 0 else 'NOT GREEN'}")
            if rc != 0:
                print(out[-3000:])
                return 2
        for name, kind, rel, old, new, want in MUTANTS:
            src = (ROOT / rel).read_text(encoding="utf-8")
            n = src.count(old)
            assert n == 1, f"{name}: 앵커가 {n}번"
            for attempt in range(REPEAT.get(name, 1)):
                rc, out = run(kind, tmp, rel, src.replace(old, new))
                wants = (want,) if isinstance(want, str) else want   # 여러 문구면 전부 있어야 기대한 실패임
                verdict = "SURVIVED" if rc == 0 else ("CAUGHT" if all(w in out for w in wants) else "ERROR")
                ok &= verdict == "CAUGHT"
                print(f"{name}{f' #{attempt + 1}' if REPEAT.get(name, 1) > 1 else ''}: rc={rc} {verdict} (기대 문구 {want!r})")
                if verdict != "CAUGHT":
                    print(out[-2000:])
    after = {t: sha(ROOT / t) for t in targets}
    print(f"작업 트리 대상 파일 sha 전후 동일 = {before == after}")
    ok &= before == after
    print(f"판정: {'ALL CAUGHT' if ok else 'NOT ALL CAUGHT'}")
    return 0 if ok else 1


if __name__ == "__main__":
    sys.exit(main())
