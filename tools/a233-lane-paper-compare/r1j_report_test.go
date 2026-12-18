package main

// r1j_report_test.go 는 r1j 리포트 줄의 글자 시험임(design D10 137 (자) · D10 138 (나)): 새 판정 불가 사유 셋의 일수 줄 · 구멍 줄(k · 날짜 · 최근 20봉 구간 안 수 ·
// 이유 문장 · 등급별 날 수 · 창 확인 완료 여부) · 「보유 초과 · 매도 안 함」 줄 — 리포트만 읽고 「구멍이 있는데 왜 사는지 · 왜 덜 사는지 · 왜 안 사는지」 가 읽히게.
// 원장은 손으로 만든 합성 상태(writeSynth), 날짜 · 금액은 지어낸 값.

import (
	"strings"
	"testing"
)

func TestR1jReportLines(t *testing.T) {
	days := []string{"2027-01-04", "2027-01-05", "2027-01-06", "2027-01-07", "2027-01-08"}
	asc := daysEnding(t, "2027-01-08", 210) // 평일 오름차순 — 창(마지막 200봉)의 가장 오래된 봉 = asc[10]
	w0, x := asc[10], asc[5]
	k3 := &RegimeResult{Regime: RegimeNeutral, IndexGapCount: 3, IndexRecentGapCount: 1, IndexBarMissing: "2026-11-02 2026-12-28 2027-01-07"}
	seq := []*RegimeResult{
		{Regime: RegimeOffense},
		{Regime: RegimeOffense, IndexGapCount: 2, IndexRecentGapCount: 1, IndexBarMissing: "2026-11-02 2026-12-28"},
		k3,
		{Regime: RegimeDefense, Code: "index_gaps_over_limit", Reason: "index_gaps_over_limit", IndexGapCount: 10, IndexBarMissing: "2026-11-02"},
		k3,
	}
	root := t.TempDir()
	for i, d := range days {
		writeSynth(t, root, MarketKR, d, StageFills, synthStage{})
		s := synthStage{regime: seq[i]}
		if i == 2 {
			s.events = []Event{{Account: AccountB, Market: MarketKR, Kind: "gap_cap_excess_held", Reason: RegimeNeutral, Detail: "k=3 cap=0.70 gap_cap=0.50 exposure=1200000 equity=2000000"}}
		}
		if i == 4 {
			s.in.Day.IndexDaily = dailyFor(t, MarketKR, asc, risingIndex(len(asc)))
			s.in.Day.CalendarCheckedFrom = x
		}
		writeSynth(t, root, MarketKR, d, stageSignals, s)
	}
	head, _ := w3cbReport(t, root, days[4])
	for _, want := range []string{
		"- 창 확인 · 지수 봉 구멍 수로 국면 판정 불가(매수 금지 — 신호 단계 일수): KR index_window_unverified 0일 · index_gaps_over_limit 1일(2027-01-07) · index_recent_gaps_over_limit 0일 · US 이 기간 기록 없음\n",
		"- 지수 봉 구멍(200봉 창 — 영업일인데 봉이 없는 날, 누가 찾았든 같은 규칙): KR 지금 k=3(2026-11-02, 2026-12-28, 2027-01-07 · 그중 최근 20봉 구간 안 1) — " +
			"매수 상한 한 칸 아래(0.70 → 0.50) — 정정 매도 없음 · 기간 안 정상 계산 2일 · 매수 상한 한 칸 아래 2일 · 새 매수 0 1일 · " +
			"창 확인 완료(확인한 가장 이른 날 " + x + " ≤ 창의 가장 오래된 봉 " + w0 + ") · US 이 기간 기록 없음\n",
		"- 보유 초과 · 매도 안 함(gap_cap_excess_held — 지수 봉 구멍 k 3 ~ 9 로 매수 상한만 한 칸 내려간 날 노출이 그 상한을 넘음, 주문 없음 · 계좌 · 시장 · 날 수)\n" +
			"  - A KR 0일\n  - A US 이 기간 기록 없음\n  - B KR 1일 — 2027-01-06 보유 초과 · 매도 안 함 · 사유: 자료 구멍 k=3\n  - B US 이 기간 기록 없음\n" +
			"  - B-noavg KR 0일\n  - B-noavg US 이 기간 기록 없음\n",
		"- 지수 봉 결손으로 국면 판정 불가(매수 금지 — 신호 단계 일수): KR index_bar_missing 0일 · index_bar_malformed 0일 · US 이 기간 기록 없음",
	} {
		if !strings.Contains(head, want) {
			t.Errorf("head lacks\n%q\nhead:\n%s", want, head)
		}
	}
	// 이유 문장 셋(0 ~ 2 · 3 ~ 9 · 10 이상)과 등급 경계 — 글자 그대로.
	for _, c := range []struct {
		k            int
		regime, want string
	}{
		{0, RegimeOffense, "구멍 0 — 정상 계산(200봉 가운데 0봉이 밀림)"},
		{2, RegimeOffense, "구멍 2 — 정상 계산(200봉 가운데 2봉이 밀림)"},
		{3, RegimeOffense, "매수 상한 한 칸 아래(0.90 → 0.70) — 정정 매도 없음"},
		{9, RegimeDefense, "매수 상한 한 칸 아래(0.50 → 0.50) — 정정 매도 없음"},
		{10, RegimeDefense, "새 매수 0"},
	} {
		if _, got := gapGrade(c.k, c.regime); got != c.want {
			t.Errorf("gapGrade(%d, %s) = %q, want %q", c.k, c.regime, got, c.want)
		}
	}
	// 창 확인 미완료 · 기록 없음 문구.
	r := &reporter{}
	l := loaded{in: StageInput{Day: DayInput{IndexDaily: dailyFor(t, MarketKR, asc, risingIndex(len(asc))), CalendarCheckedFrom: asc[11]}}}
	if got, want := r.windowState(MarketKR, l), "창 확인 미완료(확인한 가장 이른 날 "+asc[11]+" > 창의 가장 오래된 봉 "+w0+")"; got != want {
		t.Errorf("windowState = %q, want %q", got, want)
	}
	if got := r.windowState(MarketKR, loaded{}); got != "창 확인 기록 없음" {
		t.Errorf("windowState(no X) = %q", got)
	}
}
