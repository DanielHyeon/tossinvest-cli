package main

import (
	"fmt"
	"math/big"
	"slices"
	"strings"
	"testing"
)

// v5_test.go 는 V5 로트(사람 결정 D10 85 「V3 결정 셋」 · 부록 C 71건)의 시험임. 종목 · 값은 지어낸 것(실제 종목 · 수치 없음).
// ① 레그 2 · 3 체결 수량을 사다리가 시작된 포지션의 ladder_base 에 더함(D10 85 V3 결정 1)
// ② 당일 ATR 이 정확히 0 이면 물타기 판정을 결측과 같은 길로 건너뜀(D10 85 V3 결정 3)
// ③ ladder_exhausted 가 참이어도 다른 사유의 매도(손절 · 논리 손절)는 나감(D10 85 V3 결정 2)
// 수량은 7 의 배수가 아닌 값(10 · 5 · 4)을 써서 1/7 나눗셈 오류가 숨지 않게 함.

// v5Leg 는 레인 B 정규 레그 매수 주문임(체결가 · 수량은 buyFill 인자 — 주문의 예산은 체결 수량과 일부러 다르게 둠).
func v5Leg(m Market, leg int) Order {
	return Order{Market: m, Symbol: "S", Sector: "C26", Side: SideBuy, Kind: OrderLimit, Budget: "1000000", Limit: "1000", Leg: leg, SignalDate: "2026-12-04"}
}

// v5Fill 은 buyFill 을 수수료 0 으로 부름.
func v5Fill(t *testing.T, a *Account, o Order, price, qty string) {
	t.Helper()
	if _, err := a.buyFill(o, "2026-12-07", price, "10:00", ratio(qty), ratio("0")); err != nil {
		t.Fatal(err)
	}
}

// v5Check 는 계좌 하나를 새 원장에 넣어 상태 관문(CheckRecords)을 통과하는지 봄 — 레그 뒤 사다리 기록이 「수량 단위의 배수」 · 「일관성」 검사를 지나야 함.
func v5Check(t *testing.T, a *Account) {
	t.Helper()
	l := NewLedger()
	l.Accounts[map[string]int{AccountA: 0, AccountB: 1, AccountBNoAvg: 2}[a.ID]] = *a
	if err := CheckRecords(l, DayLog{}); err != nil {
		t.Fatalf("CheckRecords: %v", err)
	}
}

// v5Ladder 는 사다리 기록 넷(ladder_base · sell_steps · step_accum_qty · ladder_exhausted)과 보유 수량을 한 줄로 씀. 포지션이 닫혔으면 "closed".
func v5Ladder(a *Account) string {
	if len(a.Positions) == 0 {
		return "closed"
	}
	p := a.Positions[0]
	ex := ""
	if p.LadderExhausted {
		ex = " exhausted"
	}
	return fmt.Sprintf("base %s steps %d accum %s qty %s%s", p.LadderBase, p.SellSteps, p.StepAccumQty, p.Qty, ex)
}

// v5Sells 는 분봉 고가 high 하나로 익절을 재고 「사유:수량@가격」 목록을 돌려줌.
func v5Sells(t *testing.T, a *Account, m Market, high string) string {
	t.Helper()
	row := v3Bar("10:00", high)
	if m == MarketUS {
		row = [6]string{"10:00", "100", high, "100", high, "5"}
	}
	ts, _ := v3Take(t, a, m, row)
	var out []string
	for _, tr := range ts {
		out = append(out, tr.Reason+":"+tr.Qty+"@"+tr.Price)
	}
	return strings.Join(out, ",")
}

