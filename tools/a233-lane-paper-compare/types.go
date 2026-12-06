package main

// Market 은 시장 구분임. 정규장 시각·시간대·진입 시각이 시장마다 다름.
type Market string

const (
	MarketKR Market = "KR"
	MarketUS Market = "US"
)

// Bar 는 공식 1분봉 하나를 받은 문자열 그대로 담음.
// internal/official.RawMinuteCandle 의 시각·가격·거래량 필드와 같음(Currency 제외, json 이름표 다름 — 어댑터가 필드별로 옮김).
// 시각은 KR·US 모두 +09:00(KST)로 오고, 이름표는 봉이 닫히는 시각임(측정 2026-12-07).
type Bar struct {
	Timestamp string `json:"timestamp"`
	Open      string `json:"open"`
	High      string `json:"high"`
	Low       string `json:"low"`
	Close     string `json:"close"`
	Volume    string `json:"volume"`
}

// DailyBar 는 일봉 하나임. 국면 판정에는 종가만 쓰고, 종목 규칙(이평·거래량·52주 고가·주봉)은 시가·고가·저가·거래량까지 씀.
// 시각은 KOSPI 가 KST 자정, ONEQ 가 ET 자정(+09:00 표기)으로 옴(측정 daily-depth-2026-12-07).
// KR 일봉 고가·저가·거래량에는 NXT 체결이 섞임(측정 kr-daily-vs-minute-2026-12-07) — 표지는 결과의 close_source 필드.
type DailyBar struct {
	Timestamp string `json:"timestamp"`
	Open      string `json:"open,omitempty"`
	High      string `json:"high,omitempty"`
	Low       string `json:"low,omitempty"`
	Close     string `json:"close"`
	Volume    string `json:"volume,omitempty"`
}
