package main

import (
	"fmt"
	"math/big"
	"slices"
	"testing"
)

// laneb_v1_test.go 는 V1 로트(사람 결정 D10 77 · 78 — 레인 B 계좌 B 의 물타기를 ATR 로)의 시험임.

// trBars 는 [고가, 저가, 종가] 줄에서 날짜 없는 일봉 시리즈를 만듦("" = 그 값이 빠진 봉).
func trBars(rows ...[3]string) []dayBar {
	val := func(v string) *big.Rat {
		if v == "" {
			return nil
		}
		return ratio(v)
	}
	out := make([]dayBar, len(rows))
	for i, r := range rows {
		out[i] = dayBar{high: val(r[0]), low: val(r[1]), close: val(r[2])}
	}
	return out
}

// TestATR14Definition 은 ATR14 정의를 고정함(D10 77 · 78 §5): TR = max(고가−저가, |고가−전일 종가|, |저가−전일 종가|),
// 최근 14개 TR 의 단순평균(Wilder 평활 아님), TR 14개(봉 15개) 미만이거나 창 안 봉의 고가 · 저가 · 전일 종가가 비면 결측.
func TestATR14Definition(t *testing.T) {
	flat := [3]string{"102", "99", "101"} // TR = max(3, 1, 2) = 3
	withLast := func(n int, last [3]string) []dayBar {
		return trBars(append(slices.Repeat([][3]string{flat}, n), last)...)
	}
	// wilder 앞쪽 15개 TR 이 30, 그 뒤 14개 TR 이 3 — 단순평균은 3, Wilder(첫 14개 단순평균을 씨앗으로 (앞값 × 13 + TR) ÷ 14)는 3 보다 큼.
	big30 := [3]string{"130", "100", "101"} // 전일 종가 101 기준 TR = max(30, 29, 1) = 30
	wilder := trBars(append(append([][3]string{flat}, slices.Repeat([][3]string{big30}, 15)...), slices.Repeat([][3]string{flat}, 14)...)...)
	// head 둘째 봉의 TR 만 크고(전일 101 기준 max(150, 99, 51) = 150) 그 뒤 14개는 3 — 최근 14개만 쓰면 3, 처음 14개를 쓰면 3 이 아님.
	head := trBars(append([][3]string{flat, {"200", "50", "101"}}, slices.Repeat([][3]string{flat}, 14)...)...)
	cases := []struct {
		name string
		s    []dayBar
		want string // "" = 결측
	}{
		{"15 flat bars", trBars(slices.Repeat([][3]string{flat}, 15)...), "3"},
		{"14 bars missing", trBars(slices.Repeat([][3]string{flat}, 14)...), ""},
		{"no bars missing", nil, ""},
		// 갭 상승: 고가 110 · 저가 108 · 전일 종가 101 → TR = max(2, 9, 7) = 9 → (13 × 3 + 9) ÷ 14 = 48/14.
		{"gap up uses |high - prev close|", withLast(14, [3]string{"110", "108", "109"}), "24/7"},
		// 갭 하락: 고가 94 · 저가 92 · 전일 종가 101 → TR = max(2, 7, 9) = 9.
		{"gap down uses |low - prev close|", withLast(14, [3]string{"94", "92", "93"}), "24/7"},
		{"only the latest 14 TRs", head, "3"},
		{"simple mean, not Wilder", wilder, "3"},
		// 창 첫 TR 만 9(갭 상승), 나머지 13개 3 — 단순평균 48/14. 창 안에서 첫 TR 을 씨앗으로 이은 Wilder 는 3 + 6 × (13/14)^13 이라 다름.
		{"large TR at window start", trBars(append([][3]string{flat, {"110", "108", "109"}}, slices.Repeat([][3]string{[3]string{"110", "107", "109"}}, 13)...)...), "24/7"},
		{"missing high in window", withLast(14, [3]string{"", "99", "101"}), ""},
		{"missing low in window", withLast(14, [3]string{"102", "", "101"}), ""},
		{"missing first prev close in window", trBars(append([][3]string{{"102", "99", ""}}, slices.Repeat([][3]string{flat}, 14)...)...), ""}, // 창 첫 봉(w[0])은 종가만 씀
		{"missing prev close in window", trBars(append(append(slices.Repeat([][3]string{flat}, 13), [3]string{"102", "99", ""}), flat)...), ""},
		// 창(마지막 15봉) 밖 봉의 결측은 값에 안 들어감.
		{"missing high outside window", trBars(append([][3]string{{"", "99", "101"}}, slices.Repeat([][3]string{flat}, 15)...)...), "3"},
	}
	for _, c := range cases {
		v, ok := atr14(c.s)
		got := ""
		if ok {
			got = v.RatString()
		}
		if got != c.want || ok != (c.want != "") {
			t.Errorf("%s: atr14 = %q ok %v, want %q", c.name, got, ok, c.want)
		}
	}
	// Wilder 값이 실제로 다름을 보임(위 「simple mean, not Wilder」 행이 정의를 가르는 입력이라는 증거): 씨앗 = TR 1~14 평균 30, 그 뒤 TR 15 = 30,
	// TR 16~29 = 3 을 (앞값 × 13 + TR) ÷ 14 로 이으면 3 보다 큼.
	w := new(big.Rat).SetInt64(30)
	for i := 0; i < 15; i++ {
		tr := ratio("3")
		if i == 0 {
			tr = ratio("30")
		}
		w = quo(add(mul(w, ratio("13")), tr), ratio("14"))
	}
	if w.Cmp(ratio("3")) <= 0 {
		t.Fatalf("Wilder control = %s, want > 3 (the wilder input would not separate the definitions)", w.RatString())
	}
}

