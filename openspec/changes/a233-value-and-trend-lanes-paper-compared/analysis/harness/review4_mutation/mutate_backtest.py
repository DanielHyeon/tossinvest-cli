#!/usr/bin/env python3
"""백테스트 계산 묶음(tasks 3.13 앞 절반 — design D10 147)의 변이 목록.

쓰는 법: python3 -I mutate_backtest.py <분리 워크트리 루트> <기대 HEAD sha> [id ...]

틀(대조군 앞뒤 · 원복 sha256 대조 · 판정)은 옆 파일 mutate.py 의 것을 그대로 쓰고 목록만 바꾼다(-I 라 경로로 직접 싣는다).
B01 ~ B17 은 시험을 쓰기 전에 정한 목록이다(D10 147 「범위 · 검증 계획」 의 열일곱 — 순서 그대로). 한 항목이 두 자리면 a · b 로 나눴다.
B18 ~ B33 은 구현 뒤에 더했다. 앵커는 모두 구현 뒤에 적었다.
"""
import importlib.util
import os

_spec = importlib.util.spec_from_file_location("r4", os.path.join(os.path.dirname(os.path.abspath(__file__)), "mutate.py"))
r4 = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(r4)

# 변이마다 도구 시험 전체(약 4분)를 돌리면 36개에 두 시간이 넘는다. 이 목록의 need 시험은 모두 TestBacktest… 이므로 변이 · 대조군 모두
# 백테스트 시험과 단계 입력 자리 고정 시험만 돌린다(약 2초). 시험 전체는 같은 HEAD 에서 따로 돌렸다(956 통과 · 실패 0 — 커밋 메시지).
# 좁힌 탓에 「다른 시험도 같이 깨졌는가」 는 이 판의 출력에 안 나온다.
RUN = "^(TestBacktest|TestR1jDayInputBuiltInOnePlace)"
_sh = r4.sh


def _narrow_sh(root, cmd, timeout=1200):
    if cmd[:4] == ["go", "test", "-count=1", "-json"]:
        cmd = cmd[:4] + ["-run", RUN] + cmd[4:]
    return _sh(root, cmd, timeout)


r4.sh = _narrow_sh

T_FILLS = ["TestBacktestFillsFromDailyBar"]
T_FUTURE = ["TestBacktestDayInputHasNoFuture"]
T_CAND = ["TestBacktestCandidatesTurnDisclosureRulesOff"]
T_STATS = ["TestBacktestStats"]
T_CMD = ["TestBacktestCommand"]
T_HEAD = ["TestBacktestReportHead"]
T_RANGE = ["TestBacktestResultRange"]
T_REACH = ["TestBacktestReachOffline"]

BAR1 = "\t\t\t{Timestamp: stamp(s.entry), Open: b.Open, High: b.Open, Low: b.Open, Close: b.Open, Volume: b.Volume},\n"
BAR2 = "\t\t\t{Timestamp: stamp(s.entry + 1), Open: b.Open, High: b.High, Low: b.Low, Close: b.Close, Volume: b.Volume},\n"
DIR = '\tif dir == "" {\n\t\treturn fmt.Errorf("%w: --dir 가 필요함(inputs.json 이 있는 폴더 — 기본 자리에 쓰지 않음)", errBacktestUsage)\n\t}\n'
BRANCH = '\tif args[0] == "backtest" {\n\t\terr := backtestCommand(vals, stdout)\n'
HOME = ('\tif args[0] == "backtest" {\n\t\tif _, herr := defaultStateRoot(); herr != nil {\n'
        '\t\t\tfmt.Fprintln(stderr, "a233-lane-paper-compare:", herr)\n\t\t\treturn 1\n\t\t}\n\t\terr := backtestCommand(vals, stdout)\n')
EXCLUDED = '\tp("- 뺀 규칙: 공시 기반 적정가와 상승여력 · 재무 필터 · 레인 A 채점 1 ~ 6 · 논리 손절 · US 실적 추정 구간 · Form 4 · 업종 묶음 · 배당 적립 · 갭 조건(미적용)")\n'

