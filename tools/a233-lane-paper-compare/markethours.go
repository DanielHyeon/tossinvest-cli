package main

import (
	"time"
	_ "time/tzdata" // session.go 에도 있으나 병합 순서에 기대지 않으려고 여기에도 둠(중복 import 는 무해)
)

// marketHoursLoadLocation 은 시간대 로드 자리임. 시험이 로드 실패(fail-closed)를 재현하려고 바꿀 수 있게 변수로 둠.
var marketHoursLoadLocation = time.LoadLocation

// 차단 창 시작·끝의 유일한 정의 자리임(현지 자정부터, 양끝 포함). 시험·주석·다른 함수는 이 상수에서만 유도함.
// 이 도구의 자체 창이며 다른 브랜치의 창에 기대지 않음. KR 끝은 사람 결정(2026-12-07) — KR 마지막 정규장 이름표보다 뒤이고
// 청산 회차(marketHoursKRExitRun)보다 앞이어야 함(markethours_test.go 순서 시험이 고정).
// 휴장일은 보지 않음 — 사람이 잘못된 시각에 돌리는 것을 막는 용도라 달력 호출 없이 판정함.
const (
	marketHoursKRBlockStart = 8*time.Hour + 30*time.Minute
	marketHoursKRBlockEnd   = 15*time.Hour + 40*time.Minute
	marketHoursUSBlockStart = 9 * time.Hour
	marketHoursUSBlockEnd   = 16*time.Hour + 30*time.Minute
)

// marketHoursKRExitRun 은 KR 청산 회차 시각(KST, 현지 자정부터)임 — 사람 결정 2a. 차단 창 밖이어야 회차가 돎.
const marketHoursKRExitRun = 15*time.Hour + 45*time.Minute

// marketHoursWindows 는 run 을 거부하는 평일 현지 시각 창 표임(design D1). 값은 위 상수에서만 옴.
var marketHoursWindows = []struct {
	zone       string
	start, end time.Duration // 현지 자정부터
}{
	{"Asia/Seoul", marketHoursKRBlockStart, marketHoursKRBlockEnd},
	{"America/New_York", marketHoursUSBlockStart, marketHoursUSBlockEnd},
}

// marketHoursBlocked 는 t 가 어느 시장이든 평일 차단 창 안이면 참임. 요일은 그 시장 현지 요일로 봄.
// 시간대를 못 읽으면 참(fail-closed) — 지금이 장중인지 모르면 돌리지 않음.
func marketHoursBlocked(t time.Time) bool {
	for _, w := range marketHoursWindows {
		loc, err := marketHoursLoadLocation(w.zone)
		if err != nil {
			return true
		}
		local := t.In(loc)
		if local.Weekday() == time.Saturday || local.Weekday() == time.Sunday {
			continue
		}
		tod := time.Duration(local.Hour())*time.Hour + time.Duration(local.Minute())*time.Minute +
			time.Duration(local.Second())*time.Second + time.Duration(local.Nanosecond())
		if tod >= w.start && tod <= w.end {
			return true
		}
	}
	return false
}
