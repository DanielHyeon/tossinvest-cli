package main

// report_w2b_test.go 는 W2b 의 리포트 줄을 고정함: 체결 단계 「공시 없이 집행」 머리말 · 매매 표시(D10 71), 공시 응답 형식 오류 건수(D10 71),
// US 실적 구간 판정 사유 건수 · Form 4 기록 대상 · 확인 불가 건수(D10 71), 주당 배당 근거 건수(지급 기준 — D10 56), AAPL 표본 한계(D10 51).
// 입력은 손으로 만든 loaded(합성 — 실행 결과가 아님).

import (
	"fmt"
	"strings"
	"testing"
)

func w2bLines(f func(line func(string, ...any))) []string {
	var got []string
	f(func(format string, a ...any) { got = append(got, fmt.Sprintf(format, a...)) })
	return got
}

// TestReportFillStageNoDisclosureLine 은 체결 단계 수(두 시장 합)를 「공시 없이 집행」 문장으로 적음을 고정함 — 상태 필드가 아니라 단계 종류로 셈.
func TestReportFillStageNoDisclosureLine(t *testing.T) {
	fill := func(day string) loaded { return loaded{ref: stageRef{day: day, stage: StageFills}} }
	sig := func(day string) loaded { return loaded{ref: stageRef{day: day, stage: stageSignals}} }
	r := &reporter{st: map[Market][]loaded{
		MarketKR: {fill("2026-11-16"), sig("2026-11-16"), fill("2026-11-17")},
		MarketUS: {fill("2026-11-16"), sig("2026-11-16")},
	}}
	want := "체결 단계 3회: 공시 없이 집행(가격만 씀 — 공시 판정은 그 주문을 낸 신호 단계의 것)"
	if got := w2bLines(r.fillStageLine); len(got) != 1 || got[0] != want {
		t.Errorf("line %q, want %q", got, want)
	}
}

// TestReportTradesCarryNoDisclosureLabel 은 날짜 · 종목별로 매매를 늘어놓는 표(신호 단위 수익 · 레인 간 갈린 지점 · 재무 필터 항목별 기여)가
// 체결 단계 매매에 「공시 없이 집행」 표시를 다는지 고정함(KR · US). 표시는 단계 종류에서 나옴(새 상태 필드 없음).
func TestReportTradesCarryNoDisclosureLabel(t *testing.T) {
	buy := func(sym string) Trade {
		return Trade{Symbol: sym, Side: SideBuy, Kind: "limit", Price: "100", Qty: "3", PositionQty: "3", Amount: "300", Fee: "0", AvgPrice: "100", Invested: "300"}
	}
	sig := loaded{ref: stageRef{day: "2026-11-16", stage: stageSignals}, acc: StageAccounts{Ledger: NewLedger()}, in: StageInput{FinResults: []FinResult{{Symbol: "B1", Checks: []FinCheck{{Check: "debt", Status: FinStatusPass}}}}},
		sigs: []CandidateSignal{{Lane: "B", Symbol: "A1", Reason: "upside_below_50"}, {Lane: "A", Symbol: "B1", Reason: "total_below_8"}}}
	fillKR := loaded{ref: stageRef{day: "2026-11-17", stage: StageFills}, acc: StageAccounts{Ledger: NewLedger(), Trades: map[string][]Trade{AccountA: {buy("A1")}, AccountB: {buy("B1")}}}}
	fillUS := loaded{ref: stageRef{day: "2026-11-17", stage: StageFills}, acc: StageAccounts{Ledger: NewLedger(), Trades: map[string][]Trade{AccountA: {buy("U1")}}}}
	r := &reporter{st: map[Market][]loaded{MarketKR: {sig, fillKR}, MarketUS: {fillUS}}, asOf: "2026-11-17"}
	var b strings.Builder
	r.signalReturns(&b)
	for _, sym := range []string{"| A | KR | A1 | 2026-11-17 (공시 없이 집행) |", "| A | US | U1 | 2026-11-17 (공시 없이 집행) |", "| B | KR | B1 | 2026-11-17 (공시 없이 집행) |"} {
		if !strings.Contains(b.String(), sym) {
			t.Errorf("signal returns lack %q:\n%s", sym, b.String())
		}
	}
	b.Reset()
	r.divergence(&b)
	for _, row := range []string{"A1(B 신호: upside_below_50 · 공시 없이 집행)", "B1(A 신호: total_below_8 · 공시 없이 집행)"} {
		if !strings.Contains(b.String(), row) {
			t.Errorf("divergence lacks %q:\n%s", row, b.String())
		}
	}
	b.Reset()
	r.filterContribution(&b)
	if !strings.Contains(b.String(), "- debt: 통과 매매 1(종목 1) · B 기여 합") || !strings.Contains(b.String(), "공시 없이 집행") {
		t.Errorf("filter contribution lacks the label:\n%s", b.String())
	}
	if r.err != nil {
		t.Fatal(r.err)
	}
}

