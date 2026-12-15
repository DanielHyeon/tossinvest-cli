package main

import (
	"fmt"
	"math/big"
	"strings"
	"testing"
	"time"
)

// account_day_test.go 는 하루 전진(체결 단계·신호 단계)의 통합 시험임. 입력은 전부 코드로 만듦(외부 호출 없음).

// world 는 한 시장 여러 날 시나리오임. 신호일 days[299], 체결일 days[300], 둘째 날 days[301].
type world struct {
	sc    scenario
	base  map[string]string                    // 종목별 분봉 기본 가격
	byDay map[string]map[string]map[string]Bar // 날짜 → 종목 → (이름표 → 덮어쓸 봉)
	candA []CandidateA
	candB []CandidateB
}

// krWorld 는 레인 A 후보 P(laneAPullback, 10점)와 레인 B 후보 S(laneBBase, 상승여력 90%)의 KR 302 거래일임.
// sDay300 은 체결일 S 일봉(물타기 발동 여부를 정함).
// krAvgDay300 은 krWorld 의 S 체결일(레그 1 을 1029 에 산 날) 일봉으로 물타기 조건을 닿게 함(V1 — D10 77):
// 그날 TR = max(1060 − 890, 10, |890 − 1050|) = 170, 앞 13개 TR = 70 → ATR14 = 1080/14, 발동가 = 1029 − 1.5 × 1080/14 = 913.29 → 913 ≥ 종가 900.
// 물타기 = 291 × 0.03 = 8.73 → 9주, 지정가 900 × 0.99 = 891.
var krAvgDay300 = dspec{"1050", "1060", "890", "900", "1000"}

func krWorld(t *testing.T, sDay300 dspec) world {
	t.Helper()
	days := tradingDays(t, "2025-01-01", 302)
	held := dspec{"1270", "1275", "1265", "1270", "1000"}
	a := append(laneAPullback(300), held, held)
	b := append(laneBBase(300), sDay300, dspec{"1050", "1060", "990", "1050", "1000"})
	return world{
		sc: scenario{m: MarketKR, days: days, index: dailyFor(t, MarketKR, days, risingIndex(302)),
			daily: map[string][]DailyBar{"P": dailyFor(t, MarketKR, days, a), "S": dailyFor(t, MarketKR, days, b)}},
		base: map[string]string{"P": "1270", "S": "1050"},
		byDay: map[string]map[string]map[string]Bar{
			// 체결일: S 는 10:00 저가 1020 으로 레그 1 지정가 1029 체결.
			days[300]: {"S": {"10:00": {Open: "1050", High: "1050", Low: "1020", Close: "1040", Volume: "100"}}},
			// 둘째 날: P 는 13:00 고가 1272(목표가) → 절반 익절, S 는 11:00 고가 1100 → 분할 매도 1단계(평단 1029 + 1 × 진입 ATR 70 = 1099 —
			// V2 D10 78; 옛 +3% 1060 은 V2 에서 1099 로 올라 고가를 1061 → 1100 으로 옮김),
			// 10:30 저가 885 는 물타기 지정가 891(krAvgDay300) 체결용(물타기 주문이 없으면 아무 일 없음 — B 손절선 1029 − 3 × 70 = 819 위).
			days[301]: {
				"P": {"13:00": {Open: "1270", High: "1272", Low: "1270", Close: "1271", Volume: "100"}},
				"S": {"10:30": {Open: "900", High: "900", Low: "885", Close: "890", Volume: "100"},
					"11:00": {Open: "1050", High: "1100", Low: "1050", Close: "1055", Volume: "100"}},
			},
		},
		candA: []CandidateA{candA("P")},
		candB: []CandidateB{candB("S", "0.9")},
	}
}

// usWorld 는 레인 A 후보 AAPL 의 US 302 거래일임(시드 100 달러, 소수 수량).
func usWorld(t *testing.T) world {
	t.Helper()
	days := tradingDays(t, "2025-01-01", 302)
	held := dspec{"1270", "1275", "1265", "1270", "1000"}
	a := laneAPullback(300)
	a[299].h = "1272.37" // 소수 52주 고가 — 주문 high52 가 「분자/분모」가 아니라 10진 가격이어야 상태 관문을 통과함
	p := candA("AAPL")
	return world{
		sc: scenario{m: MarketUS, days: days, index: dailyFor(t, MarketUS, days, risingIndex(302)),
			daily: map[string][]DailyBar{"AAPL": dailyFor(t, MarketUS, days, append(a, held, held))}},
		base:  map[string]string{"AAPL": "1270"},
		byDay: map[string]map[string]map[string]Bar{days[301]: {"AAPL": {"13:00": {Open: "1270", High: "1273", Low: "1270", Close: "1271", Volume: "100"}}}},
		candA: []CandidateA{p},
	}
}

// fills 는 그날 분봉 체결 입력임. poison 이면 모든 분봉(종목·지수)에 정규장 밖 극단가 봉을 섞음(3.6.1).
func (w world) fills(t *testing.T, day string, poison bool) MinuteFills {
	t.Helper()
	m := w.sc.m
	list := krPoison
	if m == MarketUS {
		list = usPoison
	}
	mk := func(price string, ov map[string]Bar) []Bar {
		bars := minuteDay(t, m, day, price, ov)
		if poison {
			return newestFirst(bars, poisonBars(t, m, day, price, list))
		}
		return newestFirst(bars)
	}
	stocks := map[string][]Bar{}
	for sym, price := range w.base {
		stocks[sym] = mk(price, w.byDay[day][sym])
	}
	return fillsFor(m, day, mk("2500", nil), stocks)
}

// run 은 days[from..to] 를 차례로 하루씩 전진시키고 최종 장부와 날마다의 기록을 돌려줌.
func (w world) run(t *testing.T, from, to int, poison bool) (Ledger, []DayLog) {
	t.Helper()
	l := NewLedger()
	var logs []DayLog
	for i := from; i <= to; i++ {
		d := w.sc.days[i]
		next, log, err := AdvanceDay(l, w.sc.input(d, w.candA, w.candB), w.fills(t, d, poison))
		if err != nil {
			t.Fatalf("AdvanceDay %s: %v", d, err)
		}
		l, logs = next, append(logs, log)
	}
	return l, logs
}

func tradesOf(logs []DayLog, id string) []Trade {
	var out []Trade
	for _, l := range logs {
		out = append(out, l.Trades[id]...)
	}
	return out
}

func eventsOf(logs []DayLog, kind string) []Event {
	var out []Event
	for _, l := range logs {
		for _, e := range l.Events {
			if e.Kind == kind {
				out = append(out, e)
			}
		}
	}
	return out
}

// TestDayPhaseOrder 는 단계 순서 강제를 고정함(사람 결정 2a): 체결 단계 없이 신호 단계 거부, 같은 날·지난 날 재실행 거부,
// 다른 날 진입 단계 거부, US 에 레인 B 후보가 오면 거부.
func TestDayPhaseOrder(t *testing.T) {
	w := krWorld(t, dspec{"1050", "1060", "990", "1050", "1000"})
	d := w.sc.days
	in := func(i int) DayInput { return w.sc.input(d[i], w.candA, w.candB) }
	f := w.fills(t, d[299], false)
	l := NewLedger()
	if _, _, err := SignalPhase(l, in(299)); err == nil || !strings.Contains(err.Error(), "needs its fill phase first") {
		t.Errorf("signal phase without fill phase: err = %v", err)
	}
	mid, _, err := FillPhase(l, in(299), f)
	if err != nil {
		t.Fatal(err)
	}
	if mid.Progress[MarketKR].Stage != StageFills {
		t.Errorf("progress after exits = %+v", mid.Progress[MarketKR])
	}
	if _, _, err := FillPhase(mid, in(299), f); err == nil {
		t.Errorf("fill phase twice accepted")
	}
	if _, _, err := SignalPhase(mid, in(300)); err == nil {
		t.Errorf("signal phase for another day accepted")
	}
	done, _, err := SignalPhase(mid, in(299))
	if err != nil {
		t.Fatal(err)
	}
	for _, i := range []int{299, 298} {
		if _, _, err := FillPhase(done, in(i), f); err == nil {
			t.Errorf("fill phase for %s after done %s accepted", d[i], d[299])
		}
	}
	if _, _, err := SignalPhase(done, in(299)); err == nil {
		t.Errorf("signal phase rerun accepted")
	}
	// 실패한 호출은 입력 장부를 바꾸지 않음(복사본에서 계산).
	if jsonOf(t, l) != jsonOf(t, NewLedger()) {
		t.Errorf("rejected call mutated the input ledger")
	}
	u := usWorld(t)
	usIn := u.sc.input(u.sc.days[299], u.candA, []CandidateB{candB("AAPL", "0.9")})
	if _, _, err := AdvanceDay(NewLedger(), usIn, u.fills(t, u.sc.days[299], false)); err == nil || !strings.Contains(err.Error(), "lane B is KR only") {
		t.Errorf("US lane B candidates: err = %v", err)
	}
}

