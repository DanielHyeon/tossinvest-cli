package main

import (
	"fmt"
	"strings"
	"testing"
)

// account_fill_test.go 는 체결 단계의 시간 순서(사람 결정 2026-12-07 둘째·셋째, design D4)와 신호 단계의 국면 규칙(D7)을 고정함.
// 입력은 전부 코드로 만듦(외부 호출 없음).

// fillBench 는 체결 단계 하나를 돌릴 최소 입력임: 거래일 [D−1, D], 종목마다 D−1 일봉 하나(평가 가격), 그날 분봉.
type fillBench struct {
	t       *testing.T
	days    []string
	l       Ledger
	daily   map[string][]DailyBar
	base    map[string]string         // 종목 → 분봉 기본 가격
	minute  map[string]map[string]Bar // 종목 → 이름표 → 덮어쓸 봉
	indexOv map[string]Bar            // 지수 분봉 이름표 → 덮어쓸 봉
}

func newFillBench(t *testing.T) *fillBench {
	t.Helper()
	l := NewLedger()
	days := tradingDays(t, "2026-02-02", 2)
	l.Progress[MarketKR] = MarketProgress{Date: days[0], Stage: StageDone, Regime: RegimeResult{Regime: RegimeOffense}, LastJudged: RegimeResult{Regime: RegimeOffense}}
	return &fillBench{t: t, days: days, l: l, daily: map[string][]DailyBar{}, base: map[string]string{}, minute: map[string]map[string]Bar{}}
}

// stock 은 종목 하나를 둠: D−1 종가 mark(평가 가격), 분봉 기본 가격 base, 덮어쓸 봉.
func (b *fillBench) stock(sym, mark, base string, ov map[string]Bar) {
	b.daily[sym] = dailyFor(b.t, MarketKR, b.days[:1], []dspec{flatSpec(mark, "1000")})
	b.base[sym], b.minute[sym] = base, ov
}

func (b *fillBench) run() (Ledger, DayLog) {
	b.t.Helper()
	l, log, err := b.runErr()
	if err != nil {
		b.t.Fatalf("FillPhase: %v", err)
	}
	return l, log
}

// runErr 는 run 과 같되 체결 단계 오류를 돌려줌(거절 시험용).
func (b *fillBench) runErr() (Ledger, DayLog, error) {
	b.t.Helper()
	d := b.days[1]
	stocks := map[string][]Bar{}
	for sym, p := range b.base {
		stocks[sym] = minuteDay(b.t, MarketKR, d, p, b.minute[sym])
	}
	in := DayInput{Market: MarketKR, Date: d, TradingDays: b.days, Daily: b.daily}
	return FillPhase(b.l, in, fillsFor(MarketKR, d, minuteDay(b.t, MarketKR, d, "2500", b.indexOv), stocks))
}

func bPosition(sym, qty, avg string) Position {
	return withStopPct(Position{Market: MarketKR, Symbol: sym, Sector: "C26", Qty: qty, AvgPrice: avg, Invested: "0", LastBuyPrice: avg, LastBuyQty: qty,
		Legs: 1, LastLegPrice: avg, LastLegDate: "2026-01-20"}, 15)
}

func kinds(ts []Trade) []string {
	var out []string
	for _, t := range ts {
		out = append(out, fmt.Sprintf("%s %s %s@%s", t.Label, t.Kind, t.Qty, t.Price))
	}
	return out
}

// TestSameBarAveragingAndStopStopWins 는 spec 「같은 분봉에 물타기와 손절이 함께 닿음」임: 손절이 먼저 체결되어 포지션이 닫히고
// 물타기는 체결되지 않으며 position_closed 가 남음(사람 조건 「정리될 종목에 돈을 더 넣지 않는다」).
// B 평단 1000·100주 → 손절가 850. 10:00 봉 저가 840 이 물타기 지정가 980 과 손절가를 모두 지남.
func TestSameBarAveragingAndStopStopWins(t *testing.T) {
	b := newFillBench(t)
	b.stock("S", "1000", "1000", map[string]Bar{"10:00": {Open: "990", High: "990", Low: "840", Close: "845", Volume: "100"}})
	acc := &b.l.Accounts[1]
	acc.Positions = []Position{bPosition("S", "100", "1000.0000")}
	acc.Orders = []Order{{Market: MarketKR, Symbol: "S", Sector: "C26", Side: SideBuy, Kind: OrderLimit, Qty: "103", Limit: "980", AveragingTranche: 1, SignalDate: b.days[0]}}
	l, log := b.run()
	if got := kinds(log.Trades[AccountB]); strings.Join(got, ",") != "10:00 stop 100@850" {
		t.Errorf("B trades = %v, want only the 10:00 stop at 850", got)
	}
	if _, held := l.Accounts[1].position(MarketKR, "S"); held {
		t.Errorf("averaging reopened the stopped position")
	}
	if e := eventsOf([]DayLog{log}, EventHeld); len(e) != 1 || e[0].Symbol != "S" || e[0].Reason != "position_closed" {
		t.Errorf("held events = %+v, want S position_closed", e)
	}
}

// TestAveragingThenStopKeepsEntryStop 는 spec 「물타기 뒤에도 손절선은 진입 때 값」임(V2 · D10 79 — 옛 「새 평단으로 잰다」를 뒤집음).
// B 평단 1000·100주(진입 ATR 50 → 손절선 850) → 10:00 물타기 100주 @900 체결 → 새 평단 950. 손절선은 850 그대로여서
// 13:00 저가 830(옛 규칙의 새 평단 손절가 808 위)이 손절을 부름 — 체결가는 시가 850(= 손절선).
func TestAveragingThenStopKeepsEntryStop(t *testing.T) {
	b := newFillBench(t)
	// 분봉 기본 가격 940: 분할 매도 1단계(평단 + 1 × ATR — 1050 · 1000)에 안 닿고 지정가 900 위.
	b.stock("S", "1000", "940", map[string]Bar{
		"10:00": {Open: "940", High: "940", Low: "895", Close: "900", Volume: "100"},
		"13:00": {Open: "850", High: "850", Low: "830", Close: "840", Volume: "100"},
	})
	acc := &b.l.Accounts[1]
	acc.Positions = []Position{bPosition("S", "100", "1000.0000")}
	acc.Orders = []Order{{Market: MarketKR, Symbol: "S", Sector: "C26", Side: SideBuy, Kind: OrderLimit, Qty: "100", Limit: "900", AveragingTranche: 1, SignalDate: b.days[0]}}
	l, log := b.run()
	if got := kinds(log.Trades[AccountB]); strings.Join(got, ",") != "10:00 limit 100@900,13:00 stop 200@850" {
		t.Errorf("B trades = %v, want the 10:00 averaging fill then the 13:00 stop at the entry stop 850", got)
	}
	if _, held := l.Accounts[1].position(MarketKR, "S"); held {
		t.Errorf("position = %+v, want closed by the entry stop", l.Accounts[1].Positions)
	}
}

