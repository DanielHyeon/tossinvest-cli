package main

// edgar_concepts_mixed_test.go 는 사람 결정 1 · 3(2026-12-23, design D10 165)의 값 시험임: 채점이 함께 읽는 보고서들의 개념이 섞이면 결측,
// 전년 같은 분기와 단독 분기 길이가 7일 넘게 다르면 항목 2 결측. 합성 companyfacts → 해석 → 조립 → 채점 기록 → 리포트 줄을 한 길로 봄.
// 이 파일은 변경 전에도 있던 선언만 씀(사유 · 문구는 글자로 적음) — 변경 전 코드에 돌리면 값이 달라 실패함(RED 기록 analysis/tdd/5.2-edgar-concepts-fix-b-red.txt).
// 실제 종목의 캐시는 읽지 않음 — CMI · PEP · ELV · CIEN 은 「모양」 만 본뜸(실제 종목은 cache_rescore_test.go 가 맡음).

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// ebShape 은 회계연도 2025(1분기 ~ 연간)와 2026(1분기 ~ last) 정기보고서의 합성 모양임. concept · days 가 nil 이거나 ""(0)을 돌려주면 1순위 개념 · 91일 × 분기 수.
type ebShape struct {
	last    int
	concept func(fy, q int, field string) string
	days    func(fy, q int, field string) int // 누적 일수
	op      map[string]int                    // "연도 분기" → 누적 영업이익(없으면 기본값)
	vals    map[string]any                    // "연도 분기 개념" → 값(없으면 기본값)
	derived bool                              // 모든 보고서가 부채총계 대신 부채와 자본 합계만 적음(부채총계는 유도)
}

var ebPrimary = map[string]string{"revenue": ecRevenue, "operating_income": "OperatingIncomeLoss", "net_income_owners": ecIncome}

// ebFacts 는 모양대로 사실을 만듦. 기본값으로는 항목 2 · 3 · 4 · 6 이 다 채점됨(올해 매출 · 영업이익이 전년보다 큼).
func ebFacts(s ebShape) []ecFact {
	ends := [4]string{"03-31", "06-30", "09-30", "12-31"}
	perQuarter := map[string]int{"revenue": 100, "operating_income": 10, "net_income_owners": 5}
	var out []ecFact
	for _, fy := range []int{2025, 2026} {
		for q := 1; q <= 4 && (fy == 2025 || q <= s.last); q++ {
			end, _ := time.Parse(time.DateOnly, fmt.Sprintf("%d-%s", fy, ends[q-1]))
			accn, filed := fmt.Sprintf("0000000001-%d-00000%d", fy-2000, q), end.AddDate(0, 0, 30).Format(time.DateOnly)
			fp, form := fmt.Sprintf("Q%d", q), "10-Q"
			if q == 4 {
				fp, form = "FY", "10-K"
			}
			add := func(concept, unit, start string, val any) {
				if v, ok := s.vals[fmt.Sprintf("%d %d %s", fy, q, concept)]; ok {
					val = v
				}
				out = append(out, ecFact{concept, unit, edgarFact(start, end.Format(time.DateOnly), val, accn, fy, fp, form, filed)})
			}
			for field, per := range perQuarter {
				concept, days, val := ebPrimary[field], 91*q, (per+(fy-2025))*q
				if s.concept != nil {
					if c := s.concept(fy, q, field); c != "" {
						concept = c
					}
				}
				if s.days != nil {
					if d := s.days(fy, q, field); d != 0 {
						days = d
					}
				}
				if v, ok := s.op[fmt.Sprintf("%d %d", fy, q)]; ok && field == "operating_income" {
					val = v
				}
				add(concept, "USD", end.AddDate(0, 0, -days).Format(time.DateOnly), val)
			}
			add("StockholdersEquity", "USD", "", 400)
			if s.derived {
				add(ecLSE, "USD", "", 1000)
			} else {
				add("Liabilities", "USD", "", 600)
			}
			if q == 4 {
				add(edgarDPSConcept, "USD/shares", end.AddDate(0, 0, -364).Format(time.DateOnly), json.Number("1.06"))
			}
		}
	}
	return out
}