// TestReportDisclosureFormatErrorLine 은 시장별 「공시 응답 형식 오류」 건수(문서 · 종목 · 일)를 고정함: 형식 결측(not_json · schema ·
// unmeasured_shape · body_too_large)만 세고 4xx · 013 · 값 결측은 세지 않음. 기록이 있는데 0 이면 0, 기록이 없으면 「기록 없음」.
func TestReportDisclosureFormatErrorLine(t *testing.T) {
	st := func(scores []LaneAScore) loaded {
		return loaded{ref: stageRef{day: "2026-11-16", stage: stageSignals}, in: StageInput{LaneAScores: scores}}
	}
	r := &reporter{st: map[Market][]loaded{
		MarketKR: {st([]LaneAScore{
			{Symbol: "A", Missing: []string{"company_not_json", "fnltt_schema"}},
			{Symbol: "B", Missing: []string{"alot_unmeasured_shape"}},
			{Symbol: "C", Missing: []string{"company_http_status", "dps_report_absent", "item2_input_missing"}},
			{Symbol: "D", Missing: []string{}},
		}), st([]LaneAScore{{Symbol: "A", Missing: []string{"fnltt_body_too_large"}}})},
		MarketUS: {st([]LaneAScore{})},
	}}
	want := "공시 응답 형식 오류(응답 형식 오류 — 문서 건수 · 종목·일 건수): KR 문서 4 · 종목·일 3 · US 문서 0 · 종목·일 0"
	if got := w2bLines(r.formatErrorLine); len(got) != 1 || got[0] != want {
		t.Errorf("line %q, want %q", got, want)
	}
	r.st[MarketUS] = nil
	if got := w2bLines(r.formatErrorLine); len(got) != 1 || !strings.HasSuffix(got[0], "US "+reportNoRecord) {
		t.Errorf("no US record: %q", got)
	}
}

// TestReportUSEarningsAndForm4Lines 는 US 실적 구간 판정 사유 건수(종목 · 일)와 Form 4 기록 대상 · 확인 불가 건수를 고정함.
func TestReportUSEarningsAndForm4Lines(t *testing.T) {
	st := func(scores []LaneAScore, f4 []Form4Result) loaded {
		return loaded{ref: stageRef{day: "2026-12-07", stage: stageSignals}, in: StageInput{LaneAScores: scores, Form4: f4}}
	}
	r := &reporter{st: map[Market][]loaded{MarketUS: {
		st([]LaneAScore{{Symbol: "A", USEarnings: usEarnOutside}, {Symbol: "B", USEarnings: EarnNotHeldWindow}, {Symbol: "C", USEarnings: usEarnFutureUnconfirmed}},
			[]Form4Result{{Symbol: "A", Status: Form4StatusOK}, {Symbol: "B", Status: Form4StatusUnavailable, Reason: "form4_http_status"}, {Symbol: "C", Status: Form4StatusUnavailable, Reason: "cik_absent"}}),
		st([]LaneAScore{{Symbol: "A", USEarnings: usEarnOutside}}, []Form4Result{{Symbol: "A", Status: Form4StatusOK}}),
	}}}
	want := "US 실적 구간 판정(가격 통과 후보, 종목 · 일 건수): earnings_window_estimate 1, future_calendar_unconfirmed 1, outside_window 2"
	if got := w2bLines(r.usEarningsReasonLine); len(got) != 1 || got[0] != want {
		t.Errorf("earnings line %q, want %q", got, want)
	}
	var b strings.Builder
	r.form4(&b)
	if !strings.Contains(b.String(), "- Form 4 기록 대상 = 가격 선판정을 통과한 US 레인 A 후보 · 확인 불가 2건(종목 · 일)\n") {
		t.Errorf("form 4 section:\n%s", b.String())
	}
	r.st[MarketUS] = nil
	if got := w2bLines(r.usEarningsReasonLine); len(got) != 0 {
		t.Errorf("no record but line %q", got)
	}
}

// TestReportDPSBasisAndSampleLimit 는 주당 배당 근거 건수(지급 기준 표시 — D10 56)와 US 배당 증거 목록의 표본 한계 문장(D10 51 — 머리말)을 고정함.
func TestReportDPSBasisAndSampleLimit(t *testing.T) {
	st := func(scores []LaneAScore) loaded {
		return loaded{ref: stageRef{day: "2026-12-07", stage: stageSignals}, in: StageInput{LaneAScores: scores}}
	}
	r := &reporter{st: map[Market][]loaded{
		MarketKR: {st([]LaneAScore{{Symbol: "A", DPSBasis: DPSBasisReported}, {Symbol: "B"}})},
		MarketUS: {st([]LaneAScore{{Symbol: "C", DPSBasis: DPSBasisCashPaid}, {Symbol: "D", DPSBasis: DPSBasisNoDividend3y}, {Symbol: "E", DPSBasis: DPSBasisReported}})},
	}}
	want := "주당 배당 근거(종목 · 일 건수): KR 공시 값 1 · 지급 기준 0 · 3년 무배당 0 · US 공시 값 1 · 지급 기준 1 · 3년 무배당 1"
	if got := w2bLines(r.dpsBasisLine); len(got) != 1 || got[0] != want {
		t.Errorf("line %q, want %q", got, want)
	}
	if !strings.Contains(reportLimitUSDividendSample, "AAPL 1곳 표본") {
		t.Errorf("sample limit %q", reportLimitUSDividendSample)
	}
	var b strings.Builder
	r.head(&b)
	if !strings.Contains(b.String(), "- "+reportLimitUSDividendSample+"\n") || !strings.Contains(b.String(), "- 체결 단계 0회: 공시 없이 집행") {
		t.Errorf("head lacks the W2b lines:\n%s", b.String())
	}
}