// laterSellBench 는 레인 A 의 09:35 진입이 현금 20% 바닥에 걸려 줄어드는 장부임. X 는 다른 업종 보유분이고 목표가 2200.
// 현금 700,000 · X 1000주 @2000(평가) → 총자산 2,700,000, 현금 바닥 여유 160,000.
func laterSellBench(t *testing.T, xBar map[string]Bar) *fillBench {
	b := newFillBench(t)
	b.stock("P", "1270", "1270", nil)
	b.stock("X", "2000", "2000", xBar)
	a := &b.l.Accounts[0]
	a.Cash[MarketKR] = "700000"
	a.Positions = []Position{withStopPct(Position{Market: MarketKR, Symbol: "X", Sector: "C27", Qty: "1000", AvgPrice: "2000.0000", Invested: "2000000", LastBuyPrice: "2000", LastBuyQty: "1000", Target: "2200", Tranche: 1}, 12)}
	a.Orders = []Order{{Market: MarketKR, Symbol: "P", Sector: "C26", Side: SideBuy, Kind: OrderEntry, Budget: "800000", New: true, Tranche: 1, ATR: "50", High52: "1400", SignalDate: b.days[0]}}
	return b
}

func entryQty(t *testing.T, log DayLog) string {
	t.Helper()
	for _, tr := range log.Trades[AccountA] {
		if tr.Symbol == "P" && tr.Kind == TradeEntry {
			return tr.Qty
		}
	}
	t.Fatalf("no P entry: %v", kinds(log.Trades[AccountA]))
	return ""
}

// TestLaterSellCashNotUsedForEarlierBuy 는 spec 「뒤의 매도 현금으로 앞의 매수를 채우지 않음」임:
// 11:00 X 목표가 절반 익절이 있어도 09:35 P 매수 수량은 익절이 없을 때와 같음(현금 바닥에 걸려 줄어든 그대로).
func TestLaterSellCashNotUsedForEarlierBuy(t *testing.T) {
	_, without := laterSellBench(t, nil).run()
	_, with := laterSellBench(t, map[string]Bar{"11:00": {Open: "2100", High: "2200", Low: "2100", Close: "2150", Volume: "100"}}).run()
	if got := kinds(with.Trades[AccountA]); len(got) != 2 || !strings.Contains(got[1], "11:00 take_profit 500@2200") {
		t.Fatalf("A trades with the later sale = %v, want the 11:00 take profit after the entry", got)
	}
	q1, q2 := entryQty(t, without), entryQty(t, with)
	if q1 != q2 || q1 == "629" {
		t.Errorf("09:35 entry qty = %s with a later 11:00 sale, %s without — want equal and reduced below 629 by the cash floor", q2, q1)
	}
	if e := eventsOf([]DayLog{with}, EventBuyReduced); len(e) != 1 || e[0].Reason != "cash_floor" {
		t.Errorf("buy_reduced events = %+v, want one cash_floor", e)
	}
}

// TestSameBarTakeProfitFundsBuy 는 spec 「같은 분봉에 익절과 매수가 함께 닿음」임: 익절이 먼저 장부에 반영되고
// 매수의 상한 확인은 그 뒤의 현금으로 함(09:35 X 익절 현금이 같은 09:35 P 매수의 현금 바닥 여유에 들어감).
func TestSameBarTakeProfitFundsBuy(t *testing.T) {
	_, without := laterSellBench(t, nil).run()
	_, with := laterSellBench(t, map[string]Bar{"09:35": {Open: "2100", High: "2200", Low: "2100", Close: "2150", Volume: "100"}}).run()
	if got := kinds(with.Trades[AccountA]); len(got) != 2 || got[0] != "09:35 take_profit 500@2200" || !strings.HasPrefix(got[1], "09:35 entry ") {
		t.Fatalf("A trades = %v, want 09:35 take profit then 09:35 entry", got)
	}
	if q1, q2 := entryQty(t, without), entryQty(t, with); q2 != "629" || q1 == q2 {
		t.Errorf("entry qty with same-bar take profit = %s (without %s), want the full 629", q2, q1)
	}
}

// TestOpenSellAndStopFirstBarStopWins 는 첫 체결 봉에서 시가 매도와 손절이 겹치면 손절이 먼저임을 고정함(Manager 해석 — 시가 매도는
// 「매도」 칸). A 평단 1000(손절가 880), 시가 매도 대기. 09:01 봉 시가 900 · 저가 860 → 손절가 880 체결(시가 900 매도 아님).
func TestOpenSellAndStopFirstBarStopWins(t *testing.T) {
	b := newFillBench(t)
	b.stock("X", "950", "900", map[string]Bar{"09:01": {Open: "900", High: "905", Low: "860", Close: "870", Volume: "100"}})
	a := &b.l.Accounts[0]
	a.Positions = []Position{withStopPct(Position{Market: MarketKR, Symbol: "X", Sector: "C27", Qty: "100", AvgPrice: "1000.0000", Invested: "100000", LastBuyPrice: "1000", LastBuyQty: "100", Target: "1200", Tranche: 1}, 12)}
	a.Orders = []Order{{Market: MarketKR, Symbol: "X", Side: SideSell, Kind: OrderOpen, Qty: "100", Reason: "ma20_break", SignalDate: b.days[0]}}
	l, log := b.run()
	if got := kinds(log.Trades[AccountA]); strings.Join(got, ",") != "09:01 stop 100@880" {
		t.Errorf("A trades = %v, want the 09:01 stop at 880 only", got)
	}
	if len(l.Accounts[0].Orders) != 0 {
		t.Errorf("open sell left behind: %+v", l.Accounts[0].Orders)
	}
}

