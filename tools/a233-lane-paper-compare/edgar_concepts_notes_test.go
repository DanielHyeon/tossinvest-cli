package main

// edgar_concepts_notes_test.go 는 EDGAR 채점 입력 규칙 변경(사람 승인 2026-12-23, design D10 164)의 기록 쪽 시험임:
// 옛 허용 폭 밖 기간의 실제 일수(DiscReport.WideDays), 채점 기록의 근거(LaneAScore.InputNotes), 공시 형식 오류의 세부 사유, 리포트 줄.
// 이 변경이 새로 만든 선언을 씀 — 변경 전 코드에서는 빌드되지 않음.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// 숫자 셋은 글자로 고정함(상수 이름으로 견주면 상수를 바꾼 변이가 양쪽을 같이 옮김). 분기 수별 구간은 서로 겹치지 않아야 함.
func TestEdgarDurationConstants(t *testing.T) {
	if edgarQuarterDays != 91 || edgarFlowToleranceDays != 28 || edgarNarrowToleranceDays != 7 {
		t.Fatalf("quarter %d · flow tolerance %d · narrow tolerance %d", edgarQuarterDays, edgarFlowToleranceDays, edgarNarrowToleranceDays)
	}
	for q := 1; q < 4; q++ {
		if hi, lo := q*91+28, (q+1)*91-28; hi >= lo {
			t.Errorf("bands of %d and %d quarters overlap: %d ≥ %d", q, q+1, hi, lo)
		}
	}
}

// 받아들인 흐름 값의 기간이 옛 ± 7일 밖이면 실제 일수를 적고, 안이면 적지 않음. 결측(± 28일 밖)에도 적지 않음.
func TestEdgarWideDaysRecorded(t *testing.T) {
	start := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, it := range ecFlowItems { // 항목마다 따로 잼 — 매출에만 적는 코드도 잡힘
		for _, k := range []struct {
			fp, form, kind string
			quarters       int
		}{{"Q1", "10-Q", ValKindQ1, 1}, {"Q2", "10-Q", ValKindH1, 2}, {"Q3", "10-Q", ValKindQ3, 3}, {"FY", "10-K", ValKindFY, 4}} {
			for _, tc := range []struct {
				off      int
				recorded bool
			}{{0, false}, {-7, false}, {7, false}, {-8, true}, {8, true}, {-28, true}, {28, true}, {-29, false}, {29, false}} {
				days := k.quarters*91 + tc.off
				end := start.AddDate(0, 0, days).Format(time.DateOnly)
				body := edgarSynthFacts(t, it.concept, "USD", edgarFact(start.Format(time.DateOnly), end, json.Number("5"), ecAccn, 2025, k.fp, k.form, "2026-12-01"))
				ef, err := parseEdgarFacts(body, aaplCIK, "2026-12-07", testObservedAt)
				if err != nil {
					t.Fatal(err)
				}
				var want map[string]int
				if tc.recorded {
					want = map[string]int{it.field: days}
				}
				if r := usReport(t, ef, 2025, k.kind); !reflect.DeepEqual(r.WideDays, want) {
					t.Errorf("%s %s %d days (%+d): wide days %v, want %v", it.field, k.fp, days, tc.off, r.WideDays, want)
				}
			}
		}
	}
}

// 시점 값(기간 없는 값 — 부채 · 자본)에는 일수 기록이 붙지 않음.
func TestEdgarWideDaysOnlyOnFlows(t *testing.T) {
	if r, _ := ecParse(t, ecAt("Liabilities", 5), ecAt("StockholdersEquity", 3), ecAt(ecLSE, 8)); r.WideDays != nil {
		t.Errorf("point-in-time values got duration days %v", r.WideDays)
	}
}

