package main

import (
	"strings"
	"testing"
)

// a232Rows 는 짝 셋(J2 둘 · J1 하나) · 짝 없는 행 · 중복 묶음 · 잘못된 행을 담은 비교 원장 픽스처임.
// revs 는 짝 X(J2) · Y(J2) · W(J1) 의 current 행 state_rev, other 는 짝이 아닌 current 행의 state_rev 임.
func a232Rows(revX, revY, revW, other string) ledgerContents {
	base := judgmentRow{Cohort: "c", SourceStateDigest: "sha256:" + strings.Repeat("a", 64), StateDigest: "sha256:" + strings.Repeat("b", 64), Market: "KR", At: "2026-10-01T00:00:00Z", QuestionID: screenRedFlagQuestion, QuestionRev: "v", QuestionDigest: "d", ModelRequested: "m", ModelAnswered: "m", HorizonMinutes: 60, BasePrice: 1}
	row := func(id, symbol, profile, rev string, p float64) judgmentRow {
		r := base
		r.ID, r.Symbol, r.InputProfile, r.StateRev, r.P = id, symbol, profile, rev, p
		if profile == "initial" {
			r.StateRev = initialProfile
		}
		return r
	}
	w1, w2 := row("w1", "W", "current", revW, .9), row("w2", "W", "initial", "", .1)
	w1.QuestionID, w2.QuestionID = "j1_up_within_horizon", "j1_up_within_horizon"
	bad := row("bad", "B", "current", other, .5)
	bad.Cohort = ""
	ret := .1
	return ledgerContents{
		Judgments: []judgmentRow{
			row("x1", "X", "current", revX, .59), row("x2", "X", "initial", "", .61),
			row("y1", "Y", "current", revY, .30), row("y2", "Y", "initial", "", .20),
			w1, w2,
			row("z1", "Z", "current", other, .5),
			row("v1", "V", "current", other, .5), row("v2", "V", "current", other, .5), row("v3", "V", "initial", "", .5),
			bad,
		},
		Labels: map[string]labelRow{"x1": {RealizedReturn: &ret}, "x2": {}},
	}
}

// a232Head 는 편집 전 renderProfileComparison 의 출력 중 짝 집계 밖 줄들임(픽스처 a232Rows 기준).
const a232Head = "Invalid judgment rows: 1; invalid failure sources: 0.\n" +
	"Observations with both requests failed: 0; one failed: 0.\n" +
	"current: judgments 7; realized 1; label gaps 0; pending 6; failed requests 0.\n" +
	"initial: judgments 4; realized 0; label gaps 1; pending 3; failed requests 0.\n"

// a232SingleRev 는 편집 전(base d540d652b) renderProfileComparison 이 a232Rows 에 낸 출력 그대로임 — 판본이 하나면 바이트 불변(design D2).
const a232SingleRev = "# Input profile comparison\n\nPaired question rows: 3; unpaired: 1; duplicate groups: 1.\n" + a232Head +
	"J2 mean initial-current: -0.040000; threshold 0.6 crossings: 1 / 2.\n"

// TestA232SingleStateRevOutputIsUnchanged 는 짝의 current 판본이 하나(또는 옛 행처럼 빈 값 하나)면 출력이 편집 전과 같음을 봄.
// 짝이 아닌 행(짝 없음 · 중복 · 잘못된 행)의 판본은 짝 집계에 안 들어가므로 판본 수에도 안 셈.
func TestA232SingleStateRevOutputIsUnchanged(t *testing.T) {
	for _, revs := range [][4]string{{"a128-s3", "a128-s3", "a128-s3", "a128-s3"}, {"", "", "", ""}, {"a128-s3", "a128-s3", "a128-s3", "a128-s5"}} {
		if got := renderProfileComparison(a232Rows(revs[0], revs[1], revs[2], revs[3])); got != a232SingleRev {
			t.Fatalf("revs %q: single-revision output changed:\n%s\nwant:\n%s", revs, got, a232SingleRev)
		}
	}
}

// TestA232ProfileComparisonSplitsByStateRev 는 짝의 current 판본이 둘 이상이면 판본마다 이름 단 블록을 판본 이름 순으로 내고
// 판본을 합친 짝 수 · J2 줄을 내지 않음을 봄(design D1 · D2). 빈 판본(옛 행)도 따로 묶임.
func TestA232ProfileComparisonSplitsByStateRev(t *testing.T) {
	head := "# Input profile comparison\n\nPaired question rows: split by current state_rev below (no total); unpaired: 1; duplicate groups: 1.\n" + a232Head
	cases := []struct {
		revs [4]string
		want string
	}{
		{[4]string{"a128-s5", "a128-s3", "a128-s3", "a128-s3"}, head +
			"\n## current state_rev \"a128-s3\"\n\nPaired question rows: 2.\nJ2 mean initial-current: -0.100000; threshold 0.6 crossings: 0 / 1.\n" +
			"\n## current state_rev \"a128-s5\"\n\nPaired question rows: 1.\nJ2 mean initial-current: 0.020000; threshold 0.6 crossings: 1 / 1.\n"},
		{[4]string{"a128-s3", "a128-s3", "", "a128-s3"}, head +
			"\n## current state_rev \"\"\n\nPaired question rows: 1.\nJ2 difference: unavailable (no paired J2 rows).\n" +
			"\n## current state_rev \"a128-s3\"\n\nPaired question rows: 2.\nJ2 mean initial-current: -0.040000; threshold 0.6 crossings: 1 / 2.\n"},
	}
	for _, tc := range cases {
		got := renderProfileComparison(a232Rows(tc.revs[0], tc.revs[1], tc.revs[2], tc.revs[3]))
		if got != tc.want {
			t.Fatalf("revs %q: split output wrong:\n%s\nwant:\n%s", tc.revs, got, tc.want)
		}
		if strings.Contains(got, "Paired question rows: 3") {
			t.Fatalf("revs %q: pooled total reported:\n%s", tc.revs, got)
		}
	}
}
