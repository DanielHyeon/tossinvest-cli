#!/usr/bin/env python3
# a233 V5d(사유 코드 분리 — 0 은 atr_zero · 봉 부족은 atr_unavailable) Manager 독립 변이.
# 구현자 목록(D01~D09 자리별 · H01~H03 공용 함수 · R01~R03 리포트에서 빼기)과 다른 축 여섯:
#   q1 코드 값 자체의 철자(시험이 상수 이름만 보고 글자 값을 안 보면 생존) · q2/q3/q6 계좌마다 다르게 · q4/q5 리포트에서 빼는 게 아니라 다른 줄로 잘못 보냄.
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
ns = {"__name__": "v5d_mgr"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-v5dmgr-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-v5dmgr-mut-"
CONST = 'ReasonATRZero         = "atr_zero"'
AVGEV = "\t\t\tif a.ID == AccountB {\n\t\t\t\tlog.event(a, m, p.Symbol, EventAveragingBlocked, why, \"\")\n"
LEGIF = "\t\t\tif legDue {\n\t\t\t\tlog.event(a, m, p.Symbol, EventLegBlocked, why, \"\")\n"
LEGEV = "log.event(a, m, p.Symbol, EventLegBlocked, why, \"\")"
RCASE = "\t\t\t\tcase ReasonATRUnavailable, ReasonATRZero:\n"
NCASE = "\t\t\t\tcase ReasonStopNotPositive: //"
FOLD = "\t\t\tif e.Reason == ReasonATRZero {\n\t\t\t\treturn ReasonATRUnavailable, true\n"
M = [
    ("q1", "account.go", [(CONST, CONST.replace('"atr_zero"', '"atr_zero_"'))], "코드 값의 철자를 바꿈(상수 이름은 그대로 — 글자 값 「atr_zero」 를 고정한 시험이 있어야 잡힘)"),
    ("q2", "laneb.go", [(AVGEV, AVGEV.replace("if a.ID == AccountB {", "if a.ID == AccountB && why == ReasonATRUnavailable {"))], "ATR 0 인 날 물타기 금지 기록을 안 남김(봉 부족만 남김)"),
    ("q3", "laneb.go", [(LEGIF, LEGIF.replace("if legDue {", "if legDue && (why != ReasonATRZero || a.ID == AccountB) {"))], "ATR 0 인 날 레그 건너뜀을 B 에만 남김(B-noavg 는 빠짐)"),
    ("q4", "report.go", [(RCASE, "\t\t\t\tcase ReasonATRUnavailable:\n"), (NCASE, NCASE.replace("ReasonStopNotPositive:", "ReasonStopNotPositive, ReasonATRZero:"))], "리포트 진입 줄: atr_zero 를 「ATR 결측」 이 아니라 「손절선 0 이하」 에 셈"),
    ("q5", "report.go", [(FOLD, FOLD.replace("return ReasonATRUnavailable, true", "return ReasonAvgTriggerNotBelow, true"))], "리포트 물타기 줄: atr_zero 를 「발동가 ≥ 직전 매수가」 줄에 합침"),
    ("q6", "laneb.go", [(LEGEV, 'log.event(a, m, p.Symbol, EventLegBlocked, map[bool]string{true: why, false: ReasonATRUnavailable}[a.ID == AccountB], "")')], "레그 건너뜀 사유를 B-noavg 에만 옛 코드로(두 계좌가 갈림)"),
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
