package main

import (
	"fmt"
	"math/big"
	"reflect"
	"strings"
	"testing"
)

// valS 는 문자열 포인터를 만듦. 빈 문자열은 결측(nil)으로 둠.
func valS(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func valRat(t *testing.T, s string) *big.Rat {
	t.Helper()
	r, ok := new(big.Rat).SetString(s)
	if !ok {
		t.Fatalf("bad rat %q", s)
	}
	return r
}

var valKinds = [4]string{ValKindQ1, ValKindH1, ValKindQ3, ValKindFY}

// valYearReports 는 한 회계연도의 정기보고서 넷(Q1·H1·Q3·FY)을 누적 순이익·영업이익·매출로 만듦. 빈 문자열은 그 항목 결측.
func valYearReports(year int, ni, oi, rev [4]string) []ValReport {
	out := make([]ValReport, 4)
	for i, k := range valKinds {
		out[i] = ValReport{
			FiscalYear: year, Kind: k, Currency: "KRW",
			FilingID:        fmt.Sprintf("%d-%s-rcept", year, k),
			Period:          fmt.Sprintf("%d %s", year, k),
			ObservedAt:      "2026-12-07T17:00:00+09:00",
			NetIncomeOwners: valS(ni[i]), OperatingIncome: valS(oi[i]), Revenue: valS(rev[i]),
		}
	}
	return out
}

// valEdit 는 (year, kind) 보고서 하나를 고침. 없으면 시험 결함임.
func valEdit(t *testing.T, rs []ValReport, year int, kind string, f func(*ValReport)) {
	t.Helper()
	for i := range rs {
		if rs[i].FiscalYear == year && rs[i].Kind == kind {
			f(&rs[i])
			return
		}
	}
	t.Fatalf("no report %d/%s", year, kind)
}

// valDrop 은 (year, kind) 보고서를 뺀 사본을 돌려줌.
func valDrop(rs []ValReport, year int, kind string) []ValReport {
	var out []ValReport
	for _, r := range rs {
		if r.FiscalYear == year && r.Kind == kind {
			continue
		}
		out = append(out, r)
	}
	return out
}

func valFactOf(name, v string) *ValFact {
	return &ValFact{Name: name, Value: v, Unit: "KRW", FilingID: name + "-rcept", Period: "2025", ObservedAt: "2026-12-07T17:00:00+09:00"}
}

// valFixture 는 2025 전체 + 2026 Q1~Q3 누적 순이익을 가진 입력임.
// 분기 단독: 2025 = 100·150·200·250, 2026 = 120·180·210. 최근 분기 2026Q3 의 TTM = 250+120+180+210 = 760.
func valFixture() ValInput {
	rs := append(
		valYearReports(2025, [4]string{"100", "250", "450", "700"}, [4]string{}, [4]string{}),
		valYearReports(2026, [4]string{"120", "300", "510", ""}, [4]string{}, [4]string{})...,
	)
	rs = valDrop(rs, 2026, ValKindFY) // 아직 공시 전
	for i := range rs {
		if rs[i].FiscalYear == 2026 && rs[i].Kind == ValKindQ3 {
			rs[i].EquityOwners = valS("5000")
		}
	}
	shares := valFactOf("shares", "10")
	shares.Unit = "shares"
	return ValInput{
		Symbol: "000001", LatestFiscalYear: 2026, LatestQuarter: 3, Reports: rs,
		Shares: shares, DPS: valFactOf("dps", "20"), ObservedPrice: "400",
	}
}

func TestValFairValueGoldenAndFloor(t *testing.T) {
	cases := []struct {
		name, model, eps, bps, dps, want string
	}{
		// 메모의 「서연」 예 — 간이식 골든(proposal Impact).
		{"quick golden", ValModelQuick, "1670", "25086", "0", "20893"},
		{"precise exact", ValModelPrecise, "1000", "10000", "100", "9360"},
		// 8.955 → 내림 8(반올림이면 9).
		{"precise floor", ValModelPrecise, "1", "1", "1", "8"},
		// -4.95 → 내림 -5(0 쪽 자르기면 -4).
		{"precise negative floor", ValModelPrecise, "-1", "0", "0", "-5"},
		// (5 + 0)/2 = 2.5 → 2.
		{"quick floor", ValModelQuick, "1/2", "0", "0", "2"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := ValFairValue(c.model, valRat(t, c.eps), valRat(t, c.bps), valRat(t, c.dps))
			if err != nil {
				t.Fatal(err)
			}
			if got == nil || got.String() != c.want {
				t.Fatalf("fair value = %v, want %s", got, c.want)
			}
		})
	}
	if _, err := ValFairValue("laneB-precise-v2", big.NewRat(1, 1), big.NewRat(1, 1), big.NewRat(1, 1)); err == nil {
		t.Fatal("unknown model accepted")
	}
}

