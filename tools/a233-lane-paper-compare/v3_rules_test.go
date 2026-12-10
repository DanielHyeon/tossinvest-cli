package main

import (
	"fmt"
	"math/big"
	"slices"
	"strings"
	"testing"
)

// v3_rules_test.go 는 V3 로트의 시험임 — 사람 결정 D10 82 위에 둘째 회신 D10 83(v9 「대조 일곱 자리」)을 얹은 규칙:
// ① 절반 매도(목표 1/2 · 60일선 이탈 절반)는 정수 주면 1주 · 소수 주면 0.01주 단위 내림, 0 이면 보유 전량 매도(「매도 없음」 폐기)
// ② 레인 B 분할 매도는 사다리 시작 보유(ladder_base) ÷ 7 을 단계마다 누적, 단계 번호 상한 7, 7단계 뒤 더 높은 가격은 「사다리 소진」 한 줄
// ③ ATR_eff = max(ATR14, 0.0266667 × D 종가) — 진입 ATR · 물타기 발동가 양쪽, 3 × ATR_eff > 25% × D 종가면 신규 진입 금지
// ④ 물타기 발동가가 직전 매수 체결가보다 낮지 않으면 물타기 조건을 보지 않음(D10 82 (아) — 하한 뒤에는 아주 싼 가격에서만 닿음).
// 입력은 전부 코드로 만듦(실호출 0).

// v3PosA 는 레인 A 포지션임: 평단 = 진입가 1000, 진입 ATR 40(손절선 880), 목표가 1100(저장 값).
func v3PosA(m Market, qty string) Position {
	return withEntry(Position{Market: m, Symbol: "S", Sector: "C26", Qty: qty, AvgPrice: "1000", Invested: "0", LastBuyPrice: "1000", LastBuyQty: qty, Target: "1100", Tranche: 1}, "40")
}

// v3Take 는 takeProfitAt 을 분봉 하나에 부르고 체결 · 사건을 돌려줌.
func v3Take(t *testing.T, a *Account, m Market, row [6]string) ([]Trade, []Event) {
	t.Helper()
	log := DayLog{Trades: map[string][]Trade{}}
	ts, err := a.takeProfitAt(m, "S", mkBars(t, m, "2026-12-04", [][6]string{row})[0], &log)
	if err != nil {
		t.Fatal(err)
	}
	return ts, log.Events
}

// noZeroQty 는 체결 · 주문 어디에도 수량 0 매도가 없음을 확인함(사람 원문 「0주일 때 action: sell, qty: 0 이 나가지 않는지 반드시 포함」).
func noZeroQty(t *testing.T, name string, ts []Trade, os []Order) {
	t.Helper()
	for _, tr := range ts {
		if mustRat(tr.Qty).Sign() == 0 {
			t.Errorf("%s: zero-quantity trade %+v", name, tr)
		}
	}
	for _, o := range os {
		if o.Side == SideSell && mustRat(o.Qty).Sign() == 0 {
			t.Errorf("%s: zero-quantity sell order %+v", name, o)
		}
	}
}

// TestV3HalfQty 는 절반 수량 규칙을 고정함(v9 half_qty): 보유가 정수면 ÷ 2 를 1주 단위 내림, 정수가 아니면 0.01주 단위 내림(a233 US 수량 단위
// 0.0001 과 다름), 0 이면 전량(full = true). 5 → 2 · 3 → 1 · 1 → 전량 · 0.11 → 0.05 · US 정수 1.0000 → 전량 · 0.0001 → 전량.
func TestV3HalfQty(t *testing.T) {
	for _, c := range []struct {
		qty, want string
		full      bool
	}{
		{"5", "2", false}, {"3", "1", false}, {"2", "1", false}, {"1", "1", true},
		{"5.0000", "2", false}, {"1.0000", "1", true}, {"0.11", "0.05", false}, {"0.1100", "0.05", false},
		{"1.5", "0.75", false}, {"0.03", "0.01", false}, {"0.0199", "0.0199", true}, {"0.0001", "0.0001", true},
	} {
		got, full := halfQty(ratio(c.qty))
		if got.Cmp(ratio(c.want)) != 0 || full != c.full {
			t.Errorf("halfQty(%s) = %s full %v, want %s full %v", c.qty, got.RatString(), full, c.want, c.full)
		}
	}
}

// TestV3TargetHalfOrFull 는 레인 A 목표 1/2 익절 수량을 고정함(D10 83 「1주 → 전량 매도, 사유 「1주 포지션, 절반 불가로 전량 익절」」 ·
// 「「매도 없음」은 폐기다」): 절반이 0 이면 보유 전량을 목표가에 팔고 사유 target_full:half_unavailable 로 구분, 수량 0 체결은 없음.
func TestV3TargetHalfOrFull(t *testing.T) {
	full := "target_full:" + TradeReasonHalfUnavailable
	for _, c := range []struct {
		m                   Market
		qty, want, wantLeft string
		reason              string
	}{
		{MarketKR, "5", "2", "3", "target_half"},
		{MarketKR, "3", "1", "2", "target_half"},
		{MarketKR, "2", "1", "1", "target_half"},
		{MarketKR, "1", "1", "", full},
		{MarketUS, "1.0000", "1.0000", "", full},
		{MarketUS, "0.1100", "0.0500", "0.0600", "target_half"},
		{MarketUS, "0.0001", "0.0001", "", full},
	} {
		name := fmt.Sprintf("%s %s", c.m, c.qty)
		a := NewLedger().Accounts[0]
		a.Positions = []Position{v3PosA(c.m, c.qty)}
		ts, ev := v3Take(t, &a, c.m, [6]string{"10:00", "1050", "1100", "1050", "1090", "5"})
		noZeroQty(t, name, ts, nil)
		if len(ts) != 1 || ts[0].Qty != c.want || ts[0].Price != "1100" || ts[0].Reason != c.reason || ts[0].Level != "1100" || len(ev) != 0 {
			t.Errorf("%s: trades %+v events %+v, want one %s %s @1100 and no event", name, ts, ev, c.reason, c.want)
			continue
		}
		i, held := a.position(c.m, "S")
		if c.wantLeft == "" {
			if held {
				t.Errorf("%s: position kept %+v, want closed by the full sale", name, a.Positions[i])
			}
			continue
		}
		if !held || !a.Positions[i].TargetHit || a.Positions[i].Qty != c.wantLeft {
			t.Errorf("%s: positions %+v, want %s left with target_hit", name, a.Positions, c.wantLeft)
			continue
		}
		// 다음 분봉이 다시 목표가에 닿아도 아무것도 없음(한 번만).
		if ts2, ev2 := v3Take(t, &a, c.m, [6]string{"10:01", "1100", "1150", "1100", "1120", "5"}); len(ts2) != 0 || len(ev2) != 0 {
			t.Errorf("%s: second touch traded %+v events %+v, want nothing", name, soldOf(ts2), ev2)
		}
	}
}

