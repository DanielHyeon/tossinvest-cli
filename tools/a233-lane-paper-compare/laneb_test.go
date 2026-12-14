package main

import (
	"testing"
)

func seriesOf(t *testing.T, m Market, specs []dspec) []dayBar {
	t.Helper()
	days := tradingDays(t, "2025-01-01", len(specs))
	s, err := parseSeries(m, dailyFor(t, m, days, specs))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// TestLaneBChart 는 차트 조건(1~2년 주봉 최고÷최저 2~3배, 26주 종가 범위 ≤ 25%, 종가 ≤ 26주 중앙)의 경계를 고정함.
func TestLaneBChart(t *testing.T) {
	head := func(h string) []dspec {
		s := laneBBase(300)
		for i := 0; i < 100; i++ {
			s[i] = dspec{h, h, h, h, "1000"}
		}
		return s
	}
	week := func(close string) []dspec { // 끝에서 50~46번째 봉(한 주) 종가를 바꿈
		s := laneBBase(300)
		for i := 250; i < 255; i++ {
			s[i] = dspec{close, close, close, close, "1000"}
		}
		return s
	}
	last := func(close string) []dspec {
		s := laneBBase(300)
		s[299] = dspec{close, "1060", "990", close, "1000"}
		return s
	}
	cases := []struct {
		name  string
		specs []dspec
		want  string
	}{
		{"base", laneBBase(300), ""},
		{"ratio exactly 2", head("1980"), ""},
		{"ratio 1.99", head("1970"), "chart_range_ratio"},
		{"ratio exactly 3", head("2970"), ""},
		{"ratio 3.01", head("2980"), "chart_range_ratio"},
		{"sideways exactly 25%", week("1312.5"), ""},
		{"sideways 25.1%", week("1313.6"), "chart_not_sideways"},
		{"close at mid", last("1050"), ""},
		{"close above mid", last("1051"), "chart_above_mid"},
		{"history short", laneBBase(300)[100:], "history_short"},
	}
	for _, c := range cases {
		if got := laneBChart(seriesOf(t, MarketKR, c.specs)); got != c.want {
			t.Errorf("%s: laneBChart = %q, want %q", c.name, got, c.want)
		}
	}
}

// TestLaneBCandidateReasons 는 레인 B 후보 판정(입력 결측 보류·논리 손절·재무 필터·상승여력 50% 문턱·30~50% 「준비」)을 고정함.
func TestLaneBCandidateReasons(t *testing.T) {
	days := tradingDays(t, "2025-01-01", 300)
	sc := scenario{m: MarketKR, days: days, index: dailyFor(t, MarketKR, days, risingIndex(300)), daily: map[string][]DailyBar{}}
	syms := []string{"OK", "AT50", "R49", "R29", "NEG", "LOGIC", "FILT", "MISS", "NOLOGIC"}
	for _, s := range syms {
		sc.daily[s] = dailyFor(t, MarketKR, days, laneBBase(300))
	}
	logic, filt, miss, nologic := candB("LOGIC", "0.9"), candB("FILT", "0.9"), candB("MISS", "0.9"), candB("NOLOGIC", "0.9")
	logic.LogicStop, filt.FilterPass, miss.Upside, nologic.LogicStop = sPtr("convertible_bond"), bPtr(false), nil, nil
	in := sc.input(days[299], nil, []CandidateB{candB("OK", "0.9"), candB("AT50", "0.5"), candB("R49", "0.49"), candB("R29", "0.29"), candB("NEG", "-0.1"), logic, filt, miss, nologic})
	sigs := evalLaneB(ctxFor(t, in))
	cases := []struct {
		sym, reason string
		ready       bool
	}{
		{"OK", "", false}, {"AT50", "", false}, {"R49", "upside_below_50", true}, {"R29", "upside_below_50", false},
		{"NEG", "upside_below_50", false}, {"LOGIC", "logic_stop", false}, {"FILT", "filter_failed", false},
		{"MISS", "input_missing", false}, {"NOLOGIC", "input_missing", false},
	}
	for _, c := range cases {
		s := sigOf(t, sigs, c.sym)
		if s.Reason != c.reason || s.Ready != c.ready || s.Pass != (c.reason == "") {
			t.Errorf("%s: signal reason %q ready %v pass %v, want %q %v", c.sym, s.Reason, s.Ready, s.Pass, c.reason, c.ready)
		}
	}
}

// laneBHolding 은 레그 1 을 1020 에 294주 산 B 계좌와, 그 다음 신호일의 입력임(종가 closeD, 레그 날짜 legDate).
func laneBHolding(t *testing.T, id, closeD, legDate string, cand CandidateB, p func(*Position)) (*Account, *dayCtx) {
	t.Helper()
	days := tradingDays(t, "2025-01-01", 300)
	specs := laneBBase(300)
	specs[299] = dspec{closeD, "1060", "990", closeD, "1000"}
	sc := scenario{m: MarketKR, days: days, index: dailyFor(t, MarketKR, days, risingIndex(300)), daily: map[string][]DailyBar{"S": dailyFor(t, MarketKR, days, specs)}}
	cand.Symbol = "S"
	c := ctxFor(t, sc.input(days[299], nil, []CandidateB{cand}))
	l := NewLedger()
	a := &l.Accounts[map[string]int{AccountB: 1, AccountBNoAvg: 2}[id]]
	a.Cash[MarketKR] = "2700000"
	pos := Position{Market: MarketKR, Symbol: "S", Sector: "C26", Qty: "294", AvgPrice: "1020.0000", Invested: "299880", EntryDate: legDate,
		Legs: 1, LastLegPrice: "1020", LastLegDate: legDate, LastBuyPrice: "1020", LastBuyQty: "294"}
	if p != nil {
		p(&pos)
	}
	a.Positions = []Position{pos}
	return a, c
}

// TestLaneBAveraging 은 물타기 규칙을 고정함(V1 — D10 77 · 78): 종가 ≤ 직전 매수 체결가 − 1.5 × ATR14(반올림)에서 발동(경계 포함),
// 지정가 종가 × 0.99(방어 × 0.98) 내림, 수량 직전 차수 × 0.03 올림(최소 1주), 4차는 없음(averaging_exhausted), 논리 손절 판정 불가면 금지,
// 사유가 있으면 정리, B-noavg 는 건너뜀. laneBHolding 의 ATR14 = 70(모든 TR = max(1060 − 990, 10, 60)) → 발동가 1020 − 105 = 915.
func TestLaneBAveraging(t *testing.T) {
	week := "2025-02-21" // 신호일(2026-02-24 화)과 다른 ISO 주
	cases := []struct {
		name    string
		id      string
		closeD  string
		cand    CandidateB
		pos     func(*Position)
		defense bool
		want    []Order
		events  []string
	}{
		// 915 × 0.99 = 905.85 → 905, 294 × 0.03 = 8.82 → 9주.
		{"trigger at 1.5 ATR exactly", AccountB, "915", candB("S", "0.9"), nil, false,
			[]Order{{Kind: OrderLimit, Side: SideBuy, Qty: "9", Limit: "905", AveragingTranche: 1}}, nil},
		{"no trigger one above", AccountB, "916", candB("S", "0.9"), nil, false, nil, nil},
		{"defense limit", AccountB, "915", candB("S", "0.9"), nil, true,
			[]Order{{Kind: OrderLimit, Side: SideBuy, Qty: "9", Limit: "896", AveragingTranche: 1}}, nil}, // 915 × 0.98 = 896.7 → 896
		{"third tranche allowed", AccountB, "915", candB("S", "0.9"), func(p *Position) { p.Tranches = 2; p.LastBuyQty = "312" }, false,
			[]Order{{Kind: OrderLimit, Side: SideBuy, Qty: "10", Limit: "905", AveragingTranche: 3}}, nil}, // 312 × 0.03 = 9.36 → 10
		{"fourth is exhausted", AccountB, "915", candB("S", "0.9"), func(p *Position) { p.Tranches = 3 }, false, nil, []string{EventAveragingExhausted}},
		{"logic unknown blocks", AccountB, "915", CandidateB{Upside: sPtr("0.9"), FilterPass: bPtr(true)}, nil, false, nil, []string{EventAveragingBlocked}},
		{"noavg skips silently", AccountBNoAvg, "915", candB("S", "0.9"), nil, false, nil, nil},
		{"logic stop sells, no averaging", AccountB, "915", CandidateB{LogicStop: sPtr("audit_opinion")}, nil, false,
			[]Order{{Kind: OrderOpen, Side: SideSell, Qty: "294", Reason: "logic_stop:audit_opinion"}}, nil},
	}
	for _, c := range cases {
		a, ctx := laneBHolding(t, c.id, c.closeD, week, c.cand, c.pos)
		if c.defense {
			ctx.regime.Regime = RegimeDefense
		}
		log := DayLog{Trades: map[string][]Trade{}}
		if err := a.laneBSignals(ctx, evalLaneB(ctx), &log); err != nil {
			t.Fatal(err)
		}
		var got []Order
		for _, o := range a.Orders {
			got = append(got, Order{Kind: o.Kind, Side: o.Side, Qty: o.Qty, Limit: o.Limit, AveragingTranche: o.AveragingTranche, Leg: o.Leg, Reason: o.Reason})
		}
		if jsonOf(t, got) != jsonOf(t, c.want) {
			t.Errorf("%s: orders %s, want %s", c.name, jsonOf(t, got), jsonOf(t, c.want))
		}
		var kinds []string
		for _, e := range log.Events {
			kinds = append(kinds, e.Kind)
		}
		if jsonOf(t, kinds) != jsonOf(t, c.events) {
			t.Errorf("%s: events %v, want %v", c.name, kinds, c.events)
		}
	}
}

// TestLaneBLegs 는 정규 레그 규칙을 고정함: 주 1회(다른 ISO 주), 직전 레그 체결가 이상일 때만, 3번까지, 지정가 종가 × 0.98 내림,
// 예산 총자산 10%, 후보 조건을 계속 만족할 때만.
func TestLaneBLegs(t *testing.T) {
	cases := []struct {
		name    string
		closeD  string
		legDate string
		legs    int
		upside  string
		want    []Order
	}{
		// 총자산 = 2,700,000 + 294 × 1050 = 3,008,700 → 예산 300,870, 지정가 1050 × 0.98 = 1029.
		{"leg 2 next week", "1050", "2025-02-21", 1, "0.9", []Order{{Kind: OrderLimit, Side: SideBuy, Limit: "1029", Leg: 2}}},
		{"same ISO week", "1050", "2026-02-23", 1, "0.9", nil},
		{"below last leg price", "1019", "2025-02-21", 1, "0.9", nil},
		{"at last leg price", "1020", "2025-02-21", 1, "0.9", []Order{{Kind: OrderLimit, Side: SideBuy, Limit: "999", Leg: 2}}},
		{"three legs done", "1050", "2025-02-21", 3, "0.9", nil},
		{"no longer qualifies", "1050", "2025-02-21", 1, "0.4", nil},
		// 레그 2 를 마친 보유 → 3차(로트 C2 — 레그 2 → 3 줄이 없어 `p.Legs < maxLegs-1` 변이가 살았음). 종가 · 날짜는 「leg 2 next week」 와 같아
		// 총자산 3,008,700 · 지정가 1050 × 0.98 = 1029 내림 → 1029, 레그 번호 = 보유 레그 2 + 1 = 3. 3차 예산 300,870 은 r1c2_legs_test.go 가 고정함.
		{"leg 3 after two", "1050", "2025-02-21", 2, "0.9", []Order{{Kind: OrderLimit, Side: SideBuy, Limit: "1029", Leg: 3}}},
	}
	for _, c := range cases {
		a, ctx := laneBHolding(t, AccountBNoAvg, c.closeD, c.legDate, candB("S", c.upside), func(p *Position) { p.Legs = c.legs })
		if err := a.laneBSignals(ctx, evalLaneB(ctx), &DayLog{Trades: map[string][]Trade{}}); err != nil {
			t.Fatal(err)
		}
		var got []Order
		for _, o := range a.Orders {
			got = append(got, Order{Kind: o.Kind, Side: o.Side, Limit: o.Limit, Leg: o.Leg})
			if o.Leg == 2 && o.Budget != map[string]string{"1050": "300870", "1020": "299988"}[c.closeD] {
				t.Errorf("%s: budget %s", c.name, o.Budget)
			}
		}
		if jsonOf(t, got) != jsonOf(t, c.want) {
			t.Errorf("%s: orders %s, want %s", c.name, jsonOf(t, got), jsonOf(t, c.want))
		}
	}
}
