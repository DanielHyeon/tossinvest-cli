package main

import (
	"errors"
	"fmt"
	"time"
)

// SessionDay 는 하루의 정규장 달력 입력임(로트 0 리뷰 적대 #2 수용 — 조기 폐장·지연 개장을 상수가 아니라 입력으로 받음).
// 어댑터(다음 로트)가 공식 달력으로 채우고, 못 받은 날은 nil 로 넘겨 가격 판정을 「판정 불가」로 둠.
type SessionDay struct {
	Market  Market `json:"market"`
	Day     string `json:"day"`               // 시장 현지 날짜 YYYY-MM-DD
	Open    string `json:"open,omitempty"`    // 현지 HH:MM 개장 시각. 이 시각 이름표 봉은 장 전 1분임
	Close   string `json:"close,omitempty"`   // 현지 HH:MM 폐장 시각. KR 은 이 시각 +1분 이름표(종가 동시호가 체결 봉)까지 정규장
	Holiday bool   `json:"holiday,omitempty"` // 휴장일이면 가격 판정 없음
}

// standardHours 는 기본 정규장 시각의 유일한 자리임(KR 09:00~15:30 KST, US 09:30~16:00 ET).
// 조기 폐장·지연 개장은 어댑터가 달력 입력으로 덮어씀.
var standardHours = map[Market][2]string{
	MarketKR: {"09:00", "15:30"},
	MarketUS: {"09:30", "16:00"},
}

// StandardSession 은 기본 정규장 시각으로 하루 달력 입력을 만듦. 모르는 시장은 빈 시각으로 두어 session() 이 거절하게 함.
func StandardSession(m Market, day string) SessionDay {
	h := standardHours[m]
	return SessionDay{Market: m, Day: day, Open: h[0], Close: h[1]}
}

var errHoliday = errors.New("a233: market holiday")

func clockMinute(field, v string) (int, error) {
	t, err := time.Parse("15:04", v)
	if err != nil {
		return 0, fmt.Errorf("a233: bad session %s %q: %w", field, v, err)
	}
	return t.Hour()*60 + t.Minute(), nil
}

// session 은 달력 입력을 정규장 이름표 구간으로 바꿈. 이름표 = 봉이 닫히는 시각이라 정규장은 (open, close+auction] 임.
func (c SessionDay) session() (session, error) {
	mi, ok := markets[c.Market]
	if !ok {
		return session{}, fmt.Errorf("a233: unknown market %q", c.Market)
	}
	if err := checkDay(c.Day); err != nil {
		return session{}, err
	}
	if c.Holiday {
		return session{}, errHoliday
	}
	open, err := clockMinute("open", c.Open)
	if err != nil {
		return session{}, err
	}
	closeMin, err := clockMinute("close", c.Close)
	if err != nil {
		return session{}, err
	}
	if open >= closeMin {
		return session{}, fmt.Errorf("a233: session open %s is not before close %s", c.Open, c.Close)
	}
	return session{loc: mi.loc, day: c.Day, open: open, close: closeMin + mi.auctionLabelMin, entry: mi.entry}, nil
}
