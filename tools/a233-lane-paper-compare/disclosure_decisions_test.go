package main

// disclosure_decisions_test.go 는 사람 결정 D10 43~46(2026-12-07 다섯째 답 3~6번)을 고정함 — 실호출 0, 표본 원문 · 합성 본문만.
// 43 KR 주식수: 유통 → 없으면 발행으로 「대체」 표시 → 둘 다 없으면 결측.
// 44 주당 배당: 3년 이력 없음 = 0(근거 no_dividend_3y), 이력 있는데 값만 빔 = 결측. 근거 없는 0 은 없음.
// 45 전환사채: 대괄호 머리를 뗀 이름이 「전환사채권발행결정」을 포함하지만 정확히 같지 않으면 그 종목 CB 항목 보류(접수번호만).
// 46 판정일: US 는 실행 시각의 America/New_York 날짜, KR 은 Asia/Seoul 날짜. 접수일 ≤ 판정일(당일 포함).

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

// ---- 43 KR 주식수 ----

func TestDartValSharesSubstitution(t *testing.T) {
	p := func(s string) *string { return &s }
	base := DartShares{FilingID: "20260310002820", Period: "2025-12-31"}
	cases := []struct {
		name                string
		issued, outstanding *string
		value, basis, miss  string
	}{
		{"outstanding", p("5919637922"), p("5827808935"), "5827808935", DartSharesBasisOutstanding, ""},
		{"substitute_issued", p("5919637922"), nil, "5919637922", DartSharesBasisIssuedSubstitute, ""},
		{"both_absent", nil, nil, "", "", DartSharesMissing},
		// 수리 3(a235 사람 조건 「값이 없거나 0이면 결측」을 KR 주식수로 넓힘 — Manager 해석): 0 은 "-" 와 같게.
		{"outstanding_zero_substitute", p("5919637922"), p("0"), "5919637922", DartSharesBasisIssuedSubstitute, ""},
		{"outstanding_zero_issued_zero", p("0"), p("0"), "", "", DartSharesMissing},
		{"outstanding_zero_issued_dash", nil, p("0"), "", "", DartSharesMissing},
		{"outstanding_dash_issued_zero", p("000"), nil, "", "", DartSharesMissing},
	}
	for _, tc := range cases {
		s := base
		s.Issued, s.Outstanding = tc.issued, tc.outstanding
		got := dartValShares(s, testObservedAt)
		if tc.value == "" {
			if got.Shares != nil || got.Basis != "" || got.Missing != tc.miss {
				t.Fatalf("%s: %+v, want missing %q and no value (never 0)", tc.name, got, tc.miss)
			}
			continue
		}
		want := ValFact{Name: "shares", Value: tc.value, Unit: "shares", FilingID: base.FilingID, Period: base.Period, ObservedAt: testObservedAt}
		if got.Shares == nil || *got.Shares != want || got.Basis != tc.basis || got.Missing != "" {
			t.Fatalf("%s: %+v, want %+v basis %q", tc.name, got, want, tc.basis)
		}
	}
	// 「대체」 표시는 JSON 키로도 나감(리포트 문구는 로트 1b 몫).
	s := base
	s.Issued = p("10")
	b, _ := json.Marshal(dartValShares(s, testObservedAt))
	var m map[string]any
	if json.Unmarshal(b, &m) != nil || m["shares_basis"] != DartSharesBasisIssuedSubstitute {
		t.Fatalf("json = %s", b)
	}
	// 표본(삼성 dart-07): 유통주식수가 있으므로 대체 아님.
	sam, err := parseDartShares(discFixture(t, "dart-07-stocktotqy-samsung-2025.json"), "00126380")
	if err != nil {
		t.Fatal(err)
	}
	if got := dartValShares(sam, testObservedAt); got.Shares == nil || got.Shares.Value != "5827808935" || got.Basis != DartSharesBasisOutstanding {
		t.Fatalf("samsung = %+v", got)
	}
}

// ---- 44 주당 배당 ----

