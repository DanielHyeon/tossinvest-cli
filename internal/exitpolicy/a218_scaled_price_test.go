package exitpolicy

import "testing"

// a218 D1 — 엔진의 추적 하한 값은 평가기 보호선과 같은 formatPrice 표기로 만듦(정확한 십진, 비종결이면 12 자리 올림).
func TestA218ScaledPriceRendersLikeTheEvaluator(t *testing.T) {
	for _, tc := range []struct{ price, factor, want string }{
		{"72100", "0.98", "70658"},
		{"70000", "1.012", "70840"},
		{"73360", "0.98", "71892.8"},
		{"70351.40562248995", "1", "70351.40562248995"},
		{"100.50", "1", "100.5"},
	} {
		got, err := ScaledPrice(tc.price, tc.factor)
		if err != nil || got != tc.want {
			t.Errorf("ScaledPrice(%s, %s) = %q, %v; want %q", tc.price, tc.factor, got, err, tc.want)
		}
		if r, _ := parseRat("p", tc.price); err == nil {
			f, _ := parseRat("f", tc.factor)
			if want := formatPrice(r.Mul(r, f)); got != want {
				t.Errorf("ScaledPrice(%s, %s) = %q, formatPrice gives %q", tc.price, tc.factor, got, want)
			}
		}
	}
	for _, bad := range [][2]string{{"", "1"}, {"1e3", "1"}, {"100", "x"}} {
		if _, err := ScaledPrice(bad[0], bad[1]); err == nil {
			t.Errorf("ScaledPrice(%q, %q) accepted a non-decimal", bad[0], bad[1])
		}
	}
}
