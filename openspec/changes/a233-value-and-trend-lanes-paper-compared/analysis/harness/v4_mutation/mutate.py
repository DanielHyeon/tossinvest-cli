#!/usr/bin/env python3
# a233 V4(국면 악화 회차의 상한 초과 정정 매도 — 모든 계좌 · 큰 종목부터 · 알림 둘 · 올림 기록, 사람 D10 82 G2 · D10 105 (가)(나)(다) · D10 106) 자기 변이 하네스.
# 공용 틀(W2c 하네스 ../w2c_mutation/mutate.py)을 그대로 씀: 사본 tools/a233-v4-mut-<pid>/ 에서만 변이 · 무변이 대조군 처음과 끝 GREEN ·
# 앵커가 정확히 한 곳이 아니면 NOT_APPLIED · 원본 패키지 sha256 전후 대조 · 한 번에 한 판 · 끝나면 사본 삭제 · 시험은 메모리 상한 6G cgroup(공용 틀 MEMCAP).
# 실행: python3 -I <this> <저장소 루트> [변이 id ...] [--dry]
# 실호출 0: 시험은 코드로 만든 입력만 씀.
import os, sys

HERE = os.path.dirname(os.path.abspath(__file__))
HARN = os.path.join(HERE, "..", "w2c_mutation", "mutate.py")
ROOT = os.path.abspath(sys.argv[1])
rest = [a for a in sys.argv[2:] if a != "--dry"]
DRY = "--dry" in sys.argv[2:]
src = open(HARN, encoding="utf-8").read()
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
sys.argv = [HARN, ROOT] + rest
ns = {"__name__": "v4"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-v4-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-v4-"  # 변이 사본 · 시험 사본(a233-v4-run- · a233-v4-red-) 모두 남은 것으로 셈

LA, LB, RC, AD, AC, RP, R4 = "lanea.go", "laneb.go", "regime_cap.go", "account_day.go", "account.go", "report.go", "report_v4.go"
VAL = "item{p: p, val: mul(mustRat(p.Qty), px), px: px}"
CMPV = "\t\tif c := items[i].val.Cmp(items[j].val); c != 0 {\n\t\t\treturn c > 0\n\t\t}\n"
TIE = "\t\treturn items[i].p.Symbol < items[j].p.Symbol\n"
REASON = "\t\t\tafter.Sub(after, v)\n"
WORSE = "\tif c.worsened {\n\t\treasonSells, reduce := a.reduceTo(c, b, capRatio, sells)\n"
UNJ = "\tif c.unjudged {\n\t\treturn\n\t}\n"
BCALL = "\ta.regimeCapCheck(c, b, sells, log)\n\tnewCount := 0\n"
ACAP = "\tif id == AccountA {\n\t\treturn laneACap(m, r)\n\t}\n"
UNITS = "reduceQtyUnit = map[Market]*big.Rat{MarketKR: ratio(\"1\"), MarketUS: ratio(\"0.01\")}"
NEED = "\t\tneed := minRat(left, ceilTo(raw, reduceQtyUnit[m]))\n"
RNEED = "\t\tsells[it.p.Symbol].ReduceNeed = add(already, raw).RatString()\n"
LEFT = "\t\tif left.Sign() == 0 {\n\t\t\tcontinue\n\t\t}\n"
RUX = "\t\t\t\tt.RoundUpExtra = roundUpExtra(*o, t) // 정정 매도가 올림으로 더 판 몫(V4, D10 106) — 다른 매도는 \"\"\n"
ALERT = "\tif b.exposure.Cmp(mul(add(capRatio, capExcessAlert), b.equity)) > 0 {\n"
ALERTEV = "\t\t\tfmt.Sprintf(\"cap=%s exposure=%s equity=%s\", capRatio.FloatString(2), fmtMoney(m, b.exposure), fmtMoney(m, b.equity)))\n"
CRNEED = "\t\t\tif o.ReduceNeed != \"\" {\n\t\t\t\tif _, err := parseATR(\"reduce_need\", o.ReduceNeed); err != nil {\n\t\t\t\t\treturn fmt.Errorf(\"a233: account %s order %s: %w\", a.ID, o.Symbol, err)\n\t\t\t\t}\n\t\t\t}\n"
STREAK_IN = "\t\t\tif len(run) >= regimeUnjudgedStreakMin {\n\t\t\t\tlast = run\n\t\t\t}\n\t\t\trun = nil\n"
STREAK_END = "\t\tif len(run) >= regimeUnjudgedStreakMin {\n\t\t\tlast = run\n\t\t}\n\t\tif last == nil {\n"

M = [
    # --- 순서(사람 D10 105 세부 「전일 종가 평가액 큰 순(같으면 종목코드 순)」) ---
    ("O01", LA, [(VAL, "item{p: p, val: sub(ratio(\"1\"), quo(px, mustRat(p.AvgPrice))), px: px}")], "큰 순 → 손실 큰 순(옛 동작 — 값 자리에 손실률)"),
    ("O02", LA, [(CMPV, CMPV.replace("c > 0", "c < 0"))], "큰 순 → 작은 순"),
    ("O03", LA, [(TIE, TIE.replace("<", ">"))], "동률 순서 뒤집기(종목코드 내림)"),
    ("O04", LA, [(VAL, "item{p: p, val: px, px: px}")], "평가액 대신 가격(수량 무시)으로 정렬"),
    # --- 사유 매도 먼저(D10 82 G2) ---
    ("S01", LA, [(REASON, "")], "사유 매도를 안 셈(노출에서 빼지 않음)"),
    ("S02", LA, [(LEFT, "")], "전량 사유 매도 종목을 건너뛰지 않음(필요 수량을 사유 주문에 실음)"),
    # --- 때(D10 105 (가)(나)) ---
    ("W01", RC, [(WORSE, WORSE.replace("if c.worsened {", "if true {"))], "악화가 아닌 날에도 정정"),
    ("W02", RC, [(UNJ, ""), (WORSE, WORSE.replace("if c.worsened {", "if c.worsened || c.unjudged {"))], "판정 불가일에도 정정(판정 불가 조기 반환 삭제 + 조건에 더함)"),
    ("W03", RC, [(UNJ, "")], "판정 불가일 조기 반환 삭제(알림이 판정 불가일에도 섬)"),
    # --- 계좌(D10 82 G2 「모든 계좌」) ---
    ("B01", LB, [(BCALL, "\tif a.ID != AccountB {\n\t\ta.regimeCapCheck(c, b, sells, log)\n\t}\n\tnewCount := 0\n")], "B 를 뺌"),
    ("B02", LB, [(BCALL, "\tif a.ID != AccountBNoAvg {\n\t\ta.regimeCapCheck(c, b, sells, log)\n\t}\n\tnewCount := 0\n")], "B-noavg 를 뺌"),
    ("B03", LA, [("\ta.regimeCapCheck(c, b, sells, log)\n", "")], "A 를 뺌"),
    # --- 상한(「상한은 매수 때와 같은 값」) ---
    ("C01", RC, [(ACAP, ACAP.replace("if id == AccountA {", "if true {"))], "B 에 A 의 상한(laneACap) — KR 에서 laneACap = RegimeCap 이라 동등 변이 예상"),
    ("C02", RC, [(ACAP, ACAP.replace("if id == AccountA {", "if false {"))], "A 에 B 의 상한(RegimeCap — US 50% 제한 빠짐)"),
    ("C03", RC, [("\tcapRatio := accountCap(a.ID, m, c.regime)\n", "\tcapRatio := ratio(RegimeCap(c.regime.Regime))\n")], "정정 · 알림만 매수 상한과 다른 식(RegimeCap 베낌)"),
    # --- 수량(D10 105 「A·B 원화는 1주 단위 올림, A 달러는 0.01주 단위 올림」) ---
    ("Q01", RC, [(UNITS, UNITS.replace("MarketUS: ratio(\"0.01\")", "MarketUS: ratio(\"0.0001\")"))], "US 올림 단위 0.0001(qtyUnit)"),
    ("Q02", RC, [(UNITS, UNITS.replace("MarketUS: ratio(\"0.01\")", "MarketUS: ratio(\"1\")"))], "US 올림 단위 1주"),
    ("Q03", RC, [(UNITS, UNITS.replace("MarketKR: ratio(\"1\")", "MarketKR: ratio(\"10\")"))], "KR 올림 단위 10주"),
    ("Q04", LA, [(NEED, "\t\tneed := ceilTo(raw, reduceQtyUnit[m])\n")], "보유 초과 수량(남은 보유로 자르지 않음)"),
    ("Q05", LA, [(NEED, "\t\tneed := minRat(left, floorTo(raw, reduceQtyUnit[m]))\n")], "올림 대신 내림(상한 위에 남김)"),
    # --- 올림 기록(D10 106) ---
    ("R01", AD, [(RUX, "")], "체결에 올림 기록을 안 실음"),
    ("R02", RC, [("\textra := sub(mustRat(t.Qty), mustATR(o.ReduceNeed))\n", "\textra := sub(mustRat(o.Qty), mustATR(o.ReduceNeed))\n")], "더 판 수량을 실제 판 수량 대신 주문 수량으로(보유로 잘린 경우 틀림)"),
    ("R03", LA, [(RNEED, "\t\tsells[it.p.Symbol].ReduceNeed = raw.RatString()\n")], "올림 전 필요 수량에서 이월 · 사유 매도분을 뺌"),
    ("R04", LA, [(RNEED, "\t\tsells[it.p.Symbol].ReduceNeed = add(already, need).RatString()\n")], "올림 전 대신 올림 뒤 수량을 실음(더 판 몫이 늘 0)"),
    ("R05", AC, [(CRNEED, "")], "CheckRecords 의 reduce_need 검사 삭제"),
    # --- 사다리 칸(D10 105 (다)) ---
    ("L01", AD, [(RUX, RUX + "\t\t\t\tif j, ok := a.position(m, sym); ok && a.Positions[j].LadderBase != \"\" {\n\t\t\t\t\ta.Positions[j].LadderBase = a.Positions[j].Qty\n\t\t\t\t}\n")],
     "정정 체결이 사다리 시작값을 남은 보유로 줄임(사람이 버린 2번)"),
    ("L02", AD, [(RUX, RUX + "\t\t\t\tif j, ok := a.position(m, sym); ok && a.Positions[j].SellSteps > 0 {\n\t\t\t\t\ta.Positions[j].StepAccumQty = \"\"\n\t\t\t\t}\n")],
     "정정 체결이 누적분을 지움"),
    # --- 알림 ①(D10 105 (가) 「10%p 넘게」) ---
    ("A01", RC, [(ALERT, ALERT.replace(") > 0 {", ") >= 0 {"))], "알림 ① 을 ≥ 로(같으면 알림)"),
    ("A02", RC, [("\tcapExcessAlert = ratio(\"0.1\")\n", "\tcapExcessAlert = ratio(\"0\")\n")], "10%p 를 0 으로"),
    ("A03", RC, [(ALERTEV, ALERTEV + "\t\tfor _, p := range a.Positions {\n\t\t\tif p.Market == m {\n\t\t\t\tmergeSell(sells, m, p.Symbol, mustRat(p.Qty), \"cap_excess\", c.in.Date)\n\t\t\t\tbreak\n\t\t\t}\n\t\t}\n")],
     "알림이 주문을 만듦(첫 보유 종목 전량 매도)"),
    ("A04", RC, [(ALERT, ALERT.replace("b.exposure.Cmp", "false && b.exposure.Cmp"))], "알림 ① 삭제"),
    ("A05", RP, [("\tr.capExcessLine(line)\n", "")], "리포트에서 알림 ① 줄 삭제"),
    # --- 알림 ②(D10 105 (나) 「3거래일 연속」) ---
    ("U01", R4, [(STREAK_IN, STREAK_IN.replace("regimeUnjudgedStreakMin", "2")), (STREAK_END, STREAK_END.replace("regimeUnjudgedStreakMin", "2"))], "알림 ② 를 2연속에"),
    ("U01b", R4, [("const regimeUnjudgedStreakMin = 3\n", "const regimeUnjudgedStreakMin = 2\n")], "알림 ② 를 2연속에(상수 하나 — 문턱 · 슬라이스 · 머리말 모든 자리 일관, panic 없음)"),
    ("U02", R4, [(STREAK_IN, STREAK_IN.replace("\t\t\trun = nil\n", ""))], "끊김을 무시(판정된 날이 줄을 안 끊음)"),
    ("U03", RP, [("\tr.regimeUnjudgedStreakLine(line)\n", "")], "리포트에서 알림 ② 줄 삭제"),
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