// v3MA60Ctx 는 레인 A 보유 종목 P 의 60일선 하향 이탈 + 거래량 1.5배 신호일임: 259 봉 1,000(거래량 1,000) 뒤 D 종가 900 · 거래량 2,000.
func v3MA60Ctx(t *testing.T) *dayCtx {
	t.Helper()
	specs := make([]dspec, 260)
	for i := range specs {
		specs[i] = flatSpec("1000", "1000")
	}
	specs[259] = dspec{"1000", "1000", "900", "900", "2000"}
	sc, d := laneAScenario(t, MarketKR, map[string][]dspec{"P": specs})
	return ctxFor(t, sc.input(d, nil, nil))
}

// TestV3MA60HalfOrFull 는 60일선 이탈 + 거래량 절반 축소도 같은 수량 규칙임을 고정함(D10 83 「60일선 이탈 절반 축소도 같은 처리(1주면 전량)」):
// 5주 → 2주 · 3주 → 1주 · 1주 → 1주 전량(사유 ma60_break_volume:half_unavailable), 수량 0 매도 주문 없음.
func TestV3MA60HalfOrFull(t *testing.T) {
	for _, c := range []struct{ qty, want, reason string }{
		{"5", "2", "ma60_break_volume"},
		{"3", "1", "ma60_break_volume"},
		{"1", "1", "ma60_break_volume:" + TradeReasonHalfUnavailable},
	} {
		c0 := v3MA60Ctx(t)
		if down, err := cross(c0.series["P"], 60, false); err != nil || !down {
			t.Fatalf("fixture: no 60-day break (%v %v)", down, err)
		}
		a := NewLedger().Accounts[0]
		a.Positions = []Position{withStopPct(Position{Market: MarketKR, Symbol: "P", Sector: "C26", Qty: c.qty, AvgPrice: "1000.0000", Invested: "0", LastBuyPrice: "1000", LastBuyQty: c.qty, Target: "1300", Tranche: 1}, 12)}
		log := DayLog{Trades: map[string][]Trade{}}
		if err := a.laneASignals(c0, nil, &log); err != nil {
			t.Fatal(err)
		}
		noZeroQty(t, c.qty, nil, a.Orders)
		want := []Order{{Market: MarketKR, Symbol: "P", Side: SideSell, Kind: OrderOpen, Qty: c.want, Reason: c.reason, SignalDate: c0.in.Date}}
		if jsonOf(t, a.Orders) != jsonOf(t, want) || len(log.Events) != 0 {
			t.Errorf("%s shares: orders %s events %s, want %s and no event", c.qty, jsonOf(t, a.Orders), jsonOf(t, log.Events), jsonOf(t, want))
		}
	}
}

// TestV3FillPhaseOneShareTargetSellsAll 는 체결 단계 전체에서 1주 보유의 목표 도달이 1주 전량 체결 하나로 포지션을 닫고 수량 0 체결 ·
// 주문이 어디에도 없음을 고정함(분봉 셋이 목표가 위 — 첫 분봉에서 닫힘).
func TestV3FillPhaseOneShareTargetSellsAll(t *testing.T) {
	b := newFillBench(t)
	b.stock("S", "1050", "1050", map[string]Bar{
		"10:00": {Open: "1080", High: "1100", Low: "1080", Close: "1100", Volume: "100"},
		"10:01": {Open: "1100", High: "1120", Low: "1100", Close: "1110", Volume: "100"},
		"10:02": {Open: "1110", High: "1130", Low: "1100", Close: "1120", Volume: "100"},
	})
	b.l.Accounts[0].Positions = []Position{v3PosA(MarketKR, "1")}
	l, log := b.run()
	for id, ts := range log.Trades {
		noZeroQty(t, id, ts, nil)
	}
	for _, a := range l.Accounts {
		noZeroQty(t, a.ID, nil, a.Orders)
	}
	if ts := log.Trades[AccountA]; len(ts) != 1 || ts[0].Qty != "1" || ts[0].Label != "10:00" || ts[0].Reason != "target_full:"+TradeReasonHalfUnavailable {
		t.Errorf("A trades %+v, want one full sale of 1 at 10:00", ts)
	}
	if p := l.Accounts[0].Positions; len(p) != 0 {
		t.Errorf("A positions %+v, want closed", p)
	}
}

// v3PosB 는 레인 B 포지션임: 평단 = 진입가 1000, 진입 ATR atr, 단계 k = 1000 + k × atr.
func v3PosB(id, qty, atr string) *Account {
	return accountWith(id, withEntry(Position{Qty: qty, AvgPrice: "1000", Legs: 1, LastLegPrice: "1000", LastLegDate: "2026-12-01"}, atr))
}

// v3Bar 는 고가 high 인 분봉 하나임(저가 · 시가 1000 — 손절선 850 위).
func v3Bar(label, high string) [6]string { return [6]string{label, "1000", high, "1000", high, "5"} }

// v3Ladder 는 포지션 하나를 분봉 고가 highs 로 차례로 판정해 「사유:수량@가격」 목록과 사건을 돌려줌.
func v3Ladder(t *testing.T, a *Account, highs ...string) ([]string, []Event) {
	t.Helper()
	var got []string
	var evs []Event
	for i, h := range highs {
		ts, ev := v3Take(t, a, MarketKR, v3Bar(fmt.Sprintf("10:%02d", i), h))
		for _, tr := range ts {
			got = append(got, fmt.Sprintf("%s:%s@%s", tr.Reason, tr.Qty, tr.Price))
		}
		evs = append(evs, ev...)
	}
	return got, evs
}

