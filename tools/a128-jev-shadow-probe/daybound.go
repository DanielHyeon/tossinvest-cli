package main

import "time"

// localDayStart 는 t 의 시장 현지 날짜 00:00 — 직전 일봉 경계(a231). 공식 1d 봉은 자기 거래일 현지 자정으로 찍히므로
// (openapi 1d 「시각은 현지 자정 고정」, 커밋된 state 영수증 KR · US 전부) 이 시각보다 앞선 봉만 직전 거래일 봉임.
// 「개장보다 앞」 경계는 오늘 부분 봉을 넣었음. loc 은 marketLocation 이 주는 시장 시간대(US 는 DST 반영).
func localDayStart(t time.Time, loc *time.Location) time.Time {
	y, m, d := t.In(loc).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, loc)
}
