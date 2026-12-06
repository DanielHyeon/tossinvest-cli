package main

import (
	"errors"
	"fmt"
	"testing"
	"time"
)

// marketHoursAt 은 그 시장 현지 날짜의 자정부터 d 만큼 지난 시각임 — 경계값을 상수에서 유도하려는 것.
func marketHoursAt(loc *time.Location, y int, m time.Month, d int, tod time.Duration) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, loc).Add(tod)
}

// marketHoursClock 은 현지 자정부터의 길이를 사람이 읽는 시각으로 적음(시험 이름용).
func marketHoursClock(tod time.Duration) string {
	return fmt.Sprintf("%02d:%02d:%02d", int(tod/time.Hour), int(tod%time.Hour/time.Minute), int(tod%time.Minute/time.Second))
}

// 차단 창 경계 표 — 경계값은 전부 markethours.go 상수에서 유도함(같은 숫자를 다시 적지 않음).
// 2026-12-08(화)·2026-07-08(수) 는 EST·EDT 평일, 2026-12-12 는 토요일, 2026-12-07 은 월요일, 2026-12-11 은 금요일.
func TestMarketHoursBlockedBoundaryTable(t *testing.T) {
	kst, err := time.LoadLocation("Asia/Seoul")
	if err != nil {
		t.Fatal(err)
	}
	et, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	type tc struct {
		name string
		t    time.Time
		want bool
	}
	edges := func(label string, loc *time.Location, y int, m time.Month, d int, start, end time.Duration) []tc {
		return []tc{
			{label + " 시작 1초 전 " + marketHoursClock(start-time.Second) + " 통과", marketHoursAt(loc, y, m, d, start-time.Second), false},
			{label + " 시작 " + marketHoursClock(start) + " 차단", marketHoursAt(loc, y, m, d, start), true},
			{label + " 가운데 차단", marketHoursAt(loc, y, m, d, (start+end)/2), true},
			{label + " 끝 " + marketHoursClock(end) + " 차단", marketHoursAt(loc, y, m, d, end), true},
			{label + " 끝 1초 뒤 " + marketHoursClock(end+time.Second) + " 통과", marketHoursAt(loc, y, m, d, end+time.Second), false},
		}
	}
	var cases []tc
	cases = append(cases, edges("KST", kst, 2026, 12, 8, marketHoursKRBlockStart, marketHoursKRBlockEnd)...)
	cases = append(cases, edges("EST", et, 2026, 12, 8, marketHoursUSBlockStart, marketHoursUSBlockEnd)...)
	cases = append(cases, edges("EDT", et, 2026, 7, 8, marketHoursUSBlockStart, marketHoursUSBlockEnd)...)
	cases = append(cases,
		// 다른 회차 시각(차단 창 값 아님) — 두 시장 모두 창 밖이어야 함.
		tc{"KST 20:30 진입 회차 통과", time.Date(2026, 12, 8, 20, 30, 0, 0, kst), false},
		tc{"KST 07:00 US 회차 통과(ET 전날 저녁 EST)", time.Date(2026, 12, 8, 7, 0, 0, 0, kst), false},
		tc{"KST 07:00 US 회차 통과(ET 전날 저녁 EDT)", time.Date(2026, 7, 8, 7, 0, 0, 0, kst), false},
		// 요일은 각 시장 현지 요일로 봄.
		tc{"KST 토요일 10:00 통과(ET 금요일 밤)", time.Date(2026, 12, 12, 10, 0, 0, 0, kst), false},
		tc{"KST 월 차단 창 시작 차단(ET 는 일요일)", marketHoursAt(kst, 2026, 12, 7, marketHoursKRBlockStart), true},
		tc{"KST 월 06:00 통과(ET 일요일 — 평일이면 US 창 안일 시각)", time.Date(2026, 12, 7, 6, 0, 0, 0, kst), false},
		tc{"ET 금 차단 창 끝 차단(KST 는 토요일)", marketHoursAt(et, 2026, 12, 11, marketHoursUSBlockEnd), true},
		tc{"ET 토 가운데 통과", marketHoursAt(et, 2026, 12, 12, (marketHoursUSBlockStart+marketHoursUSBlockEnd)/2), false},
	)
	for _, c := range cases {
		if got := marketHoursBlocked(c.t); got != c.want {
			t.Errorf("%s (%s): marketHoursBlocked = %v, want %v", c.name, c.t.UTC().Format(time.RFC3339), got, c.want)
		}
	}
}

