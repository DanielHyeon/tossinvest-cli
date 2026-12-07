package main

// report_w2c_test.go 는 W2c(사람 결정 D10 72)의 리포트 두 줄을 고정함: 공시 원문 없음(메우기 — 종목 · 일 건수)과
// 공시 갱신 못 함(한도 — 종목 · 일 건수와 단계 날짜별 종목 전부). 입력은 손으로 만든 loaded(합성 — 실행 결과가 아님).

import (
	"slices"
	"testing"
)

func TestReportDisclosureGapLines(t *testing.T) {
	st := func(day string, scores []LaneAScore) loaded {
		return loaded{ref: stageRef{day: day, stage: stageSignals}, in: StageInput{LaneAScores: scores}}
	}
	r := &reporter{st: map[Market][]loaded{
		MarketKR: {
			st("2026-11-16", []LaneAScore{
				{Symbol: "A", Missing: []string{disclosureGapDeferred}},
				{Symbol: "B", Missing: []string{disclosureGapDeferred}},
				{Symbol: "C", Missing: []string{"company_backfill_no_original", "fnltt_backfill_no_original"}},
				{Symbol: "D", Missing: []string{"company_schema"}},
			}),
			st("2026-11-17", []LaneAScore{{Symbol: "A", Missing: []string{disclosureGapDeferred}}, {Symbol: "C", Missing: []string{"corpcode_backfill_no_original"}}}),
			{ref: stageRef{day: "2026-11-18", stage: StageFills}},
		},
		MarketUS: {st("2026-12-07", []LaneAScore{{Symbol: "AAPL", Missing: []string{}}})},
	}}
	want := []string{
		"공시 원문 없음(메우기 — 종목·일 건수): KR 2 · US 0",
		"공시 갱신 못 함(한도 — 종목·일 건수와 종목): KR 3(2026-11-16: A B; 2026-11-17: A) · US 0",
	}
	if got := w2bLines(r.disclosureGapLines); !slices.Equal(got, want) {
		t.Errorf("lines %q, want %q", got, want)
	}
	r.st[MarketUS] = nil
	want = []string{
		"공시 원문 없음(메우기 — 종목·일 건수): KR 2 · US " + reportNoRecord,
		"공시 갱신 못 함(한도 — 종목·일 건수와 종목): KR 3(2026-11-16: A B; 2026-11-17: A) · US " + reportNoRecord,
	}
	if got := w2bLines(r.disclosureGapLines); !slices.Equal(got, want) {
		t.Errorf("no US record: %q, want %q", got, want)
	}
}
