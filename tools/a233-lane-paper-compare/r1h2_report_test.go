package main

// r1h2_report_test.go 는 r1h Manager 독립 변이(대상 50c480190)에서 살아남은 매매 단위 기여 변이 넷(K18 · K18b · K12 · K14b)을 닫는 시험임
// (사람 회신 2026-12-17 「생존 4는 사유 코드 · 리포트 문구 글자 그대로」 — 상수 이름이 아니라 글자로 비교해 이름만 바꾼 편집도 잡게).
// 상태는 writeSynth 로 쓴 계좌 B · KR 합성 단계(지어낸 종목 · 값).

import (
	"strings"
	"testing"
)

// r1h2Stage 는 계좌 B · KR 합성 단계 하나임(재무 결과 · B 매매 · 이벤트).
type r1h2Stage struct {
	day, stage string
	fin        []FinResult
	trades     []Trade
	events     []Event
}

// r1h2Run 은 stages 를 쓰고 리포트의 재무 필터 기여 절 줄들 · 매매별 「종목 기여」 · 매매 밖 나머지(rest)를 돌려줌.
func r1h2Run(t *testing.T, stages []r1h2Stage) (section []string, trades, rest string) {
	t.Helper()
	root := t.TempDir()
	for _, s := range stages {
		var tr map[string][]Trade
		if len(s.trades) > 0 {
			tr = map[string][]Trade{AccountB: s.trades}
		}
		writeSynth(t, root, MarketKR, s.day, s.stage, synthStage{in: StageInput{FinResults: s.fin}, trades: tr, events: s.events})
	}
	asOf := stages[len(stages)-1].day
	out, err := Report(root, asOf)
	if err != nil {
		t.Fatal(err)
	}
	r := r1hLoad(t, root, asOf)
	pos, rs := r.laneBPositions()
	if r.err != nil {
		t.Fatal(r.err)
	}
	var got []string
	for _, p := range pos {
		got = append(got, p.symbol+" "+p.sum.RatString())
	}
	return r1hSection(t, out, r1hFilterHead), strings.Join(got, "; "), rs.RatString()
}

// r1h2Trade 는 계좌 B 의 KR 지정가 매매 하나임(after = 체결 뒤 보유 수량).
func r1h2Trade(sym, side, qty, amount, fee, after string) Trade {
	return Trade{Market: MarketKR, Symbol: sym, Side: side, Kind: TradeLimit, Label: "10:00", Price: "1000", Qty: qty, Amount: amount, Fee: fee,
		AvgPrice: "1000.0000", PositionQty: after, Invested: "10000"}
}

// r1h2DebtPass 는 종목 sym 의 재무 결과(부채비율 업종 비교 통과 하나)임 — 검사 이름 · 상태는 글자 그대로.
func r1h2DebtPass(sym string) []FinResult {
	return []FinResult{{Symbol: sym, Status: "pass", Checks: []FinCheck{{Check: "debt_ratio_vs_industry", Status: "pass"}}}}
}

const (
	r1h2Head  = "- 기여는 매매 단위(새 매수 → 보유 0 — 매수 · 매도 · 배당과 끝 평가를 그 매매에 귀속), 그 매수를 낸 신호 단계의 필터 결과에만 셈"
	r1h2NoFin = "- 필터 결과 없는 새 매수(그 매수를 낸 신호 단계에 그 종목 재무 결과 없음 — 어느 항목에도 넣지 않음): 매매 "
)

