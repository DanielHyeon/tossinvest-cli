package main

// History 는 시장 지수 일봉 이력의 깊이 기록임(design D7 — inputs.json·리포트 첫머리).
type History struct {
	Bars           int    `json:"bars"`
	OldestDate     string `json:"oldest_date"`
	FirstMA200Date string `json:"first_ma200_date,omitempty"`
}

// RegimeResult 는 하루의 국면 판정임. Reason 이 있으면 판정 불가라 방어로 대체한 것임.
type RegimeResult struct {
	AsOf   string `json:"as_of"`
	Regime string `json:"regime"`
	Reason string `json:"reason,omitempty"`
	Bars   int    `json:"bars"`
}

const (
	RegimeOffense = "offense"
	RegimeNeutral = "neutral"
	RegimeDefense = "defense"

	ReasonMA200Unavailable    = "ma200_unavailable"
	ReasonRegimeRuleUndefined = "regime_rule_undefined"
)

func DailyHistory(m Market, bars []DailyBar) (History, error) {
	return History{}, errNotImplemented
}

func RegimeAt(m Market, bars []DailyBar, asOf string) (RegimeResult, error) {
	return RegimeResult{}, errNotImplemented
}
