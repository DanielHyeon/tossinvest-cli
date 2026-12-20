package main

import (
	"fmt"
	"math/big"
	"slices"
	"strings"
	"testing"
)

// account_v2_test.go 는 V2 로트(사람 결정 D10 78 · 79 · 81 — 손절 · A 목표 · B 분할 매도를 진입 ATR 로)의 시험임. 입력은 전부 코드로 만듦.

// withEntry 는 시험 포지션에 진입 기록을 채움: 진입가 = 평단, 진입 ATR = atr, 손절선 = 생산 stopLine(진입가 − 3 × 진입 ATR).
// 손으로 쓴 손절가가 아니라 새 규칙이 낸 값으로 둬 옛 「평단 × 비율」 기대가 우연히 맞는 일을 막음.
func withEntry(p Position, atr string) Position {
	m := p.Market
	if m == "" {
		m = MarketKR
	}
	e := mustRat(p.AvgPrice)
	s, ok := stopLine(m, e, mustATR(atr))
	if !ok {
		panic("withEntry: stop line not positive")
	}
	p.EntryPrice, p.EntryATR, p.StopPrice = fmtPrice(m, e), atr, fmtPrice(m, s)
	return p
}

// withStopPct 는 V2 이전 시험 픽스처용임: 진입 ATR 을 평단 × pct ÷ 300 으로 골라 손절선(진입가 − 3 × ATR)이 옛 −pct% 손절선과 같게 둠.
// 레인 A 는 12, 레인 B 는 15 — 손절을 재는 기존 시험의 기대값을 바꾸지 않으려는 목적임.
func withStopPct(p Position, pct int64) Position {
	atr := new(big.Rat).Mul(mustRat(p.AvgPrice), big.NewRat(pct, 300))
	return withEntry(p, atr.RatString())
}

// humanPos 는 사람 시험값 포지션임(D10 78 §4): 첫 진입 4주 @155,036 + 물타기 1차 1주 @142,896(평단 152,608), 진입 ATR entryATR.
func humanPos(entryATR string) Position {
	p := Position{Market: MarketKR, Symbol: "S", Sector: "C26", Qty: "5", AvgPrice: "152608.0000", Invested: "763040", EntryDate: "2026-01-02",
		Legs: 1, LastLegPrice: "155036", LastLegDate: "2026-01-02", LastBuyPrice: "142896", LastBuyQty: "1", Tranches: 1}
	s, _ := stopLine(MarketKR, ratio("155036"), mustATR(entryATR))
	p.EntryPrice, p.EntryATR, p.StopPrice = "155036", entryATR, fmtPrice(MarketKR, s)
	return p
}

// humanDay 는 계좌 B 가 pos 를 든 채 D 를 맞는 입력임: 일봉 30개 모두 TR = tr(저가 140,000 · 고가 140,000 + tr · 종가 145,000 → ATR14 = tr),
// D 일봉 종가만 closeD(D 의 TR 도 tr). D 분봉은 140,000 으로 채우고 bars 를 덮음.
// 거래일 · 지수는 D 까지 230일(국면이 판정되는 날 — 200봉 미만이면 판정 불가라 물타기 주문이 안 섬, 리뷰 B1 · design D10 144 (사)). 종목 봉은 마지막 30일.
func humanDay(t *testing.T, pos Position, tr int, closeD string, bars map[string]Bar) (Ledger, DayInput, MinuteFills) {
	t.Helper()
	days := tradingDays(t, "2026-01-01", 30)
	d := days[len(days)-1]
	all := daysEnding(t, d, 230)
	if !slices.Equal(all[200:], days) {
		t.Fatalf("fixture: the last 30 of the 230-day calendar are not the stock days")
	}
	specs := make([]dspec, len(days))
	for i := range specs {
		specs[i] = dspec{"145000", fmt.Sprint(140000 + tr), "140000", "145000", "1000"}
	}
	specs[len(specs)-1].c = closeD
	l := NewLedger()
	off := RegimeResult{Regime: RegimeOffense}
	l.Progress[MarketKR] = MarketProgress{Date: days[len(days)-2], Stage: StageDone, Regime: off, LastJudged: off}
	l.Accounts[1].Positions = []Position{pos}
	in := DayInput{Market: MarketKR, Date: d, TradingDays: all, IndexDaily: dailyFor(t, MarketKR, all, risingIndex(len(all))),
		Daily: map[string][]DailyBar{"S": dailyFor(t, MarketKR, days, specs)}, CandidatesB: []CandidateB{candB("S", "0.9")}}
	fills := fillsFor(MarketKR, d, minuteDay(t, MarketKR, d, "2500", nil), map[string][]Bar{"S": minuteDay(t, MarketKR, d, "140000", bars)})
	return l, in, fills
}

func averagingOrders(a Account) []Order {
	var out []Order
	for _, o := range a.Orders {
		if o.AveragingTranche > 0 {
			out = append(out, o)
		}
	}
	return out
}

