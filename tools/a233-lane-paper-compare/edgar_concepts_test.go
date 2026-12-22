package main

// edgar_concepts_test.go 는 EDGAR 채점 입력 규칙 변경(사람 승인 2026-12-23, design D10 164)의 값 시험임:
// 매출 · 지배주주 순이익의 2순위 개념, Liabilities 가 없을 때의 부채총계 유도, 주당 배당의 기간 허용 폭 유지.
// 합성 companyfacts 만 씀(경계 · 오류 경로 — edgarSynthFacts 와 같은 관례). 실표본 대조는 캐시 재채점(cache_rescore_test.go)이 맡음.
// 이 파일은 변경 전에도 있던 선언만 씀 — 변경 전 코드에 돌리면 값이 달라 실패함(RED 기록 analysis/tdd/5.2-edgar-concepts-red.txt).

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"
)

const (
	ecAccn    = "0000000001-26-000001"
	ecRevenue = "RevenueFromContractWithCustomerExcludingAssessedTax"
	ecIncome  = "NetIncomeLoss"
	ecIncome2 = "NetIncomeLossAvailableToCommonStockholdersBasic"
	ecLSE     = "LiabilitiesAndStockholdersEquity"
	ecFYEnd   = "2025-12-31"
)

// ecFact 는 합성 사실 하나임(개념 · 단위 · 사실).
type ecFact struct {
	concept, unit string
	f             map[string]any
}

// ecAt 은 회계연도 2025 10-K 의 시점 값(기말 2025-12-31)임.
func ecAt(concept string, val any) ecFact {
	return ecFact{concept, "USD", edgarFact("", ecFYEnd, val, ecAccn, 2025, "FY", "10-K", "2026-02-01")}
}

// ecFlow 는 회계연도 2025 10-K 의 흐름 값임 — 기간은 days 일(기말 2025-12-31 에서 거슬러 감).
func ecFlow(concept, unit string, val any, days int) ecFact {
	end, _ := time.Parse(time.DateOnly, ecFYEnd)
	return ecFact{concept, unit, edgarFact(end.AddDate(0, 0, -days).Format(time.DateOnly), ecFYEnd, val, ecAccn, 2025, "FY", "10-K", "2026-02-01")}
}

// ecYear 는 연간(364일) 흐름 값임.
func ecYear(concept string, val any) ecFact { return ecFlow(concept, "USD", val, 364) }

// ecParse 는 합성 사실들로 만든 companyfacts 의 회계연도 2025 보고서와 전체 해석 결과임.
func ecParse(t *testing.T, facts ...ecFact) (*DiscReport, EdgarFacts) {
	t.Helper()
	us := map[string]any{}
	for _, f := range facts {
		c, ok := us[f.concept].(map[string]any)
		if !ok {
			c = map[string]any{"units": map[string]any{}}
			us[f.concept] = c
		}
		units := c["units"].(map[string]any)
		list, _ := units[f.unit].([]any)
		units[f.unit] = append(list, f.f)
	}
	body, err := json.Marshal(map[string]any{"cik": aaplCIK, "facts": map[string]any{"us-gaap": us}})
	if err != nil {
		t.Fatal(err)
	}
	ef, err := parseEdgarFacts(body, aaplCIK, "2026-12-07", testObservedAt)
	if err != nil {
		t.Fatal(err)
	}
	return usReport(t, ef, 2025, ValKindFY), ef
}

// ecMissing 은 보고서 결측 목록에서 그 항목의 사유임("" = 결측 아님).
func ecMissing(r *DiscReport, field string) string {
	for _, m := range r.Missing {
		if f, reason, ok := strings.Cut(m, ": "); ok && f == field {
			return reason
		}
	}
	return ""
}

// 2순위 개념은 1순위가 그 기말에 「없을」 때만 씀. 1순위가 있으면 그 값, 1순위가 충돌 · 기간 불일치면 2순위로 가리지 않고 결측.
func TestEdgarSecondConcepts(t *testing.T) {
	for _, c := range []struct {
		field, first, second string
		get                  func(ValReport) *string
	}{
		{"revenue", ecRevenue, "Revenues", func(v ValReport) *string { return v.Revenue }},
		{"net_income_owners", ecIncome, ecIncome2, func(v ValReport) *string { return v.NetIncomeOwners }},
	} {
		for _, tc := range []struct {
			name               string
			facts              []ecFact
			value, basis, miss string
		}{
			{"second only", []ecFact{ecYear(c.second, 7)}, "7", c.second, ""},
			{"both → first", []ecFact{ecYear(c.first, 5), ecYear(c.second, 7)}, "5", c.first, ""},
			{"first only", []ecFact{ecYear(c.first, 5)}, "5", c.first, ""},
			{"first conflicts → not masked by second", []ecFact{ecYear(c.first, 5), ecYear(c.first, 6), ecYear(c.second, 7)}, "", "", "value_conflict"},
			{"first has a quarter-long period → not masked by second", []ecFact{ecFlow(c.first, "USD", 5, 91), ecYear(c.second, 7)}, "", "", "duration_mismatch"},
			{"neither", []ecFact{ecAt("StockholdersEquity", 1)}, "", "", "concept_absent"},
		} {
			r, _ := ecParse(t, tc.facts...)
			if got := valStr(c.get(r.Report)); (tc.value == "") != (c.get(r.Report) == nil) || (tc.value != "" && got != tc.value) {
				t.Errorf("%s %s: value %s, want %q", c.field, tc.name, got, tc.value)
			}
			if b := r.Basis[c.field]; b != tc.basis {
				t.Errorf("%s %s: basis %q, want %q", c.field, tc.name, b, tc.basis)
			}
			if m := ecMissing(r, c.field); m != tc.miss {
				t.Errorf("%s %s: missing %q, want %q (all %v)", c.field, tc.name, m, tc.miss, r.Missing)
			}
		}
	}
}

