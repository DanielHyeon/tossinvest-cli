package main

// backtest_report.go 는 백테스트 날 기록에서 행동 지표를 세고 결과 표를 만듦(design D11 · D10 147). 값마다 분자 · 분모를 같이 냄.
// 누적 수익률 순위 · 우열 문구는 내지 않음 — 목적은 수익률이 아니라 행동 특성 확인임.

import (
	"fmt"
	"math/big"
	"sort"
	"strings"
)

// 막은 상한 이름(표 2 의 칸 순서).
var backtestCaps = []string{"daily_new_buy_limit", "stock_cap", "cash_floor", "regime_cap"}

// backtestCapOf 는 사건이 「상한이 매수를 막음」 이면 그 상한 이름을 돌려줌("" = 상한이 아닌 까닭).
// 하루 2건은 신호 단계의 not_held, 나머지는 체결 단계에서 수량이 0 이 된 held(qty_zero:<상한>). 구멍으로 내려간 국면 상한(gap_regime_cap)도 국면 상한으로 셈.
func backtestCapOf(e Event) string {
	switch {
	case e.Kind == EventNotHeld && e.Reason == "daily_new_buy_limit":
		return "daily_new_buy_limit"
	case e.Kind != EventHeld:
		return ""
	}
	switch e.Reason {
	case "qty_zero:stock_cap":
		return "stock_cap"
	case "qty_zero:cash_floor":
		return "cash_floor"
	case "qty_zero:regime_cap", "qty_zero:gap_regime_cap":
		return "regime_cap"
	}
	return ""
}

// BacktestAccountStats 는 계좌 하나의 행동 지표임(분자 · 분모를 그대로 둠 — 비율은 표가 계산).
//   - 완전 청산(Closes) = 매도 체결 뒤 보유 수량 0. 신규 진입(Opens) = 보유하지 않던 종목의 매수 체결(추가 매수는 세지 않음).
//   - HoldDays = 완전 청산마다 첫 매수 체결일부터 청산일까지의 거래일 수를 더한 값(같은 날이면 0).
//   - StopCloses = 완전 청산을 만든 체결이 가격 손절(stop)인 수.
//   - Months = 돌린 날짜 범위에 든 서로 다른 달 수.
//   - MaxDrawdown = 일별 총자산이 지나온 고점에서 가장 깊이 내려간 비율(PeakDay → TroughDay, 낙폭이 없으면 두 날짜가 빔).
//   - RulePassed = 규칙을 한 번이라도 통과한 종목 수, NeverHeld = 그중 이 계좌가 한 번도 보유하지 못한 종목 수.
//   - Blocked = 보유하지 못한 종목을 막은 상한별 종목 수(한 종목이 여러 상한에 막혔으면 상한마다 셈), Other = 어느 상한에도 막힌 적 없는 종목 수.
type BacktestAccountStats struct {
	Account     string         `json:"account"`
	Opens       int            `json:"opens"`
	Closes      int            `json:"closes"`
	StopCloses  int            `json:"stop_closes"`
	HoldDays    int            `json:"hold_days"`
	Months      int            `json:"months"`
	MaxDrawdown string         `json:"max_drawdown"`
	PeakDay     string         `json:"peak_day,omitempty"`
	TroughDay   string         `json:"trough_day,omitempty"`
	RulePassed  int            `json:"passed"`
	NeverHeld   int            `json:"never_held"`
	Blocked     map[string]int `json:"blocked"`
	Other       int            `json:"other"`
}