// TestV3LadderAccumulates 는 레인 B 분할 매도를 고정함(D10 82 G4 · D10 83 「단계 인덱스 상한 7 + 분모를 ladder_base 로 고정」):
// 단계에 처음 닿을 때 그 판정의 시작 보유를 ladder_base 로 저장하고 그 뒤로 바꾸지 않음, 새 단계마다 ladder_base ÷ 7 을 누적분에 더하고
// 누적분 ≥ 수량 단위면 내림 수량을 그 단계 지정가에 팔고 판 만큼만 뺌, 같은 단계 재판정은 가산 없음, 단계 번호는 7 에서 자름.
func TestV3LadderAccumulates(t *testing.T) {
	t.Run("4 shares accumulate then sell 1 keeping 1/7", func(t *testing.T) {
		a := v3PosB(AccountB, "4", "50")
		if ts, _ := v3Take(t, a, MarketKR, v3Bar("10:00", "1050")); len(ts) != 0 || a.Positions[0].StepAccumQty != "4/7" || a.Positions[0].SellSteps != 1 || a.Positions[0].LadderBase != "4" {
			t.Fatalf("step 1: trades %+v position %+v, want none / accum 4/7 / step 1 / base 4", soldOf(ts), a.Positions[0])
		}
		// 같은 단계 1 을 다시 판정(다음 분봉) — 두 번 더하지 않음.
		if ts, _ := v3Take(t, a, MarketKR, v3Bar("10:01", "1099")); len(ts) != 0 || a.Positions[0].StepAccumQty != "4/7" || a.Positions[0].SellSteps != 1 {
			t.Fatalf("step 1 again: trades %+v accum %q steps %d, want none / 4/7 / 1", soldOf(ts), a.Positions[0].StepAccumQty, a.Positions[0].SellSteps)
		}
		ts, _ := v3Take(t, a, MarketKR, v3Bar("10:02", "1100"))
		if !eqSold(soldOf(ts), []sold{{TradeTakeProfit, "10:02", "1100", "1"}}) || ts[0].Reason != "step_2" || ts[0].Level != "1100" {
			t.Fatalf("step 2: trades %+v, want 1 share at 1100 step_2", ts)
		}
		if p := a.Positions[0]; p.StepAccumQty != "1/7" || p.SellSteps != 2 || p.Qty != "3" || p.LadderBase != "4" {
			t.Errorf("after step 2: %+v, want accum 1/7 / step 2 / qty 3 / base 4", p)
		}
	})
	t.Run("4 shares over 7 steps sell at 2 4 6 7 and close", func(t *testing.T) {
		a := v3PosB(AccountB, "4", "50")
		got, evs := v3Ladder(t, a, "1050", "1100", "1150", "1200", "1250", "1300", "1350")
		if w := "step_2:1@1100,step_4:1@1200,step_6:1@1300,step_7:1@1350"; strings.Join(got, ",") != w || len(evs) != 0 {
			t.Errorf("sells %v events %+v, want %s and no event", got, evs, w)
		}
		if len(a.Positions) != 0 {
			t.Errorf("positions %+v, want closed (4 of 4 sold by step 7)", a.Positions)
		}
	})
	t.Run("7 shares two steps in one bar sell 1 at each step price", func(t *testing.T) {
		a := v3PosB(AccountB, "7", "50")
		ts, _ := v3Take(t, a, MarketKR, v3Bar("10:00", "1100"))
		if !eqSold(soldOf(ts), []sold{{TradeTakeProfit, "10:00", "1050", "1"}, {TradeTakeProfit, "10:00", "1100", "1"}}) {
			t.Fatalf("trades %+v, want 1 @1050 and 1 @1100 (base 7 ÷ 7 per step)", soldOf(ts))
		}
		if p := a.Positions[0]; p.StepAccumQty != "0" || p.SellSteps != 2 || p.Qty != "5" || p.LadderBase != "7" {
			t.Errorf("%+v, want accum 0 / step 2 / qty 5 / base 7", p)
		}
	})
	t.Run("base fixed: base 7 holding 6 after step 1 sells 1 at step 2", func(t *testing.T) {
		a := v3PosB(AccountB, "6", "50")
		a.Positions[0].LadderBase, a.Positions[0].SellSteps, a.Positions[0].StepAccumQty = "7", 1, "0"
		ts, _ := v3Take(t, a, MarketKR, v3Bar("10:00", "1100"))
		if !eqSold(soldOf(ts), []sold{{TradeTakeProfit, "10:00", "1100", "1"}}) || a.Positions[0].LadderBase != "7" || a.Positions[0].StepAccumQty != "0" {
			t.Errorf("trades %+v position %+v, want 1 @1100 with base 7 and accum 0 (6 ÷ 7 would sell nothing)", soldOf(ts), a.Positions[0])
		}
	})
	t.Run("7 shares first reach at the 8.5 step price sell 7 up to step 7", func(t *testing.T) {
		a := v3PosB(AccountB, "7", "50")
		got, evs := v3Ladder(t, a, "1425")
		if w := "step_1:1@1050,step_2:1@1100,step_3:1@1150,step_4:1@1200,step_5:1@1250,step_6:1@1300,step_7:1@1350"; strings.Join(got, ",") != w || len(evs) != 0 {
			t.Errorf("sells %v events %+v, want %s and no event", got, evs, w)
		}
		if len(a.Positions) != 0 {
			t.Errorf("positions %+v, want closed", a.Positions)
		}
	})
	t.Run("after step 7 a higher price sells nothing and records exhaustion once", func(t *testing.T) {
		a := v3PosB(AccountB, "7", "50")
		a.Positions[0].LadderBase, a.Positions[0].SellSteps, a.Positions[0].StepAccumQty = "7", 7, "0"
		got, evs := v3Ladder(t, a, "1425", "1500", "1349")
		want := []Event{{Account: AccountB, Market: MarketKR, Symbol: "S", Kind: EventHeld, Reason: ReasonLadderExhausted}}
		if len(got) != 0 || jsonOf(t, evs) != jsonOf(t, want) {
			t.Errorf("sells %v events %s, want none and one %s", got, jsonOf(t, evs), jsonOf(t, want))
		}
		if p := a.Positions[0]; p.Qty != "7" || p.SellSteps != 7 || !p.LadderExhausted {
			t.Errorf("%+v, want 7 kept / step 7 / exhausted", p)
		}
	})
	// 같은 분봉에서 7단계 매도와 소진이 함께: 사다리 시작 7 · 보유 14(시작 뒤 늘어난 7주)가 8단계(1,400)에 처음 닿으면 1 ~ 7 단계에 1주씩 팔고 소진 한 번.
	t.Run("step 7 sale and exhaustion in the same bar", func(t *testing.T) {
		a := v3PosB(AccountB, "14", "50")
		a.Positions[0].LadderBase = "7"
		ts, evs := v3Take(t, a, MarketKR, v3Bar("10:00", "1400"))
		want := []Event{{Account: AccountB, Market: MarketKR, Symbol: "S", Kind: EventHeld, Reason: ReasonLadderExhausted}}
		if len(ts) != 7 || ts[6].Level != "1350" || jsonOf(t, evs) != jsonOf(t, want) || a.Positions[0].Qty != "7" || !a.Positions[0].LadderExhausted {
			t.Errorf("trades %+v events %s pos %+v, want 7 fills up to 1350, one exhaustion, 7 kept", soldOf(ts), jsonOf(t, evs), a.Positions[0])
		}
	})
	t.Run("step 7 price is not exhaustion", func(t *testing.T) {
		a := v3PosB(AccountB, "7", "50")
		a.Positions[0].LadderBase, a.Positions[0].SellSteps, a.Positions[0].StepAccumQty = "7", 7, "0"
		if got, evs := v3Ladder(t, a, "1399"); len(got) != 0 || len(evs) != 0 || a.Positions[0].LadderExhausted {
			t.Errorf("sells %v events %+v exhausted %v, want nothing below the step 8 price 1400", got, evs, a.Positions[0].LadderExhausted)
		}
	})
	t.Run("averaging after the ladder start keeps the base (limit, v9 as is)", func(t *testing.T) {
		a := v3PosB(AccountB, "8", "50")
		a.Positions[0].LadderBase, a.Positions[0].SellSteps, a.Positions[0].StepAccumQty = "4", 1, "4/7"
		ts, _ := v3Take(t, a, MarketKR, v3Bar("10:00", "1100"))
		if !eqSold(soldOf(ts), []sold{{TradeTakeProfit, "10:00", "1100", "1"}}) || a.Positions[0].LadderBase != "4" || a.Positions[0].StepAccumQty != "1/7" {
			t.Errorf("trades %+v position %+v, want 1 @1100 by base 4 (not 8) and accum 1/7", soldOf(ts), a.Positions[0])
		}
	})
	t.Run("never sell more than held", func(t *testing.T) {
		// 원장에 보유보다 큰 사다리 시작값(14 — 1단계 몫 2주)이 실려 와도 1주 보유에서 1주만 팖(sellFill 의 보유 상한).
		b := v3PosB(AccountB, "1", "50")
		b.Positions[0].LadderBase = "14"
		ts, _ := v3Take(t, b, MarketKR, v3Bar("10:00", "1050"))
		if _, held := b.position(MarketKR, "S"); held || len(ts) != 1 || ts[0].Qty != "1" {
			t.Errorf("base 14 on 1 share: trades %+v held %v, want one sale of 1 and closed", soldOf(ts), held)
		}
	})
	t.Run("B and B-noavg follow the same rule", func(t *testing.T) {
		var out []string
		for _, id := range []string{AccountB, AccountBNoAvg} {
			a := v3PosB(id, "4", "50")
			got, _ := v3Ladder(t, a, "1050", "1100", "1150")
			out = append(out, strings.Join(got, ",")+" "+a.Positions[0].StepAccumQty)
		}
		if out[0] != out[1] || out[0] != "step_2:1@1100 5/7" {
			t.Errorf("B %s\nB-noavg %s\nwant both step_2:1@1100 5/7 (4/7 → 8/7 sell 1 → 1/7 + 4/7)", out[0], out[1])
		}
	})
	t.Run("other position keeps its own ladder", func(t *testing.T) {
		a := v3PosB(AccountB, "4", "50")
		other := a.Positions[0]
		other.Symbol, other.StepAccumQty, other.SellSteps, other.LadderBase = "T", "3/7", 1, "3"
		a.Positions = append(a.Positions, other)
		v3Take(t, a, MarketKR, v3Bar("10:00", "1100"))
		if i, _ := a.position(MarketKR, "T"); a.Positions[i].StepAccumQty != "3/7" || a.Positions[i].SellSteps != 1 || a.Positions[i].Qty != "4" || a.Positions[i].LadderBase != "3" {
			t.Errorf("T changed: %+v", a.Positions[i])
		}
	})
	t.Run("US sells the floored fraction at unit 0.0001", func(t *testing.T) {
		a := NewLedger().Accounts[1]
		a.Positions = []Position{withEntry(Position{Market: MarketUS, Symbol: "S", Sector: "C26", Qty: "1.0000", AvgPrice: "100", Invested: "0", LastBuyPrice: "100", LastBuyQty: "1.0000",
			Legs: 1, LastLegPrice: "100", LastLegDate: "2026-12-01"}, "1")}
		ts, _ := v3Take(t, &a, MarketUS, [6]string{"10:00", "100", "101", "100", "101", "5"})
		// 1/7 = 0.142857… → 0.1428 매도, 나머지 1/7 − 0.1428 = 1/17500 은 누적분에 남음.
		if len(ts) != 1 || ts[0].Qty != "0.1428" || ts[0].Price != "101.00" || a.Positions[0].StepAccumQty != "1/17500" || a.Positions[0].LadderBase != "1.0000" {
			t.Errorf("US: trades %+v position %+v, want 0.1428 @101.00, accum 1/17500, base 1.0000", soldOf(ts), a.Positions[0])
		}
	})
}