// TestV5LegFillAddsToLadderBase 는 D10 85 V3 결정 1 을 고정함: 원문 「레그 2 · 3 물량은 ladder_base 에 더한다」 · 「더하는 시점은 레그 체결 시다
// (주문 생성 시가 아니다)」 · 「물타기 수량은 계속 제외한다」 · 「시험: 레그 1만 산 상태에서 1단계 통과 시 분모 = 레그 1 수량 · 레그 2 체결 뒤
// 분모 = 레그 1+2 · 단계 인덱스는 레그 체결로 흔들리지 않음 · 7단계 상한 유지」. 평단 = 진입가 1000 · 진입 ATR 50 → k 단계 = 1000 + 50k.
// 레그는 1000 에 사서 평단을 1000 으로 둠(단계 가격이 레그로 움직이지 않게 — 분모만 잼).
func TestV5LegFillAddsToLadderBase(t *testing.T) {
	// 레그 1 = 10주 → 1단계(1050): 분모 10, 누적 10/7 → 1주 · 누적 3/7. 레그 2 = 5주 체결 → 분모 15(보유 14 가 아님 — 1단계에서 판 1주를 빼지 않음),
	// 단계 1 · 누적 3/7 그대로. 2단계(1100): 누적 3/7 + 15/7 = 18/7 → 2주 · 4/7. 레그 3 = 4주 → 분모 19. 3단계(1150): 4/7 + 19/7 = 23/7 → 3주 · 2/7.
	// (편집 전: 분모 10 그대로 → 2단계 13/7 → 1주.)
	krLadder := func(t *testing.T, id string) string {
		a := v3PosB(id, "10", "50")
		var trace []string
		trace = append(trace, v5Sells(t, a, MarketKR, "1050"), v5Ladder(a))
		v5Fill(t, a, v5Leg(MarketKR, 2), "1000", "5")
		trace = append(trace, v5Ladder(a))
		v5Check(t, a)
		trace = append(trace, v5Sells(t, a, MarketKR, "1100"), v5Ladder(a))
		v5Fill(t, a, v5Leg(MarketKR, 3), "1000", "4")
		trace = append(trace, v5Ladder(a))
		v5Check(t, a)
		trace = append(trace, v5Sells(t, a, MarketKR, "1150"), v5Ladder(a))
		return strings.Join(trace, " | ")
	}
	wantKR := strings.Join([]string{
		"step_1:1@1050", "base 10 steps 1 accum 3/7 qty 9",
		"base 15 steps 1 accum 3/7 qty 14",
		"step_2:2@1100", "base 15 steps 2 accum 4/7 qty 12",
		"base 19 steps 2 accum 4/7 qty 16",
		"step_3:3@1150", "base 19 steps 3 accum 2/7 qty 13",
	}, " | ")
	t.Run("KR leg 2 and 3 after step 1 widen the base", func(t *testing.T) {
		if got := krLadder(t, AccountB); got != wantKR {
			t.Errorf("got  %s\nwant %s", got, wantKR)
		}
	})
	// 레그는 B · B-noavg 에 똑같이 걸림(원문 「레그는 B·B-noavg에 똑같이 걸리므로 비교도 흐리지 않는다」).
	t.Run("B and B-noavg get the same ladder", func(t *testing.T) {
		if b, n := krLadder(t, AccountB), krLadder(t, AccountBNoAvg); b != n || b != wantKR {
			t.Errorf("B       %s\nB-noavg %s", b, n)
		}
	})
	// 사다리 전(1단계 전) 레그 체결: ladder_base 는 빈 값 그대로 — 첫 단계에서 그 판정의 시작 보유(10 + 5 = 15)가 분모(지금 동작, takeProfitAt 불변).
	t.Run("leg before the ladder leaves the base empty", func(t *testing.T) {
		a := v3PosB(AccountB, "10", "50")
		v5Fill(t, a, v5Leg(MarketKR, 2), "1000", "5")
		if got := v5Ladder(a); got != "base  steps 0 accum  qty 15" {
			t.Fatalf("after leg 2: %s, want no ladder record", got)
		}
		v5Check(t, a)
		if got := v5Sells(t, a, MarketKR, "1050") + " " + v5Ladder(a); got != "step_1:2@1050 base 15 steps 1 accum 1/7 qty 13" {
			t.Errorf("step 1: %s, want step_1:2@1050 with base 15 (15 ÷ 7 = 2 1/7)", got)
		}
	})
	// 물타기 체결은 사다리 뒤에도 분모를 바꾸지 않음(원문 「물타기 수량은 계속 제외한다」, D10 84 「ladder_base 불변」 은 물타기에 대해서만 남음).
	t.Run("averaging after the ladder start keeps the base", func(t *testing.T) {
		a := v3PosB(AccountB, "10", "50")
		v5Sells(t, a, MarketKR, "1050")
		avg := Order{Market: MarketKR, Symbol: "S", Sector: "C26", Side: SideBuy, Kind: OrderLimit, Qty: "3", Limit: "1000", AveragingTranche: 1, SignalDate: "2026-12-04"}
		v5Fill(t, a, avg, "1000", "3")
		if got := v5Ladder(a); got != "base 10 steps 1 accum 3/7 qty 12" || a.Positions[0].Tranches != 1 {
			t.Errorf("after averaging: %s tranches %d, want base 10 kept", got, a.Positions[0].Tranches)
		}
	})
	// 더하는 것은 체결 수량(buyFill 의 qty) — 주문 예산 ÷ 가격(1000 주)이나 체결 뒤 보유 전량이 아님.
	t.Run("adds the filled quantity, not the order budget or the holding", func(t *testing.T) {
		a := v3PosB(AccountB, "10", "50")
		v5Sells(t, a, MarketKR, "1050")
		v5Fill(t, a, v5Leg(MarketKR, 2), "1000", "1")
		if got := a.Positions[0].LadderBase; got != "11" {
			t.Errorf("base %s, want 11 (10 + filled 1)", got)
		}
	})
	// 7단계를 마친 포지션에 레그가 체결돼도 단계 번호는 7 · 소진 표시 그대로, 8단계 가격에서도 팔지 않고 사건도 다시 남기지 않음(상한 7 유지).
	t.Run("step 7 cap holds after a leg", func(t *testing.T) {
		a := v3PosB(AccountB, "7", "50")
		a.Positions[0].LadderBase, a.Positions[0].SellSteps, a.Positions[0].StepAccumQty, a.Positions[0].LadderExhausted = "7", 7, "0", true
		v5Fill(t, a, v5Leg(MarketKR, 2), "1000", "5")
		if got := v5Ladder(a); got != "base 12 steps 7 accum 0 qty 12 exhausted" {
			t.Fatalf("after leg 2: %s", got)
		}
		v5Check(t, a)
		ts, evs := v3Take(t, a, MarketKR, v3Bar("10:00", "1500"))
		if len(ts) != 0 || len(evs) != 0 || a.Positions[0].SellSteps != 7 {
			t.Errorf("trades %+v events %+v steps %d, want no step 8 sale and no repeated exhaustion", soldOf(ts), evs, a.Positions[0].SellSteps)
		}
	})
	// US(소수 주 단위 0.0001): 1단계(101) 분모 1.0000 → 0.1428 · 누적 1/17500, 레그 2 = 0.5000 → 분모 1.5000,
	// 2단계(102) 누적 1/17500 + 1.5/7 = 3751/17500 → 0.2143 · 누적 3/70000. (편집 전: 분모 1.0000 → 0.1429.)
	t.Run("US fractional base", func(t *testing.T) {
		a := NewLedger().Accounts[1]
		a.Positions = []Position{withEntry(Position{Market: MarketUS, Symbol: "S", Sector: "C26", Qty: "1.0000", AvgPrice: "100", Invested: "0", LastBuyPrice: "100", LastBuyQty: "1.0000",
			Legs: 1, LastLegPrice: "100", LastLegDate: "2026-12-01"}, "1")}
		var trace []string
		trace = append(trace, v5Sells(t, &a, MarketUS, "101"))
		v5Fill(t, &a, v5Leg(MarketUS, 2), "100", "0.5")
		trace = append(trace, v5Ladder(&a))
		v5Check(t, &a)
		trace = append(trace, v5Sells(t, &a, MarketUS, "102"), v5Ladder(&a))
		want := "step_1:0.1428@101.00 | base 1.5000 steps 1 accum 1/17500 qty 1.3572 | step_2:0.2143@102.00 | base 1.5000 steps 2 accum 3/70000 qty 1.1429"
		if got := strings.Join(trace, " | "); got != want {
			t.Errorf("got  %s\nwant %s", got, want)
		}
	})
	// 레인 A 는 사다리 칸이 없음 — 차수 매수(레그 아님)가 사다리 기록을 만들지 않고 상태 관문을 지남.
	t.Run("lane A buy makes no ladder record", func(t *testing.T) {
		a := NewLedger().Accounts[0]
		a.Positions = []Position{v3PosA(MarketKR, "10")}
		v5Fill(t, &a, Order{Market: MarketKR, Symbol: "S", Sector: "C26", Side: SideBuy, Kind: OrderEntry, Budget: "1", Tranche: 2}, "1000", "5")
		if p := a.Positions[0]; p.LadderBase != "" || p.SellSteps != 0 || p.StepAccumQty != "" || p.Qty != "15" {
			t.Errorf("lane A %+v, want no ladder fields", p)
		}
		v5Check(t, &a)
	})
	// 생산 경로(placeBuy): 레그 주문은 체결 단계에서 상한으로 줄어들 수 있음 — 더하는 것은 줄어든 실제 체결 수량. 체결 단계는 주문 하나에 buyFill 한 번.
	t.Run("placeBuy adds the reduced fill", func(t *testing.T) {
		a := v3PosB(AccountB, "10", "50")
		v5Sells(t, a, MarketKR, "1050")
		a.Cash[MarketKR] = "1000000"
		o := v5Leg(MarketKR, 2)
		o.Budget = "600000"
		log := DayLog{Trades: map[string][]Trade{}}
		ok, err := a.placeBuy(&dayCtx{in: DayInput{Market: MarketKR, Date: "2026-12-07"}}, o, Outcome{Status: StatusFilled, Label: "10:00", Price: "1000"}, ratio("1"),
			map[string]*big.Rat{"S": ratio("1000")}, RegimeResult{Regime: RegimeOffense}, &log)
		if err != nil || !ok || len(log.Trades[AccountB]) != 1 {
			t.Fatalf("placeBuy ok %v err %v trades %+v", ok, err, log.Trades)
		}
		filled := mustRat(log.Trades[AccountB][0].Qty)
		if filled.Cmp(ratio("600")) >= 0 || !slices.ContainsFunc(log.Events, func(e Event) bool { return e.Kind == EventBuyReduced }) {
			t.Fatalf("fixture: fill %s not reduced below the budget 600 (events %+v)", filled.RatString(), log.Events)
		}
		if want := fmtQty(MarketKR, add(ratio("10"), filled)); a.Positions[0].LadderBase != want || a.Positions[0].SellSteps != 1 || a.Positions[0].StepAccumQty != "3/7" {
			t.Errorf("after reduced leg: %s, want base %s steps 1 accum 3/7", v5Ladder(a), want)
		}
		v5Check(t, a)
	})
}

