package main

import (
	"fmt"
	"math/big"
	"sort"
	"time"
)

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

// 이평 길이(일). 200일선은 국면 판정의 필수 입력이라 봉이 모자라면 계산하지 않고 판정 불가로 둠(D7).
const (
	ma20Days  = 20
	ma200Days = 200
)

type dailyClose struct {
	date  string // 시장 현지 날짜
	close *big.Rat
}

// dailyCloses 는 일봉을 시장 현지 날짜 오름차순으로 해석함. ONEQ 일봉 시각은 ET 자정이라 ET 로 날짜를 읽음.
// 같은 날짜 두 봉은 고르지 않고 거절함.
func dailyCloses(m Market, bars []DailyBar) ([]dailyClose, error) {
	s, err := sessionOf(m)
	if err != nil {
		return nil, err
	}
	out := make([]dailyClose, 0, len(bars))
	for _, b := range bars {
		t, err := time.Parse(time.RFC3339Nano, b.Timestamp)
		if err != nil {
			return nil, fmt.Errorf("a233: bad daily timestamp %q: %w", b.Timestamp, err)
		}
		c, err := parseDecimal("daily close", b.Close)
		if err != nil {
			return nil, err
		}
		out = append(out, dailyClose{date: t.In(s.loc).Format("2006-01-02"), close: c})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].date < out[j].date })
	for i := 1; i < len(out); i++ {
		if out[i].date == out[i-1].date {
			return nil, fmt.Errorf("a233: duplicate daily bar date %s", out[i].date)
		}
	}
	return out, nil
}

// DailyHistory 는 가장 오래된 일봉 날짜와 200일선을 처음 계산할 수 있는 날(200번째 봉 날짜)을 돌려줌.
// 200개 미만이면 첫 계산일은 비워 둠.
func DailyHistory(m Market, bars []DailyBar) (History, error) {
	dc, err := dailyCloses(m, bars)
	if err != nil {
		return History{}, err
	}
	if len(dc) == 0 {
		return History{}, fmt.Errorf("a233: no daily bars")
	}
	h := History{Bars: len(dc), OldestDate: dc[0].date}
	if len(dc) >= ma200Days {
		h.FirstMA200Date = dc[ma200Days-1].date
	}
	return h, nil
}

// mean 은 마지막 n 개 종가의 평균임.
func mean(dc []dailyClose, n int) *big.Rat {
	sum := new(big.Rat)
	for _, d := range dc[len(dc)-n:] {
		sum.Add(sum, d.close)
	}
	return sum.Quo(sum, big.NewRat(int64(n), 1))
}

// RegimeAt 은 asOf(시장 현지 날짜) 장 마감 기준 국면을 판정함. asOf 이하 봉만 씀(룩어헤드 방지).
// 공격 = 종가가 20·200일선 위, 중립 = 20일선 위·200일선 아래, 방어 = 둘 다 아래. 「위」는 종가 > 이평.
// 200일선을 못 내면(봉 < 200) 방어 + ma200_unavailable, 규칙에 없는 조합(20일선 아래·200일선 위)은 방어 + regime_rule_undefined.
func RegimeAt(m Market, bars []DailyBar, asOf string) (RegimeResult, error) {
	if _, err := time.Parse("2006-01-02", asOf); err != nil {
		return RegimeResult{}, fmt.Errorf("a233: bad as-of date %q: %w", asOf, err)
	}
	dc, err := dailyCloses(m, bars)
	if err != nil {
		return RegimeResult{}, err
	}
	n := sort.Search(len(dc), func(i int) bool { return dc[i].date > asOf })
	avail := dc[:n]
	r := RegimeResult{AsOf: asOf, Bars: n}
	if n < ma200Days {
		r.Regime, r.Reason = RegimeDefense, ReasonMA200Unavailable
		return r, nil
	}
	last := avail[n-1].close
	above20 := last.Cmp(mean(avail, ma20Days)) > 0
	above200 := last.Cmp(mean(avail, ma200Days)) > 0
	switch {
	case above20 && above200:
		r.Regime = RegimeOffense
	case above20:
		r.Regime = RegimeNeutral
	case !above200:
		r.Regime = RegimeDefense
	default:
		r.Regime, r.Reason = RegimeDefense, ReasonRegimeRuleUndefined
	}
	return r, nil
}