// TestEntryHeldNoCarry 는 진입 보류가 다음 날로 이월되지 않고 보류 건수가 시장·계좌(레인)별로 쌓임을 고정함(design D4, tasks 3.6).
func TestEntryHeldNoCarry(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(f *MinuteFills, t *testing.T, day string)
		reason string
	}{
		{"09:35 bar empty", func(f *MinuteFills, t *testing.T, day string) {
			f.Stocks["P"] = minuteDay(t, MarketKR, day, "1270", map[string]Bar{"09:35": {Open: "1270", High: "1270", Low: "1270", Close: "1270", Volume: "0"}})
		}, ReasonEntryMinuteMissing},
		{"minute fetch failed", func(f *MinuteFills, t *testing.T, day string) { delete(f.Stocks, "P") }, ReasonMinuteUnavailable},
	}
	for _, c := range cases {
		w := krWorld(t, dspec{"1050", "1060", "990", "1050", "1000"})
		d := w.sc.days
		l, _, err := AdvanceDay(NewLedger(), w.sc.input(d[299], w.candA, w.candB), w.fills(t, d[299], false))
		if err != nil {
			t.Fatal(err)
		}
		if n := len(l.Accounts[0].Orders); n != 1 || l.Accounts[0].Orders[0].Symbol != "P" {
			t.Fatalf("%s: signal day A orders = %+v, want one P entry", c.name, l.Accounts[0].Orders)
		}
		f := w.fills(t, d[300], false)
		c.mutate(&f, t, d[300])
		l, log, err := AdvanceDay(l, w.sc.input(d[300], w.candA, w.candB), f)
		if err != nil {
			t.Fatal(err)
		}
		a := l.Accounts[0]
		if len(log.Trades[AccountA]) != 0 || len(a.Positions) != 0 {
			t.Errorf("%s: A traded %+v", c.name, log.Trades[AccountA])
		}
		for _, o := range a.Orders {
			if o.Symbol == "P" && o.Side == SideBuy {
				t.Errorf("%s: held entry carried to next day: %+v", c.name, o)
			}
		}
		if a.HoldCounts["KR:"+c.reason] != 1 || len(a.HoldCounts) != 1 {
			t.Errorf("%s: A hold counts = %v, want KR:%s = 1", c.name, a.HoldCounts, c.reason)
		}
		if len(l.Accounts[1].HoldCounts) != 0 {
			t.Errorf("%s: B hold counts = %v, want none (lane B filled)", c.name, l.Accounts[1].HoldCounts)
		}
		// 다음 날은 전날(체결일) 장 마감 신호에서 다시 평가: P 는 그날 눌림 조건이 아니라 주문 없음.
		if s := sigOf(t, log.Signals, "P"); s.Pass || s.Reason != "no_entry_setup" {
			t.Errorf("%s: re-evaluated signal = %+v, want no_entry_setup", c.name, s)
		}
	}
}

// TestEntryDayExitAfterEntryLabel 은 진입일 청산이 체결 분봉 뒤 정규장 체결 봉만 보고(진입 전 저가는 손절을 부르지 않음),
// 닿은 봉의 이름표로 그날 기록됨을 고정함(사람 결정 1a·2a).
func TestEntryDayExitAfterEntryLabel(t *testing.T) {
	w := krWorld(t, dspec{"1050", "1060", "990", "1050", "1000"})
	d := w.sc.days
	// 진입(09:35, 1270) 전 09:20 저가 1000 은 손절가 1118 아래지만 무시. 10:00 고가 1280 → 목표가 1272 절반(629 ÷ 2 내림 314 — V3 D10 82 G3), 10:30 시가 1110 → 손절 1110.
	w.byDay[d[300]]["P"] = map[string]Bar{
		"09:20": {Open: "1270", High: "1270", Low: "1000", Close: "1270", Volume: "100"},
		"10:00": {Open: "1270", High: "1280", Low: "1270", Close: "1275", Volume: "100"},
		"10:30": {Open: "1110", High: "1110", Low: "1100", Close: "1105", Volume: "100"},
	}
	l, logs := w.run(t, 299, 300, false)
	got := soldOf(tradesOf(logs, AccountA))
	want := []sold{{TradeEntry, "09:35", "1270", "629"}, {TradeTakeProfit, "10:00", "1272", "314"}, {TradeStop, "10:30", "1110", "315"}}
	if !eqSold(got, want) {
		t.Errorf("A trades = %+v, want %+v", got, want)
	}
	if st := l.Accounts[0].Stops; len(st) != 1 || st[0].Symbol != "P" || st[0].Date != d[300] {
		t.Errorf("stop record = %+v", st)
	}
}

// TestExitPhaseDayTwo 는 둘째 날 이후 청산을 고정함(사람 결정 1a): 분봉 조회 실패 → 그날 청산 판정 불가(일봉으로 대신하지 않음),
// 체결 봉이 없으면 시가 매도 이월, 「D+1 시가」 = 첫 체결 봉 시가, 장중 손절 = min(손절가, 그 봉 시가), 배당은 장 시작 보유 기준.
func TestExitPhaseDayTwo(t *testing.T) {
	day, prev := "2026-02-25", "2026-02-24"
	start := func() Ledger {
		l := NewLedger()
		a := &l.Accounts[0]
		a.Positions = []Position{withStopPct(Position{Market: MarketKR, Symbol: "P", Sector: "C26", Qty: "100", AvgPrice: "1270.0000", Invested: "127000",
			EntryDate: prev, Target: "1272", LastBuyPrice: "1270", LastBuyQty: "100", Tranche: 1}, 12)}
		a.Orders = []Order{{Market: MarketKR, Symbol: "P", Side: SideSell, Kind: OrderOpen, Qty: "50", Reason: "ma60_break_volume", SignalDate: prev}}
		l.Progress[MarketKR] = MarketProgress{Date: prev, Stage: StageDone}
		return l
	}
	noTrade := dayBars(t, MarketKR, day, regularLabels(MarketKR), "1270", "0", nil)
	cases := []struct {
		name   string
		bars   []Bar // nil = 조회 실패
		trades []sold
		orders int
		event  string
	}{
		{"minute fetch failed", nil, nil, 1, EventExitUnavailable},
		{"no traded bar carries the open sell", noTrade, nil, 1, EventHeld},
		{"first traded bar open", minuteDay(t, MarketKR, day, "1270", map[string]Bar{
			"09:01": flatBar("", "1300", "0"), "09:02": {Open: "1260", High: "1270", Low: "1260", Close: "1270", Volume: "100"}}),
			[]sold{{TradeOpenSell, "09:02", "1260", "50"}}, 0, ""},
		{"open sell then stop at stop price", minuteDay(t, MarketKR, day, "1270", map[string]Bar{
			"11:00": {Open: "1150", High: "1150", Low: "1100", Close: "1120", Volume: "100"}}),
			[]sold{{TradeOpenSell, "09:01", "1270", "50"}, {TradeStop, "11:00", "1118", "50"}}, 0, ""},
		{"gap below stop fills at bar open", minuteDay(t, MarketKR, day, "1270", map[string]Bar{
			"11:00": {Open: "1100", High: "1100", Low: "1090", Close: "1095", Volume: "100"}}),
			[]sold{{TradeOpenSell, "09:01", "1270", "50"}, {TradeStop, "11:00", "1100", "50"}}, 0, ""},
	}
	for _, c := range cases {
		stocks := map[string][]Bar{}
		if c.bars != nil {
			stocks["P"] = newestFirst(c.bars)
		}
		// P 의 D−1 일봉(평가 가격)은 체결 단계 필수 입력임(보유 종목 일봉 없음 = 하드 오류).
		in := DayInput{Market: MarketKR, Date: day, TradingDays: []string{prev, day}, Dividends: []DividendInput{{Symbol: "P", ExDate: day, PerShare: sPtr("10")}},
			Daily: map[string][]DailyBar{"P": dailyFor(t, MarketKR, []string{prev}, []dspec{flatSpec("1270", "1000")})}}
		l, log, err := FillPhase(start(), in, fillsFor(MarketKR, day, nil, stocks))
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		a := l.Accounts[0]
		if got := soldOf(log.Trades[AccountA]); !eqSold(got, c.trades) {
			t.Errorf("%s: trades = %+v, want %+v", c.name, got, c.trades)
		}
		if len(a.Orders) != c.orders {
			t.Errorf("%s: orders = %+v, want %d", c.name, a.Orders, c.orders)
		}
		// 배당은 청산 판정 가능 여부와 무관하게 장 시작 보유 100주 × 10원 = 1,000원을 먼저 적립함.
		if log.Events[0].Kind != EventDividend || log.Events[0].Detail != "1000" {
			t.Errorf("%s: first event = %+v, want dividend 1000", c.name, log.Events[0])
		}
		if c.event != "" && (len(log.Events) != 2 || log.Events[1].Kind != c.event) {
			t.Errorf("%s: events = %+v, want dividend then %s", c.name, log.Events, c.event)
		}
		if c.event == "" && len(log.Events) != 1 {
			t.Errorf("%s: events = %+v, want dividend only", c.name, log.Events)
		}
		if l.Progress[MarketKR].Stage != StageFills || l.Progress[MarketKR].Date != day {
			t.Errorf("%s: progress = %+v", c.name, l.Progress[MarketKR])
		}
	}
}