// ebScore 는 모양을 조립 · 채점한 기록임. 최신 보고서가 모양의 마지막 보고서인지 늘 단언함 — 사업보고서(last 4)는 2027-01-30 접수라 조립 시험의 날짜
// (2026-12-07)로는 조용히 3분기 채점이 됨. 그래서 last 4 는 판정일을 2027-03-01 로 두고 종목 채점 함수(laneAScoreUS)를 바로 부름.
func ebScore(t *testing.T, s ebShape) LaneAScore {
	t.Helper()
	body := ecBody(t, ebFacts(s)...)
	var a LaneAScore
	if s.last < 4 {
		a = ecAssemble(t, body, 0)
	} else {
		var err error
		ds := testDiscSession(t, MarketUS, t.TempDir(), 10, ecDocs(t, ecFactsURL, body, 0), discTestAt)
		if a, _, _, err = laneAScoreUS(context.Background(), ds, map[string]int{"AAPL": aaplCIK}, "AAPL", "2027-03-01", "100"); err != nil {
			t.Fatal(err)
		}
	}
	if want := "2026 " + valKindOf(s.last); a.Latest != want {
		t.Fatalf("latest report %q, want %q", a.Latest, want)
	}
	if a.Score == nil {
		t.Fatalf("no score: missing %v", a.Missing)
	}
	return a
}

// ebCheck 는 채점 항목 하나의 결과를 견줌: reason "" 이면 채점됨(점수 있음), 아니면 그 사유의 결측(점수 없음 · 근거 values 그대로 · 소계 결측 · 기록 결측 목록에 이름).
func ebCheck(t *testing.T, name string, a LaneAScore, item int, reason string, values map[string]string) {
	t.Helper()
	it := a.Score.Items[item-1]
	if reason == "" {
		if it.Status != ScoreStatusScored || it.Points == nil {
			t.Errorf("%s: item %d %+v, want scored", name, item, it)
		}
		return
	}
	if it.Status != ScoreStatusMissing || it.Points != nil || it.Reason != reason || !reflect.DeepEqual(it.Values, values) {
		t.Errorf("%s: item %d %+v\nwant missing %s %v", name, item, it, reason, values)
	}
	if a.Score.Subtotal != nil || !slices.Contains(a.Missing, fmt.Sprintf("item%d_%s", item, reason)) {
		t.Errorf("%s: subtotal %v missing %v, want no subtotal and item%d_%s", name, a.Score.Subtotal, a.Missing, item, reason)
	}
}

// ebCMI 는 CMI 모양임: 전년 매출은 2순위 Revenues, 올해 매출은 1순위. 순이익은 전부 2순위.
func ebCMI(fy, _ int, field string) string {
	switch {
	case field == "revenue" && fy == 2025:
		return "Revenues"
	case field == "net_income_owners":
		return ecIncome2
	}
	return ""
}