func dartAlotBody(t *testing.T, th, fr, lw string) []byte {
	t.Helper()
	b, err := json.Marshal(map[string]any{"status": "000", "list": []map[string]string{{
		"rcept_no": "20260310002820", "corp_code": "00126380", "se": "주당 현금배당금(원)", "stock_knd": "보통주",
		"thstrm": th, "frmtrm": fr, "lwfr": lw, "stlm_dt": "2025-12-31"}}})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// dpsInvariant 는 「근거 없는 0 · 근거 없는 값」이 없음을 확인함: 값이 있으면 근거가 있고 결측 사유가 없음, 0 은 근거 no_dividend_3y 이거나 원문 그대로의 0.
func dpsInvariant(t *testing.T, name string, d DiscDPS) {
	t.Helper()
	if d.DPS != nil && (d.DPSBasis == "" || d.DPSReason != "") {
		t.Fatalf("%s: value without basis or with reason: %+v", name, d)
	}
	if d.DPS == nil && (d.DPSBasis != "" || d.DPSReason == "") {
		t.Fatalf("%s: missing without reason or with basis: %+v", name, d)
	}
}

func TestDartDPSThreeYearRule(t *testing.T) {
	cases := []struct {
		name, th, fr, lw string
		value, basis     string
		reason           string
	}{
		{"reported", "1,668", "1,446", "1,444", "1668", DPSBasisReported, ""},
		{"no_dividend_3y", "-", "-", "-", "0", DPSBasisNoDividend3y, ""},
		{"dash_prev_history", "-", "1,446", "-", "", "", dartDPSDashWithHistory},
		{"dash_lwfr_history", "-", "-", "1,444", "", "", dartDPSDashWithHistory},
		{"reported_after_gap", "500", "-", "-", "500", DPSBasisReported, ""},
	}
	for _, tc := range cases {
		d, err := parseDartDPS(dartAlotBody(t, tc.th, tc.fr, tc.lw), "00126380", testObservedAt)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		dpsInvariant(t, tc.name, d)
		if tc.value == "" {
			if d.DPS != nil || d.DPSReason != tc.reason {
				t.Fatalf("%s: %+v, want missing %q", tc.name, d, tc.reason)
			}
			continue
		}
		want := ValFact{Name: "dps", Value: tc.value, Unit: "KRW", FilingID: "20260310002820", Period: "2025-12-31", ObservedAt: testObservedAt}
		if d.DPS == nil || *d.DPS != want || d.DPSBasis != tc.basis {
			t.Fatalf("%s: %+v, want %+v basis %q", tc.name, d, want, tc.basis)
		}
	}
	// 세 칸 중 하나라도 모양 밖(쉼표 숫자도 "-" 도 아님)이면 오류 — 당기 값이 멀쩡해도.
	for _, bad := range [][3]string{{"1,668", "1446", "1,444"}, {"1,668", "1,446", ""}, {"-", "x", "-"}, {"-", "-", "0.5"}} {
		if d, err := parseDartDPS(dartAlotBody(t, bad[0], bad[1], bad[2]), "00126380", testObservedAt); err == nil {
			t.Errorf("cells %v accepted: %+v", bad, d)
		}
	}
}

// US: 판정일 이전 최근 3개 회계연도 10-K 어디에도 배당 값이 없으면 0, 3년 안에 이력이 있는데 최근 10-K 만 비면 결측, 3년치 미만이면 결측.
func TestEdgarDPSThreeYearRule(t *testing.T) {
	const rev = "RevenueFromContractWithCustomerExcludingAssessedTax"
	tenK := func(fy int, accn, filed string) map[string]any {
		return edgarFact(time.Date(fy, 1, 1, 0, 0, 0, 0, time.UTC).Format("2006-01-02"), time.Date(fy, 12, 31, 0, 0, 0, 0, time.UTC).Format("2006-01-02"), 5, accn, fy, "FY", "10-K", filed)
	}
	// dpsFact 는 기간 연도 period 의 배당 사실임. fy 는 접수 문서의 회계연도(비교 기간 사실도 문서의 fy 를 씀 — 표본).
	dpsFact := func(period, fy int, accn, filed string) map[string]any {
		return edgarFact(time.Date(period, 1, 1, 0, 0, 0, 0, time.UTC).Format("2006-01-02"), time.Date(period, 12, 31, 0, 0, 0, 0, time.UTC).Format("2006-01-02"), json.Number("0.25"), accn, fy, "FY", "10-K", filed)
	}
	body := func(revs, dps []map[string]any) []byte {
		b, err := json.Marshal(map[string]any{"cik": aaplCIK, "facts": map[string]any{"us-gaap": map[string]any{
			rev:             map[string]any{"units": map[string]any{"USD": revs}},
			edgarDPSConcept: map[string]any{"units": map[string]any{"USD/shares": dps}},
		}}})
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	k23, k24, k25 := tenK(2023, "0000000001-24-000001", "2024-02-01"), tenK(2024, "0000000001-25-000001", "2025-02-01"), tenK(2025, "0000000001-26-000001", "2026-02-01")
	cases := []struct {
		name   string
		revs   []map[string]any
		dps    []map[string]any
		value  string
		basis  string
		reason string
	}{
		{"no_dividend_3y", []map[string]any{k23, k24, k25}, nil, "0", DPSBasisNoDividend3y, ""},
		{"reported", []map[string]any{k23, k24, k25}, []map[string]any{dpsFact(2025, 2025, "0000000001-26-000001", "2026-02-01")}, "0.25", DPSBasisReported, ""},
		{"history_2y_ago", []map[string]any{k23, k24, k25}, []map[string]any{dpsFact(2023, 2023, "0000000001-24-000001", "2024-02-01")}, "", "", edgarDPSAbsentWithHistory},
		{"history_prior_period_in_latest", []map[string]any{k23, k24, k25}, []map[string]any{dpsFact(2024, 2025, "0000000001-26-000001", "2026-02-01")}, "", "", edgarDPSAbsentWithHistory},
		{"latest_bad_duration", []map[string]any{k23, k24, k25}, []map[string]any{edgarFact("2025-10-01", "2025-12-31", json.Number("0.25"), "0000000001-26-000001", 2025, "FY", "10-K", "2026-02-01")}, "", "", "dps_duration_mismatch"},
		// 수리 1(Manager 변이 u2): fy−1 을 두 10-K 가 주장하고 둘째(ks[0] 이 아닌 쪽)에만 배당 사실 → 이력 미증명(0 아님).
		{"fy1_claimed_twice_dps_in_second", []map[string]any{k23, k24, tenK(2024, "0000000001-25-000002", "2025-02-02"), k25},
			[]map[string]any{dpsFact(2024, 2024, "0000000001-25-000002", "2025-02-02")}, "", "", edgarDPSHistoryShort},
		{"short_history", []map[string]any{k24, k25}, nil, "", "", edgarDPSHistoryShort},
		{"year_gap", []map[string]any{tenK(2022, "0000000001-23-000001", "2023-02-01"), k24, k25}, nil, "", "", edgarDPSHistoryShort},
		{"no_annual", nil, nil, "", "", "dps_no_annual_report"},
	}
	for _, tc := range cases {
		ef, err := parseEdgarFacts(body(tc.revs, tc.dps), aaplCIK, "2026-12-07", testObservedAt)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		dpsInvariant(t, tc.name, ef.DiscDPS)
		if tc.value == "" {
			if ef.DPS != nil || ef.DPSReason != tc.reason {
				t.Fatalf("%s: %+v, want missing %q", tc.name, ef.DiscDPS, tc.reason)
			}
			continue
		}
		if ef.DPS == nil || ef.DPS.Value != tc.value || ef.DPSBasis != tc.basis || ef.DPS.FilingID != "0000000001-26-000001" {
			t.Fatalf("%s: %+v, want %s basis %q", tc.name, ef.DiscDPS, tc.value, tc.basis)
		}
	}
	// 표본(AAPL): 최근 10-K 값이 있으므로 reported.
	ef, err := parseEdgarFacts(discFixture(t, "edgar-03-companyfacts-aapl-excerpt.json"), aaplCIK, "2026-12-07", testObservedAt)
	if err != nil || ef.DPS == nil || ef.DPSBasis != DPSBasisReported {
		t.Fatalf("aapl = %+v %v", ef.DiscDPS, err)
	}
	dpsInvariant(t, "aapl", ef.DiscDPS)
}

// ---- 45 전환사채 보류 ----

func TestDartCBHeldWhenContainsButNotExact(t *testing.T) {
	row := func(stock, name, no string) DartListRow {
		return DartListRow{CorpCode: "00000001", StockCode: stock, ReportName: name, RceptNo: no, RceptDt: "20261201"}
	}
	got := newDartCBList()
	addConvertibleBonds(got, []DartListRow{
		row("000001", "주요사항보고서(전환사채권발행결정)", "20261201000001"),       // 정확 → 발행
		row("000002", "[기재정정]주요사항보고서(전환사채권발행결정)", "20261201000002"), // 머리 뗀 뒤 정확 → 발행
		row("000003", "주요사항보고서(전환사채권발행결정) ", "20261201000003"),      // 포함 · 다름 → 보류
		row("000004", "주요사항보고서(전환사채권발행결정)[기재정정]", "20261201000004"), // 포함 · 다름 → 보류
		row("000005", "[기재정정 주요사항보고서(전환사채권발행결정)", "20261201000005"), // 닫히지 않은 머리 → 보류
		row("000006", "주요사항보고서(자기전환사채만기전취득결정)", "20261201000006"),   // 다른 공시 → 무시
		row("", "주요사항보고서(전환사채권발행결정)(비상장)", "20261201000007"),        // 비상장 → 무시
		row("000001", "전환사채권발행결정", "20261201000008"),                // 같은 종목에 보류도 → 보류 목록에
	})
	if len(got.Filings["000001"]) != 1 || len(got.Filings["000002"]) != 1 || len(got.Filings) != 2 {
		t.Fatalf("filings = %v", got.Filings)
	}
	wantHeld := map[string][]string{"000001": {"20261201000008"}, "000003": {"20261201000003"}, "000004": {"20261201000004"}, "000005": {"20261201000005"}}
	if len(got.Held) != len(wantHeld) {
		t.Fatalf("held = %v", got.Held)
	}
	for k, v := range wantHeld {
		if !slices.Equal(got.Held[k], v) {
			t.Fatalf("held[%s] = %v, want %v", k, got.Held[k], v)
		}
	}
	// 보류 사유에는 접수번호만 — 공시 이름 원문은 싣지 않음.
	b, _ := json.Marshal(got)
	if s := string(b); containsAny(s, "전환사채", "기재정정") {
		t.Fatalf("report name leaked: %s", s)
	}
	// 표본(dart-08 1쪽): 포함 · 다름이 없으면 보류 0, 발행 13건 그대로.
	p, err := parseDartListPage(discFixture(t, "dart-08-list-b-page1.json"), 1)
	if err != nil {
		t.Fatal(err)
	}
	s := newDartCBList()
	addConvertibleBonds(s, p.Rows)
	n := 0
	for _, fs := range s.Filings {
		n += len(fs)
	}
	if n != 13 || len(s.Held) != 0 {
		t.Fatalf("sample = %d filings, held %v", n, s.Held)
	}
}

func TestDartConvertibleBondsReturnsHeld(t *testing.T) {
	f := newDiscFake(t)
	b, _ := json.Marshal(map[string]any{"status": "000", "page_no": 1, "page_count": 100, "total_count": 1, "total_page": 1,
		"list": []map[string]string{{"corp_code": "00000001", "stock_code": "000009", "report_nm": "주요사항보고서(전환사채권발행결정)(정정)", "rcept_no": "20261201000009", "rcept_dt": "20261201"}}})
	f.route(dartHost+"/api/list.json", discFakeRoute{body: b})
	got, err := newTestDiscClient(t, f, 5, 5).dartConvertibleBonds(context.Background(), "20261123", "20261207")
	if err != nil || len(got.Filings) != 0 || !slices.Equal(got.Held["000009"], []string{"20261201000009"}) {
		t.Fatalf("cb = %+v %v", got, err)
	}
}

func containsAny(s string, subs ...string) bool {
	return slices.ContainsFunc(subs, func(x string) bool { return strings.Contains(s, x) })
}

// ---- 46 판정일 ----

func TestDisclosureAsOfDate(t *testing.T) {
	kst := time.FixedZone("KST", 9*3600)
	cases := []struct {
		name   string
		now    time.Time
		us, kr string
	}{
		{"est_2030kst", time.Date(2026, 1, 15, 20, 30, 0, 0, kst), "2026-01-15", "2026-01-15"}, // EST: ET 06:30
		{"edt_2030kst", time.Date(2026, 7, 15, 20, 30, 0, 0, kst), "2026-07-15", "2026-07-15"}, // EDT: ET 07:30
		{"est_0030kst", time.Date(2026, 1, 16, 0, 30, 0, 0, kst), "2026-01-15", "2026-01-16"},  // EST: ET 전날 10:30
		{"edt_0030kst", time.Date(2026, 7, 16, 0, 30, 0, 0, kst), "2026-07-15", "2026-07-16"},  // EDT: ET 전날 11:30
		{"est_1330kst", time.Date(2026, 1, 16, 13, 30, 0, 0, kst), "2026-01-15", "2026-01-16"}, // EST: ET 전날 23:30
		{"edt_1330kst", time.Date(2026, 7, 16, 13, 30, 0, 0, kst), "2026-07-16", "2026-07-16"}, // EDT: ET 당일 00:30 — 서머타임이 날짜를 가름
	}
	for _, tc := range cases {
		us, err := disclosureAsOf(discGroupEDGAR, tc.now)
		if err != nil || us != tc.us {
			t.Errorf("%s us = %q %v, want %q", tc.name, us, err, tc.us)
		}
		kr, err := disclosureAsOf(discGroupDART, tc.now)
		if err != nil || kr != tc.kr {
			t.Errorf("%s kr = %q %v, want %q", tc.name, kr, err, tc.kr)
		}
	}
	if _, err := disclosureAsOf("other", time.Now()); err == nil {
		t.Error("unknown group accepted")
	}
}

// 접수일 ≤ 판정일(당일 포함): 판정일 당일 접수된 10-K 는 쓰고, 하루 전 판정일이면 안 씀.
func TestEdgarFactsFiledOnAsOfIncluded(t *testing.T) {
	const rev = "RevenueFromContractWithCustomerExcludingAssessedTax"
	body := edgarSynthFacts(t, rev, "USD", edgarFact("2025-01-01", "2025-12-31", 5, "0000000001-26-000001", 2025, "FY", "10-K", "2026-02-01"))
	on, err := parseEdgarFacts(body, aaplCIK, "2026-02-01", testObservedAt)
	if err != nil || len(on.Reports) != 1 {
		t.Fatalf("filed on as-of = %+v %v", on, err)
	}
	before, err := parseEdgarFacts(body, aaplCIK, "2026-01-31", testObservedAt)
	if err != nil || len(before.Reports) != 0 {
		t.Fatalf("filed after as-of = %+v %v", before, err)
	}
}

// Form 4 도 당일 포함: 판정일 2026-12-07 당일 접수분을 읽음(다음 날 접수분은 안 읽음).
func TestEdgarForm4FiledOnAsOfIncluded(t *testing.T) {
	on := EdgarFiling{Accession: "0000320193-26-000911", FilingDate: "2026-12-07", Form: "4", PrimaryDocument: "xslF345X06/form4.xml"}
	next := EdgarFiling{Accession: "0000320193-26-000912", FilingDate: "2026-12-08", Form: "4", PrimaryDocument: "xslF345X06/form4.xml"}
	f := newDiscFake(t)
	var onPath string
	for _, fl := range []EdgarFiling{on, next} {
		p, err := edgarForm4Path(aaplCIK, fl)
		if err != nil {
			t.Fatal(err)
		}
		if fl == on {
			onPath = p
		}
		f.route(edgarWWWHost+p, discFakeRoute{body: discFixture(t, "edgar-04-form4-aapl.xml")})
	}
	c := newTestDiscClient(t, f, 5, 50)
	in, err := c.edgarForm4Input(context.Background(), "AAPL", aaplCIK, EdgarSubmissions{Filings: []EdgarFiling{on, next}}, "2026-12-07")
	var paths []string
	for _, r := range f.requests() {
		paths = append(paths, r.Path)
	}
	if err != nil || !in.Responded || !slices.Equal(paths, []string{onPath}) {
		t.Fatalf("input = %+v err %v paths %v", in, err, paths)
	}
}

// 수리 2(사람 원문 「무배당과 정보없음은 다릅니다」): 무배당 0 은 배당 증거 개념 목록 어디에도 세 10-K 접수번호의
// **0 이 아닌** 사실이 없을 때만. 하나라도 있으면 결측. 주당 값은 여전히 …Declared 에서만 읽음.
func TestEdgarDPSDividendEvidenceConcepts(t *testing.T) {
	const rev = "RevenueFromContractWithCustomerExcludingAssessedTax"
	type cf struct {
		concept, unit string
		facts         []map[string]any
	}
	accn := map[int]string{2023: "0000000001-24-000001", 2024: "0000000001-25-000001", 2025: "0000000001-26-000001"}
	filed := map[int]string{2023: "2024-02-01", 2024: "2025-02-01", 2025: "2026-02-01"}
	fact := func(fy int, val any) map[string]any {
		return edgarFact(fmt.Sprintf("%d-01-01", fy), fmt.Sprintf("%d-12-31", fy), val, accn[fy], fy, "FY", "10-K", filed[fy])
	}
	body := func(extra ...cf) []byte {
		g := map[string]any{rev: map[string]any{"units": map[string]any{"USD": []map[string]any{fact(2023, 5), fact(2024, 5), fact(2025, 5)}}}}
		for _, e := range extra {
			g[e.concept] = map[string]any{"units": map[string]any{e.unit: e.facts}}
		}
		b, err := json.Marshal(map[string]any{"cik": aaplCIK, "facts": map[string]any{"us-gaap": g}})
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	cases := []struct {
		name   string
		body   []byte
		value  string
		reason string
	}{
		{"payments_positive", body(cf{"PaymentsOfDividends", "USD", []map[string]any{fact(2024, 15000000000)}}), "", edgarDPSAbsentWithHistory},
		{"cash_paid_per_share", body(cf{"CommonStockDividendsPerShareCashPaid", "USD/shares", []map[string]any{fact(2023, json.Number("0.25"))}}), "", edgarDPSAbsentWithHistory},
		{"dividends_common_cash", body(cf{"DividendsCommonStockCash", "USD", []map[string]any{fact(2025, 7)}}), "", edgarDPSAbsentWithHistory},
		{"none", body(), "0", ""},
		{"all_zero", body(cf{"PaymentsOfDividends", "USD", []map[string]any{fact(2024, 0), fact(2025, json.Number("0.00"))}},
			cf{"Dividends", "USD", []map[string]any{fact(2023, 0)}}), "0", ""},
		{"outside_list_only", body(cf{"InvestmentIncomeInterestAndDividend", "USD", []map[string]any{fact(2025, 99)}}), "0", ""},
		{"positive_outside_three", body(cf{"PaymentsOfDividends", "USD", []map[string]any{edgarFact("2021-01-01", "2021-12-31", 9, "0000000001-22-000001", 2021, "FY", "10-K", "2022-02-01")}}), "0", ""},
	}
	for _, tc := range cases {
		ef, err := parseEdgarFacts(tc.body, aaplCIK, "2026-12-07", testObservedAt)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		dpsInvariant(t, tc.name, ef.DiscDPS)
		if tc.value == "" {
			if ef.DPS != nil || ef.DPSReason != tc.reason {
				t.Fatalf("%s: %+v, want missing %q", tc.name, ef.DiscDPS, tc.reason)
			}
			continue
		}
		if ef.DPS == nil || ef.DPS.Value != "0" || ef.DPSBasis != DPSBasisNoDividend3y {
			t.Fatalf("%s: %+v, want 0 no_dividend_3y", tc.name, ef.DiscDPS)
		}
	}
	// 목록은 Manager 해석의 리터럴 9개 — 빠지거나 늘면 여기서 드러남.
	want := []string{"CommonStockDividendsPerShareDeclared", "CommonStockDividendsPerShareCashPaid", "PaymentsOfDividends", "PaymentsOfDividendsCommonStock",
		"PaymentsOfOrdinaryDividends", "Dividends", "DividendsCommonStock", "DividendsCommonStockCash", "DividendsCash"}
	if !slices.Equal(edgarDividendEvidence, want) {
		t.Fatalf("evidence list = %v", edgarDividendEvidence)
	}
}