// stubFills 는 갭·수량 단위 시험용 고정 체결 seam 임.
type stubFills struct {
	entry, open Outcome
	bars        []minuteBar // Bars 가 돌려줄 체결 뒤 분봉
	why         string      // Bars 의 판정 불가 사유
}

func (f stubFills) Entry(string) (Outcome, error)                    { return f.entry, nil }
func (f stubFills) StockOpen(string) (Outcome, error)                { return f.open, nil }
func (f stubFills) IndexGap() (GapResult, error)                     { return GapResult{}, nil }
func (f stubFills) Limit(string, string) (Outcome, error)            { return f.entry, nil }
func (f stubFills) Bars(string, string) ([]minuteBar, string, error) { return f.bars, f.why, nil }
func (f stubFills) Matches(Market, string) error                     { return nil }

// TestEntryGapRules 는 레인 A 갭 조건을 고정함(design D5): 지수 -3% 이하 절반, -4% 이하 매수 없음, 종목 -2% 이하 절반(겹치면 1/4),
// 판정할 수 없으면 조건 미적용 + 「판정 불가 — 갭 조건 미적용」 기록.
func TestEntryGapRules(t *testing.T) {
	filled := Outcome{Status: StatusFilled, Label: "09:35", Price: "980"}
	ok := func(open, cur string) GapResult { return GapResult{Status: StatusOK, Open: open, Current: cur} }
	cases := []struct {
		name   string
		idx    GapResult
		open   Outcome
		status string
		factor string
		events []string
	}{
		{"flat", ok("100", "100"), Outcome{Status: StatusOK, Price: "980"}, StatusFilled, "1", nil},
		{"index -2.99%", ok("100", "97.01"), Outcome{Status: StatusOK, Price: "980"}, StatusFilled, "1", nil},
		{"index -3%", ok("100", "97"), Outcome{Status: StatusOK, Price: "980"}, StatusFilled, "1/2", nil},
		{"index -3.99%", ok("100", "96.01"), Outcome{Status: StatusOK, Price: "980"}, StatusFilled, "1/2", nil},
		{"index -4%", ok("100", "96"), Outcome{Status: StatusOK, Price: "980"}, StatusHeld, "1", nil},
		{"stock -2%", ok("100", "100"), Outcome{Status: StatusOK, Price: "1000"}, StatusFilled, "1/2", nil},
		{"stock -1.99%", ok("100", "100"), Outcome{Status: StatusOK, Price: "999.9"}, StatusFilled, "1", nil},
		{"both halves", ok("100", "97"), Outcome{Status: StatusOK, Price: "1000"}, StatusFilled, "1/4", nil},
		{"index unknown", GapResult{Status: StatusUnavailable, Reason: ReasonGapIndexMinuteMissing}, Outcome{Status: StatusOK, Price: "1000"}, StatusFilled, "1/2",
			[]string{"index:" + ReasonGapIndexMinuteMissing}},
		{"stock open unknown", ok("100", "97"), Outcome{Status: StatusHeld, Reason: ReasonOpenMinuteMissing}, StatusFilled, "1/2",
			[]string{"stock:" + ReasonOpenMinuteMissing}},
	}
	for _, c := range cases {
		a := NewLedger().Accounts[0]
		log := DayLog{Trades: map[string][]Trade{}}
		out, factor, err := a.entryWithGap(MarketKR, "P", stubFills{entry: filled, open: c.open}, c.idx, &log)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if out.Status != c.status || factor.RatString() != c.factor {
			t.Errorf("%s: status %s factor %s, want %s %s", c.name, out.Status, factor.RatString(), c.status, c.factor)
		}
		var got []string
		for _, e := range log.Events {
			if e.Kind != EventGapNotApplied || e.Detail != DetailGapNotApplied {
				t.Errorf("%s: event %+v", c.name, e)
			}
			got = append(got, e.Reason)
		}
		if jsonOf(t, got) != jsonOf(t, c.events) {
			t.Errorf("%s: gap events %v, want %v", c.name, got, c.events)
		}
	}
}

// TestPlaceBuyReducesOrHolds 는 체결 시점 상한 재확인을 고정함(사람 결정 2a): 예산 매수는 상한까지 줄이고 buy_reduced 를 남기며,
// 고정 수량 물타기는 상한을 넘으면 하지 않음(전부 아니면 없음).
func TestPlaceBuyReducesOrHolds(t *testing.T) {
	c := &dayCtx{in: DayInput{Market: MarketKR, Date: "2026-02-25"}}
	marks := map[string]*big.Rat{"X": ratio("1000"), "S": ratio("1000")}
	// A: 같은 업종 C26 의 X 1,000,000 보유 → 종목 40% 남은 몫 200,000 → 1270 원에 157주(예산 800,000 이면 629주).
	a := NewLedger().Accounts[0]
	a.Cash[MarketKR] = "2000000"
	a.Positions = []Position{withStopPct(Position{Market: MarketKR, Symbol: "X", Sector: "C26", Qty: "1000", AvgPrice: "1000.0000", Invested: "1000000", LastBuyPrice: "1000", LastBuyQty: "1000"}, 12)}
	o := Order{Market: MarketKR, Symbol: "S", Sector: "C26", Side: SideBuy, Kind: OrderEntry, Budget: "800000", New: true, Tranche: 1, ATR: "50", High52: "1272", SignalDate: "2026-02-24"}
	log := DayLog{Trades: map[string][]Trade{}}
	if _, err := a.placeBuy(c, o, Outcome{Status: StatusFilled, Label: "09:35", Price: "1270"}, ratio("1"), marks, RegimeResult{Regime: RegimeOffense}, &log); err != nil {
		t.Fatal(err)
	}
	if ts := log.Trades[AccountA]; len(ts) != 1 || ts[0].Qty != "157" {
		t.Errorf("A trades = %+v, want 157 shares", ts)
	}
	if e := log.Events; len(e) != 1 || e[0].Kind != EventBuyReduced || e[0].Reason != "stock_cap" || e[0].Detail != "629→157" {
		t.Errorf("A events = %+v, want buy_reduced stock_cap 629→157", e)
	}
	// B: S 1,000,000 보유 중 물타기 300주 × 990 = 297,000 > 남은 몫 200,000 → 하지 않음(현금 그대로).
	b := NewLedger().Accounts[1]
	b.Cash[MarketKR] = "2000000"
	b.Positions = []Position{withStopPct(Position{Market: MarketKR, Symbol: "S", Sector: "C26", Qty: "1000", AvgPrice: "1000.0000", Invested: "1000000", LastBuyPrice: "1000", LastBuyQty: "291", Legs: 1, LastLegPrice: "1000", LastLegDate: "2026-02-20"}, 15)}
	avg := Order{Market: MarketKR, Symbol: "S", Sector: "C26", Side: SideBuy, Kind: OrderLimit, Qty: "300", Limit: "990", AveragingTranche: 1, SignalDate: "2026-02-24"}
	log = DayLog{Trades: map[string][]Trade{}}
	if _, err := b.placeBuy(c, avg, Outcome{Status: StatusFilled, Label: "10:00", Price: "990"}, ratio("1"), marks, RegimeResult{Regime: RegimeOffense}, &log); err != nil {
		t.Fatal(err)
	}
	if len(log.Trades[AccountB]) != 0 || b.Cash[MarketKR] != "2000000" || b.Positions[0].Tranches != 0 {
		t.Errorf("averaging over cap traded: %+v cash %s", log.Trades[AccountB], b.Cash[MarketKR])
	}
	if e := log.Events; len(e) != 1 || e[0].Kind != EventHeld || e[0].Reason != "averaging_stock_cap" {
		t.Errorf("B events = %+v, want held averaging_stock_cap", e)
	}
}

