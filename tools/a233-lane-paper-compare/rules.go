package main

import (
	"fmt"
	"math/big"
	"regexp"
	"sort"
	"time"
)

// rules.go 는 일봉 이력과 이평·주봉·월봉·52주 고가 계산임. 레인 A·B 규칙과 (다음 로트의) 백테스트가 같은 함수를 씀.

// dayBar 는 종목 일봉 하나를 해석한 값임.
type dayBar struct {
	date                        string
	open, high, low, close, vol *big.Rat
	rawClose                    string
}

// 규칙 상수(design D5·D6, proposal 레인 A·B). 사람이 바꿀 수 있게 한곳에 모음.
const (
	bars52Weeks   = 250 // 「52주」 = 최근 250 거래일 봉(달력 날짜 대신 거래일 수로 — 휴장 수에 따라 흔들리지 않게 함)
	priorHighBars = 60  // 레인 A 저항 「전고점」 = D 전 60 거래일 고가 최댓값
	avgVolumeBars = 20  // 거래량 20일 평균(D 제외 직전 20봉)
)

// parseSeries 는 종목 일봉을 시장 현지 날짜 오름차순으로 해석함. 시가·고가·저가·종가·거래량 중 하나라도 없거나 고가 < 저가면 거절함.
func parseSeries(m Market, bars []DailyBar) ([]dayBar, error) {
	mi, ok := markets[m]
	if !ok {
		return nil, fmt.Errorf("a233: unknown market %q", m)
	}
	out := make([]dayBar, 0, len(bars))
	for _, b := range bars {
		date, err := dailyDate(mi, b.Timestamp)
		if err != nil {
			return nil, err
		}
		d := dayBar{date: date, rawClose: b.Close}
		for _, f := range []struct {
			name string
			v    string
			dst  **big.Rat
		}{{"daily open", b.Open, &d.open}, {"daily high", b.High, &d.high}, {"daily low", b.Low, &d.low}, {"daily close", b.Close, &d.close}} {
			if *f.dst, err = parsePrice(f.name, f.v); err != nil {
				return nil, err
			}
		}
		// 고가 < 저가 봉은 어떤 공급원에서도 정상일 수 없으므로 값 결함임(외부 리뷰 셋째 묶음 지적 3 「가」, 사람 회신 2026-12-17 3번) —
		// 건너뛰지 않고 기존 값 결함과 같은 길(후보는 그 종목만 daily_invalid, 보유 · 대기 종목은 단계 오류)로 보냄. 고가 = 저가(상하한가)는 정상.
		// 넓은 관계(시가 · 종가가 고저 밖)는 넣지 않음 — 첫 실호출(5.2) 실측 뒤에 정함.
		if d.high.Cmp(d.low) < 0 {
			return nil, fmt.Errorf("a233: daily bar %s high %s below low %s", date, b.High, b.Low)
		}
		if d.vol, err = parseDecimal("daily volume", b.Volume); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].date < out[j].date })
	for i := 1; i < len(out); i++ {
		if out[i].date == out[i-1].date {
			return nil, fmt.Errorf("a233: duplicate daily bar date %s", out[i].date)
		}
	}
	return out, nil
}

// upTo 는 date 이하 봉만 남김(룩어헤드 방지).
func upTo(s []dayBar, date string) []dayBar {
	return s[:sort.Search(len(s), func(i int) bool { return s[i].date > date })]
}

// meanOf 는 마지막 n 개 값의 평균임. 모자라면 오류(0 으로 채우지 않음).
func meanOf(vals []*big.Rat, n int) (*big.Rat, error) {
	if n <= 0 || n > len(vals) {
		return nil, fmt.Errorf("a233: average of %d bars needs %d, have %d", n, n, len(vals))
	}
	sum := new(big.Rat)
	for _, v := range vals[len(vals)-n:] {
		sum.Add(sum, v)
	}
	return sum.Quo(sum, big.NewRat(int64(n), 1)), nil
}

func closes(s []dayBar) []*big.Rat {
	out := make([]*big.Rat, len(s))
	for i, b := range s {
		out[i] = b.close
	}
	return out
}

// maClose 는 n 일 종가 이평임.
func maClose(s []dayBar, n int) (*big.Rat, error) { return meanOf(closes(s), n) }