// TestRoundHalfEven 은 발동가 반올림을 고정함(D10 77 · 78 §3 — 155,036 − 1.5 × 8,093 = 142,896.5 → 142,896, 파이썬 round 와 같음).
func TestRoundHalfEven(t *testing.T) {
	for _, c := range []struct{ x, want string }{
		{"142896.5", "142896"}, // 짝수 + 0.5 → 내림 쪽
		{"142897.5", "142898"}, // 홀수 + 0.5 → 올림 쪽
		{"142895.75", "142896"},
		{"142896.25", "142896"},
		{"142896", "142896"},
		{"0.5", "0"},
	} {
		if got := roundHalfEven(ratio(c.x), priceUnit[MarketKR]).RatString(); got != c.want {
			t.Errorf("roundHalfEven(%s) = %s, want %s", c.x, got, c.want)
		}
	}
	if got := roundHalfEven(ratio("1.005"), priceUnit[MarketUS]).RatString(); got != "1" { // US 0.01 단위: 100.5 센트 → 100(짝수)
		t.Errorf("roundHalfEven(1.005, 0.01) = %s, want 1", got)
	}
}

// atrTailTR 은 TR 14개가 trs 인 마지막 15봉임: 저가 140,000 · 종가 145,000 · 고가 140,000 + TR(마지막 봉만 종가 closeD).
// TR ≥ 5,000 이면 TR = max(TR, TR − 5,000, |140,000 − 145,000| = 5,000) = TR(전일 종가 145,000 기준 — 마지막 봉의 종가는 TR 에 안 들어감).
func atrTailTR(closeD string, trs []int) []dspec {
	out := []dspec{{"145000", "148093", "140000", "145000", "1000"}}
	for _, tr := range trs {
		out = append(out, dspec{"145000", fmt.Sprint(140000 + tr), "140000", "145000", "1000"})
	}
	out[len(out)-1].c = closeD
	return out
}

// atrTail 은 ATR14 가 정확히 8,093 인 마지막 15봉(사람이 준 시험값 — 모든 TR = 8,093).
func atrTail(closeD string) []dspec {
	trs := make([]int, 14)
	for i := range trs {
		trs[i] = 8093
	}
	return atrTailTR(closeD, trs)
}

// atrTail7942 는 ATR14 = 111,200 ÷ 14 = 7,942.857…(TR 13개 7,943 + 1개 7,941)인 마지막 15봉임(2026-12-08 확인 시험값 — ATR 7,942.86).
func atrTail7942(closeD string) []dspec {
	trs := make([]int, 14)
	for i := range trs {
		trs[i] = 7943
	}
	trs[13] = 7941
	return atrTailTR(closeD, trs)
}