func TestValDecideBoundaries(t *testing.T) {
	price := big.NewRat(10000, 1)
	cases := []struct {
		fair     int64
		upside   string
		decision string
	}{
		{15001, "5001/10000", ValDecisionBuy},
		{15000, "1/2", ValDecisionBuy},          // 50%
		{14999, "4999/10000", ValDecisionReady}, // 49.99%
		{13000, "3/10", ValDecisionReady},       // 30%
		{12999, "2999/10000", ValDecisionNone},  // 29.99%
		{9000, "-1/10", ValDecisionNone},
	}
	for _, c := range cases {
		up, d := ValDecide(big.NewInt(c.fair), price)
		if up == nil || up.RatString() != c.upside || d != c.decision {
			t.Errorf("fair %d: upside %v decision %q, want %s %q", c.fair, up, d, c.upside, c.decision)
		}
	}
}

func TestValTTMQuarterReversal(t *testing.T) {
	recs, err := ValEvaluate(valFixture())
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 2 {
		t.Fatalf("records = %d, want 2", len(recs))
	}
	p, q := recs[0], recs[1]
	if p.ValuationModel != ValModelPrecise || q.ValuationModel != ValModelQuick {
		t.Fatalf("models = %q %q", p.ValuationModel, q.ValuationModel)
	}
	// EPS = 760/10 = 76, BPS = 5000/10 = 500, DPS = 20.
	// 정밀식 (418 + 225 + 80) × 0.9 = 650.7 → 650, 간이식 (760 + 500)/2 = 630.
	if p.Status != ValStatusOK || p.EPS.Value != "76" || p.BPS.Value != "500" || p.DPS == nil || p.DPS.Value != "20" {
		t.Fatalf("precise = %+v", p)
	}
	if p.FairValueMinor != "650" || q.FairValueMinor != "630" {
		t.Fatalf("fair = %s / %s, want 650 / 630", p.FairValueMinor, q.FairValueMinor)
	}
	// 상승여력 (650 − 400)/400 = 5/8 → 매수 후보. 간이식은 기록만.
	if p.Upside != "5/8" || p.Decision != ValDecisionBuy || q.Decision != ValDecisionRecordOnly || q.DPS != nil {
		t.Fatalf("decision = %s %s / %s", p.Upside, p.Decision, q.Decision)
	}
	// EPS 출처 = TTM 에 쓴 보고서 다섯(2025 Q3·FY, 2026 Q1·H1·Q3) + 주식수.
	var ids []string
	for _, s := range p.EPS.Sources {
		ids = append(ids, s.FilingID)
	}
	want := []string{"2025-FY-rcept", "2025-Q3-rcept", "2026-H1-rcept", "2026-Q1-rcept", "2026-Q3-rcept", "shares-rcept"}
	if !reflect.DeepEqual(ids, want) {
		t.Fatalf("EPS sources = %v, want %v", ids, want)
	}
	if !strings.Contains(p.EPS.Definition, "TTM") || p.BPS.Definition == "" || p.DPS.Definition == "" {
		t.Fatalf("definitions missing: %+v", p)
	}
}

func TestValTTMOtherQuarters(t *testing.T) {
	cases := []struct {
		year, q int
		eps     string
	}{
		{2026, 1, "72"}, // 150+200+250+120 = 720
		{2026, 2, "75"}, // 200+250+120+180 = 750
		{2025, 4, "70"}, // 100+150+200+250 = 700
	}
	for _, c := range cases {
		in := valFixture()
		in.LatestFiscalYear, in.LatestQuarter = c.year, c.q
		valEdit(t, in.Reports, c.year, valKinds[c.q-1], func(r *ValReport) { r.EquityOwners = valS("1000") })
		recs, err := ValEvaluate(in)
		if err != nil {
			t.Fatal(err)
		}
		if len(recs) != 2 || recs[0].Status != ValStatusOK || recs[0].EPS.Value != c.eps || recs[0].BPS.Value != "100" {
			t.Errorf("%d Q%d: %+v", c.year, c.q, recs)
		}
	}
}