// TestV2HumanStopFour 는 사람이 준 시험 넷을 고정함(D10 78 §4 「이걸 시험으로 고정하라」): 진입 155,036 · 진입 ATR 8,093 → 손절선 130,757,
// 물타기 1차 발동가 142,896.
func TestV2HumanStopFour(t *testing.T) {
	if p := humanPos("8093"); p.StopPrice != "130757" {
		t.Fatalf("stop line = %s, want 130757 (155,036 − 3 × 8,093 = 130,757)", p.StopPrice)
	}
	if p := humanPos("6474"); p.StopPrice != "135614" {
		t.Fatalf("stop line = %s, want 135614 (155,036 − 3 × 6,474)", p.StopPrice)
	}
	// ① ATR 일정(8,093): 3차 발동가 = 142,896 − 1.5 × 8,093 = 130,756.5 → 130,756. 신호 단계까지 들고 있었다면 3차가 나는 자리지만,
	// 그날 분봉이 130,756 에 닿는 순간 손절선 130,757 이 먼저 서서 전량 매도 — 신호 단계에는 포지션이 없어 물타기 주문도 없음.
	t.Run("1 constant ATR sells at the third tranche price", func(t *testing.T) {
		l, in, fills := humanDay(t, humanPos("8093"), 8093, "130756", map[string]Bar{"10:00": {Open: "131000", High: "131000", Low: "130756", Close: "130756", Volume: "100"}})
		held := l.Accounts[1]
		c := ctxFor(t, in)
		if err := held.laneBSignals(c, evalLaneB(c), &DayLog{Trades: map[string][]Trade{}}); err != nil {
			t.Fatal(err)
		}
		if ao := averagingOrders(held); len(ao) != 1 || ao[0].AveragingTranche != 2 {
			t.Fatalf("control: a position still held at the close would get the third tranche, got %+v", ao)
		}
		next, log, err := AdvanceDay(l, in, fills)
		if err != nil {
			t.Fatal(err)
		}
		if got := kinds(log.Trades[AccountB]); strings.Join(got, ",") != "10:00 stop 5@130757" {
			t.Errorf("trades = %v, want the stop at 130757 for all 5 shares", got)
		}
		if len(next.Accounts[1].Positions) != 0 || len(averagingOrders(next.Accounts[1])) != 0 {
			t.Errorf("after the stop: positions %+v averaging orders %+v, want none", next.Accounts[1].Positions, averagingOrders(next.Accounts[1]))
		}
	})
	// ② 당일 ATR 6,474(20% 축소): 3차 발동가 = 142,896 − 9,711 = 133,185 ≥ 종가 133,100 → 3차 발동. 저가 133,100 은 손절선 130,757 위 — 손절 아님.
	t.Run("2 ATR 6474 triggers the third tranche", func(t *testing.T) {
		l, in, fills := humanDay(t, humanPos("8093"), 6474, "133100", map[string]Bar{"10:00": {Open: "134000", High: "134000", Low: "133100", Close: "133100", Volume: "100"}})
		next, log, err := AdvanceDay(l, in, fills)
		if err != nil {
			t.Fatal(err)
		}
		if len(log.Trades[AccountB]) != 0 {
			t.Errorf("trades = %v, want no stop (low 133100 above 130757)", kinds(log.Trades[AccountB]))
		}
		if ao := averagingOrders(next.Accounts[1]); len(ao) != 1 || ao[0].AveragingTranche != 2 || ao[0].Qty != "1" {
			t.Errorf("averaging orders = %+v, want tranche 2 qty 1", ao)
		}
		if p := next.Accounts[1].Positions[0]; p.StopPrice != "130757" || p.EntryATR != "8093" {
			t.Errorf("stop %s entry ATR %s after a day with ATR 6474, want 130757 / 8093", p.StopPrice, p.EntryATR)
		}
	})
	// ③ 당일 ATR 이 6,474 로 줄어도 손절선은 진입 ATR 8,093 의 130,757 그대로 — 저가 130,760 은 매도 아님.
	t.Run("3 stop line ignores the later ATR", func(t *testing.T) {
		l, in, fills := humanDay(t, humanPos("8093"), 6474, "131000", map[string]Bar{"10:00": {Open: "136000", High: "136000", Low: "130760", Close: "131000", Volume: "100"}})
		_, log, err := FillPhase(l, in, fills)
		if err != nil {
			t.Fatal(err)
		}
		if len(log.Trades[AccountB]) != 0 {
			t.Errorf("trades = %v, want none (130760 above the fixed stop 130757)", kinds(log.Trades[AccountB]))
		}
	})
	// ④ 같은 저가 130,760 이라도 진입 ATR 이 6,474 였으면 손절선 135,614 — 시가 136,000 > 손절선이라 135,614 에 매도.
	t.Run("4 entry ATR 6474 sells at 135614", func(t *testing.T) {
		l, in, fills := humanDay(t, humanPos("6474"), 6474, "131000", map[string]Bar{"10:00": {Open: "136000", High: "136000", Low: "130760", Close: "131000", Volume: "100"}})
		_, log, err := FillPhase(l, in, fills)
		if err != nil {
			t.Fatal(err)
		}
		if got := kinds(log.Trades[AccountB]); strings.Join(got, ",") != "10:00 stop 5@135614" {
			t.Errorf("trades = %v, want the stop at 135614", got)
		}
		if tr := log.Trades[AccountB]; len(tr) == 1 && tr[0].Level != "135614" {
			t.Errorf("stop level = %q, want 135614", tr[0].Level)
		}
	})
}

// openWith 는 빈 계좌 id 가 진입 주문(진입 ATR atr, 52주 고가 h52)을 fill 에 체결해 연 포지션과 체결 기록임.
func openWith(t *testing.T, id string, m Market, fill, atr, h52 string) (Position, Trade) {
	t.Helper()
	a := NewLedger().Accounts[map[string]int{AccountA: 0, AccountB: 1, AccountBNoAvg: 2}[id]]
	o := Order{Market: m, Symbol: "S", Sector: "C26", Side: SideBuy, Kind: OrderEntry, Budget: "1", New: true, Tranche: 1, High52: h52, ATR: atr}
	if id != AccountA {
		o.Kind, o.Limit, o.Tranche, o.Leg = OrderLimit, fill, 0, 1
	}
	tr, err := a.buyFill(o, "2026-12-04", fill, "09:35", qtyUnit[m], ratio("0"))
	if err != nil {
		t.Fatalf("buyFill(%s, %s): %v", fill, atr, err)
	}
	return a.Positions[0], tr
}

