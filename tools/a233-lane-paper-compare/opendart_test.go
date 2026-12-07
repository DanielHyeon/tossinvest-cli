package main

// opendart_test.go 는 OpenDART 응답 파서를 고정함(tasks 3.10 의 OpenDART 부분 · 3.6.3 의 배당 입력 쪽).
// 성공 경로는 표본 원문 fixture(testdata/disclosure/dart-*), 「합성」 이라고 적은 본문은 오류 · 경계 경로 전용임.

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
)

const testObservedAt = "2026-12-07T08:00:00+09:00"

func sp(s string) *string { return &s }

func valStr(p *string) string {
	if p == nil {
		return "<nil>"
	}
	return *p
}

// dartSynthAcnt 는 합성 fnlttSinglAcntAll 본문임(오류 · 경계 경로 전용). 행마다 기본 열(삼성 2025 사업보고서와 같은 값)을 채움.
func dartSynthAcnt(t *testing.T, rows ...map[string]string) []byte {
	t.Helper()
	var list []map[string]string
	for _, r := range rows {
		row := map[string]string{"rcept_no": "20260310002820", "reprt_code": "11011", "bsns_year": "2025", "corp_code": "00126380", "currency": "KRW", "account_detail": "-"}
		for k, v := range r {
			row[k] = v
		}
		list = append(list, row)
	}
	b, err := json.Marshal(map[string]any{"status": "000", "message": "정상", "list": list})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// dartTestZip 은 합성 zip 본문임(오류 경로 전용).
func dartTestZip(t *testing.T, name, content string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	w.Write([]byte(content))
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestDartCorpCodesFixture(t *testing.T) {
	m, err := parseDartCorpCodes(discFixture(t, "dart-01-corpcode-excerpt.zip"))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"005930": "00126380", "105560": "00688996"} // 비상장 3행(stock_code " ")은 빠짐
	if len(m) != len(want) || m["005930"] != want["005930"] || m["105560"] != want["105560"] {
		t.Fatalf("corp codes = %v, want %v", m, want)
	}
}

// 합성: zip 이 아니거나 멤버가 다르거나 종목코드가 겹치면 고르지 않고 오류.
func TestDartCorpCodesSchema(t *testing.T) {
	for name, body := range map[string][]byte{
		"not_zip":   []byte("합성 — zip 아님"),
		"no_member": dartTestZip(t, "OTHER.xml", "<result></result>"),
		"dup_stock": dartTestZip(t, "CORPCODE.xml", `<result><list><corp_code>00000001</corp_code><stock_code>005930</stock_code></list><list><corp_code>00000002</corp_code><stock_code>005930</stock_code></list></result>`),
		"bad_corp":  dartTestZip(t, "CORPCODE.xml", `<result><list><corp_code>1</corp_code><stock_code>005930</stock_code></list></result>`),
	} {
		if _, err := parseDartCorpCodes(body); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

// 표본 dart-00: 오류도 HTTP 200 + XML <result><status>. corpCode 응답이 zip(PK)이 아니면 XML status 로 판정.
func TestDartCorpCodesErrorBodyIsStatusNotZip(t *testing.T) {
	f := newDiscFake(t)
	f.route(dartHost+"/api/corpCode.xml", discFakeRoute{body: discFixture(t, "dart-00-invalid-key.xml")})
	c := newTestDiscClient(t, f, 5, 5)
	_, err := c.dartCorpCodes(context.Background())
	var de *discError
	if !errors.As(err, &de) || de.Reason != discReasonDartStatus || de.Detail != "100" {
		t.Fatalf("err = %v", err)
	}
	f2 := newDiscFake(t)
	f2.route(dartHost+"/api/corpCode.xml", discFakeRoute{body: discFixture(t, "dart-01-corpcode-excerpt.zip")})
	c2 := newTestDiscClient(t, f2, 5, 5)
	if m, err := c2.dartCorpCodes(context.Background()); err != nil || m["005930"] != "00126380" {
		t.Fatalf("zip body: %v %v", m, err)
	}
}

func TestDartCompany(t *testing.T) {
	co, err := parseDartCompany(discFixture(t, "dart-02-company-kb.json"), "00688996")
	if err != nil || co.IndustryCode != "64992" || co.StockCode != "105560" {
		t.Fatalf("company = %+v, %v", co, err)
	}
	if _, err := parseDartCompany(discFixture(t, "dart-02-company-kb.json"), "00126380"); err == nil {
		t.Error("corp_code mismatch accepted")
	}
	// 합성: 빈 업종 코드는 빈 값 그대로(K 로 보지 않음 — design D6).
	co, err = parseDartCompany([]byte(`{"status":"000","corp_code":"00688996","stock_code":"105560","induty_code":""}`), "00688996")
	if err != nil || co.IndustryCode != "" {
		t.Fatalf("empty induty = %+v, %v", co, err)
	}
}

// 삼성 2025 사업보고서(dart-03): BS 는 BS 행, 손익은 IS 행(IS 가 있으면 CIS 안 봄), 금액 원문 문자열 그대로.
func TestDartFinancialsSamsungFY(t *testing.T) {
	r, err := parseDartFinancials(discFixture(t, "dart-03-fnltt-samsung-2025-11011.json"), "00126380", 2025, dartReprtFY, testObservedAt)
	if err != nil {
		t.Fatal(err)
	}
	v := r.Report
	if v.FiscalYear != 2025 || v.Kind != ValKindFY || v.Currency != "KRW" || v.FilingID != "20260310002820" || v.ObservedAt != testObservedAt {
		t.Fatalf("header = %+v", v)
	}
	for name, got := range map[string]*string{
		"333605938000000": v.Revenue, "43601051000000": v.OperatingIncome, "44260956000000": v.NetIncomeOwners,
		"424313255000000": v.EquityOwners, "436320337000000": v.TotalEquity, "897514000000": v.PaidInCapital,
		"130621773000000": v.TotalLiabilities, "247684612000000": v.CurrentAssets, "52636828000000": v.Inventories,
		"106411348000000": v.CurrentLiabilities,
	} {
		if valStr(got) != name {
			t.Errorf("value %s missing, got %s", name, valStr(got))
		}
	}
	if len(r.Missing) != 0 {
		t.Errorf("missing = %v, want none", r.Missing)
	}
}

// 삼성 2026 3분기보고서(dart-04): 손익은 누적(thstrm_add_amount), 3분기 단독(thstrm_amount)이 아님. BS 는 분기말(thstrm_amount).
func TestDartFinancialsSamsungQ3IsCumulative(t *testing.T) {
	r, err := parseDartFinancials(discFixture(t, "dart-04-fnltt-samsung-2026-11014.json"), "00126380", 2026, dartReprtQ3, testObservedAt)
	if err != nil {
		t.Fatal(err)
	}
	v := r.Report
	if v.Kind != ValKindQ3 || v.FilingID != "20261116001482" {
		t.Fatalf("header = %+v", v)
	}
	if valStr(v.Revenue) != "500626123000000" || valStr(v.OperatingIncome) != "254165691000000" || valStr(v.NetIncomeOwners) != "193578792000000" {
		t.Errorf("flows = %s %s %s, want cumulative", valStr(v.Revenue), valStr(v.OperatingIncome), valStr(v.NetIncomeOwners))
	}
	if valStr(v.EquityOwners) != "605443984000000" || valStr(v.TotalLiabilities) != "177730304000000" {
		t.Errorf("balance = %s %s", valStr(v.EquityOwners), valStr(v.TotalLiabilities))
	}
}

// KB금융 2025 사업보고서(dart-05): IS 가 없어 CIS, 영업이익은 ifrs-full_ProfitLossFromOperatingActivities,
// 매출 · 유동 항목은 응답에 없어 결측(사유 기록), 0 으로 채우지 않음.
func TestDartFinancialsKBUsesCISAndRecordsMissing(t *testing.T) {
	r, err := parseDartFinancials(discFixture(t, "dart-05-fnltt-kb-2025-11011.json"), "00688996", 2025, dartReprtFY, testObservedAt)
	if err != nil {
		t.Fatal(err)
	}
	v := r.Report
	if valStr(v.OperatingIncome) != "8517711000000" || valStr(v.NetIncomeOwners) != "5833162000000" || valStr(v.EquityOwners) != "59048211000000" || valStr(v.TotalLiabilities) != "737093044000000" {
		t.Fatalf("values = %s %s %s %s", valStr(v.OperatingIncome), valStr(v.NetIncomeOwners), valStr(v.EquityOwners), valStr(v.TotalLiabilities))
	}
	if v.Revenue != nil || v.CurrentAssets != nil || v.Inventories != nil || v.CurrentLiabilities != nil {
		t.Fatal("absent accounts filled")
	}
	want := []string{"current_assets: account_absent", "current_liabilities: account_absent", "inventories: account_absent", "revenue: account_absent"}
	if !slices.Equal(r.Missing, want) {
		t.Fatalf("missing = %v, want %v", r.Missing, want)
	}
}

// 합성: sj_div 로 먼저 거름 — SCE(자본변동표)의 같은 account_id 는 BS 값이 없을 때도 쓰지 않음.
func TestDartFinancialsFiltersBySjDiv(t *testing.T) {
	body := dartSynthAcnt(t,
		map[string]string{"sj_div": "SCE", "account_id": "ifrs-full_Equity", "thstrm_amount": "111"},
		map[string]string{"sj_div": "SCE", "account_id": "ifrs-full_Equity", "thstrm_amount": "222"},
		map[string]string{"sj_div": "CIS", "account_id": "ifrs-full_Revenue", "thstrm_amount": "333"},
		map[string]string{"sj_div": "IS", "account_id": "ifrs-full_ProfitLossAttributableToOwnersOfParent", "thstrm_amount": "444"},
	)
	r, err := parseDartFinancials(body, "00126380", 2025, dartReprtFY, testObservedAt)
	if err != nil {
		t.Fatal(err)
	}
	if r.Report.TotalEquity != nil {
		t.Errorf("total equity taken from SCE: %s", valStr(r.Report.TotalEquity))
	}
	if r.Report.Revenue != nil { // IS 가 있으므로 CIS 의 매출은 안 봄
		t.Errorf("revenue taken from CIS while IS exists: %s", valStr(r.Report.Revenue))
	}
	if valStr(r.Report.NetIncomeOwners) != "444" {
		t.Errorf("net income = %s", valStr(r.Report.NetIncomeOwners))
	}
}

// 합성: 한 sj_div 안에서 같은 ID 가 둘이면 값이 같아도 고르지 않고 결측. 영업이익 두 ID 는 값이 같으면 그 값, 다르면 결측.
func TestDartFinancialsDuplicateAndAliasRules(t *testing.T) {
	body := dartSynthAcnt(t,
		map[string]string{"sj_div": "BS", "account_id": "ifrs-full_Liabilities", "thstrm_amount": "100"},
		map[string]string{"sj_div": "BS", "account_id": "ifrs-full_Liabilities", "thstrm_amount": "100"},
		map[string]string{"sj_div": "IS", "account_id": "dart_OperatingIncomeLoss", "thstrm_amount": "50"},
		map[string]string{"sj_div": "IS", "account_id": "ifrs-full_ProfitLossFromOperatingActivities", "thstrm_amount": "51"},
	)
	r, err := parseDartFinancials(body, "00126380", 2025, dartReprtFY, testObservedAt)
	if err != nil {
		t.Fatal(err)
	}
	if r.Report.TotalLiabilities != nil || r.Report.OperatingIncome != nil {
		t.Fatalf("picked: liabilities %s operating %s", valStr(r.Report.TotalLiabilities), valStr(r.Report.OperatingIncome))
	}
	for _, w := range []string{"total_liabilities: duplicate_account_id", "operating_income: operating_id_conflict"} {
		if !slices.Contains(r.Missing, w) {
			t.Errorf("missing %v lacks %q", r.Missing, w)
		}
	}
	same := dartSynthAcnt(t,
		map[string]string{"sj_div": "IS", "account_id": "dart_OperatingIncomeLoss", "thstrm_amount": "50"},
		map[string]string{"sj_div": "IS", "account_id": "ifrs-full_ProfitLossFromOperatingActivities", "thstrm_amount": "50"},
	)
	if r, err := parseDartFinancials(same, "00126380", 2025, dartReprtFY, testObservedAt); err != nil || valStr(r.Report.OperatingIncome) != "50" {
		t.Fatalf("equal operating ids: %s %v", valStr(r.Report.OperatingIncome), err)
	}
}

// 합성: 금액은 부호 있는 정수 문자열만. "" 는 결측(amount_empty), 쉼표 · 소수는 스키마 오류.
func TestDartFinancialsAmountShapes(t *testing.T) {
	r, err := parseDartFinancials(dartSynthAcnt(t,
		map[string]string{"sj_div": "BS", "account_id": "ifrs-full_Liabilities", "thstrm_amount": ""},
		map[string]string{"sj_div": "BS", "account_id": "ifrs-full_Equity", "thstrm_amount": "-123"},
	), "00126380", 2025, dartReprtFY, testObservedAt)
	if err != nil || r.Report.TotalLiabilities != nil || valStr(r.Report.TotalEquity) != "-123" || !slices.Contains(r.Missing, "total_liabilities: amount_empty") {
		t.Fatalf("report = %+v missing %v err %v", r.Report, r.Missing, err)
	}
	for _, bad := range []string{"1,234", "12.5", "+5", "--1", " 1"} {
		_, err := parseDartFinancials(dartSynthAcnt(t, map[string]string{"sj_div": "BS", "account_id": "ifrs-full_Liabilities", "thstrm_amount": bad}), "00126380", 2025, dartReprtFY, testObservedAt)
		if err == nil {
			t.Errorf("amount %q accepted", bad)
		}
	}
}

// 합성: 행의 보고서 · 연도 · 회사 · 접수번호 · 통화가 요청 · 서로와 다르면 스키마 오류.
func TestDartFinancialsRowsMustMatchRequest(t *testing.T) {
	ok := map[string]string{"sj_div": "BS", "account_id": "ifrs-full_Liabilities", "thstrm_amount": "1"}
	for name, row := range map[string]map[string]string{
		"reprt_code": {"reprt_code": "11014"}, "bsns_year": {"bsns_year": "2024"}, "corp_code": {"corp_code": "00000001"},
		"rcept_no": {"rcept_no": "20260310009999"}, "currency": {"currency": "USD"},
	} {
		bad := map[string]string{"sj_div": "BS", "account_id": "ifrs-full_Equity", "thstrm_amount": "1"}
		for k, v := range row {
			bad[k] = v
		}
		if _, err := parseDartFinancials(dartSynthAcnt(t, ok, bad), "00126380", 2025, dartReprtFY, testObservedAt); err == nil {
			t.Errorf("%s mismatch accepted", name)
		}
	}
	if _, err := parseDartFinancials(dartSynthAcnt(t), "00126380", 2025, dartReprtFY, testObservedAt); err == nil {
		t.Error("empty list accepted")
	}
}

// 요청 가능한 보고서 코드 집합 = 11011 · 11013 · 11012 · 11014(리터럴), 그 밖은 요청 전에 거절(호출 0).
// 계약 변경 사유: 옛 계약 「11012 · 11013 요청 0」(이름 …UnmeasuredReportsRefusedBeforeRequest)은 표본이 없어서였고, 사람 결정 D10 41 로 표본 4회를 받아 넓힘.
func TestDartFinancialsReportCodeSetBeforeRequest(t *testing.T) {
	for _, code := range []string{"11011", "11013", "11012", "11014"} {
		f := newDiscFake(t)
		c := newTestDiscClient(t, f, 5, 5)
		c.dartFinancials(context.Background(), "00126380", 2026, code, testObservedAt) // 응답은 404 — 요청이 나갔는지만 봄
		if q := f.requests(); len(q) != 1 || q[0].Query.Get("reprt_code") != code || q[0].Query.Get("fs_div") != "CFS" {
			t.Errorf("%s: requests %+v, want one with reprt_code %s", code, q, code)
		}
	}
	f := newDiscFake(t)
	c := newTestDiscClient(t, f, 5, 5)
	for _, code := range []string{"99999", "11015", "11010", "", "1101"} {
		if _, err := c.dartFinancials(context.Background(), "00126380", 2026, code, testObservedAt); err == nil {
			t.Errorf("report code %q accepted", code)
		}
	}
	if n := len(f.requests()); n != 0 {
		t.Fatalf("requests = %d, want 0", n)
	}
}

// 기존 계산 입력에 그대로 들어감 — 표본 조합(2025 사업 + 2026 1분기 · 반기 · 3분기)으로 2026 Q1 · H1 결측은 사라지고,
// TTM(2026 Q3 끝)의 4분기'25 = FY2025 − 2025 3분기 누적에 필요한 2025/Q3 만 남아 HOLD 임을 고정함.
// 2026 11014 의 전기 비교 칸(frmtrm_add_amount)으로 채우지 않음(재작성 수치 · 접수번호 귀속 — 사람 결정 대상).
func TestDartFinancialsFeedExistingValuation(t *testing.T) {
	fy, err := parseDartFinancials(discFixture(t, "dart-03-fnltt-samsung-2025-11011.json"), "00126380", 2025, dartReprtFY, testObservedAt)
	if err != nil {
		t.Fatal(err)
	}
	q3, err := parseDartFinancials(discFixture(t, "dart-04-fnltt-samsung-2026-11014.json"), "00126380", 2026, dartReprtQ3, testObservedAt)
	if err != nil {
		t.Fatal(err)
	}
	q1 := dartParseFixture(t, "dart-09-fnltt-samsung-2026-11013.json", dartSamsungCorp, 2026, dartReprtQ1)
	h1 := dartParseFixture(t, "dart-10-fnltt-samsung-2026-11012.json", dartSamsungCorp, 2026, dartReprtH1)
	d, err := parseDartDPS(discFixture(t, "dart-06-alot-samsung-2025.json"), "00126380", testObservedAt)
	if err != nil || d.DPS == nil {
		t.Fatal(d, err)
	}
	sh, err := parseDartShares(discFixture(t, "dart-07-stocktotqy-samsung-2025.json"), "00126380")
	if err != nil {
		t.Fatal(err)
	}
	shares := dartValShares(sh, testObservedAt) // D10 43: 유통주식수
	recs, err := ValEvaluate(ValInput{Symbol: "005930", LatestFiscalYear: 2026, LatestQuarter: 3, Reports: []ValReport{fy.Report, q1.Report, h1.Report, q3.Report},
		Shares: shares.Shares, DPS: d.DPS, ObservedPrice: "100000"})
	if err != nil {
		t.Fatal(err)
	}
	if recs[0].Status != ValStatusHold || !slices.Equal(recs[0].Missing, []string{"2025/Q3 net_income_owners"}) {
		t.Fatalf("precise = %+v", recs[0])
	}
	if recs[0].BPS.Value == "" { // BPS 는 3분기말 지배주주 자본 ÷ 주식수로 계산됨
		t.Error("BPS not computed from Q3 equity")
	}
}

// 삼성 배당(dart-06): se 「주당 현금배당금(원)」 · 보통주 행의 thstrm, 쉼표 뗌. 결산일(stlm_dt)은 기간 이름표로만 씀.
func TestDartDPSSamsung(t *testing.T) {
	d, err := parseDartDPS(discFixture(t, "dart-06-alot-samsung-2025.json"), "00126380", testObservedAt)
	if err != nil || d.DPSReason != "" || d.DPSBasis != DPSBasisReported {
		t.Fatal(d, err)
	}
	want := ValFact{Name: "dps", Value: "1668", Unit: "KRW", FilingID: "20260310002820", Period: "2025-12-31", ObservedAt: testObservedAt}
	if *d.DPS != want {
		t.Fatalf("dps = %+v, want %+v", *d.DPS, want)
	}
}

// 합성: 당기 "-" + 전기 값은 결측(0 아님 — D10 44, 세 칸 규칙 전체는 TestDartDPSThreeYearRule), 행 없음 · 둘 이상은 결측, se 부분 일치는 다른 행, 소수 · 부호는 스키마 오류.
func TestDartDPSRows(t *testing.T) {
	row := func(se, knd, v string) map[string]string {
		return map[string]string{"rcept_no": "20260310002820", "corp_code": "00126380", "se": se, "stock_knd": knd, "thstrm": v, "frmtrm": "1", "lwfr": "1", "stlm_dt": "2025-12-31"}
	}
	body := func(rows ...map[string]string) []byte {
		b, _ := json.Marshal(map[string]any{"status": "000", "list": rows})
		return b
	}
	const se = "주당 현금배당금(원)"
	const badGrouping = "<schema error>" // 이 줄은 사유가 아니라 스키마 오류를 기대함
	for name, tc := range map[string]struct {
		body   []byte
		reason string
	}{
		"blank":       {body(row(se, "보통주", "-")), dartDPSDashWithHistory},
		"absent":      {body(row(se, "우선주", "1,669")), dartDPSAbsent},
		"partial_se":  {body(row("(연결)"+se, "보통주", "1,668"), row(se+" ", "보통주", "1,668")), dartDPSAbsent},
		"duplicate":   {body(row(se, "보통주", "1,668"), row(se, "보통주", "1,668")), dartDPSDuplicate},
		"unknown_ok":  {body(row("모르는 항목(원)", "보통주", "abc"), row(se, "보통주", "100")), ""},
		"plain_digit": {body(row(se, "보통주", "1668")), badGrouping},
	} {
		d, err := parseDartDPS(tc.body, "00126380", testObservedAt)
		if tc.reason == badGrouping {
			if err == nil {
				t.Errorf("%s: accepted %v", name, d)
			}
			continue
		}
		if err != nil || d.DPSReason != tc.reason || (d.DPSReason == "") != (d.DPS != nil) {
			t.Errorf("%s: dps %+v err %v, want reason %q", name, d, err, tc.reason)
		}
	}
	for _, bad := range []string{"1,668.5", "-1", "1,66", ",668"} {
		if _, err := parseDartDPS(body(row(se, "보통주", bad)), "00126380", testObservedAt); err == nil {
			t.Errorf("value %q accepted", bad)
		}
	}
}

// 배당 달력 항목: 두 출처 모두 구조화 배당락일 · 기준일이 없음(표본) → 「날짜 없음 → 배당 미반영」. 결산일에서 유도하지 않음.
func TestDividendCalendarFromDisclosureHasNoDate(t *testing.T) {
	d, err := parseDartDPS(discFixture(t, "dart-06-alot-samsung-2025.json"), "00126380", testObservedAt)
	if err != nil {
		t.Fatal(err)
	}
	e := dividendCalendarFromDisclosure("005930", discGroupDART, d.DPS)
	if e.Status != DivCalStatusUnknown || e.Reason != DivCalReasonNoDate || e.ExDate != "" || e.PerShare != nil {
		t.Fatalf("entry = %+v", e)
	}
	if e.FilingID != "20260310002820" || e.ObservedAt != testObservedAt {
		t.Fatalf("source = %+v", e)
	}
	b, _ := json.Marshal(e)
	if strings.Contains(string(b), "2025-12-31") {
		t.Fatalf("settlement date leaked into calendar entry: %s", b)
	}
	if e := dividendCalendarFromDisclosure("AAPL", discGroupEDGAR, nil); e.Status != DivCalStatusUnknown || e.FilingID != "" {
		t.Fatalf("no dps entry = %+v", e)
	}
}

// 삼성 주식 총수(dart-07): 보통주 행의 발행 · 자기주식 · 유통 주식수(쉼표 뗌). "-" 는 nil.
func TestDartSharesSamsung(t *testing.T) {
	s, err := parseDartShares(discFixture(t, "dart-07-stocktotqy-samsung-2025.json"), "00126380")
	if err != nil {
		t.Fatal(err)
	}
	if valStr(s.Issued) != "5919637922" || valStr(s.Treasury) != "91828987" || valStr(s.Outstanding) != "5827808935" || s.FilingID != "20260310002820" || s.Period != "2025-12-31" {
		t.Fatalf("shares = %+v (%s %s %s)", s, valStr(s.Issued), valStr(s.Treasury), valStr(s.Outstanding))
	}
}

// 전환사채 발행결정: 대괄호 접두를 뗀 뒤 정확히 같은 이름만. 자기전환사채 취득 · 매도결정은 다른 공시.
func TestDartIsCBDecisionExact(t *testing.T) {
	for name, want := range map[string]bool{
		"주요사항보고서(전환사채권발행결정)":             true,
		"[기재정정]주요사항보고서(전환사채권발행결정)":       true,
		"[기재정정][첨부추가]주요사항보고서(전환사채권발행결정)": true,
		"주요사항보고서(자기전환사채만기전취득결정)":         false,
		"[기재정정]주요사항보고서(자기전환사채매도결정)":      false,
		"주요사항보고서(전환사채권발행결정) ":            false,
		"전환사채권발행결정":                      false,
		"주요사항보고서(교환사채권발행결정)":             false,
		"[기재정정]": false,
		"[기재정정 주요사항보고서(전환사채권발행결정)": false,
		"주요사항보고서(전환사채권발행결정)[기재정정]": false,
	} {
		if got := dartIsCBDecision(name); got != want {
			t.Errorf("%q = %v, want %v", name, got, want)
		}
	}
}

// 표본 공시 목록(dart-08 1쪽): 전환사채 발행결정 13건(종목코드 없는 다원메닥스 제외), 날짜는 rcept_dt(접수번호 앞자리 아님).
func TestDartListPageConvertibleBonds(t *testing.T) {
	p, err := parseDartListPage(discFixture(t, "dart-08-list-b-page1.json"), 1)
	if err != nil {
		t.Fatal(err)
	}
	if p.TotalPage != 4 || p.TotalCount != 396 || len(p.Rows) != 100 {
		t.Fatalf("page = %d/%d rows %d", p.TotalPage, p.TotalCount, len(p.Rows))
	}
	cb := newDartCBList()
	addConvertibleBonds(cb, p.Rows)
	got := cb.Filings
	n := 0
	for _, fs := range got {
		n += len(fs)
	}
	if n != 13 || len(got["115180"]) != 2 || len(got["020560"]) != 2 || got["159910"] != nil || got[""] != nil || len(cb.Held) != 0 {
		t.Fatalf("cb = %v (n %d) held %v", got, n, cb.Held)
	}
	if !slices.Contains(got["066970"], FinFiling{FilingID: "20261202000450", Date: "2026-12-03"}) {
		t.Fatalf("066970 = %v, want rcept_dt date", got["066970"])
	}
}

// 쪽 넘김: total_page 까지 다 읽어야 결과가 있음. 중간 실패 · 상한 · 총건수 변동이면 전체 확인 불가(부분 목록으로 「없음」을 만들지 않음).
func TestDartConvertibleBondsPaging(t *testing.T) {
	page := func(no, total int, count int, report string) []byte {
		b, _ := json.Marshal(map[string]any{"status": "000", "page_no": no, "page_count": 100, "total_count": count, "total_page": total,
			"list": []map[string]string{{"corp_code": "00000001", "stock_code": "000001", "report_nm": report, "rcept_no": "2026120100000" + string(rune('0'+no)), "rcept_dt": "20261201"}}})
		return b
	}
	serve := func(f *discFake, bodies ...[]byte) {
		// 합성: 같은 경로에 쪽마다 다른 본문 — page_no 로 가름
		f.mu.Lock()
		defer f.mu.Unlock()
		f.routes[dartHost+"/api/list.json"] = discFakeRoute{}
		f.pages = bodies
	}
	f := newDiscFake(t)
	serve(f, page(1, 2, 2, "주요사항보고서(전환사채권발행결정)"), page(2, 2, 2, "[기재정정]주요사항보고서(전환사채권발행결정)"))
	c := newTestDiscClient(t, f, 5, 5)
	got, err := c.dartConvertibleBonds(context.Background(), "20261123", "20261207")
	if err != nil || len(got.Filings["000001"]) != 2 || len(got.Held) != 0 {
		t.Fatalf("cb = %v, %v", got, err)
	}
	for _, q := range f.requests() {
		if q.Query.Get("pblntf_ty") != "B" || q.Query.Get("bgn_de") != "20261123" || q.Query.Get("end_de") != "20261207" || q.Query.Get("page_count") != "100" {
			t.Errorf("query = %v", q.Query)
		}
	}
	// 상한이 둘째 쪽 전에 닿으면 전체 확인 불가.
	f = newDiscFake(t)
	serve(f, page(1, 2, 2, "주요사항보고서(전환사채권발행결정)"), page(2, 2, 2, "x"))
	c = newTestDiscClient(t, f, 1, 5)
	if _, err := c.dartConvertibleBonds(context.Background(), "20261123", "20261207"); discReason(t, err) != discReasonCallCap {
		t.Fatal("cap mid-walk did not fail the whole list")
	}
	// 총건수가 쪽 사이에 바뀌면 스키마 오류.
	f = newDiscFake(t)
	serve(f, page(1, 2, 2, "x"), page(2, 2, 3, "x"))
	c = newTestDiscClient(t, f, 5, 5)
	if _, err := c.dartConvertibleBonds(context.Background(), "20261123", "20261207"); discReason(t, err) != discReasonSchema {
		t.Fatal("moving total_count accepted")
	}
	if _, err := c.dartConvertibleBonds(context.Background(), "2026-11-23", "20261207"); err == nil {
		t.Fatal("bad date accepted")
	}
}

// 리뷰(testing specialist, 2026-12-07)가 짚은 미고정 가드: 첫 행만 보는 검사 · 행 소속 검사 · 쪽 수 변동 · status 없는 본문.
func TestDartGuardsPinnedAfterReview(t *testing.T) {
	// 합성: 모든 행이 USD 면 표본 밖(unmeasured), 모든 행의 접수번호가 모양 밖이면 스키마 오류.
	usd := dartSynthAcnt(t, map[string]string{"sj_div": "BS", "account_id": "ifrs-full_Liabilities", "thstrm_amount": "1", "currency": "USD"})
	if _, err := parseDartFinancials(usd, "00126380", 2025, dartReprtFY, testObservedAt); !errors.Is(err, errUnmeasured) {
		t.Errorf("all-USD rows: %v", err)
	}
	badNo := dartSynthAcnt(t, map[string]string{"sj_div": "BS", "account_id": "ifrs-full_Liabilities", "thstrm_amount": "1", "rcept_no": "2026031000282"})
	if _, err := parseDartFinancials(badNo, "00126380", 2025, dartReprtFY, testObservedAt); err == nil || !strings.Contains(err.Error(), "rcept_no shape") {
		t.Errorf("short rcept_no: %v", err)
	}
	// 합성: 배당 · 주식 총수 행이 다른 회사 · 모양 밖 결산일이면 오류, 보통주 행이 없으면 오류.
	dps := func(corp, stlm string) []byte {
		b, _ := json.Marshal(map[string]any{"status": "000", "list": []map[string]string{{"rcept_no": "20260310002820", "corp_code": corp, "se": "주당 현금배당금(원)", "stock_knd": "보통주", "thstrm": "1", "stlm_dt": stlm}}})
		return b
	}
	for name, b := range map[string][]byte{"corp": dps("00000001", "2025-12-31"), "stlm": dps("00126380", "20251231")} {
		if _, err := parseDartDPS(b, "00126380", testObservedAt); err == nil {
			t.Errorf("dps %s mismatch accepted", name)
		}
	}
	noCommon, _ := json.Marshal(map[string]any{"status": "000", "list": []map[string]string{{"rcept_no": "20260310002820", "corp_code": "00126380", "se": "우선주", "istc_totqy": "1", "tesstk_co": "-", "distb_stock_co": "1", "stlm_dt": "2025-12-31"}}})
	if _, err := parseDartShares(noCommon, "00126380"); err == nil || !strings.Contains(err.Error(), "absent") {
		t.Errorf("shares without common row: %v", err)
	}
	// 합성: 쪽 사이 total_page 가 바뀌면 스키마 오류, page_no 가 요청과 다르면 스키마 오류.
	page := func(no, total int) []byte {
		b, _ := json.Marshal(map[string]any{"status": "000", "page_no": no, "page_count": 100, "total_count": 2, "total_page": total,
			"list": []map[string]string{{"corp_code": "00000001", "stock_code": "000001", "report_nm": "x", "rcept_no": "20261201000001", "rcept_dt": "20261201"}}})
		return b
	}
	f := newDiscFake(t)
	f.pages = [][]byte{page(1, 2), page(2, 3)}
	if _, err := newTestDiscClient(t, f, 5, 5).dartConvertibleBonds(context.Background(), "20261123", "20261207"); discReason(t, err) != discReasonSchema {
		t.Error("moving total_page accepted")
	}
	if _, err := parseDartListPage(page(2, 2), 1); err == nil {
		t.Error("page_no differing from request accepted")
	}
	// 합성: status 필드가 없는 JSON 은 스키마 오류(역참조 전에 거름).
	f = newDiscFake(t)
	f.route(pathDartCompany, discFakeRoute{body: []byte(`{}`)})
	if _, err := newTestDiscClient(t, f, 5, 5).dartCompany(context.Background(), "00688996"); discReason(t, err) != discReasonSchema {
		t.Error("body without status accepted")
	}
}
