package main

import (
	"errors"
	"testing"
	"time"
)

// 정규장 차단 창 경계 표(design D1 정정 — a182 원본은 main 에 없어 원본 대조 대신 이 표로 고정).
// 2026-12-08(화)·2026-07-08(수) 는 EST·EDT 날짜, 2026-12-12 는 토요일, 2026-12-07 은 월요일.
func TestMarketHoursBlockedBoundaryTable(t *testing.T) {
	kst, err := time.LoadLocation("Asia/Seoul")
	if err != nil {
		t.Fatal(err)
	}
	et, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	at := func(loc *time.Location, y int, m time.Month, d, hh, mm, ss int) time.Time {
		return time.Date(y, m, d, hh, mm, ss, 0, loc)
	}
	cases := []struct {
		name string
		t    time.Time
		want bool
	}{
		{"KST 08:29:59 통과", at(kst, 2026, 12, 8, 8, 29, 59), false},
		{"KST 08:30:00 차단", at(kst, 2026, 12, 8, 8, 30, 0), true},
		{"KST 12:00 차단", at(kst, 2026, 12, 8, 12, 0, 0), true},
		{"KST 15:40:00 차단", at(kst, 2026, 12, 8, 15, 40, 0), true},
		{"KST 15:40:01 통과", at(kst, 2026, 12, 8, 15, 40, 1), false},
		{"KST 15:45 청산 회차 통과", at(kst, 2026, 12, 8, 15, 45, 0), false},
		{"KST 20:30 진입 회차 통과", at(kst, 2026, 12, 8, 20, 30, 0), false},
		{"KST 07:00 US 회차 통과(ET 전날 17:00 EST)", at(kst, 2026, 12, 8, 7, 0, 0), false},
		{"KST 07:00 US 회차 통과(ET 전날 18:00 EDT)", at(kst, 2026, 7, 8, 7, 0, 0), false},
		{"EST 08:59:59 통과", at(et, 2026, 12, 8, 8, 59, 59), false},
		{"EST 09:00:00 차단", at(et, 2026, 12, 8, 9, 0, 0), true},
		{"EST 16:30:00 차단", at(et, 2026, 12, 8, 16, 30, 0), true},
		{"EST 16:30:01 통과", at(et, 2026, 12, 8, 16, 30, 1), false},
		{"EDT 08:59:59 통과", at(et, 2026, 7, 8, 8, 59, 59), false},
		{"EDT 09:00:00 차단", at(et, 2026, 7, 8, 9, 0, 0), true},
		{"EDT 16:30:00 차단", at(et, 2026, 7, 8, 16, 30, 0), true},
		{"EDT 16:30:01 통과", at(et, 2026, 7, 8, 16, 30, 1), false},
		{"KST 토요일 10:00 통과(ET 금 20:00)", at(kst, 2026, 12, 12, 10, 0, 0), false},
		{"KST 월 08:30 차단(ET 는 일요일 18:30)", at(kst, 2026, 12, 7, 8, 30, 0), true},
		{"KST 월 06:00 통과(ET 일요일 16:00 — 평일이면 차단될 시각)", at(kst, 2026, 12, 7, 6, 0, 0), false},
		{"ET 금 16:00 차단(KST 는 토요일 06:00)", at(et, 2026, 12, 11, 16, 0, 0), true},
		{"ET 토 10:00 통과", at(et, 2026, 12, 12, 10, 0, 0), false},
	}
	for _, tc := range cases {
		if got := marketHoursBlocked(tc.t); got != tc.want {
			t.Errorf("%s (%s): marketHoursBlocked = %v, want %v", tc.name, tc.t.UTC().Format(time.RFC3339), got, tc.want)
		}
	}
}

// 시간대를 못 읽으면 막음(fail-closed) — 언제 돌렸는지 모르면 실행하지 않음.
func TestMarketHoursBlockedFailsClosedOnZoneError(t *testing.T) {
	orig := marketHoursLoadLocation
	t.Cleanup(func() { marketHoursLoadLocation = orig })
	marketHoursLoadLocation = func(string) (*time.Location, error) { return nil, errors.New("no tzdata") }
	// KST 토요일 10:00 은 평소 통과하는 시각임.
	if !marketHoursBlocked(time.Date(2026, 12, 12, 1, 0, 0, 0, time.UTC)) {
		t.Fatal("시간대 로드 실패인데 통과시킴 — fail-closed 여야 함")
	}
}