// TestV3StepAccumRecord 는 사다리 기록(ladder_base · sell_steps · step_accum_qty · ladder_exhausted)이 원장(JSON 왕복)에 남고 상태 관문이 모양을
// 검사함을 고정함(D10 82 G4 「포지션에 저장」 · D10 83 「저장 필드는 셋이다」): 누적분은 0 이상 · 수량 단위 미만의 정수 분수 · 10진수,
// 사다리 시작값은 양수 10진수, 단계 번호는 0..7, 레인 A 포지션에는 사다리 기록이 없음. 거절 문구는 가드마다 다름.
func TestV3StepAccumRecord(t *testing.T) {
	base := withEntry(Position{Market: MarketKR, Symbol: "S", Qty: "4", AvgPrice: "1000", Invested: "1", LastBuyPrice: "1000", LastBuyQty: "4",
		Legs: 1, LastLegPrice: "1000", LastLegDate: "2026-02-20", SellSteps: 1, LadderBase: "4"}, "50")
	for _, c := range []struct {
		name, id string
		edit     func(p *Position)
		want     string
	}{
		{"accum 4/7", AccountB, func(p *Position) { p.StepAccumQty = "4/7" }, ""},
		{"accum 0", AccountB, func(p *Position) { p.StepAccumQty = "0" }, ""},
		{"accum 0.5", AccountB, func(p *Position) { p.StepAccumQty = "0.5" }, ""},
		{"accum 6/7 noavg", AccountBNoAvg, func(p *Position) { p.StepAccumQty = "6/7" }, ""},
		{"exhausted at 7", AccountB, func(p *Position) { p.SellSteps, p.LadderExhausted = 7, true }, ""},
		{"no ladder yet", AccountB, func(p *Position) { p.SellSteps, p.LadderBase = 0, "" }, ""},
		{"accum negative", AccountB, func(p *Position) { p.StepAccumQty = "-1/7" }, "bad step_accum_qty value"},
		{"accum zero denominator", AccountB, func(p *Position) { p.StepAccumQty = "1/0" }, "bad step_accum_qty value"},
		{"accum letters", AccountB, func(p *Position) { p.StepAccumQty = "abc" }, "bad step_accum_qty value"},
		{"accum exponent", AccountB, func(p *Position) { p.StepAccumQty = "1e3" }, "bad step_accum_qty value"},
		{"accum one unit", AccountB, func(p *Position) { p.StepAccumQty = "1" }, "not below one quantity unit"},
		{"accum 8/7", AccountB, func(p *Position) { p.StepAccumQty = "8/7" }, "not below one quantity unit"},
		{"base zero", AccountB, func(p *Position) { p.LadderBase = "0" }, "ladder_base"},
		{"base fraction", AccountB, func(p *Position) { p.LadderBase = "4/7" }, "ladder_base"},
		{"steps 8", AccountB, func(p *Position) { p.SellSteps = 8 }, "sell_steps 8 outside 0..7"},
		{"steps -1", AccountB, func(p *Position) { p.SellSteps = -1 }, "sell_steps -1 outside 0..7"},
		{"lane A accum", AccountA, func(p *Position) { p.SellSteps, p.LadderBase, p.StepAccumQty = 0, "", "1/7" }, "lane A position carries lane B ladder fields"},
		{"lane A base", AccountA, func(p *Position) { p.SellSteps = 0 }, "lane A position carries lane B ladder fields"},
		{"lane A steps", AccountA, func(p *Position) { p.LadderBase = "" }, "lane A position carries lane B ladder fields"},
		{"lane A exhausted", AccountA, func(p *Position) { p.SellSteps, p.LadderBase, p.LadderExhausted = 0, "", true }, "lane A position carries lane B ladder fields"},
		// 기록끼리 어긋남(gstack 리뷰 adversarial #2 · #4): V3 전 원장(단계 번호만) · 시작값만 · 누적분만 · 7단계 전 소진 표시 · 1주 단위 아닌 시작값.
		{"pre-V3 steps without base", AccountB, func(p *Position) { p.SellSteps, p.LadderBase = 3, "" }, "inconsistent ladder fields"},
		{"base without steps", AccountB, func(p *Position) { p.SellSteps = 0 }, "inconsistent ladder fields"},
		{"accum without steps", AccountB, func(p *Position) { p.SellSteps, p.LadderBase, p.StepAccumQty = 0, "", "1/7" }, "inconsistent ladder fields"},
		{"exhausted before step 7", AccountB, func(p *Position) { p.LadderExhausted = true }, "inconsistent ladder fields"},
		{"KR base 2.5", AccountB, func(p *Position) { p.LadderBase = "2.5" }, "not a multiple of the quantity unit"},
	} {
		l := NewLedger()
		i := map[string]int{AccountA: 0, AccountB: 1, AccountBNoAvg: 2}[c.id]
		p := base
		c.edit(&p)
		if c.id == AccountA {
			p.Legs, p.LastLegPrice, p.LastLegDate, p.Tranche = 0, "", "", 1
		}
		l.Accounts[i].Positions = []Position{p}
		err := CheckRecords(l, DayLog{})
		if c.want == "" && err != nil || c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
			t.Errorf("%s: err = %v, want %q", c.name, err, c.want)
		}
		if cl, err := cloneLedger(l); c.want == "" && (err != nil || jsonOf(t, cl.Accounts[i].Positions[0]) != jsonOf(t, p)) {
			t.Errorf("%s: JSON round trip lost the ladder record: %v", c.name, err)
		}
	}
	// US 단위 0.0001: 1/17500 은 받고 0.0001 은 거절.
	us := withEntry(Position{Market: MarketUS, Symbol: "S", Qty: "1.0000", AvgPrice: "100", Invested: "1", LastBuyPrice: "100", LastBuyQty: "1.0000",
		Legs: 1, LastLegPrice: "100", LastLegDate: "2026-02-20", SellSteps: 1, LadderBase: "1.0000"}, "1")
	for accum, want := range map[string]string{"1/17500": "", "0.0001": "not below one quantity unit"} {
		l := NewLedger()
		p := us
		p.StepAccumQty = accum
		l.Accounts[1].Positions = []Position{p}
		if err := CheckRecords(l, DayLog{}); want == "" && err != nil || want != "" && (err == nil || !strings.Contains(err.Error(), want)) {
			t.Errorf("US accum %s: err = %v, want %q", accum, err, want)
		}
	}
	// 체결 단계를 지난 원장에도 남음(상태 관문 통과 + JSON).
	fb := newFillBench(t)
	fb.stock("S", "1000", "1000", map[string]Bar{"10:00": {Open: "1000", High: "1050", Low: "1000", Close: "1040", Volume: "100"}})
	fb.l.Accounts[1].Positions = []Position{withEntry(bPosition("S", "4", "1000.0000"), "50")}
	l, _ := fb.run()
	if p := l.Accounts[1].Positions; len(p) != 1 || p[0].StepAccumQty != "4/7" || p[0].SellSteps != 1 || p[0].Qty != "4" || p[0].LadderBase != "4" {
		t.Errorf("after FillPhase: %+v, want 4 shares with accum 4/7, base 4 at step 1", p)
	}
}