// TestBuyBarNotExitJudged 는 매수가 체결된 봉에서는 그 매수분의 손절·익절을 재지 않고 다음 봉부터 잼을 고정함.
// A 진입 09:35 @1270(진입 ATR 50 → 손절선 1120): 09:35 봉 저가 1000 은 손절을 부르지 않고, 09:36 봉 저가 1100 은 부름.
func TestBuyBarNotExitJudged(t *testing.T) {
	b := newFillBench(t)
	b.stock("P", "1270", "1270", map[string]Bar{
		"09:35": {Open: "1270", High: "1270", Low: "1000", Close: "1270", Volume: "100"},
		"09:36": {Open: "1200", High: "1200", Low: "1100", Close: "1150", Volume: "100"},
	})
	b.l.Accounts[0].Orders = []Order{{Market: MarketKR, Symbol: "P", Sector: "C26", Side: SideBuy, Kind: OrderEntry, Budget: "800000", New: true, Tranche: 1, ATR: "50", High52: "1400", SignalDate: b.days[0]}}
	_, log := b.run()
	if got := kinds(log.Trades[AccountA]); strings.Join(got, ",") != "09:35 entry 629@1270,09:36 stop 629@1120" {
		t.Errorf("A trades = %v, want entry 09:35 then stop at 09:36", got)
	}
}

// TestFillPhaseIgnoresDayBar 는 체결 단계가 D 일 일봉을 쓰지 않음을 고정함(15:45 에는 KR 일봉이 안 닫힘):
// 입력에 D 봉이 있든 없든 체결 단계의 장부와 기록이 바이트 동일.
func TestFillPhaseIgnoresDayBar(t *testing.T) {
	w := krWorld(t, dspec{"1050", "1060", "990", "1050", "1000"})
	d := w.sc.days
	l, _ := w.run(t, 299, 300, false) // P(A)·S(B) 보유, 대기 주문 있음
	in := w.sc.input(d[301], w.candA, w.candB)
	cut := w.sc.input(d[301], w.candA, w.candB)
	cut.Daily = map[string][]DailyBar{}
	for sym, bars := range in.Daily {
		cut.Daily[sym] = bars[:301] // d[301] 이후 봉 없음
	}
	f := w.fills(t, d[301], false)
	l1, log1, err1 := FillPhase(l, in, f)
	l2, log2, err2 := FillPhase(l, cut, f)
	if err1 != nil || err2 != nil {
		t.Fatalf("FillPhase: %v / %v", err1, err2)
	}
	if jsonOf(t, l1) != jsonOf(t, l2) || jsonOf(t, log1) != jsonOf(t, log2) {
		t.Errorf("fill phase depends on the day-D daily bar")
	}
	if len(log1.Trades[AccountA])+len(log1.Trades[AccountB]) == 0 {
		t.Errorf("comparison of empty fills: %+v", log1.Trades)
	}
}

// TestSignalPhaseMakesNoTrades 는 신호 단계가 체결을 하나도 만들지 않음을 고정함(spec 「신호 단계는 체결을 만들어서는 안 된다」):
// 기록에 체결 0, 계좌 현금·보유가 체결 단계 직후와 같음.
func TestSignalPhaseMakesNoTrades(t *testing.T) {
	w := krWorld(t, krAvgDay300) // 체결일 종가가 물타기 조건 → 다음 날 물타기 주문
	d := w.sc.days
	l, _ := w.run(t, 299, 300, false)
	in := w.sc.input(d[301], w.candA, w.candB)
	mid, _, err := FillPhase(l, in, w.fills(t, d[301], false))
	if err != nil {
		t.Fatal(err)
	}
	out, log, err := SignalPhase(mid, in)
	if err != nil {
		t.Fatal(err)
	}
	for id, ts := range log.Trades {
		if len(ts) != 0 {
			t.Errorf("signal phase made %s trades %+v", id, ts)
		}
	}
	for i := range mid.Accounts {
		if jsonOf(t, mid.Accounts[i].Cash) != jsonOf(t, out.Accounts[i].Cash) || jsonOf(t, mid.Accounts[i].Positions) != jsonOf(t, out.Accounts[i].Positions) {
			t.Errorf("signal phase changed account %s cash or positions", mid.Accounts[i].ID)
		}
	}
	if len(log.Signals) == 0 {
		t.Errorf("signal phase evaluated nothing — the no-trade check would be vacuous")
	}
}

// fallingAScenario 는 레인 A 국면 축소 시험의 일봉임: X 는 1159 → 900 으로 떨어져 종가 < 20일선(목표가 익절을 마쳤으면 이평 이탈 전량 매도),
// Y 는 1100 평평.
func fallingAScenario(t *testing.T) (scenario, string) {
	t.Helper()
	x := make([]dspec, 260)
	for i := range x {
		x[i] = flatSpec(fmt.Sprint(1159-i), "1000")
	}
	y := make([]dspec, 260)
	for i := range y {
		y[i] = flatSpec("1100", "1000")
	}
	return laneAScenario(t, MarketKR, map[string][]dspec{"X": x, "Y": y})
}

// TestRegimeReduceAfterReasonSells 는 spec 「국면 악화일의 축소 순서와 기록」임(사람 결정 — 목표 = 새 국면 상한):
// 이평 이탈로 정리할 X 를 먼저 반영하고, 남은 노출이 방어 50% 를 넘을 때만 나머지를 상한까지 줄이며 regime_reduce 한 줄을 남김.
func TestRegimeReduceAfterReasonSells(t *testing.T) {
	sc, d := fallingAScenario(t)
	pos := func(sym, qty string, hit bool) Position {
		return withStopPct(Position{Market: MarketKR, Symbol: sym, Sector: sym, Qty: qty, AvgPrice: "1000.0000", Invested: "0", LastBuyPrice: "1000", LastBuyQty: qty, Tranche: 1, TargetHit: hit}, 12)
	}
	cases := []struct {
		name   string
		cash   string
		x, y   string
		orders []Order
		detail string
	}{
		// 총자산 2,450,000, 노출 1,450,000, 상한 1,225,000 — X 900,000 을 팔면 550,000 이라 추가 축소 0.
		{"reason sells enough", "1000000", "1000", "500", []Order{{Symbol: "X", Qty: "1000", Reason: "ma20_break"}},
			"cap_from=0.90 cap=0.50 exposure=1450000 reason_sells=900000 reduce=0"},
		// 총자산 2,020,000, 노출 1,920,000, 상한 1,010,000 — X 270,000 뒤 1,650,000 → Y 에서 모자란 640,000 만(582주 = 640,200).
		{"reduce only the shortfall", "100000", "300", "1500", []Order{{Symbol: "X", Qty: "300", Reason: "ma20_break"}, {Symbol: "Y", Qty: "582", Reason: "regime_reduce"}},
			"cap_from=0.90 cap=0.50 exposure=1920000 reason_sells=270000 reduce=640200"},
	}
	for _, cs := range cases {
		c := ctxFor(t, sc.input(d, nil, nil))
		c.regime.Regime, c.worsened, c.prevRegime = RegimeDefense, true, RegimeOffense
		a := NewLedger().Accounts[0]
		a.Cash[MarketKR] = cs.cash
		a.Positions = []Position{pos("X", cs.x, true), pos("Y", cs.y, false)}
		log := DayLog{Trades: map[string][]Trade{}}
		if err := a.laneASignals(c, evalLaneA(c), &log); err != nil {
			t.Fatal(err)
		}
		var got []Order
		for _, o := range a.Orders {
			got = append(got, Order{Symbol: o.Symbol, Qty: o.Qty, Reason: o.Reason})
		}
		if jsonOf(t, got) != jsonOf(t, cs.orders) {
			t.Errorf("%s: orders %s, want %s", cs.name, jsonOf(t, got), jsonOf(t, cs.orders))
		}
		e := eventsOf([]DayLog{log}, EventRegimeReduce)
		if len(e) != 1 || e[0].Account != AccountA || e[0].Reason != "offense→defense" || e[0].Detail != cs.detail {
			t.Errorf("%s: regime_reduce events %+v, want one offense→defense %q", cs.name, e, cs.detail)
		}
	}
}

