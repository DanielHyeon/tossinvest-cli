package main

// 리뷰 넷 B1(사람 결정 2026-12-21, design D10 144 (사)): 국면 판정 불가(c.unjudged)인 날은 새 포지션뿐 아니라 보유 종목의 추가 매수
// (레인 B 레그 2 · 3 · 물타기, 레인 A 역배열 2 · 3차)도 주문을 내지 않음 — 「모르면 안 산다」. 매도 · 청산 경로는 그대로.
// 시험마다 판정된 날 대조(같은 픽스처에서 주문이 섬)를 먼저 단언함 — 대조가 없으면 「주문 0」 이 픽스처 탓인지 가를 수 없음.

import "testing"

// r4Unjudge 는 문맥을 국면 판정 불가 날로 바꿈(account_day.go 가 만드는 모양: unjudged + 방어 상한 + 사유 코드).
func r4Unjudge(c *dayCtx) *dayCtx {
	c.unjudged = true
	c.regime = RegimeResult{Regime: RegimeDefense, Code: ReasonRegimeBarStale, Reason: ReasonRegimeBarStale}
	return c
}

// TestReview4UnjudgedRegimeBlocksLaneBAdds 는 레인 B 의 레그 · 물타기가 판정 불가 날에 서지 않고(두 계좌), 단계(Legs · Tranches)를 쓰지 않으며,
// 조건이 맞았던 회차에만 사유 regime_unavailable 이 남음을 고정함. 다음 회차에 판정이 돌아오면 같은 주문이 섬.
func TestReview4UnjudgedRegimeBlocksLaneBAdds(t *testing.T) {
	week := "2025-02-21" // 신호일과 다른 ISO 주
	leg := []Order{{Kind: OrderLimit, Side: SideBuy, Limit: "1029", Leg: 2}}
	avg := []Order{{Kind: OrderLimit, Side: SideBuy, Qty: "9", Limit: "1040", AveragingTranche: 1}}
	avgAt1050 := []Order{{Kind: OrderLimit, Side: SideBuy, Qty: "9", Limit: "1039", AveragingTranche: 1}} // 종가 1050 × 0.99 내림
	lastBuy := func(p *Position) { p.LastBuyPrice = "1156" }                                              // 발동가 1156 − 1.5 × 70 = 1051 ≥ 종가 1051
	for _, c := range []struct {
		name, id, closeD, upside string
		pos                      func(*Position)
		judged                   []Order
		events                   []Event
	}{
		{"leg B", AccountB, "1050", "0.9", nil, leg, []Event{{Kind: EventLegBlocked, Reason: ReasonRegimeUnavailable}}},
		{"leg B-noavg", AccountBNoAvg, "1050", "0.9", nil, leg, []Event{{Kind: EventLegBlocked, Reason: ReasonRegimeUnavailable}}},
		{"averaging B", AccountB, "1051", "0.4", lastBuy, avg, []Event{{Kind: EventAveragingBlocked, Reason: ReasonRegimeUnavailable}}},
		// 같은 장부의 B-noavg: 물타기 단계 자체가 없어 판정된 날에도 주문이 없고, 판정 불가 날에 차단 사건도 남기지 않음(사건은 B 만 —
		// 두 계좌의 사건 수 차이가 「물타기가 막힌 횟수」 로 읽히므로 B-noavg 에 적으면 비교가 흐려짐). 갈래에 닿는지는 위 B 행의 대조군이 같은 장부로 고정함.
		{"averaging B-noavg", AccountBNoAvg, "1051", "0.4", lastBuy, nil, nil},
		// 물타기 조건과 레그 조건이 같은 회차에 맞음(종가 1050: 레인 B 규칙 통과 — 1051 부터는 chart_above_mid 로 탈락해 레그 조건이 거짓 —, 직전 레그가 1020 이상, 발동가 1051 이하).
		// 판정된 날은 물타기만 서고 레그는 안 봄. 판정 불가 날도 같은 길 — 물타기 차단 사건 한 줄뿐이고 레그 차단 사건은 남기지 않음(안 나간 레그를 두 번 세지 않게).
		// 레그 조건이 참인지는 첫 행(같은 종가 · 같은 상승여력, 발동가만 낮음)이 레그 주문으로 고정함.
		{"averaging and leg due B", AccountB, "1050", "0.9", lastBuy, avgAt1050, []Event{{Kind: EventAveragingBlocked, Reason: ReasonRegimeUnavailable}}},
		{"averaging and leg due B-noavg", AccountBNoAvg, "1050", "0.9", lastBuy, nil, nil},
	} {
		a, ctx := laneBHolding(t, c.id, c.closeD, week, candB("S", c.upside), c.pos)
		if got := v1Run(t, a, ctx, evalLaneB(ctx)); jsonOf(t, got.Orders) != jsonOf(t, c.judged) {
			t.Fatalf("%s: judged control orders %s, want %s — fixture no longer reaches the add", c.name, jsonOf(t, got.Orders), jsonOf(t, c.judged))
		}
		a, ctx = laneBHolding(t, c.id, c.closeD, week, candB("S", c.upside), c.pos)
		before := jsonOf(t, a.Positions)
		got := v1Run(t, a, r4Unjudge(ctx), evalLaneB(ctx))
		if len(got.Orders) != 0 || jsonOf(t, got.Events) != jsonOf(t, c.events) {
			t.Errorf("%s: unjudged day orders %s events %s, want none and %s", c.name, jsonOf(t, got.Orders), jsonOf(t, got.Events), jsonOf(t, c.events))
		}
		if after := jsonOf(t, a.Positions); after != before {
			t.Errorf("%s: unjudged day changed the position %s → %s (a blocked add must not spend its step)", c.name, before, after)
		}
		// 다음 회차: 같은 장부, 판정이 돌아온 문맥 — 같은 주문.
		_, next := laneBHolding(t, c.id, c.closeD, week, candB("S", c.upside), c.pos)
		if got := v1Run(t, a, next, evalLaneB(next)); jsonOf(t, got.Orders) != jsonOf(t, c.judged) {
			t.Errorf("%s: judged next orders %s, want %s", c.name, jsonOf(t, got.Orders), jsonOf(t, c.judged))
		}
	}
}

