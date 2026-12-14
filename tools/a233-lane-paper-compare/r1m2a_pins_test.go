package main

// r1m2a_pins_test.go 는 R1m2-A(시험 전용 로트)의 시험임 — R1m Manager 독립 변이에서 살아남은 셋(G1 · G2 · G7)을 닫음
// (사람 회신 2026-12-14 「R1m 생존 셋 · 후속 로트 — 답」: 「생존 셋을 시험 전용 로트(A)로 먼저 닫고, 변이 셋이 죽는 것을 확인」).
// 기대값은 손으로 셈(코드에서 읽어 비교하지 않음) — 셈은 시험마다 머리 주석에 적음. 날짜 · 가격은 전부 지어낸 값임.
// 「해시는 판을 읽지 않는다」 는 r1m_hash_test.go 의 TestR1mInputsHashIgnoresStamp 가 이미 고정함(판 없음 · 판 둘 → accounts.json 바이트 같음) — 겹쳐 쓰지 않음.

import (
	"math/big"
	"testing"
)

// r1m2aWeeks 는 주마다 저가 하나인 일봉임 — 2027-01-04(월, ISO 1주)부터 평일 5봉씩 한 주(종가 = 저가 = 그 주 값).
// 주봉 저가 = 그 주 일봉 저가 최저라 lows[i] 가 그대로 i 번째 주봉 저가가 됨(lows[len-1] = 마지막 주).
func r1m2aWeeks(t *testing.T, lows ...int64) []dayBar {
	t.Helper()
	days := tradingDays(t, "2027-01-04", 5*len(lows))
	cl := make([]int64, len(days))
	for i := range cl {
		cl[i] = lows[i/5]
	}
	s := r1mBars(days, cl)
	if n := len(weeks(s)); n != len(lows) {
		t.Fatalf("픽스처 주봉 수 %d, want %d — 주 경계가 어긋남", n, len(lows))
	}
	return s
}

// TestR1m2aWeeklyBottomPriorIsSixWeeksMinusRecentTwo 는 주봉 바닥의 앞 창이 「6주 − 최근 2주」 = 앞 4주(뒤에서 여섯째 ~ 셋째)임을 고정함(G1).
// 숫자 4 가 아니라 구조: 6주(laneBReentryBottomWeeks) 가운데 최근 2주를 뺀 자리 전부가 바닥 기준에 듦.
// 앞 4주 중 한 주만 저가 900 · 나머지 셋 1000 · 최근 2주 950: 그 주가 기준(900)이 되어 950 ≥ 900 → 참.
// 그 주를 안 보는 변이면 기준이 1000 이 되어 950 < 1000 → 거짓. 최근 2주가 899 면 900 아래라 거짓.
// 뒤에서 여섯째는 prior 가 먼저 집는 주, 뒤에서 다섯째는 루프가 보는 첫 주 — 따로 셈(하나만 고쳐도 그 칸이 죽음).
// 7주짜리: 6주 창 밖(뒤에서 일곱째)의 900 은 기준에 안 듦 → 기준 1000 · 최근 950 → 거짓.
func TestR1m2aWeeklyBottomPriorIsSixWeeksMinusRecentTwo(t *testing.T) {
	for _, c := range []struct {
		name string
		lows []int64
		want bool
	}{
		{"뒤에서 여섯째(prior) 가 최저 · 최근 위", []int64{900, 1000, 1000, 1000, 950, 950}, true},
		{"뒤에서 다섯째(루프 첫 주) 가 최저 · 최근 위", []int64{1000, 900, 1000, 1000, 950, 950}, true},
		{"뒤에서 넷째가 최저 · 최근 위", []int64{1000, 1000, 900, 1000, 950, 950}, true},
		{"뒤에서 셋째가 최저 · 최근 위", []int64{1000, 1000, 1000, 900, 950, 950}, true},
		{"뒤에서 여섯째(prior) 가 최저 · 최근 아래", []int64{900, 1000, 1000, 1000, 899, 950}, false},
		{"뒤에서 다섯째(루프 첫 주) 가 최저 · 최근 아래", []int64{1000, 900, 1000, 1000, 950, 899}, false},
		{"뒤에서 넷째가 최저 · 최근 아래", []int64{1000, 1000, 900, 1000, 899, 950}, false},
		{"뒤에서 셋째가 최저 · 최근 아래", []int64{1000, 1000, 1000, 900, 950, 899}, false},
		{"6주 창 밖(뒤에서 일곱째) 의 최저는 기준 밖", []int64{900, 1000, 1000, 1000, 1000, 950, 950}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := weeklyBottom(r1m2aWeeks(t, c.lows...)); got != c.want {
				t.Errorf("주봉 저가 %v: weeklyBottom = %v, want %v", c.lows, got, c.want)
			}
		})
	}
}