// 부채총계 유도: Liabilities 가 그 기말에 없을 때만 「부채와 자본 합계 − 자본총계」. 근거는 산식 글자(자본총계를 읽은 실제 개념 이름).
// Liabilities 가 있으면 그 값, 충돌이면 유도로 가리지 않음. 자본총계 · 합계가 없거나 합계가 충돌이면 결측(0 으로 채우지 않음).
func TestEdgarDerivedLiabilities(t *testing.T) {
	const eq, nci = "StockholdersEquity", usNCIConcept
	for _, tc := range []struct {
		name               string
		facts              []ecFact
		value, basis, miss string
	}{
		{"derived from the total", []ecFact{ecAt(ecLSE, 1000), ecAt(eq, 400)}, "600", ecLSE + " - " + eq, ""},
		{"Liabilities present → not derived", []ecFact{ecAt("Liabilities", 550), ecAt(ecLSE, 1000), ecAt(eq, 400)}, "550", "Liabilities", ""},
		{"Liabilities conflicts → not masked by derivation", []ecFact{ecAt("Liabilities", 550), ecAt("Liabilities", 551), ecAt(ecLSE, 1000), ecAt(eq, 400)}, "", "", "value_conflict"},
		// 자본총계가 2순위(비지배지분 포함) 개념뿐이면 그 값을 빼고 근거도 그 이름 — 지배주주 자본(없음)을 빼지 않음.
		{"total equity from the second concept", []ecFact{ecAt(ecLSE, 1000), ecAt(nci, 450)}, "550", ecLSE + " - " + nci, ""},
		{"both equity concepts → first is subtracted", []ecFact{ecAt(ecLSE, 1000), ecAt(eq, 400), ecAt(nci, 450)}, "600", ecLSE + " - " + eq, ""},
		{"total equity missing → missing, not total − 0", []ecFact{ecAt(ecLSE, 1000), ecYear(ecRevenue, 1)}, "", "", "concept_absent"},
		{"no total either", []ecFact{ecAt(eq, 400)}, "", "", "concept_absent"},
		{"total conflicts → missing", []ecFact{ecAt(ecLSE, 1000), ecAt(ecLSE, 1001), ecAt(eq, 400)}, "", "", "value_conflict"},
		{"decimals keep their digits", []ecFact{ecAt(ecLSE, json.Number("10.5")), ecAt(eq, json.Number("0.25"))}, "10.25", ecLSE + " - " + eq, ""},
		{"negative result is not clamped", []ecFact{ecAt(ecLSE, 100), ecAt(eq, 400)}, "-300", ecLSE + " - " + eq, ""},
	} {
		r, _ := ecParse(t, tc.facts...)
		if got := valStr(r.Report.TotalLiabilities); (tc.value == "") != (r.Report.TotalLiabilities == nil) || (tc.value != "" && got != tc.value) {
			t.Errorf("%s: total liabilities %s, want %q", tc.name, got, tc.value)
		}
		if b := r.Basis["total_liabilities"]; b != tc.basis {
			t.Errorf("%s: basis %q, want %q", tc.name, b, tc.basis)
		}
		if m := ecMissing(r, "total_liabilities"); m != tc.miss {
			t.Errorf("%s: missing %q, want %q (all %v)", tc.name, m, tc.miss, r.Missing)
		}
	}
	// 결측 목록에 같은 항목이 두 번 적히지 않음(유도 실패가 원래 사유 위에 덧붙지 않음).
	r, _ := ecParse(t, ecAt(ecLSE, 1000), ecAt(ecLSE, 1001), ecAt("StockholdersEquity", 400))
	n := 0
	for _, m := range r.Missing {
		if strings.HasPrefix(m, "total_liabilities: ") {
			n++
		}
	}
	if n != 1 || !slices.IsSorted(r.Missing) {
		t.Errorf("missing %v: total_liabilities listed %d times or unsorted", r.Missing, n)
	}
}

// 주당 배당의 기간 허용 폭은 옛 ± 7일 그대로임 — 넓힌 것은 재무 항목뿐(연간 364일 기준: 371일은 받고 372일 · 384일은 결측).
func TestEdgarDPSDurationStaysNarrow(t *testing.T) {
	for _, tc := range []struct {
		days   int
		value  string
		reason string
	}{{371, "1.06", ""}, {357, "1.06", ""}, {372, "", "dps_duration_mismatch"}, {356, "", "dps_duration_mismatch"}, {384, "", "dps_duration_mismatch"}} {
		_, ef := ecParse(t, ecFlow(edgarDPSConcept, "USD/shares", json.Number("1.06"), tc.days))
		got := ""
		if ef.DPS != nil {
			got = ef.DPS.Value
		}
		if got != tc.value || ef.DPSReason != tc.reason {
			t.Errorf("dps over %d days: value %q reason %q, want %q %q", tc.days, got, ef.DPSReason, tc.value, tc.reason)
		}
	}
}