// 근거 기록은 넘겨받은 읽은 값의 (접수번호, 항목) 쌍만: 1순위가 아닌 근거 · 옛 폭 밖 일수. 1순위 · 자본 쪽 개념은 읽었어도 적지 않음.
// 읽지 않은 보고서 · 읽은 보고서의 읽지 않은 항목은 적지 않음. 채점이 무엇을 읽는지는 TestInputNotesOnlyWhatScoringRead 가 봄.
func TestLaneAInputNotes(t *testing.T) {
	id := func(fy int, kind string) string { return fmt.Sprintf("%d-%s", fy, kind) }
	rep := func(fy int, kind string, basis map[string]string, wide map[string]int) DiscReport {
		return DiscReport{Report: ValReport{FiscalYear: fy, Kind: kind, FilingID: id(fy, kind)}, Basis: basis, WideDays: wide}
	}
	read := func(fy int, kind string, fields ...string) []ValFact {
		var out []ValFact
		for _, f := range fields {
			out = append(out, ValFact{Name: f, FilingID: id(fy, kind)})
		}
		return out
	}
	formula := ecLSE + " - StockholdersEquity"
	reports := []DiscReport{
		rep(2024, ValKindFY, map[string]string{"revenue": "Revenues"}, map[string]int{"revenue": 371}), // 읽지 않은 보고서 — 적지 않음
		rep(2025, ValKindQ3, map[string]string{"revenue": "Revenues", "operating_income": "OperatingIncomeLoss", "total_equity": usNCIConcept}, map[string]int{"revenue": 251, "operating_income": 251}),
		rep(2026, ValKindQ3, map[string]string{"revenue": ecRevenue, "net_income_owners": ecIncome2, "total_liabilities": formula, "total_equity": "StockholdersEquity"}, nil),
		rep(2026, ValKindFY, map[string]string{"revenue": ecRevenue, "net_income_owners": ecIncome, "total_liabilities": "Liabilities"}, nil),
	}
	flows := []string{"revenue", "operating_income", "net_income_owners"}
	facts := slices.Concat(read(2025, ValKindQ3, append(flows, "total_equity")...), read(2026, ValKindQ3, flows...), read(2026, ValKindFY, append(flows, "total_liabilities", "total_equity")...))
	got := laneAInputNotes(reports, facts)
	want := []LaneAInputNote{
		{Period: "2025 Q3", Field: "revenue", Basis: "Revenues", Days: 251},
		{Period: "2025 Q3", Field: "operating_income", Days: 251},
		{Period: "2026 Q3", Field: "net_income_owners", Basis: ecIncome2}, // 2026 Q3 의 부채 유도는 읽지 않아 빠짐
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("notes\n got %+v\nwant %+v", got, want)
	}
	// 같은 보고서에서 부채총계만 읽었으면 그 유도만 적음.
	if got := laneAInputNotes(reports, read(2026, ValKindQ3, "total_liabilities")); !reflect.DeepEqual(got, []LaneAInputNote{{Period: "2026 Q3", Field: "total_liabilities", Basis: formula}}) {
		t.Errorf("liabilities only: %+v", got)
	}
	if n := laneAInputNotes(reports, read(2026, ValKindFY, flows...)); n != nil {
		t.Errorf("nothing to note but %+v", n)
	}
	if n := laneAInputNotes(reports, nil); n != nil {
		t.Errorf("nothing read but %+v", n)
	}
}

// 해석기 → 근거 기록 → 리포트: 부채총계 유도는 채점이 읽는 최신 보고서가 유도일 때만 셈(사람 승인 조건 「사용 여부와 산식」).
func TestDerivedLiabilitiesNotedOnlyWhenScored(t *testing.T) {
	at := func(fy int, concept string, val any) ecFact {
		if fy == 2025 {
			return ecAt(concept, val)
		}
		return ecFact{concept, "USD", edgarFact("", "2026-09-30", val, "0000000001-26-000002", fy, "Q3", "10-Q", "2026-11-01")}
	}
	formula := ecLSE + " - StockholdersEquity"
	for _, tc := range []struct {
		name   string
		tagged int // Liabilities 를 적은 회계연도 — 다른 해는 유도
		want   []LaneAInputNote
		line   string
	}{
		{"only the prior year is derived", 2026, nil, "부채총계 유도 0 · "},
		{"the latest is derived", 2025, []LaneAInputNote{{Period: "2026 Q3", Field: "total_liabilities", Basis: formula}}, "부채총계 유도 1(" + formula + ": NX) · "},
		{"both are derived", 0, []LaneAInputNote{{Period: "2026 Q3", Field: "total_liabilities", Basis: formula}}, "부채총계 유도 1(" + formula + ": NX) · "},
	} {
		var facts []ecFact
		for _, fy := range []int{2025, 2026} {
			facts = append(facts, at(fy, ecLSE, 1000), at(fy, "StockholdersEquity", 400))
			if fy == tc.tagged {
				facts = append(facts, at(fy, "Liabilities", 600))
			}
		}
		notes := ecAssemble(t, ecBody(t, facts...), 0).InputNotes
		if !reflect.DeepEqual(notes, tc.want) {
			t.Errorf("%s: notes %+v, want %+v", tc.name, notes, tc.want)
		}
		r := &reporter{st: map[Market][]loaded{MarketUS: {{ref: stageRef{day: "2026-12-22", stage: stageSignals}, in: StageInput{LaneAScores: []LaneAScore{{Symbol: "NX", InputNotes: notes}}}}}}}
		if got := w2bLines(r.usInputNotesLines); len(got) != 2 || !strings.Contains(got[0], tc.line) {
			t.Errorf("%s: lines %q, want %q", tc.name, got, tc.line)
		}
	}
}