// avgVolume 은 마지막 봉(D)을 뺀 직전 n 봉의 평균 거래량임.
func avgVolume(s []dayBar, n int) (*big.Rat, error) {
	if len(s) == 0 {
		return nil, fmt.Errorf("a233: no bars for average volume")
	}
	vols := make([]*big.Rat, 0, len(s)-1)
	for _, b := range s[:len(s)-1] {
		vols = append(vols, b.vol)
	}
	return meanOf(vols, n)
}

// period 는 주봉·월봉 하나임(고가 = 기간 최고, 저가 = 기간 최저, 종가 = 기간 마지막 종가). 진행 중인 기간도 포함함.
type period struct {
	key              string
	high, low, close *big.Rat
}

func group(s []dayBar, key func(string) string) []period {
	var out []period
	for _, b := range s {
		k := key(b.date)
		if n := len(out); n > 0 && out[n-1].key == k {
			p := &out[n-1]
			if b.high.Cmp(p.high) > 0 {
				p.high = b.high
			}
			if b.low.Cmp(p.low) < 0 {
				p.low = b.low
			}
			p.close = b.close
			continue
		}
		out = append(out, period{key: k, high: b.high, low: b.low, close: b.close})
	}
	return out
}

// isoWeek 는 날짜의 ISO 주 키("2026-W49")임. 날짜 형식은 해석 단계에서 이미 확인됨.
func isoWeek(date string) string {
	t, err := time.Parse("2006-01-02", date)
	if err != nil {
		return ""
	}
	y, w := t.ISOWeek()
	return fmt.Sprintf("%04d-W%02d", y, w)
}

func weeks(s []dayBar) []period  { return group(s, isoWeek) }
func months(s []dayBar) []period { return group(s, func(d string) string { return d[:7] }) }

func periodCloses(p []period) []*big.Rat {
	out := make([]*big.Rat, len(p))
	for i, x := range p {
		out[i] = x.close
	}
	return out
}

// high52 는 최근 250 거래일 고가 최댓값임. 봉이 모자라면 오류.
func high52(s []dayBar) (*big.Rat, error) {
	if len(s) < bars52Weeks {
		return nil, fmt.Errorf("a233: 52-week high needs %d bars, have %d", bars52Weeks, len(s))
	}
	return maxHigh(s[len(s)-bars52Weeks:]), nil
}

func maxHigh(s []dayBar) *big.Rat {
	h := s[0].high
	for _, b := range s[1:] {
		if b.high.Cmp(h) > 0 {
			h = b.high
		}
	}
	return h
}

// signedDecimal 은 음수를 허용하는 10진 표기임(상승여력 입력 전용).
var signedDecimal = regexp.MustCompile(`^-?[0-9]+(\.[0-9]+)?$`)

func parseSigned(field, v string) (*big.Rat, error) {
	if !signedDecimal.MatchString(v) {
		return nil, fmt.Errorf("a233: bad %s decimal %q", field, v)
	}
	r, ok := new(big.Rat).SetString(v)
	if !ok {
		return nil, fmt.Errorf("a233: bad %s decimal %q", field, v)
	}
	return r, nil
}

// ratio 는 10진 비율 상수를 Rat 으로 만듦(코드 안 상수 전용 — 잘못되면 빌드 결함이라 panic).
func ratio(v string) *big.Rat {
	r, ok := new(big.Rat).SetString(v)
	if !ok {
		panic("a233: bad ratio constant " + v)
	}
	return r
}

func mul(a, b *big.Rat) *big.Rat { return new(big.Rat).Mul(a, b) }
func sub(a, b *big.Rat) *big.Rat { return new(big.Rat).Sub(a, b) }
func add(a, b *big.Rat) *big.Rat { return new(big.Rat).Add(a, b) }
func quo(a, b *big.Rat) *big.Rat { return new(big.Rat).Quo(a, b) }

