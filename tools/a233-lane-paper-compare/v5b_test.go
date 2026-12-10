package main

import (
	"slices"
	"strings"
	"testing"
)

// v5b_test.go 는 V5 보강(사람 회신 2026-12-10 「V5 병합 결정과 ATR 결측 처리」)의 시험임. 종목 · 값은 지어낸 것(실제 종목 · 수치 없음).
// A 늦은 레그 잔여를 포지션 · 레그 체결에 남김(1절 조건 1) · B 물타기 체결에 그때 단계 번호(1절 조건 2) · C ATR 결측이면 레그 2 · 3 도 안 냄(2절).
// C 의 「결측」 픽스처는 봉 수가 모자라 atr14 가 ok=false 인 꼴만 씀 — 사유 atr_unavailable(ATR 0(평탄 봉)은 회신 2026-12-10 16:40 으로 같은 결측 길 · 사유만 atr_zero, 시험은 v5_test.go · V5d).

// v5bFill 은 buyFill 을 수수료 0 으로 부르고 체결 기록을 돌려줌.
func v5bFill(t *testing.T, a *Account, o Order, price, qty string) Trade {
	t.Helper()
	tr, err := a.buyFill(o, "2026-12-07", price, "10:00", ratio(qty), ratio("0"))
	if err != nil {
		t.Fatal(err)
	}
	return tr
}

// v5bAvg 는 레인 B 물타기 주문(차수 tranche)임.
func v5bAvg(tranche int) Order {
	return Order{Market: MarketKR, Symbol: "S", Sector: "C26", Side: SideBuy, Kind: OrderLimit, Qty: "3", Limit: "1000", AveragingTranche: tranche, SignalDate: "2026-12-04"}
}

