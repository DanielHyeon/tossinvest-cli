package main

import (
	"fmt"
	"testing"
)

// laneAScenario 는 마지막 날(days[n-1])에 신호를 내는 시장 m 의 입력 묶음임.
func laneAScenario(t *testing.T, m Market, specs map[string][]dspec) (scenario, string) {
	t.Helper()
	n := 0
	for _, s := range specs {
		n = max(n, len(s))
	}
	days := tradingDays(t, "2025-01-01", n+2)
	sc := scenario{m: m, days: days, index: dailyFor(t, m, days[:n], risingIndex(n)), daily: map[string][]DailyBar{}}
	for sym, s := range specs {
		sc.daily[sym] = dailyFor(t, m, days[n-len(s):n], s) // 모든 종목이 신호일 days[n-1] 에 끝남
	}
	return sc, days[n-1]
}

func ctxFor(t *testing.T, in DayInput) *dayCtx {
	t.Helper()
	c, err := newDayCtx(in, RegimeResult{})
	if err != nil {
		t.Fatalf("newDayCtx: %v", err)
	}
	return c
}

func sigOf(t *testing.T, sigs []CandidateSignal, sym string) CandidateSignal {
	t.Helper()
	for _, s := range sigs {
		if s.Symbol == sym {
			return s
		}
	}
	t.Fatalf("no signal for %s in %+v", sym, sigs)
	return CandidateSignal{}
}

// recoverySpecs 는 20일선 아래로 9일 내려갔다가 마지막 날 거래량 vol 로 20일선 위(전고점 1254 위)로 회복하는 260봉임.
func recoverySpecs(vol string) []dspec {
	out := make([]dspec, 260)
	for i := 0; i < 250; i++ {
		c := 1000 + i
		out[i] = dspec{fmt.Sprint(c), fmt.Sprint(c + 5), fmt.Sprint(c - 5), fmt.Sprint(c), "1000"}
	}
	for i := 250; i < 259; i++ {
		out[i] = dspec{"1200", "1205", "1195", "1200", "1000"}
	}
	out[259] = dspec{"1236", "1262", "1235", "1260", vol}
	return out
}

// TestLaneAPriceRules 는 레인 A 의 가격 규칙(항목 7·진입 조건·추격 금지)과 입력 결측 보류를 후보 판정으로 고정함(design D5).
func TestLaneAPriceRules(t *testing.T) {
	short := laneAPullback(260)[11:] // 249봉 — 52주 고가 계산 불가
	chase := laneAPullback(260)
	chase[259] = dspec{"1262", "1262", "1240", "1262", "1000"} // 전고점 1263 의 3% 안 아래
	noDip := laneAPullback(260)
	noDip[259] = dspec{"1262", "1272", "1251", "1270", "1000"} // 저가 1251 > 20일선 1250.05
	sc, d := laneAScenario(t, MarketKR, map[string][]dspec{
		"PULL": laneAPullback(260), "REC": recoverySpecs("1500"), "REC1499": recoverySpecs("1499"),
		"CHASE": chase, "NODIP": noDip, "SHORT": short, "LOW": laneAPullback(260), "NOITEM": laneAPullback(260),
	})
	low := candA("LOW")
	low.Item2, low.Item3 = intp(1), intp(0) // 1+0+2+2 + 항목7 2 = 7
	noItem := candA("NOITEM")
	noItem.Item3 = nil
	in := sc.input(d, []CandidateA{candA("PULL"), candA("REC"), candA("REC1499"), candA("CHASE"), candA("NODIP"), candA("SHORT"), low, noItem, candA("GONE")}, nil)
	sigs := evalLaneA(ctxFor(t, in))
	cases := []struct {
		sym, reason, entry string
		total              int
	}{
		{"PULL", "", EntryPullback, 10},
		{"REC", "", EntryRecovery, 10},
		// 가격 탈락 후보는 공시 입력 검사 전에 멈추므로 total 이 없음(W2a 순서 — 사람 결정 2026-12-07).
		{"REC1499", "no_entry_setup", "", -1},
		{"CHASE", "near_resistance", EntryPullback, -1},
		{"NODIP", "no_entry_setup", "", -1},
		{"SHORT", "history_short", "", -1},
		// 가격을 통과한 뒤 공시 쪽에서 걸린 후보는 진입 형태가 이미 기록됨.
		{"LOW", "total_below_8", EntryPullback, 7},
		{"NOITEM", "input_missing", EntryPullback, -1},
		{"GONE", "daily_missing", "", -1},
	}
	for _, c := range cases {
		s := sigOf(t, sigs, c.sym)
		total := -1
		if s.Total != nil {
			total = *s.Total
		}
		if s.Reason != c.reason || s.Pass != (c.reason == "") || s.Entry != c.entry || total != c.total || s.CloseSource != dailyCloseSource[MarketKR] {
			t.Errorf("%s: signal = {pass %v reason %q entry %q total %d src %q}, want {reason %q entry %q total %d}",
				c.sym, s.Pass, s.Reason, s.Entry, total, s.CloseSource, c.reason, c.entry, c.total)
		}
	}
}

