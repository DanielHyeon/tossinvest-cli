package main

// r1m2b2_boundary_test.go 는 R1m2-B2(시험 전용 로트 — 생산 코드 0줄)의 시험임(사람 회신 2026-12-15 「a233 회신 — 로트 B: 아래 방향 생존 여섯은 닫고 push」 2번).
// 로트 B 시험(r1m2b_pins_test.go)은 창 바로 「밖」 봉에만 튀는 값을 두어 창이 한 칸 늘면 잡지만 한 칸 줄면 못 잡았고, 사후 수익률은 평평한 종가라
// 3주 · 7주도 같은 수익률이 나왔음(Manager 실측 2026-12-14 — 「값 −1」 변이 여섯 생존). 여기서는 창 경계 바로 안쪽과 바깥쪽에 서로 다른 값을 두어
// 창이 어느 쪽으로 한 칸 움직여도 판정이 바뀌게 함. 기대값은 손으로 셈(코드에서 읽어 비교하지 않음) — 셈은 표 줄마다 머리 주석에 적음.
// 날짜 · 가격은 전부 지어낸 값임.

import (
	"fmt"
	"math/big"
	"strings"
	"testing"
)

// boundaryRow 는 창 경계 표의 한 줄임 — 자리 하나(이평 창을 쓰는 판정 한 곳)의 경계를 고정함.
// 로트 C 는 이 표에 줄만 더함(자리마다 픽스처 값 · 판정 함수 · 손 셈 기대값).
type boundaryRow struct {
	name               string
	bars, n, end       int           // 봉 수 · 창 길이(선언 값 N) · 창 끝(마지막 봉에서 몇 칸 앞 — 0 = 당일 창, 1 = cross 의 전일 창)
	base, inner, outer int64         // 나머지 봉 · 창 안쪽 끝 봉(end+N−1 칸 앞) · 창 바깥쪽 첫 봉(end+N 칸 앞)의 종가
	step               int64         // 나머지 봉의 기울기 — 뒤에서 k 째 나머지 봉 = base + step×k(0 = 평평. 로트 C 가 더함 — 항목 7 역배열은 기울기가 있어야 섬)
	set                map[int]int64 // 그 밖에 뒤에서 k 째(마지막 = 0) 봉의 종가
	judge              func(t *testing.T, s []dayBar) string
	want               string // 창 N 그대로의 판정(창 N−1 · N+1 이면 달라지게 값을 고름 — 셈은 줄 주석)
	wantInnerBase      string // 안쪽 끝 봉만 base 로 바꾼 판정 — 그 봉이 판정을 가르는 값임(창 안에 듦)을 따로 고정
}

// boundaryFixture 는 줄의 값대로 평일 일봉을 만듦(2027-03-01 월부터, 시가 · 고가 · 저가 = 종가, 거래량 1 — r1mBars).
// 안쪽 끝 봉과 바깥쪽 첫 봉이 set 과 겹치거나 바깥쪽 첫 봉이 없으면 픽스처 오류로 멈춤(경계가 조용히 사라지지 않게).
func boundaryFixture(t *testing.T, r boundaryRow) []dayBar {
	t.Helper()
	in, out := r.end+r.n-1, r.end+r.n
	if out >= r.bars {
		t.Fatalf("%s: 바깥쪽 첫 봉(뒤에서 %d 째)이 %d 봉 밖", r.name, out, r.bars)
	}
	for k := range r.set {
		if k == in || k == out || k < 0 || k >= r.bars {
			t.Fatalf("%s: set 의 뒤에서 %d 째가 경계 봉과 겹치거나 범위 밖", r.name, k)
		}
	}
	cl := make([]int64, r.bars)
	for i := range cl {
		k := r.bars - 1 - i
		switch v, ok := r.set[k]; {
		case k == in:
			cl[i] = r.inner
		case k == out:
			cl[i] = r.outer
		case ok:
			cl[i] = v
		default:
			cl[i] = r.base + r.step*int64(k)
		}
	}
	return r1mBars(tradingDays(t, "2027-03-01", r.bars), cl)
}