// TestV2ReplyVectors 는 회신 시험값(D10 81 ① — 종목명 없이 숫자만, 계산 벡터)과 v6 경계를 고정함: 손절선 = 진입가 − 3 × 진입 ATR,
// A 목표가 = min(52주 고가, 진입가 + 2 × 진입 ATR), 52주 고가 ≤ 진입가면 2 ATR 쪽 + 표시, 맞춤은 가격 단위 half-even.
// ATR 은 분수 그대로 넣음(7,785.714… = 54,500/7) — 반올림한 7,785.71 · 7,942.86 으로 넣어도 이 벡터들의 결과는 같음(아래 control).
func TestV2ReplyVectors(t *testing.T) {
	cases := []struct {
		name                       string
		id                         string
		m                          Market
		fill, atr, h52             string
		stop, target, targetReason string
	}{
		{"KR A nearer 2 ATR", AccountA, MarketKR, "221000", "54500/7", "239048", "197643", "236571", ""},
		{"KR B stop", AccountB, MarketKR, "155036", "111200/14", "", "131207", "", ""},
		{"US A nearer 52w high", AccountA, MarketUS, "437.20", "8.61", "442.10", "411.37", "442.10", ""},
		{"52w high below entry", AccountA, MarketKR, "100", "5", "90", "85", "110", TradeReasonHigh52BelowEntry},
		{"52w high equal to entry", AccountA, MarketKR, "100", "5", "100", "85", "110", TradeReasonHigh52BelowEntry},
		{"52w high far above", AccountA, MarketKR, "100", "5", "200", "85", "110", ""},
		{"52w high just above entry", AccountA, MarketKR, "100", "5", "101", "85", "101", ""},
		// half-even 맞춤: 1000 + 2 × 0.25 = 1000.5 → 1000(짝수), 1001 + 0.5 = 1001.5 → 1002. 손절 1000 − 0.75 = 999.25 → 999.
		{"target half to even down", AccountA, MarketKR, "1000", "1/4", "", "999", "1000", ""},
		{"target half to even up", AccountA, MarketKR, "1001", "1/4", "", "1000", "1002", ""},
		// US 센트: 10.00 + 2 × 0.0025 = 10.005 → 10.00(짝수 센트), 손절 10.00 − 0.0075 = 9.9925 → 9.99.
		{"US cent half to even", AccountA, MarketUS, "10.00", "1/400", "", "9.99", "10.00", ""},
	}
	for _, c := range cases {
		p, tr := openWith(t, c.id, c.m, c.fill, c.atr, c.h52)
		if p.StopPrice != c.stop || p.Target != c.target || tr.Reason != c.targetReason || p.EntryPrice != c.fill {
			t.Errorf("%s: stop %s target %s reason %q entry %s, want %s %s %q %s", c.name, p.StopPrice, p.Target, tr.Reason, p.EntryPrice, c.stop, c.target, c.targetReason, c.fill)
		}
		if want := ratio(c.atr).RatString(); p.EntryATR != want {
			t.Errorf("%s: entry ATR %s, want %s (exact)", c.name, p.EntryATR, want)
		}
	}
	// control: 회신 표의 반올림 ATR 로도 같은 손절 · 목표(보고용 — 값이 갈리면 여기서 드러남).
	if p, _ := openWith(t, AccountA, MarketKR, "221000", "7785.71", "239048"); p.StopPrice != "197643" || p.Target != "236571" {
		t.Errorf("rounded ATR 7785.71: stop %s target %s", p.StopPrice, p.Target)
	}
	// B 분할 매도 단계 = 현재 평단 + k × 진입 ATR(회신 표 1 · 2 · 3 · 6 · 7 단계 — 4 · 5 단계는 사람 표와 맞춤이 갈려 답 대기, 단언하지 않음).
	for _, atr := range []string{"111200/14", "7942.86"} {
		p := withEntry(Position{Market: MarketKR, Qty: "70", AvgPrice: "155036.0000"}, atr)
		a := accountWith(AccountB, p)
		ts, err := a.exitOverBars(MarketKR, "S", mkBars(t, MarketKR, "2026-12-04", [][6]string{{"09:10", "155036", "210636", "155036", "200000", "5"}}), "2026-12-04")
		if err != nil {
			t.Fatal(err)
		}
		if len(ts) != 7 {
			t.Fatalf("ATR %s: %d steps, want 7: %+v", atr, len(ts), soldOf(ts))
		}
		for k, want := range map[int]string{1: "162979", 2: "170922", 3: "178865", 6: "202693", 7: "210636"} {
			if got := ts[k-1]; got.Price != want || got.Level != want || got.Reason != fmt.Sprintf("step_%d", k) {
				t.Errorf("ATR %s step %d: price %s level %s reason %s, want %s", atr, k, got.Price, got.Level, got.Reason, want)
			}
		}
	}
}

// TestV2AveragingLowersStepsNotStop 는 물타기로 평단이 내려가면 분할 매도 단계가 따라 내려가고(현재 평단 + k × 진입 ATR, 사유 「평단 변동으로 단계 하향」 표시),
// 손절선은 첫 진입 값 그대로임을 한 시험에서 고정함(D10 79 1번 · 4번).
// B 평단 1,000 · 100주 · 진입 ATR 50 → 손절선 850, 단계 1 = 1,050. 10:00 물타기 100주 @900 → 평단 950 → 단계 1 = 1,000.
// 10:01 고가 1,000 에 1단계(물타기 전 단계 1,050 이면 안 닿음), 10:02 저가 845 에 손절선 850 그대로 체결(평단을 따라갔다면 800 이라 안 닿음).
func TestV2AveragingLowersStepsNotStop(t *testing.T) {
	b := newFillBench(t)
	b.stock("S", "1000", "1000", map[string]Bar{
		"10:00": {Open: "950", High: "950", Low: "900", Close: "920", Volume: "100"},
		"10:01": {Open: "990", High: "1000", Low: "990", Close: "995", Volume: "100"},
		"10:02": {Open: "900", High: "900", Low: "845", Close: "850", Volume: "100"},
	})
	acc := &b.l.Accounts[1]
	acc.Positions = []Position{withEntry(bPosition("S", "100", "1000.0000"), "50")}
	acc.Orders = []Order{{Market: MarketKR, Symbol: "S", Sector: "C26", Side: SideBuy, Kind: OrderLimit, Qty: "100", Limit: "900", AveragingTranche: 1, SignalDate: b.days[0]}}
	_, log := b.run()
	ts := log.Trades[AccountB]
	if got := kinds(ts); strings.Join(got, ",") != "10:00 limit 100@900,10:01 take_profit 28@1000,10:02 stop 172@850" {
		t.Fatalf("trades = %v, want averaging @900, step 1 @1000 (avg 950 + 50), stop @850", got)
	}
	if ts[1].Reason != "step_1:"+TradeReasonAvgLowered || ts[1].Level != "1000" || ts[2].Level != "850" {
		t.Errorf("step reason %q level %q · stop level %q, want step_1:avg_lowered / 1000 / 850", ts[1].Reason, ts[1].Level, ts[2].Level)
	}
	// 대조: 물타기 없는 계좌(B-noavg 같은 포지션)는 단계 표시가 붙지 않음.
	a := accountWith(AccountBNoAvg, withEntry(Position{Qty: "70", AvgPrice: "1000"}, "50"))
	tp, err := a.exitOverBars(MarketKR, "S", mkBars(t, MarketKR, "2026-12-04", [][6]string{{"09:10", "1000", "1050", "1000", "1040", "5"}}), "2026-12-04")
	if err != nil || len(tp) != 1 || tp[0].Reason != "step_1" || tp[0].Price != "1050" {
		t.Errorf("no averaging: %+v %v, want step_1 @1050 without the lowered mark", tp, err)
	}
}

