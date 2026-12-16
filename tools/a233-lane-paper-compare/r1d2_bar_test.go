package main

import (
	"encoding/json"
	"strings"
	"testing"
)

// r1d2_bar_test.go 는 외부 리뷰 1번 「가」(사람 회신 D10 125 — 지연 손절)를 고정함: 네 가격 · 거래량이 다 읽힌 봉이라도 고가 < 저가 면 값 결함 —
// 그 봉의 어떤 값도 판정(체결가 · 지연 손절 기준가)에 안 쓰고, 보유 손절은 다음 「유효」 봉에서 처음부터 다시 잼(기존 결함 봉과 같은 길 — 기록 코드
// minute_invalid · delayed_stop 그대로). 그날 결함 봉 뒤로 유효 봉이 없이 끝나면 exit_unavailable · bar_malformed_no_valid_bar 한 건.
// 넓은 관계(저가 ≤ 시가 · 종가 ≤ 고가)는 넣지 않음 — 그 위반 봉은 지금처럼 정상 봉(ⓖ). 입력은 전부 지어낸 값.

// invBar 는 고가 < 저가 봉임(네 가격 · 거래량은 다 읽힘). 값은 판정에 쓰이면 드러나게 고름 — 저가 700 은 손절가 850 아래, 시가 600.
func invBar() Bar { return Bar{Open: "600", High: "690", Low: "700", Close: "650", Volume: "100"} }

// TestR1d2InvertedBarIsValueDefect 는 ⓐ · ⓒ 를 고정함: 고가 < 저가 봉의 저가가 손절가 아래여도 그 봉에서 손절이 안 서고(전에는 전량 손절 — RED),
// minute_invalid(dropped=1) 한 줄, 다음 유효 봉이 안 닿으면 표시가 풀리고 매도 없음 · 유효 봉 없음 사건 없음.
func TestR1d2InvertedBarIsValueDefect(t *testing.T) {
	b := newFillBench(t)
	b.stock("S", "1000", "1000", map[string]Bar{"10:00": invBar()})
	b.l.Accounts[1].Positions = []Position{bPosition("S", "100", "1000.0000")}
	l, log := b.run()
	if got := bTrades(log.Trades[AccountB]); len(got) != 0 {
		t.Errorf("B trades %v, want none — the inverted bar's low must not judge the stop", got)
	}
	if e := eventsOf([]DayLog{log}, EventMinuteInvalid); len(e) != 1 || e[0].Account != AccountB || e[0].Symbol != "S" || e[0].Detail != "dropped=1 first=10:00" {
		t.Errorf("minute_invalid events %+v, want one for B's S dropped=1 first=10:00", e)
	}
	if ps := l.Accounts[1].Positions; len(ps) != 1 || ps[0].Qty != "100" || ps[0].StopUnjudged {
		t.Errorf("positions %+v, want one with qty 100 and the mark cleared by the 10:01 valid bar", ps)
	}
	if e := eventsOf([]DayLog{log}, EventExitUnavailable); len(e) != 0 {
		t.Errorf("exit_unavailable events %+v, want none — a valid bar followed the defect", e)
	}
}

// TestR1d2InvertedBarDelayedStopOnNextValidBar 는 ⓑ 를 고정함: 다음 유효 봉이 손절가에 닿으면 그 봉에서 체결 · 사유 delayed_stop,
// 체결가는 그 유효 봉의 min(손절가, 시가) — 결함 봉의 시가 600 · 저가 700 은 체결가에도 기준가에도 안 들어감.
func TestR1d2InvertedBarDelayedStopOnNextValidBar(t *testing.T) {
	for _, cs := range []struct {
		name string
		next Bar
		want string
	}{
		{"open above stop fills at stop", Bar{Open: "900", High: "900", Low: "845", Close: "848", Volume: "100"}, "10:01 S stop 100@850 delayed_stop"},
		{"open below stop fills at that open", Bar{Open: "800", High: "800", Low: "790", Close: "795", Volume: "100"}, "10:01 S stop 100@800 delayed_stop"},
	} {
		b := newFillBench(t)
		b.stock("S", "1000", "1000", map[string]Bar{"10:00": invBar(), "10:01": cs.next})
		b.l.Accounts[1].Positions = []Position{bPosition("S", "100", "1000.0000")}
		_, log := b.run()
		if got := strings.Join(bTrades(log.Trades[AccountB]), ","); got != cs.want {
			t.Errorf("%s: B trades %q, want %q", cs.name, got, cs.want)
		}
		if ts := log.Trades[AccountB]; len(ts) == 1 && ts[0].Level != "850" {
			t.Errorf("%s: stop level %q, want the stored stop 850 (not a defect-bar value)", cs.name, ts[0].Level)
		}
	}
}