// TestRegimeWorsening 은 국면 악화일 규칙을 고정함(design D7 · V4 D10 105): 레인 A 는 총 노출을 새 상한까지 전일 종가 평가액 큰 종목부터
// D+1 시가에 줄이고(V4 전에는 손실 큰 종목부터), 레인 B 는 신규 매수를 막음(빈 B 계좌는 정정 0 — regime_reduce 한 줄만, V4).
func TestRegimeWorsening(t *testing.T) {
	flat := func(p string) []dspec {
		out := make([]dspec, 260)
		for i := range out {
			out[i] = dspec{p, p, p, p, "1000"}
		}
		return out
	}
	sc, d := laneAScenario(t, MarketKR, map[string][]dspec{"X": flat("900"), "Y": flat("1100")})
	pos := func(sym, sector, qty string) Position {
		return withStopPct(Position{Market: MarketKR, Symbol: sym, Sector: sector, Qty: qty, AvgPrice: "1000.0000", Invested: "0", LastBuyPrice: "1000", LastBuyQty: qty, Tranche: 1}, 12)
	}
	cases := []struct {
		name     string
		cash     string
		x, y     string
		worsened bool
		want     []Order
	}{
		// 총자산 3,000,000, 노출 2,000,000 → 방어 50% 1,500,000: 평가액 큰 Y(1,100,000 — 수익 +10%) 부터 ceil(500,000 ÷ 1100) = 455주
		// (V4 전 「손실 큰 X 부터 556주」 — D10 105 세부 「전일 종가 평가액 큰 순」 으로 바뀜, v4-expectation-changes.txt).
		{"largest first", "1000000", "1000", "1000", true, []Order{{Symbol: "Y", Qty: "455", Reason: "regime_reduce"}}},
		// 노출 1,920,000 → 420,000 줄임: 평가액 큰 Y(1,650,000) 에서 ceil(420,000 ÷ 1100) = 382주로 끝남(V4 전 「X 300 전부 뒤 Y 137」).
		{"largest covers it", "1080000", "300", "1500", true, []Order{{Symbol: "Y", Qty: "382", Reason: "regime_reduce"}}},
		{"not worsened", "1000000", "1000", "1000", false, nil},
	}
	for _, cs := range cases {
		c := ctxFor(t, sc.input(d, nil, nil))
		c.regime.Regime, c.worsened = RegimeDefense, cs.worsened
		if cs.worsened {
			c.prevRegime = RegimeOffense // 공세 90% → 방어 50% — 정정 회차는 이전 상한에서 나옴(V4b, D10 108 2번)
		}
		a := NewLedger().Accounts[0]
		a.Cash[MarketKR] = cs.cash
		a.Positions = []Position{pos("X", "C26", cs.x), pos("Y", "C27", cs.y)}
		if err := a.laneASignals(c, evalLaneA(c), &DayLog{Trades: map[string][]Trade{}}); err != nil {
			t.Fatal(err)
		}
		var got []Order
		for _, o := range a.Orders {
			if o.Side != SideSell || o.Kind != OrderOpen {
				t.Errorf("%s: unexpected order %+v", cs.name, o)
			}
			got = append(got, Order{Symbol: o.Symbol, Qty: o.Qty, Reason: o.Reason})
		}
		if jsonOf(t, got) != jsonOf(t, cs.want) {
			t.Errorf("%s: orders %s, want %s", cs.name, jsonOf(t, got), jsonOf(t, cs.want))
		}
	}

	days := tradingDays(t, "2025-01-01", 300)
	bsc := scenario{m: MarketKR, days: days, index: dailyFor(t, MarketKR, days, risingIndex(300)), daily: map[string][]DailyBar{"N": dailyFor(t, MarketKR, days, laneBBase(300))}}
	for _, worsened := range []bool{true, false} {
		c := ctxFor(t, bsc.input(days[299], nil, []CandidateB{candB("N", "0.9")}))
		c.worsened = worsened
		b := NewLedger().Accounts[1]
		log := DayLog{Trades: map[string][]Trade{}}
		if err := b.laneBSignals(c, evalLaneB(c), &log); err != nil {
			t.Fatal(err)
		}
		ne := eventsOf([]DayLog{log}, EventNotHeld) // V4: 악화일 B 에 regime_reduce 한 줄이 더 남음(빈 계좌라 정정 0)
		blocked := len(ne) == 1 && ne[0].Reason == "regime_worsened"
		if worsened != blocked || worsened == (len(b.Orders) == 1) {
			t.Errorf("lane B worsened=%v: orders %+v events %+v", worsened, b.Orders, log.Events)
		}
	}
}

// TestBAndNoAvgByteIdentical 은 spec 시나리오를 고정함: 물타기가 한 번도 발동하지 않은 기간에 B 와 B-noavg 의 거래 기록·계좌 상태가
// 바이트 동일하고, 물타기가 체결되면 B 에만 averaging_tranche 매수가 생김.
func TestBAndNoAvgByteIdentical(t *testing.T) {
	l, logs := krWorld(t, dspec{"1050", "1060", "990", "1050", "1000"}).run(t, 299, 301, false)
	b, n := tradesOf(logs, AccountB), tradesOf(logs, AccountBNoAvg)
	want := []sold{{TradeLimit, "10:00", "1029", "291"}, {TradeTakeProfit, "11:00", "1099", "41"}} // ladder_base 291 ÷ 7 = 41.57 → 41(누적분, V3 D10 82 G4 · D10 83)
	if !eqSold(soldOf(b), want) {
		t.Errorf("B trades = %+v, want %+v", soldOf(b), want)
	}
	if jsonOf(t, b) != jsonOf(t, n) {
		t.Errorf("B and B-noavg trades differ without averaging:\n%s\n%s", jsonOf(t, b), jsonOf(t, n))
	}
	ab, an := l.Accounts[1], l.Accounts[2]
	ab.ID, an.ID = "", ""
	if jsonOf(t, ab) != jsonOf(t, an) {
		t.Errorf("B and B-noavg states differ without averaging:\n%s\n%s", jsonOf(t, ab), jsonOf(t, an))
	}

	// 체결일 종가 900 ≤ 발동가 913(krAvgDay300) → B 만 물타기 9주(291 × 0.03 올림) 지정가 891, 둘째 날 10:30 저가 885 에 체결.
	// 한 타임라인이라 물타기 뒤 B 는 새 평단 1024.8600 + 진입 ATR 70 = 1094.86 → 1095 단계를 11:00 에 닿고(사다리 시작이 물타기 뒤라 ladder_base 300주 ÷ 7 = 42.86 → 42주 · 누적 6/7 남음 — V3 D10 82 G4 · D10 83, 사유에 평단 하향 표지),
	// B-noavg 는 옛 평단 1029 + 70 = 1099 단계를 11:00 에 닿음(사람 결정 2026-12-07 셋째: 물타기 뒤 판정은 새 평단 · V2 D10 78: 단계 폭은 진입 ATR).
	_, logs = krWorld(t, krAvgDay300).run(t, 299, 301, false)
	b, n = tradesOf(logs, AccountB), tradesOf(logs, AccountBNoAvg)
	if len(b) != 3 || b[1].AveragingTranche != 1 || b[1].Qty != "9" || b[1].Price != "891" || b[1].Leg != 0 {
		t.Fatalf("B trades with averaging = %+v", b) // 아래가 b[2:] 를 자르므로 여기서 멈춤 — 건수가 모자라면 panic 대신 실패(r1d3)
	}
	if !eqSold(soldOf(b[2:]), []sold{{TradeTakeProfit, "11:00", "1095", "42"}}) {
		t.Errorf("B after averaging = %+v, want the 11:00 step 1 at the new average", soldOf(b[2:]))
	}
	if b[2].Reason != "step_1:"+TradeReasonAvgLowered {
		t.Errorf("B step reason %q, want step_1:%s (averaging lowered the step)", b[2].Reason, TradeReasonAvgLowered)
	}
	if !eqSold(soldOf(n), want) || jsonOf(t, b[:1]) != jsonOf(t, n[:1]) {
		t.Errorf("B-noavg trades = %+v, want B's leg then the 11:00 step 1 at the old average", n)
	}
}

