#!/usr/bin/env python3
# a233 V3 자기 변이 하네스 — V2 하네스(../v2_mutation/mutate.py)와 같은 방식: W2c 구현자 하네스(../w2c_mutation/mutate.py)의 틀을 그대로 씀.
# 사본 tools/a233-v3-mut-<pid>/ 에서만 변이 · 무변이 대조군 처음과 끝 GREEN · 앵커가 정확히 한 곳이 아니면 NOT_APPLIED ·
# 원본 패키지 sha256 전후 대조 · 한 번에 한 판 · 끝나면 사본 삭제 · -trimpath 안 씀. 변이 목록과 사본 이름만 바꿈.
# 실행: python3 -I <this> <저장소 루트> [변이 id ...] [--dry]
# 실호출 0: 시험은 코드로 만든 입력 · 가짜 전송 · 가짜 시계만 씀.
import os, sys

HERE = os.path.dirname(os.path.abspath(__file__))
HARN = os.path.join(HERE, "..", "w2c_mutation", "mutate.py")
ROOT = os.path.abspath(sys.argv[1])
rest = [a for a in sys.argv[2:] if a != "--dry"]
DRY = "--dry" in sys.argv[2:]
src = open(HARN, encoding="utf-8").read()
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
sys.argv = [HARN, ROOT] + rest
ns = {"__name__": "v3"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-v3-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-v3-mut-"

AC, LA, LB, RU = "account.go", "lanea.go", "laneb.go", "rules.go"
# D10 83(v9) 규칙에 맞춘 앵커 — 옛 D10 82 앵커(목표 1/2 수량 0 사유 · 상한 없는 단계 반복)는 코드가 바뀌어 다시 씀.
HQ_UNIT = "\tunit := halfFracUnit\n"
HQ_INT = "\tif qty.IsInt() {\n\t\tunit = ratio(\"1\")\n"
HQ_H = "\tif h := floorTo(quo(qty, ratio(\"2\")), unit); h.Sign() > 0 {\n"
HQ_FULL = "\treturn qty, true\n"
TA_HALF = "\t\thalf, full := halfQty(mustRat(p.Qty))\n"
TA_FULL = "\t\tif full {\n\t\t\treason = \"target_full:\" + TradeReasonHalfUnavailable\n"
TA_HIT = "\t\t\ta.Positions[j].TargetHit = true\n"
MA_HALF = "\t\t\thalf, full := halfQty(qty)\n"
MA_FULL = "\t\t\tif full {\n\t\t\t\treason += \":\" + TradeReasonHalfUnavailable\n"
BASE = "\tbaseQty := p.LadderBase\n"
SHARE = "\tshare := quo(mustRat(baseQty), big.NewRat(int64(laneBSteps), 1))\n"
LOOP = "\tfor k := p.SellSteps + 1; k <= laneBSteps; k++ {\n"
STEP_SET = "\t\ta.Positions[j].SellSteps, a.Positions[j].LadderBase = k, baseQty\n\t\tqty := floorTo(acc, qtyUnit[m])\n\t\tif qty.Sign() > 0 {\n"
ADD = "\t\tacc.Add(acc, share)\n"
EXH = "ok && a.Positions[j].SellSteps == laneBSteps && !a.Positions[j].LadderExhausted && bar.high.Cmp(level(laneBSteps+1)) >= 0 {\n"
EXH_SET = "\t\ta.Positions[j].LadderExhausted = true\n"
EXH_EV = "\t\tlog.event(a, m, symbol, EventHeld, ReasonLadderExhausted, \"\")\n"
CR_ACC = "\t\t\tif acc.Cmp(qtyUnit[p.Market]) >= 0 {\n"
CR_ERR = "\t\t\tacc, err := parseAccum(p.StepAccumQty)\n\t\t\tif err != nil {\n"
CR_BASE = "\t\t\tif p.LadderBase != \"\" {\n"
CR_STEPS = "\t\t\tif p.SellSteps < 0 || p.SellSteps > laneBSteps {\n"
CR_A = "\t\t\tif a.ID == AccountA && (p.StepAccumQty != \"\" || p.LadderBase != \"\" || p.SellSteps != 0 || p.LadderExhausted) {\n"
CR_INC = "\t\t\tif (p.SellSteps > 0) != (p.LadderBase != \"\") || p.SellSteps == 0 && p.StepAccumQty != \"\" || p.LadderExhausted && p.SellSteps != laneBSteps {\n"
CR_UNIT = "\t\t\t\tif floorTo(b, qtyUnit[p.Market]).Cmp(b) != 0 {\n"
EFF = "\tif f := mul(atrFloorRatio, price); f.Cmp(atr) > 0 {\n\t\treturn f\n"
EN_EFF = "\tatr = effATR(atr, closeD)\n"
EN_CAP = "\tif mul(stopATRMult, atr).Cmp(mul(maxStopPctOfPrice, closeD)) > 0 {\n\t\treturn nil, ReasonStopTooWide\n"
EN_SNP = "\tif _, ok := stopLine(m, closeD, atr); !ok {\n"
EN_ZERO = "\tif !ok || atr.Sign() <= 0 {\n"
ORDER_A = ("\t\tif why != \"\" {\n\t\t\tlog.event(a, m, sig.Symbol, EventNotHeld, why, \"\")\n\t\t\tcontinue\n\t\t}\n"
           "\t\tif newCount == newBuysPerDay {\n\t\t\tlog.event(a, m, sig.Symbol, EventNotHeld, \"daily_new_buy_limit\", \"\")\n\t\t\tcontinue\n\t\t}\n")
ORDER_A_SW = ("\t\tif newCount == newBuysPerDay {\n\t\t\tlog.event(a, m, sig.Symbol, EventNotHeld, \"daily_new_buy_limit\", \"\")\n\t\t\tcontinue\n\t\t}\n"
              "\t\tif why != \"\" {\n\t\t\tlog.event(a, m, sig.Symbol, EventNotHeld, why, \"\")\n\t\t\tcontinue\n\t\t}\n")
TRIG = "mul(avgATRMult, effATR(atr, closeD))"
GUARD = "trig.Cmp(mustRat(p.LastBuyPrice)) >= 0 {"
GEV = "\t\t\t\tlog.event(a, m, p.Symbol, EventAveragingBlocked, ReasonAvgTriggerNotBelow, \"\")\n\t\t\t}\n"

M = [
    # --- 1. 절반 매도 → 0 이면 전량(D10 83 1번) ---
    ("H1", AC, [(HQ_UNIT, "\tunit := qtyUnit[MarketUS]\n")], "소수 주 절반을 0.01 대신 0.0001 주로 내림 → US 0.1100 → 0.0550"),
    ("H2", AC, [(HQ_INT, "\tif false {\n\t\tunit = ratio(\"1\")\n")], "정수 주도 0.01 단위 → 5주 → 2.5주"),
    ("H3", AC, [(HQ_H, HQ_H.replace("floorTo", "ceilTo"))], "절반 내림 → 올림(60% 규칙)"),
    ("H4", AC, [(HQ_H, HQ_H.replace("h.Sign() > 0", "h.Sign() >= 0"))], "절반 0 도 돌려줌 → 수량 0 매도"),
    ("H5", AC, [(HQ_FULL, "\treturn new(big.Rat), true\n")], "절반 0 이면 전량 대신 0(옛 「매도 없음」)"),
    ("H6", AC, [(TA_HALF, "\t\thalf, full := mustRat(p.Qty), true\n")], "목표에서 늘 전량"),
    ("H7", AC, [(TA_FULL, TA_FULL.replace("if full {", "if full && false {"))], "목표 전량 사유(target_full:half_unavailable) 미표기"),
    ("H8", AC, [(TA_HIT, "\t\t\t_ = j\n")], "목표 체결 뒤 TargetHit 미설정 → 다음 분봉에 또 팖"),
    ("H9", LA, [(MA_HALF, "\t\t\thalf, full := qty, false\n")], "60일선 이탈 늘 전량(절반 아님)"),
    ("H10", LA, [(MA_FULL, MA_FULL.replace("if full {", "if full && false {"))], "60일선 전량 사유 미표기"),
    # --- 2. 사다리 — ladder_base 분모 · 상한 7 · 소진 1회(D10 83 2번) ---
    ("L1", AC, [(BASE, "\tbaseQty := p.Qty\n")], "분모를 저장한 ladder_base 대신 현재 보유"),
    ("L2", AC, [(STEP_SET, STEP_SET.replace("a.Positions[j].SellSteps, a.Positions[j].LadderBase = k, baseQty", "a.Positions[j].SellSteps = k"))], "ladder_base 저장 누락"),
    ("L3", AC, [(LOOP, LOOP.replace("k <= laneBSteps", "k <= laneBSteps+1"))], "단계 상한 7 → 8"),
    ("L4", AC, [(LOOP, LOOP.replace("k <= laneBSteps", "k <= 100"))], "단계 상한 삭제(무한 청산)"),
    ("L5", AC, [(SHARE, SHARE.replace("int64(laneBSteps)", "int64(laneBSteps+1)"))], "단계 몫 base/7 → base/8"),
    ("L6", AC, [(STEP_SET, "\t\ta.Positions[j].LadderBase = baseQty\n\t\tqty := floorTo(acc, qtyUnit[m])\n\t\tif qty.Sign() > 0 {\n\t\t\ta.Positions[j].SellSteps = k\n")],
     "판 단계에서만 단계 번호 기록 → 같은 단계 두 번 가산"),
    ("L7", AC, [(ADD, "\t\tacc.Add(acc, add(share, share))\n")], "단계마다 두 번 가산"),
    ("L8", AC, [("\t\t\tacc.Sub(acc, qty) //", "\t\t\tacc.SetInt64(0) //")], "판 뒤 누적분 0 으로(나머지 버림)"),
    ("L9", AC, [(STEP_SET, STEP_SET.replace("qty := floorTo(acc", "qty := ceilTo(acc"))], "누적분 내림 → 올림"),
    ("L10", AC, [("\t\t\ta.Positions[j].StepAccumQty = acc.RatString()\n", "\t\t\t_ = j\n")], "누적분 저장 누락"),
    ("L11", AC, [("\tacc, err := parseAccum(p.StepAccumQty)\n\tif err != nil {\n\t\treturn nil, err\n", "\tacc, err := parseAccum(\"\")\n\tif err != nil {\n\t\treturn nil, err\n")], "저장한 누적분을 안 읽음"),
    ("L12", AC, [("\tqty = minRat(qty, held)\n", "")], "sellFill 보유 상한 삭제 → 보유보다 많이 팖"),
    ("L13", AC, [(EXH_SET, "")], "소진 표시 미설정 → 분봉마다 소진 사유"),
    ("L14", AC, [(EXH_EV, "")], "소진 사유 미기록"),
    ("L15", AC, [(EXH, EXH.replace("level(laneBSteps+1)", "level(laneBSteps)"))], "소진 기준을 8단계 대신 7단계 가격"),
    ("L16", AC, [(EXH, EXH.replace("!a.Positions[j].LadderExhausted && ", ""))], "소진 표시를 안 봄 → 분봉마다 사유"),
    ("L17", AC, [("\tlaneBSteps    = 7 ", "\tlaneBSteps    = 6 ")], "단계 상수 7 → 6"),
    # gstack 리뷰 3회차(testing): fillDay 가 실제 하루 기록 대신 버리는 기록을 넘김 → 소진 사건이 리포트 · 원장 기록에서 사라짐.
    ("L18", "account_day.go", [("\t\t\tts, err := a.takeProfitAt(m, sym, bar, log)\n", "\t\t\tts, err := a.takeProfitAt(m, sym, bar, &DayLog{Trades: map[string][]Trade{}})\n")],
     "fillDay 가 takeProfitAt 에 버리는 DayLog 를 넘김"),
    # --- 3. 원장 검사(CheckRecords · parseAccum) ---
    ("R1", AC, [(CR_ACC, CR_ACC.replace(">= 0", "> 0"))], "누적분 = 1 단위를 허용"),
    ("R2", AC, [(CR_ACC, "\t\t\tif _ = acc; false {\n")], "누적분 < 1 단위 검사 삭제"),
    ("R3", AC, [(CR_ERR, CR_ERR.replace("if err != nil {", "if false && err != nil {"))], "누적분 값 오류 무시"),
    ("R4", AC, [(CR_BASE, "\t\t\tif false {\n")], "ladder_base 값 검사 삭제"),
    ("R5", AC, [(CR_STEPS, CR_STEPS.replace("p.SellSteps < 0 || ", ""))], "sell_steps 음수 허용"),
    ("R6", AC, [(CR_STEPS, CR_STEPS.replace("p.SellSteps > laneBSteps", "p.SellSteps > laneBSteps+1"))], "sell_steps 8 허용"),
    ("R7", AC, [(CR_A, CR_A.replace("p.StepAccumQty != \"\" || ", ""))], "레인 A 의 step_accum_qty 허용"),
    ("R8", AC, [(CR_A, CR_A.replace("p.LadderBase != \"\" || ", ""))], "레인 A 의 ladder_base 허용"),
    ("R9", AC, [(CR_A, CR_A.replace("p.SellSteps != 0 || ", ""))], "레인 A 의 sell_steps 허용"),
    ("R10", AC, [(CR_A, CR_A.replace(" || p.LadderExhausted)", ")"))], "레인 A 의 ladder_exhausted 허용"),
    ("R11", AC, [("\tif !plainDecimal.MatchString(v) && !atrFraction.MatchString(v) {\n\t\treturn nil, fmt.Errorf(\"a233: bad step_accum_qty", "\tif false {\n\t\treturn nil, fmt.Errorf(\"a233: bad step_accum_qty")], "parseAccum 모양 검사 삭제(음수 · 지수 표기)"),
    # gstack 리뷰 2회차(adversarial #2 · #4)로 더한 원장 검사 — 사다리 기록끼리 어긋남 · 시작값 수량 단위.
    ("R12", AC, [(CR_INC, CR_INC.replace("(p.SellSteps > 0) != (p.LadderBase != \"\") || ", ""))], "V3 전 원장(단계 번호만 · 시작값 없음) · 시작값만 있는 원장 허용"),
    ("R13", AC, [(CR_INC, CR_INC.replace("p.SellSteps == 0 && p.StepAccumQty != \"\" || ", ""))], "단계 0 의 누적분 허용"),
    ("R14", AC, [(CR_INC, CR_INC.replace(" || p.LadderExhausted && p.SellSteps != laneBSteps", ""))], "7단계 전 소진 표시 허용"),
    ("R15", AC, [(CR_UNIT, CR_UNIT.replace("if floorTo(", "if false && floorTo("))], "사다리 시작값 수량 단위 검사 삭제(KR 2.5주)"),
    # --- 4. ATR 하한 · 상한(D10 83 3번) ---
    ("A1", AC, [(EFF, EFF.replace("f.Cmp(atr) > 0", "f.Cmp(atr) < 0"))], "ATR_eff = max → min"),
    ("A2", AC, [(EFF, EFF.replace("\t\treturn f\n", "\t\treturn atr\n"))], "하한 무시(ATR14 그대로)"),
    ("A3", AC, [("atrFloorRatio     = ratio(\"0.0266667\")", "atrFloorRatio     = ratio(\"0.0267\")")], "하한 비율 0.0266667 → 0.0267(본문 표)"),
    ("A4", RU, [(EN_EFF, "")], "진입 ATR 에 하한 미적용(Order.ATR = ATR14)"),
    ("A5", RU, [(EN_CAP, EN_CAP.replace(") > 0 {", ") >= 0 {"))], "상한 경계: 3 ATR = 25% 도 거절"),
    ("A6", RU, [(EN_CAP, EN_CAP.replace("\tif mul(", "\tif false && mul("))], "상한 검사 삭제"),
    ("A7", AC, [("maxStopPctOfPrice = ratio(\"0.25\")", "maxStopPctOfPrice = ratio(\"0.26\")")], "상한 25% → 26%"),
    ("A8", RU, [(EN_CAP, EN_CAP.replace("ReasonStopTooWide", "ReasonStopNotPositive"))], "상한 사유를 stop_not_positive 로"),
    ("A9", RU, [(EN_SNP, "\tif false {\n")], "stop_not_positive 갈래 삭제(상한 뒤 남은 가드 — 1 가격 단위 미만 종가)"),
    ("A10", RU, [(EN_ZERO, "\tif !ok {\n")], "ATR 0 을 결측 대신 하한으로 채움"),
    ("A11", LA, [(ORDER_A, ORDER_A_SW)], "레인 A: 상한 · 결측 사유를 하루 2건 한도 뒤로"),
    ("A12", LB, [(ORDER_A, ORDER_A_SW)], "레인 B: 상한 · 결측 사유를 하루 2건 한도 뒤로"),
    # --- 5. 물타기 발동가(ATR_eff · 가드) ---
    ("G1", LB, [(TRIG, "mul(avgATRMult, atr)")], "발동가에 하한 미적용(ATR14)"),
    ("G2", LB, [(GUARD, GUARD.replace(">= 0", "> 0"))], "가드 경계: 발동가 = 직전 매수가 통과"),
    ("G3", LB, [(GUARD, "false {")], "가드 삭제"),
    ("G4", LB, [("\t\t\tif a.ID == AccountB {\n" + GEV, "\t\t\tif true {\n" + GEV)], "가드 사유를 B-noavg 에도"),
    ("G5", LB, [(GEV, GEV + "\t\t\tcontinue\n")], "가드 뒤 레그 판정 건너뜀"),
    ("G6", LB, [(GUARD, GUARD.replace("p.LastBuyPrice", "p.AvgPrice"))], "가드 기준을 평단으로"),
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