// TestReview4UnjudgedRegimeKeepsSells 는 판정 불가 날에도 매도 경로가 그대로임을 고정함(사람 결정 「손절·익절 등 매도/청산 경로는 유지」):
// 논리 손절 사유가 있는 보유 종목은 레인 B · 레인 A 모두 전량 정리 주문이 서고 매수는 없음.
func TestReview4UnjudgedRegimeKeepsSells(t *testing.T) {
	for _, id := range []string{AccountB, AccountBNoAvg} {
		cand := candB("S", "0.9")
		cand.LogicStop = sPtr("audit_opinion")
		a, ctx := laneBHolding(t, id, "1051", "2025-02-21", cand, nil)
		want := []Order{{Kind: OrderOpen, Side: SideSell, Qty: "294", Reason: "logic_stop:audit_opinion"}}
		if got := v1Run(t, a, r4Unjudge(ctx), evalLaneB(ctx)); jsonOf(t, got.Orders) != jsonOf(t, want) {
			t.Errorf("%s: unjudged day orders %s, want the logic-stop sale %s", id, jsonOf(t, got.Orders), jsonOf(t, want))
		}
	}
	up, d := laneAScenario(t, MarketKR, map[string][]dspec{"X": l1CrossUp()})
	pos := v4Pos(AccountA, MarketKR, "X", "10", "1000.0000")
	pos.Inverse, pos.Tranche = true, 1
	a, _ := l1Run(t, l1Account(pos), r4Unjudge(l1Ctx(t, up, d, l1Cand("X", l1Stop(LogicStopOperatingTurn)))))
	if b, s := l1Buys(a), v4Sells(a); len(b) != 0 || jsonOf(t, s) != jsonOf(t, []Order{{Symbol: "X", Qty: "10", Reason: "logic_stop:operating_loss_turn"}}) {
		t.Errorf("lane A unjudged day: buys %+v sells %+v, want the logic-stop sale only", b, s)
	}
}