// TestUnjudgedRegimeBlocksNewOnly 는 spec 「데이터 결손으로 판정 불가인 날」임(사람 결정): 200봉 미만 국면은 악화로 세지 않아
// 축소 매도가 없고, 새 포지션 주문은 A·B 모두 만들지 않음(regime_unavailable). 기존 B 보유분의 레그 추가도 서지 않음 —
// 옛 기대(「레그 추가는 방어일 규칙대로 남음」, L 레그 2 주문 1건)를 사람 결정 2026-12-21(리뷰 B1 「추가 매수도 모두 중단」, design D10 144 (사))이 뒤집음.
// 이름의 「NewOnly」 는 옛 규칙 때 것임(변이 기록들이 이 이름을 인용해 그대로 둠).
func TestUnjudgedRegimeBlocksNewOnly(t *testing.T) {
	days := tradingDays(t, "2025-01-01", 300)
	sc := scenario{m: MarketKR, days: days, index: dailyFor(t, MarketKR, days[101:], risingIndex(199)), daily: map[string][]DailyBar{
		"P": dailyFor(t, MarketKR, days, laneAPullback(300)),
		"N": dailyFor(t, MarketKR, days, laneBBase(300)),
		"L": dailyFor(t, MarketKR, days, laneBBase(300)),
	}}
	c, err := newDayCtx(sc.input(days[299], []CandidateA{candA("P")}, []CandidateB{candB("N", "0.9"), candB("L", "0.9")}), RegimeResult{Regime: RegimeOffense})
	if err != nil {
		t.Fatal(err)
	}
	if c.regime.Code != ReasonMA200Unavailable || c.worsened || !c.unjudged {
		t.Fatalf("ctx regime %+v worsened %v unjudged %v", c.regime, c.worsened, c.unjudged)
	}
	a := NewLedger().Accounts[0]
	a.Cash[MarketKR] = "100000" // 노출 > 방어 50% — 악화로 셌다면 축소 매도가 나옴
	a.Positions = []Position{withStopPct(Position{Market: MarketKR, Symbol: "P", Sector: "C27", Qty: "1000", AvgPrice: "1270.0000", Invested: "0", LastBuyPrice: "1270", LastBuyQty: "1000", Tranche: 1}, 12)}
	alog := DayLog{Trades: map[string][]Trade{}}
	if err := a.laneASignals(c, evalLaneA(c), &alog); err != nil {
		t.Fatal(err)
	}
	if len(a.Orders) != 0 || len(eventsOf([]DayLog{alog}, EventRegimeReduce)) != 0 {
		t.Errorf("A orders %+v events %+v, want no reduce on an unjudged day", a.Orders, alog.Events)
	}
	a2 := NewLedger().Accounts[0] // 빈 계좌: 새 포지션이 막혀야 함
	alog2 := DayLog{Trades: map[string][]Trade{}}
	if err := a2.laneASignals(c, evalLaneA(c), &alog2); err != nil {
		t.Fatal(err)
	}
	if len(a2.Orders) != 0 || len(alog2.Events) != 1 || alog2.Events[0].Reason != "regime_unavailable" {
		t.Errorf("A new entry on an unjudged day: orders %+v events %+v", a2.Orders, alog2.Events)
	}
	b := NewLedger().Accounts[1]
	b.Positions = []Position{bPosition("L", "100", "1000.0000")}
	b.Positions[0].LastLegDate = days[290]
	blog := DayLog{Trades: map[string][]Trade{}}
	if err := b.laneBSignals(c, evalLaneB(c), &blog); err != nil {
		t.Fatal(err)
	}
	if len(b.Orders) != 0 {
		t.Errorf("B orders %+v, want none (no new entry and no leg add on an unjudged day)", b.Orders)
	}
	if e := blog.Events; len(e) != 2 || e[0].Symbol != "L" || e[0].Kind != EventLegBlocked || e[0].Reason != "regime_unavailable" ||
		e[1].Symbol != "N" || e[1].Kind != EventNotHeld || e[1].Reason != "regime_unavailable" {
		t.Errorf("B events %+v, want L leg_blocked and N not_held, both regime_unavailable", e)
	}
	if p := b.Positions[0]; p.Legs != 1 || p.LastLegDate != days[290] {
		t.Errorf("B position %+v, want the leg step unspent", p)
	}
}