// TestExtendedHoursLedgerIdentical 는 3.6.1 확장임: 모든 분봉(종목·지수)에 시간외·NXT·경계 밖·전후일 극단가 봉을 섞어도
// 여러 날 전진한 장부 전체와 기록 전체가 섞지 않은 입력과 바이트 동일함(KR 레인 A·B, US 레인 A).
func TestExtendedHoursLedgerIdentical(t *testing.T) {
	for _, w := range []world{krWorld(t, dspec{"1050", "1060", "990", "1050", "1000"}), usWorld(t)} {
		clean, cl := w.run(t, 299, 301, false)
		dirty, dl := w.run(t, 299, 301, true)
		if jsonOf(t, clean) != jsonOf(t, dirty) {
			t.Errorf("%s: ledger differs with extended-hours bars:\n%s\n%s", w.sc.m, jsonOf(t, clean), jsonOf(t, dirty))
		}
		if jsonOf(t, cl) != jsonOf(t, dl) {
			t.Errorf("%s: day logs differ with extended-hours bars", w.sc.m)
		}
		// 비교가 빈 기록끼리의 동일이 아님을 확인: 레인 A 진입·익절, KR 은 레인 B 레그·단계 매도까지.
		want := map[Market]map[string]int{MarketKR: {AccountA: 2, AccountB: 2, AccountBNoAvg: 2}, MarketUS: {AccountA: 2}}[w.sc.m]
		for id, n := range want {
			if got := len(tradesOf(cl, id)); got != n {
				t.Errorf("%s: %s trades = %d, want %d: %+v", w.sc.m, id, got, n, tradesOf(cl, id))
			}
		}
	}
}

// TestBuyJudgedFromNextBar 는 매수 뒤 청산 판정 시점을 고정함(사람 결정 2026-12-07 셋째, design D4):
// 신규 진입·레그 추가·물타기 모두 매수한 봉에서는 그 매수분을 재지 않고, 다음 체결 봉부터 포지션 전체를 잼(손절은 진입 때 저장한 손절선 · B 단계는 새 평단 — V2).
// (옛 규칙 「기존 보유분 추가는 진입일 청산을 다시 판정하지 않음」은 한 타임라인으로 바뀌며 없어짐.)
func TestBuyJudgedFromNextBar(t *testing.T) {
	cases := []struct {
		name  string
		pos   bool
		order Order
	}{
		{"new leg 1", false, Order{Kind: OrderLimit, Budget: "300000", Limit: "1000", New: true, Leg: 1, ATR: "50"}},
		{"leg 2 add", true, Order{Kind: OrderLimit, Budget: "300000", Limit: "1000", Leg: 2}},
		{"averaging add", true, Order{Kind: OrderLimit, Qty: "100", Limit: "1000", AveragingTranche: 1}},
	}
	for _, cs := range cases {
		b := newFillBench(t)
		// 기본 1010(1단계 1050 = 평단 1000 + 진입 ATR 50 아래) · 10:00 저가 995 → 지정가 1000 체결 · 10:30 시가 800 → 손절가 850 아래라 시가 800 에 전량.
		b.stock("S", "1000", "1010", map[string]Bar{
			"10:00": {Open: "1005", High: "1010", Low: "995", Close: "1000", Volume: "100"},
			"10:30": {Open: "800", High: "800", Low: "700", Close: "750", Volume: "100"},
		})
		acc := &b.l.Accounts[1]
		if cs.pos {
			acc.Positions = []Position{bPosition("S", "100", "1000.0000")}
		}
		o := cs.order
		o.Market, o.Symbol, o.Sector, o.Side, o.SignalDate = MarketKR, "S", "C26", SideBuy, b.days[0]
		acc.Orders = []Order{o}
		_, log := b.run()
		var got []string
		for _, tr := range log.Trades[AccountB] {
			got = append(got, tr.Label+" "+tr.Kind)
		}
		if strings.Join(got, ",") != "10:00 limit,10:30 stop" {
			t.Errorf("%s: trades %v, want the 10:00 buy then the 10:30 stop", cs.name, got)
		}
	}
}

// TestDayInputGuards 는 하루 전진 입력 관문을 고정함(gstack 리뷰 1회차): 다른 날·다른 시장 체결 입력, 거래일 건너뛰기,
// 거래일 아닌 날, 후보·배당 중복, 0 가격 봉은 손절 판정이 조용히 빠지거나 panic 이 나는 대신 오류로 거절함.
func TestDayInputGuards(t *testing.T) {
	w := krWorld(t, dspec{"1050", "1060", "990", "1050", "1000"})
	d := w.sc.days
	in := func(i int) DayInput { return w.sc.input(d[i], w.candA, w.candB) }
	done, _, err := AdvanceDay(NewLedger(), in(299), w.fills(t, d[299], false))
	if err != nil {
		t.Fatal(err)
	}
	dupA := in(300)
	dupA.CandidatesA = append(dupA.CandidatesA, candA("P"))
	dupDiv := in(300)
	dupDiv.Dividends = []DividendInput{{Symbol: "P", ExDate: d[300], PerShare: sPtr("1")}, {Symbol: "P", ExDate: d[300], PerShare: sPtr("1")}}
	notTrading := in(300)
	notTrading.Date = "2026-02-28" // 토요일
	cases := []struct {
		name string
		in   DayInput
		f    MinuteFills
		want string
	}{
		{"fills of another day", in(300), w.fills(t, d[299], false), "does not match day input"},
		{"fills of another market", in(300), func() MinuteFills {
			f := w.fills(t, d[300], false)
			c := StandardSession(MarketUS, d[300])
			f.Cal = &c
			return f
		}(), "does not match day input"},
		{"skipped trading day", in(301), w.fills(t, d[301], false), "needs the previous trading day done"},
		{"not a trading day", notTrading, w.fills(t, d[300], false), "not in the trading-day list"},
		{"duplicate dividend", dupDiv, w.fills(t, d[300], false), "duplicate day input dividend P"},
	}
	for _, c := range cases {
		if _, _, err := FillPhase(done, c.in, c.f); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want %q", c.name, err, c.want)
		}
	}
	// 후보 중복은 신호 단계만 거절함 — 체결 단계(그날 손절)는 그 입력 때문에 멈추지 않음.
	exited, _, err := FillPhase(done, dupA, w.fills(t, d[300], false))
	if err != nil {
		t.Fatalf("fill phase stopped by a signal-only duplicate: %v", err)
	}
	if _, _, err := SignalPhase(exited, dupA); err == nil || !strings.Contains(err.Error(), "duplicate day input candidate A P") {
		t.Errorf("duplicate candidate: err = %v", err)
	}
	// 0 가격 봉: 분봉은 값 결함 봉으로 그 봉만 버림(사용자 넷째 답 5번 — 단계는 계속, minute_invalid), 일봉은 신호 단계에서 오류(나눗셈 panic 아님).
	held, _, err := AdvanceDay(done, in(300), w.fills(t, d[300], false))
	if err != nil {
		t.Fatal(err)
	}
	zero := w.fills(t, d[301], false)
	zero.Stocks["P"] = minuteDay(t, MarketKR, d[301], "1270", map[string]Bar{"10:00": {Open: "1270", High: "1270", Low: "0", Close: "1270", Volume: "100"}})
	if _, zlog, err := FillPhase(held, in(301), zero); err != nil {
		t.Errorf("zero minute price stopped the fill phase: %v", err)
	} else if e := eventsOf([]DayLog{zlog}, EventMinuteInvalid); len(e) == 0 || e[0].Symbol != "P" || e[0].Detail != "dropped=1 first=10:00" {
		t.Errorf("zero minute price: minute_invalid events %+v", e)
	}
	mid, _, err := FillPhase(held, in(301), w.fills(t, d[301], false))
	if err != nil {
		t.Fatal(err)
	}
	bad := in(301)
	bad.Daily = map[string][]DailyBar{"P": dailyFor(t, MarketKR, d[:1], []dspec{{"0", "1", "0", "0", "1"}})}
	if _, _, err := SignalPhase(mid, bad); err == nil || !strings.Contains(err.Error(), "price must be positive") {
		t.Errorf("zero daily price: err = %v", err)
	}
}

