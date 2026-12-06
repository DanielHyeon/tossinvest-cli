package main

// Outcome 은 분봉 원시 함수 하나의 결과임. Label 은 현지 HH:MM 이름표, Price 는 봉 또는 파라미터의 원래 문자열.
type Outcome struct {
	Status string `json:"status"`
	Reason string `json:"reason,omitempty"`
	Label  string `json:"label,omitempty"`
	Price  string `json:"price,omitempty"`
}

// GapResult 는 갭 조건 판정 입력(시가·진입 시각 가격)과 판정 가능 여부임.
type GapResult struct {
	Status       string `json:"status"`
	Reason       string `json:"reason,omitempty"`
	OpenLabel    string `json:"open_label,omitempty"`
	Open         string `json:"open,omitempty"`
	CurrentLabel string `json:"current_label,omitempty"`
	Current      string `json:"current,omitempty"`
	AlphaMin     *int   `json:"alpha_min,omitempty"`
	BetaMin      *int   `json:"beta_min,omitempty"`
}

const (
	StatusFilled      = "filled"
	StatusHeld        = "held"
	StatusOK          = "ok"
	StatusUnavailable = "unavailable"
	StatusExpired     = "expired"
	StatusStop        = "stop"
	StatusTakeProfit  = "take_profit"
	StatusNone        = "none"

	ReasonEntryMinuteMissing    = "entry_minute_missing"
	ReasonOpenMinuteMissing     = "open_minute_missing"
	ReasonGapIndexMinuteMissing = "gap_index_minute_missing"
	ReasonGapProxyFirstLate     = "gap_proxy_first_trade_late"
	ReasonGapProxyLastEarly     = "gap_proxy_last_trade_early"
	ReasonLimitNotReached       = "limit_not_reached"
)

func EntryPrice(m Market, day string, bars []Bar) (Outcome, error) {
	return Outcome{}, errNotImplemented
}

func SessionOpen(m Market, day string, bars []Bar) (Outcome, error) {
	return Outcome{}, errNotImplemented
}

func KRIndexGap(day string, bars []Bar) (GapResult, error) {
	return GapResult{}, errNotImplemented
}

func USProxyGap(day string, bars []Bar) (GapResult, error) {
	return GapResult{}, errNotImplemented
}

func LimitFill(m Market, day string, bars []Bar, limit string) (Outcome, error) {
	return Outcome{}, errNotImplemented
}

func EntryDayExit(m Market, day string, bars []Bar, entryLabel, stop, takeProfit string) (Outcome, error) {
	return Outcome{}, errNotImplemented
}