// v3Flat 는 고가 · 저가 · 종가가 (c+h, c−h, c) 인 같은 봉 15개임 → ATR14 = 2h, 마지막 종가 c.
func v3Flat(c, h string) []dayBar {
	hi, lo := add(ratio(c), ratio(h)), sub(ratio(c), ratio(h))
	return trBars(slices.Repeat([][3]string{{hi.RatString(), lo.RatString(), c}}, 15)...)
}

// TestV3EffATR 는 ATR 하한 · 상한을 고정함(D10 83 · v9 19절): ATR_eff = max(ATR14, 0.0266667 × 가격)(rules.json 글자 그대로 — 본문 표의 0.0267 이 아님),
// 3 × ATR_eff > 25% × 가격이면 신규 진입 금지(stop_too_wide, 경계 25% 는 허용), 결측은 atr_unavailable, ATR 0 도 결측이되 사유는 atr_zero(V5d — 회신 2026-12-10 16:40, 주문 없음은 그대로).
func TestV3EffATR(t *testing.T) {
	price := ratio("100000")
	if got := effATR(ratio("100"), price); got.FloatString(2) != "2666.67" || got.Cmp(ratio("2666.67")) != 0 {
		t.Errorf("effATR(100, 100000) = %s, want 2666.67", got.RatString())
	}
	if got := effATR(ratio("3000"), price); got.Cmp(ratio("3000")) != 0 {
		t.Errorf("effATR(3000, 100000) = %s, want 3000", got.RatString())
	}
	floor := effATR(ratio("100"), price)
	if pct := quo(mul(stopATRMult, floor), price); pct.FloatString(4) != "0.0800" {
		t.Errorf("3 × floored ATR / price = %s, want 0.0800 (8%%)", pct.FloatString(6))
	}
	if r := quo(floor, price); r.FloatString(4) != "0.0267" {
		t.Errorf("floored ATR / price = %s, want 0.0267", r.FloatString(6))
	}
	for _, c := range []struct {
		name     string
		s        []dayBar
		atr, why string
	}{
		{"ATR 100 is floored", v3Flat("100000", "50"), "2666.67", ""},
		{"ATR 3000 kept", v3Flat("100000", "1500"), "3000", ""},
		{"ATR 6000 allowed (18%)", v3Flat("100000", "3000"), "6000", ""},
		{"ATR 10000 refused (30%)", v3Flat("100000", "5000"), "", ReasonStopTooWide},
		{"25% exactly allowed", v3Flat("120000", "5000"), "10000", ""},
		{"just over 25% refused", v3Flat("120000", "5000.5"), "", ReasonStopTooWide},
		{"missing", v3Flat("100000", "50")[:5], "", ReasonATRUnavailable},
		{"ATR 0 stays missing", v3Flat("100000", "0"), "", ReasonATRZero},
		// 상한 뒤에도 남는 손절선 0 이하 갈래: 1원 단위 아래 종가 0.4 는 0.4 − 3 × 0.02 = 0.34 → 0 으로 맞춰짐.
		{"stop rounds to zero", v3Flat("0.4", "0.01"), "", ReasonStopNotPositive},
	} {
		atr, why := entryATR(MarketKR, c.s)
		if why != c.why || c.why == "" && (atr == nil || atr.Cmp(ratio(c.atr)) != 0) || c.why != "" && atr != nil {
			t.Errorf("%s: entryATR = %v %q, want %s %q", c.name, atr, why, c.atr, c.why)
		}
	}
	// stopLine 의 두 거절(원값 ≤ 0 · 맞춤 뒤 0)은 체결 단계 가드가 읽는 층이라 단위에서도 고정함.
	if _, ok := stopLine(MarketKR, ratio("100"), ratio("34")); ok {
		t.Error("stopLine(100, 34) ok, want refused (raw −2)")
	}
	if _, ok := stopLine(MarketKR, ratio("1"), ratio("1/6")); ok {
		t.Error("stopLine(1, 1/6) ok, want refused (0.5 → 0 half to even)")
	}
}