// TestV5bLateLegUnsold 는 회신 1절 조건 1 을 고정함: 원문 「늦은 레그로 사다리에서 안 나간 몫을 포지션에 남겨라(예: unsold_from_late_legs).
// 사유 코드를 새로 만들지는 말고, 일지에 「늦은 레그 잔여 n주」 한 줄.」 — 잔여 = 체결 수량 × 그때 단계 번호 ÷ 7(지난 단계 몫), 레그 2 · 3 누계.
// 평단 = 진입가 1000 · 진입 ATR 50 → k 단계 = 1000 + 50k(TestV5LegFillAddsToLadderBase 와 같은 흐름 — 사다리 수량은 그 시험이 그대로 고정함).
func TestV5bLateLegUnsold(t *testing.T) {
	// 레그 1 = 10주 → 1단계 → 레그 2 = 5주(단계 1: 5 × 1/7 = 5/7) → 2단계 → 레그 3 = 4주(단계 2: 4 × 2/7 = 8/7, 누계 13/7).
	// 보유(14 · 16)가 아니라 체결 수량(5 · 4)을 곱함. 「체결분 / 포지션 누계」 를 한 칸씩.
	kr := func(t *testing.T, id string) string {
		a := v3PosB(id, "10", "50")
		var trace []string
		v5Sells(t, a, MarketKR, "1050")
		tr := v5bFill(t, a, v5Leg(MarketKR, 2), "1000", "5")
		trace = append(trace, tr.LateLegUnsold+" / "+a.Positions[0].UnsoldFromLateLegs)
		v5Check(t, a)
		v5Sells(t, a, MarketKR, "1100")
		tr = v5bFill(t, a, v5Leg(MarketKR, 3), "1000", "4")
		trace = append(trace, tr.LateLegUnsold+" / "+a.Positions[0].UnsoldFromLateLegs)
		v5Check(t, a)
		return strings.Join(trace, " | ")
	}
	const want = "5/7 / 5/7 | 8/7 / 13/7"
	t.Run("KR leg 2 and 3 after steps 1 and 2", func(t *testing.T) {
		if got := kr(t, AccountB); got != want {
			t.Errorf("got  %s\nwant %s", got, want)
		}
	})
	t.Run("B and B-noavg record the same", func(t *testing.T) {
		if b, n := kr(t, AccountB), kr(t, AccountBNoAvg); b != n || b != want {
			t.Errorf("B       %s\nB-noavg %s", b, n)
		}
	})
	// 7단계를 마친 포지션의 레그는 전량이 잔여(5 × 7/7 = 5).
	t.Run("step 7 leaves the whole leg", func(t *testing.T) {
		a := v3PosB(AccountB, "7", "50")
		a.Positions[0].LadderBase, a.Positions[0].SellSteps, a.Positions[0].StepAccumQty, a.Positions[0].LadderExhausted = "7", 7, "0", true
		tr := v5bFill(t, a, v5Leg(MarketKR, 2), "1000", "5")
		if tr.LateLegUnsold != "5" || a.Positions[0].UnsoldFromLateLegs != "5" {
			t.Errorf("trade %q position %q, want the whole leg 5", tr.LateLegUnsold, a.Positions[0].UnsoldFromLateLegs)
		}
		v5Check(t, a)
	})
	// 사다리 전 레그 · 물타기 · 레인 A 는 칸이 없음 — JSON 바이트가 V5 와 같음(omitempty).
	t.Run("no leftover record outside late legs", func(t *testing.T) {
		pre := v3PosB(AccountB, "10", "50")
		tr := v5bFill(t, pre, v5Leg(MarketKR, 2), "1000", "5")
		avgAcc := v3PosB(AccountB, "10", "50")
		v5Sells(t, avgAcc, MarketKR, "1050")
		avg := v5bFill(t, avgAcc, v5bAvg(1), "1000", "3")
		laneA := NewLedger().Accounts[0]
		laneA.Positions = []Position{v3PosA(MarketKR, "10")}
		at := v5bFill(t, &laneA, Order{Market: MarketKR, Symbol: "S", Sector: "C26", Side: SideBuy, Kind: OrderEntry, Budget: "1", Tranche: 2}, "1000", "5")
		for name, js := range map[string]string{"pre-ladder leg trade": jsonOf(t, tr), "pre-ladder position": jsonOf(t, pre.Positions[0]),
			"averaging trade": jsonOf(t, avg), "averaging position": jsonOf(t, avgAcc.Positions[0]), "lane A trade": jsonOf(t, at), "lane A position": jsonOf(t, laneA.Positions[0])} {
			if strings.Contains(js, "late_leg_unsold") || strings.Contains(js, "unsold_from_late_legs") {
				t.Errorf("%s carries a leftover: %s", name, js)
			}
		}
	})
	// US 소수 주: 1단계 뒤 레그 0.5 → 0.5 × 1/7 = 1/14(분수 그대로 — 0.0714 로 반올림하지 않음).
	t.Run("US fractional leftover keeps the fraction", func(t *testing.T) {
		a := NewLedger().Accounts[1]
		a.Positions = []Position{withEntry(Position{Market: MarketUS, Symbol: "S", Sector: "C26", Qty: "1.0000", AvgPrice: "100", Invested: "0", LastBuyPrice: "100", LastBuyQty: "1.0000",
			Legs: 1, LastLegPrice: "100", LastLegDate: "2026-12-01"}, "1")}
		v5Sells(t, &a, MarketUS, "101")
		tr := v5bFill(t, &a, v5Leg(MarketUS, 2), "100", "0.5")
		if tr.LateLegUnsold != "1/14" || a.Positions[0].UnsoldFromLateLegs != "1/14" {
			t.Errorf("trade %q position %q, want 1/14", tr.LateLegUnsold, a.Positions[0].UnsoldFromLateLegs)
		}
		v5Check(t, &a)
	})
}

// TestV5bAveragingRecordsStep 는 회신 1절 조건 2 를 고정함: 원문 「물타기 체결 때 그 시점의 단계 인덱스를 함께 기록해라」 — 사다리 전 물타기는 0 으로 남음.
func TestV5bAveragingRecordsStep(t *testing.T) {
	t.Run("before the ladder the step 0 is written", func(t *testing.T) {
		a := v3PosB(AccountB, "10", "50")
		tr := v5bFill(t, a, v5bAvg(1), "1000", "3")
		if tr.SellStepsAtAveraging == nil || *tr.SellStepsAtAveraging != 0 || !strings.Contains(jsonOf(t, tr), `"sell_steps_at_averaging":0`) {
			t.Errorf("trade %s, want sell_steps_at_averaging 0 written", jsonOf(t, tr))
		}
	})
	t.Run("after step 2 the step 2 is written", func(t *testing.T) {
		a := v3PosB(AccountB, "10", "50")
		v5Sells(t, a, MarketKR, "1050")
		v5Sells(t, a, MarketKR, "1100")
		tr := v5bFill(t, a, v5bAvg(1), "1000", "3")
		if tr.SellStepsAtAveraging == nil || *tr.SellStepsAtAveraging != 2 {
			t.Errorf("trade %s, want sell_steps_at_averaging 2", jsonOf(t, tr))
		}
	})
	// 물타기가 아닌 체결(레그 · 레인 A 차수)은 칸 없음 — JSON 바이트가 V5 와 같음.
	t.Run("other buys carry no step record", func(t *testing.T) {
		a := v3PosB(AccountB, "10", "50")
		leg := v5bFill(t, a, v5Leg(MarketKR, 2), "1000", "5")
		laneA := NewLedger().Accounts[0]
		laneA.Positions = []Position{v3PosA(MarketKR, "10")}
		at := v5bFill(t, &laneA, Order{Market: MarketKR, Symbol: "S", Sector: "C26", Side: SideBuy, Kind: OrderEntry, Budget: "1", Tranche: 2}, "1000", "5")
		for _, js := range []string{jsonOf(t, leg), jsonOf(t, at)} {
			if strings.Contains(js, "sell_steps_at_averaging") {
				t.Errorf("non-averaging trade carries a step record: %s", js)
			}
		}
	})
}

