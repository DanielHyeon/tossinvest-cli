#!/usr/bin/env python3
# a233 V2 Manager 독립 변이 — 구현자 W2c 하네스(mutate.py)의 틀(사본 · 무변이 대조군 전후 · 앵커 1곳 · 원본 sha)을 그대로 쓰고 변이 목록만 바꿈.
# 구현자 변이(v2_mutation/mutate.py)와 겹치지 않는 자리만 고름.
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
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-mgr-mutv2-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-mgr-mutv2-"

AC, LA, LB, RP = "account.go", "lanea.go", "laneb.go", "report.go"
GATE = "\t\tif why != \"\" {\n\t\t\tlog.event(a, m, sig.Symbol, EventNotHeld, why, \"\")\n\t\t\tcontinue\n\t\t}\n\t\tif newCount == newBuysPerDay {"
GATE_M = GATE.replace("\t\t\tcontinue\n", "\t\t\tnewCount++\n\t\t\tcontinue\n", 1)

M = [
    ("k1", LA, [("\tif h.Cmp(fill) <= 0 {", "\tif h.Cmp(fill) < 0 {")], "52주 고가 = 첫 매입가(같음)일 때 경계를 안 탐 → 목표가 = 진입가"),
    ("k3", AC, [("\tt.Level = p.StopPrice\n", "\tt.Level = t.Price\n")], "손절 체결의 규칙 값(level)에 손절선 대신 체결가를 적음(갭 하락 체결에서 다름)"),
    ("k6a", LA, [(GATE, GATE_M)], "레인 A: ATR 결측으로 못 사는 후보가 하루 2건 한도를 차지"),
    ("k6b", LB, [(GATE, GATE_M)], "레인 B: ATR 결측으로 못 사는 후보가 하루 2건 한도를 차지"),
    ("k7a", LA, [("ATR: atr.RatString(), SignalDate: c.in.Date})", "ATR: atr.FloatString(2), SignalDate: c.in.Date})")], "레인 A: 주문에 싣는 진입 ATR 을 소수 둘째 자리로 반올림(정밀도 손실)"),
    ("k7b", LB, [("New: true, Leg: 1, ATR: atr.RatString(), SignalDate: c.in.Date})", "New: true, Leg: 1, ATR: atr.FloatString(2), SignalDate: c.in.Date})")], "레인 B: 주문에 싣는 진입 ATR 을 소수 둘째 자리로 반올림"),
    ("k9", AC, [("\tif !ok || r.Sign() <= 0 {\n\t\treturn nil, fmt.Errorf(\"a233: %s must be a positive number", "\tif !ok || r.Sign() < 0 {\n\t\treturn nil, fmt.Errorf(\"a233: %s must be a positive number")], "진입 ATR 0 을 원장 검증이 받음"),
    ("k11", AC, [("\t\tt.Level = p.Target\n", "")], "목표 익절 체결에 규칙 값을 안 적음"),
    ("k12", AC, [("\t\tt.Level = fmtPrice(m, level)\n", "")], "분할 매도 체결에 규칙 값을 안 적음"),
    ("k14", RP, [("\t\t\t\tif e.Kind == EventNotHeld && e.Reason == ReasonATRUnavailable {", "\t\t\t\tif e.Reason == ReasonATRUnavailable {")], "리포트가 물타기 금지(averaging_blocked)의 ATR 결측도 진입 결측으로 셈"),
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