// TestV3EntryOrderCarriesEffATR 는 신호 단계 진입 주문의 ATR 이 ATR_eff 임을 레인 A · B 둘 다에서 고정함(D10 83 「entry_atr 캡처 … 양쪽」):
// 신호일 창을 평탄 봉으로 바꿔 ATR14 를 하한 아래로 만들면 주문 ATR = 0.0266667 × D 종가.
func TestV3EntryOrderCarriesEffATR(t *testing.T) {
	daysA := tradingDays(t, "2025-01-01", 262)
	scA := scenario{m: MarketKR, days: daysA, index: dailyFor(t, MarketKR, daysA[:260], risingIndex(260)), daily: map[string][]DailyBar{"P": dailyFor(t, MarketKR, daysA[:260], laneAPullback(260))}}
	daysB := tradingDays(t, "2025-01-01", 300)
	scB := scenario{m: MarketKR, days: daysB, index: dailyFor(t, MarketKR, daysB, risingIndex(300)), daily: map[string][]DailyBar{"S": dailyFor(t, MarketKR, daysB, laneBBase(300))}}
	flatten := func(s []dayBar) *big.Rat {
		c := s[len(s)-1].close
		for i := len(s) - 15; i < len(s); i++ {
			s[i].high, s[i].low, s[i].close = add(c, ratio("1")), sub(c, ratio("1")), c
		}
		return mul(atrFloorRatio, c)
	}
	cA := ctxFor(t, scA.input(daysA[259], []CandidateA{candA("P")}, nil))
	sigsA := evalLaneA(cA)
	wantA := flatten(cA.series["P"])
	cB := ctxFor(t, scB.input(daysB[299], nil, []CandidateB{candB("S", "0.9")}))
	sigsB := evalLaneB(cB)
	wantB := flatten(cB.series["S"])
	for _, id := range []int{0, 1, 2} {
		acc := NewLedger().Accounts[id]
		log := DayLog{Trades: map[string][]Trade{}}
		var err error
		want := wantA
		if id == 0 {
			err = acc.laneASignals(cA, sigsA, &log)
		} else {
			err, want = acc.laneBSignals(cB, sigsB, &log), wantB
		}
		if err != nil {
			t.Fatal(err)
		}
		if len(acc.Orders) != 1 || !acc.Orders[0].New || acc.Orders[0].ATR != want.RatString() {
			t.Errorf("%s: orders %+v events %s, want one entry with ATR %s (floor)", acc.ID, acc.Orders, jsonOf(t, log.Events), want.RatString())
		}
	}
}

