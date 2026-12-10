#!/usr/bin/env python3
# a233 T1(시험 전용 로트 — 판정 불가 연속 세기의 시장 분리 · 글자 값 "atr_zero" 고정, tasks 3.32) 구현자 변이. Manager 변이 v8 · q1 은 각자의 하네스
# (v4_mgr_mutation · v5d_mgr_mutation)를 그대로 돌리고, 여기는 그것과 다른 축:
#   t01 다른 시장의 판정 불가일이 줄을 끊음 · t02 알림 줄이 첫 시장만 · t03 atr_zero 와 atr_unavailable 값 맞바꿈 · t04 US 를 세지 않음 ·
#   t05 다른 시장의 판정된 날이 줄을 끊음.
# 틀은 공용 하네스(w2c_mutation/mutate.py — 메모리 상한 6G): 사본에서만 변이 · 무변이 대조군 앞뒤 · 앵커 1회 일치 아니면 NOT_APPLIED · 원본 sha256 불변.
# 실행: python3 -I <this> <워크트리 루트> [--dry] [변이 id ...]
import os, sys

ROOT = os.path.abspath(sys.argv[1])
HARN = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/w2c_mutation/mutate.py")
src = open(HARN, encoding="utf-8").read()
assert "MEMCAP" in src and "MemoryMax=" in src, "base harness has no memory cap — refuse to run"
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
DRY = "--dry" in sys.argv
sys.argv = [HARN, ROOT] + [a for a in sys.argv[2:] if a != "--dry"]
ns = {"__name__": "t1_mut"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-t1-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-t1-mut-"
APPEND = "\t\t\t\trun = append(run, try{l.ref.day, c})\n"


def other_breaks(cond):
    # 같은 시장 줄의 마지막 날과 지금 날 사이에 다른 시장의 신호 단계가 cond 이면 줄을 끊는 손짓(판정 변경 — 시험이 잡아야 함).
    return ("\t\t\t\tif len(run) > 0 {\n\t\t\t\t\tom := MarketUS\n\t\t\t\t\tif m == MarketUS {\n\t\t\t\t\t\tom = MarketKR\n\t\t\t\t\t}\n"
            "\t\t\t\t\tfor _, o := range r.stages(om, stageSignals) {\n"
            "\t\t\t\t\t\tif oc := o.acc.Ledger.Progress[om].Regime.Code; o.ref.day > run[len(run)-1].day && o.ref.day < l.ref.day && " + cond + " {\n"
            "\t\t\t\t\t\t\trun = nil\n\t\t\t\t\t\t}\n\t\t\t\t\t}\n\t\t\t\t}\n" + APPEND)


UNJ = "(oc == ReasonMA200Unavailable || oc == ReasonRegimeBarStale)"
ROW = "\t\trows = append(rows, row)\n"
LOOP = "\tfor _, m := range []Market{MarketKR, MarketUS} {\n\t\tvar run, last []try\n"
UNAV = 'ReasonATRUnavailable = "atr_unavailable"'
ZERO = 'ReasonATRZero         = "atr_zero"'
M = [
    ("t01", "report_v4.go", [(APPEND, other_breaks(UNJ))], "다른 시장의 판정 불가일이 그 사이에 끼면 줄을 끊음(행 (ii) 가 잡아야 함)"),
    ("t02", "report_v4.go", [(ROW, "\t\tif len(rows) == 0 {\n\t" + ROW + "\t\t}\n")], "알림 줄이 첫 시장만 찍힘(행 (iii) 이 잡아야 함)"),
    ("t03", "account.go", [(UNAV, 'ReasonATRUnavailable = "atr_zero"'), (ZERO, 'ReasonATRZero         = "atr_unavailable"')], "atr_zero 와 atr_unavailable 값 맞바꿈"),
    ("t04", "report_v4.go", [(LOOP, LOOP.replace("{MarketKR, MarketUS}", "{MarketKR}"))], "판정 불가 연속을 KR 만 셈(행 (iii) 이 잡아야 함)"),
    ("t05", "report_v4.go", [(APPEND, other_breaks("!" + UNJ))], "다른 시장의 판정된 날이 그 사이에 끼면 줄을 끊음"),
]
ns["M"] = M
if DRY:
    bad = 0
    for mid, f, reps, _ in M:
        s = open(os.path.join(ROOT, "tools/a233-lane-paper-compare", f), encoding="utf-8").read()
        for a, b in reps:
            if s.count(a) != 1 or a == b:
                bad += 1
                print("ANCHOR", mid, s.count(a), repr(a[:70]))
    print("dry: 변이", len(M), "· 앵커 어긋남", bad)
    sys.exit(1 if bad else 0)
ns["main"]()