// TestR1d2InvertedBarSameAsExistingDefect 는 ⓓ 를 고정함: 고가 < 저가 봉이 진입 기준 봉 · 지정가 구간 · 지정가 기준 봉 · 지수 갭 구간 · 종목 갭 자리 ·
// 익절 봉 · 손절 봉이면 결과(원장 · 기록 전부)가 기존 값 결함 봉(시가 파싱 실패 badBar)과 바이트까지 같음.
func TestR1d2InvertedBarSameAsExistingDefect(t *testing.T) {
	entry := func(b *fillBench) {
		b.l.Accounts[0].Orders = []Order{{Market: MarketKR, Symbol: "P", Sector: "C26", Side: SideBuy, Kind: OrderEntry, Budget: "800000", New: true, Tranche: 1, ATR: "50", High52: "1400", SignalDate: b.days[0]}}
	}
	avg := func(b *fillBench) {
		b.l.Accounts[1].Positions = []Position{bPosition("S", "100", "1000.0000")}
		b.l.Accounts[1].Orders = []Order{{Market: MarketKR, Symbol: "S", Sector: "C26", Side: SideBuy, Kind: OrderLimit, Qty: "10", Limit: "990", AveragingTranche: 1, SignalDate: b.days[0]}}
	}
	scenes := []struct {
		name  string
		setup func(b *fillBench, bad Bar)
	}{
		{"entry reference bar 09:35", func(b *fillBench, bad Bar) { b.stock("P", "1270", "1270", map[string]Bar{"09:35": bad}); entry(b) }},
		{"limit range bar", func(b *fillBench, bad Bar) {
			b.stock("S", "1000", "1000", map[string]Bar{"10:00": bad, "10:30": {Open: "990", High: "990", Low: "985", Close: "988", Volume: "100"}})
			avg(b)
		}},
		{"limit reference bar 09:35", func(b *fillBench, bad Bar) {
			b.stock("S", "1000", "1000", map[string]Bar{"09:35": bad, "10:30": {Open: "990", High: "990", Low: "985", Close: "988", Volume: "100"}})
			avg(b)
		}},
		{"index gap bar", func(b *fillBench, bad Bar) {
			b.indexOv = map[string]Bar{"09:10": bad}
			b.stock("P", "1270", "1270", nil)
			entry(b)
		}},
		{"stock open bar 09:01", func(b *fillBench, bad Bar) {
			b.stock("P", "1270", "1270", map[string]Bar{"09:01": bad, "09:02": {Open: "1400", High: "1400", Low: "1270", Close: "1270", Volume: "100"}})
			entry(b)
		}},
		{"take-profit bar", func(b *fillBench, bad Bar) {
			b.stock("X", "1000", "1000", map[string]Bar{"10:00": bad, "10:01": {Open: "1100", High: "1210", Low: "1100", Close: "1200", Volume: "100"}})
			b.l.Accounts[0].Positions = []Position{withStopPct(Position{Market: MarketKR, Symbol: "X", Sector: "C27", Qty: "10", AvgPrice: "1000.0000", Invested: "10000", LastBuyPrice: "1000", LastBuyQty: "10", Target: "1200", Tranche: 1}, 12)}
		}},
		{"stop bar", func(b *fillBench, bad Bar) {
			b.stock("S", "1000", "1000", map[string]Bar{"10:00": bad, "10:01": {Open: "900", High: "900", Low: "840", Close: "845", Volume: "100"}})
			b.l.Accounts[1].Positions = []Position{bPosition("S", "100", "1000.0000")}
		}},
	}
	// 비교가 헛돌지 않게 결과에 minute_invalid(지수 갭 자리는 index:minute_invalid 사유)가 있어야 함. 익절 봉 꼴의 결함은 고가가 목표가 위(1300 ≥ 1200)인 고가 < 저가 봉 — 그 고가가 쓰이면 10:00 익절이 생겨 갈림.
	tpInv := Bar{Open: "1250", High: "1300", Low: "1310", Close: "1305", Volume: "100"}
	for _, sc := range scenes {
		inv := invBar()
		if sc.name == "take-profit bar" {
			inv = tpInv
		}
		run := func(bad Bar) string {
			b := newFillBench(t)
			sc.setup(b, bad)
			l, log := b.run()
			raw, err := json.Marshal(map[string]any{"ledger": l, "log": log})
			if err != nil {
				t.Fatal(err)
			}
			return string(raw)
		}
		old, got := run(badBar()), run(inv)
		if got != old {
			t.Errorf("%s: inverted bar result differs from the existing defect\n got  %s\n want %s", sc.name, got, old)
		}
		if !strings.Contains(got, "minute_invalid") {
			t.Errorf("%s: no minute_invalid in %s — the comparison would be vacuous", sc.name, got)
		}
	}
	// US 갭 프록시 구간의 결함도 같은 사유.
	day := "2026-12-04"
	bars := dayBars(t, MarketUS, day, []string{"09:31", "09:40", "10:00"}, "100", "100", map[string]Bar{"09:40": invBar(), "10:00": {Open: "95", High: "95", Low: "95", Close: "95", Volume: "100"}})
	if got, err := USProxyGap(StandardSession(MarketUS, day), bars); err != nil || got.Status != StatusUnavailable || got.Reason != ReasonMinuteInvalid {
		t.Errorf("USProxyGap = %+v %v, want unavailable minute_invalid", got, err)
	}
}