// TestR1m2aWeeklyBottomWindowEdges 는 두 창의 경계를 단언을 나눠 고정함(G2) — 한 경계를 고친 변이가 다른 경계의 단언에 기대지 않고 죽게.
// ⓐ 앞 창의 끝: 뒤에서 셋째 주까지가 앞 창(그 주가 900 이면 기준 900 → 최근 950 참), 뒤에서 둘째 주는 앞 창에 안 듦
// (뒤에서 둘째만 900 · 나머지 1000 → 기준 1000, 최근 창의 900 < 1000 → 거짓. 앞 창에 들면 기준 900 이 되어 참).
// ⓑ 최근 창의 시작: 최근 창 = 뒤에서 둘째 · 마지막 두 주. 기준 1000 에서 뒤에서 둘째만 990 → 거짓, 마지막만 990 → 거짓
// (최근 1주만 보면 앞의 것이 참). 최근 두 주가 기준과 같은 1000 이면 「깸」 이 아님 → 참(비교는 「기준보다 낮음」 만).
func TestR1m2aWeeklyBottomWindowEdges(t *testing.T) {
	for _, c := range []struct {
		name string
		lows []int64
		want bool
	}{
		{"ⓐ 앞 창 끝 — 뒤에서 셋째는 앞 창", []int64{1000, 1000, 1000, 900, 950, 950}, true},
		{"ⓐ 앞 창 끝 — 뒤에서 둘째는 앞 창 밖", []int64{1000, 1000, 1000, 1000, 900, 1000}, false},
		{"ⓑ 최근 창 시작 — 뒤에서 둘째만 기준 아래", []int64{1000, 1000, 1000, 1000, 990, 1000}, false},
		{"ⓑ 최근 창 — 마지막 주만 기준 아래", []int64{1000, 1000, 1000, 1000, 1000, 990}, false},
		{"ⓑ 최근 창 — 기준과 같으면 깨지 않음", []int64{1000, 1000, 1000, 1000, 1000, 1000}, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := weeklyBottom(r1m2aWeeks(t, c.lows...)); got != c.want {
				t.Errorf("주봉 저가 %v: weeklyBottom = %v, want %v", c.lows, got, c.want)
			}
		})
	}
}

// r1m2aRising 은 평일 300봉(2025-01-06 월 ~ 2026-02-27 금) 오름 추세 종가 1000 + 10i 임(시가 · 고가 · 저가 = 종가).
// 마지막 봉은 주와 달의 마지막 날이라 주봉 · 월봉 종가 = 마지막 종가.
func r1m2aRising(t *testing.T) ([]string, []int64) {
	t.Helper()
	days := tradingDays(t, "2025-01-06", 300)
	cl := make([]int64, len(days))
	for i := range cl {
		cl[i] = 1000 + 10*int64(i)
	}
	return days, cl
}

// TestR1m2aItem7AllUpReadsMA20 은 항목 7 「모두 위」 가 20일선을 봄을 고정함(G7) — 5 · 20 · 60 · 120일선 · 20주선 · 10개월선이 서로 다른 값인 픽스처.
// 손 셈(오름 추세 1000 + 10i 에서 뒤에서 k 번째 = 3990 − 10k, 그 위에 마지막 다섯 봉만 바꿈 — 고가도 같이):
//
//	ⓐ 뒤에서 1~4 째 4100 · 마지막 4050: 5일선 4090 · 20일선 3925 · 60일선 3705 · 120일선 3400 · 20주선 3518 · 10개월선 3026 · 52주 고가 4100(× 0.9 = 3690)
//	   → 종가 4050 은 20일선 위 · 5일선 아래, 주 · 월 · 52주 조건 충족 → 2점(5일선을 보면 「모두 위」 아님 → 역배열 아님 → 1점).
//	ⓑ 뒤에서 1~4 째 3700 · 마지막 3750: 5일선 3710 · 20일선 3830 · 60일선 3673.3 · 120일선 3384.2 · 20주선 3503 · 10개월선 2996 · 52주 고가 3940(× 0.9 = 3546)
//	   → 종가 3750 은 5 · 60 · 120일선 위 · 20일선 아래 → 「모두 위」 아님, 5일선 3710 < 20일선 3830 이나 20일선 > 60일선이라 역배열 아님 → 1점
//	   (5 · 60 · 120일선 어느 것을 봐도 「모두 위」 가 되어 2점).
func TestR1m2aItem7AllUpReadsMA20(t *testing.T) {
	for _, c := range []struct {
		name        string
		tail4, last int64
		want        int
	}{
		{"ⓐ 20일선 위 · 5일선 아래", 4100, 4050, 2},
		{"ⓑ 5일선 위 · 20일선 아래", 3700, 3750, 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			days, cl := r1m2aRising(t)
			for k := 1; k <= 4; k++ {
				cl[len(cl)-1-k] = c.tail4
			}
			cl[len(cl)-1] = c.last
			score, inverse, _, err := laneAItem7(r1mBars(days, cl))
			if err != nil || score != c.want || inverse {
				t.Errorf("item7 = %d · inverse %v · err %v, want %d · 역배열 아님", score, inverse, err, c.want)
			}
		})
	}
}