// TestWorsenedComparedWithLastJudged 는 spec 「판정 불가 다음 날의 악화 비교」임: 공격 → 판정 불가(낡은 봉) → 방어 순서에서
// 방어인 날은 마지막으로 판정된 공격과 비교되어 악화(regime_reduce 한 줄)이고, 판정 불가일은 악화가 아니며 기준을 바꾸지 않음.
func TestWorsenedComparedWithLastJudged(t *testing.T) {
	days := tradingDays(t, "2025-01-01", 260)
	falling := make([]dspec, 260)
	for i := range falling {
		falling[i] = flatSpec(fmt.Sprint(2400-i), "1")
	}
	steps := []struct {
		day   int
		index []DailyBar
		want  string // 그날 regime_reduce 사유("" = 없음)
		judge string // 하루 끝 LastJudged
		cap   string // 하루 끝 Regime(다음 날 체결 상한) — 판정 불가일은 방어
	}{
		{257, dailyFor(t, MarketKR, days[:258], risingIndex(258)), "", RegimeOffense, RegimeOffense},
		{258, dailyFor(t, MarketKR, days[:257], risingIndex(257)), "", RegimeOffense, RegimeDefense}, // 마지막 봉 days[256] — 2거래일 낡음
		{259, dailyFor(t, MarketKR, days, falling), "offense→defense", RegimeDefense, RegimeDefense},
	}
	l := NewLedger()
	for _, st := range steps {
		d := days[st.day]
		in := DayInput{Market: MarketKR, Date: d, TradingDays: days, IndexDaily: st.index, Daily: map[string][]DailyBar{}}
		next, log, err := AdvanceDay(l, in, fillsFor(MarketKR, d, minuteDay(t, MarketKR, d, "2500", nil), map[string][]Bar{}))
		if err != nil {
			t.Fatalf("%s: %v", d, err)
		}
		reason := ""
		for _, e := range eventsOf([]DayLog{log}, EventRegimeReduce) {
			reason = e.Reason
		}
		if pg := next.Progress[MarketKR]; pg.Regime.Regime != st.cap {
			t.Errorf("%s: progress regime %+v, want %s (판정 불가일은 다음 날 체결 상한이 방어)", d, pg.Regime, st.cap)
		}
		if reason != st.want || next.Progress[MarketKR].LastJudged.Regime != st.judge {
			t.Errorf("%s: regime_reduce %q (want %q), last judged %q (want %q), regime %+v", d, reason, st.want, next.Progress[MarketKR].LastJudged.Regime, st.judge, next.Progress[MarketKR].Regime)
		}
		l = next
	}
}

// TestCloseSourcePerMarket 는 종가 출처 표지가 시장별임을 고정함(사람 확정 2026-12-07, design D10-31): KR 은 확정 문구,
// US 는 「종가 출처 미확정」. 국면 결과와 후보 신호가 그 시장의 문구를 실음.
func TestCloseSourcePerMarket(t *testing.T) {
	want := map[Market]string{
		MarketKR: "KR 종목 일봉 = NXT 08:01 시가 ~ 20:00 종가 · KOSPI 지수 일봉 = 정규장(측정 2026-12-07)",
		MarketUS: "종가 출처 미확정",
	}
	for _, m := range []Market{MarketKR, MarketUS} {
		sc, d := laneAScenario(t, m, map[string][]dspec{"P": laneAPullback(260)})
		c := ctxFor(t, sc.input(d, []CandidateA{candA("P")}, nil))
		if c.regime.CloseSource != want[m] {
			t.Errorf("%s regime close source = %q, want %q", m, c.regime.CloseSource, want[m])
		}
		if s := sigOf(t, evalLaneA(c), "P"); s.CloseSource != want[m] {
			t.Errorf("%s lane A signal close source = %q, want %q", m, s.CloseSource, want[m])
		}
	}
	days := tradingDays(t, "2025-01-01", 300)
	sc := scenario{m: MarketKR, days: days, index: dailyFor(t, MarketKR, days, risingIndex(300)), daily: map[string][]DailyBar{"N": dailyFor(t, MarketKR, days, laneBBase(300))}}
	if s := sigOf(t, evalLaneB(ctxFor(t, sc.input(days[299], nil, []CandidateB{candB("N", "0.9")}))), "N"); s.CloseSource != want[MarketKR] {
		t.Errorf("lane B signal close source = %q", s.CloseSource)
	}
}

// TestUnjudgedNextDayAddsUseDefenseCap 는 판정 불가일 다음 날의 추가 매수가 방어 상한(50%)을 따름을 고정함(사람 결정 셋째 4번):
// 체결 단계 상한은 마지막 판정 국면(LastJudged 공격)이 아니라 전날 신호 시점 국면(Progress.Regime — 판정 불가면 방어)임.
// B: S 400주·Z 600주 @1000(노출 1,000,000) · 현금 1,000,000 → 총자산 2,000,000. 방어 상한 1,000,000 은 이미 참, 공격이면 물타기 99,000 이 들어감.
func TestUnjudgedNextDayAddsUseDefenseCap(t *testing.T) {
	for _, cs := range []struct {
		name   string
		regime RegimeResult
		trades int
	}{
		{"after an unjudged day (defense cap)", RegimeResult{Regime: RegimeDefense, Code: ReasonRegimeBarStale}, 0},
		{"after an offense day (control)", RegimeResult{Regime: RegimeOffense}, 1},
	} {
		b := newFillBench(t)
		b.l.Progress[MarketKR] = MarketProgress{Date: b.days[0], Stage: StageDone, Regime: cs.regime, LastJudged: RegimeResult{Regime: RegimeOffense}}
		b.stock("S", "1000", "1000", map[string]Bar{"10:00": {Open: "1000", High: "1000", Low: "985", Close: "990", Volume: "100"}})
		b.stock("Z", "1000", "1000", nil)
		acc := &b.l.Accounts[1]
		acc.Cash[MarketKR] = "1000000"
		z := bPosition("Z", "600", "1000.0000")
		z.Sector = "C27"
		acc.Positions = []Position{bPosition("S", "400", "1000.0000"), z}
		acc.Orders = []Order{{Market: MarketKR, Symbol: "S", Sector: "C26", Side: SideBuy, Kind: OrderLimit, Qty: "100", Limit: "990", AveragingTranche: 1, SignalDate: b.days[0]}}
		_, log := b.run()
		if got := len(log.Trades[AccountB]); got != cs.trades {
			t.Errorf("%s: B trades %v, want %d", cs.name, kinds(log.Trades[AccountB]), cs.trades)
		}
		if cs.trades == 0 {
			if e := eventsOf([]DayLog{log}, EventHeld); len(e) != 1 || e[0].Reason != "averaging_regime_cap" {
				t.Errorf("%s: held events %+v, want averaging_regime_cap", cs.name, e)
			}
		}
	}
}

// TestFillMarksUseDayBeforeEvenWithValidDayBar 는 체결 단계 평가 가격이 D−1 종가임을 고정함: 정상인 D 봉(종가가 크게 다름)이
// 입력에 있어도 매수 수량·기록이 D 봉 없는 입력과 바이트 동일(15:45 에는 KR 일봉이 안 닫힘 — 룩어헤드 금지).
// X 의 D 종가 1000 을 썼다면 총자산이 1,700,000 으로 줄어 현금 바닥 여유가 바뀌고 P 수량이 달라짐.
func TestFillMarksUseDayBeforeEvenWithValidDayBar(t *testing.T) {
	plain := laterSellBench(t, nil)
	withD := laterSellBench(t, nil)
	withD.daily["X"] = dailyFor(t, MarketKR, withD.days, []dspec{flatSpec("2000", "1000"), flatSpec("1000", "1000")})
	l1, log1 := plain.run()
	l2, log2 := withD.run()
	if jsonOf(t, l1) != jsonOf(t, l2) || jsonOf(t, log1) != jsonOf(t, log2) {
		t.Errorf("fill phase differs with a valid day-D bar:\n%s\n%s", jsonOf(t, log1), jsonOf(t, log2))
	}
	if e := eventsOf([]DayLog{log1}, EventBuyReduced); len(e) != 1 || e[0].Reason != "cash_floor" {
		t.Errorf("buy_reduced %+v — the mark must bind the buy or the comparison is vacuous", e)
	}
}