// TestR1d2NoValidBarAfterDefect 는 ⓔ 와 새 사건의 조건을 고정함: 보유 종목의 그날 마지막 봉(15:31)이 결함이면 exit_unavailable ·
// bar_malformed_no_valid_bar 가 그 계좌 · 종목에 한 건(보류 집계 KR:bar_malformed_no_valid_bar 1), 표시는 원장으로 넘어가 다음 거래일 첫 유효 봉에서 지연 손절.
// 결함 봉 뒤에 유효 봉이 있으면(첫 봉 결함 · 중간 결함 · 마지막 바로 앞 결함) 사건 없음. 그날 산 포지션은 산 뒤의 마지막 봉 결함이면 사건 하나,
// 사지 못한 종목(보유 아님)은 결함 봉이 있어도 사건 없음.
func TestR1d2NoValidBarAfterDefect(t *testing.T) {
	days := tradingDays(t, "2026-02-02", 3)
	l := NewLedger()
	l.Progress[MarketKR] = MarketProgress{Date: days[0], Stage: StageDone, Regime: RegimeResult{Regime: RegimeOffense}, LastJudged: RegimeResult{Regime: RegimeOffense}}
	l.Accounts[1].Positions = []Position{bPosition("S", "100", "1000.0000")}
	l.Accounts[2].Positions = []Position{bPosition("S", "100", "1000.0000")}
	daily := map[string][]DailyBar{"S": dailyFor(t, MarketKR, days[:2], []dspec{flatSpec("1000", "1000"), flatSpec("1000", "1000")})}
	in1 := DayInput{Market: MarketKR, Date: days[1], TradingDays: days, Daily: daily}
	stocks1 := map[string][]Bar{"S": minuteDay(t, MarketKR, days[1], "1000", map[string]Bar{"15:31": invBar()})}
	l1, log1, err := FillPhase(l, in1, fillsFor(MarketKR, days[1], minuteDay(t, MarketKR, days[1], "2500", nil), stocks1))
	if err != nil {
		t.Fatal(err)
	}
	e := eventsOf([]DayLog{log1}, EventExitUnavailable)
	if len(e) != 2 || e[0].Account != AccountB || e[1].Account != AccountBNoAvg {
		t.Fatalf("day 1 exit_unavailable %+v, want one each for B and B-noavg", e)
	}
	for _, x := range e {
		if x.Symbol != "S" || x.Reason != ReasonBarMalformedNoValidBar || x.Detail != "" {
			t.Errorf("event %+v, want S bar_malformed_no_valid_bar", x)
		}
	}
	if n := l1.Accounts[1].HoldCounts["KR:"+ReasonBarMalformedNoValidBar]; n != 1 {
		t.Errorf("B hold count %d, want 1", n)
	}
	if !l1.Accounts[1].Positions[0].StopUnjudged {
		t.Errorf("mark not carried: %+v", l1.Accounts[1].Positions[0])
	}
	pg := l1.Progress[MarketKR]
	pg.Stage = StageDone
	l1.Progress[MarketKR] = pg
	in2 := DayInput{Market: MarketKR, Date: days[2], TradingDays: days, Daily: daily}
	stocks2 := map[string][]Bar{"S": minuteDay(t, MarketKR, days[2], "1000", map[string]Bar{"09:01": {Open: "900", High: "900", Low: "840", Close: "845", Volume: "100"}})}
	_, log2, err := FillPhase(l1, in2, fillsFor(MarketKR, days[2], minuteDay(t, MarketKR, days[2], "2500", nil), stocks2))
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(bTrades(log2.Trades[AccountB]), ","); got != "09:01 S stop 100@850 delayed_stop" {
		t.Errorf("day 2 B trades %q, want the delayed stop at the first valid bar", got)
	}

	// 결함 봉 뒤에 유효 봉이 있으면 사건 없음 — 첫 봉 결함 · 중간 결함 · 마지막 바로 앞 결함(15:30, 15:31 유효).
	for _, lab := range []string{"09:01", "12:00", "15:30"} {
		b := newFillBench(t)
		b.stock("S", "1000", "1000", map[string]Bar{lab: invBar()})
		b.l.Accounts[1].Positions = []Position{bPosition("S", "100", "1000.0000")}
		_, log := b.run()
		if e := eventsOf([]DayLog{log}, EventExitUnavailable); len(e) != 0 {
			t.Errorf("defect at %s followed by valid bars: exit_unavailable %+v, want none", lab, e)
		}
		if e := eventsOf([]DayLog{log}, EventMinuteInvalid); len(e) != 1 {
			t.Errorf("defect at %s: minute_invalid %+v, want one", lab, e)
		}
	}
	// 그날 산 포지션의 마지막 봉 결함.
	b := newFillBench(t)
	b.stock("P", "1270", "1270", map[string]Bar{"15:31": invBar()})
	b.l.Accounts[0].Orders = []Order{{Market: MarketKR, Symbol: "P", Sector: "C26", Side: SideBuy, Kind: OrderEntry, Budget: "800000", New: true, Tranche: 1, ATR: "50", High52: "1400", SignalDate: b.days[0]}}
	l3, log3 := b.run()
	if len(l3.Accounts[0].Positions) != 1 {
		t.Fatalf("entry did not fill: %+v", l3.Accounts[0].Positions)
	}
	if e := eventsOf([]DayLog{log3}, EventExitUnavailable); len(e) != 1 || e[0].Account != AccountA || e[0].Reason != ReasonBarMalformedNoValidBar {
		t.Errorf("new position with a last-bar defect: exit_unavailable %+v, want one A bar_malformed_no_valid_bar", e)
	}
	// 사지 못한 종목(진입 기준 봉 결함 → 보류)은 보유가 아니므로 사건 없음.
	b4 := newFillBench(t)
	b4.stock("P", "1270", "1270", map[string]Bar{"09:01": invBar(), "09:35": invBar()})
	b4.l.Accounts[0].Orders = []Order{{Market: MarketKR, Symbol: "P", Sector: "C26", Side: SideBuy, Kind: OrderEntry, Budget: "800000", New: true, Tranche: 1, ATR: "50", High52: "1400", SignalDate: b4.days[0]}}
	_, log4 := b4.run()
	if e := eventsOf([]DayLog{log4}, EventExitUnavailable); len(e) != 0 {
		t.Errorf("not held (entry held on a defect reference bar): exit_unavailable %+v, want none", e)
	}
}

