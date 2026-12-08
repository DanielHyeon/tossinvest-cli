#!/usr/bin/env python3
# a233 V1 Manager 독립 변이 — 구현자 W2c 하네스(mutate.py)의 틀(사본 · 무변이 대조군 전후 · 앵커 1곳 · 원본 sha)을 그대로 쓰고 변이 목록만 바꿈.
# 구현자 변이 31(v1_mutation/mutate.py)과 겹치지 않는 자리만 고름.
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
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-mgr-mutv1-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-mgr-mutv1-"

LB, RU, AC = "laneb.go", "rules.go", "account.go"
QTY = "ceilTo(mul(mustRat(p.LastBuyQty), avgQtyRatio), qtyUnit[m])"

M = [
    ("m1", LB, [("\t\tif atr, ok := atr14(s); !ok {", "\t\tif atr, ok := atr14(s[:len(s)-1]); !ok {")],
     "ATR 을 신호일 D 봉 없이(D-1 까지) 계산 — 「당일 ATR14」 가 고정돼 있는지"),
    ("m2", RU, [("\t\ttr := sub(b.high, b.low)\n", "\t\ttr := new(big.Rat)\n")], "TR 에서 고가 − 저가 항 삭제"),
    ("m4", RU, [("\tif len(s) < atrWindow+1 {", "\tif len(s) <= atrWindow+1 {")], "봉 정확히 15개를 결측으로(경계)"),
    ("m7", AC, [("\tswitch sub(x, f).Cmp(quo(unit, ratio(\"2\"))) {", "\tswitch sub(x, f).Cmp(ratio(\"0.5\")) {")],
     "반 판정을 단위와 무관한 0.5 로(단위 0.01 에서 틀림)"),
    ("m8", AC, [("\t\tif quo(f, unit).Num().Bit(0) == 1 {", "\t\tif f.Num().Bit(0) == 1 {")], "짝홀을 배수가 아니라 값의 분자로 봄(단위 0.01 에서 틀림)"),
    ("m9", LB, [("\t\t} else if closeD.Cmp(roundHalfEven(", "\t\t} else if s[len(s)-1].low.Cmp(roundHalfEven(")], "발동을 종가 대신 저가로 잼"),
    ("m10", LB, [(QTY, QTY.replace("p.LastBuyQty", "p.Qty"))], "수량 기준을 직전 차수 수량 대신 총 보유 수량으로"),
    ("m12", LB, [("EventAveragingBlocked, \"atr_unavailable\", \"\")", "EventAveragingBlocked, \"atr_missing\", \"\")")], "결측 사유 문자열을 바꿈"),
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
