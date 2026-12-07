package main

// opendart_quarterly_test.go 는 1분기(11013) · 반기(11012) 보고서 해석을 고정함(design D10 41 — 사람 승인 표본 4회).
// 표본 원문(dart-09~12, 2026-12-07 실측)이 fixture. 해석기가 고른 누적 값을 기존 계산(valReader.quarter)으로 분기 단독으로 환원한 값과,
// 원문의 thstrm_amount(그 분기 3개월 값)를 **서로 독립인 두 경로**로 맞댐 — 해석 규칙 · 환원 규칙 어느 쪽이 틀려도 갈림.

import (
	"context"
	"encoding/json"
	"math/big"
	"slices"
	"testing"
)

const (
	dartSamsungCorp = "00126380"
	dartKBCorp      = "00688996"
)

// dartRawAmount 는 fixture 원문에서 (sj_div, account_id) 행 하나의 field 값을 해석기와 무관하게 읽음.
func dartRawAmount(t *testing.T, fixture, sj, id, field string) string {
	t.Helper()
	var d struct {
		List []map[string]string `json:"list"`
	}
	if err := json.Unmarshal(discFixture(t, fixture), &d); err != nil {
		t.Fatal(err)
	}
	var hit []string
	for _, r := range d.List {
		if r["sj_div"] == sj && r["account_id"] == id {
			hit = append(hit, r[field])
		}
	}
	if len(hit) != 1 {
		t.Fatalf("%s %s %s: %d rows", fixture, sj, id, len(hit))
	}
	return hit[0]
}

func dartParseFixture(t *testing.T, fixture, corp string, year int, reprt string) DiscReport {
	t.Helper()
	r, err := parseDartFinancials(discFixture(t, fixture), corp, year, reprt, testObservedAt)
	if err != nil {
		t.Fatalf("%s: %v", fixture, err)
	}
	return r
}

func ratOf(t *testing.T, s string) *big.Rat {
	t.Helper()
	r, ok := new(big.Rat).SetString(s)
	if !ok {
		t.Fatalf("not a number: %q", s)
	}
	return r
}

// 삼성 2026: Q1 · H1 · Q3 누적을 기존 환원으로 분기 단독으로 바꾼 값 = 각 보고서의 thstrm_amount(3개월).
// 그리고 Q3 누적(thstrm_add_amount) = 세 보고서 thstrm_amount 의 합 — 「add = 회계연도 첫날부터 누적, amount = 그 분기 3개월」.
func TestDartQuarterlyCumulativeReducesToThreeMonthAmounts(t *testing.T) {
	type rep struct {
		q       int
		fixture string
		reprt   string
	}
	reps := []rep{{1, "dart-09-fnltt-samsung-2026-11013.json", dartReprtQ1}, {2, "dart-10-fnltt-samsung-2026-11012.json", dartReprtH1}, {3, "dart-04-fnltt-samsung-2026-11014.json", dartReprtQ3}}
	var reports []ValReport
	for _, r := range reps {
		reports = append(reports, dartParseFixture(t, r.fixture, dartSamsungCorp, 2026, r.reprt).Report)
	}
	vr, err := valNewReader(reports)
	if err != nil {
		t.Fatal(err)
	}
	items := []struct {
		it valItem
		id string
	}{{valItemRevenue, "ifrs-full_Revenue"}, {valItemOperating, "dart_OperatingIncomeLoss"}, {valItemNetIncome, "ifrs-full_ProfitLossAttributableToOwnersOfParent"}}
	for _, x := range items {
		sum := new(big.Rat)
		for _, r := range reps {
			got, err := vr.quarter(2026, r.q, x.it)
			if err != nil || got == nil {
				t.Fatalf("%s Q%d: %v %v", x.id, r.q, got, err)
			}
			want := ratOf(t, dartRawAmount(t, r.fixture, "IS", x.id, "thstrm_amount"))
			if got.Cmp(want) != 0 {
				t.Errorf("%s Q%d standalone = %s, want thstrm_amount %s", x.id, r.q, got.RatString(), want.RatString())
			}
			sum.Add(sum, want)
		}
		q3add := ratOf(t, dartRawAmount(t, reps[2].fixture, "IS", x.id, "thstrm_add_amount"))
		if sum.Cmp(q3add) != 0 {
			t.Errorf("%s: Σ thstrm_amount %s ≠ Q3 thstrm_add_amount %s", x.id, sum.RatString(), q3add.RatString())
		}
	}
	// 재무상태표는 기말 thstrm_amount(1분기 · 반기도).
	for _, r := range reps[:2] {
		v := dartParseFixture(t, r.fixture, dartSamsungCorp, 2026, r.reprt).Report
		if want := dartRawAmount(t, r.fixture, "BS", "ifrs-full_EquityAttributableToOwnersOfParent", "thstrm_amount"); valStr(v.EquityOwners) != want {
			t.Errorf("%s equity = %s, want %s", r.reprt, valStr(v.EquityOwners), want)
		}
		if v.Kind != map[string]string{dartReprtQ1: ValKindQ1, dartReprtH1: ValKindH1}[r.reprt] || v.FiscalYear != 2026 {
			t.Errorf("%s kind/year = %s/%d", r.reprt, v.Kind, v.FiscalYear)
		}
	}
}