// TestV5LegOrderLeavesBaseAlone 는 레그 주문을 만들 때(신호 단계)는 ladder_base 를 건드리지 않음을 고정함 — D10 85 원문 「더하는 시점은 레그 체결 시다
// (주문 생성 시가 아니다). 체결 전에 더하면 없는 물량의 1/7을 팔게 된다.」. 사다리가 시작된 포지션(분모 4 · 1단계 · 누적 4/7)에 레그 2 조건이 맞는 날.
// (자기 리뷰 adversarial #5 — 다른 레그 시험은 모두 사다리 전 포지션이라 주문 생성 때 더하는 변이를 못 잡았음.)
func TestV5LegOrderLeavesBaseAlone(t *testing.T) {
	for _, id := range []string{AccountB, AccountBNoAvg} {
		a, ctx := v1Holding(t, id, 300, atrTail("200000"), candB("S", "0.9"), func(p *Position) {
			p.LadderBase, p.SellSteps, p.StepAccumQty = "4", 1, "4/7"
		})
		got := v1Run(t, a, ctx, []CandidateSignal{{Lane: "B", Symbol: "S", Pass: true}})
		if want := []Order{{Kind: OrderLimit, Side: SideBuy, Limit: "196000", Leg: 2}}; jsonOf(t, got.Orders) != jsonOf(t, want) {
			t.Fatalf("%s: orders %s, want leg 2 %s", id, jsonOf(t, got.Orders), jsonOf(t, want))
		}
		if l := v5Ladder(a); l != "base 4 steps 1 accum 4/7 qty 4" {
			t.Errorf("%s: after the leg order %s, want the ladder untouched until the fill", id, l)
		}
	}
}

