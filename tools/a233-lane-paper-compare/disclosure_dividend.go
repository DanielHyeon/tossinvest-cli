package main

// disclosure_dividend.go 는 공시 출처의 배당 달력 항목임(tasks 3.6.3 의 공시 쪽).
// 표본(2026-12-07): OpenDART alotMatter 에는 결산일(stlm_dt)뿐이고 배당락일 · 기준일이 없음, EDGAR companyfacts 에도
// 구조화된 배당락일 · 기준일이 없음 → 달력 항목은 「날짜 없음 → 배당 미반영」. 결산일에서 날짜를 유도하지 않음.
// DividendInput 은 ExDate 를 요구하므로 이 항목은 DividendInput 으로 바꾸지 않음(배당 반영 0건 — 보고 대상).

const (
	DivCalStatusUnknown = "unknown"
	DivCalReasonNoDate  = "no_ex_or_record_date_in_source"
)

// 주당 배당 근거(design D10 44 — 「3년 배당 이력이 없으면 0, 이력이 있는데 값만 비면 결측. 무배당과 정보없음은 다릅니다」).
const (
	DPSBasisReported     = "reported"       // 공시에 적힌 값 그대로
	DPSBasisNoDividend3y = "no_dividend_3y" // 최근 3개 회계연도 어디에도 배당 값이 없어 0 으로 판정함
	DPSBasisCashPaid     = "cash_paid"      // 선언이 아니라 지급 기준 값(US CommonStockDividendsPerShareCashPaid, D10 56)
)

// DiscDPS 는 공시에서 읽은 주당 배당 · 그 근거 · 결측 사유임. 값이 있으면 근거가 반드시 있고(근거 없는 0 금지),
// 값이 없으면 사유가 반드시 있음. 만드는 길은 아래 네 함수뿐임.
type DiscDPS struct {
	DPS       *ValFact `json:"dps,omitempty"`
	DPSBasis  string   `json:"dps_basis,omitempty"`
	DPSReason string   `json:"dps_reason,omitempty"`
}

func dpsReported(f ValFact) DiscDPS { return DiscDPS{DPS: &f, DPSBasis: DPSBasisReported} }

// dpsCashPaid 는 지급 기준 값임(선언 값이 아님 — 리포트 문구로 이어짐, D10 56).
func dpsCashPaid(f ValFact) DiscDPS { return DiscDPS{DPS: &f, DPSBasis: DPSBasisCashPaid} }

// dpsNoDividend3y 는 무배당 판정임 — 값은 0 으로 고정하고 근거를 붙임.
func dpsNoDividend3y(f ValFact) DiscDPS {
	f.Value = "0"
	return DiscDPS{DPS: &f, DPSBasis: DPSBasisNoDividend3y}
}

func dpsMissing(reason string) DiscDPS { return DiscDPS{DPSReason: reason} }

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