// backtestStats 는 시장 m 의 날 기록에서 계좌별 지표를 셈(계좌 순서 A · B · B-noavg, US 는 A 만).
func backtestStats(m Market, days []BacktestDay) ([]BacktestAccountStats, error) {
	months := map[string]bool{}
	for _, d := range days {
		if len(d.Date) >= len("2006-01") {
			months[d.Date[:len("2006-01")]] = true
		}
	}
	var out []BacktestAccountStats
	for _, id := range backtestAccounts(m) {
		st := BacktestAccountStats{Account: id, Months: len(months), Blocked: map[string]int{}}
		for _, c := range backtestCaps {
			st.Blocked[c] = 0
		}
		openAt, everHeld, passed := map[string]int{}, map[string]bool{}, map[string]bool{}
		peak, worst := new(big.Rat), new(big.Rat)
		peakDay := ""
		for i, d := range days {
			for _, sym := range d.RulePassed[laneOf(id)] {
				passed[sym] = true
			}
			for _, tr := range d.Trades[id] {
				left, err := parseDecimal("position qty", tr.PositionQty)
				if err != nil {
					return nil, fmt.Errorf("a233: backtest: %s account %s %s: %w", d.Date, id, tr.Symbol, err)
				}
				_, open := openAt[tr.Symbol]
				switch {
				case tr.Side == SideBuy && !open:
					openAt[tr.Symbol], everHeld[tr.Symbol] = i, true
					st.Opens++
				case tr.Side == SideSell && open && left.Sign() == 0:
					st.Closes++
					st.HoldDays += i - openAt[tr.Symbol]
					if tr.Kind == TradeStop {
						st.StopCloses++
					}
					delete(openAt, tr.Symbol)
				}
			}
			eq, err := parseDecimal("equity", d.Equity[id])
			if err != nil {
				return nil, fmt.Errorf("a233: backtest: %s account %s: %w", d.Date, id, err)
			}
			if eq.Cmp(peak) > 0 {
				peak, peakDay = eq, d.Date
			}
			if peak.Sign() > 0 {
				if dd := quo(sub(peak, eq), peak); dd.Cmp(worst) > 0 {
					worst, st.PeakDay, st.TroughDay = dd, peakDay, d.Date
				}
			}
		}
		st.MaxDrawdown = worst.FloatString(4)
		st.RulePassed = len(passed)
		blocked := map[string]map[string]bool{}
		for _, d := range days {
			for _, e := range d.Events {
				if c := backtestCapOf(e); c != "" && e.Account == id {
					if blocked[e.Symbol] == nil {
						blocked[e.Symbol] = map[string]bool{}
					}
					blocked[e.Symbol][c] = true
				}
			}
		}
		for sym := range passed {
			switch {
			case everHeld[sym]:
				continue // 한 번이라도 보유한 종목은 그 뒤에 상한에 막혔어도 세지 않음
			case len(blocked[sym]) == 0:
				st.Other++
			}
			st.NeverHeld++
			for c := range blocked[sym] {
				st.Blocked[c]++
			}
		}
		out = append(out, st)
	}
	return out, nil
}

// backtestRatio 는 a ÷ b 를 소수 digits 자리로 적음(b 가 0 이면 부르지 않음).
func backtestRatio(a, b, digits int) string {
	return new(big.Rat).SetFrac64(int64(a), int64(b)).FloatString(digits)
}

const backtestLaneBOnlyKR = "— (레인 B 는 KR 전용)"

