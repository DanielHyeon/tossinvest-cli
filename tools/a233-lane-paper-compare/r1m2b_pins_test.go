package main

// r1m2b_pins_test.go 는 R1m2-B ⓪ 의 시험임(사람 회신 2026-12-14 「R1m 생존 셋 · 후속 로트 — 답」 D10 120 — 「같은 방법(시험 먼저 → 뽑기 → 거울 키)」,
// 조건은 D10 117 조건 2 「죽지 않으면 그 값은 시험이 안 잡는 자리이므로, 그 행은 시험을 먼저 넣고 나서 추출한다」).
// 뽑기 전 코드에서 45행 밖 식 안 숫자를 한 칸 올린 변이(analysis/harness/r1m2b_mutation/mutate.py pre — 결과 analysis/mutation/r1m2b-mutations.txt)가
// 살아남은 값마다 그 값을 행동으로 고정함. 기대값은 손으로 셈(코드에서 읽어 비교하지 않음) — 셈은 시험마다 머리 주석에 적음.
// 날짜 · 가격은 전부 지어낸 값임.

import (
	"math/big"
	"strings"
	"testing"
)

// r1m2bFlat 는 평일 n 봉(2027-03-01 월부터) 종가 1000 인 일봉임 — set 의 「뒤에서 k 째(마지막 = 0)」 봉만 그 종가로 바꿈(시가 · 고가 · 저가 = 종가, 거래량 1).
func r1m2bFlat(t *testing.T, n int, set map[int]int64) []dayBar {
	t.Helper()
	cl := make([]int64, n)
	for i := range cl {
		cl[i] = 1000
		if v, ok := set[n-1-i]; ok {
			cl[i] = v
		}
	}
	return r1mBars(tradingDays(t, "2027-03-01", n), cl)
}

// TestR1m2bEntryMA20TwoSites 는 레인 A 진입 조건의 20일선 두 자리(눌림의 maClose · 회복 돌파의 cross)를 자리마다 따로 고정함.
// 30봉, 나머지 종가 1000.
//
//	ⓐ 눌림 자리: 마지막 종가 1010 · 저가 1000.5, 뒤에서 20째(20일 창 바로 밖) 900.
//	   20일선 (19×1000 + 1010) ÷ 20 = 1000.5 → 종가 > 20일선 · 저가 ≤ 20일선 → pullback.
//	   21일선이면 (20010 + 900) ÷ 21 = 995.71 < 저가 → 눌림 아님, 회복 돌파도 전일 종가 1000 > 전일 20일선 (19×1000 + 900) ÷ 20 = 995 → "".
//	ⓑ 회복 돌파 자리: 뒤에서 1째 990 · 마지막 1020(저가 = 종가) · 마지막 거래량 2(앞 20봉 평균 1 × 1.5 이상), 뒤에서 21째 500.
//	   20일선 (18×1000 + 990 + 1020) ÷ 20 = 1000.5 → 저가 1020 > 20일선이라 눌림 아님.
//	   전일 20일선 (19×1000 + 990) ÷ 20 = 999.5 ≥ 전일 종가 990, 종가 1020 > 20일선 → 돌파 + 거래량 → recovery.
//	   돌파를 21일선으로 보면 전일 21일선 (19×1000 + 990 + 500) ÷ 21 = 975.71 < 전일 종가 990 → 돌파 아님 → "".
func TestR1m2bEntryMA20TwoSites(t *testing.T) {
	a := r1m2bFlat(t, 30, map[int]int64{0: 1010, 20: 900})
	a[len(a)-1].low = big.NewRat(2001, 2)
	if got, err := laneAEntryKind(a); err != nil || got != EntryPullback {
		t.Errorf("ⓐ 눌림 자리: laneAEntryKind = %q · %v, want %q", got, err, EntryPullback)
	}
	b := r1m2bFlat(t, 30, map[int]int64{0: 1020, 1: 990, 21: 500})
	b[len(b)-1].vol = big.NewRat(2, 1)
	if got, err := laneAEntryKind(b); err != nil || got != EntryRecovery {
		t.Errorf("ⓑ 회복 돌파 자리: laneAEntryKind = %q · %v, want %q", got, err, EntryRecovery)
	}
}

// TestR1m2bChasingMA60 은 추격 금지의 60일선을 고정함 — 저항 둘(D 전 60봉 고가 최댓값 · 60일선) 중 60일선만 걸리는 픽스처.
// 70봉, 나머지 종가 1000: 마지막 1060 · 뒤에서 5째 5000 · 뒤에서 60째(60일 창 바로 밖) 500.
// 전고점 5000 × 0.97 = 4850 > 1060 → 전고점으로는 추격 아님.
// 60일선(뒤에서 0 ~ 59째) (58×1000 + 5000 + 1060) ÷ 60 = 64060 ÷ 60 = 1067.67 > 1060 이고 × 0.97 = 1035.64 ≤ 1060 → 추격(참).
// 61일선이면 (64060 + 500) ÷ 61 = 1058.36 < 1060 → 60일선 쪽도 저항 아님 → 거짓.
func TestR1m2bChasingMA60(t *testing.T) {
	s := r1m2bFlat(t, 70, map[int]int64{0: 1060, 5: 5000, 60: 500})
	if got, err := laneAChasing(s); err != nil || !got {
		t.Errorf("laneAChasing = %v · %v, want true(60일선 바로 아래)", got, err)
	}
}