// TestV2AdditionalBuysKeepEntryRecord 는 기존 포지션에 더 사는 주문(레인 A 2차 · 레인 B 레그 2 · 물타기)이 진입가 · 진입 ATR · 손절선 · 목표가를
// 바꾸지 않음을 고정함 — 평단만 바뀜(D10 79 1번).
func TestV2AdditionalBuysKeepEntryRecord(t *testing.T) {
	for _, c := range []struct {
		name string
		id   string
		o    Order
	}{
		{"lane A tranche 2", AccountA, Order{Kind: OrderEntry, Budget: "1", Tranche: 2}},
		{"lane B leg 2", AccountB, Order{Kind: OrderLimit, Budget: "1", Limit: "1200", Leg: 2}},
		{"lane B averaging", AccountB, Order{Kind: OrderLimit, Qty: "10", Limit: "1200", AveragingTranche: 1}},
	} {
		p := withEntry(Position{Qty: "10", AvgPrice: "1000", Target: "1100", Tranche: 1, Legs: 1, LastLegPrice: "1000", LastLegDate: "2026-12-01"}, "50")
		a := accountWith(c.id, p)
		before := a.Positions[0]
		o := c.o
		o.Market, o.Symbol, o.Sector, o.Side, o.ATR = MarketKR, "S", "C26", SideBuy, "7" // ATR 이 실려 와도 기존 포지션에는 쓰지 않음
		if _, err := a.buyFill(o, "2026-12-04", "1200", "10:00", ratio("10"), ratio("0")); err != nil {
			t.Fatal(err)
		}
		got := a.Positions[0]
		if got.AvgPrice != "1100.0000" {
			t.Fatalf("%s: avg %s, want 1100.0000", c.name, got.AvgPrice)
		}
		if got.EntryPrice != before.EntryPrice || got.EntryATR != before.EntryATR || got.StopPrice != before.StopPrice || got.Target != before.Target {
			t.Errorf("%s: entry %s/%s stop %s target %s, want unchanged %s/%s %s %s", c.name, got.EntryPrice, got.EntryATR, got.StopPrice, got.Target,
				before.EntryPrice, before.EntryATR, before.StopPrice, before.Target)
		}
	}
}

// TestV2OpenPositionGuards 는 체결 시점의 두 가드를 고정함: 진입 ATR 이 없는 신규 주문, 손절선이 0 이하가 되는 체결은 포지션을 만들지 않고 오류.
func TestV2OpenPositionGuards(t *testing.T) {
	for _, c := range []struct {
		name, atr, fill, want string
	}{
		{"no entry ATR", "", "1000", "without a usable entry atr"},
		{"stop at zero", "1000/3", "1000", "with a stop line at or below zero"},       // 1000 − 1000 = 0
		{"stop below zero", "400", "1000", "with a stop line at or below zero"},       // 1000 − 1200
		{"stop rounds to zero", "333.3", "1000", "with a stop line at or below zero"}, // 1000 − 999.9 = 0.1 → 0
	} {
		a := NewLedger().Accounts[0]
		o := Order{Market: MarketKR, Symbol: "S", Sector: "C26", Side: SideBuy, Kind: OrderEntry, Budget: "1", New: true, Tranche: 1, ATR: c.atr}
		_, err := a.buyFill(o, "2026-12-04", c.fill, "09:35", ratio("1"), ratio("0"))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want %q", c.name, err, c.want)
		}
		if len(a.Positions) != 0 || a.Cash[MarketKR] != seedCash[MarketKR] {
			t.Errorf("%s: positions %+v cash %s after a refused open", c.name, a.Positions, a.Cash[MarketKR])
		}
	}
}

// TestV2CheckRecordsEntryFields 는 상태 관문이 진입 기록 없는 포지션 · 진입 ATR 없는 신규 주문 · 형식이 깨진 ATR 을 읽을 때 거절함을 고정함.
func TestV2CheckRecordsEntryFields(t *testing.T) {
	good := withEntry(Position{Market: MarketKR, Symbol: "S", Qty: "1", AvgPrice: "1000", Invested: "1", LastBuyPrice: "1000", LastBuyQty: "1",
		Legs: 1, LastLegPrice: "1000", LastLegDate: "2026-02-20"}, "100/3")
	newA := Order{Market: MarketKR, Symbol: "X", Side: SideBuy, Kind: OrderEntry, Budget: "1", New: true, Tranche: 1, ATR: "54500/7"}
	cases := []struct {
		name  string
		id    string
		pos   func(*Position)
		order *Order
		want  string
	}{
		{"position ok", AccountB, func(*Position) {}, nil, ""},
		{"decimal ATR ok", AccountB, func(p *Position) { p.EntryATR = "8.61" }, nil, ""},
		{"no entry price", AccountB, func(p *Position) { p.EntryPrice = "" }, nil, "entry_price"},
		{"no stop", AccountB, func(p *Position) { p.StopPrice = "" }, nil, "stop_price"},
		{"zero stop", AccountA, func(p *Position) { p.StopPrice = "0" }, nil, "stop_price"},
		{"no entry ATR", AccountB, func(p *Position) { p.EntryATR = "" }, nil, "entry_atr"},
		{"zero ATR", AccountB, func(p *Position) { p.EntryATR = "0" }, nil, "entry_atr"},
		{"exponent ATR", AccountB, func(p *Position) { p.EntryATR = "1e3" }, nil, "entry_atr"},
		{"negative ATR", AccountB, func(p *Position) { p.EntryATR = "-5" }, nil, "entry_atr"},
		{"zero denominator ATR", AccountB, func(p *Position) { p.EntryATR = "1/0" }, nil, "entry_atr"},
		{"new order ok", AccountA, nil, &newA, ""},
		{"new order without ATR", AccountA, nil, func() *Order { o := newA; o.ATR = ""; return &o }(), "new position buy needs atr"},
		{"new B leg without ATR", AccountB, nil, &Order{Market: MarketKR, Symbol: "X", Side: SideBuy, Kind: OrderLimit, Budget: "1", Limit: "1", New: true, Leg: 1}, "new position buy needs atr"},
		{"order bad ATR", AccountA, nil, func() *Order { o := newA; o.ATR = "abc"; return &o }(), "atr"},
	}
	for _, c := range cases {
		l := NewLedger()
		a := &l.Accounts[map[string]int{AccountA: 0, AccountB: 1, AccountBNoAvg: 2}[c.id]]
		if c.pos != nil {
			p := good
			c.pos(&p)
			a.Positions = []Position{p}
		}
		if c.order != nil {
			a.Orders = []Order{*c.order}
		}
		err := CheckRecords(l, DayLog{})
		if c.want == "" && err != nil || c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
			t.Errorf("%s: err = %v, want %q", c.name, err, c.want)
		}
	}
}

