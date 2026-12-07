package main

import (
	"math/big"
	"reflect"
	"testing"
)

func scoreR(t *testing.T, s string) *big.Rat {
	t.Helper()
	if s == "" {
		return nil
	}
	return valRat(t, s)
}

func TestScoreGrowthTable(t *testing.T) {
	cases := []struct {
		revCur, revPrev, oiCur, oiPrev string
		want                           int
	}{
		{"101", "100", "11", "10", 2},
		{"101", "100", "9", "10", 1},
		{"99", "100", "11", "10", 1},
		{"99", "100", "9", "10", 0},
		{"100", "100", "11", "10", 1}, // 매출 보합은 증가가 아님
		{"100", "100", "10", "10", 0},
		{"-5", "-10", "-1", "-2", 2}, // 적자 축소도 증가
	}
	for _, c := range cases {
		if got := scoreGrowth(scoreR(t, c.revCur), scoreR(t, c.revPrev), scoreR(t, c.oiCur), scoreR(t, c.oiPrev)); got != c.want {
			t.Errorf("growth %+v = %d, want %d", c, got, c.want)
		}
	}
}

func TestScoreProfitabilityTable(t *testing.T) {
	cases := []struct {
		opm, roe string // roe "" = 지배주주 자본 ≤ 0 이라 정의 안 됨
		want     int
	}{
		{"0.20", "0.05", 2},
		{"0.1999", "0.05", 1},
		{"0.05", "0.15", 2},
		{"0.05", "0.1499", 1},
		{"0.10", "0.05", 1},
		{"0.05", "0.10", 1},
		{"0.0999", "0.0999", 0},
		{"0.0999", "", 0},
		{"0.20", "", 2},
		{"-0.5", "0.15", 2},
	}
	for _, c := range cases {
		if got := scoreProfitability(scoreR(t, c.opm), scoreR(t, c.roe)); got != c.want {
			t.Errorf("profitability opm %s roe %q = %d, want %d", c.opm, c.roe, got, c.want)
		}
	}
}

// 사람 확정 표(2026-12-07, design D5 · D10 64): 100% 이하 2점 / 100% 초과 ~ 200% 이하 1점 / 200% 초과 0점 — 경계 100% · 200% 는 아래 칸에 속함.
func TestScoreLeverageTable(t *testing.T) {
	cases := []struct {
		ratio string // "" = 자본총계 ≤ 0
		want  int
	}{
		{"0", 2}, {"1", 2}, {"1.0001", 1}, {"2", 1}, {"2.0001", 0}, {"", 0},
	}
	for _, c := range cases {
		if got := scoreLeverage(scoreR(t, c.ratio)); got != c.want {
			t.Errorf("leverage %q = %d, want %d", c.ratio, got, c.want)
		}
	}
}

func TestScoreYieldTable(t *testing.T) {
	cases := []struct {
		y    string
		want int
	}{
		{"0.02", 2}, {"0.0201", 2}, {"0.0199", 1}, {"0.0001", 1}, {"0", 0},
	}
	for _, c := range cases {
		if got := scoreYield(scoreR(t, c.y)); got != c.want {
			t.Errorf("yield %s = %d, want %d", c.y, got, c.want)
		}
	}
}

// scoreBase: 최근 분기 2025Q4. 4분기 단독 매출 450−330 = 120 > 100, 영업이익 50−33 = 17 > 10 → 항목 2 = 2.
// TTM 영업이익률 50/450 ≈ 11.1%, ROE 90/600 = 15% → 3 = 2. 부채비율 600/600 = 100% → 4 = 2. 배당 20/1000 = 2% → 6 = 2.
func scoreBase() ScoreInput {
	rs := append(
		valYearReports(2024, [4]string{"5", "10", "15", "20"}, [4]string{"10", "20", "30", "40"}, [4]string{"100", "200", "300", "400"}),
		valYearReports(2025, [4]string{"20", "40", "60", "90"}, [4]string{"11", "22", "33", "50"}, [4]string{"110", "220", "330", "450"})...,
	)
	fy := &rs[7]
	fy.EquityOwners, fy.TotalEquity, fy.TotalLiabilities = valS("600"), valS("600"), valS("600")
	return ScoreInput{Symbol: "AAA", LatestFiscalYear: 2025, LatestQuarter: 4, Reports: rs,
		DPS: valFactOf("dps", "20"), ObservedPrice: "1000"}
}

func scorePoints(it ScoreItem) int {
	if it.Points == nil {
		return -1
	}
	return *it.Points
}

func TestScoreEvaluateFull(t *testing.T) {
	r, err := ScoreEvaluate(scoreBase())
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Items) != 6 {
		t.Fatalf("items = %d, want 6 (항목 7 은 다른 로트)", len(r.Items))
	}
	want := []struct {
		status string
		points int
	}{
		{ScoreStatusNotEvaluated, -1}, {ScoreStatusScored, 2}, {ScoreStatusScored, 2},
		{ScoreStatusScored, 2}, {ScoreStatusNotEvaluated, -1}, {ScoreStatusScored, 2},
	}
	for i, it := range r.Items {
		if it.Item != i+1 || it.Status != want[i].status || scorePoints(it) != want[i].points {
			t.Errorf("item %d = %+v, want %+v", i+1, it, want[i])
		}
	}
	if r.Items[0].Reason != ScoreReasonNoOfficialSource || r.Items[4].Reason != ScoreReasonNoOfficialSource || r.Items[5].Note != ScoreNoteBuyback {
		t.Errorf("NOT_EVALUATED 표지 = %+v / %+v / %+v", r.Items[0], r.Items[4], r.Items[5])
	}
	if r.Subtotal == nil || *r.Subtotal != 8 || r.SubtotalStatus != ScoreStatusScored || r.SubtotalMax != ScoreSubtotalMax {
		t.Fatalf("subtotal = %v %q %d", r.Subtotal, r.SubtotalStatus, r.SubtotalMax)
	}
	v2, v3 := r.Items[1].Values, r.Items[2].Values
	if v2["revenue_q"] != "120" || v2["revenue_q_prior_year"] != "100" || v2["operating_income_q"] != "17" || v2["operating_income_q_prior_year"] != "10" {
		t.Errorf("item 2 values = %v", v2)
	}
	if v3["operating_margin_ttm"] != "1/9" || v3["roe"] != "3/20" {
		t.Errorf("item 3 values = %v", v3)
	}
}

