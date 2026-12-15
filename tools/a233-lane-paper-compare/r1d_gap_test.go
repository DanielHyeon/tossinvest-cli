package main

// r1d_gap_test.go 는 로트 D ①(외부 리뷰 3번 — 사람 회신 2026-12-15 「a233 회신 — 로트 D 승인」)의 시험임.
// 그날 개장 시각이 진입 시각(KR 09:35 · US 10:00 ET) 이후인 지연 개장일에는 진입 시각까지 정규장 봉이 있을 수 없으므로,
// 갭 · 진입가 · 종목 시가 판정이 빈 값을 「정상」 으로 돌려주지 않고 판정 불가(open_delayed)로 끝나야 함.
// 사유 글자는 상수가 아니라 글자 그대로 적음 — 상수 값이 바뀌어도 시험이 잡게 함. 날짜 · 가격은 전부 지어낸 값임.

import (
	"fmt"
	"strings"
	"testing"
)

// r1dLabels 는 현지 「시:분」 이름표를 from 분부터 to 분까지(양끝 포함) 만듦.
func r1dLabels(from, to int) []string {
	var out []string
	for m := from; m <= to; m++ {
		out = append(out, fmt.Sprintf("%02d:%02d", m/60, m%60))
	}
	return out
}

// r1dCal 은 개장 · 폐장 시각을 준 하루 달력 입력임.
func r1dCal(m Market, day, open, close string) SessionDay {
	return SessionDay{Market: m, Day: day, Open: open, Close: close}
}

// r1dSessionBars 는 그날 정규장 이름표 전부((개장, 폐장+동시호가])를 price 로 채운 분봉임(거래량 10 — 실제 체결 봉).
func r1dSessionBars(t *testing.T, cal SessionDay, price string) []Bar {
	t.Helper()
	s, err := cal.session()
	if err != nil {
		t.Fatal(err)
	}
	return dayBars(t, cal.Market, cal.Day, r1dLabels(s.open+1, s.close), price, "10", nil)
}

