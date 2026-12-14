package main

// r1m_pins_test.go 는 R1m ⓪ 의 시험임(사람 결정 D10 117 조건 2 — 「죽지 않으면 그 값은 시험이 안 잡는 자리이므로, 그 행은 시험을 먼저 넣고 나서 추출한다」).
// 뽑기 전 코드에서 식 안 숫자를 한 칸 올린 변이(analysis/harness/r1m_mutation/mutate.py pre — 결과 analysis/mutation/r1m-mutations.txt)가
// 살아남은 값마다 그 값을 행동으로 고정함. 기대값은 손으로 셈(코드에서 읽어 비교하지 않음) — 셈은 시험마다 머리 주석에 적음.
// 종목 기호 · 날짜 · 가격은 전부 지어낸 값임.

import (
	"fmt"
	"math/big"
	"testing"
	"time"
)

// r1mBars 는 날짜마다 종가 하나인 일봉임(시가 · 고가 · 저가 = 종가, 거래량 1).
func r1mBars(days []string, closes []int64) []dayBar {
	out := make([]dayBar, len(days))
	for i, d := range days {
		c := big.NewRat(closes[i], 1)
		out[i] = dayBar{date: d, open: c, high: c, low: c, close: c, vol: big.NewRat(1, 1), rawClose: fmt.Sprint(closes[i])}
	}
	return out
}

// r1mLastOfGroups 는 날짜를 key 로 묶었을 때 묶음마다 마지막 날의 자리임(나온 순서) — 시험이 주봉 · 월봉 경계를 표준 라이브러리로 셈.
func r1mLastOfGroups(t *testing.T, days []string, key func(time.Time) string) []int {
	t.Helper()
	var out []int
	prev := ""
	for i, d := range days {
		tm, err := time.Parse("2006-01-02", d)
		if err != nil {
			t.Fatal(err)
		}
		if k := key(tm); k != prev || len(out) == 0 {
			out = append(out, i)
			prev = k
		} else {
			out[len(out)-1] = i
		}
	}
	return out
}

// TestR1mItem7DayWindows 는 항목 7 역배열의 일 이평 창 넷(5 · 20 · 60 · 120일)을 고정함(행 18).
// 내림 추세(오래된 봉일수록 높음): 뒤에서 k 번째(마지막 = 0) 봉의 종가 = 10000 + k → n 일선 = 10000 + (n−1)/2 라
// 5일선 10002 < 20일선 10009.5 < 60일선 10029.5 < 120일선 10059.5 — 역배열, 마지막 종가 10000 < 20일선이라 「모두 위」 아님 → 0점.
// 창마다 바로 바깥 봉(뒤에서 n 번째 — n+1 일선에만 듦)에 값을 더함. n 일선은 그 봉을 안 보므로 역배열 그대로여야 함:
//
//	5일선  k=5 +300   → 20일선 10024.5 < 60일선 10034.5 < 120일선 10062     (6일선이면 10002.5 + 50 = 10052.5 > 20일선 — 역배열 아님)
//	20일선 k=20 +1200 → 60일선 10049.5 < 120일선 10069.5                    (21일선이면 10010 + 57.1 = 10067.1 > 60일선)
//	60일선 k=60 +6000 → 120일선 10109.5                                     (61일선이면 10030 + 98.4 = 10128.4 > 120일선)
//	120일선 k=120 −5000 → 네 창 모두 그 봉 밖                               (121일선이면 10060 − 41.3 = 10018.7 < 60일선 10029.5)
func TestR1mItem7DayWindows(t *testing.T) {
	days := tradingDays(t, "2025-01-06", 300)
	for _, c := range []struct {
		name string
		k    int
		add  int64
	}{{"no probe", -1, 0}, {"5d", 5, 300}, {"20d", 20, 1200}, {"60d", 60, 6000}, {"120d", 120, -5000}} {
		cl := make([]int64, len(days))
		for i := range cl {
			k := len(days) - 1 - i
			cl[i] = 10000 + int64(k)
			if k == c.k {
				cl[i] += c.add
			}
		}
		score, inverse, _, err := laneAItem7(r1mBars(days, cl))
		if err != nil || score != 0 || !inverse {
			t.Errorf("%s: item7 = %d · inverse %v · err %v, want 0 · 역배열", c.name, score, inverse, err)
		}
	}
}