// v5ZeroTail 은 마지막 15봉이 전부 시가 = 고가 = 저가 = 종가 = close 인 평탄 꼬리임 → ATR14 가 정확히 0(TR 14개가 전부 0).
func v5ZeroTail(close string) []dspec { return slices.Repeat([]dspec{flatSpec(close, "1000")}, 15) }

// v5TinyTail 은 v5ZeroTail 에서 한 봉의 고가만 14 올린 꼬리임 → TR 하나 14 · ATR14 = 1(0 보다 크고 하한보다 훨씬 작음).
func v5TinyTail(close string) []dspec {
	tail := v5ZeroTail(close)
	tail[7].h = add(ratio(close), ratio("14")).RatString()
	return tail
}

// TestV5ATRZeroSkipsAveraging 는 D10 85 V3 결정 3 을 고정함: 원문 「ATR 이 정확히 0 이면 물타기도 하지 않는다 — 고친다」 · 「0은 «작은 변동성»이
// 아니라 값이 없는 상태(거래정지·데이터 결함)다」 · 「진입 금지(지금 그대로) + 물타기 skip + 사유 「ATR 결측 — 판정하지 않음」」.
// 직전 매수 155,036 · 종가 140,000: 하한으로 채우면 ATR_eff = 0.0266667 × 140,000 = 3,733.338 → 발동가 149,436 ≥ 종가라 물타기가 섰음(편집 전).
// 결측 갈래와 같은 길: 물타기 주문 없음, B 에만 averaging_blocked/atr_unavailable. V5 보강(회신 2026-12-10 2절)부터 결측 갈래는 레그 2 · 3 도 안 냄 —
// 아래 「ATR 0 … leg」 서브시험의 기대값은 ATR 0 처리에 대한 사람 답에 따라 되돌릴 수 있는 줄.
// 서브시험 C70 · C71 은 v10 부록 C 의 새 2건(대조표 v3-appendix-c-map.txt).
func TestV5ATRZeroSkipsAveraging(t *testing.T) {
	blocked := []Event{{Kind: EventAveragingBlocked, Reason: ReasonATRUnavailable}}
	run := func(t *testing.T, id string, tail []dspec, lastLeg string) v1Out {
		t.Helper()
		a, ctx := v1Holding(t, id, 300, tail, candB("S", "0.9"), func(p *Position) { p.LastLegPrice = lastLeg })
		return v1Run(t, a, ctx, []CandidateSignal{{Lane: "B", Symbol: "S", Pass: true}})
	}
	t.Run("fixture ATR is exactly 0", func(t *testing.T) {
		_, ctx := v1Holding(t, AccountB, 300, v5ZeroTail("140000"), candB("S", "0.9"), nil)
		if v, ok := atr14(ctx.series["S"]); !ok || v.Sign() != 0 {
			t.Fatalf("atr14 = %v %v, want exactly 0", v, ok)
		}
	})
	// C70 「ATR이 정확히 0이면 판정 skip(하한으로 채우지 않음)」: 직전 레그가 158,000 > 종가라 레그도 없음 → 주문 0.
	t.Run("C70 ATR exactly 0 skips averaging instead of flooring", func(t *testing.T) {
		for _, id := range []string{AccountB, AccountBNoAvg} {
			if got := run(t, id, v5ZeroTail("140000"), "158000"); len(got.Orders) != 0 {
				t.Errorf("%s: orders %s, want none (floored trigger 149436 would have bought)", id, jsonOf(t, got.Orders))
			}
		}
	})
	// C71 「ATR 0이면 사유에 결측으로 남는다」: B 는 atr_unavailable 한 줄, B-noavg 는 물타기 단계가 없어 기록 없음.
	t.Run("C71 ATR 0 is recorded as missing on B only", func(t *testing.T) {
		for id, want := range map[string][]Event{AccountB: blocked, AccountBNoAvg: nil} {
			if got := run(t, id, v5ZeroTail("140000"), "158000"); jsonOf(t, got.Events) != jsonOf(t, want) {
				t.Errorf("%s: events %s, want %s", id, jsonOf(t, got.Events), jsonOf(t, want))
			}
		}
	})
	// 같은 날 레그 조건(종가 ≥ 직전 레그가 130,000 · 다른 ISO 주 · 후보 통과)이 맞아도 결측 갈래라 레그 2 를 안 내고 두 계좌에 leg_blocked atr_unavailable(V5 보강).
	// 되돌릴 수 있는 줄(ATR 0 — 사람 답 대기): V5 기대값은 두 계좌 레그 2 지정가 137,200(140,000 × 0.98) · 사건 B 만 averaging_blocked.
	t.Run("ATR 0 takes the missing path for legs too", func(t *testing.T) {
		legBlocked := Event{Kind: EventLegBlocked, Reason: ReasonATRUnavailable}
		for id, wantEv := range map[string][]Event{AccountB: append(slices.Clone(blocked), legBlocked), AccountBNoAvg: {legBlocked}} {
			if got := run(t, id, v5ZeroTail("140000"), "130000"); len(got.Orders) != 0 || jsonOf(t, got.Events) != jsonOf(t, wantEv) {
				t.Errorf("%s: orders %s events %s, want none and %s", id, jsonOf(t, got.Orders), jsonOf(t, got.Events), jsonOf(t, wantEv))
			}
		}
	})
	// 0 < ATR < 하한(ATR 1)은 지금처럼 하한으로 채움(원문 「0.1% 가드는 하한이 대신한다」는 0 < ATR < 하한 구간에 대한 문장) — 발동가 149,436 · 물타기 1주.
	t.Run("tiny positive ATR is still floored", func(t *testing.T) {
		_, ctx := v1Holding(t, AccountB, 300, v5TinyTail("140000"), candB("S", "0.9"), nil)
		if v, ok := atr14(ctx.series["S"]); !ok || v.Cmp(ratio("1")) != 0 {
			t.Fatalf("fixture atr14 = %v %v, want 1", v, ok)
		}
		if got := run(t, AccountB, v5TinyTail("140000"), "158000"); jsonOf(t, got.Orders) != jsonOf(t, avgOrder("1", "138600", 1)) || len(got.Events) != 0 {
			t.Errorf("B: orders %s events %s, want averaging 1 @138600 and no event", jsonOf(t, got.Orders), jsonOf(t, got.Events))
		}
		if got := run(t, AccountBNoAvg, v5TinyTail("140000"), "158000"); len(got.Orders) != 0 || len(got.Events) != 0 {
			t.Errorf("B-noavg: orders %s events %s, want none", jsonOf(t, got.Orders), jsonOf(t, got.Events))
		}
	})
}