// v3GuardHolding 은 레인 B 보유(직전 매수가 lastBuy, 레그가 1,020)의 신호일 입력에서 판정 뒤 마지막 15봉을 price 평탄 봉으로 바꾸고
// ones 개 봉만 고가 price + 1(TR 1)로 둠 → ATR14 = ones ÷ 14, 종가 price.
func v3GuardHolding(t *testing.T, id, lastBuy, price, legPrice string, ones int) v1Out {
	t.Helper()
	a, ctx := laneBHolding(t, id, "1050", "2025-02-21", candB("S", "0.9"), func(p *Position) {
		p.LastBuyPrice = lastBuy
		if legPrice != "" {
			p.LastLegPrice = legPrice
		}
	})
	sigs := evalLaneB(ctx)
	s := ctx.series["S"]
	for i := len(s) - 15; i < len(s); i++ {
		s[i].high, s[i].low, s[i].close = ratio(price), ratio(price), ratio(price)
	}
	for i := 0; i < ones; i++ {
		s[len(s)-1-i].high = add(ratio(price), ratio("1"))
	}
	if v, ok := atr14(s); !ok || v.Cmp(quo(ratio(fmt.Sprint(ones)), ratio("14"))) != 0 {
		t.Fatalf("fixture ATR = %v %v, want %d/14", v, ok, ones)
	}
	return v1Run(t, a, ctx, sigs)
}

// TestV3AveragingTrigger 는 물타기 발동가를 고정함: 발동가 = 직전 매수 체결가 − 1.5 × max(ATR14, 0.0266667 × D 종가), half-even(D10 83 ATR 하한).
// 종가 1,050 이면 하한 28.0000… → 1.5 배 42.0000… 이라 ATR 1 이어도 간격 42. 발동가가 직전 매수 체결가보다 낮지 않으면(하한 뒤에는
// 1.5 × 0.0266667 × 종가 < 0.5 원인 종가 12 원 이하에서만) 물타기 조건을 보지 않고 계좌 B 에만 averaging_blocked trigger_not_below_last_buy(D10 82 (아)).
// ATR 정확히 0 은 하한으로 채우지 않고 결측 갈래(B 에만 averaging_blocked — D10 85 V3 결정 3, V5 에서 기대값 바뀜). V5 보강(회신 2026-12-10 2절)부터
// 결측 갈래는 레그 2 · 3 도 안 내고 레그 조건이 맞았으면 두 계좌에 leg_blocked. 사유는 0 이라 atr_zero(V5d — 회신 2026-12-10 16:40 1절 「0은 결측이다」 ·
// 「결측(봉 부족)과 0을 원장에서 구분」, 주문 기대는 V5 그대로).
func TestV3AveragingTrigger(t *testing.T) {
	leg2 := Order{Kind: OrderLimit, Side: SideBuy, Leg: 2, Limit: "1029"}
	avg1 := Order{Kind: OrderLimit, Side: SideBuy, Qty: "9", Limit: "1039", AveragingTranche: 1}
	blocked := []Event{{Kind: EventAveragingBlocked, Reason: ReasonAvgTriggerNotBelow}}
	missing := []Event{{Kind: EventAveragingBlocked, Reason: ReasonATRZero}}
	missingLeg := append(slices.Clone(missing), Event{Kind: EventLegBlocked, Reason: ReasonATRZero})
	for _, c := range []struct {
		name, id, lastBuy, price, leg string
		ones                          int
		orders                        []Order
		events                        []Event
	}{
		// 하한 없으면 1,051 − 1.5 = 1,049.5 → 1,050 ≥ 종가 1,050 이라 물타기였음 — 하한으로 1,009 가 되어 안 닿음(레그만).
		{"floor widens the gap", AccountB, "1051", "1050", "", 14, []Order{leg2}, nil},
		// 1,092 − 42.0000… = 1,049.9999… → 1,050 → 종가 1,050 ≤ 1,050 → 물타기 1차(경계 포함).
		{"floor boundary averages", AccountB, "1092", "1050", "", 14, []Order{avg1}, nil},
		{"ATR 0 is missing, not floored", AccountB, "1092", "1050", "", 0, nil, missingLeg},          // V5 전 기대: []Order{leg2}, B 에 averaging_blocked 한 줄(회신 2026-12-10 16:40 으로 V5 확정)
		{"ATR 0 at the last buy price is missing", AccountB, "1050", "1050", "", 0, nil, missingLeg}, // V5 전 기대: []Order{leg2}, B 에 averaging_blocked 한 줄(회신 2026-12-10 16:40 으로 V5 확정)
		// 종가 10 원: 1.5 × 0.266667 = 0.4 → 10 − 0.4 = 9.6 → 10 = 직전 매수가 → 가드(레그는 종가 < 레그가라 없음).
		{"tiny price ATR 0 is missing B", AccountB, "10", "10", "", 0, nil, missing},
		{"tiny price guard B-noavg", AccountBNoAvg, "10", "10", "", 0, nil, nil},
		{"tiny price guard ATR 2/7", AccountB, "10", "10", "", 4, nil, blocked},
		// ATR 1/7 < 하한 0.266667 — 하한으로 채워진 뒤 가드에 닿음(V5 자기 리뷰 adversarial #1: 옛 ATR 0 행이 맡던 「하한 뒤 가드」 를 0 < ATR 로 옮김).
		{"tiny price guard ATR 1/7 below the floor", AccountB, "10", "10", "", 2, nil, blocked},
		// 가드가 선 뒤에도 레그 판정은 이어서 봄(결측이 아님 — 두 계좌 같게): 레그가 10 ≤ 종가 10 → 레그 2 지정가 floor(10 × 0.98) = 9.
		// ATR 2/7(ones 4) — ATR 0 은 이제 가드 앞의 결측 갈래라 가드에 닿지 않음(V5).
		{"guard keeps the leg check B", AccountB, "10", "10", "10", 4, []Order{{Kind: OrderLimit, Side: SideBuy, Leg: 2, Limit: "9"}}, blocked},
		{"guard keeps the leg check B-noavg", AccountBNoAvg, "10", "10", "10", 4, []Order{{Kind: OrderLimit, Side: SideBuy, Leg: 2, Limit: "9"}}, nil},
	} {
		got := v3GuardHolding(t, c.id, c.lastBuy, c.price, c.leg, c.ones)
		var orders []Order
		for _, o := range got.Orders {
			if o.Leg > 0 {
				o.Qty = ""
			}
			orders = append(orders, Order{Kind: o.Kind, Side: o.Side, Qty: o.Qty, Leg: o.Leg, Limit: o.Limit, AveragingTranche: o.AveragingTranche})
		}
		if jsonOf(t, orders) != jsonOf(t, c.orders) || jsonOf(t, got.Events) != jsonOf(t, c.events) {
			t.Errorf("%s: orders %s events %s, want %s / %s", c.name, jsonOf(t, orders), jsonOf(t, got.Events), jsonOf(t, c.orders), jsonOf(t, c.events))
		}
	}
}