// ecAAPL 은 AAPL 발췌 표본의 us-gaap 개념 표를 edit 로 바꾼 companyfacts 본문임(값은 표본 그대로 — 이름만 옮김).
func ecAAPL(t *testing.T, edit func(us map[string]any)) []byte {
	t.Helper()
	var d map[string]any
	dec := json.NewDecoder(bytes.NewReader(discFixture(t, "edgar-03-companyfacts-aapl-excerpt.json")))
	dec.UseNumber()
	if err := dec.Decode(&d); err != nil {
		t.Fatal(err)
	}
	edit(d["facts"].(map[string]any)["us-gaap"].(map[string]any))
	b, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

const (
	ecFactsURL = edgarDataHost + "/api/xbrl/companyfacts/CIK0000320193.json"
	ecSubsURL  = edgarDataHost + "/submissions/CIK0000320193.json"
)

// ecDocs 는 AAPL 표본 문서에서 하나(호스트 + 경로 at)의 응답만 바꾼 공시 대역임(status 가 0 이 아니면 그 상태 · 빈 본문).
func ecDocs(t *testing.T, at string, body []byte, status int) *discMem {
	t.Helper()
	docs := usAAPLDocs(t, nil)
	return &discMem{resp: func(hp string, q url.Values) (int, []byte) {
		if hp == at {
			if status != 0 {
				return status, nil
			}
			return 200, body
		}
		return docs(hp, q)
	}}
}

// ecAssembleDoc 은 문서 하나의 응답만 바꾼 AAPL 한 종목 조립임(인자는 ecDocs 와 같음).
func ecAssembleDoc(t *testing.T, at string, body []byte, status int) LaneAScore {
	t.Helper()
	mem := ecDocs(t, at, body, status)
	in := StageInput{Stage: stageSignals, Day: laneADay(t, MarketUS, "2026-12-07", map[string][]dspec{"AAPL": laneAPullback(260)}, "AAPL")}
	if err := (laneADisc{}).Assemble(context.Background(), testDiscSession(t, MarketUS, t.TempDir(), 10, mem, discTestAt), &in); err != nil {
		t.Fatal(err)
	}
	return scoreOf(t, in, "AAPL")
}

// ecAssemble 은 companyfacts 응답만 바꾼 조립임.
func ecAssemble(t *testing.T, facts []byte, status int) LaneAScore {
	t.Helper()
	return ecAssembleDoc(t, ecFactsURL, facts, status)
}

// 조립 경로: 2순위 개념 · 유도가 쓰이면 채점은 그대로 되고(결측 없음) 근거가 기록에 남음. 표본 그대로면 기록이 없음(옛 바이트와 같음).
func TestAssembleLaneAUSInputNotes(t *testing.T) {
	if a := ecAssemble(t, discFixture(t, "edgar-03-companyfacts-aapl-excerpt.json"), 0); a.InputNotes != nil || len(a.Missing) != 0 || strings.Contains(jsonOf(t, a), "input_notes") {
		t.Fatalf("sample as is: notes %+v missing %v", a.InputNotes, a.Missing)
	}
	formula := ecLSE + " - StockholdersEquity"
	a := ecAssemble(t, ecAAPL(t, usChain(usRename(ecRevenue, "Revenues"), usRename(ecIncome, ecIncome2), usRename("Liabilities", ecLSE))), 0)
	if len(a.Missing) != 0 || a.Score == nil {
		t.Fatalf("renamed concepts: missing %v score %v", a.Missing, a.Score)
	}
	// 항목 4: 표본의 Liabilities 값을 합계 자리에 옮겼으므로 유도 값 = 292455 − 112093(백만) — 부채비율 = 180362/112093.
	if _, vals := scoreItems(t, a); vals[4]["debt_ratio"] != big.NewRat(292455-112093, 112093).RatString() {
		t.Errorf("derived debt ratio %v", vals[4])
	}
	want := map[string]string{"revenue": "Revenues", "net_income_owners": ecIncome2, "total_liabilities": formula}
	seen, latest := map[string]bool{}, false
	for _, n := range a.InputNotes {
		// 부채총계는 최신 보고서(2026 FY) 것만 — 앞 보고서들도 유도지만 항목 4 가 읽지 않음
		if n.Field == "total_liabilities" && n.Period != "2026 FY" {
			t.Errorf("liabilities noted for a report scoring does not read: %+v", n)
		}
		if want[n.Field] != n.Basis || n.Days != 0 || n.Detail != "" || !(strings.HasPrefix(n.Period, "2025 ") || strings.HasPrefix(n.Period, "2026 ")) {
			t.Errorf("note %+v", n)
		}
		seen[n.Field] = true
		latest = latest || (n.Period == "2026 FY" && n.Field == "total_liabilities")
	}
	if len(seen) != len(want) || !latest {
		t.Errorf("notes cover %v (latest report's liabilities noted %v): %+v", seen, latest, a.InputNotes)
	}
}

// 공시 형식 오류는 세부 사유(해석기 문구)를 기록에 남기고, 그 밖 결정적 실패(HTTP 404)는 남기지 않음.
func TestAssembleLaneAUSFormatDetail(t *testing.T) {
	a := ecAssemble(t, []byte(`{"cik":320193,"facts":{"dei":{}}}`), 0)
	if !slices.Equal(a.Missing, []string{"companyfacts_unmeasured_shape"}) ||
		!reflect.DeepEqual(a.InputNotes, []LaneAInputNote{{Field: "companyfacts", Detail: "companyfacts: us-gaap shape not in samples"}}) {
		t.Errorf("no us-gaap: missing %v notes %+v", a.Missing, a.InputNotes)
	}
	a = ecAssemble(t, ecAAPL(t, func(us map[string]any) {
		us["Revenues"] = map[string]any{"units": map[string]any{"USD": []any{edgarFact("2025-01-01", "2025-12-31", json.Number("1e3"), ecAccn, 2025, "FY", "10-K", "2026-02-01")}}}
	}), 0)
	if !slices.Equal(a.Missing, []string{"companyfacts_schema"}) ||
		!reflect.DeepEqual(a.InputNotes, []LaneAInputNote{{Field: "companyfacts", Detail: "companyfacts: Revenues 0 accn or val shape"}}) {
		t.Errorf("exponent value: missing %v notes %+v", a.Missing, a.InputNotes)
	}
	if a = ecAssemble(t, nil, 404); !slices.Equal(a.Missing, []string{"companyfacts_http_status"}) || a.InputNotes != nil {
		t.Errorf("404: missing %v notes %+v", a.Missing, a.InputNotes)
	}
	// 접수 목록(submissions) 문서의 형식 오류도 같은 기록 — 그 뒤 companyfacts 는 그대로 읽어 채점함.
	a = ecAssembleDoc(t, ecSubsURL, []byte(`{}`), 0)
	if !slices.Contains(a.Missing, "submissions_schema") || a.Score == nil ||
		!reflect.DeepEqual(a.InputNotes, []LaneAInputNote{{Field: "submissions", Detail: "submissions: json shape"}}) {
		t.Errorf("submissions shape: missing %v notes %+v", a.Missing, a.InputNotes)
	}
}

// 리포트 머리에 두 줄이 실림(줄 내용은 TestReportUSInputNotesLines — 여기는 머리에 붙었는지만).
func TestRunUSReportHeadHasInputNotesLines(t *testing.T) {
	_, _, w := usLaneARun(t, false, false)
	rep := reportOf(t, w, "2026-12-08")
	for _, want := range []string{
		"- US 채점 입력 근거(종목 · 일 건수 — 1순위가 아닌 길로 읽은 값과 개념 · 기간이 안 맞아 둔 결측, D10 164 · 165): 부채총계 유도 0 · 매출 2순위 개념 0 · 그 밖 2순위 개념 0 · 옛 ± 7일 밖 기간(실제 일수) 0 · 개념 섞임 결측 0 · 전년 기간 차이 결측 0\n",
		"- US 공시 형식 오류 세부(종목 · 일 건수 — 종목 문서: 해석기 문구): 기록 0\n",
	} {
		if !strings.Contains(rep, want) {
			t.Errorf("report lacks %q", want)
		}
	}
}

// 리포트 줄: 건수는 그런 기록이 있는 채점 기록 수(종목 · 일) — 보고서 · 항목마다 세지 않음. US 기록이 없으면 줄 없음.
func TestReportUSInputNotesLines(t *testing.T) {
	st := func(day string, scores ...LaneAScore) loaded {
		return loaded{ref: stageRef{day: day, stage: stageSignals}, in: StageInput{LaneAScores: scores}}
	}
	formula := ecLSE + " - StockholdersEquity"
	pep := LaneAScore{Symbol: "PEP", InputNotes: []LaneAInputNote{
		{Period: "2026 Q1", Field: "revenue", Basis: "Revenues", Days: 83}, {Period: "2026 Q1", Field: "operating_income", Days: 83},
		{Period: "2026 Q2", Field: "revenue", Basis: "Revenues", Days: 167},
	}}
	r := &reporter{st: map[Market][]loaded{MarketUS: {
		st("2026-12-22", pep,
			LaneAScore{Symbol: "UPS", InputNotes: []LaneAInputNote{{Period: "2026 Q3", Field: "total_liabilities", Basis: formula}, {Period: "2026 Q2", Field: "total_liabilities", Basis: formula}}},
			LaneAScore{Symbol: "CMI", InputNotes: []LaneAInputNote{{Period: "2026 Q3", Field: "net_income_owners", Basis: ecIncome2}}},
			LaneAScore{Symbol: "ALAB", InputNotes: []LaneAInputNote{{Field: "companyfacts", Detail: "companyfacts: Liabilities 3 accn or val shape"}}},
			LaneAScore{Symbol: "TSLA"}),
		st("2026-12-23", pep, LaneAScore{Symbol: "HON", InputNotes: []LaneAInputNote{{Period: "2026 Q3", Field: "total_liabilities", Basis: formula}}}),
	}}}
	want := []string{
		"US 채점 입력 근거(종목 · 일 건수 — 1순위가 아닌 길로 읽은 값과 개념 · 기간이 안 맞아 둔 결측, D10 164 · 165): 부채총계 유도 2(" + formula + ": HON · UPS) · 매출 2순위 개념 2(Revenues: PEP) · " +
			"그 밖 2순위 개념 1(net_income_owners " + ecIncome2 + ": CMI) · 옛 ± 7일 밖 기간(실제 일수) 2(PEP: 167 · 83) · 개념 섞임 결측 0 · 전년 기간 차이 결측 0",
		"US 공시 형식 오류 세부(종목 · 일 건수 — 종목 문서: 해석기 문구): 기록 1(ALAB companyfacts: companyfacts: Liabilities 3 accn or val shape)",
	}
	if got := w2bLines(r.usInputNotesLines); !slices.Equal(got, want) {
		t.Errorf("lines\n got %q\nwant %q", got, want)
	}
	r.st[MarketUS] = []loaded{st("2026-12-22", LaneAScore{Symbol: "TSLA"})}
	want = []string{
		"US 채점 입력 근거(종목 · 일 건수 — 1순위가 아닌 길로 읽은 값과 개념 · 기간이 안 맞아 둔 결측, D10 164 · 165): 부채총계 유도 0 · 매출 2순위 개념 0 · 그 밖 2순위 개념 0 · 옛 ± 7일 밖 기간(실제 일수) 0 · 개념 섞임 결측 0 · 전년 기간 차이 결측 0",
		"US 공시 형식 오류 세부(종목 · 일 건수 — 종목 문서: 해석기 문구): 기록 0",
	}
	if got := w2bLines(r.usInputNotesLines); !slices.Equal(got, want) {
		t.Errorf("no notes\n got %q\nwant %q", got, want)
	}
	r.st[MarketUS] = nil
	if got := w2bLines(r.usInputNotesLines); len(got) != 0 {
		t.Errorf("no US record but lines %q", got)
	}
}