// 결정 1: 채점 항목마다 그 항목이 실제로 읽은 값들의 개념이 하나로 같을 때만 채점함. 2순위로 「같은」 것은 섞임이 아님(PEP · ELV · CIEN 이 다시 결측이 되면 안 됨).
// 읽는 집합은 최신이 2026 3분기일 때 항목 2 = 두 해의 반기 · 3분기, 항목 3 = 2025 3분기 · 연간 + 2026 1분기 · 반기 · 3분기.
func TestScoreConceptMixedShapes(t *testing.T) {
	revenueAt := func(fy, q int) func(int, int, string) string { // 매출 하나의 보고서만 2순위
		return func(y, k int, field string) string {
			if field == "revenue" && y == fy && k == q {
				return "Revenues"
			}
			return ""
		}
	}
	all := func(field, concept string) func(int, int, string) string {
		return func(_, _ int, f string) string {
			if f == field {
				return concept
			}
			return ""
		}
	}
	const first, second = ecRevenue, "Revenues"
	for _, tc := range []struct {
		name         string
		last         int // 0 = 3분기
		concept      func(int, int, string) string
		item2, item3 map[string]string // nil = 채점됨
	}{
		{"every report on the first concept", 0, nil, nil, nil},
		{"PEP · ELV shape: revenue on Revenues in every report", 0, all("revenue", second), nil, nil},
		{"CIEN shape: the same, the latest is the annual report", 4, all("revenue", second), nil, nil},
		{"net income on the second concept in every report", 0, all("net_income_owners", ecIncome2), nil, nil},
		{"CMI shape", 0, ebCMI,
			map[string]string{"2025 H1 revenue": second, "2025 Q3 revenue": second, "2026 H1 revenue": first, "2026 Q3 revenue": first},
			map[string]string{"2025 Q3 revenue": second, "2025 FY revenue": second, "2026 Q1 revenue": first, "2026 H1 revenue": first, "2026 Q3 revenue": first}},
		{"CMI shape, the latest is the annual report", 4, ebCMI, // 항목 3 은 올해 네 보고서만 읽어(TTM = 연간) 섞이지 않음
			map[string]string{"2025 Q3 revenue": second, "2025 FY revenue": second, "2026 Q3 revenue": first, "2026 FY revenue": first}, nil},
		{"only net income changes concept → item 2 stays", 0, func(fy, _ int, field string) string {
			if field == "net_income_owners" && fy == 2025 {
				return ecIncome2
			}
			return ""
		}, nil, map[string]string{"2025 Q3 net_income_owners": ecIncome2, "2025 FY net_income_owners": ecIncome2,
			"2026 Q1 net_income_owners": ecIncome, "2026 H1 net_income_owners": ecIncome, "2026 Q3 net_income_owners": ecIncome}},
		{"mixed in a report only item 3 reads → item 2 stays", 0, revenueAt(2026, 1), nil,
			map[string]string{"2025 Q3 revenue": first, "2025 FY revenue": first, "2026 Q1 revenue": second, "2026 H1 revenue": first, "2026 Q3 revenue": first}},
		{"mixed in a report only item 2 reads → item 3 stays", 0, revenueAt(2025, 2),
			map[string]string{"2025 H1 revenue": second, "2025 Q3 revenue": first, "2026 H1 revenue": first, "2026 Q3 revenue": first}, nil},
		{"mixed in a report no item reads", 0, revenueAt(2025, 1), nil, nil},
	} {
		a := ebScore(t, ebShape{last: cmp.Or(tc.last, 3), concept: tc.concept})
		for item, want := range map[int]map[string]string{2: tc.item2, 3: tc.item3} {
			reason := ""
			if want != nil {
				reason = "concept_mixed"
			}
			ebCheck(t, tc.name, a, item, reason, want)
		}
		ebCheck(t, tc.name, a, 4, "", nil)
		ebCheck(t, tc.name, a, 6, "", nil)
		if tc.item2 == nil && tc.item3 == nil && len(a.Missing) != 0 {
			t.Errorf("%s: missing %v, want none", tc.name, a.Missing)
		}
	}
}

// ebDays 는 보고서 「연도 분기」 → 누적 일수임(field 가 "" 이면 모든 흐름 항목).
func ebDays(field string, days map[string]int) func(int, int, string) int {
	return func(fy, q int, f string) int {
		if field != "" && f != field {
			return 0
		}
		return days[fmt.Sprintf("%d %d", fy, q)]
	}
}