// TestR1d2EqualHighLowIsNotDefect 는 ⓕ 를 고정함: 고가 = 저가 봉은 정상 — 그 봉에서 손절(open 840 < 손절가 850 → 840).
func TestR1d2EqualHighLowIsNotDefect(t *testing.T) {
	b := newFillBench(t)
	b.stock("S", "1000", "1000", map[string]Bar{"10:00": {Open: "840", High: "840", Low: "840", Close: "840", Volume: "100"}})
	b.l.Accounts[1].Positions = []Position{bPosition("S", "100", "1000.0000")}
	_, log := b.run()
	if got := strings.Join(bTrades(log.Trades[AccountB]), ","); got != "10:00 S stop 100@840 " {
		t.Errorf("B trades %q, want a plain 10:00 stop at 840", got)
	}
	if e := eventsOf([]DayLog{log}, EventMinuteInvalid); len(e) != 0 {
		t.Errorf("minute_invalid %+v, want none for high = low", e)
	}
}

// TestR1d2WideRelationStaysNormal 는 ⓖ 를 고정함: 시가 · 종가가 고저 밖인 봉(넓은 관계 위반, 고가 ≥ 저가)은 지금처럼 정상 봉 —
// 넣지 않기로 한 검사(5.2 실측 뒤 판정)를 시험으로 고정함. 그 봉에서 손절이 섬.
func TestR1d2WideRelationStaysNormal(t *testing.T) {
	for _, cs := range []struct {
		name string
		bar  Bar
		want string
	}{
		{"open above high", Bar{Open: "900", High: "880", Low: "840", Close: "870", Volume: "100"}, "10:00 S stop 100@850 "},
		{"open below low", Bar{Open: "830", High: "880", Low: "840", Close: "870", Volume: "100"}, "10:00 S stop 100@830 "},
		{"close below low", Bar{Open: "860", High: "870", Low: "845", Close: "830", Volume: "100"}, "10:00 S stop 100@850 "},
		{"close above high", Bar{Open: "860", High: "870", Low: "845", Close: "880", Volume: "100"}, "10:00 S stop 100@850 "},
	} {
		b := newFillBench(t)
		b.stock("S", "1000", "1000", map[string]Bar{"10:00": cs.bar})
		b.l.Accounts[1].Positions = []Position{bPosition("S", "100", "1000.0000")}
		_, log := b.run()
		if got := strings.Join(bTrades(log.Trades[AccountB]), ","); got != cs.want {
			t.Errorf("%s: B trades %q, want %q", cs.name, got, cs.want)
		}
		if e := eventsOf([]DayLog{log}, EventMinuteInvalid); len(e) != 0 {
			t.Errorf("%s: minute_invalid %+v, want none", cs.name, e)
		}
	}
}