// TestR1m2aItem7AllUpWeekAndMonthEach 는 「모두 위」 의 주 조건 · 월 조건이 각각 따로 점수를 막음을 고정함 — 하나만 어긋나고 나머지는 다 충족.
// 바탕은 오름 추세 1000 + 10i 그대로(5일선 3970 · 20일선 3895 · 60일선 3695 · 120일선 3395 · 20주선 3515 · 10개월선 3020 · 마지막 종가 3990 = 52주 고가 → 2점).
// 종가만 바꾸고 고가는 그대로 둠(52주 고가 조건을 안 건드림).
//
//	주만 아래: 뒤에서 5 ~ 19 째 주(2025-10-17 ~ 2026-01-23)의 주 마지막 날 종가 +1000 → 20주선 (3990 + 66310 + 15000) ÷ 20 = 4265 > 3990.
//	  그 날들은 20일 창 밖이라 20일선 3895 그대로, 10개월선 3220(그중 월말 둘) < 3990 → 1점(주 조건을 지우면 2점).
//	월만 아래: 뒤에서 5 ~ 9 째 달(2025-05 ~ 2025-09)의 월말 종가 +3000 → 10개월선 4520 > 3990. 그 날들은 20주 창 밖(뒤에서 108 ~ 195 째 봉)이라
//	  20주선 3515 · 20일선 3895 그대로 → 1점(월 조건을 지우면 2점).
func TestR1m2aItem7AllUpWeekAndMonthEach(t *testing.T) {
	for _, c := range []struct {
		name  string
		dates []string
		add   int64
	}{
		{"주만 아래", []string{"2025-10-17", "2025-10-24", "2025-10-31", "2025-11-07", "2025-11-14", "2025-11-21", "2025-11-28", "2025-12-05",
			"2025-12-12", "2025-12-19", "2025-12-26", "2026-01-02", "2026-01-09", "2026-01-16", "2026-01-23"}, 1000},
		{"월만 아래", []string{"2025-05-30", "2025-06-30", "2025-07-31", "2025-08-29", "2025-09-30"}, 3000},
	} {
		t.Run(c.name, func(t *testing.T) {
			days, cl := r1m2aRising(t)
			s := r1mBars(days, cl)
			hit := 0
			for i, d := range days {
				for _, want := range c.dates {
					if d == want {
						s[i].close = big.NewRat(cl[i]+c.add, 1)
						hit++
					}
				}
			}
			if hit != len(c.dates) {
				t.Fatalf("고친 날 %d, want %d — 픽스처 날짜가 평일 목록에 없음", hit, len(c.dates))
			}
			if score, inverse, _, err := laneAItem7(s); err != nil || score != 1 || inverse {
				t.Errorf("item7 = %d · inverse %v · err %v, want 1 · 역배열 아님", score, inverse, err)
			}
		})
	}
	// 바탕(고친 날 없음)은 2점 — 위 두 칸이 「모두 위」 를 막은 것이 그 한 조건 때문임을 받침.
	days, cl := r1m2aRising(t)
	if score, inverse, _, err := laneAItem7(r1mBars(days, cl)); err != nil || score != 2 || inverse {
		t.Errorf("바탕: item7 = %d · inverse %v · err %v, want 2", score, inverse, err)
	}
}
