package main

import (
	"fmt"
	"math/big"
)

// Fills 는 「체결을 재는 부분」의 seam 임. 규칙(계좌 하루 전진)은 이 인터페이스로만 가격을 봄.
// 실시간 구현은 MinuteFills(그날 정규장 1분봉, design D4), 백테스트(다음 로트, D11)는 일봉 근사 구현을 넣음.
// 다른 것은 체결 입력뿐이고 규칙 함수는 같음.
type Fills interface {
	// Entry 는 레인 A 시장가 진입가(진입 시각 이름표 봉 종가)임. 못 재면 Status 가 filled 가 아님.
	Entry(symbol string) (Outcome, error)
	// StockOpen 은 갭 조건용 종목 시가(진입 시각까지의 첫 체결 봉 시가)임.
	StockOpen(symbol string) (Outcome, error)
	// IndexGap 은 갭 조건용 지수 시가·현재가임(KR KOSPI 지수, US 갭 프록시 ETF).
	IndexGap() (GapResult, error)
	// Limit 은 레인 B 지정가 매수의 체결임.
	Limit(symbol, limit string) (Outcome, error)
	// Bars 는 그날 정규장 실제 체결 분봉을 시간 순서로 돌려줌(after 이름표 뒤만, "" 이면 첫 봉부터).
	// 값 결함 봉도 bad 가 표시된 채 그 자리에 들어 있음(체결에 쓰지 않음 — 받는 쪽이 지연 손절 · minute_invalid 를 셈).
	// unavailable 이 비어 있지 않으면 그 종목의 그날 청산 판정은 판정 불가임(일봉으로 대신하지 않음).
	Bars(symbol, after string) (bars []minuteBar, unavailable string, err error)
	// Matches 는 체결 입력이 그 시장·날짜의 것인지 확인함. 다른 날 달력이면 모든 봉이 정규장 밖으로 버려져
	// 손절 판정이 조용히 빠지므로 오류로 거절함.
	Matches(m Market, day string) error
}

const (
	ReasonCalendarMissing   = "calendar_missing"   // 그날 달력 입력을 못 받음 → 가격 판정 불가
	ReasonMarketHoliday     = "market_holiday"     // 휴장일
	ReasonMinuteUnavailable = "minute_unavailable" // 그 종목·지수의 1분봉 조회 실패(확인 불가)
	ReasonMinuteInvalid     = "minute_invalid"     // 분봉 값 결함(파싱 실패) — 그 봉만 버림, 매수 기준 봉·지정가 구간이면 그날 미체결
)

// MinuteFills 는 실시간 체결 구현임(design D4). Cal 이 nil 이면 모든 가격 판정이 판정 불가임(로트 0 리뷰 적대 #2).
type MinuteFills struct {
	Cal    *SessionDay      // 그날 정규장 달력 입력
	Index  []Bar            // 지수 1분봉(KR KOSPI, US 갭 프록시 — 종목은 IndexSymbol). nil = 조회 실패
	Stocks map[string][]Bar // 종목별 1분봉. 키 없음 = 조회 실패(확인 불가), 빈 슬라이스 = 받았지만 봉 없음
	// IndexSymbol 은 이 단계의 갭 조건이 쓰는 지수 종목임(D10 180 — 분봉을 요청했으면 그 종목). 리포트만 읽고 갭 계산은 읽지 않음 — 기록이
	// 판정을 바꾸지 않게. 분봉을 못 받거나 요청하지 않은 날(달력 없음 · 휴장)에도 적음. 빈 값 = 이 칸이 생기기 전에 쓴 단계이고,
	// omitempty 라 옛 inputs.json 을 다시 써도 바이트가 그대로임.
	IndexSymbol string `json:"IndexSymbol,omitempty"`
}

// calendar 는 쓸 수 있는 달력 입력을 돌려주거나 판정 불가 사유를 돌려줌.
func (f MinuteFills) calendar() (SessionDay, string) {
	switch {
	case f.Cal == nil:
		return SessionDay{}, ReasonCalendarMissing
	case f.Cal.Holiday:
		return SessionDay{}, ReasonMarketHoliday
	}
	return *f.Cal, ""
}

func (f MinuteFills) stock(symbol string) (SessionDay, []Bar, string) {
	cal, why := f.calendar()
	if why != "" {
		return cal, nil, why
	}
	bars, ok := f.Stocks[symbol]
	if !ok {
		return cal, nil, ReasonMinuteUnavailable
	}
	return cal, bars, ""
}

func (f MinuteFills) Matches(m Market, day string) error {
	if f.Cal != nil && (f.Cal.Market != m || f.Cal.Day != day) {
		return fmt.Errorf("a233: fills calendar %s %s does not match day input %s %s", f.Cal.Market, f.Cal.Day, m, day)
	}
	return nil
}

func (f MinuteFills) Entry(symbol string) (Outcome, error) {
	cal, bars, why := f.stock(symbol)
	if why != "" {
		return Outcome{Status: StatusUnavailable, Reason: why}, nil
	}
	return EntryPrice(cal, bars)
}

func (f MinuteFills) StockOpen(symbol string) (Outcome, error) {
	cal, bars, why := f.stock(symbol)
	if why != "" {
		return Outcome{Status: StatusUnavailable, Reason: why}, nil
	}
	return SessionOpen(cal, bars)
}

func (f MinuteFills) IndexGap() (GapResult, error) {
	cal, why := f.calendar()
	if why == "" && f.Index == nil {
		why = ReasonMinuteUnavailable
	}
	if why != "" {
		return GapResult{Status: StatusUnavailable, Reason: why}, nil
	}
	if cal.Market == MarketKR {
		return KRIndexGap(cal, f.Index)
	}
	return USProxyGap(cal, f.Index)
}

func (f MinuteFills) Limit(symbol, limit string) (Outcome, error) {
	cal, bars, why := f.stock(symbol)
	if why != "" {
		return Outcome{Status: StatusUnavailable, Reason: why}, nil
	}
	return LimitFill(cal, bars, limit)
}

func (f MinuteFills) Bars(symbol, after string) ([]minuteBar, string, error) {
	cal, bars, why := f.stock(symbol)
	if why != "" {
		return nil, why, nil
	}
	return tradedBars(cal, bars, after)
}

// tradedBars 는 정규장 실제 체결 봉(0거래량 자리채움 제외)과 값 결함 봉(bad 표시)을 after 이름표 뒤로 시간 순서대로 돌려줌.
// 체결 없는 분에는 체결을 만들지 않음(사람 결정 1a).
func tradedBars(cal SessionDay, bars []Bar, after string) ([]minuteBar, string, error) {
	start := -1
	if after != "" {
		m, err := clockMinute("after label", after)
		if err != nil {
			return nil, "", err
		}
		start = m
	}
	_, rb, err := regular(cal, bars)
	if err != nil {
		return nil, "", err
	}
	out := make([]minuteBar, 0, len(rb))
	for _, b := range rb {
		if (b.traded || b.bad != nil) && b.min > start {
			out = append(out, b)
		}
	}
	return out, "", nil
}

// gapChange 는 (현재가 ÷ 시가 − 1) 임.
func gapChange(open, current string) (*big.Rat, error) {
	o, err := parseDecimal("gap open", open)
	if err != nil {
		return nil, err
	}
	c, err := parseDecimal("gap current", current)
	if err != nil {
		return nil, err
	}
	if o.Sign() == 0 {
		return nil, fmt.Errorf("a233: gap open is zero")
	}
	return sub(quo(c, o), ratio("1")), nil
}
