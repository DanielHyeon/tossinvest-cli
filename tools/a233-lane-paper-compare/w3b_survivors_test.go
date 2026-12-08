package main

// w3b_survivors_test.go 는 앞 로트 Manager 독립 변이에서 살아남은 다섯(review §32 b1 · b3, §35 k3 · k6a · k6b)을 시험 행으로 닫음.
// 생산 코드는 이미 맞음 — 그 동작을 단언하는 행이 없었음(시험 누락). 실호출 0 — 입력은 코드로 만든 값뿐.

import (
	"strings"
	"testing"
)

// TestFinPeerQueryFailedBrokenCodeIsError 는 b1 을 닫음: 조회 실패 기업이라도 업종 코드가 깨져 있으면 종목 평가 전체가 오류임(기존 fail-closed).
// W3b 조립기는 실패 기업의 코드를 "" 이나 검사를 통과한 코드로만 넘기므로 생산에서는 닿지 않아야 하는 입력 — 닿으면 조용히 보류로 삼키지 않게 고정함.
func TestFinPeerQueryFailedBrokenCodeIsError(t *testing.T) {
	in := finBase()
	in.Peers = append(in.Peers, FinPeer{Symbol: "BROKEN", IndustryCode: "x1", QueryFailed: true})
	if _, err := FinEvaluate(in); err == nil || !strings.Contains(err.Error(), "bad industry code") {
		t.Fatalf("query-failed peer with a broken industry code: err %v, want bad industry code", err)
	}
}

// TestFinPeerQueryFailedBeatsNonPositiveEquity 는 b3 를 닫음: 같은 중분류 조회 실패와 자기 자본총계 ≤ 0 이 겹치면 업종 평균 검사는 조회 실패 보류임
// (갈래 순서 — 조회 실패가 앞). 어느 쪽도 통과는 아니고, 종합은 다른 검사(자본잠식 · 절대 상한)의 제외가 정함.
func TestFinPeerQueryFailedBeatsNonPositiveEquity(t *testing.T) {
	in := finBase()
	in.IndustryCode = "46" // 절대 상한 없는 업종 — (a) 의 갈래만 보임
	in.Peers = append(finPeers(5, "46", "100", "100"), FinPeer{Symbol: "FAILED", IndustryCode: "46", QueryFailed: true})
	finFY(&in).TotalEquity, finFY(&in).PaidInCapital = valS("0"), valS("0")
	r, err := FinEvaluate(in)
	if err != nil {
		t.Fatal(err)
	}
	if got := finCheckOf(t, r, FinCheckDebtIndustry); got.Status != FinStatusHold || got.Reason != FinReasonPeerQueryFailed {
		t.Fatalf("industry check %+v, want hold %s (query failure ahead of equity ≤ 0)", got, FinReasonPeerQueryFailed)
	}
}

// TestV2GapDownStopLevelIsStopLine 은 k3 를 닫음: 갭 하락으로 첫 봉 시가(130,000)가 손절선(135,614) 아래에서 열리면 체결가는 시가지만
// 기록의 규칙 값(level)은 손절선임 — 체결가 < 손절선이라 두 값이 갈리는 유일한 자리.
func TestV2GapDownStopLevelIsStopLine(t *testing.T) {
	l, in, fills := humanDay(t, humanPos("6474"), 6474, "131000", map[string]Bar{"09:01": {Open: "130000", High: "130500", Low: "129000", Close: "130000", Volume: "100"}})
	_, log, err := FillPhase(l, in, fills)
	if err != nil {
		t.Fatal(err)
	}
	tr := log.Trades[AccountB]
	if len(tr) != 1 || tr[0].Price != "130000" || tr[0].Level != "135614" {
		t.Fatalf("gap-down stop trades %+v, want one fill at 130000 with level 135614", tr)
	}
}

// TestV2ATRMissingDoesNotTakeDailySlot 은 k6a · k6b 를 닫음: 우선순위 1위 후보가 신호일 ATR 결측으로 못 사면 하루 2건 한도를 차지하지 않아
// 그 뒤 두 후보가 실제로 사짐(레인 A · B 각각). 결측 검사가 한도 검사보다 앞이라는 주석만 있던 자리를 실행으로 고정함.
func TestV2ATRMissingDoesNotTakeDailySlot(t *testing.T) {
	newSyms := func(orders []Order) []string {
		var out []string
		for _, o := range orders {
			if o.New {
				out = append(out, o.Symbol)
			}
		}
		return out
	}
	// 레인 A: 세 후보 총점 · 시총이 같아 종목 코드 순(P1 → P2 → P3). P1 의 창 안 봉 하나의 고가를 지워 ATR 결측으로 만듦(판정 뒤 — V2 시험과 같은 방식).
	daysA := tradingDays(t, "2025-01-01", 260)
	scA := scenario{m: MarketKR, days: daysA, index: dailyFor(t, MarketKR, daysA, risingIndex(260)), daily: map[string][]DailyBar{}}
	for _, s := range []string{"P1", "P2", "P3"} {
		scA.daily[s] = dailyFor(t, MarketKR, daysA, laneAPullback(260))
	}
	cA := ctxFor(t, scA.input(daysA[259], []CandidateA{candA("P1"), candA("P2"), candA("P3")}, nil))
	sigsA := evalLaneA(cA)
	cA.series["P1"][len(cA.series["P1"])-3].high = nil
	a := NewLedger().Accounts[0]
	logA := DayLog{Trades: map[string][]Trade{}}
	if err := a.laneASignals(cA, sigsA, &logA); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(newSyms(a.Orders), ","); got != "P2,P3" {
		t.Errorf("lane A new orders %q, want P2,P3 (P1 ATR missing must not take a slot) events %s", got, jsonOf(t, logA.Events))
	}
	// 레인 B: 상승여력 순(S1 0.9 → S2 0.8 → S3 0.7). S1 이 ATR 결측.
	daysB := tradingDays(t, "2025-01-01", 300)
	scB := scenario{m: MarketKR, days: daysB, index: dailyFor(t, MarketKR, daysB, risingIndex(300)), daily: map[string][]DailyBar{}}
	for _, s := range []string{"S1", "S2", "S3"} {
		scB.daily[s] = dailyFor(t, MarketKR, daysB, laneBBase(300))
	}
	for _, id := range []int{1, 2} {
		cB := ctxFor(t, scB.input(daysB[299], nil, []CandidateB{candB("S1", "0.9"), candB("S2", "0.8"), candB("S3", "0.7")}))
		sigsB := evalLaneB(cB)
		cB.series["S1"][len(cB.series["S1"])-3].high = nil
		b := NewLedger().Accounts[id]
		if err := b.laneBSignals(cB, sigsB, &DayLog{Trades: map[string][]Trade{}}); err != nil {
			t.Fatal(err)
		}
		if got := strings.Join(newSyms(b.Orders), ","); got != "S2,S3" {
			t.Errorf("lane B %s new orders %q, want S2,S3 (S1 ATR missing must not take a slot)", b.ID, got)
		}
	}
}