// KB금융(금융업) 1분기 · 반기: 11011 과 같은 처리 — IS 없음 → CIS, 영업이익은 ifrs-full_ProfitLossFromOperatingActivities,
// 매출 · 유동 · 재고는 적용 불가(account_absent). Q2 단독 = H1 누적 − Q1 누적 = 반기 thstrm_amount.
func TestDartQuarterlyKBFinancialSameTreatment(t *testing.T) {
	want := []string{"current_assets: account_absent", "current_liabilities: account_absent", "inventories: account_absent", "revenue: account_absent"}
	q1 := dartParseFixture(t, "dart-11-fnltt-kb-2026-11013.json", dartKBCorp, 2026, dartReprtQ1)
	h1 := dartParseFixture(t, "dart-12-fnltt-kb-2026-11012.json", dartKBCorp, 2026, dartReprtH1)
	for _, r := range []DiscReport{q1, h1} {
		if !slices.Equal(r.Missing, want) || r.Report.OperatingIncome == nil || r.Report.NetIncomeOwners == nil || r.Report.EquityOwners == nil || r.Report.TotalLiabilities == nil {
			t.Fatalf("%s: missing %v report %+v", r.Report.Kind, r.Missing, r.Report)
		}
	}
	vr, err := valNewReader([]ValReport{q1.Report, h1.Report})
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range []struct {
		it valItem
		id string
	}{{valItemOperating, "ifrs-full_ProfitLossFromOperatingActivities"}, {valItemNetIncome, "ifrs-full_ProfitLossAttributableToOwnersOfParent"}} {
		got, err := vr.quarter(2026, 2, x.it)
		w := ratOf(t, dartRawAmount(t, "dart-12-fnltt-kb-2026-11012.json", "CIS", x.id, "thstrm_amount"))
		if err != nil || got == nil || got.Cmp(w) != 0 {
			t.Errorf("KB %s Q2 = %v %v, want %s", x.id, got, err, w.RatString())
		}
		q1v := ratOf(t, dartRawAmount(t, "dart-11-fnltt-kb-2026-11013.json", "CIS", x.id, "thstrm_amount"))
		if g, _ := vr.quarter(2026, 1, x.it); g == nil || g.Cmp(q1v) != 0 {
			t.Errorf("KB %s Q1 = %v, want %s", x.id, g, q1v.RatString())
		}
	}
}

// 013(데이터 없음) · 행 중복 · 금액 모양 밖은 보고서 코드와 무관하게 같은 판정 — 11014 와 1분기 · 반기가 갈리지 않음.
func TestDartQuarterlyEdgeVerdictsMatchQ3(t *testing.T) {
	for _, reprt := range []string{dartReprtQ1, dartReprtH1, dartReprtQ3} {
		row := func(m map[string]string) map[string]string {
			m["reprt_code"], m["bsns_year"] = reprt, "2026"
			return m
		}
		// 013: 그 요청만 확인 불가(dart_status), 걸쇠 없음.
		f := newDiscFake(t)
		f.route(dartHost+"/api/fnlttSinglAcntAll.json", discFakeRoute{body: []byte(`{"status":"013","message":"조회된 데이타가 없습니다."}`)})
		c := newTestDiscClient(t, f, 5, 5)
		if _, err := c.dartFinancials(context.Background(), dartSamsungCorp, 2026, reprt, testObservedAt); discReason(t, err) != discReasonDartStatus || c.dart.stopped != "" {
			t.Errorf("%s 013: %v latch %q", reprt, err, c.dart.stopped)
		}
		// 행 중복 → 결측(duplicate_account_id).
		dup := dartSynthAcnt(t,
			row(map[string]string{"sj_div": "IS", "account_id": "ifrs-full_Revenue", "thstrm_amount": "1", "thstrm_add_amount": "2"}),
			row(map[string]string{"sj_div": "IS", "account_id": "ifrs-full_Revenue", "thstrm_amount": "1", "thstrm_add_amount": "2"}))
		r, err := parseDartFinancials(dup, dartSamsungCorp, 2026, reprt, testObservedAt)
		if err != nil || r.Report.Revenue != nil || !slices.Contains(r.Missing, "revenue: duplicate_account_id") {
			t.Errorf("%s dup: %+v %v", reprt, r, err)
		}
		// 누적 금액 모양 밖 → 오류.
		bad := dartSynthAcnt(t, row(map[string]string{"sj_div": "IS", "account_id": "ifrs-full_Revenue", "thstrm_amount": "1", "thstrm_add_amount": "1,000"}))
		if _, err := parseDartFinancials(bad, dartSamsungCorp, 2026, reprt, testObservedAt); err == nil {
			t.Errorf("%s: bad cumulative shape accepted", reprt)
		}
		// 누적 금액 필드 자체가 없으면 확인 불가(unmeasured) — 3개월 값으로 대신하지 않음.
		noAdd := dartSynthAcnt(t, row(map[string]string{"sj_div": "IS", "account_id": "ifrs-full_Revenue", "thstrm_amount": "1"}))
		if _, err := parseDartFinancials(noAdd, dartSamsungCorp, 2026, reprt, testObservedAt); err == nil {
			t.Errorf("%s: missing thstrm_add_amount accepted", reprt)
		}
		// 누적이 3개월과 다르면 누적을 씀(합성) — 1분기도 누적 칸을 읽음.
		diff := dartSynthAcnt(t, row(map[string]string{"sj_div": "IS", "account_id": "ifrs-full_Revenue", "thstrm_amount": "1", "thstrm_add_amount": "7"}))
		if r, err := parseDartFinancials(diff, dartSamsungCorp, 2026, reprt, testObservedAt); err != nil || valStr(r.Report.Revenue) != "7" {
			t.Errorf("%s: revenue %s %v, want cumulative 7", reprt, valStr(r.Report.Revenue), err)
		}
	}
}