// TestReview4UnjudgedRegimeBlocksLaneAInverseTranche 는 레인 A 역배열 2 · 3차가 판정 불가 날에 서지 않음을 고정함: 주문 0 · Tranche 불변 ·
// leg_blocked regime_unavailable 한 줄(돌파가 맞은 회차에만). 다음 회차에 판정이 돌아오면 같은 차수 주문.
// 논리 손절 판정 불가와 겹치면 사유는 앞 가드(logical_unjudgeable) — 새 가드는 그 뒤에 섬.
func TestReview4UnjudgedRegimeBlocksLaneAInverseTranche(t *testing.T) {
	up, d := laneAScenario(t, MarketKR, map[string][]dspec{"X": l1CrossUp()})
	flat, _ := laneAScenario(t, MarketKR, map[string][]dspec{"X": flatSpecs("1000", 260)})
	blocked := func(reason string) string {
		return jsonOf(t, []Event{{Account: AccountA, Market: MarketKR, Symbol: "X", Kind: EventLegBlocked, Reason: reason}})
	}
	for _, tranche := range []int{1, 2} {
		pos := v4Pos(AccountA, MarketKR, "X", "10", "1000.0000")
		pos.Inverse, pos.Tranche = true, tranche
		want := jsonOf(t, []Order{{Symbol: "X", Tranche: tranche + 1}})
		a, _ := l1Run(t, l1Account(pos), l1Ctx(t, up, d, l1Cand("X", l1Stop(""))))
		if b := l1Buys(a); jsonOf(t, b) != want {
			t.Fatalf("tranche %d judged control: buys %+v, want one tranche %d order — fixture no longer reaches the add", tranche, b, tranche+1)
		}
		a, log := l1Run(t, l1Account(pos), r4Unjudge(l1Ctx(t, up, d, l1Cand("X", l1Stop("")))))
		if b := l1Buys(a); len(b) != 0 {
			t.Errorf("tranche %d unjudged day: buys %+v, want none", tranche, b)
		}
		if i, ok := a.position(MarketKR, "X"); !ok || a.Positions[i].Tranche != tranche {
			t.Errorf("tranche %d unjudged day: positions %+v, want X with the tranche unchanged", tranche, a.Positions)
		}
		if e := eventsOf([]DayLog{log}, EventLegBlocked); jsonOf(t, e) != blocked(ReasonRegimeUnavailable) {
			t.Errorf("tranche %d unjudged day: leg_blocked %+v, want one X regime_unavailable", tranche, e)
		}
		a, _ = l1Run(t, l1Account(a.Positions...), l1Ctx(t, up, d, l1Cand("X", l1Stop(""))))
		if b := l1Buys(a); jsonOf(t, b) != want {
			t.Errorf("tranche %d judged next: buys %+v, want one tranche %d order", tranche, b, tranche+1)
		}
		// 돌파 없는 회차: 판정 불가 날이어도 기록 없음.
		_, log = l1Run(t, l1Account(pos), r4Unjudge(l1Ctx(t, flat, d, l1Cand("X", l1Stop("")))))
		if e := eventsOf([]DayLog{log}, EventLegBlocked); len(e) != 0 {
			t.Errorf("tranche %d no cross: leg_blocked %+v, want none", tranche, e)
		}
		// 두 판정 불가가 겹침: 앞 가드의 사유.
		a, log = l1Run(t, l1Account(pos), r4Unjudge(l1Ctx(t, up, d, l1Cand("X", nil))))
		if e := eventsOf([]DayLog{log}, EventLegBlocked); len(l1Buys(a)) != 0 || jsonOf(t, e) != blocked(ReasonLogicalUnjudgeable) {
			t.Errorf("tranche %d both unjudged: buys %+v leg_blocked %+v, want none and one logical_unjudgeable", tranche, l1Buys(a), e)
		}
	}
}
