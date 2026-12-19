package main

// r1i7_regime_test.go 는 r1i 후속 시험 전용 로트(r1i7 — Manager 독립 변이 생존 N36)의 시험임:
// 지수 봉 가드는 asOf 이하 마지막 200봉만 봄 — asOf 뒤 봉의 결함 · 구멍으로 판정 불가가 서면 안 됨(사람 지시 2026-12-17 12:55 2 「미래 봉을 보지 않는다」).
// 지정 시험 TestR1iRegimeIndexGuard 의 지수는 asOf 가 마지막 봉이라 asOf 뒤 봉이 0 개였음(analysis/measurements/r1i7-premeasure.txt). 지어낸 값만.

import "testing"

// r1i7FutureBarsIgnored 는 TestR1iRegimeIndexGuard 의 갈래임: asOf 까지는 성하고 asOf 뒤 봉에 고가 < 저가 · 구멍을 심은 지수에서 가드가 통과함
// (국면 결과가 뒤 봉이 성한 지수의 결과와 같음 — 판정 불가 코드 없음 · 날짜 칸 빈 글자). 짝: 같은 결함을 asOf 봉으로 옮기면 index_bar_malformed.
func r1i7FutureBarsIgnored(t *testing.T) {
	t.Run("bars after as-of are not read (N36)", func(t *testing.T) {
		days := tradingDays(t, "2025-01-01", 270)
		asOf := days[259] // 뒤로 10 봉(days[260..269])
		clean, err := RegimeAt(MarketKR, newR1iIndex(t, MarketKR, days).bars, asOf, days, "", nil)
		if err != nil || clean.Code != "" || clean.IndexBarMissing != "" || clean.IndexBarMalformed != "" || clean.Regime != "offense" {
			t.Fatalf("clean future = %+v, %v; want judged offense", clean, err)
		}
		for _, c := range []struct {
			name string
			ix   *r1iIndex
		}{
			{"future bar high < low", newR1iIndex(t, MarketKR, days).set(days[265], "2139", "2141")},
			{"future hole", newR1iIndex(t, MarketKR, days).drop(days[263])},
		} {
			got, err := RegimeAt(MarketKR, c.ix.bars, asOf, days, "", nil)
			if err != nil || got != clean {
				t.Errorf("%s: RegimeAt = %+v, %v\nwant the clean-future result %+v (the guard must not read bars after %s)", c.name, got, err, clean, asOf)
			}
		}
		// 짝(픽스처가 눈멀지 않음): 같은 결함을 asOf 봉에 심으면 판정 불가.
		got, err := RegimeAt(MarketKR, newR1iIndex(t, MarketKR, days).set(asOf, "2139", "2141").bars, asOf, days, "", nil)
		if err != nil || got.Code != "index_bar_malformed" || got.IndexBarMalformed != asOf {
			t.Errorf("as-of bar high < low = %+v, %v; want index_bar_malformed on %s", got, err, asOf)
		}
	})
}