func TestValMissingIsHoldNotZero(t *testing.T) {
	cases := []struct {
		name        string
		edit        func(t *testing.T, in *ValInput)
		precise     []string
		quickStatus string
	}{
		{"quarter report absent", func(t *testing.T, in *ValInput) { in.Reports = valDrop(in.Reports, 2026, ValKindH1) },
			[]string{"2026/H1 net_income_owners"}, ValStatusHold},
		{"item absent", func(t *testing.T, in *ValInput) {
			valEdit(t, in.Reports, 2025, ValKindQ3, func(r *ValReport) { r.NetIncomeOwners = nil })
		}, []string{"2025/Q3 net_income_owners"}, ValStatusHold},
		{"equity absent", func(t *testing.T, in *ValInput) {
			valEdit(t, in.Reports, 2026, ValKindQ3, func(r *ValReport) { r.EquityOwners = nil })
		}, []string{"2026/Q3 equity_owners"}, ValStatusHold},
		{"shares absent", func(t *testing.T, in *ValInput) { in.Shares = nil }, []string{"shares"}, ValStatusHold},
		{"dps absent", func(t *testing.T, in *ValInput) { in.DPS = nil }, []string{"dps"}, ValStatusOK},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := valFixture()
			c.edit(t, &in)
			recs, err := ValEvaluate(in)
			if err != nil {
				t.Fatal(err)
			}
			if len(recs) != 2 {
				t.Fatalf("records = %d", len(recs))
			}
			p := recs[0]
			if p.Status != ValStatusHold || p.Reason != ValReasonInputMissing || !reflect.DeepEqual(p.Missing, c.precise) {
				t.Fatalf("precise status %q reason %q missing %v, want HOLD %v", p.Status, p.Reason, p.Missing, c.precise)
			}
			if p.FairValueMinor != "" || p.Upside != "" || p.Decision != "" {
				t.Fatalf("held record carries a value: %+v", p)
			}
			if recs[1].Status != c.quickStatus {
				t.Fatalf("quick status %q, want %q", recs[1].Status, c.quickStatus)
			}
		})
	}
}

// TestValConfirmedZeroDividend 는 배당 0 을 조회로 확인한 값("0")이면 정밀식이 DPS 0 으로 계산됨을 고정함(nil 은 HOLD).
func TestValConfirmedZeroDividend(t *testing.T) {
	in := valFixture()
	in.DPS = valFactOf("dps", "0")
	recs, err := ValEvaluate(in)
	if err != nil {
		t.Fatal(err)
	}
	// (418 + 225 + 0) × 0.9 = 578.7 → 578.
	if len(recs) != 2 || recs[0].Status != ValStatusOK || recs[0].FairValueMinor != "578" || recs[0].DPS.Value != "0" {
		t.Fatalf("records = %+v", recs)
	}
}

func TestValRejectsBadInput(t *testing.T) {
	cases := map[string]func(t *testing.T, in *ValInput){
		"quarter 0":        func(t *testing.T, in *ValInput) { in.LatestQuarter = 0 },
		"quarter 5":        func(t *testing.T, in *ValInput) { in.LatestQuarter = 5 },
		"duplicate report": func(t *testing.T, in *ValInput) { in.Reports = append(in.Reports, in.Reports[0]) },
		"unknown kind":     func(t *testing.T, in *ValInput) { in.Reports[0].Kind = "Q2" },
		"bad value": func(t *testing.T, in *ValInput) {
			valEdit(t, in.Reports, 2026, ValKindQ1, func(r *ValReport) { r.NetIncomeOwners = valS("1e3") })
		},
		"zero shares": func(t *testing.T, in *ValInput) { in.Shares.Value = "0" },
		"zero price":  func(t *testing.T, in *ValInput) { in.ObservedPrice = "0" },
		"bad dps":     func(t *testing.T, in *ValInput) { in.DPS.Value = "-1" },
	}
	for name, edit := range cases {
		in := valFixture()
		edit(t, &in)
		if _, err := ValEvaluate(in); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestValSignedCumulative(t *testing.T) {
	// 분기 적자: 2026 H1 누적이 Q1 보다 작아 2분기 단독이 음수 — 0 으로 자르지 않음.
	in := valFixture()
	valEdit(t, in.Reports, 2026, ValKindH1, func(r *ValReport) { r.NetIncomeOwners = valS("-80") })
	valEdit(t, in.Reports, 2026, ValKindQ3, func(r *ValReport) { r.NetIncomeOwners = valS("130") })
	// 단독: 2025Q4 250, 2026Q1 120, Q2 -200, Q3 210 → 380 → EPS 38.
	recs, err := ValEvaluate(in)
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 2 || recs[0].EPS.Value != "38" {
		t.Fatalf("records = %+v, want EPS 38", recs)
	}
}

func TestValValidateRecordModel(t *testing.T) {
	for _, m := range []string{ValModelPrecise, ValModelQuick} {
		if err := ValValidateRecord(ValRecord{ValuationModel: m}); err != nil {
			t.Errorf("%s rejected: %v", m, err)
		}
	}
	for _, m := range []string{"", "laneB-precise-v2", "LANEB-PRECISE-V1", "laneB-precise-v1 "} {
		err := ValValidateRecord(ValRecord{ValuationModel: m})
		if err == nil || !strings.Contains(err.Error(), ValReasonUnknownModel) {
			t.Errorf("model %q: err %v, want %s", m, err, ValReasonUnknownModel)
		}
	}
}
