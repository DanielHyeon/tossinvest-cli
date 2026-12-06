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
		{"KR 15:31 out", MarketKR, "2026-12-04", "2026-12-04T15:31:00.000+09:00", false},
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
		got, err := IsRegularLabel(c.m, c.day, c.ts)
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
// 09:00 이름표(0거래량, 장 전)와 15:31 이름표(종가 동시호가 체결이 실린 봉, 거래량 1,624,454)는 정규장 밖으로 빠짐.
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
	got, err := RegularBars(MarketKR, "2026-12-04", page.Candles)
	if err != nil {
		t.Fatalf("RegularBars error: %v", err)
	}
	var labels []string
	for _, b := range got {
		labels = append(labels, b.Timestamp[11:16])
	}
	want := "09:01 09:02 09:03 09:04 09:05 15:16 15:17 15:18 15:19 15:20 15:21 15:22 15:23 15:24 15:25 15:26 15:27 15:28 15:29 15:30"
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
		if _, err := RegularBars(MarketKR, "2026-12-04", bars); err == nil {
			t.Errorf("%s: RegularBars accepted bad input", name)
		}
	}
	if _, err := RegularBars(Market("JP"), "2026-12-04", nil); err == nil {
		t.Errorf("unknown market accepted")
	}
}