// backtestReport 는 결과 표(backtest-report.md)임. 머리 첫 줄 · 뺀 규칙 · 생존편향 · 날짜 범위 · 받지 못한 구간은 spec 이 요구하는 줄.
func backtestReport(res BacktestResult) string {
	var b strings.Builder
	p := func(format string, args ...any) { fmt.Fprintf(&b, format+"\n", args...) }
	p("# 가격 규칙만의 백테스트 — 판정에 쓰지 않음")
	p("")
	p("목적은 수익률이 아니라 행동 특성(보유 기간 · 거래 빈도 · 낙폭 · 손절 비율) 확인임. 누적 수익률 순위 · 우열 문구는 내지 않음.")
	p("")
	p("- 시장: %s · 종목 %d개 · 지정 기간 %d개월", res.Market, res.Symbols, res.Months)
	months := 0
	if len(res.Accounts) > 0 {
		months = res.Accounts[0].Months
	}
	p("- 사용한 날짜 범위: %s ~ %s(첫 신호일 ~ 마지막 봉, 거래일 %d일 · 걸친 달 %d개)", res.FirstDay, res.LastDay, res.TradingDays, months)
	if len(res.Missing) == 0 {
		p("- 받지 못한 종목 · 구간: 없음")
	} else {
		syms, parts := map[string]bool{}, make([]string, 0, len(res.Missing))
		for _, m := range res.Missing {
			syms[m.Symbol] = true
			parts = append(parts, fmt.Sprintf("%s %s ~ %s(%s)", m.Symbol, m.From, m.To, m.Reason))
		}
		p("- 받지 못한 종목 · 구간: %d종목 — %s", len(syms), strings.Join(parts, ", "))
	}
	if f := res.Fetch; f != nil {
		mode := "한도 헤더를 본 적 없음(응답 0)"
		switch f.Mode {
		case fetchModeKnown:
			mode = fmt.Sprintf("한도 헤더 있음 — 본 가장 작은 초당 한도 %d(간격 2초 ÷ %d 에서 시작)", f.Limit, f.Limit)
		case fetchModeUnknown:
			mode = "한도 헤더 없음 — 한도를 몰라서 느리게 감(초당 1회 시작)"
		}
		p("- 일봉 받기: 기준일 %s(이 날짜 앞의 봉만 씀) · %s · 백오프 %d회 · 호출 %d회 · 총 소요 %d초 · 끝 줄 없이 끊긴 실행 %d회(그 실행의 호출 · 시간은 합계에 없음)",
			f.AsOf, mode, f.Backoffs, f.Calls, f.ElapsedSeconds, f.Unfinished)
	}
	p("- 국면 판정 불가 일수: %d일(그날은 모든 매수가 멈춤 — 실시간과 같은 규칙)", res.UnjudgedDays)
	p("- 뺀 규칙: 공시 기반 적정가와 상승여력 · 재무 필터 · 레인 A 채점 1 ~ 6 · 논리 손절 · US 실적 추정 구간 · Form 4 · 업종 묶음 · 배당 적립 · 갭 조건(미적용)")
	p("- 채점이 없어 생긴 대체: 레인 A 1차 수량은 KR 1/3(8 ~ 9점 기준) · US 2/3, 하루 2건 우선순위는 D 일 거래대금(종가 × 거래량) 내림차순")
	p("- 후보군은 현재 시점 상위 N 으로 고정 — 그 사이 상장폐지·편출된 종목이 빠진 생존편향, 미래 정보가 섞임")
	p("- 체결 근사(실시간과 다름): 시장가 진입 = 다음 거래일 시가 · 지정가 = 시가 ≤ 지정가면 시가, 아니면 저가 ≤ 지정가면 지정가 · 손절 = 저가 ≤ 손절선이면 min(손절선, 시가), 같은 날 익절과 겹치면 손절 먼저 · 체결한 날의 고가 · 저가도 손절 · 익절 판정에 씀")
	if res.Market == MarketKR {
		p("- KR 일봉은 NXT 를 포함 — 위 근사의 시가 · 고가 · 저가에 시간외 체결이 섞임")
	}
	p("- 갭 조건이 미적용이므로 갭 동작은 실시간과 비교하지 않음")
	p("- 달력을 받지 않음 — 거래일은 지수 일봉이 있는 날이고 정규장은 표준 시각임. 지수 봉이 빠진 날은 거래일에서도 빠지므로 지수 봉 구멍을 찾을 수 없음")
	p("")
	p("## 표 1 — 행동 지표")
	p("")
	p("| 계좌 | 평균 보유 거래일 | 월평균 신규 진입 | 월평균 완전 청산 | 최대 낙폭 | 손절 발동률 |")
	p("|---|---|---|---|---|---|")
	stats := map[string]BacktestAccountStats{}
	for _, a := range res.Accounts {
		stats[a.Account] = a
	}
	ids := []string{AccountA, AccountB, AccountBNoAvg}
	for _, id := range ids {
		a, ok := stats[id]
		switch {
		case !ok && res.Market == MarketUS:
			p("| %s | %s |", id, backtestLaneBOnlyKR)
			continue
		case !ok:
			continue
		}
		hold, stop := "— (완전 청산 0건)", "— (완전 청산 0건)"
		if a.Closes > 0 {
			hold = fmt.Sprintf("%s (보유일 합 %d ÷ 완전 청산 %d건)", backtestRatio(a.HoldDays, a.Closes, 1), a.HoldDays, a.Closes)
			stop = fmt.Sprintf("%s%% (손절 청산 %d건 ÷ 완전 청산 %d건)", backtestRatio(100*a.StopCloses, a.Closes, 1), a.StopCloses, a.Closes)
		}
		opens, closes := "— (0개월)", "— (0개월)"
		if a.Months > 0 {
			opens = fmt.Sprintf("%s (신규 진입 %d건 ÷ %d개월)", backtestRatio(a.Opens, a.Months, 2), a.Opens, a.Months)
			closes = fmt.Sprintf("%s (완전 청산 %d건 ÷ %d개월)", backtestRatio(a.Closes, a.Months, 2), a.Closes, a.Months)
		}
		dd := "0.00% (낙폭 없음)"
		if a.PeakDay != "" {
			dd = fmt.Sprintf("%s%% (고점 %s → 저점 %s)", mul(mustRat(a.MaxDrawdown), ratio("100")).FloatString(2), a.PeakDay, a.TroughDay)
		}
		p("| %s | %s | %s | %s | %s | %s |", id, hold, opens, closes, dd, stop)
	}
	p("")
	p("최대 낙폭은 일별 총자산(그 시장 현금 + 보유 수량 × 그날 이하 마지막 종가) 기준이고 원화 · 달러를 따로 셈.")
	p("")
	p("## 표 2 — 규칙이 냈는가, 상한이 냈는가")
	p("")
	p("| 계좌 | 규칙 통과 종목 | 한 번도 보유 못 함 | 하루 2건 | 종목 40%% | 현금 20%% | 국면 상한 | 그 밖 |")
	p("|---|---|---|---|---|---|---|---|")
	for _, id := range ids {
		a, ok := stats[id]
		switch {
		case !ok && res.Market == MarketUS:
			p("| %s | %s |", id, backtestLaneBOnlyKR)
			continue
		case !ok:
			continue
		}
		p("| %s | %d | %d | %d | %d | %d | %d | %d |", id, a.RulePassed, a.NeverHeld,
			a.Blocked["daily_new_buy_limit"], a.Blocked["stock_cap"], a.Blocked["cash_floor"], a.Blocked["regime_cap"], a.Other)
	}
	p("")
	p("상한 칸은 「한 번도 보유 못 한 종목」 가운데 그 상한에 막힌 적이 있는 종목 수임. 한 종목이 여러 상한에 막혔으면 상한마다 세므로 합이 「한 번도 보유 못 함」 보다 클 수 있음.")
	p("「그 밖」 은 어느 상한에도 막힌 적 없이 보유하지 못한 종목임(지정가 미도달 · 재진입 대기 · 국면 판정 불가 · 진입 봉 없음 등).")
	return b.String()
}

// backtestSortedMissing 은 받지 못한 구간을 종목 · 시작일 순으로 정렬한 사본임(결과 파일과 표가 입력 순서에 흔들리지 않게).
func backtestSortedMissing(ms []BacktestMissing) []BacktestMissing {
	out := append([]BacktestMissing(nil), ms...)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Symbol != out[j].Symbol {
			return out[i].Symbol < out[j].Symbol
		}
		return out[i].From < out[j].From
	})
	return out
}