// ebGap 은 기간 차이 결측의 근거 values 임(올해 · 전년 단독 분기 일수와 차이 — 매출, 영업이익 순).
func ebGap(rev, revPrior, op, opPrior int) map[string]string {
	d := func(a, b int) string { return fmt.Sprint(max(a-b, b-a)) }
	return map[string]string{
		"revenue_q_days": fmt.Sprint(rev), "revenue_q_prior_year_days": fmt.Sprint(revPrior), "revenue_q_days_diff": d(rev, revPrior),
		"operating_income_q_days": fmt.Sprint(op), "operating_income_q_prior_year_days": fmt.Sprint(opPrior), "operating_income_q_days_diff": d(op, opPrior),
	}
}

// 결정 3: 항목 2 가 견주는 두 단독 분기의 일수 차이가 7일을 넘으면 결측. 누적이 아니라 단독 분기로 잼 — 53주 연도의 한 주가 앞 분기에 들면
// 뒤 분기의 누적 일수만 밀리고 단독 분기는 같음. 항목 3(TTM)은 이 검사를 받지 않음.
func TestScorePeriodLengthMismatch(t *testing.T) {
	for _, tc := range []struct {
		name string
		last int
		days func(int, int, string) int
		want map[string]string // nil = 채점됨
	}{
		{"63 days last year · 119 this year", 1, ebDays("", map[string]int{"2025 1": 63, "2026 1": 119}), ebGap(119, 63, 119, 63)},
		{"119 days last year · 63 this year", 1, ebDays("", map[string]int{"2025 1": 119, "2026 1": 63}), ebGap(63, 119, 63, 119)},
		{"difference 7 (98 vs 91)", 1, ebDays("", map[string]int{"2026 1": 98}), nil},
		{"difference 7 the other way (91 vs 98)", 1, ebDays("", map[string]int{"2025 1": 98}), nil},
		{"difference 8 (99 vs 91)", 1, ebDays("", map[string]int{"2026 1": 99}), ebGap(99, 91, 99, 91)},
		{"both years 83 days (12-week quarter)", 1, ebDays("", map[string]int{"2025 1": 83, "2026 1": 83}), nil},
		{"year-to-date differs by 8, the quarter alone does not", 2, ebDays("", map[string]int{"2026 1": 99, "2026 2": 190}), nil},
		{"year-to-date is equal, the quarter alone differs by 8", 2, ebDays("", map[string]int{"2025 1": 87, "2026 1": 95}), ebGap(87, 95, 87, 95)},
		// 최신이 3분기 · 사업보고서 — 직전 누적(반기 · 3분기)을 뺀 단독 분기로 잼.
		{"Q3: a 14-week Q2 moves every later year-to-date, the quarter alone does not", 3, ebDays("", map[string]int{"2026 2": 190, "2026 3": 281}), nil},
		{"Q3: year-to-date is equal, the quarter alone differs by 7", 3, ebDays("", map[string]int{"2026 2": 175}), nil},
		{"Q3: year-to-date is equal, the quarter alone differs by 8", 3, ebDays("", map[string]int{"2026 2": 174}), ebGap(99, 91, 99, 91)},
		{"FY: 53rd week in Q4, difference 7", 4, ebDays("", map[string]int{"2026 4": 371}), nil},
		{"FY: Q4 difference 8", 4, ebDays("", map[string]int{"2026 4": 372}), ebGap(99, 91, 99, 91)},
		{"FY: year-to-date is equal, Q4 differs by 8", 4, ebDays("", map[string]int{"2026 3": 265}), ebGap(99, 91, 99, 91)},
		{"FY: 53rd week in Q1 moves every later year-to-date, Q4 does not", 4, ebDays("", map[string]int{"2026 1": 99, "2026 2": 190, "2026 3": 281, "2026 4": 372}), nil},
		{"FY: PEP shape, 370 days this year against 363", 4, ebDays("", map[string]int{"2025 1": 83, "2025 2": 167, "2025 3": 251, "2025 4": 363,
			"2026 1": 83, "2026 2": 167, "2026 3": 251, "2026 4": 370}), nil},
		{"revenue only", 1, ebDays("revenue", map[string]int{"2026 1": 99}), ebGap(99, 91, 91, 91)},
		{"operating income only", 1, ebDays("operating_income", map[string]int{"2026 1": 99}), ebGap(91, 91, 99, 91)},
		{"net income only → item 2 does not read it", 1, ebDays("net_income_owners", map[string]int{"2026 1": 99}), nil},
	} {
		a := ebScore(t, ebShape{last: tc.last, days: tc.days})
		reason := ""
		if tc.want != nil {
			reason = "period_length_mismatch"
		}
		ebCheck(t, tc.name, a, 2, reason, tc.want)
		ebCheck(t, tc.name, a, 3, "", nil)
	}
}