// TestR1mItem7WeekMonthWindows 는 항목 7 「모두 위」 의 20주선 · 10개월선 창을 고정함(행 18).
// 오름 추세 종가 10000 + i(평일만, 2025-01-06 월요일부터 300봉 — 마지막 2026-02-27 금요일): 일 · 주 · 월 종가가 각 이평 위이고 52주 고가 = 마지막 종가 → 2점.
// 창 바로 바깥 기간(20주선이면 뒤에서 21째 주, 10개월선이면 뒤에서 11째 달)의 마지막 날 종가에 +3000(고가는 그대로 — 52주 고가 조건을 안 건드림).
// 그 기간은 20주 · 10개월 창 밖이라 2점 그대로여야 함:
//
//	주: 주 종가가 주마다 5씩 오름 → 21주선 = 마지막 주 종가 − 50 + 3000/21(142.9) > 마지막 주 종가 — 21주선이면 「모두 위」 아님(1점).
//	달: 달 종가가 달마다 약 21씩 오름 → 11개월선 ≈ 마지막 달 종가 − 105 + 3000/11(272.7) > 마지막 달 종가 — 11개월선이면 1점.
//
// 고른 날은 다른 쪽 경계가 아님을 먼저 확인함(주 쪽 날이 달의 마지막 날이면 달 종가도 바뀌어 셈이 섞임).
func TestR1mItem7WeekMonthWindows(t *testing.T) {
	days := tradingDays(t, "2025-01-06", 300)
	wk := r1mLastOfGroups(t, days, func(tm time.Time) string { y, w := tm.ISOWeek(); return fmt.Sprint(y, w) })
	mo := r1mLastOfGroups(t, days, func(tm time.Time) string { return tm.Format("2006-01") })
	isIn := func(i int, xs []int) bool {
		for _, x := range xs {
			if x == i {
				return true
			}
		}
		return false
	}
	for _, c := range []struct {
		name  string
		at    int
		other []int
	}{{"no probe", -1, nil}, {"20w", wk[len(wk)-21], mo}, {"10m", mo[len(mo)-11], wk}} {
		if c.at >= 0 && isIn(c.at, c.other) {
			t.Fatalf("%s: 고른 날 %s 가 다른 쪽 기간의 마지막 날 — 픽스처를 다시 고름", c.name, days[c.at])
		}
		cl := make([]int64, len(days))
		for i := range cl {
			cl[i] = 10000 + int64(i)
		}
		s := r1mBars(days, cl)
		if c.at >= 0 {
			s[c.at].close = big.NewRat(cl[c.at]+3000, 1)
		}
		score, inverse, _, err := laneAItem7(s)
		if err != nil || score != 2 || inverse {
			t.Errorf("%s: item7 = %d · inverse %v · err %v, want 2", c.name, score, inverse, err)
		}
	}
}

// r1mFlat 는 종가 1000 · 거래량 1000 인 n 봉에 뒤에서 k 번째(마지막 = 0) 봉 값을 덮은 것임(over 의 키 = k).
func r1mFlat(n int, over map[int]string) []dspec {
	out := make([]dspec, n)
	for i := range out {
		out[i] = flatSpec("1000", "1000")
		if v, ok := over[n-1-i]; ok {
			out[i] = flatSpec(v, "1000")
		}
	}
	return out
}