// TestRoundHalfEvenCentUnit 은 가격 단위 0.01(US)에서 반을 넘으면 올림 · 반 미만 내림 · 정확히 반이면 짝수 센트를 고정함 —
// 반 판정을 단위와 무관한 0.5 로 하는 구현(V1 Manager 생존 변이 m7)은 0.01 단위에서 언제나 내림이라 첫 행에서 갈림.
func TestRoundHalfEvenCentUnit(t *testing.T) {
	for _, c := range []struct{ x, want string }{
		{"1.006", "1.01"},
		{"411.3733", "411.37"},
		{"454.428", "454.43"},
		{"1.004", "1.00"},
		{"1.015", "1.02"}, // 101.5 센트 → 102(짝수)
		{"1.025", "1.02"}, // 102.5 센트 → 102(짝수)
	} {
		if got := roundHalfEven(ratio(c.x), priceUnit[MarketUS]).FloatString(2); got != c.want {
			t.Errorf("roundHalfEven(%s, 0.01) = %s, want %s", c.x, got, c.want)
		}
	}
}

// withNextDayBar 는 sym 의 일봉에 신호일 D 다음 거래일(체결일)의 큰 봉(TR 이 매우 큼)을 더함 — 진입 ATR 이 체결일 봉을 쓰면 값이 크게 달라짐.
func withNextDayBar(t *testing.T, sc *scenario, sym string, days []string, specs []dspec) {
	t.Helper()
	sc.daily[sym] = dailyFor(t, sc.m, days, append(specs, dspec{"1050", "90000", "10", "1050", "1000"}))
}

// TestV2EntryATRIsSignalDay 는 진입 ATR 이 진입 주문을 만든 신호일 D 의 ATR_eff = max(ATR14, 0.0266667 × D 종가)(D 종가까지, D10 83)이고, 체결일(D+1) 봉이 입력에 있어도 들어가지 않으며,
// 체결 때 다시 계산하지 않고 주문 값 그대로 포지션에 옮겨짐을 레인 A · B 각각 고정함(D10 81 ①).
func TestV2EntryATRIsSignalDay(t *testing.T) {
	// 레인 A: laneAPullback(260) 의 마지막 15봉 TR = 10 × 13 + 32(D: 고가 1272 · 저가 1240 · 전일 종가 1258) → ATR14 = 162/14 = 81/7.
	// V3(D10 83): 81/7 ≈ 11.57 은 하한 0.0266667 × D 종가 1,270 = 33.866709 아래라 주문 ATR = 33.866709 — 체결일 봉(종가 1,050 · TR 89,990)을
	// 썼다면 28.0000… 이나 큰 ATR 이 되므로 「신호일 D」 고정은 그대로 갈림.
	daysA := tradingDays(t, "2025-01-01", 262)
	scA := scenario{m: MarketKR, days: daysA, index: dailyFor(t, MarketKR, daysA[:260], risingIndex(260)), daily: map[string][]DailyBar{}}
	withNextDayBar(t, &scA, "P", daysA[:261], laneAPullback(260))
	cA := ctxFor(t, scA.input(daysA[259], []CandidateA{candA("P")}, nil))
	a := NewLedger().Accounts[0]
	if err := a.laneASignals(cA, evalLaneA(cA), &DayLog{Trades: map[string][]Trade{}}); err != nil {
		t.Fatal(err)
	}
	if len(a.Orders) != 1 || !a.Orders[0].New || a.Orders[0].ATR != "33866709/1000000" {
		t.Fatalf("lane A orders = %+v, want one new order with ATR 33.866709 (floor of D close 1270)", a.Orders)
	}
	// 레인 B: laneBBase 의 TR = max(70, 10, 60) = 70 → ATR 70.
	daysB := tradingDays(t, "2025-01-01", 302)
	scB := scenario{m: MarketKR, days: daysB, index: dailyFor(t, MarketKR, daysB[:300], risingIndex(300)), daily: map[string][]DailyBar{}}
	withNextDayBar(t, &scB, "S", daysB[:301], laneBBase(300))
	cB := ctxFor(t, scB.input(daysB[299], nil, []CandidateB{candB("S", "0.9")}))
	for _, id := range []int{1, 2} {
		b := NewLedger().Accounts[id]
		if err := b.laneBSignals(cB, evalLaneB(cB), &DayLog{Trades: map[string][]Trade{}}); err != nil {
			t.Fatal(err)
		}
		if len(b.Orders) != 1 || !b.Orders[0].New || b.Orders[0].Leg != 1 || b.Orders[0].ATR != "70" {
			t.Fatalf("lane B %s orders = %+v, want one new leg 1 with ATR 70", b.ID, b.Orders)
		}
	}
	// 체결: 체결일 봉(TR 89,990)이 입력에 있어도 포지션의 진입 ATR 은 주문 값 그대로 · 손절선 = 체결가 − 3 × 주문 ATR.
	fb := newFillBench(t)
	fb.stock("P", "1270", "1270", nil)
	fb.daily["P"] = dailyFor(t, MarketKR, fb.days, []dspec{flatSpec("1270", "1000"), {"1270", "90000", "10", "1270", "1000"}})
	fb.l.Accounts[0].Orders = []Order{{Market: MarketKR, Symbol: "P", Sector: "C26", Side: SideBuy, Kind: OrderEntry, Budget: "800000", New: true, Tranche: 1, High52: "1400", ATR: "81/7", SignalDate: fb.days[0]}}
	l, _ := fb.run()
	if p := l.Accounts[0].Positions; len(p) != 1 || p[0].EntryATR != "81/7" || p[0].EntryPrice != "1270" || p[0].StopPrice != "1235" || p[0].Target != "1293" {
		t.Errorf("filled position = %+v, want entry ATR 81/7 · entry 1270 · stop 1235 (1270 − 34.71) · target 1293 (1270 + 23.14)", p)
	}
}