// TestSameLabelBuysInSymbolOrder 는 ③ 매수 칸 안의 종목 코드 오름차순을 고정함: 같은 09:35 에 P·Q 두 진입이 현금 바닥 여유를 다투면
// 주문이 Q, P 순으로 저장돼 있어도 P 가 먼저 사고 Q 는 남은 여유가 없어 qty_zero:cash_floor.
func TestSameLabelBuysInSymbolOrder(t *testing.T) {
	b := laterSellBench(t, nil)
	b.stock("Q", "1270", "1270", nil)
	a := &b.l.Accounts[0]
	q := a.Orders[0]
	q.Symbol, q.Sector = "Q", "C28"
	a.Orders = []Order{q, a.Orders[0]}
	_, log := b.run()
	if ts := log.Trades[AccountA]; len(ts) != 1 || ts[0].Symbol != "P" || ts[0].Kind != TradeEntry {
		t.Errorf("A trades %+v, want only the P entry", ts)
	}
	if e := eventsOf([]DayLog{log}, EventHeld); len(e) != 1 || e[0].Symbol != "Q" || e[0].Reason != "qty_zero:cash_floor" {
		t.Errorf("held events %+v, want Q qty_zero:cash_floor", e)
	}
}

// TestNewEntryClearsOldStopRecord 는 신규 진입이 그 종목의 옛 손절 기록(재진입 대기)을 지움을 고정함 — 안 지우면 나중의
// 손절 아닌 청산 뒤에도 옛 기록이 재진입 규칙을 걸음.
func TestNewEntryClearsOldStopRecord(t *testing.T) {
	b := newFillBench(t)
	b.stock("P", "1270", "1270", nil)
	a := &b.l.Accounts[0]
	a.Stops = []StopRecord{{Market: MarketKR, Symbol: "P", Date: "2025-12-01"}}
	a.Orders = []Order{{Market: MarketKR, Symbol: "P", Sector: "C26", Side: SideBuy, Kind: OrderEntry, Budget: "800000", New: true, Tranche: 1, ATR: "50", High52: "1400", SignalDate: b.days[0]}}
	l, log := b.run()
	if got := kinds(log.Trades[AccountA]); len(got) != 1 {
		t.Fatalf("A trades %v, want the entry", got)
	}
	if st := l.Accounts[0].Stops; len(st) != 0 {
		t.Errorf("stop records %+v, want none after the new entry", st)
	}
}

// TestSameLabelStopsInSymbolOrder 는 ① 손절 칸 안의 종목 코드 오름차순을 고정함(기록 순서).
func TestSameLabelStopsInSymbolOrder(t *testing.T) {
	b := newFillBench(t)
	crash := map[string]Bar{"10:00": {Open: "900", High: "900", Low: "800", Close: "820", Volume: "100"}}
	b.stock("X", "1000", "1000", crash)
	b.stock("Y", "1000", "1000", crash)
	b.l.Accounts[1].Positions = []Position{bPosition("Y", "100", "1000.0000"), bPosition("X", "100", "1000.0000")}
	_, log := b.run()
	var got []string
	for _, tr := range log.Trades[AccountB] {
		got = append(got, tr.Label+" "+tr.Kind+" "+tr.Symbol)
	}
	if strings.Join(got, ",") != "10:00 stop X,10:00 stop Y" {
		t.Errorf("B trades %v, want X then Y at 10:00", got)
	}
}

// TestRegimeReduceEventUSCap 는 regime_reduce 의 cap 이 레인 A 상한(laneACap)임을 고정함: US 공격 → 중립(5b 아님)은 50%
// (RegimeCap 이면 70%).
func TestRegimeReduceEventUSCap(t *testing.T) {
	sc, d := laneAScenario(t, MarketUS, map[string][]dspec{"Y": laneAPullback(260)})
	c := ctxFor(t, sc.input(d, nil, nil))
	c.regime.Regime, c.regime.Code, c.worsened, c.prevRegime = RegimeNeutral, "", true, RegimeOffense
	a := NewLedger().Accounts[0]
	log := DayLog{Trades: map[string][]Trade{}}
	if err := a.laneASignals(c, evalLaneA(c), &log); err != nil {
		t.Fatal(err)
	}
	e := eventsOf([]DayLog{log}, EventRegimeReduce)
	if len(e) != 1 || e[0].Reason != "offense→neutral" || !strings.HasPrefix(e[0].Detail, "cap_from=0.90 cap=0.50 ") {
		t.Errorf("regime_reduce events %+v, want offense→neutral cap_from=0.90 cap=0.50", e)
	}
}

// missingDailyWorld 는 국면이 공격 → 방어로 악화되는 날(days[259], 지수 하락)의 신호 단계 입력임. A 가 P 를 보유(노출 > 방어 50%).
// pDaily 가 nil 이면 P 일봉이 통째로 빠짐.
func missingDailyWorld(t *testing.T, pDaily []DailyBar, cands []CandidateA) (Ledger, DayInput) {
	t.Helper()
	days := tradingDays(t, "2025-01-01", 260)
	falling := make([]dspec, 260)
	for i := range falling {
		falling[i] = flatSpec(fmt.Sprint(2400-i), "1")
	}
	l := NewLedger()
	l.Progress[MarketKR] = MarketProgress{Date: days[259], Stage: StageFills, Regime: RegimeResult{Regime: RegimeOffense}, LastJudged: RegimeResult{Regime: RegimeOffense}}
	a := &l.Accounts[0]
	a.Cash[MarketKR] = "100000"
	a.Positions = []Position{withStopPct(Position{Market: MarketKR, Symbol: "P", Sector: "C26", Qty: "1000", AvgPrice: "1000.0000", Invested: "0", LastBuyPrice: "1000", LastBuyQty: "1000", Tranche: 1}, 12)}
	daily := map[string][]DailyBar{}
	if pDaily != nil {
		daily["P"] = pDaily
	}
	return l, DayInput{Market: MarketKR, Date: days[259], TradingDays: days, IndexDaily: dailyFor(t, MarketKR, days, falling), Daily: daily, CandidatesA: cands}
}

