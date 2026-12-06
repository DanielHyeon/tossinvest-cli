package main

import (
	"fmt"
	"time"
)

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

// gapProxyMaxOffsetMin 은 ONEQ 첫·마지막 체결 오프셋 α·β 의 상한(분)임(design D4, 사람 확정 6b).
const gapProxyMaxOffsetMin = 5

// tradedAt 은 이름표 min 의 실제 체결 봉을 찾음. 없거나 0거래량이면 빈 봉임 — 직전 값으로 채우지 않음.
func tradedAt(rb []minuteBar, min int) (minuteBar, bool) {
	for _, b := range rb {
		if b.min == min {
			return b, b.traded
		}
	}
	return minuteBar{}, false
}

// EntryPrice 는 레인 A 시장가 진입가 = 진입 시각 이름표 봉(KR 09:35, US 10:00 ET)의 종가임.
// 그 봉이 비면 그날 진입 보류(entry_minute_missing, 이월 없음).
func EntryPrice(m Market, day string, bars []Bar) (Outcome, error) {
	s, rb, err := regular(m, day, bars)
	if err != nil {
		return Outcome{}, err
	}
	if b, ok := tradedAt(rb, s.entry); ok {
		return Outcome{Status: StatusFilled, Label: b.label(), Price: b.raw.Close}, nil
	}
	return Outcome{Status: StatusHeld, Reason: ReasonEntryMinuteMissing, Label: hhmm(s.entry)}, nil
}

// SessionOpen 은 종목 시가 = 정규장 첫 실제 체결 봉의 시가임. 갭 판정은 진입 시각에 하므로
// 진입 시각 뒤의 봉은 보지 않음(룩어헤드 방지) — 그때까지 체결이 없으면 판정 불가.
func SessionOpen(m Market, day string, bars []Bar) (Outcome, error) {
	s, rb, err := regular(m, day, bars)
	if err != nil {
		return Outcome{}, err
	}
	for _, b := range rb {
		if b.min > s.entry {
			break
		}
		if b.traded {
			return Outcome{Status: StatusOK, Label: b.label(), Price: b.raw.Open}, nil
		}
	}
	return Outcome{Status: StatusUnavailable, Reason: ReasonOpenMinuteMissing}, nil
}

// KRIndexGap 은 KOSPI 지수 09:01~09:35 봉으로 갭 조건 입력을 만듦. 한 분이라도 비면 판정 불가(D4).
// 시가 = 09:01 봉 시가, 현재가 = 09:35 봉 종가.
func KRIndexGap(day string, bars []Bar) (GapResult, error) {
	s, rb, err := regular(MarketKR, day, bars)
	if err != nil {
		return GapResult{}, err
	}
	var first, last minuteBar
	for min := s.open + 1; min <= s.entry; min++ {
		b, ok := tradedAt(rb, min)
		if !ok {
			return GapResult{Status: StatusUnavailable, Reason: ReasonGapIndexMinuteMissing}, nil
		}
		if min == s.open+1 {
			first = b
		}
		last = b
	}
	return GapResult{Status: StatusOK, OpenLabel: first.label(), Open: first.raw.Open, CurrentLabel: last.label(), Current: last.raw.Close}, nil
}