// KR 순서 고정: 마지막 정규장 이름표 < 차단 창 끝 < 청산 회차(사람 결정 2026-12-07 · 2a).
// 마지막 정규장 이름표는 로트 1a 세션에서 읽음(close 가 이미 종가 동시호가 봉 15:31 까지 넣은 값 — 여기서 더하지 않음).
// 단언은 전부 Errorf — 앞 단언이 실패해도 뒤 단언이 각자 판정을 남기게 함(사람 값 고정이 순서 단언을 가리지 않게).
func TestMarketHoursKRLastLabelBlockEndExitRunOrder(t *testing.T) {
	s, err := StandardSession(MarketKR, "2026-12-08").session()
	if err != nil {
		t.Fatal(err)
	}
	lastLabel := time.Duration(s.close) * time.Minute
	if !(lastLabel < marketHoursKRBlockEnd) {
		t.Errorf("차단 창 끝 %s 가 KR 마지막 정규장 이름표 %s 이하 — 정규장 끝 봉을 받는 시각에 run 이 열림",
			marketHoursClock(marketHoursKRBlockEnd), marketHoursClock(lastLabel))
	}
	if !(marketHoursKRBlockEnd < marketHoursKRExitRun) {
		t.Errorf("차단 창 끝 %s 가 청산 회차 %s 이상 — 청산 회차가 막힘",
			marketHoursClock(marketHoursKRBlockEnd), marketHoursClock(marketHoursKRExitRun))
	}
	kst, err := time.LoadLocation("Asia/Seoul")
	if err != nil {
		t.Fatal(err)
	}
	if !marketHoursBlocked(marketHoursAt(kst, 2026, 12, 8, lastLabel)) {
		t.Errorf("KR 마지막 정규장 이름표 %s 가 차단 창 밖", marketHoursClock(lastLabel))
	}
	if marketHoursBlocked(marketHoursAt(kst, 2026, 12, 8, marketHoursKRExitRun)) {
		t.Errorf("청산 회차 %s 가 차단됨", marketHoursClock(marketHoursKRExitRun))
	}
	// 사람이 정한 값을 문자 그대로 한 번씩 못 박음 — 저장소에서 이 두 숫자를 시험에 적는 곳은 여기뿐.
	if marketHoursKRBlockEnd != 15*time.Hour+40*time.Minute {
		t.Errorf("KR 차단 창 끝 = %s, 사람 결정 값과 다름", marketHoursClock(marketHoursKRBlockEnd))
	}
	if marketHoursKRExitRun != 15*time.Hour+45*time.Minute {
		t.Errorf("KR 청산 회차 = %s, 사람 결정 2a 값과 다름", marketHoursClock(marketHoursKRExitRun))
	}
	// 병합 뒤 통합 로트 자리: 로트 0 에 「정규장 끝 + 1분 이름표까지」 규칙이 들어오면 여기에
	// IsRegularLabel(MarketKR, day, <정규장 끝+1분 이름표>) == true, <정규장 끝+2분 이름표> == false 단언을 덧붙임.
	// 지금 트리의 로트 0 은 끝+1분 이름표를 정규장으로 보지 않아 넣으면 실패하므로 넣지 않음.
}

// 시간대를 못 읽으면 막음(fail-closed) — 언제 돌렸는지 모르면 실행하지 않음.
func TestMarketHoursBlockedFailsClosedOnZoneError(t *testing.T) {
	orig := marketHoursLoadLocation
	t.Cleanup(func() { marketHoursLoadLocation = orig })
	marketHoursLoadLocation = func(string) (*time.Location, error) { return nil, errors.New("no tzdata") }
	// KST 토요일 오전은 평소 통과하는 시각임.
	if !marketHoursBlocked(time.Date(2026, 12, 12, 1, 0, 0, 0, time.UTC)) {
		t.Fatal("시간대 로드 실패인데 통과시킴 — fail-closed 여야 함")
	}
}
