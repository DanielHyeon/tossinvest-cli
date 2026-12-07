package main

// disclosure_dividend.go 는 공시 출처의 배당 달력 항목임(tasks 3.6.3 의 공시 쪽).
// 표본(2026-12-07): OpenDART alotMatter 에는 결산일(stlm_dt)뿐이고 배당락일 · 기준일이 없음, EDGAR companyfacts 에도
// 구조화된 배당락일 · 기준일이 없음 → 달력 항목은 「날짜 없음 → 배당 미반영」. 결산일에서 날짜를 유도하지 않음.
// DividendInput 은 ExDate 를 요구하므로 이 항목은 DividendInput 으로 바꾸지 않음(배당 반영 0건 — 보고 대상).

const (
	DivCalStatusUnknown = "unknown"
	DivCalReasonNoDate  = "no_ex_or_record_date_in_source"
)

// DividendCalendarEntry 는 공시 출처 하나에서 본 배당 달력 항목임. ExDate 가 비면 PerShare 도 싣지 않음(배당 미반영).
type DividendCalendarEntry struct {
	Symbol     string  `json:"symbol"`
	Source     string  `json:"source"`
	Status     string  `json:"status"`
	Reason     string  `json:"reason,omitempty"`
	ExDate     string  `json:"ex_date,omitempty"`
	PerShare   *string `json:"per_share,omitempty"`
	FilingID   string  `json:"filing_id,omitempty"` // 주당 배당을 읽은 공시(있을 때) — 근거 기록용
	ObservedAt string  `json:"observed_at,omitempty"`
}

// dividendCalendarFromDisclosure 는 공시에서 읽은 주당 배당(dps, nil 가능)으로 달력 항목을 만듦 — 날짜가 없어 늘 미반영임.
func dividendCalendarFromDisclosure(symbol, source string, dps *ValFact) DividendCalendarEntry {
	e := DividendCalendarEntry{Symbol: symbol, Source: source, Status: DivCalStatusUnknown, Reason: DivCalReasonNoDate}
	if dps != nil {
		e.FilingID, e.ObservedAt = dps.FilingID, dps.ObservedAt
	}
	return e
}