// TestV2EntryATRMissingNoOrder 는 신호일 ATR14 가 결측이거나 손절폭이 너무 넓으면(V3 상한) 레인 A · B 모두 신규 진입 주문을 만들지 않고
// not_held 사건(atr_unavailable · atr_zero · stop_too_wide)을 남김을 고정함(D10 79 2번 — 0 으로 대체 금지 · D10 83 25% 상한). 판정(eval) 뒤 창 안 봉 하나를 바꿔 만듦
// (일봉 해석은 고가가 빠진 봉을 거절하므로 V1 과 같은 방식).
func TestV2EntryATRMissingNoOrder(t *testing.T) {
	daysA := tradingDays(t, "2025-01-01", 262)
	scA := scenario{m: MarketKR, days: daysA, index: dailyFor(t, MarketKR, daysA[:260], risingIndex(260)), daily: map[string][]DailyBar{"P": dailyFor(t, MarketKR, daysA[:260], laneAPullback(260))}}
	daysB := tradingDays(t, "2025-01-01", 300)
	scB := scenario{m: MarketKR, days: daysB, index: dailyFor(t, MarketKR, daysB, risingIndex(300)), daily: map[string][]DailyBar{"S": dailyFor(t, MarketKR, daysB, laneBBase(300))}}
	for _, c := range []struct {
		name   string
		edit   func(s []dayBar)
		reason string
	}{
		{"missing high", func(s []dayBar) { s[len(s)-3].high = nil }, ReasonATRUnavailable},
		// V3(D10 83): 고가 1억 봉은 ATR 이 D 종가의 25% / 3 을 넘어 손절선 0 이하보다 앞의 상한(stop_too_wide)에서 걸림. 상한 뒤 손절선 0 이하
		// 갈래는 TestV3EffATR 「stop rounds to zero」(1원 단위 아래 종가) · 체결 단계는 TestV2FillStopNotPositiveSkipsOrderOnly 가 지킴.
		{"stop too wide", func(s []dayBar) { s[len(s)-3].high = ratio("100000000") }, ReasonStopTooWide},
		// 창 15봉이 전부 같은 값이면 TR 0 → ATR 0: 하한으로 채우지 않고 결측과 같게 주문 없음(v9 entry_allowed `if atr`, D10 83 「결측 처리는 그대로」),
		// 사유만 atr_zero 로 가름(V5d — 회신 2026-12-10 16:40 1절, 진입 쪽 0 = 결측 고정 줄).
		{"zero ATR flat window", func(s []dayBar) {
			for i := len(s) - 15; i < len(s); i++ {
				s[i].high, s[i].low, s[i].close = s[len(s)-1].close, s[len(s)-1].close, s[len(s)-1].close
			}
		}, ReasonATRZero},
	} {
		cA := ctxFor(t, scA.input(daysA[259], []CandidateA{candA("P")}, nil))
		sigsA := evalLaneA(cA)
		c.edit(cA.series["P"])
		cB := ctxFor(t, scB.input(daysB[299], nil, []CandidateB{candB("S", "0.9")}))
		sigsB := evalLaneB(cB)
		c.edit(cB.series["S"])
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
			want := []Event{{Account: acc.ID, Market: MarketKR, Symbol: map[int]string{0: "P", 1: "S", 2: "S"}[id], Kind: EventNotHeld, Reason: c.reason}}
			if len(acc.Orders) != 0 || jsonOf(t, log.Events) != jsonOf(t, want) {
				t.Errorf("%s %s: orders %+v events %s, want none and %s", c.name, acc.ID, acc.Orders, jsonOf(t, log.Events), jsonOf(t, want))
			}
		}
	}
}

