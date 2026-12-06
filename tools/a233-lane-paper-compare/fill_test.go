package main

import "testing"

// TestMinuteFillsCalendarAndMissing 는 실시간 체결 seam 이 달력 없음·휴장·조회 실패를 판정 불가로 돌려주고
// (일봉·직전 값으로 대신하지 않음), 받은 분봉은 정규장 실제 체결 봉만 시간 순서로 돌려줌을 고정함.
func TestMinuteFillsCalendarAndMissing(t *testing.T) {
	day := "2026-12-04"
	bars := minuteDay(t, MarketKR, day, "1000", map[string]Bar{"09:40": flatBar("", "500", "0")})
	stocks := map[string][]Bar{"S": newestFirst(bars, poisonBars(t, MarketKR, day, "1000", krPoison))}
	holiday := SessionDay{Market: MarketKR, Day: day, Open: "09:00", Close: "15:30", Holiday: true}
	cases := []struct {
		name string
		f    MinuteFills
		sym  string
		want string
	}{
		{"no calendar", MinuteFills{Stocks: stocks}, "S", ReasonCalendarMissing},
		{"holiday", MinuteFills{Cal: &holiday, Stocks: stocks}, "S", ReasonMarketHoliday},
		{"symbol not fetched", fillsFor(MarketKR, day, nil, stocks), "T", ReasonMinuteUnavailable},
	}
	for _, c := range cases {
		e, err := c.f.Entry(c.sym)
		if err != nil || e.Status != StatusUnavailable || e.Reason != c.want {
			t.Errorf("%s: Entry = %+v %v, want unavailable %s", c.name, e, err, c.want)
		}
		l, err := c.f.Limit(c.sym, "990")
		if err != nil || l.Status != StatusUnavailable || l.Reason != c.want {
			t.Errorf("%s: Limit = %+v %v, want unavailable %s", c.name, l, err, c.want)
		}
		o, err := c.f.StockOpen(c.sym)
		if err != nil || o.Status != StatusUnavailable || o.Reason != c.want {
			t.Errorf("%s: StockOpen = %+v %v, want unavailable %s", c.name, o, err, c.want)
		}
		if b, why, err := c.f.Bars(c.sym, ""); err != nil || why != c.want || b != nil {
			t.Errorf("%s: Bars = %d bars %q %v, want none %s", c.name, len(b), why, err, c.want)
		}
	}
	if g, err := (MinuteFills{Stocks: stocks}).IndexGap(); err != nil || g.Status != StatusUnavailable || g.Reason != ReasonCalendarMissing {
		t.Errorf("IndexGap no calendar = %+v %v", g, err)
	}
	if g, err := fillsFor(MarketKR, day, nil, stocks).IndexGap(); err != nil || g.Status != StatusUnavailable || g.Reason != ReasonMinuteUnavailable {
		t.Errorf("IndexGap no index = %+v %v", g, err)
	}

	f := fillsFor(MarketKR, day, nil, stocks)
	all, why, err := f.Bars("S", "")
	if err != nil || why != "" {
		t.Fatalf("Bars: %v %s", err, why)
	}
	// 391 정규장 봉 중 0거래량 09:40 하나를 뺀 390, 시간외 독 봉은 0.
	if len(all) != 390 || all[0].label() != "09:01" || all[len(all)-1].label() != "15:31" {
		t.Errorf("Bars: %d bars %s..%s, want 390 09:01..15:31", len(all), all[0].label(), all[len(all)-1].label())
	}
	for _, b := range all {
		if b.label() == "09:40" {
			t.Errorf("zero-volume 09:40 bar returned as a trade")
		}
	}
	after, _, err := f.Bars("S", "09:35")
	if err != nil || len(after) == 0 || after[0].label() != "09:36" {
		t.Errorf("Bars after 09:35 starts at %v (%v), want 09:36", after, err)
	}
	if _, _, err := f.Bars("S", "9시"); err == nil {
		t.Errorf("bad after label accepted")
	}
}