// TestLaneAItem7 은 항목 7 점수(2·1·0)와 역배열 판정을 고정함.
func TestLaneAItem7(t *testing.T) {
	falling := make([]dspec, 260)
	for i := range falling {
		c := 2000 - i
		falling[i] = dspec{fmt.Sprint(c), fmt.Sprint(c + 5), fmt.Sprint(c - 5), fmt.Sprint(c), "1000"}
	}
	far := laneAPullback(260)
	far[259] = dspec{"1262", "1500", "1240", "1270", "1000"} // 52주 고가 1500 → 1270 < 1350(-10%)
	cases := []struct {
		name    string
		specs   []dspec
		score   int
		inverse bool
	}{
		{"all up near high", laneAPullback(260), 2, false},
		{"far below 52w high", far, 1, false},
		{"inverse falling", falling, 0, true},
	}
	for _, c := range cases {
		days := tradingDays(t, "2025-01-01", len(c.specs))
		s, err := parseSeries(MarketKR, dailyFor(t, MarketKR, days, c.specs))
		if err != nil {
			t.Fatal(err)
		}
		score, inv, _, err := laneAItem7(s)
		if err != nil || score != c.score || inv != c.inverse {
			t.Errorf("%s: item7 = %d inverse %v err %v, want %d %v", c.name, score, inv, err, c.score, c.inverse)
		}
	}
}

// TestLaneAFractionAndCap 은 1차 수량 비율(10점 2/3, 8~9점 1/3, US 2/3, 역배열 1/3)과 총 노출 상한(US 200일선 아래 50%)을 고정함.
func TestLaneAFractionAndCap(t *testing.T) {
	fr := []struct {
		m       Market
		total   int
		inverse bool
		want    string
	}{
		{MarketKR, 10, false, "2/3"}, {MarketKR, 9, false, "1/3"}, {MarketKR, 8, false, "1/3"},
		{MarketUS, 8, false, "2/3"}, {MarketKR, 10, true, "1/3"}, {MarketUS, 10, true, "1/3"},
	}
	for _, c := range fr {
		if got := laneAFraction(c.m, c.total, c.inverse).RatString(); got != c.want {
			t.Errorf("laneAFraction(%s, %d, %v) = %s, want %s", c.m, c.total, c.inverse, got, c.want)
		}
	}
	caps := []struct {
		m      Market
		regime string
		want   string
	}{
		{MarketKR, RegimeOffense, "9/10"}, {MarketKR, RegimeNeutral, "7/10"}, {MarketKR, RegimeDefense, "1/2"},
		{MarketUS, RegimeOffense, "9/10"}, {MarketUS, RegimeNeutral, "1/2"}, {MarketUS, RegimeDefense, "1/2"},
		// 사람 결정 5b: 20일선 아래·200일선 위 중립은 ONEQ 가 200일선 위라 US 50% 제한 없음.
		{MarketUS, CodeBelow20Above200, "7/10"}, {MarketKR, CodeBelow20Above200, "7/10"},
	}
	for _, c := range caps {
		r := RegimeResult{Regime: c.regime}
		if c.regime == CodeBelow20Above200 {
			r = RegimeResult{Regime: RegimeNeutral, Code: CodeBelow20Above200, Reason: ReasonBelow20Above200}
		}
		if got := laneACap(c.m, r).RatString(); got != c.want {
			t.Errorf("laneACap(%s, %s) = %s, want %s", c.m, c.regime, got, c.want)
		}
	}
}