// TestR1m2bMA60ExitBreak 는 보유 포지션의 「60일선 이탈 + 거래량」 절반 매도의 60일선을 고정함(laneASignals).
// 260봉 종가 1000 · 거래량 1000, 마지막 종가 900 · 거래량 2000(앞 20봉 평균 1000 × 1.5 이상), 뒤에서 61째(60일 창 바로 밖) 종가 2000.
// 60일선 (59×1000 + 900) ÷ 60 = 998.33 > 종가 900, 전일 60일선 1000 ≤ 전일 종가 1000 → 아래로 뚫음 → 1000주의 절반 500주 시가 매도(ma60_break_volume).
// 61일선이면 전일 61일선 (60×1000 + 2000) ÷ 61 = 1016.39 > 전일 종가 1000 → 뚫음 아님 → 매도 없음.
func TestR1m2bMA60ExitBreak(t *testing.T) {
	specs := make([]dspec, 260)
	for i := range specs {
		specs[i] = flatSpec("1000", "1000")
	}
	specs[259-61] = flatSpec("2000", "1000")
	specs[259] = dspec{"1000", "1000", "900", "900", "2000"}
	sc, d := laneAScenario(t, MarketKR, map[string][]dspec{"P": specs})
	c := ctxFor(t, sc.input(d, nil, nil))
	a := NewLedger().Accounts[0]
	a.Positions = []Position{withStopPct(Position{Market: MarketKR, Symbol: "P", Sector: "C26", Qty: "1000", AvgPrice: "1000.0000", Invested: "0", LastBuyPrice: "1000", LastBuyQty: "1000", Target: "1300", Tranche: 1}, 12)}
	log := DayLog{Trades: map[string][]Trade{}}
	if err := a.laneASignals(c, nil, &log); err != nil {
		t.Fatal(err)
	}
	want := []Order{{Market: MarketKR, Symbol: "P", Side: SideSell, Kind: OrderOpen, Qty: "500", Reason: "ma60_break_volume", SignalDate: d}}
	if jsonOf(t, a.Orders) != jsonOf(t, want) || len(log.Events) != 0 {
		t.Errorf("orders %s events %s, want %s and no event", jsonOf(t, a.Orders), jsonOf(t, log.Events), jsonOf(t, want))
	}
}

// TestR1m2bItemPointsMax2 는 공시 채점 항목 2 · 3 · 4 · 6 의 점수 범위 최대 2 를 고정함(laneACheck — 범위 밖이면 input_missing).
// 가격 통과 후보(laneAPullback — 항목 7 = 2)에 항목 넷 2점이면 합 10 → 통과(""). 한 항목만 3 이면 범위 밖 → input_missing
// (최대를 3 으로 보면 합 11 ≥ 8 → 통과가 됨).
func TestR1m2bItemPointsMax2(t *testing.T) {
	c := ctxFor(t, laneADay(t, MarketKR, "2026-11-16", map[string][]dspec{"P": laneAPullback(260)}))
	if why := laneACheck(c, candA("P"), &CandidateSignal{}); why != "" {
		t.Fatalf("대조(항목 넷 2점): reason %q, want 통과", why)
	}
	for name, set := range map[string]func(*CandidateA){
		"item2 3": func(a *CandidateA) { a.Item2 = intp(3) }, "item3 3": func(a *CandidateA) { a.Item3 = intp(3) },
		"item4 3": func(a *CandidateA) { a.Item4 = intp(3) }, "item6 3": func(a *CandidateA) { a.Item6 = intp(3) },
	} {
		cand := candA("P")
		set(&cand)
		if why := laneACheck(c, cand, &CandidateSignal{}); why != "input_missing" {
			t.Errorf("%s: reason %q, want input_missing(항목 점수 최대 2 밖)", name, why)
		}
	}
}

// TestR1m2bSignalReturnsEightWeeks 는 리포트 신호 단위 사후 수익률의 둘째 시점 8주를 고정함(첫 시점 4주는 TestReportForwardReturnNeedsCurrentBar 가 고정 —
// 그 시험은 36일짜리라 8주 칸이 늘 「미도달」 이어서 8 을 못 봄). 달력 날마다 단계(2027-01-04 부터 60일 — 마지막 2027-03-04),
// 둘째 날(2027-01-05) 체결 단계에 X 1주 매수(체결가 100), 종가는 늘 110.
// 4주 뒤 2027-02-02 · 8주 뒤 2027-03-02 둘 다 마지막 단계 이하 → 둘 다 (110 − 100) ÷ 100 = 10.00%.
// 9주로 보면 2027-03-09 > 마지막 단계 2027-03-04 → 「미도달」.
func TestR1m2bSignalReturnsEightWeeks(t *testing.T) {
	start := "2027-01-04"
	days := make([]string, 60)
	for i := range days {
		days[i] = addDays(t, start, i)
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
			bars[k] = dspec{"110", "110", "110", "110", "1"}
		}
		writeSynth(t, root, MarketKR, d, stageSignals, synthStage{in: StageInput{Day: DayInput{TradingDays: days[:i+1],
			Daily: map[string][]DailyBar{"X": dailyFor(t, MarketKR, days[:i+1], bars)}}}})
	}
	out, err := Report(root, days[len(days)-1])
	if err != nil {
		t.Fatal(err)
	}
	if days[len(days)-1] != "2027-03-04" {
		t.Fatalf("픽스처 마지막 날 %s, want 2027-03-04", days[len(days)-1])
	}
	row := "| A | KR | X | 2027-01-05 (" + reportFillNoDisc + ") | 100 | 10.00% | 10.00% |"
	if !strings.Contains(out, row) {
		t.Errorf("신호 단위 수익 줄 %q 없음\n%s", row, out)
	}
}