// r1h2Want 는 절 줄들이 want 와 글자 그대로 같은지 봄.
func r1h2Want(t *testing.T, got []string, want ...string) {
	t.Helper()
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("절\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// TestR1h2FilterContributionFees 는 매매 기여가 매수 금액 + 매수 수수료를 빼고 매도 금액 − 매도 수수료를 더함을 값으로 고정함(K18 · K18b).
// 매수 수수료 7 · 매도 수수료 30 — 정답 −(10000 + 7) + (12000 − 30) = 1963, 매수 부호만 뒤집히면 1977 · 매도만 2023 · 둘 다 2037(서로 안 지워짐).
func TestR1h2FilterContributionFees(t *testing.T) {
	sec, trades, rest := r1h2Run(t, []r1h2Stage{
		{day: "2027-01-04", stage: StageFills},
		{day: "2027-01-04", stage: stageSignals, fin: r1h2DebtPass("X")},
		{day: "2027-01-05", stage: StageFills, trades: []Trade{r1h2Trade("X", SideBuy, "10", "10000", "7", "10")}},
		{day: "2027-01-05", stage: stageSignals},
		{day: "2027-01-06", stage: StageFills, trades: []Trade{r1h2Trade("X", SideSell, "10", "12000", "30", "0")}},
		{day: "2027-01-06", stage: stageSignals},
	})
	if trades != "X 1963" || rest != "0" {
		t.Errorf("매매 %q · rest %s, want 「X 1963」 · 0", trades, rest)
	}
	r1h2Want(t, sec, r1h2Head,
		"- debt_ratio_vs_industry: 통과 매매 1(종목 1) · B 기여 합 1,963 · 적용 불가로 뺀 매매 0(종목 없음) (매수는 체결 단계 — 공시 없이 집행)",
		r1h2NoFin+"0 · 종목 없음")
}

// TestR1h2FilterContributionAfterClose 는 매매가 닫힌(보유 0) 뒤 그 종목에 생긴 금액이 닫힌 매매에 더해지지 않고 매매 밖 나머지(rest)로 감을 고정함(K12).
// 실제 원장에서는 생기지 않는 모양(배당은 보유가 있을 때만 적립) — 닫힘을 잊는 편집(delete 빠짐)을 잡으려는 것.
// 정답 매매 X = −10000 + 11000 = 1000 · rest 500, 닫힘을 잊으면 매매 1500 · rest 0.
func TestR1h2FilterContributionAfterClose(t *testing.T) {
	sec, trades, rest := r1h2Run(t, []r1h2Stage{
		{day: "2027-01-04", stage: StageFills},
		{day: "2027-01-04", stage: stageSignals, fin: r1h2DebtPass("X")},
		{day: "2027-01-05", stage: StageFills, trades: []Trade{r1h2Trade("X", SideBuy, "10", "10000", "0", "10")}},
		{day: "2027-01-05", stage: stageSignals},
		{day: "2027-01-06", stage: StageFills, trades: []Trade{r1h2Trade("X", SideSell, "10", "11000", "0", "0")}},
		{day: "2027-01-06", stage: stageSignals},
		{day: "2027-01-07", stage: StageFills, events: []Event{{Account: AccountB, Market: MarketKR, Symbol: "X", Kind: EventDividend, Detail: "500"}}},
		{day: "2027-01-07", stage: stageSignals},
	})
	if trades != "X 1000" || rest != "500" {
		t.Errorf("매매 %q · rest %s, want 「X 1000」 · 500", trades, rest)
	}
	r1h2Want(t, sec, r1h2Head,
		"- debt_ratio_vs_industry: 통과 매매 1(종목 1) · B 기여 합 1,000 · 적용 불가로 뺀 매매 0(종목 없음) (매수는 체결 단계 — 공시 없이 집행)",
		r1h2NoFin+"0 · 종목 없음")
}

// TestR1h2FilterContributionSignalStageBuy 는 신호 단계에 적힌 새 매수가 그 단계의 재무 결과에 묶이지 않고 「필터 결과 없는 새 매수」 줄로 감을 고정함(K14b).
// 실제 원장에서는 신호 단계가 매매를 기록하지 않음 — 「체결 단계의 매수만 바로 앞 신호 단계 결과에 묶음」 조건이 빠지는 편집을 잡으려는 것.
func TestR1h2FilterContributionSignalStageBuy(t *testing.T) {
	sec, trades, _ := r1h2Run(t, []r1h2Stage{
		{day: "2027-01-04", stage: StageFills},
		{day: "2027-01-04", stage: stageSignals, fin: r1h2DebtPass("X"), trades: []Trade{r1h2Trade("X", SideBuy, "10", "10000", "0", "10")}},
	})
	if trades != "X -10000" {
		t.Errorf("매매 %q, want 「X -10000」", trades)
	}
	r1h2Want(t, sec, r1h2Head, "- 필터 결과가 있는 레인 B 매매 없음", r1h2NoFin+"1 · 종목 X")
}
