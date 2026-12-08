#!/usr/bin/env python3
# a233 V3 Manager 독립 변이 — 구현자 W2c 하네스(mutate.py)의 틀(사본 · 무변이 대조군 전후 · 앵커 1곳 · 원본 sha)을 그대로 쓰고 변이 목록만 바꿈.
# 구현자 변이(v3_mutation/mutate.py)와 겹치지 않는 자리만 고름.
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
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-mgr-mutv3-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-mgr-mutv3-"

AC, RU, LA, LB = "account.go", "rules.go", "lanea.go", "laneb.go"
M = [
    ("v1", AC, [("\tif qty.IsInt() {\n\t\tunit = ratio(\"1\")", "\tif false {\n\t\tunit = ratio(\"1\")")], "절반: 정수 주도 0.01주 단위로 내림(1주 → 0.5주 매도)"),
    ("v2", AC, [("\tif h := floorTo(quo(qty, ratio(\"2\")), unit); h.Sign() > 0 {", "\tif h := floorTo(quo(qty, ratio(\"2\")), unit); h.Sign() >= 0 {")], "절반: 내림 0 이어도 전량으로 안 바꿈(수량 0 매도)"),
    ("v3", AC, [("\tif f := mul(atrFloorRatio, price); f.Cmp(atr) > 0 {", "\tif f := mul(atrFloorRatio, price); f.Cmp(atr) < 0 {")], "ATR_eff 를 max 가 아니라 min 으로"),
    ("v4", RU, [("\tif mul(stopATRMult, atr).Cmp(mul(maxStopPctOfPrice, closeD)) > 0 {", "\tif mul(stopATRMult, atr).Cmp(mul(maxStopPctOfPrice, closeD)) >= 0 {")], "3 ATR = 정확히 25% 도 진입 금지"),
    ("v5", RU, [("\tatr = effATR(atr, closeD)\n", "\t_ = effATR(atr, closeD)\n")], "진입 ATR 에 하한 미적용"),
    ("v6", LB, [("mul(avgATRMult, effATR(atr, closeD))", "mul(avgATRMult, atr)")], "물타기 발동가에 하한 미적용"),
    ("v7", AC, [("\tbaseQty := p.LadderBase\n\tif baseQty == \"\" {", "\tbaseQty := p.LadderBase\n\tif true {")], "사다리 분모를 저장값이 아니라 매번 현재 보유로"),
    ("v8", AC, [("\t\t\tacc.Sub(acc, qty) //", "\t\t\tacc.SetInt64(0) //")], "판 뒤 누적 나머지를 버림"),
    ("v9", AC, [("a.Positions[j].SellSteps, a.Positions[j].LadderBase = k, baseQty", "a.Positions[j].SellSteps, a.Positions[j].LadderBase = k, a.Positions[j].Qty")], "ladder_base 를 단계마다 현재 보유로 덮어씀"),
    ("v10", AC, [("a.Positions[j].SellSteps == laneBSteps && !a.Positions[j].LadderExhausted && bar.high", "a.Positions[j].SellSteps == laneBSteps && bar.high")], "사다리 소진 사유를 분봉마다 남김"),
    ("v11", AC, [("bar.high.Cmp(level(laneBSteps+1)) >= 0 {", "bar.high.Cmp(level(laneBSteps)) >= 0 {")], "사다리 소진을 8단계가 아니라 7단계 가격에서 남김"),
    ("v12", LA, [("\t\t\tif full {\n\t\t\t\treason += \":\" + TradeReasonHalfUnavailable", "\t\t\tif full && false {\n\t\t\t\treason += \":\" + TradeReasonHalfUnavailable")], "60일선 전량 매도에 사유 꼬리 없음"),
    ("v13", AC, [("\t\t\tif acc.Cmp(qtyUnit[p.Market]) >= 0 {", "\t\t\tif false && acc.Cmp(qtyUnit[p.Market]) >= 0 {")], "원장 읽기: 누적분 1 단위 이상을 받아 줌"),
    ("v14", AC, [("\t\t\tif (p.SellSteps > 0) != (p.LadderBase != \"\") || p.SellSteps == 0", "\t\t\tif p.SellSteps == 0")], "원장 읽기: 단계 번호만 있고 시작값 없는 원장을 받아 줌"),
    ("v15", AC, [("\tfor k := p.SellSteps + 1; k <= laneBSteps; k++ {", "\tfor k := max(p.SellSteps, 1); k <= laneBSteps; k++ {")], "같은 단계 재판정에 다시 누적"),
    ("v16", AC, [("\tshare := quo(mustRat(baseQty), big.NewRat(int64(laneBSteps), 1))", "\tshare := floorTo(quo(mustRat(baseQty), big.NewRat(int64(laneBSteps), 1)), ratio(\"0.0001\"))")], "단계 몫을 소수 4자리로 내림(v9 참조 구현의 round(accum,4) 계열 — 4주 사다리가 4번째 주를 못 팖)"),
    ("v17", LA, [("\t\t\thalf, full := halfQty(qty)\n", "\t\t\thalf, full := ceilTo(quo(qty, ratio(\"2\")), qtyUnit[m]), false\n")], "60일선 절반을 옛 올림으로"),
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
