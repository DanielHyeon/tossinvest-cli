package main

import (
	"fmt"
	"math/big"
	"regexp"
	"sort"
	"time"
	_ "time/tzdata" // 시험·실행 환경의 시스템 tzdata 유무와 무관하게 같은 ET 변환을 쓰기 위함
)

// marketInfo 는 시장의 고정 속성임. 정규장 시각은 날마다 달력 입력(SessionDay)으로 받음.
type marketInfo struct {
	loc             *time.Location
	entry           int // v4 진입 시각 이름표(KR 09:35, US 10:00 ET), 현지 자정부터의 분
	auctionLabelMin int // 폐장 시각 뒤로 정규장에 넣는 이름표 분 수(KR 종가 동시호가 체결 봉)
}

var (
	kst     = time.FixedZone("KST", 9*3600)
	markets = map[Market]marketInfo{
		// KR: 폐장 시각 +1분 이름표(15:30 종가 동시호가 체결이 실리는 15:31 봉)까지 정규장 — 사람 결정 3a(2026-12-07),
		// 측정 kr-daily-vs-minute-2026-12-07(4/4 건 15:31 봉에 동시호가 체결).
		MarketKR: {loc: kst, entry: 9*60 + 35, auctionLabelMin: 1},
		MarketUS: {loc: mustLoadLocation("America/New_York"), entry: 10 * 60},
	}
)

// session 은 하루의 정규장 정의임. 이름표 = 봉이 닫히는 시각이라 정규장 이름표는 (open, close] 구간임
// (측정 2026-12-07: KR 09:00 시가 동시호가 체결이 09:01 봉에 실림, US 09:30 이름표는 장 전 1분).
// KR 의 close 는 폐장 시각 +1분(종가 동시호가 봉)까지 넣은 값임.
type session struct {
	loc         *time.Location
	day         string
	open, close int // 현지 자정부터의 분(close 는 동시호가 이름표까지 넣은 값)
	entry       int
}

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
	traded                 bool  // 거래량 > 0. 0거래량 자리채움 봉은 빈 봉(D4)
	bad                    error // 값 결함(가격·거래량 파싱 실패) — 그 봉만 버림: 체결 0 · 직전 값 채움 0(사용자 넷째 답 5번)
}

func (b minuteBar) label() string { return hhmm(b.min) }

func hhmm(min int) string { return fmt.Sprintf("%02d:%02d", min/60, min%60) }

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

// IsRegularLabel 은 이름표 ts 가 달력 입력 cal 의 정규장 봉인지 판정함.
func IsRegularLabel(cal SessionDay, ts string) (bool, error) {
	s, err := cal.session()
	if err != nil {
		return false, err
	}
	d, min, err := localMinute(s, ts)
	if err != nil {
		return false, err
	}
	return s.isRegular(d, min), nil
}

// isRegular 는 정규장 판정의 유일한 자리임 — 현지 날짜가 day 이고 이름표가 (open, close] 안.
// IsRegularLabel 과 regular 가 같은 판정을 쓰게 해 한쪽만 고쳐지는 일을 막음.
func (s session) isRegular(d string, min int) bool {
	return d == s.day && min > s.open && min <= s.close
}

// plainDecimal 은 공식 응답의 음 아닌 10진 표기만 받음. big.Rat.SetString 이 받는 분수("1/3")·지수("1e5")는 거절함.
var plainDecimal = regexp.MustCompile(`^[0-9]+(\.[0-9]+)?$`)

// parsePrice 는 가격 필드(시가·고가·저가·종가)임: 0 은 체결가·평단·비율의 나눗셈을 깨므로 양수만 받음.
func parsePrice(field, v string) (*big.Rat, error) {
	r, err := parseDecimal(field, v)
	if err == nil && r.Sign() <= 0 {
		err = fmt.Errorf("a233: %s price must be positive, got %q", field, v)
	}
	return r, err
}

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
// 정규장 안 봉의 값 결함은 오류가 아니라 그 봉에 bad 로 표시함(이름표는 알므로 결함 자리를 셀 수 있음) — 시각 결함은 여전히 오류.
func regular(cal SessionDay, bars []Bar) (session, []minuteBar, error) {
	s, err := cal.session()
	if err != nil {
		return s, nil, err
	}
	out := make([]minuteBar, 0, len(bars))
	for _, b := range bars {
		d, min, err := localMinute(s, b.Timestamp)
		if err != nil {
			return s, nil, err
		}
		if !s.isRegular(d, min) {
			continue
		}
		mb := minuteBar{min: min, raw: b}
		for _, f := range []struct {
			name string
			v    string
			dst  **big.Rat
		}{{"open", b.Open, &mb.open}, {"high", b.High, &mb.high}, {"low", b.Low, &mb.low}, {"close", b.Close, &mb.close}} {
			if *f.dst, err = parsePrice(f.name, f.v); err != nil {
				mb.bad = err
				break
			}
		}
		if mb.bad == nil {
			vol, err := parseDecimal("volume", b.Volume)
			switch {
			case err != nil:
				mb.bad = err
			case mb.high.Cmp(mb.low) < 0:
				// 고가 < 저가 봉은 네 가격이 다 읽혀도 값 결함으로 봄(외부 리뷰 1번 「가」, D10 125) — 그 저가로 손절이 서거나
				// 체결가 · 기준가가 되면 안 되므로 기존 결함 봉과 같은 길(가격 nil · minute_invalid · 다음 유효 봉에서 지연 손절)로 보냄.
				// 시가 · 종가가 고저 밖인 넓은 관계 위반은 넣지 않음 — 실측(r1d2-barscan) 0건이고 그 봉의 저가 · 고가 자체는 모순이 없음.
				mb.bad = fmt.Errorf("a233: high %s below low %s", b.High, b.Low)
			default:
				mb.traded = vol.Sign() > 0
			}
		}
		if mb.bad != nil {
			mb.open, mb.high, mb.low, mb.close = nil, nil, nil, nil
		}
		out = append(out, mb)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].min < out[j].min })
	for i := 1; i < len(out); i++ {
		if out[i].min == out[i-1].min {
			return s, nil, fmt.Errorf("a233: duplicate regular bar label %s %s", s.day, out[i].label())
		}
	}
	return s, out, nil
}

// RegularBars 는 정규장 봉만 남겨 시각 오름차순으로 돌려줌(0거래량 봉도 남김 — 빈 봉 판정은 원시 함수 몫).
func RegularBars(cal SessionDay, bars []Bar) ([]Bar, error) {
	_, rb, err := regular(cal, bars)
	if err != nil {
		return nil, err
	}
	out := make([]Bar, len(rb))
	for i, b := range rb {
		if b.bad != nil {
			return nil, b.bad // 내보내는 봉 목록은 결함을 그대로 오류로 둠(받는 쪽이 결함 봉을 정상 봉으로 쓰지 않게)
		}
		out[i] = b.raw
	}
	return out, nil
}