// TestHaltedHoldingDoesNotBlockSells 는 D 일봉이 없는 보유 종목(거래정지 등)이 있어도 다른 보유 종목의 매도 신호가 나옴을 고정함.
// 그 종목은 D 이하 마지막 종가로 평가하고 신호는 판정 불가로 기록함.
func TestHaltedHoldingDoesNotBlockSells(t *testing.T) {
	days := tradingDays(t, "2025-01-01", 300)
	sc := scenario{m: MarketKR, days: days, index: dailyFor(t, MarketKR, days, risingIndex(300)), daily: map[string][]DailyBar{
		"S": dailyFor(t, MarketKR, days, laneBBase(300)),
		"H": dailyFor(t, MarketKR, days[:299], laneBBase(299)), // D 봉 없음
	}}
	stop := candB("S", "0.9")
	stop.LogicStop = sPtr("audit_opinion")
	c := ctxFor(t, sc.input(days[299], nil, []CandidateB{stop, candB("H", "0.9")}))
	b := NewLedger().Accounts[1]
	pos := func(sym string) Position {
		return withStopPct(Position{Market: MarketKR, Symbol: sym, Sector: "C26", Qty: "100", AvgPrice: "1050.0000", Invested: "105000", LastBuyPrice: "1050", LastBuyQty: "100",
			Legs: 1, LastLegPrice: "1050", LastLegDate: days[290]}, 15)
	}
	b.Positions = []Position{pos("H"), pos("S")}
	log := DayLog{Trades: map[string][]Trade{}}
	if err := b.laneBSignals(c, evalLaneB(c), &log); err != nil {
		t.Fatal(err)
	}
	if len(b.Orders) != 1 || b.Orders[0].Symbol != "S" || b.Orders[0].Reason != "logic_stop:audit_opinion" || b.Orders[0].Qty != "100" {
		t.Errorf("orders = %+v, want S logic-stop sell 100", b.Orders)
	}
	if len(log.Events) != 1 || log.Events[0].Symbol != "H" || log.Events[0].Kind != EventSignalUnavailable || log.Events[0].Reason != "daily_bar_missing" {
		t.Errorf("events = %+v, want H signal_unavailable daily_bar_missing", log.Events)
	}
}

// TestReentryWait 는 손절 뒤 재진입 대기를 고정함: 레인 A 는 2거래일 + 20일선 회복 진입, 레인 B 는 14일 + 주봉 바닥 확인.
func TestReentryWait(t *testing.T) {
	sc, d := laneAScenario(t, MarketKR, map[string][]dspec{"REC": recoverySpecs("1500"), "PULL": laneAPullback(260)})
	idx := len(sc.days) - 3 // laneAScenario 는 신호일 뒤로 2일을 더 만듦
	casesA := []struct {
		name    string
		sym     string
		stopAgo int
		ordered bool
	}{
		{"1 trading day", "REC", 1, false},
		{"2 trading days recovery", "REC", 2, true},
		{"2 trading days pullback", "PULL", 2, false},
	}
	for _, cs := range casesA {
		c := ctxFor(t, sc.input(d, []CandidateA{candA(cs.sym)}, nil))
		a := NewLedger().Accounts[0]
		a.Stops = []StopRecord{{Market: MarketKR, Symbol: cs.sym, Date: sc.days[idx-cs.stopAgo]}}
		log := DayLog{Trades: map[string][]Trade{}}
		if err := a.laneASignals(c, evalLaneA(c), &log); err != nil {
			t.Fatal(err)
		}
		waited := len(log.Events) == 1 && log.Events[0].Reason == "reentry_wait"
		if (len(a.Orders) == 1) != cs.ordered || waited == cs.ordered {
			t.Errorf("A %s: orders %+v events %+v", cs.name, a.Orders, log.Events)
		}
	}
	days := tradingDays(t, "2025-01-01", 300)
	lowered := laneBBase(300)
	lowered[299] = dspec{"1050", "1060", "980", "1050", "1000"} // 최근 주 저가가 앞 4주 최저 아래 → 바닥 아님
	casesB := []struct {
		name    string
		specs   []dspec
		ago     int // 달력 일
		ordered bool
	}{
		{"13 days", laneBBase(300), 13, false},
		{"14 days bottom", laneBBase(300), 14, true},
		{"14 days no bottom", lowered, 14, false},
	}
	for _, cs := range casesB {
		bsc := scenario{m: MarketKR, days: days, index: dailyFor(t, MarketKR, days, risingIndex(300)), daily: map[string][]DailyBar{"N": dailyFor(t, MarketKR, days, cs.specs)}}
		c := ctxFor(t, bsc.input(days[299], nil, []CandidateB{candB("N", "0.9")}))
		sd, err := time.Parse("2006-01-02", days[299])
		if err != nil {
			t.Fatal(err)
		}
		b := NewLedger().Accounts[1]
		b.Stops = []StopRecord{{Market: MarketKR, Symbol: "N", Date: sd.AddDate(0, 0, -cs.ago).Format("2006-01-02")}}
		log := DayLog{Trades: map[string][]Trade{}}
		if err := b.laneBSignals(c, evalLaneB(c), &log); err != nil {
			t.Fatal(err)
		}
		waited := len(log.Events) == 1 && log.Events[0].Reason == "reentry_wait"
		if (len(b.Orders) == 1) != cs.ordered || waited == cs.ordered {
			t.Errorf("B %s: orders %+v events %+v", cs.name, b.Orders, log.Events)
		}
	}
}

// TestPendingAddAfterStopIsDropped 는 체결 단계에서 손절로 닫힌 종목의 추가 매수(레그 2)가 그날 체결되지 않고
// position_closed 로 남음을 고정함(닫힌 포지션을 추가분으로 다시 여는 것을 막음).
func TestPendingAddAfterStopIsDropped(t *testing.T) {
	w := krWorld(t, dspec{"1050", "1060", "990", "1050", "1000"})
	d := w.sc.days
	l, _ := w.run(t, 299, 300, false)
	b := &l.Accounts[1]
	b.Orders = append(b.Orders, Order{Market: MarketKR, Symbol: "S", Sector: "C26", Side: SideBuy, Kind: OrderLimit, Budget: "300000", Limit: "1040", Leg: 2, SignalDate: d[300]})
	w.byDay[d[301]]["S"] = map[string]Bar{"10:30": {Open: "900", High: "900", Low: "800", Close: "850", Volume: "100"}} // 손절가 875 아래
	l, log, err := AdvanceDay(l, w.sc.input(d[301], w.candA, w.candB), w.fills(t, d[301], false))
	if err != nil {
		t.Fatal(err)
	}
	var kinds []string
	for _, tr := range log.Trades[AccountB] {
		kinds = append(kinds, tr.Kind)
	}
	if jsonOf(t, kinds) != jsonOf(t, []string{TradeStop}) {
		t.Errorf("B trades %v, want stop only", kinds)
	}
	if _, held := l.Accounts[1].position(MarketKR, "S"); held {
		t.Errorf("leg 2 reopened a stopped position")
	}
	found := false
	for _, e := range log.Events {
		found = found || e.Account == AccountB && e.Symbol == "S" && e.Kind == EventHeld && e.Reason == "position_closed"
	}
	if !found {
		t.Errorf("no position_closed event: %+v", log.Events)
	}
}