// TestLaneAUSEarningsWindow 는 US 실적 추정 구간이면 미보유 사유 earnings_window_estimate, 결측이면 보류임을 고정함(design D5).
func TestLaneAUSEarningsWindow(t *testing.T) {
	sc, d := laneAScenario(t, MarketUS, map[string][]dspec{"IN": laneAPullback(260), "UNK": laneAPullback(260), "OUT": laneAPullback(260)})
	in, unk := candA("IN"), candA("UNK")
	in.USEarningsWindow, unk.USEarningsWindow = bPtr(true), nil
	sigs := evalLaneA(ctxFor(t, sc.input(d, []CandidateA{in, unk, candA("OUT")}, nil)))
	for sym, want := range map[string]string{"IN": "earnings_window_estimate", "UNK": "earnings_window_unknown", "OUT": ""} {
		if s := sigOf(t, sigs, sym); s.Reason != want {
			t.Errorf("%s: reason %q, want %q", sym, s.Reason, want)
		}
	}
}

// TestLaneADailyLimitAndPriority 는 하루 신규 매수 2건과 우선순위(점수↓ → 시총↓ → 코드)를 고정함.
func TestLaneADailyLimitAndPriority(t *testing.T) {
	sc, d := laneAScenario(t, MarketKR, map[string][]dspec{"P1": laneAPullback(260), "P2": laneAPullback(260), "P3": laneAPullback(260), "P4": laneAPullback(260)})
	p1, p2, p3, p4 := candA("P1"), candA("P2"), candA("P3"), candA("P4")
	p1.Item2 = intp(1) // 9점
	p2.MarketCap = sPtr("500")
	p3.MarketCap = sPtr("900")
	p4.MarketCap = sPtr("900")
	c := ctxFor(t, sc.input(d, []CandidateA{p1, p2, p3, p4}, nil))
	for sym := range sc.daily {
		c.closeD[sym] = ratio("1270")
	}
	a := NewLedger().Accounts[0]
	log := DayLog{Trades: map[string][]Trade{}}
	if err := a.laneASignals(c, evalLaneA(c), &log); err != nil {
		t.Fatal(err)
	}
	mustLen(t, "orders", a.Orders, 2)
	// P3·P4 는 10점·시총 900 동률 → 코드 순, P2 는 10점·시총 500, P1 은 9점.
	for i, want := range []string{"P3", "P4"} {
		o := a.Orders[i]
		if o.Symbol != want || !o.New || o.Budget != "800000" || o.Kind != OrderEntry || o.High52 != "1272" {
			t.Errorf("order %d = %+v, want %s new budget 800000 (40%% × 2/3 × 3,000,000) high52 1272", i, o, want)
		}
	}
	var limited []string
	for _, e := range log.Events {
		if e.Kind == EventNotHeld && e.Reason == "daily_new_buy_limit" {
			limited = append(limited, e.Symbol)
		}
	}
	if fmt.Sprint(limited) != "[P2 P1]" {
		t.Errorf("daily-limit not_held = %v, want [P2 P1]", limited)
	}
}