r4.M = [
    ("B01a", "tool", "backtest.go", "\t\tin.Daily[sym] = st.raw[:k:k]\n", "\t\tin.Daily[sym] = st.raw\n", T_FUTURE, "종목 입력이 D 뒤 봉을 봄"),
    ("B01b", "tool", "backtest.go", "IndexDaily: w.index.raw[:k:k], Daily:", "IndexDaily: w.index.raw[:len(w.index.raw)+0*k], Daily:", T_FUTURE, "지수 입력이 D 뒤 봉을 봄"),
    ("B02", "tool", "backtest.go", "TradingDays: w.days[: n+1 : n+1],", "TradingDays: w.days,", T_FUTURE, "거래일 목록이 D 뒤 날을 실음"),
    ("B03", "tool", "backtest.go", "\t\tb := st.raw[k-1]\n", "\t\tb := st.raw[max(k-2, 0)]\n", T_FILLS, "체결 봉을 전날 일봉에서 만듦"),
    ("B04", "tool", "backtest.go", BAR1, BAR1.replace("Close: b.Open", "Close: b.Close"), T_FILLS, "진입 봉 종가가 일봉 종가"),
    ("B05", "tool", "backtest.go", BAR2, BAR2.replace("Open: b.Open", "Open: b.Close"), T_FILLS, "둘째 봉 시가가 일봉 종가"),
    ("B06", "tool", "backtest.go", BAR2, "", T_FILLS + ["TestBacktestStopFillsAtMinOfStopAndOpen"], "둘째 봉을 안 만듦(산 날 손절 미판정)"),
    ("B07", "tool", "backtest.go", BAR1 + BAR2, (BAR1 + BAR2).replace("Volume: b.Volume", "Volume: \"1\""), T_FILLS, "체결 봉에 일봉 거래량을 안 실음(거래량 0 날에도 체결이 섬)"),
    ("B08", "tool", "backtest.go", "\t\t\t\tsum = laneAPass - item7\n", "\t\t\t\tsum = laneAPass + 0*item7\n", T_CAND + ["TestBacktestLaneAEntryAtNextOpen"], "채점 합을 항목 7 에 맞추지 않음(총점이 문턱을 넘음)"),
    ("B09", "tool", "backtest.go", "value = mul(last.close, last.vol).FloatString(backtestValueDigits)", "value = mul(last.close, ratio(\"1\")).FloatString(backtestValueDigits)", T_CAND + ["TestBacktestPriorityByTradedValue"], "시가총액 칸이 거래대금이 아니라 종가"),
    ("B10", "tool", "backtest.go", "\t\tif w.m == MarketKR {\n", "\t\tif true {\n", T_CAND, "US 에 레인 B 후보를 줌"),
    ("B11a", "tool", "backtest.go", "last.Month()-time.Month(months), 1,", "last.Month()-time.Month(min(months, 1)), 1,", ["TestBacktestWindowStart"], "기간 계산이 --months 를 안 봄(늘 1개월)"),
    ("B11b", "tool", "backtest.go", "\tfirst, err := backtestWindowStart(w.days, months)\n", "\tfirst, err := backtestWindowStart(w.days, min(months, 1))\n", T_RANGE + T_CMD, "Backtest 가 기간을 넘기지 않음(늘 1개월)"),
    ("B12", "tool", "backtest_report.go", "case tr.Side == SideSell && open && left.Sign() == 0:", "case tr.Side == SideSell && open && left.Sign() >= 0:", T_STATS, "부분 매도를 완전 청산으로 셈"),
    ("B13", "tool", "backtest_report.go", "\t\t\tif eq.Cmp(peak) > 0 {\n", "\t\t\tif peak.Sign() == 0 {\n", T_STATS, "최대 낙폭이 고점을 안 따라감(첫날 자산이 기준)"),
    ("B14", "tool", "backtest_report.go", "\t\t\tcase everHeld[sym]:\n", "\t\t\tcase false && everHeld[sym]:\n", T_STATS, "보유한 종목을 「보유 못 함」 에 셈"),
    ("B15", "tool", "backtest_report.go", 'c != "" && e.Account == id {', 'c != "" && e.Account != "" {', T_STATS, "상한별 집계가 다른 계좌의 사건을 셈"),
    ("B16a", "tool", "backtest_report.go", '\tp("# 가격 규칙만의 백테스트 — 판정에 쓰지 않음")\n', '\tp("# 백테스트 결과")\n', T_HEAD + T_CMD, "표 머리 첫 줄이 빠짐"),
    ("B16b", "tool", "backtest_report.go", EXCLUDED, "", T_HEAD, "뺀 규칙 줄이 빠짐"),
    ("B17", "tool", "backtest_cmd.go", DIR, '\tif dir == "" {\n\t\tdir = os.TempDir()\n\t}\n', T_CMD, "--dir 없이 다른 자리를 씀"),
    # ── 구현 뒤에 더한 것
    ("B18", "tool", "backtest.go", 'Open: "1", High: "1", Low: "1", Close: "1", Volume: "1"})', 'Open: "2", High: "2", Low: "1", Close: "1", Volume: "1"})', T_FILLS, "지수 분봉이 평탄하지 않음(갭 조건이 섬)"),
    ("B19", "tool", "backtest_report.go", "\t\t\t\t\tif tr.Kind == TradeStop {\n", "\t\t\t\t\tif tr.Kind != \"\" {\n", T_STATS, "모든 완전 청산을 손절로 셈"),
    ("B20", "tool", "backtest_report.go", "st.HoldDays += i - openAt[tr.Symbol]", "st.HoldDays += 1", T_STATS, "보유 거래일을 청산마다 1 로 셈"),
    ("B21", "tool", "backtest_report.go", "case tr.Side == SideBuy && !open:", "case tr.Side == SideBuy:", T_STATS, "추가 매수를 신규 진입으로 셈"),
    ("B22", "tool", "backtest.go", "\tledger := NewLedger()\n", "\tledger := NewLedger()\n\t_ = time.Now()\n", T_REACH, "계산이 벽시계를 읽음"),
    ("B23", "tool", "cli.go", BRANCH, HOME, T_CMD, "backtest 가 기본 상태 루트(홈)를 먼저 풂"),
    ("B24", "tool", "backtest_cmd.go", "\tdec.DisallowUnknownFields()\n", "", T_CMD, "입력 파일의 모르는 칸을 받아들임"),
    ("B25", "tool", "backtest_cmd.go", "\tif in.Market != m {\n", "\tif false && in.Market != m {\n", T_CMD, "입력 파일의 시장이 달라도 돎"),
    ("B26", "tool", "report_cmd.go", "\ts := readState(state)\n", "\ts := readState(state)\n\t_ = backtestCaps\n", T_REACH, "report 가 백테스트 선언에 닿음"),
    ("B27", "tool", "backtest.go", "\t\t\tif sig.Pass {\n", "\t\t\tif sig.Symbol != \"\" {\n", ["TestBacktestLaneBLimitFills"], "탈락한 후보를 「규칙 통과」 에 실음"),
    ("B28", "tool", "backtest.go", "if s, ok := w.stocks[p.Symbol].parsed(day); ok && len(s) > 0 {", "if s, ok := w.stocks[p.Symbol].parsed(w.days[len(w.days)-1]); ok && len(s) > 0 {", T_FUTURE, "총자산이 마지막 날 종가를 봄(D 뒤 봉)"),
    ("B29", "tool", "backtest.go", "\t\t\trec.Equity[a.ID] = fmtMoney(w.m, b.equity)\n", "\t\t\trec.Equity[a.ID] = fmtMoney(w.m, new(big.Rat).Add(a.cash(w.m), new(big.Rat).Mul(b.equity, new(big.Rat))))\n", ["TestBacktestLaneAEntryAtNextOpen"], "총자산에 보유 평가액을 안 넣음(현금만)"),
    ("B30", "tool", "backtest.go", "\t\tif regimeUnjudged(d.RegimeCode) {\n", "\t\tif false && regimeUnjudged(d.RegimeCode) {\n", T_RANGE, "국면 판정 불가 일수를 안 셈"),
    ("B31", "tool", "backtest.go", "\t\tif k == 0 {\n\t\t\tcontinue // 아직", "\t\tif false && k == 0 {\n\t\t\tcontinue // 아직", T_CAND, "아직 봉이 없는 종목을 후보에 넣음"),
    ("B32", "tool", "backtest.go", "Missing: backtestSortedMissing(in.Missing),", "Missing: nil,", T_RANGE + T_HEAD, "받지 못한 구간을 결과에 안 실음"),
    ("B33", "tool", "backtest.go", "\tif n > len(s.good) {\n", "\tif len(s.good) < len(s.dates) {\n", ["TestBacktestRejectsBadInputs"], "종목 해석을 전체 이력으로 판정(D 뒤의 결함 봉이 D 일 입력을 바꿈)"),
]

if __name__ == "__main__":
    r4.main()