// v1Holding 은 직전 매수 체결가 155,036 · 직전 매수 4주 · 평단 160,000 · 직전 레그가 158,000 인 계좌 id 의 보유와 신호일 입력임.
// 평단 · 레그가를 직전 매수가와 다르게 둬 기준가를 잘못 고른 구현이 다른 발동가를 내게 함. tail 은 마지막 봉들(나머지는 laneBBase).
func v1Holding(t *testing.T, id string, n int, tail []dspec, cand CandidateB, p func(*Position)) (*Account, *dayCtx) {
	t.Helper()
	days := tradingDays(t, "2025-01-01", n)
	specs := laneBBase(n)
	copy(specs[n-len(tail):], tail)
	sc := scenario{m: MarketKR, days: days, index: dailyFor(t, MarketKR, days, risingIndex(n)), daily: map[string][]DailyBar{"S": dailyFor(t, MarketKR, days, specs)}}
	cand.Symbol = "S"
	c := ctxFor(t, sc.input(days[n-1], nil, []CandidateB{cand}))
	l := NewLedger()
	a := &l.Accounts[map[string]int{AccountB: 1, AccountBNoAvg: 2}[id]]
	a.Cash[MarketKR] = "2700000"
	pos := Position{Market: MarketKR, Symbol: "S", Sector: "C26", Qty: "4", AvgPrice: "160000.0000", Invested: "640000", EntryDate: "2025-02-21",
		Legs: 1, LastLegPrice: "158000", LastLegDate: "2025-02-21", LastBuyPrice: "155036", LastBuyQty: "4"}
	if p != nil {
		p(&pos)
	}
	a.Positions = []Position{pos}
	return a, c
}

type v1Out struct {
	Orders []Order
	Events []Event
}

func v1Run(t *testing.T, a *Account, c *dayCtx, sigs []CandidateSignal) v1Out {
	t.Helper()
	log := DayLog{Trades: map[string][]Trade{}}
	if err := a.laneBSignals(c, sigs, &log); err != nil {
		t.Fatal(err)
	}
	var out v1Out
	for _, o := range a.Orders {
		out.Orders = append(out.Orders, Order{Kind: o.Kind, Side: o.Side, Qty: o.Qty, Limit: o.Limit, AveragingTranche: o.AveragingTranche, Leg: o.Leg, Reason: o.Reason})
	}
	for _, e := range log.Events {
		out.Events = append(out.Events, Event{Kind: e.Kind, Reason: e.Reason})
	}
	return out
}

func avgOrder(qty, limit string, tranche int) []Order {
	return []Order{{Kind: OrderLimit, Side: SideBuy, Qty: qty, Limit: limit, AveragingTranche: tranche}}
}

