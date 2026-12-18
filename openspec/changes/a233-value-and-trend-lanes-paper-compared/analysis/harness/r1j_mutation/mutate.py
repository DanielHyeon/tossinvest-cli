#!/usr/bin/env python3
# a233 r1j(첫 실행 창 확인 · 구멍 수 k 등급 · 최근 20봉 m 예외 · 보유 초과 · 매도 안 함 — design D10 135 ~ 138) 구현자 변이.
# 틀은 r1i 구현자 하네스 r1i_mutation/mutate.py 를 그대로 읽어 씀(r1i6_mgr_mutation 과 같은 손짓) — 사본에서만 변이 · 무변이 대조군 앞뒤 GREEN ·
# 앵커 정확히 한 번(아니면 NOT_APPLIED) · 원본 sha256 불변 · 메모리 상한 6G · need 를 다 잡고 panic 이 없을 때만 CAUGHT ·
# 디스크 문턱(20개 이상이면 여유 20 GB 미만에서 시작 거절 · 시작 / 10개마다 / 끝 / 최솟값 DISK 줄 · 바닥 2 GB) · 판별 전용 go 캐시 — 전부 r1i 하네스 그대로(빼거나 낮추지 않음).
# 바꾸는 것: 사본 접두(a233-r1j-mut-), 변이 목록 = r1i 구현자 변이 91 전부(브리프 「앞 갈래 전부 다시」 — r1j 가 바꾼 코드에 앵커가 걸린 9개는 같은 뜻으로 옮김: 아래 PORT)
#   + r1j 새 갈래 J.
# 실행: python3 -I <this> <워크트리 루트> [--dry] [변이 id ...]   (실호출 0 — 시험은 지어낸 입력 · 저장소 파일만 씀)
import os, sys

ROOT = os.path.abspath(sys.argv[1])
IMPL = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/r1i_mutation/mutate.py")
src = open(IMPL, encoding="utf-8").read()
TAIL = "\nM = [(mid, ops, need, desc) for mid, ops, need, desc in M]\n"
assert src.count("\nM = [\n") == 1 and src.count(TAIL) == 1 and src.count("a233-r1i-mut-") == 2, "r1i 하네스 모양이 바뀜"
assert "DISK_MIN_GB = 20.0" in src and "DISK_FLOOR_GB = 2.0" in src and "GC_BASE" in src, "디스크 문턱 · 판별 전용 캐시가 r1i 하네스에 없음 — 멈춤"
src = src.replace("a233-r1i-mut-", "a233-r1j-mut-")
cut = src.index(TAIL) + len(TAIL)

PKGDIR = os.path.join(ROOT, "tools", "a233-lane-paper-compare")
REGIME_SRC = open(os.path.join(PKGDIR, "regime.go"), encoding="utf-8").read()
_g0 = REGIME_SRC.index("\t// 지수 봉 가드(외부 리뷰 지적 1 · r1j)")
_g1 = REGIME_SRC.index("\tif code != \"\" {\n\t\tr.Regime, r.Reason, r.Code = RegimeDefense, code, code\n\t\treturn r, nil\n\t}\n") + len("\tif code != \"\" {\n\t\tr.Regime, r.Reason, r.Code = RegimeDefense, code, code\n\t\treturn r, nil\n\t}\n")
NEW_GUARD = REGIME_SRC[_g0:_g1]