// TestV5LadderExhaustedDoesNotBlockOtherSells 는 D10 85 V3 결정 2 를 고정함: 원문 「판정 결과에 영향을 주지 않는다는 것을 시험으로 고정해라
// (이 값이 참이어도 다른 사유로 매도가 서면 매도는 나간다)」. 7단계를 마친 레인 B 포지션에서 ladder_exhausted 참 · 거짓의 체결 · 주문이 같음.
func TestV5LadderExhaustedDoesNotBlockOtherSells(t *testing.T) {
	for _, id := range []string{AccountB, AccountBNoAvg} {
		// (가) 손절: 평단 = 진입가 1000 · 진입 ATR 50 → 손절선 850, 저가 840 분봉 → 7주 전량 850 에 매도.
		stop := func(ex bool) string {
			a := v3PosB(id, "7", "50")
			a.Positions[0].LadderBase, a.Positions[0].SellSteps, a.Positions[0].StepAccumQty, a.Positions[0].LadderExhausted = "7", 7, "0", ex
			tr, ok, err := a.stopAt(MarketKR, "S", mkBars(t, MarketKR, "2026-12-04", [][6]string{{"10:00", "1000", "1000", "840", "900", "5"}})[0], "2026-12-04")
			if err != nil || !ok || tr.Kind != TradeStop || tr.Qty != "7" || tr.Price != "850" || len(a.Positions) != 0 {
				t.Errorf("%s exhausted=%v: stop %+v ok %v err %v positions %+v, want 7 @850 and closed", id, ex, tr, ok, err, a.Positions)
			}
			return jsonOf(t, tr)
		}
		if on, off := stop(true), stop(false); on != off {
			t.Errorf("%s stop differs:\nexhausted %s\nnot       %s", id, on, off)
		}
		// (나) 논리 손절: 신호일 논리 손절 사유가 있으면 전량 정리 주문(logic_stop:…) 하나.
		logic := func(ex bool) string {
			cand := candB("S", "0.9")
			cand.LogicStop = sPtr("reason")
			a, ctx := v1Holding(t, id, 300, atrTail("200000"), cand, func(p *Position) {
				p.LadderBase, p.SellSteps, p.StepAccumQty, p.LadderExhausted = "4", 7, "0", ex
			})
			got := v1Run(t, a, ctx, evalLaneB(ctx))
			if want := []Order{{Kind: OrderOpen, Side: SideSell, Qty: "4", Reason: "logic_stop:reason"}}; jsonOf(t, got.Orders) != jsonOf(t, want) {
				t.Errorf("%s exhausted=%v: orders %s, want %s", id, ex, jsonOf(t, got.Orders), jsonOf(t, want))
			}
			return jsonOf(t, got)
		}
		if on, off := logic(true), logic(false); on != off {
			t.Errorf("%s logic stop differs:\nexhausted %s\nnot       %s", id, on, off)
		}
	}
}