// TestWorsenedComparesWithPreviousRegime 는 newDayCtx 의 「악화」 판정이 직전 신호일 국면보다 나빠진 날에만 참임을 고정함
// (design D7, Manager 독립 검증 생존 변이 `>`→`>=`). 국면이 같거나 나아진 날은 (a) 레인 A 축소 매도 주문이 없고
// (b) 레인 B 신규 진입이 막히지 않음. 나빠진 날(대조군)은 둘 다 일어남.
// 레인 A 계좌는 현금 150,000 · X 900,000 · Y 1,100,000 (노출 93%) — 공격 90%·방어 50% 어느 상한으로 악화해도 줄일 몫이 있음.
func TestWorsenedComparesWithPreviousRegime(t *testing.T) {
	days := tradingDays(t, "2025-01-01", 300)
	flat := func(p string) []dspec {
		out := make([]dspec, 300)
		for i := range out {
			out[i] = flatSpec(p, "1000")
		}
		return out
	}
	falling := make([]dspec, 300) // 종가가 20일선·200일선 모두 아래 → 방어
	for i := range falling {
		falling[i] = flatSpec(fmt.Sprint(2300-i), "1")
	}
	daily := map[string][]DailyBar{
		"X": dailyFor(t, MarketKR, days, flat("900")),
		"Y": dailyFor(t, MarketKR, days, flat("1100")),
		"N": dailyFor(t, MarketKR, days, laneBBase(300)),
	}
	pos := func(sym, sector string) Position {
		return withStopPct(Position{Market: MarketKR, Symbol: sym, Sector: sector, Qty: "1000", AvgPrice: "1000.0000", Invested: "0", LastBuyPrice: "1000", LastBuyQty: "1000", Tranche: 1}, 12)
	}
	cases := []struct {
		name      string
		index     []dspec
		prev, now string
		worse     bool
	}{
		{"same offense", risingIndex(300), RegimeOffense, RegimeOffense, false},
		{"improved from neutral", risingIndex(300), RegimeNeutral, RegimeOffense, false},
		{"improved from defense", risingIndex(300), RegimeDefense, RegimeOffense, false},
		{"same defense", falling, RegimeDefense, RegimeDefense, false},
		{"worsened control", falling, RegimeOffense, RegimeDefense, true},
	}
	for _, cs := range cases {
		sc := scenario{m: MarketKR, days: days, index: dailyFor(t, MarketKR, days, cs.index), daily: daily}
		c, err := newDayCtx(sc.input(days[299], nil, []CandidateB{candB("N", "0.9")}), RegimeResult{Regime: cs.prev})
		if err != nil {
			t.Fatal(err)
		}
		if c.regime.Regime != cs.now {
			t.Fatalf("%s: regime %s, want %s", cs.name, c.regime.Regime, cs.now)
		}
		a := NewLedger().Accounts[0]
		a.Cash[MarketKR] = "150000"
		a.Positions = []Position{pos("X", "C26"), pos("Y", "C27")}
		if err := a.laneASignals(c, evalLaneA(c), &DayLog{Trades: map[string][]Trade{}}); err != nil {
			t.Fatal(err)
		}
		reduce := 0
		for _, o := range a.Orders {
			if o.Reason == "regime_reduce" {
				reduce++
			}
		}
		if (reduce > 0) != cs.worse {
			t.Errorf("%s: lane A reduce orders %+v, want reduce=%v", cs.name, a.Orders, cs.worse)
		}
		b := NewLedger().Accounts[1]
		log := DayLog{Trades: map[string][]Trade{}}
		if err := b.laneBSignals(c, evalLaneB(c), &log); err != nil {
			t.Fatal(err)
		}
		ordered := len(b.Orders) == 1 && b.Orders[0].Symbol == "N" && b.Orders[0].Leg == 1
		ne := eventsOf([]DayLog{log}, EventNotHeld) // V4: 악화일 B 에 regime_reduce 한 줄이 더 남음(빈 계좌라 정정 0)
		blocked := len(ne) == 1 && ne[0].Reason == "regime_worsened"
		if ordered == cs.worse || blocked != cs.worse {
			t.Errorf("%s: lane B orders %+v events %+v, want blocked=%v", cs.name, b.Orders, log.Events, cs.worse)
		}
	}
}

// TestPlaceBuyHoldReasons 는 체결 시점 매수를 하지 않는 네 갈래를 고정함(Manager 독립 검증 2번):
// 물타기 현금 바닥 전부-아니면-없음, 평가 가격 없는 보유 종목(equity_unavailable), 상한 몫이 한 주 값보다 작음(qty_zero:<상한>),
// 신규 진입 뒤 분봉 없음(진입일 exit_unavailable).
func TestPlaceBuyHoldReasons(t *testing.T) {
	c := &dayCtx{in: DayInput{Market: MarketKR, Date: "2026-02-25"}}
	offense := RegimeResult{Regime: RegimeOffense}
	entry := Order{Market: MarketKR, Symbol: "S", Sector: "C26", Side: SideBuy, Kind: OrderEntry, Budget: "800000", New: true, Tranche: 1, ATR: "50", High52: "1272", SignalDate: "2026-02-24"}
	filled := Outcome{Status: StatusFilled, Label: "09:35", Price: "1270"}
	onlyEvent := func(name string, log DayLog, kind, reason string) {
		t.Helper()
		if e := log.Events; len(e) != 1 || e[0].Kind != kind || e[0].Reason != reason {
			t.Errorf("%s: events %+v, want one %s %s", name, e, kind, reason)
		}
	}

	t.Run("averaging cash floor all or nothing", func(t *testing.T) {
		// 현금 500,000 · S 1주(1,000) · Z 510,012 → 총자산 1,011,012, 현금 바닥 여유 297,797.6.
		// 물타기 500주 × 595 = 297,500: 상한 몫(수수료율로 나눈 297,500.09)은 통과하지만 반올림 수수료 298 을 더하면 297,798 > 297,797.6.
		// 줄여서 499주를 사면 통과하므로, 고정 수량 물타기가 줄이지 않고 하지 않음을 잼.
		b := NewLedger().Accounts[1]
		b.Cash[MarketKR] = "500000"
		leg := func(sym, sector, qty string) Position {
			return withStopPct(Position{Market: MarketKR, Symbol: sym, Sector: sector, Qty: qty, AvgPrice: "1000.0000", Invested: "0", LastBuyPrice: "1000", LastBuyQty: qty,
				Legs: 1, LastLegPrice: "1000", LastLegDate: "2026-02-18"}, 15)
		}
		b.Positions = []Position{leg("S", "C26", "1"), leg("Z", "C27", "1000")}
		marks := map[string]*big.Rat{"S": ratio("1000"), "Z": ratio("510.012")}
		bk, ok := b.book(MarketKR, marks)
		if !ok {
			t.Fatal("book")
		}
		room, binding, err := buyRoom(MarketKR, bk, b.cash(MarketKR), "C26", "S", ratio(RegimeCap(RegimeOffense)), nil)
		if err != nil || binding != "cash_floor" || room.Cmp(ratio("297500")) < 0 {
			t.Fatalf("fixture: room %v binding %s err %v, want cash_floor room ≥ 297500", room, binding, err)
		}
		avg := Order{Market: MarketKR, Symbol: "S", Sector: "C26", Side: SideBuy, Kind: OrderLimit, Qty: "500", Limit: "595", AveragingTranche: 1, SignalDate: "2026-02-24"}
		log := DayLog{Trades: map[string][]Trade{}}
		if _, err := b.placeBuy(c, avg, Outcome{Status: StatusFilled, Label: "10:00", Price: "595"}, ratio("1"), marks, offense, &log); err != nil {
			t.Fatal(err)
		}
		if len(log.Trades[AccountB]) != 0 || b.Cash[MarketKR] != "500000" || b.Positions[0].Tranches != 0 {
			t.Errorf("averaging under the fee-rounded cash floor traded: %+v cash %s", log.Trades[AccountB], b.Cash[MarketKR])
		}
		onlyEvent("averaging", log, EventHeld, "averaging_cash_floor")
	})

	t.Run("equity unavailable buys nothing", func(t *testing.T) {
		// 사용자 4번 「미확정 상태에서는 신규 주문 금지」: 오류 없이 지나가는 남은 경로(placeBuy 의 equity_unavailable)에서
		// 신규 · 레그 · 물타기 · 차수 매수가 모두 0 임을 고정함(평가 가격 없는 보유 종목 X).
		for _, cs := range []struct {
			name string
			acct int
			o    Order
		}{
			{"new entry", 0, entry},
			{"A tranche 2", 0, Order{Market: MarketKR, Symbol: "X", Sector: "C27", Side: SideBuy, Kind: OrderEntry, Budget: "100000", Tranche: 2, SignalDate: "2026-02-24"}},
			{"B leg 2", 1, Order{Market: MarketKR, Symbol: "X", Sector: "C27", Side: SideBuy, Kind: OrderLimit, Budget: "100000", Limit: "1270", Leg: 2, SignalDate: "2026-02-24"}},
			{"B averaging", 1, Order{Market: MarketKR, Symbol: "X", Sector: "C27", Side: SideBuy, Kind: OrderLimit, Qty: "10", Limit: "1270", AveragingTranche: 1, SignalDate: "2026-02-24"}},
		} {
			a := NewLedger().Accounts[cs.acct]
			a.Positions = []Position{withStopPct(Position{Market: MarketKR, Symbol: "X", Sector: "C27", Qty: "10", AvgPrice: "1000.0000", Invested: "10000", LastBuyPrice: "1000", LastBuyQty: "10", Tranche: 1,
				Legs: 1, LastLegPrice: "1000", LastLegDate: "2026-02-18"}, 12)}
			log := DayLog{Trades: map[string][]Trade{}}
			bought, err := a.placeBuy(c, cs.o, filled, ratio("1"), map[string]*big.Rat{}, offense, &log)
			if err != nil {
				t.Fatal(err)
			}
			if bought || len(log.Trades[a.ID]) != 0 || a.HoldCounts["KR:equity_unavailable"] != 1 {
				t.Errorf("%s: bought %v trades %+v hold counts %v", cs.name, bought, log.Trades[a.ID], a.HoldCounts)
			}
			onlyEvent(cs.name, log, EventHeld, "equity_unavailable")
		}
	})

	t.Run("qty zero names the binding cap", func(t *testing.T) {
		// 현금 100 → 종목 40% 몫 40 < 1270 → 0주.
		a := NewLedger().Accounts[0]
		a.Cash[MarketKR] = "100"
		log := DayLog{Trades: map[string][]Trade{}}
		if _, err := a.placeBuy(c, entry, filled, ratio("1"), map[string]*big.Rat{}, offense, &log); err != nil {
			t.Fatal(err)
		}
		if len(log.Trades[AccountA]) != 0 || len(a.Positions) != 0 || a.Cash[MarketKR] != "100" {
			t.Errorf("zero quantity traded: %+v positions %+v", log.Trades[AccountA], a.Positions)
		}
		onlyEvent("qty zero", log, EventHeld, "qty_zero:stock_cap")
	})

	t.Run("entry day exit unavailable", func(t *testing.T) {
		// 진입은 체결됐지만 그 종목 분봉 조회가 판정 불가 → 진입 뒤 청산 판정 불가(exit_unavailable)를 남김.
		a := NewLedger().Accounts[0]
		a.Orders = []Order{entry}
		log := DayLog{Trades: map[string][]Trade{}}
		fills := stubFills{entry: filled, open: Outcome{Status: StatusOK, Price: "1270"}, why: ReasonMinuteUnavailable}
		if err := a.fillDay(c, fills, map[string]*big.Rat{}, offense, GapResult{Status: StatusOK, Open: "2500", Current: "2500"}, &log); err != nil {
			t.Fatal(err)
		}
		if ts := log.Trades[AccountA]; len(ts) != 1 || ts[0].Kind != TradeEntry {
			t.Errorf("trades %+v, want the entry only", ts)
		}
		onlyEvent("exit unavailable", log, EventExitUnavailable, ReasonMinuteUnavailable)
		if a.HoldCounts["KR:"+ReasonMinuteUnavailable] != 1 {
			t.Errorf("hold counts %v", a.HoldCounts)
		}
	})
}