// TestR1dOpenDelayedMinuteFunctions 는 진입 시각을 읽는 분봉 함수 넷이 지연 개장일에 open_delayed 로 끝남을 고정함.
// KR 10:00 개장(엄격히 뒤) · KR 09:35 개장(같은 시각 — 09:35 이름표는 장 전 1분이라 진입 봉이 없음) · US 10:00 ET 개장(같은 시각),
// 그리고 봉이 하나도 없는 지연 개장일. 대조군: 진입 시각 1분 전 개장(KR 09:34 · US 09:59)은 지금과 같은 정상 판정.
func TestR1dOpenDelayedMinuteFunctions(t *testing.T) {
	const kday, uday = "2027-01-04", "2027-01-04"
	delayed := []struct {
		name  string
		cal   SessionDay
		empty bool
		label string // EntryPrice 보류의 이름표(진입 시각 그대로)
	}{
		{"KR open 10:00", r1dCal(MarketKR, kday, "10:00", "15:30"), false, "09:35"},
		{"KR open 09:35 (= entry)", r1dCal(MarketKR, kday, "09:35", "15:30"), false, "09:35"},
		{"KR open 10:00 no bars", r1dCal(MarketKR, kday, "10:00", "15:30"), true, "09:35"},
		{"US open 10:00 (= entry)", r1dCal(MarketUS, uday, "10:00", "16:00"), false, "10:00"},
	}
	for _, c := range delayed {
		var bars []Bar
		if !c.empty {
			bars = r1dSessionBars(t, c.cal, "1000")
		}
		e, err := EntryPrice(c.cal, bars)
		if err != nil || e != (Outcome{Status: "held", Reason: "open_delayed", Label: c.label}) {
			t.Errorf("%s: EntryPrice = %+v · %v, want held · open_delayed · %s", c.name, e, err, c.label)
		}
		o, err := SessionOpen(c.cal, bars)
		if err != nil || o != (Outcome{Status: "unavailable", Reason: "open_delayed"}) {
			t.Errorf("%s: SessionOpen = %+v · %v, want unavailable · open_delayed", c.name, o, err)
		}
		var g GapResult
		if c.cal.Market == MarketKR {
			g, err = KRIndexGap(c.cal, bars)
		} else {
			g, err = USProxyGap(c.cal, bars)
		}
		if err != nil || g.Status != "unavailable" || g.Reason != "open_delayed" || g.Open != "" || g.Current != "" || g.AlphaMin != nil || g.BetaMin != nil {
			t.Errorf("%s: gap = %+v · %v, want unavailable · open_delayed (no prices, no offsets)", c.name, g, err)
		}
	}
	// 대조군 — 진입 시각 1분 전 개장: 진입 시각 이름표 봉이 정규장 첫 봉이라 지금과 같은 정상 판정.
	kr := r1dCal(MarketKR, kday, "09:34", "15:30")
	kb := r1dSessionBars(t, kr, "1000")
	if e, err := EntryPrice(kr, kb); err != nil || e != (Outcome{Status: "filled", Label: "09:35", Price: "1000"}) {
		t.Errorf("KR open 09:34: EntryPrice = %+v · %v, want filled 09:35 @1000", e, err)
	}
	if o, err := SessionOpen(kr, kb); err != nil || o != (Outcome{Status: "ok", Label: "09:35", Price: "1000"}) {
		t.Errorf("KR open 09:34: SessionOpen = %+v · %v, want ok 09:35 @1000", o, err)
	}
	if g, err := KRIndexGap(kr, kb); err != nil || g != (GapResult{Status: "ok", OpenLabel: "09:35", Open: "1000", CurrentLabel: "09:35", Current: "1000"}) {
		t.Errorf("KR open 09:34: KRIndexGap = %+v · %v, want ok 09:35 → 09:35", g, err)
	}
	us := r1dCal(MarketUS, uday, "09:59", "16:00")
	ub := r1dSessionBars(t, us, "50")
	if e, err := EntryPrice(us, ub); err != nil || e != (Outcome{Status: "filled", Label: "10:00", Price: "50"}) {
		t.Errorf("US open 09:59: EntryPrice = %+v · %v, want filled 10:00 @50", e, err)
	}
	if o, err := SessionOpen(us, ub); err != nil || o != (Outcome{Status: "ok", Label: "10:00", Price: "50"}) {
		t.Errorf("US open 09:59: SessionOpen = %+v · %v, want ok 10:00 @50", o, err)
	}
	g, err := USProxyGap(us, ub)
	if err != nil || g.Status != "ok" || g.Open != "50" || g.Current != "50" || g.AlphaMin == nil || *g.AlphaMin != 1 || g.BetaMin == nil || *g.BetaMin != 0 {
		t.Errorf("US open 09:59: USProxyGap = %+v · %v, want ok α 1 · β 0", g, err)
	}
}

// TestR1dGapOKNeverEmpty 는 어떤 갭 함수도 StatusOK 에 빈 시가 · 현재가를 돌려주지 않음을 고정함 — 개장 시각을 1분씩 옮기며
// (KR 08:00 ~ 10:30, US 09:00 ~ 10:30) 정규장 봉 전부 · 7분마다 하나 · 진입 시각 뒤만, 세 모양으로 잼.
// 지연 개장(개장 ≥ 진입 시각)이면 늘 open_delayed, 아니면 OK 일 때 네 칸(이름표 둘 · 가격 둘)이 다 차 있어야 함.
func TestR1dGapOKNeverEmpty(t *testing.T) {
	for _, m := range []Market{MarketKR, MarketUS} {
		from, to, close := 8*60, 10*60+30, "15:30"
		if m == MarketUS {
			from, close = 9*60, "16:00"
		}
		entry := markets[m].entry
		okSeen := 0
		for open := from; open <= to; open++ {
			cal := r1dCal(m, "2027-01-05", fmt.Sprintf("%02d:%02d", open/60, open%60), close)
			full := r1dSessionBars(t, cal, "1000")
			var sparse, late []Bar
			for i, b := range full {
				if i%7 == 0 {
					sparse = append(sparse, b)
				}
				if i >= entry-open {
					late = append(late, b) // 진입 시각 뒤 봉만(정규장 첫 봉 = open+1 이므로 색인 entry−open 부터가 진입 시각 뒤)
				}
			}
			for _, sh := range []struct {
				name string
				bars []Bar
			}{{"full", full}, {"sparse", sparse}, {"late", late}} {
				name, bars := sh.name, sh.bars
				var g GapResult
				var err error
				if m == MarketKR {
					g, err = KRIndexGap(cal, bars)
				} else {
					g, err = USProxyGap(cal, bars)
				}
				if err != nil {
					t.Fatalf("%s open %s %s: %v", m, cal.Open, name, err)
				}
				if open >= entry && (g.Status != "unavailable" || g.Reason != "open_delayed") {
					t.Errorf("%s open %s %s: %+v, want unavailable · open_delayed", m, cal.Open, name, g)
				}
				if g.Status == "ok" {
					okSeen++
					if g.Open == "" || g.Current == "" || g.OpenLabel == "" || g.CurrentLabel == "" {
						t.Errorf("%s open %s %s: StatusOK with an empty field %+v", m, cal.Open, name, g)
					}
				}
			}
		}
		if okSeen == 0 {
			t.Errorf("%s: no StatusOK case at all — the sweep never reached the OK branch", m)
		}
	}
}

