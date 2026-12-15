package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// TestRegularSessionBoundaryTable 은 정규장 경계 봉의 판정을 표로 고정함(tasks 3.6.1, design D4).
// 이름표 = 봉이 닫히는 시각이라 정규장 이름표는 (개장, 마감] — KR (09:00, 15:30] KST, US (09:30, 16:00] ET.
// US 는 서머타임(EDT)·표준시(EST) 날짜를 둘 다 넣어 고정 오프셋 변환을 잡음.
func TestRegularSessionBoundaryTable(t *testing.T) {
	cases := []struct {
		name   string
		m      Market
		day    string
		ts     string
		expect bool
	}{
		// KR 2026-12-04(금): 09:00 이름표는 08:59~09:00 구간(장 전), 09:01 은 시가 동시호가 체결이 실리는 첫 봉.
		{"KR 09:00 out", MarketKR, "2026-12-04", "2026-12-04T09:00:00.000+09:00", false},
		{"KR 09:01 in", MarketKR, "2026-12-04", "2026-12-04T09:01:00.000+09:00", true},
		{"KR 15:30 in", MarketKR, "2026-12-04", "2026-12-04T15:30:00.000+09:00", true},
		// 사람 결정 3a(2026-12-07): 15:31 이름표(15:30 종가 동시호가 체결 봉)까지 정규장, 15:32 부터 NXT.
		{"KR 15:31 in", MarketKR, "2026-12-04", "2026-12-04T15:31:00.000+09:00", true},
		{"KR 15:32 out", MarketKR, "2026-12-04", "2026-12-04T15:32:00.000+09:00", false},
		{"KR other day 12:00 out", MarketKR, "2026-12-04", "2026-12-03T12:00:00.000+09:00", false},
		// US EST 2026-12-04(금): 09:30 ET = 23:30 KST, 16:00 ET = 다음날 06:00 KST.
		{"US EST 09:30 out", MarketUS, "2026-12-04", "2026-12-04T23:30:00.000+09:00", false},
		{"US EST 09:31 in", MarketUS, "2026-12-04", "2026-12-04T23:31:00.000+09:00", true},
		{"US EST 16:00 in", MarketUS, "2026-12-04", "2026-12-05T06:00:00.000+09:00", true},
		{"US EST 16:01 out", MarketUS, "2026-12-04", "2026-12-05T06:01:00.000+09:00", false},
		// EDT 오프셋으로 읽으면 정규장인 시각(22:31 KST = 08:31 EST)이 EST 날에는 장 전임.
		{"US EST 22:31KST is 08:31 ET out", MarketUS, "2026-12-04", "2026-12-04T22:31:00.000+09:00", false},
		// US EDT 2026-07-01(수): 09:30 ET = 22:30 KST, 16:00 ET = 다음날 05:00 KST.
		{"US EDT 09:30 out", MarketUS, "2026-07-01", "2026-07-01T22:30:00.000+09:00", false},
		{"US EDT 09:31 in", MarketUS, "2026-07-01", "2026-07-01T22:31:00.000+09:00", true},
		{"US EDT 16:00 in", MarketUS, "2026-07-01", "2026-07-02T05:00:00.000+09:00", true},
		{"US EDT 16:01 out", MarketUS, "2026-07-01", "2026-07-02T05:01:00.000+09:00", false},
		// EST 오프셋으로 읽으면 정규장인 시각(06:00 KST = 16:00 EST)이 EDT 날에는 17:00 애프터임.
		{"US EDT 06:00KST is 17:00 ET out", MarketUS, "2026-07-01", "2026-07-02T06:00:00.000+09:00", false},
		// 서머타임 시작 다음 거래일 2026-03-09(월, EDT).
		{"US DST-start 09:31 in", MarketUS, "2026-03-09", "2026-03-09T22:31:00.000+09:00", true},
		{"US DST-start 16:01 out", MarketUS, "2026-03-09", "2026-03-10T05:01:00.000+09:00", false},
		// 서머타임 끝난 다음 거래일 2026-11-02(월, EST).
		{"US DST-end 09:30 out", MarketUS, "2026-11-02", "2026-11-02T23:30:00.000+09:00", false},
		{"US DST-end 16:00 in", MarketUS, "2026-11-02", "2026-11-03T06:00:00.000+09:00", true},
	}
	for _, c := range cases {
		got, err := IsRegularLabel(StandardSession(c.m, c.day), c.ts)
		if err != nil {
			t.Errorf("%s: IsRegularLabel error: %v", c.name, err)
			continue
		}
		if got != c.expect {
			t.Errorf("%s: IsRegularLabel(%s, %s, %s) = %v, want %v", c.name, c.m, c.day, c.ts, got, c.expect)
		}
	}
}

// TestRegularBarsOnMeasuredKREdges 는 실측 005930 경계 봉(2026-12-04)에서 정규장 봉만 남는지 봄.
// 09:00 이름표(0거래량, 장 전)는 빠지고, 15:31 이름표(종가 동시호가 체결이 실린 봉, 거래량 1,624,454)는 정규장으로 남음
// (사람 결정 3a). 15:32~15:35 는 NXT 라 빠짐.
func TestRegularBarsOnMeasuredKREdges(t *testing.T) {
	raw, err := os.ReadFile("testdata/kr-005930-edges-2026-12-04.json")
	if err != nil {
		t.Fatal(err)
	}
	var page struct {
		Candles []Bar `json:"candles"`
	}
	if err := json.Unmarshal(raw, &page); err != nil {
		t.Fatal(err)
	}
	if len(page.Candles) != 40 {
		t.Fatalf("fixture has %d candles, want 40", len(page.Candles))
	}
	got, err := RegularBars(StandardSession(MarketKR, "2026-12-04"), page.Candles)
	if err != nil {
		t.Fatalf("RegularBars error: %v", err)
	}
	var labels []string
	for _, b := range got {
		labels = append(labels, b.Timestamp[11:16])
	}
	want := "09:01 09:02 09:03 09:04 09:05 15:16 15:17 15:18 15:19 15:20 15:21 15:22 15:23 15:24 15:25 15:26 15:27 15:28 15:29 15:30 15:31"
	if strings.Join(labels, " ") != want {
		t.Fatalf("regular labels (ascending)\n got %s\nwant %s", strings.Join(labels, " "), want)
	}
}