// entryKindOf 는 레인 A 진입 판정을 글자로 돌려줌(오류는 글자에 실음 — 기대값과 다르면 실패).
func entryKindOf(s []dayBar) string {
	got, err := laneAEntryKind(s)
	if err != nil {
		return "error: " + err.Error()
	}
	return got
}

// boundaryRows 는 로트 B 여섯 자리 중 이평 창 넷(사후 수익률 둘은 봉 창이 아니라 달력 주 · 단계 디렉터리라 아래 따로)과 로트 C 의 R1m 일봉 이평 창 일곱임.
// 기울기(step)가 있는 줄의 「안쪽 끝 봉만 base 로」 는 그 봉을 마지막 봉의 높이(base)로 바꾼다는 뜻 — 기대값은 그 값으로 손 셈.
var boundaryRows = []boundaryRow{
	// 진입 20일선 — 눌림 자리(laneAEntryKind 의 maClose(s, laneAEntryMADays)). 30봉, 나머지 1000, 마지막 종가 1010 · 저가 1001, 거래량 전부 1(돌파 갈래는 거래량이 없어 늘 "").
	// 창 20(뒤에서 0 ~ 19째): (1010 + 18×1000 + 1020) ÷ 20 = 20030 ÷ 20 = 1001.5 → 종가 1010 > 1001.5 · 저가 1001 ≤ 1001.5 → pullback.
	// 창 19: (1010 + 18×1000) ÷ 19 = 19010 ÷ 19 = 1000.53 < 저가 1001 → 눌림 아님 → "".
	// 창 21: (20030 + 900) ÷ 21 = 20930 ÷ 21 = 996.67 < 저가 1001 → "".
	// 안쪽 끝 봉 1000: (1010 + 19×1000) ÷ 20 = 1000.5 < 저가 1001 → "".
	{name: "entry_ma20_pullback", bars: 30, n: 20, end: 0, base: 1000, inner: 1020, outer: 900, set: map[int]int64{0: 1010},
		judge: func(t *testing.T, s []dayBar) string {
			s[len(s)-1].low = big.NewRat(1001, 1)
			return entryKindOf(s)
		}, want: EntryPullback, wantInnerBase: ""},
	// 진입 20일선 — 회복 돌파 자리(laneAEntryKind 의 cross(s, laneAEntryMADays, true)). 30봉, 나머지 980, 뒤에서 1째 990 · 마지막 1020(저가 = 종가라 눌림 갈래는 늘 아님),
	// 마지막 거래량 2(앞 20봉 평균 1 × 1.5 이상). 창 끝 1 = 전일 20일선 창(뒤에서 1 ~ 20째)의 안쪽 끝이 뒤에서 20째.
	// 창 20: 당일 (1020 + 990 + 18×980) ÷ 20 = 19650 ÷ 20 = 982.5 < 1020, 전일 (990 + 18×980 + 1200) ÷ 20 = 19830 ÷ 20 = 991.5 ≥ 전일 종가 990 → 돌파 + 거래량 → recovery.
	// 창 19: 전일 (990 + 18×980) ÷ 19 = 18630 ÷ 19 = 980.53 < 990 → 돌파 아님 → "".
	// 창 21: 전일 (19830 + 500) ÷ 21 = 20330 ÷ 21 = 968.10 < 990 → "".
	// 안쪽 끝 봉 980: 전일 (990 + 19×980) ÷ 20 = 19610 ÷ 20 = 980.5 < 990 → "".
	{name: "entry_ma20_recovery", bars: 30, n: 20, end: 1, base: 980, inner: 1200, outer: 500, set: map[int]int64{0: 1020, 1: 990},
		judge: func(t *testing.T, s []dayBar) string {
			s[len(s)-1].vol = big.NewRat(2, 1)
			return entryKindOf(s)
		}, want: EntryRecovery, wantInnerBase: ""},
	// 추격 금지 60일선(laneAChasing 의 maClose(s, laneAChaseMADays)). 70봉, 나머지 1000, 마지막 1060.
	// 전고점(뒤에서 1 ~ 60째 고가 최댓값) 5000 × 0.97 = 4850 > 1060 → 전고점 쪽은 추격 아님(안쪽 끝 봉을 1000 으로 바꾸면 최댓값 1000 ≤ 1060 이라 역시 아님).
	// 창 60: (1060 + 58×1000 + 5000) ÷ 60 = 64060 ÷ 60 = 1067.67 > 1060 이고 × 0.97 = 1035.64 ≤ 1060 → true.
	// 창 59: (1060 + 58×1000) ÷ 59 = 59060 ÷ 59 = 1001.02 < 1060 → false.
	// 창 61: (64060 + 500) ÷ 61 = 64560 ÷ 61 = 1058.36 < 1060 → false.
	// 안쪽 끝 봉 1000: (1060 + 59×1000) ÷ 60 = 1001 < 1060 → false.
	{name: "chase_ma60", bars: 70, n: 60, end: 0, base: 1000, inner: 5000, outer: 500, set: map[int]int64{0: 1060},
		judge: func(t *testing.T, s []dayBar) string {
			got, err := laneAChasing(s)
			if err != nil {
				return "error: " + err.Error()
			}
			return fmt.Sprint(got)
		}, want: "true", wantInnerBase: "false"},
	// 60일선 이탈 매도(laneASignals 의 cross(s, laneAMA60ExitMADays, false)). 260봉, 나머지 1000 · 거래량 1000, 뒤에서 1째 990 · 마지막 900(거래량 2000 — 앞 20봉 평균 1000 × 1.5 이상).
	// 보유 1000주(목표 미도달 · 역배열 아님 — 20일선 매도 · 차수 매수 갈래 없음). 창 끝 1 = 전일 60일선 창(뒤에서 1 ~ 60째)의 안쪽 끝이 뒤에서 60째.
	// 창 60: 당일 (900 + 990 + 58×1000) ÷ 60 = 59890 ÷ 60 = 998.17 > 900, 전일 (990 + 58×1000 + 400) ÷ 60 = 59390 ÷ 60 = 989.83 ≤ 전일 종가 990 → 아래로 뚫음 + 거래량
	//   → 1000주 절반 500주 시가 매도(ma60_break_volume).
	// 창 59: 전일 (990 + 58×1000) ÷ 59 = 58990 ÷ 59 = 999.83 > 990 → 뚫음 아님 → 주문 없음.
	// 창 61: 전일 (59390 + 2000) ÷ 61 = 61390 ÷ 61 = 1006.39 > 990 → 주문 없음.
	// 안쪽 끝 봉 1000: 전일 (990 + 59×1000) ÷ 60 = 59990 ÷ 60 = 999.83 > 990 → 주문 없음.
	{name: "ma60_exit_break", bars: 260, n: 60, end: 1, base: 1000, inner: 400, outer: 2000, set: map[int]int64{0: 900, 1: 990},
		judge: func(t *testing.T, s []dayBar) string {
			specs := make([]dspec, len(s))
			for i, b := range s {
				specs[i] = flatSpec(b.rawClose, "1000")
			}
			specs[len(specs)-1].v = "2000"
			sc, d := laneAScenario(t, MarketKR, map[string][]dspec{"P": specs})
			c := ctxFor(t, sc.input(d, nil, nil))
			a := NewLedger().Accounts[0]
			a.Positions = []Position{withStopPct(Position{Market: MarketKR, Symbol: "P", Sector: "C26", Qty: "1000", AvgPrice: "1000.0000", Invested: "0", LastBuyPrice: "1000", LastBuyQty: "1000", Target: "1300", Tranche: 1}, 12)}
			log := DayLog{Trades: map[string][]Trade{}}
			if err := a.laneASignals(c, nil, &log); err != nil {
				return "error: " + err.Error()
			}
			var parts []string
			for _, o := range a.Orders {
				parts = append(parts, fmt.Sprintf("%s %s %s %s %s", o.Symbol, o.Side, o.Kind, o.Qty, o.Reason))
			}
			return fmt.Sprintf("orders [%s] · events %d", strings.Join(parts, "; "), len(log.Events))
		}, want: "orders [P sell open 500 ma60_break_volume] · events 0", wantInnerBase: "orders [] · events 0"},

	// ─── 로트 C(사람 회신 2026-12-15 D10 121 — R1m 일봉 이평 창 일곱 자리의 아래 방향). 줄 판정 함수 · 픽스처 도우미는 r1c_bounds_test.go. ───
	// 항목 7 역배열 네 줄 공통: 300봉 내림 추세 — 뒤에서 k 째 나머지 봉 = 10000 + k(마지막 종가 10000, step 1). 합: Σ_{k=0..19} = 200190 · Σ_{0..59} = 601770 · Σ_{0..119} = 1207140.
	// 판정 글자 = 「score 점수 inverse 역배열」. 줄마다 창 N 은 역배열이 아니고(1점), 창 N−1 · N+1 · 안쪽 끝 봉 10000 은 역배열(0점)이 되게 값을 고름.

	// 항목 7 역배열의 5일선(laneAItem7 의 maClose(s, laneAItem7MA5Days)). 안쪽 끝(뒤에서 4째) 10100 · 바깥쪽 첫(5째) 9900.
	// 다른 이평: 20일선 (200190 − 10004 − 10005 + 10100 + 9900) ÷ 20 = 200181 ÷ 20 = 10009.05 · 60일선 (601770 − 20009 + 20000) ÷ 60 = 601761 ÷ 60 = 10029.35 ·
	//   120일선 (1207140 − 20009 + 20000) ÷ 120 = 1207131 ÷ 120 = 10059.43. 종가 10000 < 20일선 → 「모두 위」 아님.
	// 창 5: (10000 + 10001 + 10002 + 10003 + 10100) ÷ 5 = 50106 ÷ 5 = 10021.2 > 20일선 → 역배열 아님 → 1점.
	// 창 4: 40006 ÷ 4 = 10001.5 < 20일선 < 60일선 < 120일선 → 역배열 → 0점. 창 6: (50106 + 9900) ÷ 6 = 60006 ÷ 6 = 10001 → 역배열 → 0점.
	// 안쪽 끝 봉 10000: 5일선 50006 ÷ 5 = 10001.2 · 20일선 (180181 + 10000 + 9900) ÷ 20 = 10004.05 · 60일선 601661 ÷ 60 = 10027.68 · 120일선 1207031 ÷ 120 = 10058.59 → 역배열 → 0점.
	{name: "item7_ma5_inverse", bars: 300, n: 5, end: 0, base: 10000, step: 1, inner: 10100, outer: 9900,
		judge: r1cItem7Of, want: "score 1 inverse false", wantInnerBase: "score 0 inverse true"},
	// 항목 7 역배열 · 「모두 위」 의 20일선(laneAItem7 의 maClose(s, laneAItem7MA20Days) — 이 줄은 역배열 비교 자리로 가름). 안쪽 끝(19째) 9800 · 바깥쪽 첫(20째) 10200.
	// 다른 이평: 5일선 10002 · 60일선 (601770 − 10019 − 10020 + 9800 + 10200) ÷ 60 = 601731 ÷ 60 = 10028.85 · 120일선 (1207140 − 20039 + 20000) ÷ 120 = 1207101 ÷ 120 = 10059.18.
	// 창 20: (Σ_{0..18} 190171 + 9800) ÷ 20 = 199971 ÷ 20 = 9998.55 < 5일선 → 역배열 아님. 종가 10000 > 9998.55 이나 주 조건이 거짓
	//   (마지막 주 종가 10000 < 20주선 = 10000 + (0 + 5 + … + 95) ÷ 20 + (10200 − 10020) ÷ 20 = 10056.5 — 주 종가 = 금요일 = 뒤에서 5의 배수째) → 「모두 위」 아님 → 1점.
	// 창 19: 190171 ÷ 19 = 10009 → 10002 < 10009 < 10028.85 < 10059.18 → 역배열 → 0점. 창 21: (199971 + 10200) ÷ 21 = 210171 ÷ 21 = 10008.14 → 역배열 → 0점.
	// 안쪽 끝 봉 10000: 20일선 200171 ÷ 20 = 10008.55 · 60일선 601931 ÷ 60 = 10032.18 · 120일선 1207301 ÷ 120 = 10060.84 → 역배열 → 0점.
	{name: "item7_ma20_inverse", bars: 300, n: 20, end: 0, base: 10000, step: 1, inner: 9800, outer: 10200,
		judge: r1cItem7Of, want: "score 1 inverse false", wantInnerBase: "score 0 inverse true"},
	// 항목 7 역배열의 60일선(maClose(s, laneAItem7MA60Days)). 안쪽 끝(59째) 8800 · 바깥쪽 첫(60째) 10200.
	// 다른 이평: 5일선 10002 · 20일선 200190 ÷ 20 = 10009.5 · 120일선 (1207140 − 10059 − 10060 + 8800 + 10200) ÷ 120 = 1206021 ÷ 120 = 10050.18. 종가 < 20일선 → 「모두 위」 아님.
	// 창 60: (Σ_{0..58} 591711 + 8800) ÷ 60 = 600511 ÷ 60 = 10008.52 < 20일선 → 역배열 아님 → 1점.
	// 창 59: 591711 ÷ 59 = 10029 → 10009.5 < 10029 < 10050.18 → 역배열 → 0점. 창 61: (600511 + 10200) ÷ 61 = 610711 ÷ 61 = 10011.66 → 역배열 → 0점.
	// 안쪽 끝 봉 10000: 60일선 601711 ÷ 60 = 10028.52 · 120일선 1207221 ÷ 120 = 10060.18 → 역배열 → 0점.
	{name: "item7_ma60_inverse", bars: 300, n: 60, end: 0, base: 10000, step: 1, inner: 8800, outer: 10200,
		judge: r1cItem7Of, want: "score 1 inverse false", wantInnerBase: "score 0 inverse true"},
	// 항목 7 역배열의 120일선(maClose(s, laneAItem7MA120Days)). 안쪽 끝(119째) 6000 · 바깥쪽 첫(120째) 11000. 다른 이평: 5일선 10002 · 20일선 10009.5 · 60일선 601770 ÷ 60 = 10029.5.
	// 창 120: (Σ_{0..118} 1197021 + 6000) ÷ 120 = 1203021 ÷ 120 = 10025.18 < 60일선 → 역배열 아님 → 1점.
	// 창 119: 1197021 ÷ 119 = 10059 → 역배열 → 0점. 창 121: (1203021 + 11000) ÷ 121 = 1214021 ÷ 121 = 10033.23 → 역배열 → 0점.
	// 안쪽 끝 봉 10000: 1207021 ÷ 120 = 10058.51 → 역배열 → 0점.
	{name: "item7_ma120_inverse", bars: 300, n: 120, end: 0, base: 10000, step: 1, inner: 6000, outer: 11000,
		judge: r1cItem7Of, want: "score 1 inverse false", wantInnerBase: "score 0 inverse true"},
	// 목표 익절 뒤 20일선 이탈 전량 매도(laneASignals 의 maClose(s, laneATargetBreakMA20Days)). 260봉, 나머지 1000 · 거래량 전부 1000(60일선 이탈 절반은 거래량이 없어 늘 아님),
	// 마지막 990. 보유 10주 · 목표 도달(target_hit).
	// 창 20: (990 + 18×1000 + 800) ÷ 20 = 19790 ÷ 20 = 989.5 ≤ 종가 990 → 이탈 아님 → 주문 없음.
	// 창 19: (990 + 18×1000) ÷ 19 = 18990 ÷ 19 = 999.47 > 990 → ma20_break 10주. 창 21: (19790 + 1500) ÷ 21 = 21290 ÷ 21 = 1013.81 > 990 → 매도.
	// 안쪽 끝 봉 1000: (990 + 19×1000) ÷ 20 = 999.5 > 990 → 매도.
	{name: "target_break_ma20", bars: 260, n: 20, end: 0, base: 1000, inner: 800, outer: 1500, set: map[int]int64{0: 990},
		judge: func(t *testing.T, s []dayBar) string {
			return r1cHeldOrders(t, s, func(p *Position) { p.TargetHit = true })
		}, want: "orders [] · events 0", wantInnerBase: "orders [P sell open qty 10 ma20_break] · events 0"},
	// 역배열 진입 포지션의 2차 매수 = 20일선 회복 돌파(laneASignals 의 cross(s, laneAInverseTranche2MADays, true) — 차수 1). 260봉, 나머지 980, 뒤에서 1째 990 · 마지막 1020,
	// 거래량 전부 1000. 창 끝 1 = 전일 20일선 창(뒤에서 1 ~ 20째)의 안쪽 끝이 뒤에서 20째(entry_ma20_recovery 줄과 같은 값 — 다른 자리).
	// 창 20: 당일 (1020 + 990 + 18×980) ÷ 20 = 19650 ÷ 20 = 982.5 < 1020, 전일 (990 + 18×980 + 1200) ÷ 20 = 19830 ÷ 20 = 991.5 ≥ 전일 종가 990 → 회복 돌파 → 2차 매수.
	// 창 19: 전일 (990 + 18×980) ÷ 19 = 18630 ÷ 19 = 980.53 < 990 → 돌파 아님. 창 21: 전일 (19830 + 500) ÷ 21 = 20330 ÷ 21 = 968.10 < 990 → 아님.
	// 안쪽 끝 봉 980: 전일 (990 + 19×980) ÷ 20 = 19610 ÷ 20 = 980.5 < 990 → 아님.
	// (60일선 아래로 뚫음은 당일 종가 1020 > 당일 60일선 (1020 + 990 + 1200 + 500 + 56×980) ÷ 60 = 976.5 라 아님.)
	{name: "inverse_tranche2_ma20", bars: 260, n: 20, end: 1, base: 980, inner: 1200, outer: 500, set: map[int]int64{0: 1020, 1: 990},
		judge: func(t *testing.T, s []dayBar) string {
			return r1cHeldOrders(t, s, func(p *Position) { p.Inverse, p.Tranche = true, 1 })
		}, want: "orders [P buy entry tranche 2] · events 0", wantInnerBase: "orders [] · events 0"},
	// 역배열 진입 포지션의 3차 매수 = 60일선 회복 돌파(cross(s, laneAInverseTranche3MADays, true) — 차수 2). 260봉, 나머지 980, 뒤에서 1째 990 · 마지막 1020, 거래량 전부 1000.
	// 창 끝 1 = 전일 60일선 창(뒤에서 1 ~ 60째)의 안쪽 끝이 뒤에서 60째.
	// 창 60: 당일 (1020 + 990 + 58×980) ÷ 60 = 58850 ÷ 60 = 980.83 < 1020, 전일 (990 + 58×980 + 1600) ÷ 60 = 59430 ÷ 60 = 990.5 ≥ 990 → 회복 돌파 → 3차 매수.
	// 창 59: 전일 (990 + 58×980) ÷ 59 = 57830 ÷ 59 = 980.17 < 990 → 아님. 창 61: 전일 (59430 + 500) ÷ 61 = 59930 ÷ 61 = 982.46 < 990 → 아님.
	// 안쪽 끝 봉 980: 전일 (57830 + 980) ÷ 60 = 58810 ÷ 60 = 980.17 < 990 → 아님.
	{name: "inverse_tranche3_ma60", bars: 260, n: 60, end: 1, base: 980, inner: 1600, outer: 500, set: map[int]int64{0: 1020, 1: 990},
		judge: func(t *testing.T, s []dayBar) string {
			return r1cHeldOrders(t, s, func(p *Position) { p.Inverse, p.Tranche = true, 2 })
		}, want: "orders [P buy entry tranche 3] · events 0", wantInnerBase: "orders [] · events 0"},
}

