package main

// r1i_defect_overlap_test.go 는 r1i 셋째 지시 6번(Manager 가 정한 작은 수리)의 시험임: 리포트 「지수 봉 결손으로 국면 판정 불가」 줄이
// 구멍(index_bar_missing_dates)과 결함 봉(index_bar_malformed_dates)이 같은 날 함께 난 날을 두 쪽에 다 세고, 그런 날이 있으면
// 「(겹친 날 N일은 두 쪽에 다 셈)」 을 붙임(0 이면 안 붙임 — 겹침 없는 줄은 바이트 그대로). 국면 판정 · 원장은 건드리지 않음.

import (
	"strings"
	"testing"
)

// TestR1iIndexDefectOverlapCountsBothSides 는 겹친 날이 두 쪽 일수를 다 올리고 꼬리 문구가 붙음(1일 · 2일), 겹침 없는 날짜 칸 있는 줄은
// 꼬리 없이 그대로임을 글자로 고정함(시장별 — US 는 기록 없음).
func TestR1iIndexDefectOverlapCountsBothSides(t *testing.T) {
	days := []string{"2027-01-04", "2027-01-05", "2027-01-06", "2027-01-07", "2027-01-08"}
	// 가드가 쓰는 모양 그대로: 둘 다 찾으면 코드는 malformed, 근거 칸은 둘 다(regime.go RegimeAt 의 지수 봉 가드 — r1j 부터 index_bar_missing 의 근거는
	// 마지막 봉 바로 앞 영업일 구멍 칸 index_bar_missing_last, index_bar_missing_dates 는 창 안 구멍 전부).
	both := &RegimeResult{Regime: RegimeDefense, Code: ReasonIndexBarMalformed, IndexBarMalformed: "2026-10-01", IndexBarMissing: "2026-10-02 2026-10-05", IndexBarMissingLast: "2026-10-05", IndexGapCount: 2}
	miss := &RegimeResult{Regime: RegimeDefense, Code: ReasonIndexBarMissing, IndexBarMissing: "2026-10-02", IndexBarMissingLast: "2026-10-02", IndexGapCount: 1}
	bad := &RegimeResult{Regime: RegimeDefense, Code: ReasonIndexBarMalformed, IndexBarMalformed: "2026-10-01"}
	judged := &RegimeResult{Regime: RegimeOffense}
	const pre = "- 지수 봉 결손으로 국면 판정 불가(매수 금지 — 신호 단계 일수): "
	const tail = " · US 이 기간 기록 없음 (휴장일은 거래일 목록에 없어 세지 않음 — 휴장과 다른 코드)\n"
	for _, c := range []struct {
		name, line string
		seq        []*RegimeResult
	}{
		{"one overlap", "KR index_bar_missing 2일(2027-01-04, 2027-01-06) · index_bar_malformed 1일(2027-01-04) (겹친 날 1일은 두 쪽에 다 셈)",
			[]*RegimeResult{both, judged, miss, judged, judged}},
		{"two overlaps", "KR index_bar_missing 2일(2027-01-05, 2027-01-07) · index_bar_malformed 3일(2027-01-05, 2027-01-07, 2027-01-08) (겹친 날 2일은 두 쪽에 다 셈)",
			[]*RegimeResult{judged, both, judged, both, bad}},
		{"no overlap with date fields", "KR index_bar_missing 1일(2027-01-06) · index_bar_malformed 1일(2027-01-05)",
			[]*RegimeResult{judged, bad, miss, judged, judged}},
	} {
		root := t.TempDir()
		for i, d := range days {
			writeSynth(t, root, MarketKR, d, StageFills, synthStage{})
			writeSynth(t, root, MarketKR, d, stageSignals, synthStage{regime: c.seq[i]})
		}
		head, _ := w3cbReport(t, root, days[len(days)-1])
		if !strings.Contains(head, pre+c.line+tail) {
			t.Errorf("%s: head\n%s\nwant line %q", c.name, head, pre+c.line+tail)
		}
		if strings.Count(head, "겹친 날") > 1 {
			t.Errorf("%s: 꼬리가 두 번 이상", c.name)
		}
	}
}