// TestSignalPhaseMissingHeldDailyIsHardError 는 「보유·대기 종목의 일봉 결함은 하드 오류」의 빈칸(일봉 없음)을 고정함(Manager 지시 2026-12-07, 리뷰 E1·E2):
// 악화일에 보유 종목 일봉이 통째로 빠지면 신호 단계가 오류이고 원장을 돌려주지 않음(LastJudged 전진 없음) — 같은 입력에 일봉을 채워
// 다시 돌리면 regime_reduce 가 나옴(축소가 조용히 사라지지 않음). 마지막 봉이 며칠 전인 보유 종목(매매정지 모양)은 오류가 아니고 그 종가로 평가됨.
func TestSignalPhaseMissingHeldDailyIsHardError(t *testing.T) {
	l, in := missingDailyWorld(t, nil, nil)
	out, _, err := SignalPhase(l, in)
	if err == nil || !strings.Contains(err.Error(), "signal phase") || !strings.Contains(err.Error(), "daily P") {
		t.Fatalf("missing held daily: err %v, want a signal-phase error naming P", err)
	}
	if len(out.Accounts) != 0 || out.Progress[MarketKR].LastJudged.Regime != "" {
		t.Errorf("ledger returned on error: %+v", out.Progress)
	}
	// 사용자 4번 「미확정 상태에서는 신규 주문 금지」: 미확정 날의 반환 원장에는 주문이 0이고, 그 원장으로는 다음 날 체결 단계를 돌릴 수 없음(매수 체결 0).
	orders := 0
	for _, a := range out.Accounts {
		orders += len(a.Orders)
	}
	if orders != 0 {
		t.Errorf("unconfirmed day produced %d orders", orders)
	}
	next := in
	next.Date = in.TradingDays[len(in.TradingDays)-1]
	if _, _, err := FillPhase(out, next, fillsFor(MarketKR, next.Date, nil, map[string][]Bar{})); err == nil {
		t.Errorf("fill phase ran on the ledger of an unconfirmed day")
	}
	for _, cs := range []struct {
		name string
		bars []DailyBar
	}{
		{"daily filled", dailyFor(t, MarketKR, in.TradingDays, flatSpecs("1000", 260))},
		{"halted: last bar days ago", dailyFor(t, MarketKR, in.TradingDays[:255], flatSpecs("1000", 255))},
	} {
		l, in := missingDailyWorld(t, cs.bars, nil)
		_, log, err := SignalPhase(l, in)
		if err != nil {
			t.Fatalf("%s: %v", cs.name, err)
		}
		var e []Event // V4: 악화일 regime_reduce 는 계좌마다 한 줄(빈 B · B-noavg 도) — P 를 가진 A 의 줄만 봄
		for _, x := range eventsOf([]DayLog{log}, EventRegimeReduce) {
			if x.Account == AccountA {
				e = append(e, x)
			}
		}
		if len(e) != 1 || e[0].Reason != "offense→defense" || !strings.Contains(e[0].Detail, "exposure=1000000 ") {
			t.Errorf("%s: regime_reduce %+v, want offense→defense with P marked at its last close 1000", cs.name, e)
		}
	}
}

// TestSignalPhaseMissingCandidateDailyIsNotAnError 는 거절하지 말아야 할 정상 입력을 고정함: 보유도 대기도 아닌 후보 종목의 일봉 없음은
// 그 종목만 판정 불가(daily_missing)이고 단계는 계속 감.
func TestSignalPhaseMissingCandidateDailyIsNotAnError(t *testing.T) {
	l, in := missingDailyWorld(t, dailyFor(t, MarketKR, tradingDays(t, "2025-01-01", 260), flatSpecs("1000", 260)), []CandidateA{candA("Q")})
	_, log, err := SignalPhase(l, in)
	if err != nil {
		t.Fatalf("candidate without daily stopped the phase: %v", err)
	}
	if s := sigOf(t, log.Signals, "Q"); s.Pass || s.Reason != "daily_missing" {
		t.Errorf("Q signal %+v, want daily_missing", s)
	}
}

// TestFillPhaseMissingDailyIsHardError 는 체결 단계에서 보유 종목 · 대기 매수 종목의 평가 가격(D 미만 일봉)이 없으면 오류임을 고정함.
// D 봉 하나뿐인 종목도 D 미만 봉이 0개라 같음. 마지막 봉이 며칠 전인 보유 종목은 오류가 아니고 그 종가로 평가됨(D−1 봉과 바이트 동일).
func TestFillPhaseMissingDailyIsHardError(t *testing.T) {
	held := func() *fillBench {
		b := newFillBench(t)
		b.stock("S", "1000", "1000", nil)
		b.l.Accounts[1].Positions = []Position{bPosition("S", "100", "1000.0000")}
		return b
	}
	pending := func() *fillBench {
		b := newFillBench(t)
		b.stock("P", "1270", "1270", nil)
		b.l.Accounts[0].Orders = []Order{{Market: MarketKR, Symbol: "P", Sector: "C26", Side: SideBuy, Kind: OrderEntry, Budget: "800000", New: true, Tranche: 1, ATR: "50", High52: "1400", SignalDate: b.days[0]}}
		return b
	}
	for _, cs := range []struct {
		name string
		b    *fillBench
		sym  string
		dBar bool // D 봉 하나만 남김
	}{
		{"held symbol without daily", held(), "S", false},
		{"pending buy symbol without daily", pending(), "P", false},
		{"held symbol with only the day-D bar", held(), "S", true},
	} {
		if cs.dBar {
			cs.b.daily[cs.sym] = dailyFor(t, MarketKR, cs.b.days[1:], []dspec{flatSpec("1000", "1000")})
		} else {
			delete(cs.b.daily, cs.sym)
		}
		out, _, err := cs.b.runErr()
		if err == nil || !strings.Contains(err.Error(), "fill phase") || !strings.Contains(err.Error(), "daily "+cs.sym) {
			t.Errorf("%s: err %v, want a fill-phase error naming %s", cs.name, err, cs.sym)
		}
		if len(out.Accounts) != 0 {
			t.Errorf("%s: ledger returned on error", cs.name)
		}
	}
	// 매매정지 모양: X 의 마지막 봉이 D−1 보다 여러 날 앞(종가 2000)이어도 D−1 종가 2000 일 때와 바이트 동일.
	plain := laterSellBench(t, nil)
	halted := laterSellBench(t, nil)
	halted.daily["X"] = dailyFor(t, MarketKR, []string{"2026-01-20"}, []dspec{flatSpec("2000", "1000")})
	l1, log1 := plain.run()
	l2, log2 := halted.run()
	if jsonOf(t, l1) != jsonOf(t, l2) || jsonOf(t, log1) != jsonOf(t, log2) {
		t.Errorf("halted holding marked differently:\n%s\n%s", jsonOf(t, log1), jsonOf(t, log2))
	}
}