func TestScoreMissingIsNotZero(t *testing.T) {
	cases := []struct {
		name    string
		edit    func(t *testing.T, in *ScoreInput)
		item    int
		missing []string
		reason  string
	}{
		{"prior-year quarter", func(t *testing.T, in *ScoreInput) { in.Reports = valDrop(in.Reports, 2024, ValKindQ3) },
			2, []string{"2024/Q3 operating_income", "2024/Q3 revenue"}, ScoreReasonInputMissing},
		{"equity", func(t *testing.T, in *ScoreInput) {
			valEdit(t, in.Reports, 2025, ValKindFY, func(r *ValReport) { r.EquityOwners = nil })
		}, 3, []string{"2025/FY equity_owners"}, ScoreReasonInputMissing},
		{"revenue nonpositive", func(t *testing.T, in *ScoreInput) {
			valEdit(t, in.Reports, 2025, ValKindFY, func(r *ValReport) { r.Revenue = valS("0") })
		}, 3, nil, ScoreReasonRevenueNonPos},
		{"liabilities", func(t *testing.T, in *ScoreInput) {
			valEdit(t, in.Reports, 2025, ValKindFY, func(r *ValReport) { r.TotalLiabilities = nil })
		}, 4, []string{"2025/FY total_liabilities"}, ScoreReasonInputMissing},
		{"dps", func(t *testing.T, in *ScoreInput) { in.DPS = nil }, 6, []string{"dps"}, ScoreReasonInputMissing},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := scoreBase()
			c.edit(t, &in)
			r, err := ScoreEvaluate(in)
			if err != nil {
				t.Fatal(err)
			}
			if len(r.Items) != 6 {
				t.Fatalf("items = %d", len(r.Items))
			}
			it := r.Items[c.item-1]
			if it.Status != ScoreStatusMissing || it.Points != nil || it.Reason != c.reason || !reflect.DeepEqual(it.Missing, c.missing) {
				t.Fatalf("item %d = %+v", c.item, it)
			}
			if r.Subtotal != nil || r.SubtotalStatus != ScoreStatusMissing {
				t.Fatalf("subtotal = %v %q, want missing", r.Subtotal, r.SubtotalStatus)
			}
		})
	}
}

// TestScoreConfirmedZeroDividend 는 「조회했고 배당 0」(값 "0" 인 출처 있는 사실)이 결측이 아니라 0점임을 고정함.
// 「조회 실패」는 DPS = nil 로 넘겨 결측이 됨(TestScoreMissingIsNotZero).
func TestScoreConfirmedZeroDividend(t *testing.T) {
	in := scoreBase()
	in.DPS = valFactOf("dps", "0")
	r, err := ScoreEvaluate(in)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Items) != 6 || scorePoints(r.Items[5]) != 0 || r.Subtotal == nil || *r.Subtotal != 6 {
		t.Fatalf("result = %+v", r)
	}
}

func TestScoreRejectsBadInput(t *testing.T) {
	cases := map[string]func(in *ScoreInput){
		"quarter 0":        func(in *ScoreInput) { in.LatestQuarter = 0 },
		"zero price":       func(in *ScoreInput) { in.ObservedPrice = "0" },
		"bad price":        func(in *ScoreInput) { in.ObservedPrice = "1,000" },
		"negative dps":     func(in *ScoreInput) { in.DPS.Value = "-1" },
		"duplicate report": func(in *ScoreInput) { in.Reports = append(in.Reports, in.Reports[0]) },
		"bad value": func(in *ScoreInput) {
			in.Reports[7].Revenue = valS("4.5.0")
		},
	}
	for name, edit := range cases {
		in := scoreBase()
		edit(&in)
		if _, err := ScoreEvaluate(in); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestScoreNonPositiveEquity(t *testing.T) {
	in := scoreBase()
	valEdit(t, in.Reports, 2025, ValKindFY, func(r *ValReport) { r.TotalEquity = valS("-1"); r.EquityOwners = valS("-1") })
	r, err := ScoreEvaluate(in)
	if err != nil {
		t.Fatal(err)
	}
	// 부채비율 정의 안 됨 → 0점, ROE 정의 안 됨 → 영업이익률(11.1%)만으로 1점.
	if len(r.Items) != 6 {
		t.Fatalf("items = %d", len(r.Items))
	}
	if scorePoints(r.Items[3]) != 0 || scorePoints(r.Items[2]) != 1 {
		t.Fatalf("items 3/4 = %+v / %+v", r.Items[2], r.Items[3])
	}
	if r.Subtotal == nil || *r.Subtotal != 5 {
		t.Fatalf("subtotal = %v, want 5", r.Subtotal)
	}
}
