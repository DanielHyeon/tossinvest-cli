#!/usr/bin/env python3
# a233 V2 자기 변이 하네스 — W2c 구현자 하네스(../w2c_mutation/mutate.py)의 틀을 그대로 씀(V1 v1_mutation 과 같은 방식):
# 사본 tools/a233-v2-mut-<pid>/ 에서만 변이 · 무변이 대조군 처음과 끝 GREEN · 앵커가 정확히 한 곳이 아니면 NOT_APPLIED ·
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
ns = {"__name__": "v2"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-v2-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-v2-mut-"

AC, LA, LB, RU, RP = "account.go", "lanea.go", "laneb.go", "rules.go", "report.go"
AD = "account_day.go"
LADDER = "level := roundHalfEven(add(avg, mul(atr, big.NewRat(int64(k), 1))), priceUnit[m])"
TARGET = "up := roundHalfEven(add(fill, mul(targetATRMult, atr)), priceUnit[m])"
# 리뷰 뒤 진입 블록: 일봉 사유(daily_missing 등)를 먼저 남기고, 일봉이 있을 때만 entryATR 을 부름.
ENTRY = "\t\ts, why := c.seriesAt(sig.Symbol)\n\t\tvar atr *big.Rat\n"
ENTRY_SUB = "\t\ts, _ := parseSeries(m, c.in.Daily[sig.Symbol])\n\t\twhy := \"\"\n\t\tvar atr *big.Rat\n"
MISS = "\t\t\tatr, why = entryATR(m, s)\n\t\t}\n\t\tif why != \"\" {\n\t\t\tlog.event(a, m, sig.Symbol, EventNotHeld, why, \"\")\n\t\t\tcontinue\n\t\t}\n"
MISS_SUB = "\t\t\tatr, why = entryATR(m, s)\n\t\t}\n\t\tif why != \"\" {\n\t\t\tatr = ratio(\"1\")\n\t\t}\n"
WHYGUARD = "\t\tif why == \"\" { // 일봉이 없으면"
HELD = "\t\tcloseD := s[len(s)-1].close\n\t\tif atr, ok := atr14(s); !ok {\n"


def held_rewrite(field_expr):
    # 레인 B 보유 종목 평가(신호 단계)에서 그날 ATR14 로 포지션 필드를 다시 씀 — 「진입 때 한 번」 위반 변이.
    return ("\t\tif t, ok := atr14(s); ok {\n\t\t\tfor i := range a.Positions {\n\t\t\t\tif a.Positions[i].Market == m && a.Positions[i].Symbol == p.Symbol {\n"
            + field_expr + "\t\t\t\t}\n\t\t\t}\n\t\t}\n" + HELD)


M = [
    # --- 손절선 ---
    ("S01", AC, [("\tstop := mustRat(p.StopPrice)\n", "\tstop, _ := stopLine(m, mustRat(p.AvgPrice), mustATR(p.EntryATR))\n")],
     "손절선을 현재 평단 기준으로(평단 − 3 × 진입 ATR) → 물타기 뒤 손절 · 사람 ③ 시험"),
    ("S02", LB, [(HELD, held_rewrite("\t\t\t\t\tif st, ok := stopLine(m, mustRat(a.Positions[i].EntryPrice), t); ok {\n\t\t\t\t\t\ta.Positions[i].StopPrice = fmtPrice(m, st)\n\t\t\t\t\t}\n"))],
     "손절선을 그날 ATR14 로 다시 계산(레인 B 신호 단계) → 사람 ② 시험"),
    ("S03", AC, [("\tp := &a.Positions[i]\n\toldQty := mustRat(p.Qty)\n",
                  "\tp := &a.Positions[i]\n\tif st, ok := stopLine(m, px, mustATR(p.EntryATR)); ok {\n\t\tp.StopPrice = fmtPrice(m, st)\n\t}\n\toldQty := mustRat(p.Qty)\n")],
     "추가 매수(차수 · 레그 · 물타기)가 손절선을 그 체결가 기준으로 바꿈 → 추가 매수 시험"),
    ("S04", AC, [("stopATRMult   = ratio(\"3\")", "stopATRMult   = ratio(\"2\")")], "손절 배수 3 → 2"),
    ("S05", AC, [("stopATRMult   = ratio(\"3\")", "stopATRMult   = ratio(\"4\")")], "손절 배수 3 → 4"),
    ("S06", AC, [("\tif !ok {\n\t\treturn Position{}, \"\", fmt.Errorf(\"a233: account %s opens %s with a stop line at or below zero",
                  "\t_, _ = stop, ok\n\tif false {\n\t\treturn Position{}, \"\", fmt.Errorf(\"a233: account %s opens %s with a stop line at or below zero"),
                 ("\t\tEntryPrice: price, EntryATR: atr.RatString(), StopPrice: fmtPrice(m, stop)}", "\t\tEntryPrice: price, EntryATR: atr.RatString(), StopPrice: \"0\"}")],
     "체결 때 손절선 ≤ 0 이어도 포지션을 엶(손절 0) → openPosition 가드 시험"),
    ("S07", RU, [("\tif _, ok := stopLine(m, s[len(s)-1].close, atr); !ok {\n\t\treturn nil, ReasonStopNotPositive\n\t}\n", "")],
     "신호 단계 종가 기준 손절선 ≤ 0 검사 삭제 → stop_not_positive 시험"),
    # --- 레인 A 목표가 ---
    ("G01", LA, [("\tif h.Cmp(fill) <= 0 {\n\t\treturn fmtPrice(m, up), TradeReasonHigh52BelowEntry\n\t}\n", "")],
     "52주 고가 ≤ 진입가 경계 삭제(min 그대로) → 100 · 52주 90 → 110 행"),
    ("G02", LA, [("minRat(h, up)", "func() *big.Rat {\n\t\tif h.Cmp(up) > 0 {\n\t\t\treturn h\n\t\t}\n\t\treturn up\n\t}()")],
     "목표가 min → max → 회신 벡터 236,571 행"),
    ("G03", AC, [("targetATRMult = ratio(\"2\")", "targetATRMult = ratio(\"3\")")], "목표 배수 2 → 3"),
    ("G04", AC, [("\tp := &a.Positions[i]\n\toldQty := mustRat(p.Qty)\n",
                  "\tp := &a.Positions[i]\n\tif laneOf(a.ID) == \"A\" {\n\t\tp.Target, _ = laneATarget(m, o.High52, px, mustATR(p.EntryATR))\n\t}\n\toldQty := mustRat(p.Qty)\n")],
     "추가 매수(2 · 3차)가 목표가를 그 체결가로 다시 정함 → 추가 매수 시험"),
    ("G05", LA, [(TARGET, TARGET.replace("roundHalfEven(", "ceilTo(", 1))], "목표가 맞춤 half-even → 올림"),
    # --- 레인 B 분할 매도 단계 ---
    ("L01", LB, [(HELD, held_rewrite("\t\t\t\t\ta.Positions[i].EntryATR = t.RatString()\n"))],
     "단계 폭을 그날 ATR14 로(신호 단계가 진입 ATR 을 덮어씀) → 사람 ② 시험"),
    ("L02", AC, [(LADDER, LADDER.replace("add(avg,", "add(func() *big.Rat { _ = avg; return mustRat(p.EntryPrice) }(),", 1))], "단계 기준을 현재 평단 대신 첫 진입가로 → 평단 하향 시험"),
    ("L03", AC, [(LADDER, LADDER.replace("roundHalfEven(", "ceilTo(", 1))], "단계 맞춤 half-even → 올림"),
    ("L04", AC, [(LADDER, LADDER.replace("roundHalfEven(", "floorTo(", 1))], "단계 맞춤 half-even → 내림"),
    ("L05", AC, [("\tif p.Tranches > 0 {\n\t\ttail = ", "\tif p.Tranches >= 0 {\n\t\ttail = ")], "평단 하향 표지를 물타기 없는 포지션에도"),
    ("L06", AC, [("\tif p.Tranches > 0 {\n\t\ttail = ", "\tif false {\n\t\ttail = ")], "평단 하향 표지 삭제"),
    # --- 진입 ATR ---
    ("E01", LA, [(ENTRY, ENTRY_SUB)], "레인 A 진입 ATR 에 체결일(D+1) 봉 포함"),
    ("E02", LB, [(ENTRY, ENTRY_SUB)], "레인 B 진입 ATR 에 체결일(D+1) 봉 포함"),
    ("E03", LA, [(MISS, MISS_SUB)], "레인 A: ATR 결측 · 손절선 ≤ 0 이어도 진입 주문(ATR 1 로 대체)"),
    ("E04", LB, [(MISS, MISS_SUB)], "레인 B: ATR 결측 · 손절선 ≤ 0 이어도 레그 1 주문(ATR 1 로 대체)"),
    ("E06", LA, [(WHYGUARD, "\t\tif true { // 일봉이 없으면")], "레인 A: 일봉 사유(daily_missing 등)를 entryATR 사유로 덮어씀(리뷰 adversarial #7)"),
    ("E07", LB, [(WHYGUARD, "\t\tif true { // 일봉이 없으면")], "레인 B: 일봉 사유(daily_missing 등)를 entryATR 사유로 덮어씀(리뷰 adversarial #7)"),
    ("E08", RU, [("if !ok || atr.Sign() <= 0 {", "if !ok {")], "ATR 0(평탄 창)을 결측으로 보지 않음 → 손절선 = 진입가 주문(리뷰 adversarial #1)"),
    # --- 체결 시점 손절선 ≤ 0: 주문 단위로 닫음(Manager V2 검토 수리) ---
    ("F01", AD, [("\t\t\tif _, ok := stopLine(m, mustRat(out.Price), atr); !ok {\n", "\t\t\tif _, ok := stopLine(m, mustRat(out.Price), atr); false && !ok {\n")],
     "체결 시점 가드 삭제 → openPosition 방어선 오류로 단계가 멈춤"),
    ("F02", AD, [("\t\t\t\tlog.event(a, m, o.Symbol, EventNotHeld, ReasonStopNotPositive, \"\")\n", "")],
     "가드가 사건 없이 조용히 건너뜀"),
    ("F03", AD, [("\t\t\t\tlog.event(a, m, o.Symbol, EventNotHeld, ReasonStopNotPositive, \"\")\n",
                  "\t\t\t\tlog.event(a, m, o.Symbol, EventNotHeld, ReasonStopNotPositive, \"\")\n\t\t\t\ta.Orders = append(a.Orders, o)\n")],
     "가드가 주문을 소비하지 않고 남김(다음 날로 넘김)"),
    ("F04", RP, [("\t\t\t\t\tns = append(ns, e.Account+\" \"+e.Symbol)\n", "")],
     "리포트의 「손절선 0 이하」 집계 삭제"),
    ("E05", LA, [("High52: fmtPrice(m, roundHalfEven(sig.high52, priceUnit[m]))", "High52: fmtPrice(m, ceilTo(sig.high52, priceUnit[m]))")],
     "주문 52주 고가 맞춤 half-even → 올림(옛 코드)"),
    # --- 맞춤 ---
    ("R01", AC, [("\ts := roundHalfEven(raw, priceUnit[m])\n", "\ts := ceilTo(raw, priceUnit[m])\n")], "손절선 맞춤 half-even → 올림"),
    ("R02", AC, [("\ts := roundHalfEven(raw, priceUnit[m])\n", "\ts := floorTo(raw, priceUnit[m])\n")], "손절선 맞춤 half-even → 내림"),
    ("R03", AC, [("\ts := roundHalfEven(raw, priceUnit[m])\n", "\ts := roundTo(raw, priceUnit[m])\n")], "손절선 맞춤 half-even → 반 올림(half-up)"),
    ("m7", AC, [("\tswitch sub(x, f).Cmp(quo(unit, ratio(\"2\"))) {", "\tswitch sub(x, f).Cmp(ratio(\"0.5\")) {")],
     "반 판정을 단위와 무관한 0.5 로(V1 Manager 생존 m7 — 단위 0.01 에서 틀림)"),
    # --- 원장 검증 ---
    ("V01", AC, [(",\n\t\t\t\t\"entry_price\": p.EntryPrice, \"stop_price\": p.StopPrice}", "}")], "원장 포지션의 진입가 · 손절선 검사 삭제"),
    ("V02", AC, [("\t\t\tif _, err := parseATR(\"entry_atr\", p.EntryATR); err != nil {", "\t\t\tif _, err := parseATR(\"entry_atr\", p.EntryATR); false && err != nil {")],
     "원장 포지션의 진입 ATR 검사 삭제"),
    ("V03", AC, [("\tcase o.New && o.ATR == \"\":\n", "\tcase false:\n")], "새 포지션 주문의 ATR 필수 검사 삭제"),
    ("V04", AC, [("\t\t\t\tif _, err := parseATR(\"atr\", o.ATR); err != nil {", "\t\t\t\tif _, err := parseATR(\"atr\", o.ATR); false && err != nil {")],
     "주문 ATR 값 검사 삭제"),
    # --- 리포트 문구 ---
    ("P01", RP, [("\tline(\"%s(신규 진입 주문 없음 — 계좌·종목·일 건수와 종목): %s · 손절선 0 이하 %s\", reportATRMissing, strings.Join(miss, \" · \"), strings.Join(neg, \" · \"))\n", "\t_ = neg\n")],
     "「ATR 결측 — 손절선 미정」 줄 삭제"),
    ("P02", RP, [("\tline(\"%s(레인 A 진입 체결 건수와 종목): %s\", reportHigh52BelowEntry, strings.Join(low, \" · \"))\n", "")],
     "「52주 고가가 진입가 아래 — 2 ATR 기준 적용」 줄 삭제"),
    ("P03", RP, [("\t\tif lowered {\n\t\t\ts += \" · \" + reportAvgLowered\n\t\t}\n", "\t\t_ = lowered\n")], "「평단 변동으로 단계 하향」 문구 삭제"),
    ("P04", RP, [("\"3 ATR 손절 — \" + t.Level + \" 이탈\"", "\"3 ATR 손절\"")], "손절 사유 문장에서 규칙 값 삭제"),
    ("P05", RP, [("\tr.atrRuleLines(line)\n", "")], "머리의 ATR 규칙 줄 셋 호출 삭제"),
    ("P06", RP, [("if e.Kind == EventNotHeld && e.Reason == ReasonATRUnavailable {", "if e.Reason == ReasonATRUnavailable {")],
     "ATR 결측 건수에 물타기 금지(averaging_blocked) 사건까지 셈"),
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