// TestV5bCheckRecordsUnsold 는 상태 관문의 새 칸 검사를 고정함: 레인 A 에 있으면 · 양수 분수로 안 읽히면 · 사다리 시작값 없이 있으면 거절.
// 거절은 실패 지점(문구)을 단언함 — 레인 A 칸은 일관성 줄도 막으므로 문구 없이는 어느 검사가 막았는지 못 가림.
func TestV5bCheckRecordsUnsold(t *testing.T) {
	ladder := func(p *Position) { p.LadderBase, p.SellSteps, p.StepAccumQty = "15", 1, "3/7" }
	cases := []struct {
		name string
		lane string
		set  func(*Position)
		want string // "" = 통과
	}{
		{"late leg leftover passes", "B", func(p *Position) { ladder(p); p.UnsoldFromLateLegs = "5/7" }, ""},
		{"whole-number leftover passes", "B", func(p *Position) { ladder(p); p.UnsoldFromLateLegs = "5" }, ""},
		{"lane A rejects the field", "A", func(p *Position) { p.UnsoldFromLateLegs = "5/7" }, "lane A position carries lane B ladder fields"},
		{"not a number", "B", func(p *Position) { ladder(p); p.UnsoldFromLateLegs = "abc" }, "bad unsold_from_late_legs value"},
		{"negative", "B", func(p *Position) { ladder(p); p.UnsoldFromLateLegs = "-5/7" }, "bad unsold_from_late_legs value"},
		{"zero is not stored", "B", func(p *Position) { ladder(p); p.UnsoldFromLateLegs = "0" }, "unsold_from_late_legs must be a positive number"},
		{"without a ladder base", "B", func(p *Position) { p.UnsoldFromLateLegs = "5/7" }, "inconsistent ladder fields"},
	}
	for _, c := range cases {
		l := NewLedger()
		i, p := 1, v3PosB(AccountB, "10", "50").Positions[0]
		if c.lane == "A" {
			i, p = 0, v3PosA(MarketKR, "10")
		}
		c.set(&p)
		l.Accounts[i].Positions = []Position{p}
		err := CheckRecords(l, DayLog{})
		if c.want == "" && err != nil || c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
			t.Errorf("%s: err %v, want %q", c.name, err, c.want)
		}
	}
}

// v5bShort 는 일봉 14개뿐인 꼬리임(TR 13개) → atr14 가 ok=false(값 없음 = 결측). 마지막 종가 close.
func v5bShort(close string) []dspec {
	out := slices.Repeat([]dspec{{"145000", "148093", "140000", "145000", "1000"}}, 14)
	out[13].c = close
	return out
}