// 사유는 하나만: 섞임과 기간 차이가 같이 있으면 섞임이 먼저이고 기간 근거는 적지 않음.
func TestScoreConceptMixedBeforePeriodLength(t *testing.T) {
	a := ebScore(t, ebShape{last: 1, concept: ebCMI, days: ebDays("", map[string]int{"2025 1": 63, "2026 1": 119})})
	ebCheck(t, "mixed and mismatched", a, 2, "concept_mixed", map[string]string{"2025 Q1 revenue": "Revenues", "2026 Q1 revenue": ecRevenue})
}

// 조립 → 리포트: 결측 두 가지의 종목 · 일 건수와 근거(섞인 채점 항목, 올해 대 전년 일수)가 「US 채점 입력 근거」 줄에 실림.
func TestReportConceptMixedAndPeriodCounts(t *testing.T) {
	named := func(sym string, a LaneAScore) LaneAScore { a.Symbol = sym; return a }
	mixed := ebScore(t, ebShape{last: 3, concept: ebCMI})
	gap := ebScore(t, ebShape{last: 1, days: ebDays("revenue", map[string]int{"2025 1": 63, "2026 1": 119})})
	st := func(day string, scores ...LaneAScore) loaded {
		return loaded{ref: stageRef{day: day, stage: stageSignals}, in: StageInput{LaneAScores: scores}}
	}
	r := &reporter{st: map[Market][]loaded{MarketUS: {
		st("2026-12-22", named("CMX", mixed), named("GAP", gap), named("OK", ebScore(t, ebShape{last: 3}))), st("2026-12-23", named("CMX", mixed)),
	}}}
	want := " · 개념 섞임 결측 2(CMX: 항목2 · 항목3) · 전년 기간 차이 결측 1(GAP: 매출 119일 대 63일 · 영업이익 91일 대 91일)"
	if got := w2bLines(r.usInputNotesLines); len(got) != 2 || !strings.HasSuffix(got[0], want) {
		t.Errorf("lines %q\nwant suffix %q", got, want)
	}
}