// TestDailyDefectScope 는 일봉 해석 결함의 범위를 고정함(Manager 독립 검증 3번 채택):
// 어느 계좌도 보유하지 않고 대기 주문도 없는 종목의 결함은 그 종목만 판정 불가(daily_invalid)로 내리고 단계는 계속 감.
// 보유 종목·대기 주문 종목의 결함은 하드 오류(조용히 틀린 상태로 전진하지 않음).
func TestDailyDefectScope(t *testing.T) {
	w := krWorld(t, dspec{"1050", "1060", "990", "1050", "1000"})
	d := w.sc.days
	broken := dailyFor(t, MarketKR, d[:1], []dspec{{"0", "1", "0", "0", "1"}})
	with := func(day int, sym string, bars []DailyBar, extraA ...CandidateA) DayInput {
		in := w.sc.input(d[day], append(append([]CandidateA{}, w.candA...), extraA...), w.candB)
		daily := map[string][]DailyBar{}
		for k, v := range in.Daily {
			daily[k] = v
		}
		daily[sym] = bars
		in.Daily = daily
		return in
	}
	flatQ := make([]dspec, 300)
	for i := range flatQ {
		flatQ[i] = flatSpec("1000", "1000")
	}
	clean, cleanLog, err := AdvanceDay(NewLedger(), with(299, "Q", dailyFor(t, MarketKR, d[:300], flatQ), candA("Q")), w.fills(t, d[299], false))
	if err != nil {
		t.Fatal(err)
	}
	bad, badLog, err := AdvanceDay(NewLedger(), with(299, "Q", broken, candA("Q")), w.fills(t, d[299], false))
	if err != nil {
		t.Fatalf("non-held defect stopped the day: %v", err)
	}
	if q := sigOf(t, badLog.Signals, "Q"); q.Pass || q.Reason != "daily_invalid" {
		t.Errorf("Q signal = %+v, want daily_invalid", q)
	}
	if q := sigOf(t, cleanLog.Signals, "Q"); q.Reason == "daily_invalid" {
		t.Errorf("clean Q signal = %+v", q)
	}
	others := func(sigs []CandidateSignal) []CandidateSignal {
		var out []CandidateSignal
		for _, s := range sigs {
			if s.Symbol != "Q" {
				out = append(out, s)
			}
		}
		return out
	}
	if o := others(badLog.Signals); len(o) != 2 || jsonOf(t, o) != jsonOf(t, others(cleanLog.Signals)) {
		t.Errorf("other signals differ:\n%s\n%s", jsonOf(t, o), jsonOf(t, others(cleanLog.Signals)))
	}
	if jsonOf(t, bad) != jsonOf(t, clean) {
		t.Errorf("ledger differs:\n%s\n%s", jsonOf(t, bad), jsonOf(t, clean))
	}
	ev := eventsOf([]DayLog{badLog}, EventSignalUnavailable)
	if len(ev) != 1 || ev[0].Symbol != "Q" || ev[0].Reason != "daily_invalid" || !strings.Contains(ev[0].Detail, "price must be positive") {
		t.Errorf("events = %+v, want one Q daily_invalid with the parse error as detail", ev)
	}

	// 대기 매수 주문 종목: 신호일 뒤 A 가 P 진입 주문을 들고 있음(보유는 아님).
	pending, _ := w.run(t, 299, 299, false)
	if len(pending.Accounts[0].Orders) != 1 || pending.Accounts[0].Orders[0].Symbol != "P" || len(pending.Accounts[0].Positions) != 0 {
		t.Fatalf("fixture: A orders %+v positions %+v", pending.Accounts[0].Orders, pending.Accounts[0].Positions)
	}
	// 보유 종목: 체결일 뒤 A 가 P 를, B 가 S 를 보유.
	held, _ := w.run(t, 299, 300, false)
	for _, cs := range []struct {
		name string
		l    Ledger
		day  int
	}{{"pending order", pending, 300}, {"held", held, 301}} {
		f := w.fills(t, d[cs.day], false)
		// D−1 이하 결함: 체결 단계가 평가 가격을 만들 때 하드 오류.
		if _, _, err := FillPhase(cs.l, with(cs.day, "P", broken), f); err == nil || !strings.Contains(err.Error(), "daily P") {
			t.Errorf("%s: fill phase P defect err = %v, want hard error", cs.name, err)
		}
		// D 봉만 결함: 체결 단계는 D 봉을 안 쓰므로 통과하고, 신호 단계가 하드 오류.
		dBad := append(append([]DailyBar{}, w.sc.daily["P"][:cs.day]...), dailyFor(t, MarketKR, d[cs.day:cs.day+1], []dspec{{"0", "1", "0", "0", "1"}})...)
		in := with(cs.day, "P", dBad)
		mid, _, err := FillPhase(cs.l, in, f)
		if err != nil {
			t.Fatalf("%s: D-bar-only defect stopped the fill phase: %v", cs.name, err)
		}
		if _, _, err := SignalPhase(mid, in); err == nil || !strings.Contains(err.Error(), "daily P") {
			t.Errorf("%s: signal phase P defect err = %v, want hard error", cs.name, err)
		}
	}
}
