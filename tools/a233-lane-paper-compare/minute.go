package main

import (
	"fmt"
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
	// ReasonOpenDelayed 는 그날 개장 시각이 진입 시각 이후라 진입 시각까지 정규장 봉이 있을 수 없다는 판정 불가 사유임
	// (KR 수능일 · 연초 첫 거래일 10:00 개장 등 — 외부 리뷰 3번, 사람 회신 2026-12-15). 「데이터 없음」 류 사유와 리포트에서 가르려고 따로 둠.
	ReasonOpenDelayed = "open_delayed"
)

// openDelayed 는 그날 개장 시각이 진입 시각과 같거나 뒤인지임(개장 시각 이름표 봉은 장 전 1분이라 같은 시각도 진입 봉이 없음).
// 진입 시각은 시장별 절대 시각이라 이런 날은 갭 · 진입가 · 종목 시가를 잴 수 없음 — 빈 값을 정상으로 돌려주지 않고 판정 불가로 끝내려고 한 곳에서 판정함.
func (s session) openDelayed() bool { return s.open >= s.entry }

// gapProxyMaxOffsetMin 은 US 갭 프록시의 첫·마지막 체결 오프셋 α·β 의 상한(분)임(design D4, 사람 확정 6b).
const gapProxyMaxOffsetMin = 5

// tradedAt 은 이름표 min 의 실제 체결 봉을 찾음. 없거나 0거래량이거나 값 결함이면 빈 봉임 — 직전 값으로 채우지 않음.
func tradedAt(rb []minuteBar, min int) (minuteBar, bool) {
	for _, b := range rb {
		if b.min == min {
			return b, b.traded && b.bad == nil
		}
	}
	return minuteBar{}, false
}

// badAt 은 이름표 min 의 봉이 값 결함인지임.
func badAt(rb []minuteBar, min int) bool {
	for _, b := range rb {
		if b.min == min {
			return b.bad != nil
		}
	}
	return false
}

// EntryPrice 는 레인 A 시장가 진입가 = 진입 시각 이름표 봉(KR 09:35, US 10:00 ET)의 종가임.
// 그 봉이 비면 그날 진입 보류(entry_minute_missing, 이월 없음).
func EntryPrice(cal SessionDay, bars []Bar) (Outcome, error) {
	s, rb, err := regular(cal, bars)
	if err != nil {
		return Outcome{}, err
	}
	if s.openDelayed() {
		return Outcome{Status: StatusHeld, Reason: ReasonOpenDelayed, Label: hhmm(s.entry)}, nil // 지연 개장일 — 진입 봉이 있을 수 없어 그날 보류
	}
	if badAt(rb, s.entry) {
		return Outcome{Status: StatusHeld, Reason: ReasonMinuteInvalid, Label: hhmm(s.entry)}, nil // 기준 봉 결함 → 그날 미체결
	}
	if b, ok := tradedAt(rb, s.entry); ok {
		return Outcome{Status: StatusFilled, Label: b.label(), Price: b.raw.Close}, nil
	}
	return Outcome{Status: StatusHeld, Reason: ReasonEntryMinuteMissing, Label: hhmm(s.entry)}, nil
}

// SessionOpen 은 종목 시가 = 정규장 첫 실제 체결 봉의 시가임. 갭 판정은 진입 시각에 하므로
// 진입 시각 뒤의 봉은 보지 않음(룩어헤드 방지) — 그때까지 체결이 없으면 판정 불가.
func SessionOpen(cal SessionDay, bars []Bar) (Outcome, error) {
	s, rb, err := regular(cal, bars)
	if err != nil {
		return Outcome{}, err
	}
	if s.openDelayed() {
		return Outcome{Status: StatusUnavailable, Reason: ReasonOpenDelayed}, nil // 지연 개장일 — 진입 시각까지 봉이 있을 수 없음
	}
	for _, b := range rb {
		if b.min > s.entry {
			break
		}
		if b.bad != nil {
			// 첫 체결 봉보다 앞의 결함 봉이 진짜 첫 체결이었을 수 있어 시가를 모름 → 판정 불가(갭 조건 미적용).
			return Outcome{Status: StatusUnavailable, Reason: ReasonMinuteInvalid}, nil
		}
		if b.traded {
			return Outcome{Status: StatusOK, Label: b.label(), Price: b.raw.Open}, nil
		}
	}
	return Outcome{Status: StatusUnavailable, Reason: ReasonOpenMinuteMissing}, nil
}

