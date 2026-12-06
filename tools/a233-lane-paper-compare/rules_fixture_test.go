package main

// rules_fixture_test.go 는 계좌·레인 시험용 입력을 코드로 만듦. 외부 호출 없음.

import (
	"fmt"
	"testing"
	"time"
)

// dspec 은 시험용 일봉 하나의 가격·거래량임.
type dspec struct{ o, h, l, c, v string }

func flatSpec(price, vol string) dspec { return dspec{price, price, price, price, vol} }

// tradingDays 는 start(시장 현지 날짜)부터 평일 n 개를 만듦(휴장 없음 — 시험 달력).
func tradingDays(t *testing.T, start string, n int) []string {
	t.Helper()
	d, err := time.Parse("2006-01-02", start)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for len(out) < n {
		if d.Weekday() != time.Saturday && d.Weekday() != time.Sunday {
			out = append(out, d.Format("2006-01-02"))
		}
		d = d.AddDate(0, 0, 1)
	}
	return out
}

// dailyFor 는 days[i] 에 specs[i] 를 놓은 일봉을 공식 응답 모양(현지 자정의 +09:00 표기, 최신 먼저)으로 만듦.
func dailyFor(t *testing.T, m Market, days []string, specs []dspec) []DailyBar {
	t.Helper()
	if len(days) != len(specs) {
		t.Fatalf("dailyFor: %d days, %d specs", len(days), len(specs))
	}
	loc := marketLoc(t, m)
	out := make([]DailyBar, 0, len(days))
	for i := len(days) - 1; i >= 0; i-- {
		d, err := time.ParseInLocation("2006-01-02", days[i], loc)
		if err != nil {
			t.Fatal(err)
		}
		s := specs[i]
		out = append(out, DailyBar{Timestamp: d.In(kstZone).Format("2006-01-02T15:04:05.000-07:00"), Open: s.o, High: s.h, Low: s.l, Close: s.c, Volume: s.v})
	}
	return out
}

// risingIndex 는 n 일 동안 오르는 지수 종가임(국면 공격).
func risingIndex(n int) []dspec {
	out := make([]dspec, n)
	for i := range out {
		out[i] = flatSpec(fmt.Sprint(2000+i), "1")
	}
	return out
}

// laneAPullback 은 레인 A 「20일선 위 눌림」 신호가 마지막 날에 나는 n 봉(n ≥ 260)임.
// 1000+i 로 오르다가 마지막 날 시가 1262·고가 1272·저가 1240·종가 1270(20일선 1250.05 를 저가가 건드리고 위에서 마감),
// 전고점 1263(D 전 60봉) 위라 추격 금지 아님, 항목 7 = 2(일·주·월 추세 위, 52주 고가 1272 대비 -10% 이내).
func laneAPullback(n int) []dspec {
	out := make([]dspec, n)
	for i := 0; i < n-1; i++ {
		c := 1000 + i - (n - 260)
		out[i] = dspec{fmt.Sprint(c), fmt.Sprint(c + 5), fmt.Sprint(c - 5), fmt.Sprint(c), "1000"}
	}
	out[n-1] = dspec{"1262", "1272", "1240", "1270", "1000"}
	return out
}

// laneBBase 는 레인 B 차트 조건을 통과하는 n 봉(n ≥ 300)임: 앞 100봉 2600(고가 2610), 뒤는 종가 1050(고가 1060·저가 990)으로 횡보.
// 주봉 최고 ÷ 최저 = 2610 ÷ 990 ≈ 2.64, 26주 종가 범위 0%, 종가 1050 ≤ 중앙 1050.
func laneBBase(n int) []dspec {
	out := make([]dspec, n)
	for i := range out {
		if i < 100 {
			out[i] = dspec{"2600", "2610", "2590", "2600", "1000"}
		} else {
			out[i] = dspec{"1050", "1060", "990", "1050", "1000"}
		}
	}
	return out
}

func sPtr(v string) *string { return &v }
func bPtr(v bool) *bool     { return &v }

func candA(symbol string) CandidateA {
	return CandidateA{Symbol: symbol, Sector: sPtr("C26"), MarketCap: sPtr("1000000000"), Item2: intp(2), Item3: intp(2), Item4: intp(2), Item6: intp(2), USEarningsWindow: bPtr(false)}
}

func candB(symbol, upside string) CandidateB {
	return CandidateB{Symbol: symbol, Sector: sPtr("C26"), MarketCap: sPtr("1000000000"), Upside: sPtr(upside), FilterPass: bPtr(true), LogicStop: sPtr("")}
}

// minuteDay 는 정규장 전 분을 price 로 채운 하루 1분봉에 overrides 를 덮은 것임.
func minuteDay(t *testing.T, m Market, day, price string, overrides map[string]Bar) []Bar {
	t.Helper()
	return dayBars(t, m, day, regularLabels(m), price, "100", overrides)
}

func fillsFor(m Market, day string, index []Bar, stocks map[string][]Bar) MinuteFills {
	cal := StandardSession(m, day)
	return MinuteFills{Cal: &cal, Index: index, Stocks: stocks}
}

// scenario 는 한 시장의 여러 날 입력을 만드는 도우미임. daily 는 전 기간 봉을 넣어 두고 DayInput 이 D 이하만 쓰게 함(룩어헤드 방지는 코드 몫).
type scenario struct {
	m     Market
	days  []string
	index []DailyBar
	daily map[string][]DailyBar
}

func (s scenario) input(day string, a []CandidateA, b []CandidateB) DayInput {
	return DayInput{Market: s.m, Date: day, TradingDays: s.days, IndexDaily: s.index, Daily: s.daily, CandidatesA: a, CandidatesB: b}
}

// mkBars 는 (이름표, 시가, 고가, 저가, 종가, 거래량) 목록으로 정규장 체결 분봉을 만듦.
func mkBars(t *testing.T, m Market, day string, rows [][6]string) []minuteBar {
	t.Helper()
	var bars []Bar
	for _, r := range rows {
		bars = append(bars, Bar{Timestamp: stamp(t, m, day, r[0], 0), Open: r[1], High: r[2], Low: r[3], Close: r[4], Volume: r[5]})
	}
	out, why, err := tradedBars(StandardSession(m, day), bars, "")
	if err != nil || why != "" {
		t.Fatalf("mkBars: %v %s", err, why)
	}
	return out
}

func mustLen[T any](t *testing.T, name string, s []T, n int) {
	t.Helper()
	if len(s) != n {
		t.Fatalf("%s: len %d, want %d: %+v", name, len(s), n, s)
	}
}