R1J = r'''
# ---- r1j: r1i 갈래 가운데 r1j 가 바꾼 코드에 앵커가 걸린 9개를 같은 뜻으로 옮김(PORT) — id 에 「p」 를 붙임.
RG, GD, RR = "regime.go", "regime_index_guard.go", "report_r1i.go"
UNJ_LINE = "var regimeUnjudgedCodes = []string{ReasonMA200Unavailable, ReasonRegimeBarStale, ReasonIndexBarMissing, ReasonIndexBarMalformed,\n"
CASES = ("\tcase len(bad) > 0:\n\t\tcode = ReasonIndexBarMalformed\n\tcase windowUnverified(checkedFrom, w0):\n\t\tcode = ReasonIndexWindowUnverified\n"
         "\t\tr.CalendarCheckedFrom, r.WindowOldest = checkedFrom, w0\n\tcase r.IndexBarMissingLast != \"\":\n\t\tcode = ReasonIndexBarMissing\n")
CASES_MISS_FIRST = ("\tcase windowUnverified(checkedFrom, w0):\n\t\tcode = ReasonIndexWindowUnverified\n\t\tr.CalendarCheckedFrom, r.WindowOldest = checkedFrom, w0\n"
                    "\tcase r.IndexBarMissingLast != \"\":\n\t\tcode = ReasonIndexBarMissing\n\tcase len(bad) > 0:\n\t\tcode = ReasonIndexBarMalformed\n")
P_MISS_J = "\t\t\tmiss := g.Code == ReasonIndexBarMissing || g.IndexBarMissingLast != \"\"\n"
ORDER_R1J = "TestR1jRegimeWindowUnverifiedOrder"
PORT = {
    "R01": ("R01p", [(RG, "\tif code != \"\" {\n\t\tr.Regime, r.Reason, r.Code = RegimeDefense, code, code", "\tif false && code != \"\" {\n\t\tr.Regime, r.Reason, r.Code = RegimeDefense, code, code")], [GUARD, BUYS], "가드 삭제(r1j: 판정 불가 갈래 전부)"),
    "R02": ("R02p", [(RG, "\tcase r.IndexBarMissingLast != \"\":\n", "\tcase false && r.IndexBarMissingLast != \"\":\n")], [GUARD, BUYS], "구멍 판정 삭제(r1j: 마지막 봉 바로 앞 구멍)"),
    "R03": ("R03p", [(RG, "\tcase len(bad) > 0:\n", "\tcase false && len(bad) > 0:\n")], [GUARD, BUYS], "malformed 판정 삭제"),
    "R04": ("R04p", [(RG, CASES, CASES_MISS_FIRST)], [ORDER_R1J], "둘 다일 때 missing 이 이김(r1j: 결함 봉을 미완료 · 마지막 봉 구멍 뒤로)"),
    "R14": ("R14p", [(RG, "\twin := avail[n-ma200Days:]\n", "\twin := avail\n")], [GUARD], "창을 200봉이 아닌 전 기록으로"),
    "R15": ("R15p", [(RG, STALE_BLOCK + NEW_GUARD, NEW_GUARD + STALE_BLOCK)], [GUARD], "새 판정을 낡음 판정 앞으로"),
    "R16": ("R16p", [(GD, UNJ_LINE, UNJ_LINE.replace("ReasonIndexBarMissing, ", ""))], [ONELIST, BUYS], "판정 불가 목록에서 index_bar_missing 뺌"),
    "R17": ("R17p", [(GD, UNJ_LINE, UNJ_LINE.replace("ReasonIndexBarMalformed,", ""))], [ONELIST, BUYS], "판정 불가 목록에서 index_bar_malformed 뺌"),
    "P11": ("P11p", [(RR, P_MISS_J, "\t\t\tmiss := g.Code == ReasonIndexBarMissing\n"), (RR, P_BAD, "\t\t\tbad := g.Code == ReasonIndexBarMalformed\n")], [OVERLAP], "6번: 겹친 날을 코드로만 셈(옛 셈)"),
}
M = [PORT[m[0]] if m[0] in PORT else m for m in M]

# ---- r1j 새 갈래 J(브리프 할 일 5 — need 는 글자 그대로 단언하는 시험)
WC, AD, RCAP, RJ, OF, VG, RC, SO, RP = "window_check.go", "account_day.go", "regime_cap.go", "report_r1j.go", "official.go", "verify_gate.go", "run_cmd.go", "supply_official.go", "report.go"
GRADES, MOVES, SAME, ORDER = "TestR1jRegimeGapGrades", "TestR1jRegimeGapMovesWithTheWindow", "TestR1jRegimeSameRuleWhoeverFound", "TestR1jRegimeWindowUnverifiedOrder"
BUYCAP, REDUCED, NOTWORSE, HELD, STOPS = "TestR1jDowngradeOnlyTheBuyCap", "TestR1jDowngradeReducedBuyRecord", "TestR1jDowngradeIsNotAWorsening", "TestR1jGapCapExcessHeldBoundaries", "TestR1jStopsIgnoreTheGrade"
FIRST, CLOSE, ENDQ, TIME, STOPR = "TestR1jWindowFirstRunWalksToTheWindowEnd", "TestR1jWindowGapsCloseWithoutCalls", "TestR1jWindowEndQuestion", "TestR1jWindowTimeLimit", "TestR1jWindowStopsAndResumes"
AUTH, MKT, USW, FILLIN = "TestR1jWindowAuthStopsTheRun", "TestR1jWindowMarketsAreSeparate", "TestR1jWindowUSWalksInTheSignalsStage", "TestR1jWindowFillInStagesKeepStoredX"
CENSUS, LATCH, RUNLATCH, START, RLINES = "TestR1jDayInputBuiltInOnePlace", "TestR1jWindowCallLeavesNoLatch", "TestR1jWindowLeavesTheRunAdapterUnlatched", "TestR1jStartWindowCheck", "TestR1jReportLines"
CHAINHOLE = "TestR1iChainHoleIsIndexBarMissingOnRun"
W_ASSIGN = "\tin.Day.CalendarCheckedFrom, in.Day.CalendarWindowGaps = s.win.x, slices.Clone(s.win.gaps)\n"
W_APPEND = "\t\tif p > w0 && !have[p] {\n\t\t\tw.gaps = append(w.gaps, p)\n\t\t}\n"
W_FILTER = "func(g string) bool { return have[g] || g < w0 }"
W_FIRSTCALL = "\tres, why, err := s.windowCall(w0)\n"
W_NOANS = "\tcase res.Status != officialStatusOK:\n\t\tw.end, w.stop = windowEndNoAnswer, windowStopNoAnswer\n\t\treturn nil\n"
W_DONE_GATE = "\tif w0 == \"\" || !windowUnverified(w.x, w0) { // 봉 0 = 창 없음(확인할 것 없음)\n"
W_TIME = "\tcase s.rec.now().Sub(s.win.start) > windowTimeLimit:\n\t\treturn officialCalendarResult{}, windowStopTime, nil\n"
W_CAP = "\tcase s.a.capped():\n\t\treturn officialCalendarResult{}, windowStopCap, nil\n"
W_TRANS = "\tif officialTransientReasons[res.Reason] || res.Reason == officialReasonCallCap {\n\t\treturn res, windowStopTransient, nil\n\t}\n"
W_CALBAD = "\t\t\tw.stop = windowStopCalendar\n\t\t\treturn nil\n"
W_LOOPEND = "\tw.stop = windowStopDone\n\treturn nil\n}\n"
SUP_WIN = "\tif err := s.windowStage(&in, day, stage, idx); err != nil {\n\t\treturn StageInput{}, err\n\t}\n"
SUP_IN = "\tin := StageInput{Stage: stage, Day: DayInput{Market: s.m, Date: day, TradingDays: s.daysUpTo(day), IndexDaily: idx, Daily: map[string][]DailyBar{}}}\n"
PB_GATE = "\tif k := sigRegime.IndexGapCount; gapDowngrade(k) {\n"
RCC_GATE = "\tif k := c.regime.IndexGapCount; gapDowngrade(k) {\n"
RCC_CMP = "if low := gapCapDown(capRatio); b.exposure.Cmp(mul(low, b.equity)) > 0 {"
RCC_LOG = ("\t\t\tlog.event(a, m, \"\", EventGapCapExcessHeld, c.regime.Regime,\n"
           "\t\t\t\tfmt.Sprintf(\"k=%d cap=%s gap_cap=%s exposure=%s equity=%s\", k, capRatio.FloatString(2), low.FloatString(2), fmtMoney(m, b.exposure), fmtMoney(m, b.equity)))\n")
J = [
    ("J01", [(WC, W_ASSIGN, W_ASSIGN + "\tin.Day.TradingDays = append(in.Day.TradingDays, s.win.gaps...)\n\tslices.Sort(in.Day.TradingDays)\n")], [FIRST], "걸은 날(구멍)을 거래일 목록에 넣음"),
    ("J02", [(WC, W_APPEND, "\t\tif p > w0 && !have[p] {\n\t\t\tw.gaps = append(w.gaps, p)\n\t\t\tw.x, w.stop = p, windowStopCalendar\n\t\t\treturn nil\n\t\t}\n")], [FIRST], "구멍에서 걷기를 멈춤"),
    ("J03", [(GD, "func gapDowngrade(k int) bool { return k > indexGapNormalMax && k <= indexGapDowngradeMax }", "func gapDowngrade(k int) bool { return k >= indexGapNormalMax && k <= indexGapDowngradeMax }")], [BUYCAP, HELD], "하향 경계 2/3 → k=2 도 하향"),
    ("J04", [(GD, "func gapDowngrade(k int) bool { return k > indexGapNormalMax && k <= indexGapDowngradeMax }", "func gapDowngrade(k int) bool { return k > indexGapNormalMax+1 && k <= indexGapDowngradeMax }")], [BUYCAP, HELD], "하향 경계 2/3 → k=3 하향 안 함"),
    ("J05", [(GD, "func gapDowngrade(k int) bool { return k > indexGapNormalMax && k <= indexGapDowngradeMax }", "func gapDowngrade(k int) bool { return k > indexGapNormalMax && k < indexGapDowngradeMax }")], [BUYCAP, HELD], "하향 경계 9/10 → k=9 하향 안 함"),
    ("J06", [(RG, "\tcase r.IndexGapCount > indexGapDowngradeMax:\n", "\tcase r.IndexGapCount >= indexGapDowngradeMax:\n")], [GRADES], "판정 불가 경계 9/10 → k=9 판정 불가"),
    ("J07", [(RG, "\tcase r.IndexGapCount > indexGapDowngradeMax:\n", "\tcase r.IndexGapCount > indexGapDowngradeMax+1:\n")], [GRADES, MOVES], "판정 불가 경계 9/10 → k=10 판정됨"),
    ("J08", [(RG, "\tcase r.IndexRecentGapCount >= indexRecentGapLimit:\n", "\tcase r.IndexRecentGapCount > indexRecentGapLimit:\n")], [GRADES, MOVES], "m 경계 2/3 → m=3 판정됨"),
    ("J09", [(RG, "\tcase r.IndexRecentGapCount >= indexRecentGapLimit:\n", "\tcase r.IndexRecentGapCount >= indexRecentGapLimit-1:\n")], [GRADES], "m 경계 2/3 → m=2 판정 불가"),
    ("J10", [(RG, "\trecent := avail[n-ma20Days].date", "\trecent := avail[n-ma200Days].date")], [GRADES], "m 을 200봉 구간으로 셈"),
    ("J11", [(RG, "\tcase r.IndexRecentGapCount >= indexRecentGapLimit:\n", "\tcase false && r.IndexRecentGapCount >= indexRecentGapLimit:\n")], [GRADES, MOVES], "m ≥ 3 예외 삭제(계산됨)"),
    ("J12", [(RG, "\tcase r.IndexRecentGapCount >= indexRecentGapLimit:\n", "\tcase false && r.IndexRecentGapCount >= indexRecentGapLimit:\n"),
             (AD, PB_GATE, "\tif k := sigRegime.IndexGapCount; gapDowngrade(k) || sigRegime.IndexRecentGapCount >= indexRecentGapLimit {\n")], [GRADES], "m ≥ 3 을 판정 불가가 아니라 하향으로"),
    ("J13", [(RCAP, RCC_LOG, RCC_LOG + "\t\t\ta.reduceTo(c, b, low, sells)\n")], [HELD, NOTWORSE], "보유 초과를 주문(정정 매도)으로"),
    ("J14", [(RCAP, RCC_CMP, "if low := gapCapDown(capRatio); b.exposure.Cmp(mul(capRatio, b.equity)) > 0 && low != nil {")], [NOTWORSE, HELD], "보유 초과 비교를 하향 전 상한으로"),
    ("J15", [(RCAP, RCC_CMP, RCC_CMP.replace(") > 0 {", ") >= 0 {"))], [HELD], "보유 초과 > ↔ >=(같으면 적음)"),
    ("J16", [(RCAP, RCC_GATE, "\tif k := c.regime.IndexGapCount; k >= 0 {\n")], [HELD], "보유 초과를 k 0 ~ 2 에도"),
    ("J17", [(GD, "\treturn malformed, slices.Compact(missing)\n", "\treturn malformed, missing\n")], [SAME], "같은 날짜를 두 번 셈(중복 제거 삭제)"),
    ("J18", [(RG, "\tbad, gap := indexBarDefects(win, days)\n", "\tbad, gap := indexBarDefects(avail[max(0, n-ma200Days-30):], days)\n")], [MOVES], "창 밖(가장 오래된 봉 앞 30봉) 구멍까지 셈"),
    ("J19", [(RG, "\t\tdays = slices.Concat(tradingDays, windowGaps)\n", "\t\tdays = windowGaps\n")], [SAME, CHAINHOLE], "창 확인이 찾은 구멍만 셈(목록의 구멍 무시)"),
    ("J20", [(RG, "\t\tdays = slices.Concat(tradingDays, windowGaps)\n", "\t\tdays = tradingDays\n")], [SAME, FIRST], "목록의 구멍만 셈(창 확인 구멍 무시)"),
    ("J21", [(RG, "\tcase r.IndexBarMissingLast != \"\":\n", "\tcase false && r.IndexBarMissingLast != \"\":\n")], [GRADES, SAME], "마지막 봉 바로 앞 구멍을 k 로 흘림"),
    ("J22", [(RG, "gap[len(gap)-1] > win[len(win)-2].date", "gap[len(gap)-1] > win[len(win)-3].date")], [SAME], "두 번째 앞 구멍도 판정 불가로"),
    ("J23", [(RG, "\t\tcode = ReasonIndexGapsOverLimit\n", "\t\tcode = ReasonIndexBarMissing\n")], [GRADES], "k ≥ 10 을 index_bar_missing 글자로"),
    ("J24", [(RG, "\t\tr.Regime, r.Reason, r.Code = RegimeNeutral, ReasonBelow20Above200, CodeBelow20Above200\n\t}\n\treturn r, nil\n",
              "\t\tr.Regime, r.Reason, r.Code = RegimeNeutral, ReasonBelow20Above200, CodeBelow20Above200\n\t}\n\tif gapDowngrade(r.IndexGapCount) {\n\t\tr.Regime = map[string]string{RegimeOffense: RegimeNeutral, RegimeNeutral: RegimeDefense, RegimeDefense: RegimeDefense}[r.Regime]\n\t}\n\treturn r, nil\n")],
     [NOTWORSE], "하향을 국면 이름에 걺(정정 매도 · 악화가 따라옴)"),
    ("J25", [(RCAP, "\treturn !c.unjudged && c.prevRegime != \"\" && accountCap(a.ID, m, c.regime).Cmp(accountCap(a.ID, m, c.prevJudged())) < 0\n",
              "\tcur := accountCap(a.ID, m, c.regime)\n\tif gapDowngrade(c.regime.IndexGapCount) {\n\t\tcur = gapCapDown(cur)\n\t}\n\treturn !c.unjudged && c.prevRegime != \"\" && cur.Cmp(accountCap(a.ID, m, c.prevJudged())) < 0\n")],
     [NOTWORSE], "하향을 capDropped(정정 회차)에도"),
    ("J26", [(AD, "\t\tc.worsened = regimeRank[r.Regime] > regimeRank[lastJudged.Regime]\n", "\t\tc.worsened = regimeRank[r.Regime] > regimeRank[lastJudged.Regime] || gapDowngrade(r.IndexGapCount)\n")], [NOTWORSE], "하향을 worsened 에도"),
    ("J27", [(GD, "var gapCapLadder = []string{\"0.9\", \"0.7\", \"0.5\"}", "var gapCapLadder = []string{\"0.5\"}")], [BUYCAP], "하향을 두 칸(0.9 → 0.5)"),
    ("J28", [(GD, "var gapCapLadder = []string{\"0.9\", \"0.7\", \"0.5\"}", "var gapCapLadder = []string{\"0.9\", \"0.7\", \"0.5\", \"0.3\"}")], [BUYCAP], "0.5 아래로 내림"),
    ("J29", [(AD, PB_GATE, "\tif k := sigRegime.IndexGapCount; k >= 0 {\n")], [BUYCAP], "하향을 k 0 ~ 2 에도"),
    ("J30", [(AD, PB_GATE, "\tif k := sigRegime.IndexGapCount; false && gapDowngrade(k) {\n")], [BUYCAP, REDUCED], "하향을 안 함"),
    ("J31", [(RG, "\tcase windowUnverified(checkedFrom, w0):\n", "\tcase windowUnverified(checkedFrom, w0) || checkedFrom != \"\" && len(gap) > 0:\n")], [SAME, FIRST], "구멍을 찾으면 index_window_unverified"),
    ("J32", [(WC, W_FILTER, "func(g string) bool { return g < w0 }")], [CLOSE], "닫힌(봉이 생긴) 구멍을 안 뺌"),
    ("J33", [(WC, W_FILTER, "func(g string) bool { return have[g] }")], [CLOSE], "창 밖으로 나간 구멍을 안 뺌"),
    ("J34", [(VG, "\t\t\tprev, lastIn = next, stored[0]\n", "\t\t\tprev = next\n\t\t\tif lastIn == nil {\n\t\t\t\tlastIn = stored[0]\n\t\t\t}\n")], [FILLIN], "X · 구멍(· 목록)을 첫 단계에서 읽음"),
    ("J35", [(WC, W_FIRSTCALL, "\tres, why, err := officialCalendarResult{Status: officialStatusOK}, \"\", error(nil)\n"),
             (WC, W_LOOPEND, "\t_, _, _ = s.windowCall(w0)\n" + W_LOOPEND)], [FIRST, ENDQ], "창 끝 물음을 걷기 뒤로"),
    ("J36", [(WC, W_NOANS, "\tcase res.Status != officialStatusOK:\n\t\tw.end, w.stop = windowEndNoAnswer, windowStopNoAnswer\n")], [ENDQ], "「답하지 않음」 인데 걸음"),
    ("J37", [(RJ, "ls[len(ls)-1].in.Day.CalendarWindowEnd == windowEndNoAnswer {", "(ls[len(ls)-1].in.Day.CalendarWindowEnd == windowEndNoAnswer || ls[len(ls)-1].in.Day.CalendarWindowEnd == windowEndUnasked) {")], [ENDQ], "「묻지 못함」 을 리포트 첫 줄에"),
    ("J38", [(RJ, "ls[len(ls)-1].in.Day.CalendarWindowEnd == windowEndNoAnswer {", "ls[len(ls)-1].in.Day.CalendarWindowEnd != \"-\" {")], [ENDQ], "리포트 첫 줄을 늘 냄"),
    ("J39", [(OF, "\tres, err := a.Calendar(ctx, country, date)\n\ta.transient = before\n", "\tres, err := a.Calendar(ctx, country, date)\n\t_ = before\n")], [LATCH, RUNLATCH], "창 확인 호출(물음 포함)에 걸쇠를 검"),
    ("J40", [(WC, W_TIME, W_TIME.replace("> windowTimeLimit", ">= windowTimeLimit"))], [TIME], "시간 상한 > ↔ >=(정확히 60초에서 멈춤)"),
    ("J41", [(SO, "func (s *officialSupplier) calendar(day string) (*SessionDay, error) {\n", "func (s *officialSupplier) calendar(day string) (*SessionDay, error) {\n\tif s.rec.now().Sub(s.win.start) > windowTimeLimit {\n\t\treturn nil, fmt.Errorf(\"a233: window time limit on a main call\")\n\t}\n")], [],
     "시간 상한을 본 달력 호출에도(창 확인 시작 전 0 시각 기준이라 본 호출이 막힘)"),
    ("J42", [(WC, W_TIME, "\tcase s.rec.now().Sub(s.win.start) > windowTimeLimit:\n\t\treturn officialCalendarResult{}, \"\", errors.New(\"window time limit\")\n")], [TIME], "시간 상한 초과를 오류로"),
    ("J43", [(GD, "func windowUnverified(x, w0 string) bool { return x != \"\" && x > w0 }", "func windowUnverified(x, w0 string) bool { return x != \"\" && x >= w0 }")], [ORDER, FIRST], "끝 조건 ≤ ↔ <(X = W0 을 미완료로)"),
    ("J44", [(WC, "\tres, err := s.a.calendarUnlatched(s.ctx, string(s.m), date)\n", "\tres, err := s.a.Calendar(s.ctx, string(s.m), date)\n")], [RUNLATCH], "창 확인이 걸쇠를 거는 본 호출을 씀"),
    ("J45", [(SO, SUP_WIN, ""), (SO, SUP_IN, SUP_IN + SUP_WIN)], [STOPR], "걷기를 본 호출 앞으로(창 확인이 한도를 먼저 씀)"),
    ("J46", [(GD, "func windowUnverified(x, w0 string) bool { return x != \"\" && x > w0 }", "func windowUnverified(x, w0 string) bool { return x == \"\" || x > w0 }")], [GRADES], "빈 X 를 미완료로"),
    ("J48", [(WC, W_DONE_GATE, "\tif w0 == \"\" { // 봉 0 = 창 없음(확인할 것 없음)\n")], [FIRST], "완료 뒤에도 다시 물음(창 끝 호출)"),
    ("J49a", [(GD, "\"index_window_unverified\"", "\"index_window_unchecked\"")], [ORDER, ENDQ], "사유 글자 index_window_unverified 바꿈"),
    ("J49b", [(GD, "\"index_gaps_over_limit\"", "\"index_gaps_over\"")], [GRADES], "사유 글자 index_gaps_over_limit 바꿈"),
    ("J49c", [(GD, "\"index_recent_gaps_over_limit\"", "\"index_recent_gaps_over\"")], [GRADES], "사유 글자 index_recent_gaps_over_limit 바꿈"),
    ("J50a", [(RG, CASES, CASES.replace("\tcase len(bad) > 0:\n\t\tcode = ReasonIndexBarMalformed\n", "").replace("\t\tcode = ReasonIndexBarMissing\n", "\t\tcode = ReasonIndexBarMissing\n\tcase len(bad) > 0:\n\t\tcode = ReasonIndexBarMalformed\n"))], [ORDER], "순서 맞바꿈: 결함 봉을 뒤로"),
    ("J50b", [(RG, "\tcase r.IndexBarMissingLast != \"\":\n\t\tcode = ReasonIndexBarMissing\n\tcase r.IndexGapCount > indexGapDowngradeMax:\n\t\tcode = ReasonIndexGapsOverLimit\n",
               "\tcase r.IndexGapCount > indexGapDowngradeMax:\n\t\tcode = ReasonIndexGapsOverLimit\n\tcase r.IndexBarMissingLast != \"\":\n\t\tcode = ReasonIndexBarMissing\n")], [GRADES], "순서 맞바꿈: k ≥ 10 을 마지막 봉 구멍 앞으로"),
    ("J50c", [(RG, "\tcase windowUnverified(checkedFrom, w0):\n\t\tcode = ReasonIndexWindowUnverified\n\t\tr.CalendarCheckedFrom, r.WindowOldest = checkedFrom, w0\n\tcase r.IndexBarMissingLast != \"\":\n\t\tcode = ReasonIndexBarMissing\n",
               "\tcase r.IndexBarMissingLast != \"\":\n\t\tcode = ReasonIndexBarMissing\n\tcase windowUnverified(checkedFrom, w0):\n\t\tcode = ReasonIndexWindowUnverified\n\t\tr.CalendarCheckedFrom, r.WindowOldest = checkedFrom, w0\n")], [ORDER], "순서 맞바꿈: 마지막 봉 구멍을 미완료 앞으로"),
    ("J51a", [(RC, "day, vs[m])", "day, vs[MarketKR])")], [MKT], "시장 섞음: run 이 늘 KR 검증 결과(X · 구멍)를 공급자에"),
    ("J51b", [(RJ, "if ls := r.st[m]; len(ls) > 0 && ls[len(ls)-1]", "if ls := r.st[MarketKR]; len(ls) > 0 && ls[len(ls)-1]")], [MKT], "시장 섞음: 리포트 첫 줄이 KR 단계만 봄"),
    ("J52a", [(WC, W_CAP, "\tcase s.a.capped():\n\t\treturn officialCalendarResult{}, \"\", errors.New(\"window call cap\")\n")], [STOPR], "호출 상한 멈춤을 실행 오류로"),
    ("J52b", [(WC, W_TRANS, "\tif officialTransientReasons[res.Reason] || res.Reason == officialReasonCallCap {\n\t\treturn res, \"\", errors.New(\"window transient\")\n\t}\n")], [STOPR], "일시 실패 멈춤을 실행 오류로"),
    ("J52c", [(WC, W_CALBAD, "\t\t\treturn errors.New(\"window calendar\")\n")], [STOPR], "달력 비정상 멈춤을 실행 오류로"),
    ("J52d", [(WC, W_NOANS, "\tcase res.Status != officialStatusOK:\n\t\treturn errors.New(\"window end no answer\")\n")], [ENDQ], "창 끝 답 없음을 실행 오류로"),
    ("J53", [(WC, "\treturn day == s.day && (s.m == MarketKR || stage == stageSignals)\n", "\treturn s.m == MarketKR || stage == stageSignals\n")], [FILLIN], "메우는 단계에서 걸음"),
    ("J54a", [(RJ, "\tcodes := []string{ReasonIndexWindowUnverified, ReasonIndexGapsOverLimit, ReasonIndexRecentGapsOverLimit}\n", "\tcodes := []string{ReasonIndexGapsOverLimit, ReasonIndexWindowUnverified, ReasonIndexRecentGapsOverLimit}\n")], [RLINES], "리포트 일수 줄 코드 혼동(순서)"),
    ("J54b", [(RJ, "\tcase k > indexGapDowngradeMax:\n", "\tcase k >= indexGapDowngradeMax:\n")], [RLINES], "리포트 등급 경계 9/10"),
    ("J54c", [(RJ, "e.Kind != EventGapCapExcessHeld || e.Account != id", "e.Kind != EventCapExcess || e.Account != id")], [RLINES], "보유 초과 줄이 다른 사건(cap_excess)을 셈"),
    ("J55", [(WC, "\t\tif d >= w.x {\n\t\t\treached++", "\t\tif d > w.x {\n\t\t\treached++")], [FIRST], "진행 줄 「몇 번째 봉까지」 경계"),
    ("J56", [(WC, W_ASSIGN, "\tif s.walksHere(day, stage) {\n\t\tin.Day.CalendarCheckedFrom = s.win.x\n\t}\n\tin.Day.CalendarWindowGaps = slices.Clone(s.win.gaps)\n")], [FILLIN], "걷는 단계에만 X 를 적음(늘 적지 않음)"),
    ("J57", [(WC, "\tcase n == 0:\n\t\tw.x = p1\n", "\tcase n == 0:\n\t\tw.x = \"\"\n")], [FIRST, START], "상태 없음에서 X 를 비움(검사 안 함)"),
    ("J58", [(WC, "\tcase w.x == \"\":\n\t\tw.x = prev.refs[n-1].day\n", "\tcase w.x == \"\":\n\t\tw.x = p1\n")], [START], "빈 X(이 칸 전 상태)를 L 이 아니라 P1 로"),
    ("J59", [(WC, "\treturn dates, dates[max(0, len(dates)-ma200Days)], nil\n", "\treturn dates, dates[max(0, len(dates)-ma200Days+1)], nil\n")], [FIRST], "공급자 W0 을 한 봉 뒤로"),
    ("J60", [(SO, "func heldSymbols(", "func r1jSecondInput() DayInput { return DayInput{Market: MarketKR} }\n\nfunc heldSymbols(")], [CENSUS], "비시험 코드에 DayInput 을 만드는 둘째 자리"),
    ("J61", [(RP, "\tr.holdExcessLine(line)                // 보유 초과 · 매도 안 함(r1j) — 0 이어도 냄\n", "")], [RLINES, GOLD], "보유 초과 줄 호출 삭제"),
]
M += J
M = [(mid, ops, need, desc) for mid, ops, need, desc in M]
'''

exec(compile(src[:cut] + R1J + src[cut:], IMPL, "exec"), {"__name__": "r1j_mut", "NEW_GUARD": NEW_GUARD})