// TestR1dLimitFillDelayedOpenIsCurrentBehaviour 는 레인 B 지정가(LimitFill)의 지연 개장일 「지금 행동」 을 고정만 함(바꾸지 않음 —
// 바꾸면 판정이 바뀜, 브리프 ① 2): 진입 시각 봉이 없어도 개장 뒤 실제 체결 봉에서 저가 ≤ 지정가면 그 봉에서 지정가에 체결, 안 닿으면 소멸.
func TestR1dLimitFillDelayedOpenIsCurrentBehaviour(t *testing.T) {
	cal := r1dCal(MarketKR, "2027-01-04", "10:00", "15:30")
	bars := r1dSessionBars(t, cal, "1000")
	if o, err := LimitFill(cal, bars, "1000"); err != nil || o != (Outcome{Status: "filled", Label: "10:01", Price: "1000"}) {
		t.Errorf("limit 1000 = %+v · %v, want filled at the first bar after the delayed open (10:01 @ limit)", o, err)
	}
	if o, err := LimitFill(cal, bars, "999"); err != nil || o != (Outcome{Status: "expired", Reason: "limit_not_reached"}) {
		t.Errorf("limit 999 = %+v · %v, want expired · limit_not_reached", o, err)
	}
}

// TestR1dDelayedOpenFillPhase 는 지연 개장일 체결 단계 종단 시험임(브리프 ① 5): 달력 개장 10:00 · 대기 중 레인 A 신규 매수 P 1 ·
// 손절에 닿는 보유 X 1(계좌 A, 평단 2000 · 손절 12% → 손절가 1760, 10:05 봉 저가 1700).
// 단계가 오류 없이 끝나고, P 매수는 open_delayed 로 보류 · 갭은 「미적용 — index:open_delayed」, X 손절은 10:05 에 1760 으로 체결되어 원장에서 빠짐.
func TestR1dDelayedOpenFillPhase(t *testing.T) {
	b := newFillBench(t)
	b.stock("P", "1270", "1270", nil)
	b.stock("X", "2000", "2000", nil)
	a := &b.l.Accounts[0]
	a.Positions = []Position{withStopPct(Position{Market: MarketKR, Symbol: "X", Sector: "C27", Qty: "100", AvgPrice: "2000.0000", Invested: "200000", LastBuyPrice: "2000", LastBuyQty: "100", Target: "2400", Tranche: 1}, 12)}
	a.Orders = []Order{{Market: MarketKR, Symbol: "P", Sector: "C26", Side: SideBuy, Kind: OrderEntry, Budget: "800000", New: true, Tranche: 1, ATR: "50", High52: "1400", SignalDate: b.days[0]}}
	d := b.days[1]
	cal := r1dCal(MarketKR, d, "10:00", "15:30")
	labels := r1dLabels(10*60+1, 15*60+31)
	stocks := map[string][]Bar{
		"P": dayBars(t, MarketKR, d, labels, "1270", "100", nil),
		"X": dayBars(t, MarketKR, d, labels, "2000", "100", map[string]Bar{"10:05": {Open: "1990", High: "1990", Low: "1700", Close: "1750", Volume: "100"}}),
	}
	in := DayInput{Market: MarketKR, Date: d, TradingDays: b.days, Daily: b.daily}
	l, log, err := FillPhase(b.l, in, MinuteFills{Cal: &cal, Index: dayBars(t, MarketKR, d, labels, "2500", "100", nil), Stocks: stocks})
	if err != nil {
		t.Fatalf("delayed-open fill phase failed: %v", err)
	}
	var held, gap []string
	for _, e := range log.Events {
		switch e.Kind {
		case EventHeld:
			held = append(held, e.Account+" "+e.Symbol+" "+e.Reason)
		case EventGapNotApplied:
			gap = append(gap, e.Account+" "+e.Symbol+" "+e.Reason+" "+e.Detail)
		}
	}
	if got := strings.Join(held, ","); got != "A P open_delayed" {
		t.Errorf("held events %q, want A P open_delayed", got)
	}
	if got := strings.Join(gap, ","); got != "A P index:open_delayed "+DetailGapNotApplied {
		t.Errorf("gap events %q, want A P index:open_delayed", got)
	}
	if got := strings.Join(bTrades(log.Trades[AccountA]), ","); got != "10:05 X stop 100@1760 " {
		t.Errorf("A trades %q, want the X stop at 10:05 @1760", got)
	}
	if acc := l.Accounts[0]; len(acc.Positions) != 0 || len(acc.Orders) != 0 || acc.HoldCounts["KR:open_delayed"] != 1 {
		t.Errorf("account A after the day: positions %+v orders %+v hold counts %v, want no position · no order · KR:open_delayed 1", acc.Positions, acc.Orders, acc.HoldCounts)
	}
}

