package main

import "errors"

// Market 은 시장 구분임. 정규장 시각·시간대·진입 시각이 시장마다 다름.
type Market string

const (
	MarketKR Market = "KR"
	MarketUS Market = "US"
)

// Bar 는 공식 1분봉 하나를 받은 문자열 그대로 담음(internal/official.RawMinuteCandle 과 같은 모양).
// 시각은 KR·US 모두 +09:00(KST)로 오고, 이름표는 봉이 닫히는 시각임(측정 2026-12-07).
type Bar struct {
	Timestamp string `json:"timestamp"`
	Open      string `json:"open"`
	High      string `json:"high"`
	Low       string `json:"low"`
	Close     string `json:"close"`
	Volume    string `json:"volume"`
}

// DailyBar 는 일봉 하나임. 국면 판정에는 종가만 씀.
// 시각은 KOSPI 가 KST 자정, ONEQ 가 ET 자정(+09:00 표기)으로 옴(측정 daily-depth-2026-12-07).
type DailyBar struct {
	Timestamp string `json:"timestamp"`
	Close     string `json:"close"`
}

var errNotImplemented = errors.New("a233: not implemented")
