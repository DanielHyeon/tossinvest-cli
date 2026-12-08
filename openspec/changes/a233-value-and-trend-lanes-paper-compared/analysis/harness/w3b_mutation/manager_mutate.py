#!/usr/bin/env python3
# a233 W3b Manager 독립 변이 — 구현자 W2c 하네스(mutate.py)의 틀(사본 · 무변이 대조군 전후 · 앵커 1곳 · 원본 sha)을 그대로 쓰고 변이 목록만 바꿈.
# 구현자 변이(w3b_mutation/mutate.py 62건)와 겹치지 않는 자리만 고름.
# 실행: python3 -I <this> <../w2c_mutation/mutate.py> <저장소 루트> [--dry] [변이 id ...]
import os, sys

HARN, ROOT = sys.argv[1], os.path.abspath(sys.argv[2])
rest = sys.argv[3:]
DRY = "--dry" in rest
rest = [a for a in rest if a != "--dry"]
src = open(HARN, encoding="utf-8").read()
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
src = src.rstrip()[: -len("main()")]
sys.argv = [HARN, ROOT] + rest
ns = {"__name__": "mgr"}
exec(compile(src, HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-mgr-mutw3b-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-mgr-mutw3b-"

LS, AB = "logicstop.go", "assemble_laneb.go"
M = [
    ("w1", LS, [("\tcase cur.Sign() < 0:", "\tcase cur.Sign() <= 0:")], "① 최근 분기 영업이익 0 을 적자로 봄"),
    ("w2", LS, [("\t\tcase prior.Sign() > 0:", "\t\tcase prior.Sign() >= 0:")], "① 직전 4분기 합 0 을 흑자로 봄"),
    ("w3", LS, [("\t\t\t\tcase r.Cmp(logicStopCBRatioMin) < 0:", "\t\t\t\tcase r.Cmp(logicStopCBRatioMin) <= 0:")], "② 정확히 30% 는 사유 아님"),
    ("w4", LS, [("\tcase best != nil:\n", "\tcase best != nil && !undecided:\n")], "② 확정 사유가 있어도 판정 불가가 섞이면 보류(확정 사유가 이김을 깨뜨림)"),
    ("w5", LS, [("\tif !in.CBChecked {\n\t\tundecided = true\n\t} else if", "\tif !in.CBChecked {\n\t} else if")], "② 발행결정을 확인 못 했는데 사유 없음으로"),
    ("w6", LS, [("\t\t\tif r == nil {\n\t\t\t\tundecided = true\n", "\t\t\tif r == nil {\n")], "② 비율 미상 건을 사유 없음으로"),
    ("w7", AB, [("\t\tif krFiledOnOrBefore(x.FilingID, day) { //", "\t\tif true || krFiledOnOrBefore(x.FilingID, day) { //")], "단계 날짜 뒤 접수된 발행결정을 판정에 씀(미래 정보)"),
    ("w8", AB, [("\tif listed && (noData || len(sl.cb) == 0) {", "\tif listed && noData {")], "목록엔 있는데 쓸 수 있는 상세가 0건이어도 확인 끝으로"),
    ("w9", AB, [("\t\tif a.ID != AccountB && a.ID != AccountBNoAvg {", "\t\tif a.ID != AccountB {")], "B-noavg 보유 종목이 보유 예외에서 빠짐"),
    ("w10", AB, [("\t\t\tif sl.held && up.Sign() <= 0 {", "\t\t\tif up.Sign() <= 0 {")], "보유가 아닌 신규 후보에도 상승여력 0 이하 표지"),
    ("w12", AB, [("\tcase !krFiledOnOrBefore(sh.FilingID, day):", "\tcase false && !krFiledOnOrBefore(sh.FilingID, day):")], "단계 날짜 뒤 접수된 주식 총수를 씀"),
    ("w14", AB, [("\t\t\t\t\t*sl = laneBSlot{held: sl.held, whole: disclosureGapDeferred}", "\t\t\t\t\tsl.whole = \"\"")], "한도로 일부만 받은 종목을 부분 문서로 판정"),
]
ns["M"] = M

if DRY:
    bad = 0
    for mid, f, pairs, _ in M:
        s = open(os.path.join(ns["PKG"], f), encoding="utf-8").read()
        for old, _new in pairs:
            n = s.count(old)
            if n != 1:
                bad += 1
                print(f"NOT_APPLIED {mid}: {n} matches in {f}: {old[:70]!r}")
    print(f"dry: {len(M)} mutants, bad {bad}")
    sys.exit(1 if bad else 0)

ns["main"]()