// TestR1dReportOpenDelayedLine 는 리포트 머리의 「개장 지연(open_delayed)」 줄을 고정함: 시장별 레인 A 건수, 0건이어도 냄,
// 「진입 보류(entry_minute_missing)」 와 서로 다른 사유를 세지 않음. 줄에 B 칸이 없고 끝에 그 까닭이 붙음(Manager 결정 2026-12-15, r1d2 ⑤) —
// B 계좌의 open_delayed 보류는 생길 수 없으므로(레인 B 는 지정가) 지어내지 않음.
func TestR1dReportOpenDelayedLine(t *testing.T) {
	d0 := "2027-01-04"
	d1 := addDays(t, d0, 1)
	root := t.TempDir()
	writeSynth(t, root, MarketKR, d0, StageFills, synthStage{events: []Event{
		{Account: AccountA, Market: MarketKR, Symbol: "P", Kind: EventHeld, Reason: "open_delayed"},
		{Account: AccountBNoAvg, Market: MarketKR, Symbol: "R", Kind: EventHeld, Reason: ReasonEntryMinuteMissing},
		{Account: AccountA, Market: MarketKR, Symbol: "P", Kind: EventGapNotApplied, Reason: "index:open_delayed"}, // 보류가 아님 — 세지 않음
	}})
	writeSynth(t, root, MarketKR, d0, stageSignals, synthStage{})
	writeSynth(t, root, MarketKR, d1, StageFills, synthStage{events: []Event{
		{Account: AccountA, Market: MarketKR, Symbol: "S", Kind: EventHeld, Reason: "open_delayed"},
	}})
	writeSynth(t, root, MarketKR, d1, stageSignals, synthStage{})
	out, err := Report(root, d1)
	if err != nil {
		t.Fatal(err)
	}
	nr := "US " + reportNoRecord
	for _, w := range []string{
		"- 진입 보류(entry_minute_missing): KR A 0 · B 0 · B-noavg 1 · " + nr + "\n- 개장 지연(open_delayed): KR A 2 · " + nr + " " + reportOpenDelayedLaneB + "\n",
	} {
		if !strings.Contains(out, w) {
			t.Errorf("report lacks %q\n%s", w, out)
		}
	}
	// 줄에 B 칸이 없음(「B 0」 이 「B 는 영향 없음」 으로 읽히지 않게).
	for _, ln := range strings.Split(out, "\n") {
		if strings.HasPrefix(ln, "- 개장 지연(open_delayed):") && (strings.Contains(ln, "· B ") || strings.Contains(ln, "B-noavg")) {
			t.Errorf("open_delayed line carries a lane B count: %q", ln)
		}
	}
	// 0건이어도 줄이 나옴.
	root2 := t.TempDir()
	writeSynth(t, root2, MarketKR, d0, StageFills, synthStage{})
	writeSynth(t, root2, MarketKR, d0, stageSignals, synthStage{})
	out2, err := Report(root2, d0)
	if err != nil {
		t.Fatal(err)
	}
	if w := "- 개장 지연(open_delayed): KR A 0 · " + nr + " " + reportOpenDelayedLaneB + "\n"; !strings.Contains(out2, w) {
		t.Errorf("zero-count report lacks %q\n%s", w, out2)
	}
}
