package main

import (
	"fmt"
	"math/big"
	"regexp"
	"sort"
	"time"
	_ "time/tzdata" // 시험·실행 환경의 시스템 tzdata 유무와 무관하게 같은 ET 변환을 쓰기 위함
)

// session 은 시장 하나의 정규장 정의임. 이름표 = 봉이 닫히는 시각이라 정규장 이름표는 (open, close] 구간임
// (측정 2026-12-07: KR 09:00 시가 동시호가 체결이 09:01 봉에 실림, US 09:30 이름표는 장 전 1분).
type session struct {
	loc         *time.Location
	open, close int // 현지 자정부터의 분
	entry       int // v4 진입 시각 이름표(KR 09:35, US 10:00 ET)
}

var (
	kst      = time.FixedZone("KST", 9*3600)
	sessions = map[Market]session{
		MarketKR: {loc: kst, open: 9 * 60, close: 15*60 + 30, entry: 9*60 + 35},
		MarketUS: {loc: mustLoadLocation("America/New_York"), open: 9*60 + 30, close: 16 * 60, entry: 10 * 60},
	}
)

func mustLoadLocation(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err) // time/tzdata 를 묶었으므로 실패하면 빌드 결함임
	}
	return loc
}

// minuteBar 는 정규장 봉 하나를 해석한 값임. raw 는 출력에 쓸 원래 문자열을 그대로 가짐.
type minuteBar struct {
	min                    int // 현지 자정부터의 분(이름표)
	raw                    Bar
	open, high, low, close *big.Rat
	traded                 bool // 거래량 > 0. 0거래량 자리채움 봉은 빈 봉(D4)
}

func (b minuteBar) label() string { return hhmm(b.min) }

func hhmm(min int) string { return fmt.Sprintf("%02d:%02d", min/60, min%60) }

func sessionOf(m Market) (session, error) {
	s, ok := sessions[m]
	if !ok {
		return session{}, fmt.Errorf("a233: unknown market %q", m)
	}
	return s, nil
}

// checkDay 는 세션 날짜 형식을 확인함. 날짜가 틀리면 봉이 하나도 안 맞아 「보류」·「소멸」로 위장되므로 먼저 거절함.
func checkDay(day string) error {
	if _, err := time.Parse("2006-01-02", day); err != nil {
		return fmt.Errorf("a233: bad session day %q: %w", day, err)
	}
	return nil
}

// localMinute 는 이름표 ts 를 시장 현지 날짜와 자정부터의 분으로 바꿈. 분 단위가 아닌 시각은 거절함.
func localMinute(s session, ts string) (string, int, error) {
	t, err := time.Parse(time.RFC3339Nano, ts)
	if err != nil {
		return "", 0, fmt.Errorf("a233: bad bar timestamp %q: %w", ts, err)
	}
	if t.Second() != 0 || t.Nanosecond() != 0 {
		return "", 0, fmt.Errorf("a233: bar timestamp %q is not on a minute", ts)
	}
	lt := t.In(s.loc)
	return lt.Format("2006-01-02"), lt.Hour()*60 + lt.Minute(), nil
}

// IsRegularLabel 은 이름표 ts 가 market 의 day(현지 날짜 YYYY-MM-DD) 정규장 봉인지 판정함.
func IsRegularLabel(m Market, day, ts string) (bool, error) {
	s, err := sessionOf(m)
	if err != nil {
		return false, err
	}
	if err := checkDay(day); err != nil {
		return false, err
	}
	d, min, err := localMinute(s, ts)
	if err != nil {
		return false, err
	}
	return s.isRegular(d, min, day), nil
}

// isRegular 는 정규장 판정의 유일한 자리임 — 현지 날짜가 day 이고 이름표가 (open, close] 안.
// IsRegularLabel 과 regular 가 같은 판정을 쓰게 해 한쪽만 고쳐지는 일을 막음.
func (s session) isRegular(d string, min int, day string) bool {
	return d == day && min > s.open && min <= s.close
}

// plainDecimal 은 공식 응답의 음 아닌 10진 표기만 받음. big.Rat.SetString 이 받는 분수("1/3")·지수("1e5")는 거절함.
var plainDecimal = regexp.MustCompile(`^[0-9]+(\.[0-9]+)?$`)

func parseDecimal(field, v string) (*big.Rat, error) {
	if !plainDecimal.MatchString(v) {
		return nil, fmt.Errorf("a233: bad %s decimal %q", field, v)
	}
	r, ok := new(big.Rat).SetString(v)
	if !ok {
		return nil, fmt.Errorf("a233: bad %s decimal %q", field, v)
	}
	return r, nil
}

// regular 는 정규장 봉만 해석해 이름표 오름차순으로 돌려줌. 정규장 밖 봉은 시각만 확인하고 버림
// (가격 문자열이 깨져 있어도 결과에 영향을 주지 않게 함). 정규장 안 중복 이름표는 고르지 않고 거절함.
func regular(m Market, day string, bars []Bar) (session, []minuteBar, error) {
	s, err := sessionOf(m)
	if err != nil {
		return s, nil, err
	}
	if err := checkDay(day); err != nil {
		return s, nil, err
	}
	out := make([]minuteBar, 0, len(bars))
	for _, b := range bars {
		d, min, err := localMinute(s, b.Timestamp)
		if err != nil {
			return s, nil, err
		}
		if !s.isRegular(d, min, day) {
			continue
		}
		mb := minuteBar{min: min, raw: b}
		for _, f := range []struct {
			name string
			v    string
			dst  **big.Rat
		}{{"open", b.Open, &mb.open}, {"high", b.High, &mb.high}, {"low", b.Low, &mb.low}, {"close", b.Close, &mb.close}} {
			if *f.dst, err = parseDecimal(f.name, f.v); err != nil {
				return s, nil, err
			}
		}
		vol, err := parseDecimal("volume", b.Volume)
		if err != nil {
			return s, nil, err
		}
		mb.traded = vol.Sign() > 0
		out = append(out, mb)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].min < out[j].min })
	for i := 1; i < len(out); i++ {
		if out[i].min == out[i-1].min {
			return s, nil, fmt.Errorf("a233: duplicate regular bar label %s %s", day, out[i].label())
		}
	}
	return s, out, nil
}

// RegularBars 는 정규장 봉만 남겨 시각 오름차순으로 돌려줌(0거래량 봉도 남김 — 빈 봉 판정은 원시 함수 몫).
func RegularBars(m Market, day string, bars []Bar) ([]Bar, error) {
	_, rb, err := regular(m, day, bars)
	if err != nil {
		return nil, err
	}
	out := make([]Bar, len(rb))
	for i, b := range rb {
		out[i] = b.raw
	}
	return out, nil
}
