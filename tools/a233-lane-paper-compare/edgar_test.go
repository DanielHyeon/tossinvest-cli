package main

// edgar_test.go 는 EDGAR 응답 해석기를 고정함(tasks 3.10 의 EDGAR 부분 · 3.6.3 의 배당 · Form 4 · 실적 8-K 입력 쪽).
// 성공 경로는 표본 원문 fixture(testdata/disclosure/edgar-*), 「합성」 이라고 적은 본문은 오류 · 경계 경로 전용임.

import (
	"context"
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"
)

const (
	aaplCIK = 320193
	jpmCIK  = 19617
)

func TestEdgarTickers(t *testing.T) {
	m, err := parseEdgarTickers(discFixture(t, "edgar-01-tickers-excerpt.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(m) != 4 || m["AAPL"] != aaplCIK || m["JPM"] != jpmCIK || m["NVDA"] != 1045810 {
		t.Fatalf("tickers = %v", m)
	}
	// 합성: 같은 티커가 둘이면 고르지 않고 응답 전체 오류. cik_str 이 문자열이면 표본 밖 모양.
	for name, body := range map[string]string{
		"dup":        `{"0":{"cik_str":1,"ticker":"AAA","title":"x"},"1":{"cik_str":2,"ticker":"AAA","title":"y"}}`,
		"cik_string": `{"0":{"cik_str":"1","ticker":"AAA","title":"x"}}`,
		"no_ticker":  `{"0":{"cik_str":1,"title":"x"}}`,
		"empty":      `{}`,
	} {
		if _, err := parseEdgarTickers([]byte(body)); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
}

func TestEdgarSubmissionsCoverage(t *testing.T) {
	s, err := parseEdgarSubmissions(discFixture(t, "edgar-02-submissions-aapl-excerpt.json"), aaplCIK)
	if err != nil {
		t.Fatal(err)
	}
	// recent 는 옛 쪽(files)의 마지막 날 다음 날부터를 덮음 — 옛 쪽은 읽지 않음.
	if len(s.Filings) != 152 || s.CoveredFrom != "2015-10-08" || s.OlderFiles != 1 {
		t.Fatalf("aapl = %d filings, covered from %s, older %d", len(s.Filings), s.CoveredFrom, s.OlderFiles)
	}
	j, err := parseEdgarSubmissions(discFixture(t, "edgar-05-submissions-jpm-excerpt.json"), jpmCIK)
	if err != nil || len(j.Filings) != 35 || j.CoveredFrom != "2025-12-05" || j.OlderFiles != 72 {
		t.Fatalf("jpm = %+v %v", j.CoveredFrom, err)
	}
	if _, err := parseEdgarSubmissions(discFixture(t, "edgar-02-submissions-aapl-excerpt.json"), jpmCIK); err == nil {
		t.Error("cik mismatch accepted")
	}
}

// 합성: 평행 배열 길이가 다르거나 recent 가 옛 쪽보다 앞 날짜를 담으면 스키마 오류.
func TestEdgarSubmissionsSchema(t *testing.T) {
	base := func(mut func(recent map[string]any, d map[string]any)) []byte {
		recent := map[string]any{"accessionNumber": []string{"0000320193-26-000001"}, "filingDate": []string{"2026-01-02"}, "reportDate": []string{"2026-01-01"},
			"form": []string{"8-K"}, "items": []string{"2.02"}, "primaryDocument": []string{"a.htm"}}
		d := map[string]any{"cik": "0000320193", "filings": map[string]any{"recent": recent, "files": []map[string]any{{"name": "x.json", "filingCount": 1, "filingFrom": "2000-01-01", "filingTo": "2025-12-31"}}}}
		mut(recent, d)
		b, _ := json.Marshal(d)
		return b
	}
	if _, err := parseEdgarSubmissions(base(func(map[string]any, map[string]any) {}), aaplCIK); err != nil {
		t.Fatalf("control: %v", err)
	}
	for name, mut := range map[string]func(map[string]any, map[string]any){
		"length":   func(r, _ map[string]any) { r["form"] = []string{"8-K", "4"} },
		"overlap":  func(r, _ map[string]any) { r["filingDate"] = []string{"2025-12-31"} },
		"accn":     func(r, _ map[string]any) { r["accessionNumber"] = []string{"000032019326000001"} },
		"date":     func(r, _ map[string]any) { r["filingDate"] = []string{"20260102"} },
		"cik_int":  func(_, d map[string]any) { d["cik"] = 320193 },
		"no_items": func(r, _ map[string]any) { delete(r, "items") },
	} {
		if _, err := parseEdgarSubmissions(base(mut), aaplCIK); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
}

// 실적 8-K: 항목 목록(쉼표)에 정확히 2.02 가 있는 8-K 만(8-K/A 제외 · 12.02 같은 부분 일치 제외).
func TestEdgarEarnings8K(t *testing.T) {
	s, err := parseEdgarSubmissions(discFixture(t, "edgar-02-submissions-aapl-excerpt.json"), aaplCIK)
	if err != nil {
		t.Fatal(err)
	}
	e := edgarEarnings8K(s)
	if len(e) != 46 || e[0].FilingDate != "2026-11-02" || e[len(e)-1].FilingDate != "2015-10-27" {
		t.Fatalf("earnings = %d first %+v", len(e), e[0])
	}
	synth := EdgarSubmissions{Filings: []EdgarFiling{
		{Form: "8-K", Items: "12.02"}, {Form: "8-K/A", Items: "2.02"}, {Form: "8-K", Items: "9.01,2.02"}, {Form: "10-Q", Items: "2.02"},
	}}
	if got := edgarEarnings8K(synth); len(got) != 1 || got[0].Items != "9.01,2.02" {
		t.Fatalf("synthetic earnings = %+v", got)
	}
}

func TestEdgarForm4Path(t *testing.T) {
	s, _ := parseEdgarSubmissions(discFixture(t, "edgar-02-submissions-aapl-excerpt.json"), aaplCIK)
	f := s.Filings[0]
	if f.Form != "4" || f.Accession != "0001140361-26-046868" {
		t.Fatalf("first filing = %+v", f)
	}
	if p, err := edgarForm4Path(aaplCIK, f); err != nil || p != "/Archives/edgar/data/320193/000114036126046868/form4.xml" {
		t.Fatalf("path = %q %v", p, err)
	}
	j, _ := parseEdgarSubmissions(discFixture(t, "edgar-05-submissions-jpm-excerpt.json"), jpmCIK)
	if p, err := edgarForm4Path(jpmCIK, j.Filings[1]); err != nil || p != "/Archives/edgar/data/19617/000122520826008974/doc4.xml" {
		t.Fatalf("jpm path = %q %v", p, err)
	}
	// 합성: xsl 변환 머리가 없거나 경로를 벗어나면 거절(표본은 전부 xslF345X06/…xml).
	for _, pd := range []string{"form4.xml", "xslF345X06/../x.xml", "xslF345X06/a/b.xml", "xslF345X06/form4.htm", "/xslF345X06/form4.xml"} {
		if _, err := edgarForm4Path(aaplCIK, EdgarFiling{Accession: f.Accession, Form: "4", PrimaryDocument: pd}); err == nil {
			t.Errorf("primary document %q accepted", pd)
		}
	}
}

func TestEdgarParseForm4(t *testing.T) {
	txs, err := parseForm4(discFixture(t, "edgar-04-form4-aapl.xml"), aaplCIK, "0001140361-26-046868")
	if err != nil {
		t.Fatal(err)
	}
	want := Form4Transaction{ReporterID: "0001780525", IsOfficer: true, Code: "S", Date: "2026-12-01", AccessionNumber: "0001140361-26-046868"}
	if len(txs) != 1 || txs[0] != want {
		t.Fatalf("aapl = %+v", txs)
	}
	// JPM: 불리언이 1 표기, isDirector 없음(→ false), 보유(nonDerivativeHolding) 2줄은 거래가 아님.
	txs, err = parseForm4(discFixture(t, "edgar-06-form4-jpm.xml"), jpmCIK, "0001225208-26-008974")
	if err != nil || len(txs) != 3 {
		t.Fatalf("jpm = %+v %v", txs, err)
	}
	for _, tx := range txs {
		if tx.ReporterID != "0001539649" || !tx.IsOfficer || tx.IsDirector || tx.IsTenPercentOwner || tx.Code != "G" || tx.Date != "2026-11-12" {
			t.Errorf("jpm tx = %+v", tx)
		}
	}
	// 합성: JPM 원문의 isOfficer 1 을 0 으로 — 0 표기는 false 이고 오류가 아님(표본 표기 1 · 0 의 짝).
	zero := strings.Replace(string(discFixture(t, "edgar-06-form4-jpm.xml")), "<isOfficer>1</isOfficer>", "<isOfficer>0</isOfficer>", 1)
	if txs, err := parseForm4([]byte(zero), jpmCIK, "a"); err != nil || len(txs) != 3 || txs[0].IsOfficer {
		t.Fatalf("jpm isOfficer 0 = %+v %v", txs, err)
	}
	if _, err := parseForm4(discFixture(t, "edgar-04-form4-aapl.xml"), jpmCIK, "x"); err == nil {
		t.Error("issuer cik mismatch accepted")
	}
}

// 합성: 표본 밖 모양(불리언 표기 · 보고자 둘 · 4/A · 날짜 · 코드)은 고르지 않고 오류.
func TestEdgarParseForm4Schema(t *testing.T) {
	orig := string(discFixture(t, "edgar-04-form4-aapl.xml"))
	if _, err := parseForm4([]byte(orig), aaplCIK, "a"); err != nil {
		t.Fatalf("control: %v", err)
	}
	owner := orig[strings.Index(orig, "<reportingOwner>") : strings.Index(orig, "</reportingOwner>")+len("</reportingOwner>")]
	for name, body := range map[string]string{
		"bool_yes":    strings.Replace(orig, "<isOfficer>true</isOfficer>", "<isOfficer>yes</isOfficer>", 1),
		"bool_spaced": strings.Replace(orig, "<isOfficer>true</isOfficer>", "<isOfficer> true</isOfficer>", 1),
		"two_owners":  strings.Replace(orig, owner, owner+owner, 1),
		"no_owner":    strings.Replace(orig, owner, "", 1),
		"doc_4a":      strings.Replace(orig, "<documentType>4</documentType>", "<documentType>4/A</documentType>", 1),
		"tx_date":     strings.Replace(orig, "<value>2026-12-01</value>", "<value>12/01/2026</value>", 1),
		"tx_code":     strings.Replace(orig, "<transactionCode>S</transactionCode>", "<transactionCode></transactionCode>", 1),
		"owner_cik":   strings.Replace(orig, "<rptOwnerCik>0001780525</rptOwnerCik>", "<rptOwnerCik></rptOwnerCik>", 1),
	} {
		if body == orig {
			t.Fatalf("%s: replacement did not apply", name)
		}
		if _, err := parseForm4([]byte(body), aaplCIK, "a"); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
}

// Form4Input: 창(판정일 −29일 ~ 판정일) 안에 접수된 Form 4 를 전부 읽어야 Responded. 하나라도 실패 · 덮지 못한 창이면 확인 불가.
func TestEdgarForm4Input(t *testing.T) {
	subs, err := parseEdgarSubmissions(discFixture(t, "edgar-02-submissions-aapl-excerpt.json"), aaplCIK)
	if err != nil {
		t.Fatal(err)
	}
	f := newDiscFake(t)
	for _, fl := range subs.Filings {
		if fl.Form == "4" {
			p, _ := edgarForm4Path(aaplCIK, fl)
			f.route(edgarWWWHost+p, discFakeRoute{body: discFixture(t, "edgar-04-form4-aapl.xml")}) // 합성 재사용: 다섯 경로에 같은 원문
		}
	}
	c := newTestDiscClient(t, f, 5, 50)
	in, err := c.edgarForm4Input(context.Background(), "AAPL", aaplCIK, subs, "2026-11-29")
	if err != nil || !in.Responded || len(in.Transactions) != 3 || len(f.requests()) != 3 { // 11-25 · 11-19 · 11-18 (12-03 · 11-30 은 판정일 뒤)
		t.Fatalf("input = %+v err %v requests %d", in, err, len(f.requests()))
	}
	// 같은 원문(거래일 2026-12-01)을 다섯 경로에 재사용했으므로 판정은 거래일이 판정일 안인 2026-12-07 로 함.
	c = newTestDiscClient(t, f, 5, 50)
	in, err = c.edgarForm4Input(context.Background(), "AAPL", aaplCIK, subs, "2026-12-07")
	if err != nil || !in.Responded || len(in.Transactions) != 5 {
		t.Fatalf("input 12-07 = %+v err %v", in, err)
	}
	if r, err := Form4Cluster(in, "2026-12-07"); err != nil || r.Status != Form4StatusOK || *r.Cluster {
		t.Fatalf("cluster = %+v %v", r, err)
	}
	// 한 건 500 → 전체 확인 불가(부분 목록으로 판정하지 않음).
	p, _ := edgarForm4Path(aaplCIK, subs.Filings[2])
	f.route(edgarWWWHost+p, discFakeRoute{status: 500})
	in, err = c.edgarForm4Input(context.Background(), "AAPL", aaplCIK, subs, "2026-12-07")
	if err == nil || in.Responded || in.Transactions != nil {
		t.Fatalf("partial failure = %+v %v", in, err)
	}
	if r, _ := Form4Cluster(in, "2026-12-07"); r.Status != Form4StatusUnavailable {
		t.Fatalf("cluster on failure = %+v", r)
	}
	// recent 가 창 시작을 못 덮으면(JPM — 옛 쪽 미독) 요청 없이 확인 불가.
	jsubs, _ := parseEdgarSubmissions(discFixture(t, "edgar-05-submissions-jpm-excerpt.json"), jpmCIK)
	f2 := newDiscFake(t)
	c2 := newTestDiscClient(t, f2, 5, 50)
	in, err = c2.edgarForm4Input(context.Background(), "JPM", jpmCIK, jsubs, "2025-12-20")
	if discReason(t, err) != discReasonCoverage || in.Responded || len(f2.requests()) != 0 {
		t.Fatalf("coverage gap = %+v %v", in, err)
	}
	// 창 안에 4/A(표본 원문 AAPL 에 1건 — 발췌 밖)가 있으면 해석하지 않고 확인 불가.
	amended := EdgarSubmissions{Filings: []EdgarFiling{{Accession: "0001140361-26-000001", FilingDate: "2026-12-01", Form: "4/A", PrimaryDocument: "xslF345X06/form4.xml"}}}
	if _, err := c2.edgarForm4Input(context.Background(), "AAPL", aaplCIK, amended, "2026-12-07"); discReason(t, err) != discReasonUnmeasured {
		t.Fatalf("4/A in window: %v", err)
	}
}

// companyfacts(AAPL): 10-K · 10-Q 만, 판정일까지 접수된 것만. 접수번호마다 기말 = 가장 늦은 end, 흐름은 그 end 에서 가장 이른 start(누적).
func TestEdgarFactsAAPL(t *testing.T) {
	ef, err := parseEdgarFacts(discFixture(t, "edgar-03-companyfacts-aapl-excerpt.json"), aaplCIK, "2026-12-07", testObservedAt)
	if err != nil {
		t.Fatal(err)
	}
	find := func(fy int, kind string) *DiscReport {
		for i := range ef.Reports {
			if ef.Reports[i].Report.FiscalYear == fy && ef.Reports[i].Report.Kind == kind {
				return &ef.Reports[i]
			}
		}
		return nil
	}
	fy := find(2026, ValKindFY)
	if fy == nil {
		t.Fatal("2026 FY absent")
	}
	v := fy.Report
	if v.FilingID != "0000320193-26-000026" || v.Currency != "USD" || valStr(v.Revenue) != "478834000000" || valStr(v.OperatingIncome) != "158063000000" ||
		valStr(v.NetIncomeOwners) != "132175000000" || valStr(v.EquityOwners) != "112093000000" || valStr(v.TotalLiabilities) != "292455000000" {
		t.Fatalf("2026 FY = %+v", v)
	}
	// 계약 변경(D10 53): 자본총계는 StockholdersEquity(1순위) — not_mapped 아님. 이 발췌에는 유동 개념이 없어 결측,
	// Inventory 접두 개념도 없어 재고는 0(근거 표시) — 발췌의 한계라 재고 · 유동 실모양은 edgar-03b(us_financial_test.go)에서 봄.
	if valStr(v.TotalEquity) != "112093000000" || fy.Basis["total_equity"] != "StockholdersEquity" ||
		!reflect.DeepEqual(fy.Missing, []string{"current_assets: concept_absent", "current_liabilities: concept_absent", "paid_in_capital: not_used_us"}) ||
		valStr(v.Inventories) != "0" || fy.Basis["inventories"] != edgarBasisNoInventory {
		t.Fatalf("total equity = %s missing %v basis %v", valStr(v.TotalEquity), fy.Missing, fy.Basis)
	}
	if h1 := find(2026, ValKindH1); h1 == nil || valStr(h1.Report.Revenue) != "254940000000" { // 3개월 111184000000 이 아님
		t.Fatalf("2026 H1 = %+v", h1)
	}
	if q3 := find(2026, ValKindQ3); q3 == nil || valStr(q3.Report.NetIncomeOwners) != "101464000000" {
		t.Fatalf("2026 Q3 = %+v", q3)
	}
	want := ValFact{Name: "dps", Value: "1.06", Unit: "USD", FilingID: "0000320193-26-000026", Period: "2026-09-26", ObservedAt: testObservedAt}
	if ef.DPS == nil || *ef.DPS != want {
		t.Fatalf("dps = %+v", ef.DPS)
	}
	// 판정일 전날(10-K 접수 2026-11-03 전): 2026 FY 없음, 배당은 직전 10-K(2025) 1.02.
	early, err := parseEdgarFacts(discFixture(t, "edgar-03-companyfacts-aapl-excerpt.json"), aaplCIK, "2026-11-02", testObservedAt)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range early.Reports {
		if r.Report.FilingID == "0000320193-26-000026" {
			t.Fatal("10-K filed after as-of used")
		}
	}
	if early.DPS == nil || early.DPS.Value != "1.02" || early.DPS.FilingID != "0000320193-25-000079" {
		t.Fatalf("early dps = %+v", early.DPS)
	}
	if _, err := parseEdgarFacts(discFixture(t, "edgar-03-companyfacts-aapl-excerpt.json"), jpmCIK, "2026-12-07", testObservedAt); err == nil {
		t.Error("cik mismatch accepted")
	}
}

// edgarSynthFacts 는 합성 companyfacts 본문임(오류 · 경계 경로 전용).
func edgarSynthFacts(t *testing.T, concept, unit string, facts ...map[string]any) []byte {
	t.Helper()
	b, err := json.Marshal(map[string]any{"cik": aaplCIK, "facts": map[string]any{"us-gaap": map[string]any{concept: map[string]any{"units": map[string]any{unit: facts}}}}})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func edgarFact(start, end string, val any, accn string, fy, fp any, form, filed string) map[string]any {
	f := map[string]any{"end": end, "val": val, "accn": accn, "fy": fy, "fp": fp, "form": form, "filed": filed}
	if start != "" {
		f["start"] = start
	}
	return f
}

// 합성: 값 표기 · 기간 길이 · 같은 (회계연도, 종류) 의 두 접수번호 · 10-K/A · fy null.
func TestEdgarFactsRules(t *testing.T) {
	const rev = "RevenueFromContractWithCustomerExcludingAssessedTax"
	parse := func(body []byte) (EdgarFacts, error) {
		return parseEdgarFacts(body, aaplCIK, "2026-12-07", testObservedAt)
	}
	// 지수 표기는 스키마 오류.
	if _, err := parse(edgarSynthFacts(t, rev, "USD", edgarFact("2025-01-01", "2025-12-31", json.Number("1e3"), "0000000001-26-000001", 2025, "FY", "10-K", "2026-02-01"))); err == nil {
		t.Error("exponent accepted")
	}
	// 연간 보고서인데 흐름 기간이 한 분기 길이면 결측(duration_mismatch).
	ef, err := parse(edgarSynthFacts(t, rev, "USD", edgarFact("2025-10-01", "2025-12-31", 5, "0000000001-26-000001", 2025, "FY", "10-K", "2026-02-01")))
	if err != nil || len(ef.Reports) != 1 || ef.Reports[0].Report.Revenue != nil || !slices.Contains(ef.Reports[0].Missing, "revenue: duration_mismatch") {
		t.Fatalf("duration = %+v %v", ef, err)
	}
	// 같은 (2025, FY) 를 두 접수번호가 주장하면 둘 다 버림.
	ef, err = parse(edgarSynthFacts(t, rev, "USD",
		edgarFact("2025-01-01", "2025-12-31", 5, "0000000001-26-000001", 2025, "FY", "10-K", "2026-02-01"),
		edgarFact("2025-01-01", "2025-12-31", 6, "0000000001-26-000002", 2025, "FY", "10-K", "2026-02-02")))
	if err != nil || len(ef.Reports) != 0 || len(ef.Notes) == 0 {
		t.Fatalf("duplicate fy = %+v %v", ef, err)
	}
	// 10-K/A · 8-K · fy null 은 보고서로 쓰지 않음.
	ef, err = parse(edgarSynthFacts(t, rev, "USD",
		edgarFact("2025-01-01", "2025-12-31", 5, "0000000001-26-000001", 2025, "FY", "10-K/A", "2026-02-01"),
		edgarFact("2025-01-01", "2025-12-31", 5, "0000000001-26-000002", nil, nil, "10-K", "2026-02-01"),
		edgarFact("2025-01-01", "2025-12-31", 5, "0000000001-26-000003", 2025, "FY", "8-K", "2026-02-01")))
	if err != nil || len(ef.Reports) != 0 {
		t.Fatalf("amendment / null fy = %+v %v", ef, err)
	}
	// 같은 기간 값이 둘이고 다르면 결측(value_conflict).
	ef, err = parse(edgarSynthFacts(t, rev, "USD",
		edgarFact("2025-01-01", "2025-12-31", 5, "0000000001-26-000001", 2025, "FY", "10-K", "2026-02-01"),
		edgarFact("2025-01-01", "2025-12-31", 7, "0000000001-26-000001", 2025, "FY", "10-K", "2026-02-01")))
	if err != nil || len(ef.Reports) != 1 || ef.Reports[0].Report.Revenue != nil || !slices.Contains(ef.Reports[0].Missing, "revenue: value_conflict") {
		t.Fatalf("conflict = %+v %v", ef, err)
	}
	// 한 접수번호 안에서 fy · fp · form · filed 가 갈리면 스키마 오류.
	if _, err := parse(edgarSynthFacts(t, rev, "USD",
		edgarFact("2025-01-01", "2025-12-31", 5, "0000000001-26-000001", 2025, "FY", "10-K", "2026-02-01"),
		edgarFact("2024-01-01", "2024-12-31", 5, "0000000001-26-000001", 2024, "FY", "10-K", "2026-02-01"))); err == nil {
		t.Error("inconsistent accession accepted")
	}
}

// 기존 채점 입력에 그대로 들어감 — 항목 2 · 3 은 채점됨. 항목 4(부채비율)는 자본총계 매핑(D10 53) 뒤 채점됨:
// 부채총계 ÷ StockholdersEquity = 292455000000 ÷ 112093000000(계약 변경 — 전에는 not_mapped 로 결측이었음).
func TestEdgarFactsFeedExistingScore(t *testing.T) {
	ef, err := parseEdgarFacts(discFixture(t, "edgar-03-companyfacts-aapl-excerpt.json"), aaplCIK, "2026-12-07", testObservedAt)
	if err != nil {
		t.Fatal(err)
	}
	var reports []ValReport
	for _, r := range ef.Reports {
		reports = append(reports, r.Report)
	}
	res, err := ScoreEvaluate(ScoreInput{Symbol: "AAPL", LatestFiscalYear: 2026, LatestQuarter: 4, Reports: reports, DPS: ef.DPS, ObservedPrice: "280"})
	if err != nil {
		t.Fatal(err)
	}
	byItem := map[int]ScoreItem{}
	for _, it := range res.Items {
		byItem[it.Item] = it
	}
	if byItem[2].Status != ScoreStatusScored || byItem[3].Status != ScoreStatusScored {
		t.Fatalf("items 2/3 = %+v %+v", byItem[2], byItem[3])
	}
	// 항목 4: 부채총계 ÷ 자본총계 = 292455/112093(≈ 261%, 2 × 112093 = 224186 < 292455) → 200% 초과라 0점. 재무 필터 · KSIC 를 거치지 않는 US 채점 경로임.
	if it := byItem[4]; it.Status != ScoreStatusScored || it.Values["debt_ratio"] != "292455/112093" || it.Points == nil || *it.Points != 0 {
		t.Fatalf("item 4 = %+v", it)
	}
	// 항목 6: 표본 DPS 1.06(Declared, reported) ÷ 관측가 280 = 106/28000 = 53/14000(≈ 0.38%) → 0 초과 2% 미만이라 1점.
	if ef.DPS == nil || ef.DPS.Value != "1.06" || ef.DPSBasis != DPSBasisReported {
		t.Fatalf("dps = %+v basis %q", ef.DPS, ef.DPSBasis)
	}
	if it := byItem[6]; it.Status != ScoreStatusScored || it.Values["dividend_yield"] != "53/14000" || it.Points == nil || *it.Points != 1 {
		t.Fatalf("item 6 = %+v", it)
	}
}

// 배당 달력: EDGAR 도 날짜 없음 → 미반영.
func TestEdgarDividendCalendarHasNoDate(t *testing.T) {
	ef, _ := parseEdgarFacts(discFixture(t, "edgar-03-companyfacts-aapl-excerpt.json"), aaplCIK, "2026-12-07", testObservedAt)
	e := dividendCalendarFromDisclosure("AAPL", discGroupEDGAR, ef.DPS)
	if e.Status != DivCalStatusUnknown || e.ExDate != "" || e.PerShare != nil || e.FilingID != "0000320193-26-000026" {
		t.Fatalf("entry = %+v", e)
	}
}

// 리뷰(testing specialist, 2026-12-07)가 짚은 미고정 가드: fp · form 짝 · 판정일 모양.
func TestEdgarGuardsPinnedAfterReview(t *testing.T) {
	const rev = "RevenueFromContractWithCustomerExcludingAssessedTax"
	body := edgarSynthFacts(t, rev, "USD", edgarFact("2025-01-01", "2025-12-31", 5, "0000000001-26-000001", 2025, "FY", "10-Q", "2026-02-01"))
	ef, err := parseEdgarFacts(body, aaplCIK, "2026-12-07", testObservedAt)
	if err != nil || len(ef.Reports) != 0 || len(ef.Notes) != 1 { // 10-Q 인데 fp FY → 표본 밖 짝, 보고서로 쓰지 않음
		t.Fatalf("fp/form mismatch = %+v %v", ef, err)
	}
	if _, err := parseEdgarFacts(body, aaplCIK, "2026-12-7", testObservedAt); err == nil { // 문자열 비교 as-of 를 깨는 모양
		t.Error("malformed as-of accepted")
	}
}