// TestV3StopTooWideBeforeDailyLimit 는 진입 상한(stop_too_wide) 사유가 하루 2건 한도보다 앞에서 남음을 고정함(D10 83 「atr_unavailable 와 같은 자리,
// 하루 2건 한도 앞」): 우선순위 1 · 2 위가 주문을 채운 뒤 셋째(코드 순 마지막 W, ATR 상한 초과)는 daily_new_buy_limit 이 아니라 stop_too_wide.
func TestV3StopTooWideBeforeDailyLimit(t *testing.T) {
	wide := func(s []dayBar) { s[len(s)-3].high = ratio("100000000") }
	daysA := tradingDays(t, "2025-01-01", 262)
	scA := scenario{m: MarketKR, days: daysA, index: dailyFor(t, MarketKR, daysA[:260], risingIndex(260)), daily: map[string][]DailyBar{}}
	daysB := tradingDays(t, "2025-01-01", 300)
	scB := scenario{m: MarketKR, days: daysB, index: dailyFor(t, MarketKR, daysB, risingIndex(300)), daily: map[string][]DailyBar{}}
	for _, sym := range []string{"P1", "P2", "W"} {
		scA.daily[sym] = dailyFor(t, MarketKR, daysA[:260], laneAPullback(260))
		scB.daily[sym] = dailyFor(t, MarketKR, daysB, laneBBase(300))
	}
	cA := ctxFor(t, scA.input(daysA[259], []CandidateA{candA("P1"), candA("P2"), candA("W")}, nil))
	sigsA := evalLaneA(cA)
	wide(cA.series["W"])
	cB := ctxFor(t, scB.input(daysB[299], nil, []CandidateB{candB("P1", "0.9"), candB("P2", "0.9"), candB("W", "0.9")}))
	sigsB := evalLaneB(cB)
	wide(cB.series["W"])
	for _, id := range []int{0, 1, 2} {
		acc := NewLedger().Accounts[id]
		log := DayLog{Trades: map[string][]Trade{}}
		var err error
		if id == 0 {
			err = acc.laneASignals(cA, sigsA, &log)
		} else {
			err = acc.laneBSignals(cB, sigsB, &log)
		}
		if err != nil {
			t.Fatal(err)
		}
		var syms []string
		for _, o := range acc.Orders {
			syms = append(syms, o.Symbol)
		}
		want := []Event{{Account: acc.ID, Market: MarketKR, Symbol: "W", Kind: EventNotHeld, Reason: ReasonStopTooWide}}
		if fmt.Sprint(syms) != "[P1 P2]" || jsonOf(t, log.Events) != jsonOf(t, want) {
			t.Errorf("%s: orders %v events %s, want [P1 P2] and %s", acc.ID, syms, jsonOf(t, log.Events), jsonOf(t, want))
		}
	}
}

// TestV3FillPhaseLadderExhaustedReachesDayLog 는 「사다리 소진」 사건이 체결 단계(FillPhase → fillDay → takeProfitAt)의 실제 하루 기록에
// 남음을 고정함(gstack 리뷰 3회차 testing — 직접 부르는 시험만으로는 fillDay 가 버리는 기록을 넘겨도 통과했음): 7단계를 마친 7주(시작 7)가
// 8단계(1,400) 위 분봉 둘에 닿으면 매도 없이 사건 한 줄 · 표시 세움 · 상태 관문 통과.
func TestV3FillPhaseLadderExhaustedReachesDayLog(t *testing.T) {
	fb := newFillBench(t)
	up := Bar{Open: "1000", High: "1400", Low: "1000", Close: "1390", Volume: "100"}
	fb.stock("S", "1000", "1000", map[string]Bar{"10:00": up, "10:01": up})
	p := withEntry(bPosition("S", "7", "1000.0000"), "50")
	p.LadderBase, p.SellSteps, p.StepAccumQty = "7", 7, "0"
	fb.l.Accounts[1].Positions = []Position{p}
	l, log := fb.run()
	var got []Event
	for _, e := range log.Events {
		if e.Reason == ReasonLadderExhausted {
			got = append(got, e)
		}
	}
	want := []Event{{Account: AccountB, Market: MarketKR, Symbol: "S", Kind: EventHeld, Reason: ReasonLadderExhausted}}
	if jsonOf(t, got) != jsonOf(t, want) || len(log.Trades[AccountB]) != 0 {
		t.Errorf("events %s trades %+v, want one %s and no trade", jsonOf(t, got), log.Trades[AccountB], jsonOf(t, want))
	}
	if ps := l.Accounts[1].Positions; len(ps) != 1 || ps[0].Qty != "7" || !ps[0].LadderExhausted {
		t.Errorf("positions %+v, want 7 kept and ladder_exhausted", ps)
	}
	if err := CheckRecords(l, log); err != nil {
		t.Errorf("CheckRecords: %v", err)
	}
}