// TestR1d2PriceFieldDefects 는 가격 칸(시 · 고 · 저 · 종)마다 0 · 음수 · 빈 값 · NaN · Inf · 지수 표기가 값 결함(네 가격 nil)으로 감을 고정함 —
// 이 묶음은 생산 변경 없이 통과함(전에는 거래량 · 지정가 칸에만 시험이 있었음).
func TestR1d2PriceFieldDefects(t *testing.T) {
	day := "2026-12-04"
	for _, field := range []string{"open", "high", "low", "close"} {
		for _, v := range []string{"0", "-1", "", "NaN", "Inf", "1e3", "+Inf", "0.0"} {
			bar := Bar{Open: "1000", High: "1000", Low: "1000", Close: "1000", Volume: "100"}
			switch field {
			case "open":
				bar.Open = v
			case "high":
				bar.High = v
			case "low":
				bar.Low = v
			case "close":
				bar.Close = v
			}
			bars := dayBars(t, MarketKR, day, []string{"09:01"}, "1000", "100", map[string]Bar{"09:01": bar})
			_, rb, err := regular(StandardSession(MarketKR, day), bars)
			if err != nil {
				t.Fatalf("%s=%q: %v", field, v, err)
			}
			if len(rb) != 1 || rb[0].bad == nil || rb[0].open != nil || rb[0].high != nil || rb[0].low != nil || rb[0].close != nil {
				t.Errorf("%s=%q: bar %+v, want a value defect with no prices", field, v, rb)
			}
		}
	}
	// 고가 < 저가 도 같은 모양(네 가격 nil · 거래 표시 없음).
	bars := dayBars(t, MarketKR, day, []string{"09:01"}, "1000", "100", map[string]Bar{"09:01": invBar()})
	if _, rb, err := regular(StandardSession(MarketKR, day), bars); err != nil || len(rb) != 1 || rb[0].bad == nil || rb[0].low != nil || rb[0].traded {
		t.Errorf("inverted bar %+v %v, want a value defect with no prices", rb, err)
	}
}

