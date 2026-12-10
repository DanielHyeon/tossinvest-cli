#!/usr/bin/env python3
# a233 V4b(정정 매도 회차 = 그 계좌의 상한이 실제로 내려간 판정된 회차 · 넘어온 정정 매도의 다음 신호 단계 재판정, 사람 D10 108 2번 · 3번) 자기 변이 하네스.
# 공용 틀(W2c 하네스 ../w2c_mutation/mutate.py)을 그대로 씀: 사본 tools/a233-v4b-mut-<pid>/ 에서만 변이 · 무변이 대조군 처음과 끝 GREEN ·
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
ns = {"__name__": "v4b"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-v4b-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-v4b-"  # 변이 사본 · 시험 사본(a233-v4b-run- · a233-v4b-red-) 모두 남은 것으로 셈

RC, AD, AC, LA, LB, RP, R4 = "regime_cap.go", "account_day.go", "account.go", "lanea.go", "laneb.go", "report.go", "report_v4.go"
PRED = "\treturn !c.unjudged && c.prevRegime != \"\" && accountCap(a.ID, m, c.regime).Cmp(accountCap(a.ID, m, c.prevJudged())) < 0\n"
PREVJ = "\treturn RegimeResult{Regime: c.prevRegime, Code: c.prevCode}\n"
NDC = "\tc.regime, c.prevRegime, c.prevCode = r, lastJudged.Regime, lastJudged.Code\n"
UNJ = "\tif c.unjudged {\n\t\treturn\n\t}\n"
CAPFROM = "accountCap(a.ID, m, c.prevJudged()).FloatString(2), capRatio.FloatString(2),"
SKIP = "\t\tif o.Reason != EventRegimeReduce {\n\t\t\tcontinue\n\t\t}\n"
DEL = "\t\tdelete(sells, o.Symbol)\n"
RESTORE = "\t\t\tsells[o.Symbol] = o.Swallowed\n"
NOTDAY = "\t\tif !reduceDay {\n"
CARRY = "\t\tif o.Reason == EventRegimeReduce {\n\t\t\tlog.event(a, m, o.Symbol, EventCarriedOver,"
SWAL = "\t\tsells[it.p.Symbol].ReduceNeed, sells[it.p.Symbol].Swallowed = add(already, raw).RatString(), swallowed\n"
CALLA = "\ta.rejudgeCarried(c, sells, log) // 넘어온 정정 매도를 그날 새 매도와 합치기 전에 걷어냄(D10 108 3번 — 레인 B 와 같은 도우미)\n"
CALLB = "\ta.rejudgeCarried(c, sells, log) // 넘어온 정정 매도를 그날 새 매도와 합치기 전에 걷어냄(D10 108 3번 — 레인 A 와 같은 도우미)\n"
K_CALL = "\t\t\tif err := checkSwallowed(a.ID, o); err != nil {\n\t\t\t\treturn err\n\t\t\t}\n"
K_REASON = "\tif o.Reason != EventRegimeReduce {\n\t\treturn bad("
K_SAME = "\tif s.Market != o.Market || s.Symbol != o.Symbol || s.Side != SideSell {\n"
K_NEST = "\tif s.Reason == EventRegimeReduce {\n"
K_POS = "\tq, err := parsePrice(\"swallowed qty\", s.Qty)\n"
K_MAX = "\tif q.Cmp(mustRat(o.Qty)) > 0 {\n"
L_CAR = "\t\t\t\t\t\tcarried = append(carried, l.ref.day+\" \"+e.Symbol)\n"
L_CAN = "\t\t\t\t\t\tcanceled = append(canceled, l.ref.day+\" \"+e.Symbol)\n"
L_ROW = "\t\t\trows = append(rows, id+\" \"+string(m)+\" 넘어옴 \"+list(carried)+\" / 지움 \"+list(canceled))\n"
L_HEAD = "\tr.carriedReduceLine(line) // 넘어온 정정 매도(D10 108 3번) — 기록이 있을 때만\n"

M = [
    # --- 술어(D10 108 2번 「상한이 실제로 내려간 회차에만」) ---
    ("P01", RC, [(PRED, "\t_ = m // 첫 판(2026-12-11)은 이 줄 없이 BUILD-FAIL(m 미사용) — 다시 잼\n\treturn !c.unjudged && c.prevRegime != \"\" && regimeRank[c.regime.Regime] > regimeRank[c.prevRegime]\n")], "술어를 등급 비교로 되돌림(V4 동작)"),
    ("P02", RC, [(PRED, PRED.replace(") < 0\n", ") <= 0\n"))], "< 를 <= 로(상한 그대로인 날도 정정)"),
    ("P03", RC, [(PRED, PRED.replace(".Cmp(accountCap(a.ID, m, c.prevJudged()))", ".Cmp(ratio(RegimeCap(c.prevRegime)))"))], "이전 상한을 레인 B 식으로(A 에 RegimeCap — US 50% 제한 빠짐)"),
    ("P04", RC, [(PRED, PRED.replace(".Cmp(accountCap(a.ID, m, c.prevJudged()))", ".Cmp(laneACap(m, c.prevJudged()))"))], "이전 상한을 레인 A 식으로(B 에 laneACap — KR 에서 laneACap = RegimeCap 이라 동등 변이 예상)"),
    ("P05", RC, [(PREVJ, "\treturn RegimeResult{Regime: c.prevRegime}\n")], "이전 국면에서 코드를 뺌(US 중립 70% 를 50% 로 읽음)"),
    ("P06", AD, [(NDC, "\tc.regime, c.prevRegime = r, lastJudged.Regime\n")], "newDayCtx 가 이전 코드를 안 실음"),
    ("P07", RC, [(PRED, PRED.replace("!c.unjudged && ", "")), (UNJ, "")], "판정 불가일에도 정정(술어와 regimeCapCheck 조기 반환 둘 다)"),
    ("P08", RC, [(PRED, PRED.replace("!c.unjudged && ", ""))], "술어만 판정 불가를 안 봄(재판정이 판정 불가일을 정정 회차로 — 지움 기록 없이 사라짐)"),
    ("P09", RC, [(PRED, PRED.replace(" && c.prevRegime != \"\"", ""))], "이전 판정 없음을 안 봄(첫 판정일의 상한 비교가 방어 기본값과)"),
    ("P10", RC, [(CAPFROM, "capRatio.FloatString(2), capRatio.FloatString(2),")], "cap_from 에 새 상한을 적음"),
    # --- 재판정(D10 108 3번) ---
    ("R01", RC, [(DEL, "")], "넘어온 정정 주문을 안 걷어냄"),
    ("R02", RC, [(NOTDAY, "\t\tif false && !reduceDay { // 첫 판은 「if false」 로 BUILD-FAIL(reduceDay 미사용) — 다시 잼\n")], "정정 회차가 아닌 날에도 지움 기록을 안 남김"),
    ("R03", RC, [(SKIP, "\t\tif o.Reason != EventRegimeReduce || reduceDay {\n\t\t\tcontinue\n\t\t}\n")], "정정 회차인 날 옛 주문(수량)을 그대로 둠"),
    ("R04", RC, [(RESTORE, "")], "삼킨 사유 매도를 안 되살림"),
    ("R05", RC, [(RESTORE, "\t\t\ts := *o.Swallowed\n\t\t\ts.Qty = o.Qty\n\t\t\tsells[o.Symbol] = &s\n")], "되살릴 때 수량을 정정 주문 수량으로"),
    ("R06", RC, [(RESTORE, "\t\t\ts := *o.Swallowed\n\t\t\ts.Reason = o.Reason\n\t\t\tsells[o.Symbol] = &s\n")], "되살릴 때 사유를 regime_reduce 로"),
    ("R07", RC, [(RESTORE, "\t\t\ts := *o.Swallowed\n\t\t\ts.SignalDate = o.SignalDate\n\t\t\tsells[o.Symbol] = &s\n")], "되살릴 때 신호일을 정정 회차로"),
    ("R08", LA, [(SWAL, "\t\tsells[it.p.Symbol].ReduceNeed, _ = add(already, raw).RatString(), swallowed // 첫 판은 swallowed 미사용 BUILD-FAIL — 다시 잼\n")], "reduceTo 가 삼킨 주문을 안 실음"),
    ("R09", RC, [(SKIP, "\t\tif false {\n\t\t\tcontinue\n\t\t}\n")], "순수 사유 매도까지 걷어냄"),
    # --- 넘어감 기록(D10 108 3번 「carried_over」) ---
    ("C01", AD, [(CARRY, CARRY.replace("if o.Reason == EventRegimeReduce {", "if true {"))], "carried_over 를 모든 매도에 남김"),
    ("C02", AD, [(CARRY, CARRY.replace("if o.Reason == EventRegimeReduce {", "if o.Reason == EventRegimeReduce && a.ID != AccountBNoAvg {"))], "carried_over 에서 B-noavg 만 뺌"),
    ("C03", AD, [(CARRY, CARRY.replace("if o.Reason == EventRegimeReduce {", "if false {"))], "carried_over 삭제"),
    # --- 두 레인 한 도우미 ---
    ("H01", LB, [(CALLB, "")], "도우미를 레인 B 에서 안 부름"),
    ("H02", LA, [(CALLA, "")], "도우미를 레인 A 에서 안 부름"),
    # --- CheckRecords(삼킨 주문 칸) ---
    ("K01", AC, [(K_CALL, "")], "CheckRecords 가 checkSwallowed 를 안 부름"),
    ("K02", RC, [(K_REASON, "\tif false {\n\t\treturn bad(")], "정정 주문에만 — 검사 제거"),
    ("K03", RC, [(K_SAME, K_SAME.replace("s.Market != o.Market || ", ""))], "같은 시장 — 검사 제거"),
    ("K04", RC, [(K_SAME, K_SAME.replace("s.Symbol != o.Symbol || ", ""))], "같은 종목 — 검사 제거"),
    ("K05", RC, [(K_SAME, K_SAME.replace(" || s.Side != SideSell", ""))], "매도 — 검사 제거"),
    ("K06", RC, [(K_NEST, "\tif false {\n")], "삼킨 것이 정정 주문 아님 — 검사 제거"),
    ("K07", RC, [(K_POS, K_POS.replace("parsePrice", "parseDecimal"))], "수량 양수 — 검사 제거(0 · 음수 통과, 깨진 값은 그대로 거절)"),
    ("K08", RC, [(K_MAX, "\tif false && q.Cmp(mustRat(o.Qty)) > 0 { // 첫 판은 q 미사용 BUILD-FAIL — 다시 잼\n")], "정정 주문 수량 이하 — 검사 제거"),
    # --- 리포트 줄 ---
    ("L01", R4, [(L_CAR, "\t\t\t\t\t\tif len(carried) == 0 {\n" + L_CAR.replace("\t\t\t\t\t\t", "\t\t\t\t\t\t\t") + "\t\t\t\t\t\t}\n")], "넘어옴 목록이 첫 건만"),
    ("L02", R4, [(L_ROW, "\t\t\tif len(rows) == 0 {\n" + L_ROW.replace("\t\t\t", "\t\t\t\t", 1) + "\t\t\t}\n")], "리포트 항목이 첫 계좌만"),
    ("L03", R4, [(L_CAN, "")], "지움 목록 삭제"),
    ("L04", RP, [(L_HEAD, "")], "머리말에서 줄 삭제"),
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