// TestAveragingATRTrigger 는 발동을 고정함(D10 77 · 78): 종가 ≤ 발동가, 발동가 = 직전 매수 체결가 − 1.5 × ATR14 를 1원 단위 반올림(0.5 는 짝수 쪽).
// 사람 시험값: 155,036 − 1.5 × 8,093 = 142,896.5 → 142,896 — 종가 142,896 발동, 142,897 발동 안 함.
// 수량 = 직전 차수 수량 × 0.03 을 1주 단위로 올림(최소 1주), 지정가 = 종가 × 0.99 내림(방어 × 0.98)은 그대로.
func TestAveragingATRTrigger(t *testing.T) {
	cases := []struct {
		name    string
		id      string
		closeD  string
		pos     func(*Position)
		defense bool
		want    []Order
		tail    func(string) []dspec // nil = atrTail(ATR 8,093)
		atr     string
	}{
		// 155,036 − 1.5 × 55,600/7 = 143,121.71… → 143,122(확인 시험값), 143,122 × 0.99 = 141,690.78 → 141,690.
		{"ATR 7942.86 triggers at 143122", AccountB, "143122", nil, false, avgOrder("1", "141690", 1), atrTail7942, "55600/7"},
		{"ATR 7942.86 no trigger at 143123", AccountB, "143123", nil, false, nil, atrTail7942, "55600/7"},
		// 142,896 × 0.99 = 141,467.04 → 141,467, 4 × 0.03 = 0.12 → 1주.
		{"human value triggers at 142896", AccountB, "142896", nil, false, avgOrder("1", "141467", 1), nil, ""},
		{"human value no trigger at 142897", AccountB, "142897", nil, false, nil, nil, ""},
		// 155,037 − 12,139.5 = 142,897.5 → 142,898(홀수 + 0.5 는 올림 쪽) — 내림 · 반올림 없음이면 142,898 이 발동 안 함.
		{"odd half rounds up", AccountB, "142898", func(p *Position) { p.LastBuyPrice = "155037" }, false, avgOrder("1", "141469", 1), nil, ""},
		{"odd half one above", AccountB, "142899", func(p *Position) { p.LastBuyPrice = "155037" }, false, nil, nil, ""},
		// 142,896 × 0.98 = 140,038.08 → 140,038.
		{"defense limit", AccountB, "142896", nil, true, avgOrder("1", "140038", 1), nil, ""},
		{"qty 100 -> 3", AccountB, "142896", func(p *Position) { p.LastBuyQty = "100" }, false, avgOrder("3", "141467", 1), nil, ""},
		{"qty 34 -> 2", AccountB, "142896", func(p *Position) { p.LastBuyQty = "34" }, false, avgOrder("2", "141467", 1), nil, ""},
		{"qty 1 -> 1", AccountB, "142896", func(p *Position) { p.LastBuyQty = "1" }, false, avgOrder("1", "141467", 1), nil, ""},
		{"third tranche", AccountB, "142896", func(p *Position) { p.Tranches = 2; p.LastBuyQty = "34" }, false, avgOrder("2", "141467", 3), nil, ""},
		{"noavg never averages", AccountBNoAvg, "142896", nil, false, nil, nil, ""},
	}
	for _, c := range cases {
		tail, atr := atrTail, "8093"
		if c.tail != nil {
			tail, atr = c.tail, c.atr
		}
		a, ctx := v1Holding(t, c.id, 300, tail(c.closeD), candB("S", "0.9"), c.pos)
		if v, ok := atr14(ctx.series["S"]); !ok || v.RatString() != atr {
			t.Fatalf("%s: fixture ATR = %v %v, want %s", c.name, v, ok, atr)
		}
		if c.defense {
			ctx.regime.Regime = RegimeDefense
		}
		got := v1Run(t, a, ctx, evalLaneB(ctx))
		if jsonOf(t, got.Orders) != jsonOf(t, c.want) || len(got.Events) != 0 {
			t.Errorf("%s: orders %s events %+v, want %s and no events", c.name, jsonOf(t, got.Orders), got.Events, jsonOf(t, c.want))
		}
	}
}

// TestAveragingATRGuardsStillApply 는 그대로인 규칙이 새 발동 조건에서도 닿음을 고정함: 3차 소진(averaging_exhausted), 논리 손절 판정 불가면 금지,
// 조건이 안 닿으면 사건도 없음.
func TestAveragingATRGuardsStillApply(t *testing.T) {
	cases := []struct {
		name   string
		closeD string
		cand   CandidateB
		pos    func(*Position)
		events []Event
	}{
		{"fourth is exhausted", "142896", candB("S", "0.9"), func(p *Position) { p.Tranches = 3 }, []Event{{Kind: EventAveragingExhausted}}},
		{"exhausted only when the condition is met", "142897", candB("S", "0.9"), func(p *Position) { p.Tranches = 3 }, nil},
		{"logic unknown blocks", "142896", CandidateB{Upside: sPtr("0.9"), FilterPass: bPtr(true)}, nil, []Event{{Kind: EventAveragingBlocked, Reason: "logic_stop_unknown"}}},
	}
	for _, c := range cases {
		a, ctx := v1Holding(t, AccountB, 300, atrTail(c.closeD), c.cand, c.pos)
		got := v1Run(t, a, ctx, evalLaneB(ctx))
		if len(got.Orders) != 0 || jsonOf(t, got.Events) != jsonOf(t, c.events) {
			t.Errorf("%s: orders %s events %s, want none and %s", c.name, jsonOf(t, got.Orders), jsonOf(t, got.Events), jsonOf(t, c.events))
		}
	}
}