// r1mHeldOrders 는 계좌 A 에 P 포지션 하나(10주, 평단 1000)를 두고 레인 A 신호를 돌린 뒤의 주문임 — 후보 없음(신규 진입 0).
func r1mHeldOrders(t *testing.T, specs []dspec, edit func(*Position)) []Order {
	t.Helper()
	sc, d := laneAScenario(t, MarketKR, map[string][]dspec{"P": specs})
	c := ctxFor(t, sc.input(d, nil, nil))
	p := withStopPct(Position{Market: MarketKR, Symbol: "P", Sector: "C26", Qty: "10", AvgPrice: "1000.0000", Invested: "0", LastBuyPrice: "1000", LastBuyQty: "10", Tranche: 1}, 12)
	edit(&p)
	a := NewLedger().Accounts[0]
	a.Positions = []Position{p}
	if err := a.laneASignals(c, evalLaneA(c), &DayLog{Trades: map[string][]Trade{}}); err != nil {
		t.Fatal(err)
	}
	return a.Orders
}

// TestR1mTargetBreakMA20 은 목표 익절 뒤 이평 이탈 전량 매도의 20일선을 고정함(행 19).
// 종가 1000 평탄, 뒤에서 20째 봉만 500, 마지막 990: 20일선 = (990 + 19 × 1000) ÷ 20 = 999.5 > 990 → ma20_break 10주.
// (21일선이면 (990 + 19000 + 500) ÷ 21 = 975.7 < 990 — 이탈 아님.) 거래량이 평탄해 60일선 이탈 절반(거래량 동반)은 서지 않음.
// 목표 익절 전(target_hit 없음)이면 같은 봉이어도 이 매도는 없음.
func TestR1mTargetBreakMA20(t *testing.T) {
	specs := r1mFlat(260, map[int]string{0: "990", 20: "500"})
	got := r1mHeldOrders(t, specs, func(p *Position) { p.TargetHit = true })
	if len(got) != 1 || got[0].Symbol != "P" || got[0].Side != SideSell || got[0].Qty != "10" || got[0].Reason != "ma20_break" {
		t.Errorf("target hit: orders %+v, want one ma20_break sell of 10", got)
	}
	if got := r1mHeldOrders(t, specs, func(*Position) {}); len(got) != 0 {
		t.Errorf("target not hit: orders %+v, want none", got)
	}
}

// TestR1mInverseTrancheWindows 는 역배열 진입 포지션의 2차(20일선 회복) · 3차(60일선 회복) 창을 고정함(행 20).
// 종가 1000 평탄, 마지막 1010: 회복 = 전일 종가 1000 ≤ 전일 n 일선 1000 · 종가 1010 > n 일선 → 다음 차수 매수 하나.
//
//	2차(차수 1): 뒤에서 21째 봉 900 — 20일선 창 밖. 전일 21일선이면 (20 × 1000 + 900) ÷ 21 = 995.2 < 전일 종가 1000 → 회복 아님.
//	3차(차수 2): 뒤에서 61째 봉 900 — 60일선 창 밖. 전일 61일선이면 (60 × 1000 + 900) ÷ 61 = 998.4 < 1000 → 회복 아님.
func TestR1mInverseTrancheWindows(t *testing.T) {
	for _, c := range []struct {
		tranche, k int
	}{{1, 21}, {2, 61}} {
		got := r1mHeldOrders(t, r1mFlat(260, map[int]string{0: "1010", c.k: "900"}), func(p *Position) { p.Inverse, p.Tranche = true, c.tranche })
		if len(got) != 1 || got[0].Symbol != "P" || got[0].Side != SideBuy || got[0].Tranche != c.tranche+1 {
			t.Errorf("inverse tranche %d: orders %+v, want one buy of tranche %d", c.tranche, got, c.tranche+1)
		}
	}
}