// USProxyGap 은 ONEQ 실제 체결 봉만으로 갭 조건 입력을 만듦(D10-6 (b)).
// 시가 = 09:30 ET 뒤 첫 체결 봉 종가, 현재가 = 10:00 ET 이하 마지막 체결 봉 종가.
// α = 첫 체결 이름표 − 09:30, β = 10:00 − 마지막 체결 이름표. 어느 쪽이든 5분을 넘으면 판정 불가로 기록함.
func USProxyGap(day string, bars []Bar) (GapResult, error) {
	s, rb, err := regular(MarketUS, day, bars)
	if err != nil {
		return GapResult{}, err
	}
	var trades []minuteBar
	for _, b := range rb {
		if b.min <= s.entry && b.traded {
			trades = append(trades, b)
		}
	}
	if len(trades) == 0 {
		return GapResult{Status: StatusUnavailable, Reason: ReasonGapProxyFirstLate}, nil
	}
	first, last := trades[0], trades[len(trades)-1]
	alpha, beta := first.min-s.open, s.entry-last.min
	g := GapResult{AlphaMin: &alpha, BetaMin: &beta}
	switch {
	case alpha > gapProxyMaxOffsetMin:
		g.Status, g.Reason = StatusUnavailable, ReasonGapProxyFirstLate
	case beta > gapProxyMaxOffsetMin:
		g.Status, g.Reason = StatusUnavailable, ReasonGapProxyLastEarly
	default:
		g.Status = StatusOK
		g.OpenLabel, g.Open = first.label(), first.raw.Close
		g.CurrentLabel, g.Current = last.label(), last.raw.Close
	}
	return g, nil
}

// LimitFill 은 진입 시각에 낸 지정가 매수의 체결을 잼(레인 B, D4).
// 진입 시각 봉 종가 ≤ 지정가면 그 종가에 체결, 아니면 그 뒤 실제 체결 봉 중 저가 ≤ 지정가인 첫 봉에서 지정가에 체결.
// 진입 시각 이전 봉·정규장 밖 봉은 보지 않음. 못 채우면 그날 소멸.
func LimitFill(m Market, day string, bars []Bar, limit string) (Outcome, error) {
	lim, err := parseDecimal("limit", limit)
	if err != nil {
		return Outcome{}, err
	}
	s, rb, err := regular(m, day, bars)
	if err != nil {
		return Outcome{}, err
	}
	if b, ok := tradedAt(rb, s.entry); ok && b.close.Cmp(lim) <= 0 {
		return Outcome{Status: StatusFilled, Label: b.label(), Price: b.raw.Close}, nil
	}
	for _, b := range rb {
		if b.min > s.entry && b.traded && b.low.Cmp(lim) <= 0 {
			return Outcome{Status: StatusFilled, Label: b.label(), Price: limit}, nil
		}
	}
	return Outcome{Status: StatusExpired, Reason: ReasonLimitNotReached}, nil
}

// EntryDayExit 은 진입한 날 진입 이름표 entryLabel(현지 HH:MM) 뒤의 실제 체결 봉으로만 손절·익절을 잼(D4 매도).
// 손절은 장중 정지 주문: 저가 ≤ 손절가면 체결가 = min(손절가, 그 봉 시가). 익절 지정가: 고가 ≥ 지정가면 지정가.
// 같은 봉에 둘 다 닿으면 손절 먼저(보수적 — 봉 안 순서를 모름).
func EntryDayExit(m Market, day string, bars []Bar, entryLabel, stop, takeProfit string) (Outcome, error) {
	et, err := time.Parse("15:04", entryLabel)
	if err != nil {
		return Outcome{}, fmt.Errorf("a233: bad entry label %q: %w", entryLabel, err)
	}
	entry := et.Hour()*60 + et.Minute()
	st, err := parseDecimal("stop", stop)
	if err != nil {
		return Outcome{}, err
	}
	tp, err := parseDecimal("take_profit", takeProfit)
	if err != nil {
		return Outcome{}, err
	}
	_, rb, err := regular(m, day, bars)
	if err != nil {
		return Outcome{}, err
	}
	for _, b := range rb {
		if b.min <= entry || !b.traded {
			continue
		}
		if b.low.Cmp(st) <= 0 {
			price := stop
			if b.open.Cmp(st) < 0 {
				price = b.raw.Open
			}
			return Outcome{Status: StatusStop, Label: b.label(), Price: price}, nil
		}
		if b.high.Cmp(tp) >= 0 {
			return Outcome{Status: StatusTakeProfit, Label: b.label(), Price: takeProfit}, nil
		}
	}
	return Outcome{Status: StatusNone}, nil
}