// TestAveragingATRUnavailable 는 ATR 결측을 고정함(D10 77 · 78): B 는 물타기 주문 없음 + averaging_blocked/atr_unavailable,
// B-noavg 는 기록 없음, 0 으로 대체하지 않음 — 0 이면 발동가 = 직전 매수가 155,036 이라 종가 155,000 이 발동함(그 입력으로 주문 없음을 단언).
func TestAveragingATRUnavailable(t *testing.T) {
	short := make([]dspec, 14) // 일봉 14개뿐(TR 13개) — 결측
	for i := range short {
		short[i] = dspec{"145000", "148093", "140000", "145000", "1000"}
	}
	short[13].c = "155000"
	for _, c := range []struct {
		id     string
		events []Event
	}{
		{AccountB, []Event{{Kind: EventAveragingBlocked, Reason: "atr_unavailable"}}},
		{AccountBNoAvg, nil},
	} {
		a, ctx := v1Holding(t, c.id, 14, short, candB("S", "0.9"), nil)
		if _, ok := atr14(ctx.series["S"]); ok {
			t.Fatalf("fixture ATR available")
		}
		got := v1Run(t, a, ctx, evalLaneB(ctx))
		if len(got.Orders) != 0 || jsonOf(t, got.Events) != jsonOf(t, c.events) {
			t.Errorf("%s: orders %s events %s, want none and %s", c.id, jsonOf(t, got.Orders), jsonOf(t, got.Events), jsonOf(t, c.events))
		}
	}
}

// TestAveragingATRUnavailableSkipsLegs 는 ATR 결측일 때 정규 레그 2 · 3 도 그 회차에 안 냄을 고정함(사람 회신 2026-12-10 2절 「결측(값이 없음)이면
// 새 주문을 하나도 만들지 않는다 — 레그 2·3 포함. 사유 코드 atr_unavailable를 레그 건너뜀에도 붙여라」 — 옛 이름 …KeepsLegs, D10 78 Manager 기본값을 바꿈).
// 일봉 해석(parseSeries)은 고가 · 저가가 빠진 봉을 거절하므로 레그가 가능한 이력(52주 이상)에서 ATR 이 결측인 입력은 해석 경로로 만들 수 없음 —
// 판정(evalLaneB) 뒤 창 안 봉 하나의 고가를 지워 그 상태를 직접 만듦(ATR 0 아님 — 값 없음). 두 계좌 주문 없음, 레그 조건이 맞았으므로 두 계좌에 leg_blocked,
// B 에만 averaging_blocked.
func TestAveragingATRUnavailableSkipsLegs(t *testing.T) {
	for _, id := range []string{AccountB, AccountBNoAvg} {
		// 종가 1,050 ≥ 직전 레그가 1,020, 다른 ISO 주, 후보 통과 → 결측이 아니면 레그 2(지정가 1,050 × 0.98 = 1,029)가 서는 날.
		a, ctx := laneBHolding(t, id, "1050", "2025-02-21", candB("S", "0.9"), nil)
		sigs := evalLaneB(ctx)
		s := ctx.series["S"]
		bar := s[len(s)-3]
		bar.high = nil
		s[len(s)-3] = bar
		if _, ok := atr14(s); ok {
			t.Fatalf("fixture ATR available")
		}
		got := v1Run(t, a, ctx, sigs)
		legBlocked := Event{Kind: EventLegBlocked, Reason: "atr_unavailable"}
		wantEv := map[string][]Event{AccountB: {{Kind: EventAveragingBlocked, Reason: "atr_unavailable"}, legBlocked}, AccountBNoAvg: {legBlocked}}[id]
		if len(got.Orders) != 0 || jsonOf(t, got.Events) != jsonOf(t, wantEv) {
			t.Errorf("%s: orders %s events %s, want none and %s", id, jsonOf(t, got.Orders), jsonOf(t, got.Events), jsonOf(t, wantEv))
		}
	}
}