// TestRegularBarsRejectsBadInput 는 해석할 수 없는 시각·초 단위 이름표·정규장 안 중복 이름표를 고쳐 읽지 않고 거절함을 봄.
func TestRegularBarsRejectsBadInput(t *testing.T) {
	bad := map[string][]Bar{
		"unparsable":  {flatBar("2026-12-04 09:35", "1", "1")},
		"seconds":     {flatBar("2026-12-04T09:35:30.000+09:00", "1", "1")},
		"duplicate":   {flatBar("2026-12-04T09:35:00.000+09:00", "1", "1"), flatBar("2026-12-04T09:35:00.000+09:00", "2", "1")},
		"bad decimal": {flatBar("2026-12-04T09:35:00.000+09:00", "1,000", "1")},
	}
	for name, bars := range bad {
		if _, err := RegularBars(StandardSession(MarketKR, "2026-12-04"), bars); err == nil {
			t.Errorf("%s: RegularBars accepted bad input", name)
		}
	}
	if _, err := RegularBars(StandardSession(Market("JP"), "2026-12-04"), nil); err == nil {
		t.Errorf("unknown market accepted")
	}
}

// TestSessionCalendarInput 은 정규장 창을 상수가 아니라 그날의 달력 입력으로 받는지 고정함(로트 0 리뷰 적대 #2).
// US 2026-12-24 조기 폐장(13:00 ET)의 장후 봉은 정규장이 아니고, KR 지연 개장일(10:00 개장·16:30 폐장)은 09:35 진입 봉이 없어 보류임.
// KR 은 폐장 시각 +1분 이름표까지 정규장(사람 결정 3a — 조기 폐장일에도 같은 규칙).
func TestSessionCalendarInput(t *testing.T) {
	usEarly := SessionDay{Market: MarketUS, Day: "2026-12-24", Open: "09:30", Close: "13:00"}
	krLate := SessionDay{Market: MarketKR, Day: "2026-11-19", Open: "10:00", Close: "16:30"}
	cases := []struct {
		name   string
		cal    SessionDay
		ts     string
		expect bool
	}{
		{"US early close 13:00 in", usEarly, "2026-12-25T03:00:00.000+09:00", true},
		{"US early close 13:01 out", usEarly, "2026-12-25T03:01:00.000+09:00", false},
		{"US early close 15:59 out", usEarly, "2026-12-25T05:59:00.000+09:00", false},
		{"US standard same day 15:59 in", StandardSession(MarketUS, "2026-12-24"), "2026-12-25T05:59:00.000+09:00", true},
		{"KR late open 10:00 out", krLate, "2026-11-19T10:00:00.000+09:00", false},
		{"KR late open 10:01 in", krLate, "2026-11-19T10:01:00.000+09:00", true},
		{"KR late close 16:31 in", krLate, "2026-11-19T16:31:00.000+09:00", true},
		{"KR late close 16:32 out", krLate, "2026-11-19T16:32:00.000+09:00", false},
		{"KR early close 13:00+1 in", SessionDay{Market: MarketKR, Day: "2026-12-30", Open: "10:00", Close: "13:00"}, "2026-12-30T13:01:00.000+09:00", true},
		{"KR early close 13:00+2 out", SessionDay{Market: MarketKR, Day: "2026-12-30", Open: "10:00", Close: "13:00"}, "2026-12-30T13:02:00.000+09:00", false},
	}
	for _, c := range cases {
		got, err := IsRegularLabel(c.cal, c.ts)
		if err != nil {
			t.Errorf("%s: IsRegularLabel error: %v", c.name, err)
			continue
		}
		if got != c.expect {
			t.Errorf("%s: IsRegularLabel = %v, want %v", c.name, got, c.expect)
		}
	}
	// 지연 개장일: 09:35 이름표 봉은 장 전이라 진입 보류(직전·다음 값으로 채우지 않음). 사유는 open_delayed(로트 D ① — 「데이터 없음」 과 가름).
	bars := dayBars(t, MarketKR, "2026-11-19", []string{"09:35", "10:01", "10:05"}, "1000", "10", nil)
	got, err := EntryPrice(krLate, bars)
	if err != nil {
		t.Fatalf("EntryPrice late open: %v", err)
	}
	if want := (Outcome{Status: StatusHeld, Reason: ReasonOpenDelayed, Label: "09:35"}); got != want {
		t.Errorf("EntryPrice late open = %+v, want %+v", got, want)
	}
	// 휴장·틀린 시각·개장 ≥ 폐장은 가격 판정을 하지 않고 거절함.
	for name, cal := range map[string]SessionDay{
		"holiday":     {Market: MarketKR, Day: "2026-12-25", Open: "09:00", Close: "15:30", Holiday: true},
		"bad open":    {Market: MarketKR, Day: "2026-12-04", Open: "9시", Close: "15:30"},
		"open≥close":  {Market: MarketKR, Day: "2026-12-04", Open: "15:30", Close: "15:30"},
		"no calendar": {Market: MarketKR, Day: "2026-12-04"},
	} {
		if _, err := RegularBars(cal, nil); err == nil {
			t.Errorf("%s: RegularBars accepted calendar %+v", name, cal)
		}
	}
}