// TestR1mWeeklyBottomSixWeeks 는 레인 B 재진입 주봉 바닥의 6주를 고정함(행 26): 주봉이 6개면 판정하고(최근 2주 저가 ≥ 그 앞 4주 최저가 → 참),
// 5개면 모자라 거짓. 평일만 2027-01-04(월) 부터 — 30봉 = ISO 주 6개, 25봉 = 5개. 저가는 전부 1000.
// (7주를 요구하면 6주짜리가 거짓이 됨.)
func TestR1mWeeklyBottomSixWeeks(t *testing.T) {
	for _, c := range []struct {
		bars int
		want bool
	}{{30, true}, {25, false}} {
		days := tradingDays(t, "2027-01-04", c.bars)
		cl := make([]int64, len(days))
		for i := range cl {
			cl[i] = 1000
		}
		if got := weeklyBottom(r1mBars(days, cl)); got != c.want {
			t.Errorf("%d bars: weeklyBottom = %v, want %v", c.bars, got, c.want)
		}
	}
}

// TestR1mWeeklyBottomOldestWeekSetsFloor 는 바닥 기준의 시작 자리 w[len(w)-laneBReentryBottomWeeks] 를 따로 고정함(자기 리뷰 지적 —
// 저가가 다 같으면 길이 가드만 재고 시작 자리를 옮기는 변이가 삼).
// 30봉 = ISO 주 6개: 가장 오래된 주 저가 900 · 가운데 셋 1000 · 최근 둘 950 → 앞 4주 최저 900 ≤ 950 이라 참.
// 시작 자리가 한 주 뒤로 밀리면 앞 최저가 1000 이 되어 950 < 1000 → 거짓.
func TestR1mWeeklyBottomOldestWeekSetsFloor(t *testing.T) {
	days := tradingDays(t, "2027-01-04", 30)
	cl := make([]int64, len(days))
	for i := range cl {
		switch {
		case i < 5:
			cl[i] = 900
		case i < 20:
			cl[i] = 1000
		default:
			cl[i] = 950
		}
	}
	if !weeklyBottom(r1mBars(days, cl)) {
		t.Error("weeklyBottom = false, want true — 6주 중 가장 오래된 주가 바닥 기준에 들어야 함")
	}
}

// TestR1mTakeProfitDeepHigh52 는 리포트 레인 A 익절 절의 「매입 시 52주 고가 대비 -40% 이하」 묶음 비율 0.6 을 고정함(행 42).
// 묶음 조건 = 매입가 ≤ 52주 고가 × 0.6. 매입가 100(합성 매수 거래) — 52주 고가 167 이면 167 × 0.6 = 100.2 ≥ 100 → 묶음 1건,
// 166 이면 99.6 < 100 → 묶음 없음(「—」). (0.7 이면 166 × 0.7 = 116.2 ≥ 100 이라 166 도 묶임.)
// 52주 고가는 매수 전날 신호 단계 원장의 신규 진입 주문에서 읽음(reporter.laneATakeProfit).
func TestR1mTakeProfitDeepHigh52(t *testing.T) {
	d1, d2 := "2027-01-04", "2027-01-05"
	for _, c := range []struct {
		high52, want string
	}{{"167", "1건 · 평균 보유 0.0거래일"}, {"166", "—"}} {
		root := t.TempDir()
		l := NewLedger()
		l.Accounts[0].Orders = []Order{{Market: MarketKR, Symbol: "H", Sector: "C26", Side: SideBuy, Kind: OrderEntry, Budget: "1000", New: true, Tranche: 1, ATR: "5", High52: c.high52}}
		writeSynth(t, root, MarketKR, d1, StageFills, synthStage{})
		writeSynth(t, root, MarketKR, d1, stageSignals, synthStage{ledger: &l})
		tp := sellTrade(MarketKR, "H", "1")
		tp.Kind, tp.Reason, tp.Level = TradeTakeProfit, "target_half", "110"
		writeSynth(t, root, MarketKR, d2, StageFills, synthStage{trades: map[string][]Trade{AccountA: {buyTrade(MarketKR, "H", "2", "2"), tp}}})
		writeSynth(t, root, MarketKR, d2, stageSignals, synthStage{})
		_, body := w3cbReport(t, root, d2)
		w3cbWant(t, "high52 "+c.high52, body, "- 매입 시 52주 고가 대비 -40% 이하였던 종목: "+c.want+" (")
	}
}