// TestV5bATRMissingSkipsLegs 는 회신 2절을 고정함: 원문 「결측(값이 없음)이면 새 주문을 하나도 만들지 않는다 — 레그 2·3 포함. 사유 코드
// atr_unavailable를 레그 건너뜀에도 붙여라」 · 「건너뛰는 것은 그 회차의 주문을 만들지 않는 것이고, 단계를 소비하지 않는다. ATR이 돌아온 다음 회차에
// 같은 단계가 같은 가격 조건으로 다시 선다」 · 「ATR 결측은 그 손절선에 닿지 않는다(소급 금지) … 결측 회차에 손절선이 움직이지 않는 줄 하나」.
// 보유: 직전 레그가 140,000 · 직전 레그일 2024-12-02(신호일과 다른 ISO 주), 후보 통과 — 결측이 아니면 레그 2 가 서는 날.
func TestV5bATRMissingSkipsLegs(t *testing.T) {
	sigs := []CandidateSignal{{Lane: "B", Symbol: "S", Pass: true}}
	hold := func(t *testing.T, id, lastLeg string) (*Account, *dayCtx) {
		t.Helper()
		a, ctx := v1Holding(t, id, 14, v5bShort("145000"), candB("S", "0.9"), func(p *Position) {
			p.LastLegPrice, p.LastLegDate = lastLeg, "2024-12-02"
			p.EntryPrice, p.EntryATR, p.StopPrice = "160000", "8093", "135721"
		})
		if _, ok := atr14(ctx.series["S"]); ok || len(ctx.series["S"]) != 14 {
			t.Fatalf("fixture: atr14 available or %d bars, want missing from 14 bars", len(ctx.series["S"]))
		}
		if isoWeek(ctx.in.Date) <= isoWeek("2024-12-02") {
			t.Fatalf("fixture: signal day %s is not after the last leg week", ctx.in.Date)
		}
		return a, ctx
	}
	avgBlocked := Event{Kind: EventAveragingBlocked, Reason: ReasonATRUnavailable}
	legBlocked := Event{Kind: EventLegBlocked, Reason: ReasonATRUnavailable}
	t.Run("missing makes no leg order and records the skip on both accounts", func(t *testing.T) {
		for id, want := range map[string][]Event{AccountB: {avgBlocked, legBlocked}, AccountBNoAvg: {legBlocked}} {
			a, ctx := hold(t, id, "140000")
			if got := v1Run(t, a, ctx, sigs); len(got.Orders) != 0 || jsonOf(t, got.Events) != jsonOf(t, want) {
				t.Errorf("%s: orders %s events %s, want none and %s", id, jsonOf(t, got.Orders), jsonOf(t, got.Events), jsonOf(t, want))
			}
		}
	})
	// 레그 조건이 안 맞는 날(종가 145,000 < 직전 레그가 160,000)은 건너뜀 기록도 없음 — 기록 수 = 안 나간 레그 주문 수.
	t.Run("the skip is recorded only when the leg was due", func(t *testing.T) {
		for id, want := range map[string][]Event{AccountB: {avgBlocked}, AccountBNoAvg: nil} {
			a, ctx := hold(t, id, "160000")
			if got := v1Run(t, a, ctx, sigs); len(got.Orders) != 0 || jsonOf(t, got.Events) != jsonOf(t, want) {
				t.Errorf("%s: orders %s events %s, want none and %s", id, jsonOf(t, got.Orders), jsonOf(t, got.Events), jsonOf(t, want))
			}
		}
	})
	// 결측 회차 뒤 레그 기록 · 손절선 · 진입 ATR 이 그대로이고, ATR 이 돌아온 다음 회차(ATR 8,093 · 종가 150,000 > 발동가 142,896)에
	// 같은 레그 2 가 같은 조건(종가 ≥ 직전 레그가 140,000)으로 섬 — 지정가 150,000 × 0.98 = 147,000.
	t.Run("no step is consumed and the same leg stands when ATR returns", func(t *testing.T) {
		for _, id := range []string{AccountB, AccountBNoAvg} {
			a, ctx := hold(t, id, "140000")
			before := a.Positions[0]
			v1Run(t, a, ctx, sigs)
			if p := a.Positions[0]; p.Legs != before.Legs || p.LastLegPrice != before.LastLegPrice || p.LastLegDate != before.LastLegDate {
				t.Fatalf("%s: legs %d %s %s after the missing round, want %d %s %s", id, p.Legs, p.LastLegPrice, p.LastLegDate, before.Legs, before.LastLegPrice, before.LastLegDate)
			}
			if p := a.Positions[0]; p.StopPrice != before.StopPrice || p.EntryATR != before.EntryATR {
				t.Errorf("%s: stop %s entry ATR %s after the missing round, want %s %s", id, p.StopPrice, p.EntryATR, before.StopPrice, before.EntryATR)
			}
			a.Orders = nil
			_, next := v1Holding(t, id, 300, atrTail("150000"), candB("S", "0.9"), nil)
			got := v1Run(t, a, next, sigs)
			if want := []Order{{Kind: OrderLimit, Side: SideBuy, Limit: "147000", Leg: 2}}; jsonOf(t, got.Orders) != jsonOf(t, want) || len(got.Events) != 0 {
				t.Errorf("%s: next round orders %s events %s, want %s and no events", id, jsonOf(t, got.Orders), jsonOf(t, got.Events), jsonOf(t, want))
			}
		}
	})
}