// 근거 기록은 채점이 실제로 읽은 (보고서, 항목)만 적음(D10 166). 모든 보고서의 흐름 값을 옛 ± 7일 밖(91일 × 분기 수 − 8)으로, 부채총계를 전부 유도로 두면
// 적을 수 있는 자리마다 적을 것이 있음 — 그래서 기록된 자리가 곧 읽은 자리임. 기대 목록은 읽기 규칙(전년 동기 · 누적 차감 · TTM)을 손으로 푼 것임.
func TestInputNotesOnlyWhatScoringRead(t *testing.T) {
	const two, all = "revenue operating_income", "revenue operating_income net_income_owners"
	short := func(_, q int, _ string) int { return 91*q - 8 }
	at := func(fy, q int, concept string) func(int, int, string) string { // 매출 하나의 보고서만 다른 개념
		return func(y, k int, field string) string {
			if y == fy && k == q && field == "revenue" {
				return concept
			}
			return ""
		}
	}
	const unknown = "UnknownRevenueForTest"
	q3 := [][2]string{{"2025 H1", two}, {"2025 Q3", all}, {"2025 FY", all}, {"2026 Q1", all}, {"2026 H1", all}, {"2026 Q3", all + " total_liabilities"}}
	for _, tc := range []struct {
		name    string
		s       ebShape        // days 가 nil 이면 short
		reasons map[int]string // 채점 항목 → 결측 사유(없으면 채점됨)
		want    [][2]string    // 보고서 → 읽은 항목
	}{
		{"latest Q1", ebShape{last: 1}, nil, [][2]string{{"2025 Q1", all}, {"2025 H1", all}, {"2025 Q3", all}, {"2025 FY", all}, {"2026 Q1", all + " total_liabilities"}}},
		{"latest H1", ebShape{last: 2}, nil, [][2]string{{"2025 Q1", two}, {"2025 H1", all}, {"2025 Q3", all}, {"2025 FY", all}, {"2026 Q1", all}, {"2026 H1", all + " total_liabilities"}}},
		{"latest Q3 (PEP shape)", ebShape{last: 3}, nil, q3},
		{"latest FY (CIEN shape)", ebShape{last: 4}, nil, [][2]string{{"2025 Q3", two}, {"2025 FY", two}, {"2026 Q1", all}, {"2026 H1", all}, {"2026 Q3", all}, {"2026 FY", all + " total_liabilities"}}},
		// 항목이 결측으로 끝나도 그 항목이 읽은 값은 적음. 최신 3분기에서 항목 2 만 읽는 자리는 2025 반기, 항목 3 만 읽는 자리는 2025 연간 · 2026 1분기 · 순이익임.
		{"item 2 is missing an input", ebShape{last: 3, concept: at(2025, 2, unknown)}, map[int]string{2: ScoreReasonInputMissing},
			slices.Concat([][2]string{{"2025 H1", "operating_income"}}, q3[1:])},
		{"item 3 is missing an input", ebShape{last: 3, concept: at(2025, 4, unknown)}, map[int]string{3: ScoreReasonInputMissing},
			slices.Concat(q3[:2], [][2]string{{"2025 FY", "operating_income net_income_owners"}}, q3[3:])},
		{"items 2 and 3 are mixed (CMI shape)", ebShape{last: 3, concept: ebCMI}, map[int]string{2: ScoreReasonConceptMixed, 3: ScoreReasonConceptMixed}, q3},
		{"item 3 is mixed", ebShape{last: 3, concept: at(2026, 1, "Revenues")}, map[int]string{3: ScoreReasonConceptMixed}, q3},
		{"item 2 quarters differ by 8 days", ebShape{last: 3, days: func(fy, q int, field string) int {
			if fy == 2026 && q == 2 {
				return 166 // 3분기 단독 99일 대 전년 91일
			}
			return short(fy, q, field)
		}}, map[int]string{2: ScoreReasonPeriodLength}, q3},
		// TTM 매출 = −200 + (400 − 300) = −100
		{"item 3 revenue is not positive", ebShape{last: 3, vals: map[string]any{"2026 3 " + ecRevenue: -200}}, map[int]string{3: ScoreReasonRevenueNonPos}, q3},
		{"item 4 derived liabilities are negative", ebShape{last: 3, vals: map[string]any{"2026 3 " + ecLSE: 300}}, map[int]string{4: ScoreReasonLiabilitiesNeg}, q3},
	} {
		tc.s.derived = true
		if tc.s.days == nil {
			tc.s.days = short
		}
		a := ebScore(t, tc.s)
		for _, item := range []int{2, 3, 4} {
			if it, want := a.Score.Items[item-1], tc.reasons[item]; it.Reason != want || (it.Points != nil) != (want == "") {
				t.Errorf("%s: item %d %+v, want reason %q", tc.name, item, it, want)
			}
		}
		var want []LaneAInputNote
		for _, w := range tc.want {
			var fy int
			var kind string
			if _, err := fmt.Sscan(w[0], &fy, &kind); err != nil {
				t.Fatal(err)
			}
			for _, f := range strings.Fields(w[1]) {
				n := LaneAInputNote{Period: w[0], Field: f}
				if f == "total_liabilities" {
					n.Basis = ecLSE + " - StockholdersEquity"
				} else {
					n.Days = tc.s.days(fy, usQuarterOf[kind], f)
					if tc.s.concept != nil {
						n.Basis = tc.s.concept(fy, usQuarterOf[kind], f)
					}
				}
				want = append(want, n)
			}
		}
		if !reflect.DeepEqual(a.InputNotes, want) {
			t.Errorf("%s: notes\n got %+v\nwant %+v", tc.name, a.InputNotes, want)
		}
	}
}