// TestV2ReportPhrases 는 기록의 짧은 코드 · 값 필드를 리포트가 사람 말로 바꿈을 고정함(D10 79 · 81 G6): 「ATR 결측 — 손절선 미정」,
// 「52주 고가가 진입가 아래 — 2 ATR 기준 적용」, 손절 · 목표 · 단계 체결의 값 문장, 물타기 뒤 단계에 「평단 변동으로 단계 하향」.
func TestV2ReportPhrases(t *testing.T) {
	d := "2027-01-04"
	root := t.TempDir()
	entry := buyTrade(MarketKR, "H", "1", "1")
	entry.Reason = TradeReasonHigh52BelowEntry
	stop := sellTrade(MarketKR, "X", "0")
	stop.Level = "130757"
	delayed := sellTrade(MarketKR, "Y", "0")
	delayed.Level, delayed.Reason = "850", TradeReasonDelayedStop
	target := sellTrade(MarketKR, "H", "1")
	target.Kind, target.Reason, target.Level = TradeTakeProfit, "target_half", "110"
	step := sellTrade(MarketKR, "S", "5")
	step.Kind, step.Reason, step.Level = TradeTakeProfit, "step_2:"+TradeReasonAvgLowered, "170922"
	plain := sellTrade(MarketKR, "T", "5")
	plain.Kind, plain.Reason, plain.Level = TradeTakeProfit, "step_1", "1050"
	writeSynth(t, root, MarketKR, d, StageFills, synthStage{trades: map[string][]Trade{
		AccountA: {entry, target}, AccountB: {stop, step, delayed}, AccountBNoAvg: {plain},
	}, events: []Event{
		{Account: AccountB, Market: MarketKR, Symbol: "N", Kind: EventNotHeld, Reason: ReasonStopNotPositive}, // 체결 단계: 체결가 기준 손절선 ≤ 0 — 그 주문만 안 삼
	}})
	writeSynth(t, root, MarketKR, d, stageSignals, synthStage{events: []Event{
		{Account: AccountA, Market: MarketKR, Symbol: "M", Kind: EventNotHeld, Reason: ReasonATRUnavailable},
		{Account: AccountA, Market: MarketKR, Symbol: "Z", Kind: EventNotHeld, Reason: ReasonStopNotPositive},         // 신호 단계: 종가 기준 손절선 ≤ 0
		{Account: AccountB, Market: MarketKR, Symbol: "M", Kind: EventAveragingBlocked, Reason: ReasonATRUnavailable}, // 물타기 금지 사유는 세지 않음
	}})
	out, err := Report(root, d)
	if err != nil {
		t.Fatal(err)
	}
	head := out[:strings.Index(out, reportBodyMarker)]
	for _, w := range []string{
		reportATRMissing + "(신규 진입 주문 없음 — 계좌·종목·일 건수와 종목): KR 1(A M) · US " + reportNoRecord + " · 손절선 0 이하 KR 2(B N, A Z) · US " + reportNoRecord,
		reportHigh52BelowEntry + "(레인 A 진입 체결 건수와 종목): KR 1(A H) · US " + reportNoRecord,
		d + " B X 3 ATR 손절 — 130757 이탈",
		d + " B Y 3 ATR 손절 — 850 이탈 · 지연 손절",
		d + " A H 목표가 1/2 익절 — 110 도달",
		d + " B S 분할 매도 2단계 — 170922 도달 · " + reportAvgLowered,
		d + " B-noavg T 분할 매도 1단계 — 1050 도달",
	} {
		if !strings.Contains(head, w) {
			t.Errorf("head lacks %q\n%s", w, head)
		}
	}
	if strings.Count(head, reportAvgLowered) != 1 {
		t.Errorf("lowered mark count = %d, want 1 (only the step after averaging)\n%s", strings.Count(head, reportAvgLowered), head)
	}
}

// TestV2FillStopNotPositiveSkipsOrderOnly 는 체결가 − 3 × 진입 ATR ≤ 0 인 신규 매수가 단계를 멈추지 않고 그 주문만 안 삼을 고정함
// (Manager V2 검토 — 실패는 주문 단위로 닫음: 단계를 멈추면 같은 입력 · 같은 주문이 다음 실행도 멈춰 시장이 영구히 섬).
// (가) P(진입 ATR 500 · 체결 1270): not_held stop_not_positive 하나, 포지션 · 체결 없음, 주문은 소비(다음 날로 안 넘김).
// (나) 같은 봉의 Q 신규 매수 · 같은 날 X 시가 매도는 정상 체결 — P 주문이 없는 같은 세계와 원장(현금 · 포지션 · 주문)이 바이트 같음.
func TestV2FillStopNotPositiveSkipsOrderOnly(t *testing.T) {
	bench := func(withP bool) (Ledger, DayLog) {
		b := newFillBench(t)
		b.stock("P", "1270", "1270", nil)
		b.stock("Q", "1270", "1270", nil)
		b.stock("X", "950", "950", nil)
		a := &b.l.Accounts[0]
		a.Positions = []Position{withStopPct(Position{Market: MarketKR, Symbol: "X", Sector: "C27", Qty: "100", AvgPrice: "1000.0000", Invested: "100000", LastBuyPrice: "1000", LastBuyQty: "100", Target: "1200", Tranche: 1}, 12)}
		a.Orders = []Order{
			{Market: MarketKR, Symbol: "Q", Sector: "C28", Side: SideBuy, Kind: OrderEntry, Budget: "800000", New: true, Tranche: 1, ATR: "50", High52: "1400", SignalDate: b.days[0]},
			{Market: MarketKR, Symbol: "X", Side: SideSell, Kind: OrderOpen, Qty: "100", Reason: "ma20_break", SignalDate: b.days[0]},
		}
		if withP {
			a.Orders = append([]Order{{Market: MarketKR, Symbol: "P", Sector: "C26", Side: SideBuy, Kind: OrderEntry, Budget: "800000", New: true, Tranche: 1, ATR: "500", High52: "1400", SignalDate: b.days[0]}}, a.Orders...)
		}
		l, log, err := b.runErr()
		if err != nil {
			t.Fatalf("withP=%v: FillPhase stopped: %v (want the P order skipped, not the phase)", withP, err)
		}
		return l, log
	}
	l, log := bench(true)
	ref, refLog := bench(false)
	if got := kinds(log.Trades[AccountA]); strings.Join(got, ",") != strings.Join(kinds(refLog.Trades[AccountA]), ",") || len(got) != 2 {
		t.Errorf("A trades = %v, want the same two fills as without P (Q entry · X open sell) = %v", got, kinds(refLog.Trades[AccountA]))
	}
	if _, held := l.Accounts[0].position(MarketKR, "P"); held {
		t.Errorf("P opened: %+v", l.Accounts[0].Positions)
	}
	if _, held := l.Accounts[0].position(MarketKR, "Q"); !held {
		t.Errorf("Q not opened: %+v", l.Accounts[0].Positions)
	}
	if jsonOf(t, l) != jsonOf(t, ref) {
		t.Errorf("ledger differs from the world without P:\n%s\nwant\n%s", jsonOf(t, l), jsonOf(t, ref))
	}
	var extra []Event
	for _, e := range log.Events {
		if e.Symbol == "P" {
			extra = append(extra, e)
		}
	}
	want := []Event{{Account: AccountA, Market: MarketKR, Symbol: "P", Kind: EventNotHeld, Reason: ReasonStopNotPositive}}
	if jsonOf(t, extra) != jsonOf(t, want) {
		t.Errorf("P events = %s, want %s", jsonOf(t, extra), jsonOf(t, want))
	}
	if len(log.Events) != len(refLog.Events)+1 {
		t.Errorf("events = %d, want the reference %d plus the one P event", len(log.Events), len(refLog.Events))
	}
}