// KRIndexGap 은 KOSPI 지수 09:01~09:35 봉으로 갭 조건 입력을 만듦. 한 분이라도 비면 판정 불가(D4).
// 시가 = 09:01 봉 시가, 현재가 = 09:35 봉 종가.
func KRIndexGap(cal SessionDay, bars []Bar) (GapResult, error) {
	if cal.Market != MarketKR {
		return GapResult{}, fmt.Errorf("a233: KRIndexGap needs a KR session, got %q", cal.Market)
	}
	s, rb, err := regular(cal, bars)
	if err != nil {
		return GapResult{}, err
	}
	if s.openDelayed() {
		// 지연 개장일엔 아래 고리가 한 번도 안 돌아 빈 시가 · 현재가가 StatusOK 로 나갔음(외부 리뷰 3번) — 판정 불가로 끝냄.
		return GapResult{Status: StatusUnavailable, Reason: ReasonOpenDelayed}, nil
	}
	var first, last minuteBar
	for min := s.open + 1; min <= s.entry; min++ {
		if badAt(rb, min) {
			return GapResult{Status: StatusUnavailable, Reason: ReasonMinuteInvalid}, nil
		}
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

// USProxyGap 은 갭 프록시 ETF 의 실제 체결 봉만으로 갭 조건 입력을 만듦(D10-6 (b) — 종목은 받는 쪽이 정함, D10 180).
// 시가 = 09:30 ET 뒤 첫 체결 봉 종가, 현재가 = 10:00 ET 이하 마지막 체결 봉 종가.
// α = 첫 체결 이름표 − 09:30, β = 10:00 − 마지막 체결 이름표. 어느 쪽이든 5분을 넘으면 판정 불가로 기록함.
func USProxyGap(cal SessionDay, bars []Bar) (GapResult, error) {
	if cal.Market != MarketUS {
		return GapResult{}, fmt.Errorf("a233: USProxyGap needs a US session, got %q", cal.Market)
	}
	s, rb, err := regular(cal, bars)
	if err != nil {
		return GapResult{}, err
	}
	if s.openDelayed() {
		return GapResult{Status: StatusUnavailable, Reason: ReasonOpenDelayed}, nil // 지연 개장일 — 「첫 체결 늦음」 이 아니라 개장 지연으로 가름
	}
	var trades []minuteBar
	for _, b := range rb {
		if b.min <= s.entry && b.bad != nil {
			return GapResult{Status: StatusUnavailable, Reason: ReasonMinuteInvalid}, nil
		}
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
func LimitFill(cal SessionDay, bars []Bar, limit string) (Outcome, error) {
	lim, err := parseDecimal("limit", limit)
	if err != nil {
		return Outcome{}, err
	}
	s, rb, err := regular(cal, bars)
	if err != nil {
		return Outcome{}, err
	}
	if badAt(rb, s.entry) {
		return Outcome{Status: StatusUnavailable, Reason: ReasonMinuteInvalid}, nil
	}
	if b, ok := tradedAt(rb, s.entry); ok && b.close.Cmp(lim) <= 0 {
		return Outcome{Status: StatusFilled, Label: b.label(), Price: b.raw.Close}, nil
	}
	for _, b := range rb {
		if b.min <= s.entry {
			continue
		}
		// 판정 구간의 결함 봉에서 지정가에 닿았을 수 있으므로 뒤의 유효 봉으로 체결하지 않고 그날 미체결.
		if b.bad != nil {
			return Outcome{Status: StatusUnavailable, Reason: ReasonMinuteInvalid}, nil
		}
		if b.traded && b.low.Cmp(lim) <= 0 {
			return Outcome{Status: StatusFilled, Label: b.label(), Price: limit}, nil
		}
	}
	return Outcome{Status: StatusExpired, Reason: ReasonLimitNotReached}, nil
}