// 채점이 오류(score_error)로 끝나도 그 앞에서 읽은 값의 근거는 남음(D10 166 「결측으로 끝났어도 읽은 값이면 포함」).
// 주당 배당이 음수면 항목 2 · 3 · 4 를 다 읽은 뒤 항목 6 에서 오류가 남 — 근거 기록은 양수 배당일 때와 같아야 함. 값을 읽기 전의 오류(관측가 0)면 근거가 없음.
func TestInputNotesKeptOnScoreError(t *testing.T) {
	score := func(dps, price string) LaneAScore {
		t.Helper()
		body := ecBody(t, ebFacts(ebShape{last: 3, concept: ebCMI, derived: true, days: func(_, q int, _ string) int { return 91*q - 8 },
			vals: map[string]any{"2025 4 " + edgarDPSConcept: json.Number(dps)}})...)
		ds := testDiscSession(t, MarketUS, t.TempDir(), 10, ecDocs(t, ecFactsURL, body, 0), discTestAt)
		a, _, _, err := laneAScoreUS(context.Background(), ds, map[string]int{"AAPL": aaplCIK}, "AAPL", "2026-12-07", price)
		if err != nil {
			t.Fatal(err)
		}
		return a
	}
	ok := score("1.06", "100")
	has := func(f func(LaneAInputNote) bool) bool { return slices.ContainsFunc(ok.InputNotes, f) }
	if ok.Score == nil || !has(func(n LaneAInputNote) bool { return n.Field == "revenue" && n.Basis == "Revenues" && n.Days != 0 }) ||
		!has(func(n LaneAInputNote) bool { return n.Field == "total_liabilities" && n.Basis != "" }) {
		t.Fatalf("positive dividend: score %v notes %+v, want flow and liabilities notes", ok.Score, ok.InputNotes)
	}
	for _, tc := range []struct {
		name, dps, price string
		want             []LaneAInputNote
	}{
		{"negative dividend", "-1.06", "100", ok.InputNotes},
		{"bad price, nothing read", "1.06", "0", nil},
	} {
		a := score(tc.dps, tc.price)
		if a.Score != nil || !slices.Equal(a.Missing, []string{"score_error"}) {
			t.Errorf("%s: score %v missing %v, want no score and score_error only", tc.name, a.Score, a.Missing)
		}
		if !reflect.DeepEqual(a.InputNotes, tc.want) {
			t.Errorf("%s: notes\n got %+v\nwant %+v", tc.name, a.InputNotes, tc.want)
		}
	}
}

// 읽는 도중 오류면 그 앞에서 끝난 항목이 읽은 값만 돌려줌 — 부채총계 값이 깨지면 항목 2 · 3 의 값은 있고 항목 4 의 값은 없음.
func TestScoreReadUpToError(t *testing.T) {
	in := scoreBase()
	in.Reports[7].TotalLiabilities = valS("4.5.0")
	r, err := ScoreEvaluate(in)
	if err == nil {
		t.Fatal("bad liabilities accepted")
	}
	got := map[string]bool{}
	for _, f := range r.Read {
		got[f.Name] = true
	}
	if want := map[string]bool{"revenue": true, "operating_income": true, "net_income_owners": true, "equity_owners": true}; !reflect.DeepEqual(got, want) {
		t.Errorf("read %v, want %v", got, want)
	}
}