// TestR1d2ReportDefectLine 는 리포트 「지연 손절 · 결함 봉」 줄의 셈을 고정함: 결함 봉 수는 시장 · 날 · 종목으로 한 번만(세 계좌가 같은 봉을 각자 적어도
// 부풀지 않음 — 사건 수가 아니라 dropped 값), 결함 봉이 나온 종목 목록, 지연 손절 건수, 유효 봉 없이 끝난 건수, 못 읽는 detail 은 0 이 아니라 셈 불가.
func TestR1d2ReportDefectLine(t *testing.T) {
	d0 := "2027-01-04"
	d1 := addDays(t, d0, 1)
	root := t.TempDir()
	delayed := sellTrade(MarketKR, "P", "0")
	delayed.Reason = TradeReasonDelayedStop
	inv := func(acc, sym, detail string) Event {
		return Event{Account: acc, Market: MarketKR, Symbol: sym, Kind: EventMinuteInvalid, Detail: detail}
	}
	writeSynth(t, root, MarketKR, d0, StageFills, synthStage{trades: map[string][]Trade{AccountB: {delayed}}, events: []Event{
		inv(AccountA, "P", "dropped=2 first=10:00"),
		inv(AccountB, "P", "dropped=2 first=10:00"),
		inv(AccountBNoAvg, "P", "dropped=2 first=10:00"),
		inv(AccountB, "Q", "dropped=1 first=15:31"),
		{Account: AccountB, Market: MarketKR, Symbol: "Q", Kind: EventExitUnavailable, Reason: ReasonBarMalformedNoValidBar},
	}})
	writeSynth(t, root, MarketKR, d0, stageSignals, synthStage{})
	writeSynth(t, root, MarketKR, d1, StageFills, synthStage{events: []Event{
		inv(AccountA, "P", "dropped=3 first=09:05"), // 다른 날 같은 종목 — 따로 셈
		inv(AccountA, "R", "garbled"),               // 못 읽음 — 셈 불가
	}})
	writeSynth(t, root, MarketKR, d1, stageSignals, synthStage{})
	out, err := Report(root, d1)
	if err != nil {
		t.Fatal(err)
	}
	nr := "US " + reportNoRecord
	want := "- 지연 손절 1건 (KR 1 · " + nr + ") — stop_delayed(기록 코드 delayed_stop) — " + reportDelayedStop +
		" · 결함 봉(bar_malformed — 기록 코드 minute_invalid, 시장 · 날 · 종목마다 한 번): KR 봉 6 · 종목 P, Q, R · 셈 불가 1건 · " + nr +
		" · 결함 봉 뒤 그날 유효 봉 없이 끝난 보유(bar_malformed_no_valid_bar): KR 계좌·종목·날 1건 · " + nr + "\n"
	if !strings.Contains(out, want) {
		t.Errorf("report lacks\n%q\n%s", want, out)
	}
	// 0건이어도 줄이 나옴(셈 불가는 0 이면 안 적음).
	root2 := t.TempDir()
	writeSynth(t, root2, MarketKR, d0, StageFills, synthStage{})
	writeSynth(t, root2, MarketKR, d0, stageSignals, synthStage{})
	out2, err := Report(root2, d0)
	if err != nil {
		t.Fatal(err)
	}
	want2 := "- 지연 손절 0건 (KR 0 · " + nr + ") — stop_delayed(기록 코드 delayed_stop) — " + reportDelayedStop +
		" · 결함 봉(bar_malformed — 기록 코드 minute_invalid, 시장 · 날 · 종목마다 한 번): KR 봉 0 · 종목 없음 · " + nr +
		" · 결함 봉 뒤 그날 유효 봉 없이 끝난 보유(bar_malformed_no_valid_bar): KR 계좌·종목·날 0건 · " + nr + "\n"
	if !strings.Contains(out2, want2) {
		t.Errorf("zero report lacks\n%q\n%s", want2, out2)
	}
}