// TestR1m2b2WindowBoundary 는 표의 줄마다(서브시험 하나씩 — 줄끼리 픽스처를 나누지 않음) 창 N 의 판정과, 안쪽 끝 봉이 판정을 가르는 값임을 고정함.
func TestR1m2b2WindowBoundary(t *testing.T) {
	for _, r := range boundaryRows {
		t.Run(r.name, func(t *testing.T) {
			if got := r.judge(t, boundaryFixture(t, r)); got != r.want {
				t.Errorf("창 %d 판정 %q, want %q(창 경계 — 안쪽 끝 봉 %d · 바깥쪽 첫 봉 %d)", r.n, got, r.want, r.inner, r.outer)
			}
			nb := r
			nb.inner = r.base
			if got := r.judge(t, boundaryFixture(t, nb)); got != r.wantInnerBase {
				t.Errorf("안쪽 끝 봉을 %d 로 바꾼 판정 %q, want %q(그 봉이 판정을 가르는 값이어야 함)", r.base, got, r.wantInnerBase)
			}
		})
	}
}

// TestR1m2b2SignalReturnsMonotonic 은 리포트 신호 단위 사후 수익률의 두 시점(4주 · 8주)을 날마다 다른 종가로 고정함 — 평평한 종가(로트 B)는 3주 · 7주도 같은 값이라 못 가름.
// 이 둘은 봉 창이 아니라 달력 주(매수일 + 7×주 일) · 단계 디렉터리 픽스처라 위 표에 넣지 않음.
// 달력 날마다 단계(2027-01-04 부터 70일 — 마지막 2027-03-14), 둘째 날(2027-01-05) 체결 단계에 X 1주 매수(체결가 100). 종가 = 100 + 날 번호(2027-01-04 = 0 — 단조 증가).
// 4주 뒤 2027-02-02 = 29번 → (129 − 100) ÷ 100 = 29.00%. 3주 뒤 01-26 = 22번 → 22.00%, 5주 뒤 02-09 = 36번 → 36.00%.
// 8주 뒤 2027-03-02 = 57번 → 57.00%. 7주 뒤 02-23 = 50번 → 50.00%, 9주 뒤 03-09 = 64번 → 64.00%(마지막 단계 03-14 이하라 「미도달」 이 아님).
// 4주 칸 · 8주 칸은 서브시험을 나눔(한 시점만 고친 변이가 다른 칸 단언에 기대지 않게).
func TestR1m2b2SignalReturnsMonotonic(t *testing.T) {
	days := make([]string, 70)
	for i := range days {
		days[i] = addDays(t, "2027-01-04", i)
	}
	if days[len(days)-1] != "2027-03-14" {
		t.Fatalf("픽스처 마지막 날 %s, want 2027-03-14", days[len(days)-1])
	}
	root := t.TempDir()
	for i, d := range days {
		fills := synthStage{in: StageInput{Day: DayInput{TradingDays: days[:i+1]}}}
		if i == 1 {
			fills.trades = map[string][]Trade{AccountA: {buyTrade(MarketKR, "X", "1", "1")}}
		}
		writeSynth(t, root, MarketKR, d, StageFills, fills)
		bars := make([]dspec, i+1)
		for k := range bars {
			bars[k] = flatSpec(fmt.Sprint(100+k), "1")
		}
		writeSynth(t, root, MarketKR, d, stageSignals, synthStage{in: StageInput{Day: DayInput{TradingDays: days[:i+1],
			Daily: map[string][]DailyBar{"X": dailyFor(t, MarketKR, days[:i+1], bars)}}}})
	}
	out, err := Report(root, days[len(days)-1])
	if err != nil {
		t.Fatal(err)
	}
	prefix := "| A | KR | X | 2027-01-05 (" + reportFillNoDisc + ") | 100 | "
	cell := func(t *testing.T, k int) string {
		t.Helper()
		for _, l := range strings.Split(out, "\n") {
			if strings.HasPrefix(l, prefix) {
				cells := strings.Split(strings.TrimSuffix(strings.TrimPrefix(l, prefix), " |"), " | ")
				if len(cells) != 2 {
					t.Fatalf("신호 단위 수익 줄 칸 수 %d, want 2(4주 · 8주): %q", len(cells), l)
				}
				return cells[k]
			}
		}
		t.Fatalf("신호 단위 수익 줄(%q…) 없음\n%s", prefix, out)
		return ""
	}
	t.Run("4w", func(t *testing.T) {
		if got := cell(t, 0); got != "29.00%" {
			t.Errorf("4주 칸 %q, want 29.00%%(3주면 22.00%% · 5주면 36.00%%)", got)
		}
	})
	t.Run("8w", func(t *testing.T) {
		if got := cell(t, 1); got != "57.00%" {
			t.Errorf("8주 칸 %q, want 57.00%%(7주면 50.00%% · 9주면 64.00%%)", got)
		}
	})
}