// atr14 는 s 마지막 봉(신호일 D)까지의 ATR14 임(사람 결정 D10 77 · 78 §5): TR(t) = max(고가−저가, |고가−전일 종가|, |저가−전일 종가|)
// 최근 atrWindow 개의 단순평균(Wilder 평활 아님 — 창 밖 TR 이 값에 남지 않음). TR 하나에 전일 종가가 필요해 봉 atrWindow+1 개를 씀.
// 봉이 모자라거나 창 안 봉의 고가 · 저가 · 전일 종가가 비면 결측(ok=false) — 0 이나 다른 값으로 채우지 않음(첨부 「0으로 대체 금지」).
func atr14(s []dayBar) (*big.Rat, bool) {
	if len(s) < atrWindow+1 {
		return nil, false
	}
	w := s[len(s)-atrWindow-1:]
	trs := make([]*big.Rat, 0, atrWindow)
	for i := 1; i < len(w); i++ {
		b, prev := w[i], w[i-1].close
		// parseSeries 가 빠진 값을 거절하므로 지금 생산 경로에선 봉 부족만 결측이 됨 — 해석 경로가 바뀌어도 0 으로 읽지 않게 둠.
		if b.high == nil || b.low == nil || prev == nil {
			return nil, false
		}
		tr := sub(b.high, b.low)
		for _, x := range []*big.Rat{new(big.Rat).Abs(sub(b.high, prev)), new(big.Rat).Abs(sub(b.low, prev))} {
			if x.Cmp(tr) > 0 {
				tr = x
			}
		}
		trs = append(trs, tr)
	}
	v, err := meanOf(trs, atrWindow)
	return v, err == nil
}

// usableATR14 는 주문 판정에 쓸 수 있는 ATR14 이거나, 못 쓰면 그 사유임: 값 없음(atr14 ok=false — 봉 부족 · 고가/저가/전일 종가 없음)은
// atr_unavailable, 값이 정확히 0(창 안 봉이 전부 평탄 — 데이터가 깨진 날, 음수는 TR 이 절댓값 최대라 안 생김)은 atr_zero. 0 도 결측이라
// 둘 다 하한으로 채우지 않고 주문 없음 — 신규 진입(entryATR) · 물타기 · 레그(laneBSignals) 세 자리가 이 한 규칙을 씀
// (사람 회신 2026-12-10 16:40 1절 「0은 결측이다 … 0에는 atr_zero, 봉 부족에는 atr_unavailable」 · D10 85 V3 결정 3).
func usableATR14(s []dayBar) (*big.Rat, string) {
	atr, ok := atr14(s)
	switch {
	case !ok:
		return nil, ReasonATRUnavailable
	case atr.Sign() <= 0:
		return nil, ReasonATRZero
	}
	return atr, ""
}

// entryATR 은 신규 진입 주문에 실을 진입 ATR 임: s(신호일 D 까지의 봉 — 체결일 D+1 봉은 아직 없음)의 ATR_eff = max(ATR14, 0.0266667 × D 종가)
// (사람 결정 D10 78 · 79 · 81 · 83). 결측이면 atr_unavailable(0 이면 atr_zero — usableATR14), 3 × ATR_eff > 25% × D 종가면 stop_too_wide(손절이 쓸모없는 초변동주),
// D 종가 기준 손절선(종가 − 3 × ATR_eff)이 0 이하면 stop_not_positive — 셋 다 진입 주문을 만들지 않음. 상한 뒤 손절선 ≥ 75% × 종가라
// 마지막 갈래는 1원(1센트) 단위 아래 종가에서만 닿음(맞춤이 0 으로 내림) — 지우지 않고 둠(체결 단계 가드와 같은 stopLine).
func entryATR(m Market, s []dayBar) (*big.Rat, string) {
	// ATR 0(창 안 봉이 전부 평탄)도 결측과 같게 다룸 — 하한으로 채우지 않음(v9 entry_allowed 의 `if atr` 와 같음, 「결측 처리는 그대로」 D10 83).
	// 사유만 atr_zero 로 가름(회신 2026-12-10 16:40 1절).
	atr, why := usableATR14(s)
	if why != "" {
		return nil, why
	}
	closeD := s[len(s)-1].close
	atr = effATR(atr, closeD)
	if mul(stopATRMult, atr).Cmp(mul(maxStopPctOfPrice, closeD)) > 0 {
		return nil, ReasonStopTooWide
	}
	if _, ok := stopLine(m, closeD, atr); !ok {
		return nil, ReasonStopNotPositive
	}
	return atr, ""
}
