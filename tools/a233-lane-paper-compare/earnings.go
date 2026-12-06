package main

import "fmt"

// US 실적 발표 추정 구간(design D5). EDGAR 에는 미래 일정이 없어 직전 연도 같은 분기 8-K(Item 2.02) 접수일로 추정함.
const (
	EarnStatusOK   = "ok"
	EarnStatusHold = "hold"

	EarnReasonPriorYearMissing = "earnings_prior_year_8k_missing" // 직전 연도 8-K 없음 → 신규 매수 보류
	EarnNotHeldWindow          = "earnings_window_estimate"       // 리포트 「미보유 사유: 실적 추정 구간」
)

// EarnInput 은 종목·분기 하나의 추정 입력임. 날짜는 ET 기준 YYYY-MM-DD, TradingDays 는 오름차순 거래일 목록.
type EarnInput struct {
	Symbol              string   `json:"symbol"`
	Quarter             string   `json:"quarter"`
	PriorYearFilingDate *string  `json:"prior_year_filing_date,omitempty"`
	ActualFilingDate    *string  `json:"actual_filing_date,omitempty"`
	TradingDays         []string `json:"trading_days"`
}

// EarnRecord 는 추정 구간 기록임. EstimateError 는 실제 8-K 가 있고 구간이 있을 때만 값을 가짐.
type EarnRecord struct {
	Symbol        string `json:"symbol"`
	Quarter       string `json:"quarter"`
	Status        string `json:"status"`
	Reason        string `json:"reason,omitempty"`
	EstimatedDate string `json:"earnings_estimated_date,omitempty"`
	WindowStart   string `json:"window_start,omitempty"`
	WindowEnd     string `json:"window_end,omitempty"`
	ActualDate    string `json:"earnings_actual_date,omitempty"`
	EstimateError *bool  `json:"estimate_error,omitempty"`
}

// earnWindowTradingDays 는 추정일 앞뒤로 보는 거래일 수임(사람 확정 2026-12-07, ±3 거래일).
const earnWindowTradingDays = 3

// earnCheckDays 는 거래일 목록이 올바른 날짜이고 엄격히 오름차순(중복 없음)인지 확인함.
func earnCheckDays(days []string) error {
	for i, d := range days {
		if _, err := valParseDay("trading day", d); err != nil {
			return err
		}
		if i > 0 && days[i-1] >= d {
			return fmt.Errorf("a233: trading days not strictly ascending at %s", d)
		}
	}
	return nil
}

// EarnEstimate 는 추정 구간 기록을 만듦.
//   - 추정일 = 직전 연도 같은 분기 8-K 접수일의 1년 뒤 같은 달력 날짜(2월 29일은 3월 1일로 넘어감).
//   - 구간 = 추정일보다 앞선 거래일 중 3번째 ~ 추정일보다 뒤인 거래일 중 3번째(양끝 포함). 추정일이 거래일이면 그날도 안에 듦.
//   - 직전 연도 8-K 가 없으면 hold — 그 종목은 신규 매수 보류.
//   - 실제 8-K 가 있으면 기록하고, 구간이 있을 때만 구간 밖 여부를 estimate_error 로 남김. 추정이 틀린 매수는 위반으로 세지 않음.
//
// 거래일 목록이 구간 양끝까지 닿지 않으면 구간을 줄이지 않고 오류를 냄(호출자가 목록을 넓혀야 함).
func EarnEstimate(in EarnInput) (EarnRecord, error) {
	r := EarnRecord{Symbol: in.Symbol, Quarter: in.Quarter, Status: EarnStatusOK}
	if err := earnCheckDays(in.TradingDays); err != nil {
		return r, err
	}
	if in.ActualFilingDate != nil {
		if _, err := valParseDay("actual 8-K", *in.ActualFilingDate); err != nil {
			return r, err
		}
		r.ActualDate = *in.ActualFilingDate
	}
	if in.PriorYearFilingDate == nil {
		r.Status, r.Reason = EarnStatusHold, EarnReasonPriorYearMissing
		return r, nil
	}
	prior, err := valParseDay("prior-year 8-K", *in.PriorYearFilingDate)
	if err != nil {
		return r, err
	}
	est := prior.AddDate(1, 0, 0).Format("2006-01-02")
	var before, after []string
	for _, d := range in.TradingDays {
		switch {
		case d < est:
			before = append(before, d)
		case d > est && len(after) < earnWindowTradingDays:
			after = append(after, d)
		}
	}
	if len(before) < earnWindowTradingDays || len(after) < earnWindowTradingDays {
		return r, fmt.Errorf("a233: trading days do not cover ±%d around estimated earnings date %s", earnWindowTradingDays, est)
	}
	r.EstimatedDate = est
	r.WindowStart, r.WindowEnd = before[len(before)-earnWindowTradingDays], after[earnWindowTradingDays-1]
	if r.ActualDate != "" {
		outside := r.ActualDate < r.WindowStart || r.ActualDate > r.WindowEnd
		r.EstimateError = &outside
	}
	return r, nil
}

// EarnNotHeldReason 은 day(신규 매수일, ET YYYY-MM-DD)에 이 종목을 새로 사지 않는 사유임. 살 수 있으면 "".
// 영값·깨진 레코드(모르는 상태, 구간 날짜 없음)는 「매수 가능」으로 새지 않게 오류로 거절함(fail-closed).
func EarnNotHeldReason(r EarnRecord, day string) (string, error) {
	if _, err := valParseDay("buy day", day); err != nil {
		return "", err
	}
	switch r.Status {
	case EarnStatusHold:
		return EarnReasonPriorYearMissing, nil
	case EarnStatusOK:
	default:
		return "", fmt.Errorf("a233: earnings record for %q has unknown status %q", r.Symbol, r.Status)
	}
	if _, err := valParseDay("earnings window start", r.WindowStart); err != nil {
		return "", err
	}
	if _, err := valParseDay("earnings window end", r.WindowEnd); err != nil {
		return "", err
	}
	if r.WindowStart > r.WindowEnd {
		return "", fmt.Errorf("a233: earnings window for %q inverted: %s > %s", r.Symbol, r.WindowStart, r.WindowEnd)
	}
	if day >= r.WindowStart && day <= r.WindowEnd {
		return EarnNotHeldWindow, nil
	}
	return "", nil
}