// TestMissingDailyNotFirstSymbolIsHardError 는 일봉 없는 종목이 계좌의 첫 종목이 아닐 때(사전순 뒤 · 둘째 계좌에만 · 대기 주문이 보유 뒤)도
// 체결 · 신호 단계가 오류이고 원장을 돌려주지 않음을 고정함(Manager 사본 변이 f7 · f8 — 「첫 종목만 검사」가 살아남았음).
func TestMissingDailyNotFirstSymbolIsHardError(t *testing.T) {
	full := func(t *testing.T) []DailyBar {
		return dailyFor(t, MarketKR, tradingDays(t, "2025-01-01", 260), flatSpecs("1000", 260))
	}
	for _, cs := range []struct {
		name string
		set  func(l *Ledger)
		sym  string
	}{
		{"later symbol in the same account", func(l *Ledger) {
			l.Accounts[0].Positions = append(l.Accounts[0].Positions, withStopPct(Position{Market: MarketKR, Symbol: "Z", Sector: "C26", Qty: "10", AvgPrice: "1000.0000", Invested: "0", LastBuyPrice: "1000", LastBuyQty: "10", Tranche: 1}, 12))
		}, "Z"},
		{"only in the second account", func(l *Ledger) { l.Accounts[1].Positions = []Position{bPosition("Q", "100", "1000.0000")} }, "Q"},
	} {
		l, in := missingDailyWorld(t, full(t), nil)
		cs.set(&l)
		out, _, err := SignalPhase(l, in)
		if err == nil || !strings.Contains(err.Error(), "signal phase") || !strings.Contains(err.Error(), "daily "+cs.sym) {
			t.Errorf("signal %s: err %v, want a signal-phase error naming %s", cs.name, err, cs.sym)
		}
		if len(out.Accounts) != 0 || out.Progress[MarketKR].LastJudged.Regime != "" {
			t.Errorf("signal %s: ledger returned on error", cs.name)
		}
	}
	for _, cs := range []struct {
		name string
		set  func(b *fillBench)
		sym  string
	}{
		{"later held symbol in the same account", func(b *fillBench) {
			b.stock("S", "1000", "1000", nil)
			b.stock("T", "1000", "1000", nil)
			b.l.Accounts[1].Positions = []Position{bPosition("S", "100", "1000.0000"), bPosition("T", "100", "1000.0000")}
		}, "T"},
		{"only in the second account", func(b *fillBench) {
			b.stock("S", "1000", "1000", nil)
			b.stock("T", "1000", "1000", nil)
			b.l.Accounts[0].Positions = []Position{bPosition("S", "100", "1000.0000")}
			b.l.Accounts[1].Positions = []Position{bPosition("T", "100", "1000.0000")}
		}, "T"},
		{"pending buy after a held symbol", func(b *fillBench) {
			b.stock("S", "1000", "1000", nil)
			b.stock("P", "1270", "1270", nil)
			b.l.Accounts[0].Positions = []Position{bPosition("S", "100", "1000.0000")}
			b.l.Accounts[0].Orders = []Order{{Market: MarketKR, Symbol: "P", Sector: "C26", Side: SideBuy, Kind: OrderEntry, Budget: "800000", New: true, Tranche: 1, ATR: "50", High52: "1400", SignalDate: b.days[0]}}
		}, "P"},
	} {
		b := newFillBench(t)
		cs.set(b)
		delete(b.daily, cs.sym)
		out, _, err := b.runErr()
		if err == nil || !strings.Contains(err.Error(), "fill phase") || !strings.Contains(err.Error(), "daily "+cs.sym) {
			t.Errorf("fill %s: err %v, want a fill-phase error naming %s", cs.name, err, cs.sym)
		}
		if len(out.Accounts) != 0 {
			t.Errorf("fill %s: ledger returned on error", cs.name)
		}
	}
}

// TestLaneSignalsEquityUnavailableIsAnError 는 사용자 넷째 답 4번 「미확정 상태에서는 신규 주문 금지」의 둘째 못임: 보유 종목의 평가 가격이 없는
// dayCtx 로 레인 함수를 직접 부르면 오류이고 매수 주문이 하나도 늘지 않음(SignalPhase 가드가 사라져도 이 줄이 막음 — Manager 사본 변이 f5 · f6).
func TestLaneSignalsEquityUnavailableIsAnError(t *testing.T) {
	ghost := withStopPct(Position{Market: MarketKR, Symbol: "Z", Sector: "C26", Qty: "10", AvgPrice: "1000.0000", Invested: "0", LastBuyPrice: "1000", LastBuyQty: "10", Tranche: 1, Legs: 1, LastLegPrice: "1000", LastLegDate: "2026-01-20"}, 12)
	buys := func(a *Account) int {
		n := 0
		for _, o := range a.Orders {
			if o.Side == SideBuy {
				n++
			}
		}
		return n
	}
	for _, id := range []string{AccountA, AccountB} {
		b, c := laneBHolding(t, AccountB, "940", "2025-02-21", candB("S", "0.9"), nil)
		a := b
		if id == AccountA {
			l := NewLedger()
			a = &l.Accounts[0]
			a.Cash[MarketKR] = "2700000"
		}
		a.Positions = append(a.Positions, ghost)
		before := buys(a)
		log := DayLog{Trades: map[string][]Trade{}}
		var err error
		if id == AccountA {
			err = a.laneASignals(c, evalLaneA(c), &log)
		} else {
			err = a.laneBSignals(c, evalLaneB(c), &log)
		}
		if err == nil || !strings.Contains(err.Error(), "equity unavailable") {
			t.Errorf("%s: err %v, want equity unavailable", id, err)
		}
		if n := buys(a); n != before {
			t.Errorf("%s: buy orders %d → %d on an unconfirmed day", id, before, n)
		}
	}
}

func flatSpecs(price string, n int) []dspec {
	out := make([]dspec, n)
	for i := range out {
		out[i] = flatSpec(price, "1000")
	}
	return out
}
