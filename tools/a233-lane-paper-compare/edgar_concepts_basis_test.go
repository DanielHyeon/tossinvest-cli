package main

// edgar_concepts_basis_test.go 는 사람 결정 셋(2026-12-23, design D10 165)의 나머지 시험임: 근거 묶음(ValBases), 판정 함수의 사유 순서,
// US 논리 손절의 개념 섞임 판정 불가 · 근거 기록 · 리포트 줄. 이 변경이 새로 만든 선언을 씀 — 변경 전 코드에서는 빌드되지 않음.
// 영업이익 개념은 지금 하나뿐이라 논리 손절의 섞임은 실제 자료에서 나오지 않음 — 만든 근거와, 개념 표에 시험용 2순위를 잠깐 더한 해석으로 잼.

import (
	"context"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// 해석기는 받아들인 흐름 값 전부의 실제 일수를 담음(옛 ± 7일 안쪽도 — WideDays 는 바깥만). 시점 값 · 결측에는 없고, 기록(JSON)에는 싣지 않음.
// 근거 묶음은 접수번호 → 항목 → (개념, 일수) 그대로임.
func TestLaneABases(t *testing.T) {
	ef := ecFacts(t, ebFacts(ebShape{last: 1, concept: ebCMI, days: ebDays("revenue", map[string]int{"2026 1": 99})})...)
	r := usReport(t, ef, 2026, ValKindQ1)
	if want := map[string]int{"revenue": 99, "operating_income": 91, "net_income_owners": 91}; !reflect.DeepEqual(r.FlowDays, want) {
		t.Errorf("flow days %v, want %v", r.FlowDays, want)
	}
	if want := map[string]int{"revenue": 99}; !reflect.DeepEqual(r.WideDays, want) {
		t.Errorf("wide days %v, want %v", r.WideDays, want)
	}
	if s := jsonOf(t, *r); strings.Contains(s, "FlowDays") || strings.Contains(s, "flow") {
		t.Errorf("flow days serialised: %s", s)
	}
	b := laneABases(ef.Reports)
	if len(b) != len(ef.Reports) {
		t.Fatalf("bases for %d filings, want %d", len(b), len(ef.Reports))
	}
	for _, c := range []struct {
		filing, field string
		want          ValBasis
	}{
		{"0000000001-26-000001", "revenue", ValBasis{ecRevenue, 99}},
		{"0000000001-26-000001", "net_income_owners", ValBasis{ecIncome2, 91}},
		{"0000000001-25-000004", "revenue", ValBasis{"Revenues", 364}},
		{"0000000001-26-000001", "equity_owners", ValBasis{"StockholdersEquity", 0}},
	} {
		if got := b[c.filing][c.field]; got != c.want {
			t.Errorf("%s %s: %+v, want %+v", c.filing, c.field, got, c.want)
		}
	}
}

// ebUniform 은 보고서마다 모든 항목이 같은 개념 · 같은 단독 분기 길이인 근거임(섞임 없음).
func ebUniform(reports []ValReport) ValBases {
	quarters := map[string]int{ValKindQ1: 1, ValKindH1: 2, ValKindQ3: 3, ValKindFY: 4}
	out := ValBases{}
	for _, r := range reports {
		out[r.FilingID] = map[string]ValBasis{}
		for _, f := range []string{"revenue", "operating_income", "net_income_owners", "equity_owners"} {
			out[r.FilingID][f] = ValBasis{f + "-concept", 91 * quarters[r.Kind]}
		}
	}
	return out
}

// 판정 함수: 근거가 없으면(KR) 검사가 없고, 있으면 항목별 사유 순서(입력 결측 → 섞임 → 기간 차이 / 매출 ≤ 0)를 지킴.
func TestScoreEvaluateBasis(t *testing.T) {
	eval := func(in ScoreInput) ScoreResult {
		t.Helper()
		r, err := ScoreEvaluate(in)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	set := func(b ValBases, filing, field, concept string) { // 그 자리의 개념만 바꿈
		x := b[filing][field]
		x.Concept = concept
		b[filing][field] = x
	}
	base := scoreBase()
	plain := eval(base)
	base.Basis = ebUniform(base.Reports)
	if got := eval(base); jsonOf(t, got) != jsonOf(t, plain) || got.Subtotal == nil {
		t.Errorf("uniform basis changed the result\n got %s\nwant %s", jsonOf(t, got), jsonOf(t, plain))
	}
	if s := jsonOf(t, base); strings.Contains(s, "concept") {
		t.Errorf("basis serialised: %s", s)
	}

	in := scoreBase()
	in.Basis = ebUniform(in.Reports)
	set(in.Basis, "2024-FY-rcept", "operating_income", "other")
	r := eval(in)
	want := map[string]string{"2024 Q3 operating_income": "operating_income-concept", "2024 FY operating_income": "other",
		"2025 Q3 operating_income": "operating_income-concept", "2025 FY operating_income": "operating_income-concept"}
	if it := r.Items[1]; it.Reason != "concept_mixed" || !reflect.DeepEqual(it.Values, want) {
		t.Errorf("operating income mixed: item 2 %+v, want %v", it, want)
	}
	if r.Items[2].Status != ScoreStatusScored { // TTM(2025 네 분기)은 2024 연간을 읽지 않음
		t.Errorf("operating income mixed in 2024: item 3 %+v, want scored", r.Items[2])
	}

	// 근거를 넘겼는데 그 값의 근거가 없으면 「같다」 를 확인 못 하므로 섞임 쪽으로 닫음.
	in = scoreBase()
	in.Basis = ebUniform(in.Reports)
	for _, b := range in.Basis {
		delete(b, "revenue")
	}
	if it := eval(in).Items[1]; it.Reason != "concept_mixed" || it.Values["2025 FY revenue"] != "" || len(it.Values) != 4 {
		t.Errorf("no basis for revenue: item 2 %+v, want concept_mixed", it)
	}

	// 입력 결측이 먼저 — 섞임 근거는 적지 않음.
	in = scoreBase()
	in.Basis = ebUniform(in.Reports)
	set(in.Basis, "2025-FY-rcept", "revenue", "other")
	in.Reports = valDrop(in.Reports, 2025, ValKindQ3)
	for _, i := range []int{1, 2} {
		if it := eval(in).Items[i]; it.Reason != ScoreReasonInputMissing || it.Values != nil || len(it.Missing) == 0 {
			t.Errorf("missing and mixed: item %d %+v, want input_missing without values", i+1, it)
		}
	}

	// 항목 3: 섞임이 매출 ≤ 0 보다 먼저.
	in = scoreBase()
	in.Basis = ebUniform(in.Reports)
	valEdit(t, in.Reports, 2025, ValKindFY, func(r *ValReport) { r.Revenue = valS("0") })
	if it := eval(in).Items[2]; it.Reason != ScoreReasonRevenueNonPos {
		t.Errorf("revenue 0: item 3 %+v", it)
	}
	set(in.Basis, "2025-Q1-rcept", "net_income_owners", "other")
	if it := eval(in).Items[2]; it.Reason != "concept_mixed" || len(it.Values) != 4 {
		t.Errorf("revenue 0 and mixed net income: item 3 %+v, want concept_mixed", it)
	}
}

// lsBasis 는 합성 보고서마다 영업이익 개념 하나를 매긴 근거임(alt 에 든 접수번호만 other).
func lsBasis(reports []ValReport, alt ...string) ValBases {
	out := ValBases{}
	for _, r := range reports {
		c := "OperatingIncomeLoss"
		if slices.Contains(alt, r.FilingID) {
			c = "other"
		}
		out[r.FilingID] = map[string]ValBasis{"operating_income": {Concept: c, Days: 91}}
	}
	return out
}

// 항목 3 의 섞임 검사는 영업이익도 봄: 항목 3 만 읽는 2026 1분기 영업이익이 2순위면 항목 3 은 결측, 항목 2 는 그대로 채점.
func TestScoreItem3OperatingMixed(t *testing.T) {
	ebSecondOperating(t)
	a := ebScore(t, ebShape{last: 3, concept: func(fy, q int, field string) string {
		if fy == 2026 && q == 1 && field == "operating_income" {
			return ebOp2
		}
		return ""
	}})
	const first = "OperatingIncomeLoss"
	ebCheck(t, "operating income mixed in 2026 Q1", a, 3, "concept_mixed", map[string]string{"2025 Q3 operating_income": first, "2025 FY operating_income": first,
		"2026 Q1 operating_income": ebOp2, "2026 H1 operating_income": first, "2026 Q3 operating_income": first})
	ebCheck(t, "operating income mixed in 2026 Q1", a, 2, "", nil)
}

// 논리 손절 ①: 읽은 영업이익 값들의 개념이 섞이면 판정 불가 — 매도 사유도 「사유 없음」 도 아님. 읽지 않은 보고서의 개념은 보지 않음.
// 접수번호는 lsReports 규칙(연도 + 1 · 분기). 최신은 2026 3분기.
func TestLogicStopConceptMixed(t *testing.T) {
	const h26, q26, fy25, q125 = "20270000000002", "20270000000003", "20260000000004", "20260000000001"
	turn := lsReports(t, "1000", lsSeq("1", "1", "1", "1", "1", "1", "-5")...)
	calm := lsReports(t, "1000", lsSeq("1", "1", "1", "1", "1", "1", "1")...)
	still := lsReports(t, "1000", lsSeq("1", "-1", "-1", "-1", "-1", "-1", "-5")...)
	for _, c := range []struct {
		name    string
		reports []ValReport
		basis   ValBases
		cb      []DartCBDecision
		want    string
		mixed   bool
	}{
		{"no basis (KR)", turn, nil, nil, LogicStopOperatingTurn, false},
		{"one concept", turn, lsBasis(turn), nil, LogicStopOperatingTurn, false},
		{"turn but the prior year is on another concept", turn, lsBasis(turn, fy25), nil, "<undecided>", true},
		{"no loss but the latest two are on different concepts", calm, lsBasis(calm, h26), nil, "<undecided>", true},
		{"no loss, the other concept is in a report not read", calm, lsBasis(calm, fy25), nil, "", false},
		{"turn, the other concept is in a report not read", turn, lsBasis(turn, q125), nil, LogicStopOperatingTurn, false},
		{"continuing loss on mixed concepts", still, lsBasis(still, q26), nil, "<undecided>", true},
		{"mixed ① does not hide a confirmed ②", turn, lsBasis(turn, fy25), []DartCBDecision{lsCB("20260601000001", "500")}, LogicStopConvertibleBond, true},
	} {
		res, err := LogicStopDecide(LogicStopInput{LatestFiscalYear: 2026, LatestQuarter: 3, Reports: c.reports, Basis: c.basis, CBChecked: true, CBDecisions: c.cb, Audit: lsAuditPass})
		if err != nil {
			t.Fatal(err)
		}
		got := "<undecided>"
		if res.Reason != nil {
			got = *res.Reason
		}
		if got != c.want || slices.Contains(res.Missing, "logic_stop_concept_mixed") != c.mixed || (got == "<undecided>" && res.FilingID != "") {
			t.Errorf("%s: %s missing %v, want %q (mixed %v)", c.name, res, res.Missing, c.want, c.mixed)
		}
	}
	// 결측과 섞임이 같이 있으면 결측 까닭에 둘 다 적음 — 직전 4분기의 연간이 없고(①은 이미 판정 불가) 남은 값의 개념도 섞임.
	short := valDrop(turn, 2025, ValKindFY)
	res, err := LogicStopDecide(LogicStopInput{LatestFiscalYear: 2026, LatestQuarter: 3, Reports: short, Basis: lsBasis(short, h26), CBChecked: true, Audit: lsAuditPass})
	if err != nil || res.Reason != nil || !slices.Equal(res.Missing, []string{"2025/FY operating_income", "logic_stop_concept_mixed"}) {
		t.Errorf("missing and mixed: %s missing %v (%v), want undecided with both labels", res, res.Missing, err)
	}
	// ① 이 읽은 사실: 최근 분기가 0 이상이면 최신 두 누적뿐, 음수면 직전 4분기까지. ② 가 읽은 자본총계는 섞지 않음.
	for _, c := range []struct {
		reports []ValReport
		want    int
	}{{calm, 2}, {turn, 6}} { // 직전 4분기(2025 3분기 ~ 2026 2분기)의 환원에는 2025 반기 누적도 듦
		res, err := LogicStopDecide(LogicStopInput{LatestFiscalYear: 2026, LatestQuarter: 3, Reports: c.reports, CBChecked: true, CBDecisions: []DartCBDecision{lsCB("20260601000001", "1")}, Audit: lsAuditPass})
		if err != nil || len(res.OperatingFacts) != c.want || slices.ContainsFunc(res.OperatingFacts, func(f ValFact) bool { return f.Name != "operating_income" }) {
			t.Errorf("facts ① read %+v (%v), want %d operating income facts", res.OperatingFacts, err, c.want)
		}
	}
}

// ebLogic 은 companyfacts 본문 하나로 US 논리 손절 조립(laneALogicUS)을 돌린 기록임.
func ebLogic(t *testing.T, s ebShape) LaneALogicRecord {
	t.Helper()
	body := ecBody(t, ebFacts(s)...)
	mem := &discMem{resp: func(hp string, _ url.Values) (int, []byte) {
		if hp == ecFactsURL {
			return 200, body
		}
		return 404, nil
	}}
	rec, err := laneALogicUS(context.Background(), testDiscSession(t, MarketUS, t.TempDir(), 10, mem, discTestAt), map[string]int{"AAPL": aaplCIK}, "AAPL", "2026-12-07")
	if err != nil {
		t.Fatal(err)
	}
	return rec
}

const ebOp2 = "OperatingIncomeSecondForTest" // 시험용 2순위 영업이익 개념(실제 개념 표에는 없음)

// ebSecondOperating 은 개념 표에 시험용 영업이익 2순위를 잠깐 더함 — 해석 → 근거 묶음 → 판정 → 기록 배관을 진짜 길로 잼.
func ebSecondOperating(t *testing.T) {
	t.Helper()
	old := edgarConcepts
	t.Cleanup(func() { edgarConcepts = old })
	edgarConcepts = slices.Clone(old)
	for i := range edgarConcepts {
		if edgarConcepts[i].field == "operating_income" {
			edgarConcepts[i].concepts = []string{"OperatingIncomeLoss", ebOp2}
		}
	}
}

// US 논리 손절 조립: 근거가 판정까지 넘어가고, 근거 기록은 ① 이 실제로 읽은 보고서의 영업이익만 적음(최신 2026 3분기).
func TestAssembleUSLogicStopBasis(t *testing.T) {
	ebSecondOperating(t)
	in2025 := func(fy, _ int, field string) string {
		if field == "operating_income" && fy == 2025 {
			return ebOp2
		}
		return ""
	}
	loss := map[string]int{"2026 3": -5} // 2026 반기 누적 22 → 3분기 단독 −27
	wide := ebDays("", map[string]int{"2025 3": 251, "2025 4": 372, "2026 3": 281})

	// 직전 4분기까지 읽음: 2025 반기 · 3분기 · 연간은 2순위 → 섞임(2025 1분기는 안 읽음). 매출 · 순이익의 일수는 적지 않음(① 이 안 읽음).
	rec := ebLogic(t, ebShape{last: 3, concept: in2025, days: wide, op: loss})
	if rec.LogicStop != nil || rec.LogicStopFiling != "" || !slices.Equal(rec.Missing, []string{"logic_stop_undecided", "logic_stop_concept_mixed"}) {
		t.Errorf("mixed: %+v, want undecided with logic_stop_concept_mixed", rec)
	}
	want := []LaneAInputNote{
		{Period: "2025 H1", Field: "operating_income", Basis: ebOp2},
		{Period: "2025 Q3", Field: "operating_income", Basis: ebOp2, Days: 251},
		{Period: "2025 FY", Field: "operating_income", Basis: ebOp2, Days: 372},
		{Period: "2026 Q3", Field: "operating_income", Days: 281},
	}
	if !reflect.DeepEqual(rec.InputNotes, want) {
		t.Errorf("mixed: notes %+v\nwant %+v", rec.InputNotes, want)
	}

	// 같은 개념이면 그대로 적자 전환 — 일수 근거만 남음.
	rec = ebLogic(t, ebShape{last: 3, days: wide, op: loss})
	if rec.LogicStop == nil || *rec.LogicStop != LogicStopOperatingTurn || rec.LogicStopFiling != "0000000001-26-000003" || len(rec.Missing) != 0 {
		t.Errorf("one concept: %+v, want operating_loss_turn", rec)
	}
	want = want[1:] // 반기는 1순위 · 182일이라 적을 것이 없음
	for i := range want {
		want[i].Basis = ""
	}
	if !reflect.DeepEqual(rec.InputNotes, want) {
		t.Errorf("one concept: notes %+v\nwant %+v", rec.InputNotes, want)
	}

	// 최근 분기가 0 이상이면 직전 4분기를 읽지 않음 — 2025 의 2순위 · 일수는 판정에도 기록에도 없음.
	rec = ebLogic(t, ebShape{last: 3, concept: in2025, days: wide})
	if rec.LogicStop == nil || *rec.LogicStop != "" || !reflect.DeepEqual(rec.InputNotes, want[2:]) {
		t.Errorf("no loss: %+v, want no reason and only the 2026 Q3 note", rec)
	}

	// 연간 영업이익이 결측이라 판정 불가여도 읽은 보고서의 근거는 적음 — 결측만 있을 때와, 남은 값의 개념까지 섞였을 때.
	const fyGone = "2025/FY operating_income"
	for _, c := range []struct {
		name    string
		prior   string // 2025 나머지 보고서의 영업이익 개념("" = 1순위)
		missing []string
		want    []LaneAInputNote
	}{
		{"annual missing", "", []string{"logic_stop_undecided", fyGone}, []LaneAInputNote{
			{Period: "2025 Q3", Field: "operating_income", Days: 251}, {Period: "2026 Q3", Field: "operating_income", Days: 281}}},
		{"annual missing and mixed", ebOp2, []string{"logic_stop_undecided", fyGone, "logic_stop_concept_mixed"}, []LaneAInputNote{
			{Period: "2025 H1", Field: "operating_income", Basis: ebOp2}, {Period: "2025 Q3", Field: "operating_income", Basis: ebOp2, Days: 251},
			{Period: "2026 Q3", Field: "operating_income", Days: 281}}},
	} {
		rec = ebLogic(t, ebShape{last: 3, days: wide, op: loss, concept: func(fy, q int, field string) string {
			switch {
			case field != "operating_income" || fy != 2025:
				return ""
			case q == 4:
				return "UnknownOperatingForTest"
			}
			return c.prior
		}})
		if rec.LogicStop != nil || !slices.Equal(rec.Missing, c.missing) {
			t.Errorf("%s: %+v, want undecided with %v", c.name, rec, c.missing)
		}
		if !reflect.DeepEqual(rec.InputNotes, c.want) {
			t.Errorf("%s: notes %+v\nwant %+v", c.name, rec.InputNotes, c.want)
		}
	}

	// 적을 근거가 없으면 기록 글자가 옛 모양 그대로임.
	if s := jsonOf(t, ebLogic(t, ebShape{last: 3})); strings.Contains(s, "input_notes") {
		t.Errorf("nothing to note but %s", s)
	}
}

// 리포트 줄: 2순위 개념 · 옛 폭 밖 일수 · 개념 섞임 판정 불가의 종목 · 일 건수. 레인 A 논리 손절을 판정한 US 단계가 없으면 줄 없음.
func TestReportUSLogicNotesLine(t *testing.T) {
	st := func(day string, on bool, recs ...LaneALogicRecord) loaded {
		return loaded{ref: stageRef{day: day, stage: stageSignals}, in: StageInput{Day: DayInput{LaneALogicStop: on}, LaneALogic: recs}}
	}
	pep := LaneALogicRecord{Symbol: "PEP", InputNotes: []LaneAInputNote{{Period: "2026 H1", Field: "operating_income", Days: 167}, {Period: "2026 Q3", Field: "operating_income", Days: 251}}}
	mix := LaneALogicRecord{Symbol: "MIX", Missing: []string{"logic_stop_concept_mixed", "logic_stop_undecided"}, InputNotes: []LaneAInputNote{{Period: "2025 FY", Field: "operating_income", Basis: ebOp2}}}
	const head = "US 논리 손절 입력 근거(종목 · 일 건수 — ① 적자 전환이 읽은 영업이익, D10 165): "
	r := &reporter{st: map[Market][]loaded{MarketUS: {st("2026-12-22", true, pep, mix, LaneALogicRecord{Symbol: "OK"}), st("2026-12-23", true, pep)}}}
	want := head + "2순위 개념 1(" + ebOp2 + ": MIX) · 옛 ± 7일 밖 기간(실제 일수) 2(PEP: 167 · 251) · 개념 섞임 판정 불가 1(operating_income: MIX)"
	if got := w2bLines(r.usLogicNotesLine); !slices.Equal(got, []string{want}) {
		t.Errorf("line\n got %q\nwant %q", got, want)
	}
	r.st[MarketUS] = []loaded{st("2026-12-22", true)}
	if got := w2bLines(r.usLogicNotesLine); !slices.Equal(got, []string{head + "2순위 개념 0 · 옛 ± 7일 밖 기간(실제 일수) 0 · 개념 섞임 판정 불가 0"}) {
		t.Errorf("nothing noted: %q", got)
	}
	r.st[MarketUS] = []loaded{st("2026-12-22", false)}
	if got := w2bLines(r.usLogicNotesLine); len(got) != 0 {
		t.Errorf("no lane A logic stage but %q", got)
	}
}

// 리포트 머리에 줄이 실제로 붙음 — 저장한 기록을 다시 읽어 냄(기록의 input_notes 가 파일을 거쳐 옴).
// usLaneARun 의 공시 조립기(laneAUSBump)는 논리 손절을 조립하지 않아 표지가 꺼짐 → 표지를 켠 기록을 직접 씀.
func TestRunUSReportHeadHasLogicNotesLine(t *testing.T) {
	root, day := t.TempDir(), "2027-01-04"
	writeSynth(t, root, MarketUS, day, StageFills, synthStage{})
	writeSynth(t, root, MarketUS, day, stageSignals, synthStage{in: StageInput{Day: DayInput{LaneALogicStop: true}, LaneALogic: []LaneALogicRecord{
		{Symbol: "PEP", Missing: []string{}, LogicStop: l1Stop(""), InputNotes: []LaneAInputNote{{Period: "2026 H1", Field: "operating_income", Basis: ebOp2, Days: 167}}}}}})
	rep, _ := w3cbReport(t, root, day)
	want := "\n- US 논리 손절 입력 근거(종목 · 일 건수 — ① 적자 전환이 읽은 영업이익, D10 165): 2순위 개념 1(" + ebOp2 + ": PEP) · 옛 ± 7일 밖 기간(실제 일수) 1(PEP: 167) · 개념 섞임 판정 불가 0\n"
	if !strings.Contains(rep, want) {
		t.Errorf("report head lacks %q", want)
	}
}
