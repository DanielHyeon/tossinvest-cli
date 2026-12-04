package engine

// a222 — 통화 대조 술어(quoteCurrencyCheck)의 순수 시험. 엔진 시험(a222_quote_currency_test.go)이 관측 루프에서 재는 것을
// 표 하나로 경계 · 표기 · 시장 쪽까지 펼침. 값은 전부 합성.

import "testing"

func TestA222QuoteCurrencyCheckTable(t *testing.T) {
	for _, tc := range []struct {
		tag, market, entry, high, price string
		want                            quoteCurrencyVerdict
	}{
		// 맞는 · 빈 꼬리표 → 래치 해제 쪽.
		{"KRW", "kr", "70000", "", "50.2", quoteCurrencyAgrees},
		{" usd ", " US ", "100", "", "140000", quoteCurrencyAgrees},
		{"", "kr", "70000", "", "50.2", quoteCurrencyAgrees},
		{"", "jp", "70000", "", "50.2", quoteCurrencyAgrees},
		// 모르는 꼬리표 · 모르는 시장 → 판정, 래치 그대로.
		{"EUR", "kr", "70000", "", "50.2", quoteCurrencyUnknown},
		{"USD", "jp", "70000", "", "0.5", quoteCurrencyUnknown},
		{"USD", "", "70000", "", "0.5", quoteCurrencyUnknown},
		// KR · USD: 시세 < 진입가/20 만 거름, 경계 배타.
		{"USD", "kr", "70000", "", "3499.99", quoteCurrencyMisScaled},
		{"usd", "KR", "70000", "", "50.2", quoteCurrencyMisScaled},
		{"USD", "kr", "70000", "", "3500", quoteCurrencyTagOnly},
		{"USD", "kr", "0.0015", "", "0.000075", quoteCurrencyTagOnly},
		{"USD", "kr", "0.0015", "", "0.00007499", quoteCurrencyMisScaled},
		{"USD", "kr", "1000", "", "25000", quoteCurrencyTagOnly},       // 반대 방향
		{"USD", "kr", "1000", "999999", "0.1", quoteCurrencyMisScaled}, // KR 은 고점을 보지 않음
		{"USD", "kr", "1000", "100000", "4000", quoteCurrencyTagOnly},  // KR 은 고점을 보지 않음 — 고점×20 위라도 거르지 않음(P3-1)
		// US · KRW: 시세 > max(진입가, 고점)×20 만 거름, 경계 배타.
		{"KRW", "us", "100", "", "2000.01", quoteCurrencyMisScaled},
		{"KRW", "us", "100", "", "2000", quoteCurrencyTagOnly},
		{"KRW", "us", "0.0029", "", "0.058", quoteCurrencyTagOnly},
		{"KRW", "us", "0.0029", "", "0.05800001", quoteCurrencyMisScaled},
		{"KRW", "us", "10", "", "0.4", quoteCurrencyTagOnly}, // 반대 방향(갭 하락)
		{"KRW", "us", "10", "15", "290", quoteCurrencyTagOnly},
		{"KRW", "us", "10", "15", "300.01", quoteCurrencyMisScaled},
		{"KRW", "us", "10", "5", "200.01", quoteCurrencyMisScaled}, // 고점이 진입가보다 낮으면 진입가
		// 판단 불가 → 거르지 않음(꼬리표만 엇갈림으로 판정). 고점 판단 불가 → 진입가만.
		{"USD", "kr", "", "", "0.5", quoteCurrencyTagOnly},
		{"USD", "kr", "0", "", "0.5", quoteCurrencyTagOnly},
		{"USD", "kr", "-5", "", "0.0001", quoteCurrencyTagOnly},
		{"USD", "kr", "abc", "", "0.5", quoteCurrencyTagOnly},
		{"USD", "kr", "Inf", "", "0.5", quoteCurrencyTagOnly},
		{"USD", "kr", "NaN", "", "0.5", quoteCurrencyTagOnly},
		{"USD", "kr", "0x10", "", "0.5", quoteCurrencyTagOnly},
		{"USD", "kr", "1e3", "", "0.5", quoteCurrencyTagOnly},
		{"USD", "kr", "1/20", "", "0.0001", quoteCurrencyTagOnly},
		{"USD", "kr", "70000", "", "abc", quoteCurrencyTagOnly},
		{"USD", "kr", "70000", "", "0", quoteCurrencyTagOnly},
		{"KRW", "us", "-5", "", "300", quoteCurrencyTagOnly},
		{"KRW", "us", "0", "", "300", quoteCurrencyTagOnly},
		{"KRW", "us", "Inf", "", "300", quoteCurrencyTagOnly},
		{"KRW", "us", "10", "abc", "200.01", quoteCurrencyMisScaled},
		{"KRW", "us", "10", "0x1000", "300", quoteCurrencyMisScaled},
		{"KRW", "us", "10", "Inf", "300", quoteCurrencyMisScaled},
	} {
		if got := quoteCurrencyCheck(tc.tag, tc.market, tc.entry, tc.high, tc.price); got != tc.want {
			t.Errorf("check(%q, %q, entry %q, high %q, price %q) = %d, want %d", tc.tag, tc.market, tc.entry, tc.high, tc.price, got, tc.want)
		}
	}
}