// TestV2HalfEvenAtExactHalf 는 손절선 · 단계 가격이 정확히 반일 때 짝수 쪽으로 맞춤을 고정함(D10 81 — 반 올림 · 올림 · 내림 변이를 가름).
func TestV2HalfEvenAtExactHalf(t *testing.T) {
	// 손절선 1001 − 3 × 1/6 = 1000.5 → 1000(짝수), 반 올림이면 1001.
	if p, _ := openWith(t, AccountA, MarketKR, "1001", "1/6", ""); p.StopPrice != "1000" {
		t.Errorf("stop = %s, want 1000 (1000.5 half-even)", p.StopPrice)
	}
	// 1단계 1000 + 1 × 1/2 = 1000.5 → 1000: 고가 1000 봉에서 1000 에 체결(반 올림이면 1001 이라 안 닿음). 손절선 998.5 → 998.
	day := "2026-12-04"
	a := accountWith(AccountB, withEntry(Position{Qty: "70", AvgPrice: "1000"}, "1/2"))
	if a.Positions[0].StopPrice != "998" {
		t.Errorf("B stop = %s, want 998 (998.5 half-even)", a.Positions[0].StopPrice)
	}
	ts, err := a.exitOverBars(MarketKR, "S", mkBars(t, MarketKR, day, [][6]string{{"09:10", "1000", "1000", "1000", "1000", "5"}}), day)
	if err != nil {
		t.Fatal(err)
	}
	if got := soldOf(ts); !eqSold(got, []sold{{TradeTakeProfit, "09:10", "1000", "10"}}) {
		t.Errorf("exits = %+v, want step 1 at 1000", got)
	}
}

// TestV2StopReadsStoredValue 는 손절이 원장에 저장된 손절선만 읽음을 고정함: 저장값 900 이 공식(1000 − 3 × 50 = 850)과 달라도 900 에 손절.
func TestV2StopReadsStoredValue(t *testing.T) {
	day := "2026-12-04"
	p := withEntry(Position{Qty: "10", AvgPrice: "1000", Target: "1200"}, "50")
	p.StopPrice = "900"
	a := accountWith(AccountA, p)
	ts, err := a.exitOverBars(MarketKR, "S", mkBars(t, MarketKR, day, [][6]string{{"09:10", "950", "950", "880", "890", "5"}}), day)
	if err != nil {
		t.Fatal(err)
	}
	if got := soldOf(ts); !eqSold(got, []sold{{TradeStop, "09:10", "900", "10"}}) {
		t.Errorf("exits = %+v, want the stored stop 900", got)
	}
}

// TestV2OrderHigh52HalfEven 은 신규 주문의 52주 고가를 가격 단위 half-even 으로 맞춤을 고정함(D10 81 — 옛 올림이면 1281 이라 목표가 min 이 한 단위 오름).
// 52주 고가 1280.4(20번째 봉 — 252일 창 안 · ATR 15봉 창 밖이라 ATR14 81/7 그대로 — V3 하한으로 주문 ATR 은 0.0266667 × 1,270) → 1280.
func TestV2OrderHigh52HalfEven(t *testing.T) {
	days := tradingDays(t, "2025-01-01", 260)
	specs := laneAPullback(260)
	specs[20].h = "1280.4"
	sc := scenario{m: MarketKR, days: days, index: dailyFor(t, MarketKR, days, risingIndex(260)), daily: map[string][]DailyBar{"P": dailyFor(t, MarketKR, days, specs)}}
	c := ctxFor(t, sc.input(days[259], []CandidateA{candA("P")}, nil))
	a := NewLedger().Accounts[0]
	if err := a.laneASignals(c, evalLaneA(c), &DayLog{Trades: map[string][]Trade{}}); err != nil {
		t.Fatal(err)
	}
	if len(a.Orders) != 1 || a.Orders[0].High52 != "1280" || a.Orders[0].ATR != "33866709/1000000" {
		t.Fatalf("orders = %+v, want one new order with high52 1280 (1280.4 half-even) and ATR 33.866709 (floor)", a.Orders)
	}
}

// TestV2EntrySeriesReasonKept 는 신규 진입 후보의 일봉이 없거나(daily_missing) 무효(daily_invalid)이면 그 사유를 그대로 남기고
// ATR 결측(atr_unavailable)으로 덮어쓰지 않음을 고정함(리뷰 adversarial #7 — 리포트의 「ATR 결측」 건수가 일봉 결손까지 세지 않게).
// 판정(eval) 뒤 ctx 의 일봉을 지워 만듦 — 평소에는 eval 이 먼저 거르므로 신호 단계 자체의 방어를 직접 잼.
func TestV2EntrySeriesReasonKept(t *testing.T) {
	daysA := tradingDays(t, "2025-01-01", 262)
	scA := scenario{m: MarketKR, days: daysA, index: dailyFor(t, MarketKR, daysA[:260], risingIndex(260)), daily: map[string][]DailyBar{"P": dailyFor(t, MarketKR, daysA[:260], laneAPullback(260))}}
	daysB := tradingDays(t, "2025-01-01", 300)
	scB := scenario{m: MarketKR, days: daysB, index: dailyFor(t, MarketKR, daysB, risingIndex(300)), daily: map[string][]DailyBar{"S": dailyFor(t, MarketKR, daysB, laneBBase(300))}}
	for _, c := range []struct {
		name   string
		edit   func(c *dayCtx, sym string)
		reason string
	}{
		{"daily missing", func(c *dayCtx, sym string) { delete(c.series, sym) }, "daily_missing"},
		{"daily invalid", func(c *dayCtx, sym string) { c.invalid[sym] = "bad bar" }, "daily_invalid"},
	} {
		cA := ctxFor(t, scA.input(daysA[259], []CandidateA{candA("P")}, nil))
		sigsA := evalLaneA(cA)
		c.edit(cA, "P")
		cB := ctxFor(t, scB.input(daysB[299], nil, []CandidateB{candB("S", "0.9")}))
		sigsB := evalLaneB(cB)
		c.edit(cB, "S")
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
			want := []Event{{Account: acc.ID, Market: MarketKR, Symbol: map[int]string{0: "P", 1: "S", 2: "S"}[id], Kind: EventNotHeld, Reason: c.reason}}
			if len(acc.Orders) != 0 || jsonOf(t, log.Events) != jsonOf(t, want) {
				t.Errorf("%s %s: orders %+v events %s, want none and %s", c.name, acc.ID, acc.Orders, jsonOf(t, log.Events), jsonOf(t, want))
			}
		}
	}
}
