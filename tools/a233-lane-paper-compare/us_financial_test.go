package main

// us_financial_test.go 는 US 재무 매핑(사람 결정 D10 47 · 53~56)의 시험임.
// fixture 는 실표본뿐: edgar-03b(AAPL companyfacts — analysis/harness/us_balance_fixture.py), edgar-02 · edgar-05(AAPL · JPM submissions).
// 표본에 없는 모양은 usDerive 로 그 fixture 의 개념 키를 지우거나 · 이름을 바꾸거나 · 복사하거나 · 한 접수번호 사실을 빼서 만듦(숫자를 짓지 않음).
// JPM companyfacts 표본은 없음 — 금융업의 실제 재무상태표 모양은 안 쟀음.

import (
	"bytes"
	"encoding/json"
	"math/big"
	"reflect"
	"slices"
	"strings"
	"testing"
)

const (
	usFixture     = "edgar-03b-companyfacts-aapl-balance.json"
	aaplFY2026    = "0000320193-26-000026"
	usNCIConcept  = "StockholdersEquityIncludingPortionAttributableToNoncontrollingInterest"
	usCashPaidDPS = "CommonStockDividendsPerShareCashPaid"
)

// usDerive 는 edgar-03b 의 us-gaap 개념 표를 edit 로 바꾼 본문임.
func usDerive(t *testing.T, edit func(us map[string]any)) []byte {
	t.Helper()
	var d map[string]any
	dec := json.NewDecoder(bytes.NewReader(discFixture(t, usFixture)))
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

func usDeleteInventoryPrefix(us map[string]any) {
	for k := range us {
		if strings.HasPrefix(k, "Inventory") {
			delete(us, k)
		}
	}
}

func usRename(from, to string) func(map[string]any) {
	return func(us map[string]any) { us[to] = us[from]; delete(us, from) }
}

func usCopy(from, to string) func(map[string]any) {
	return func(us map[string]any) { us[to] = us[from] }
}

// usDropAccn 은 개념 하나에서 접수번호 하나의 사실만 뺌(새 객체로 — 복사본과 공유하지 않음). accn "" 이면 사실 전부를 뺌(개념 키는 남김).
func usDropAccn(concept, accn string) func(map[string]any) {
	return func(us map[string]any) {
		old := us[concept].(map[string]any)
		units := map[string]any{}
		for u, items := range old["units"].(map[string]any) {
			kept := []any{}
			for _, it := range items.([]any) {
				if accn != "" && it.(map[string]any)["accn"] != accn {
					kept = append(kept, it)
				}
			}
			units[u] = kept
		}
		c := map[string]any{}
		for k, v := range old {
			c[k] = v
		}
		c["units"] = units
		us[concept] = c
	}
}

func usChain(fs ...func(map[string]any)) func(map[string]any) {
	return func(us map[string]any) {
		for _, f := range fs {
			f(us)
		}
	}
}

func usParse(t *testing.T, body []byte) EdgarFacts {
	t.Helper()
	ef, err := parseEdgarFacts(body, aaplCIK, "2026-12-07", testObservedAt)
	if err != nil {
		t.Fatal(err)
	}
	return ef
}

func usReport(t *testing.T, ef EdgarFacts, fy int, kind string) *DiscReport {
	t.Helper()
	for i := range ef.Reports {
		if r := &ef.Reports[i]; r.Report.FiscalYear == fy && r.Report.Kind == kind {
			return r
		}
	}
	t.Fatalf("no %d %s report", fy, kind)
	return nil
}

// SIC 는 submissions 의 `sic`(문자열)이고 숫자 4자리만 받음. 그 밖 모양은 「없음」("")이고 submissions 해석은 실패하지 않음.
func TestEdgarSubmissionsSIC(t *testing.T) {
	a, err := parseEdgarSubmissions(discFixture(t, "edgar-02-submissions-aapl-excerpt.json"), aaplCIK)
	if err != nil || a.SIC != "3571" {
		t.Fatalf("aapl sic = %q %v", a.SIC, err)
	}
	j, err := parseEdgarSubmissions(discFixture(t, "edgar-05-submissions-jpm-excerpt.json"), jpmCIK)
	if err != nil || j.SIC != "6021" {
		t.Fatalf("jpm sic = %q %v", j.SIC, err)
	}
	for _, tc := range []struct {
		name string
		sic  any
		drop bool
	}{
		{"absent", nil, true}, {"null", nil, false}, {"empty", "", false}, {"three digits", "357", false},
		{"five digits", "35710", false}, {"letter", "35a1", false}, {"json number", 3571, false},
		{"sign", "+357", false}, {"space", " 357", false},
	} {
		var d map[string]any
		if err := json.Unmarshal(discFixture(t, "edgar-02-submissions-aapl-excerpt.json"), &d); err != nil {
			t.Fatal(err)
		}
		if tc.drop {
			delete(d, "sic")
		} else {
			d["sic"] = tc.sic
		}
		b, _ := json.Marshal(d)
		s, err := parseEdgarSubmissions(b, aaplCIK)
		if err != nil || s.SIC != "" || len(s.Filings) != 152 {
			t.Errorf("%s: sic %q filings %d err %v", tc.name, s.SIC, len(s.Filings), err)
		}
	}
}

func TestFinSICFinancialBoundaries(t *testing.T) {
	for sic, want := range map[string]bool{
		"5999": false, "6000": true, "6021": true, "6998": true, "6999": true, "7000": false, "3571": false,
		"": false, "600": false, "60000": false, "6a00": false, "-600": false, " 600": false,
	} {
		if got := finSICFinancial(sic); got != want {
			t.Errorf("finSICFinancial(%q) = %v, want %v", sic, got, want)
		}
	}
}

// AAPL 실표본: 매핑 다섯(D10 53)이 채워지고 근거 개념이 남음, 납입자본은 「쓰지 않음」(D10 47).
func TestEdgarUSBalanceMappingAAPL(t *testing.T) {
	ef := usParse(t, discFixture(t, usFixture))
	fy := usReport(t, ef, 2026, ValKindFY)
	v := fy.Report
	if v.FilingID != aaplFY2026 || valStr(v.TotalEquity) != "112093000000" || valStr(v.CurrentAssets) != "173857000000" ||
		valStr(v.CurrentLiabilities) != "169915000000" || valStr(v.Inventories) != "14541000000" || v.PaidInCapital != nil {
		t.Fatalf("2026 FY = %+v", v)
	}
	wantBasis := map[string]string{
		"revenue": "RevenueFromContractWithCustomerExcludingAssessedTax", "operating_income": "OperatingIncomeLoss",
		"net_income_owners": "NetIncomeLoss", "equity_owners": "StockholdersEquity", "total_liabilities": "Liabilities",
		"total_equity": "StockholdersEquity", "current_assets": "AssetsCurrent", "current_liabilities": "LiabilitiesCurrent",
		"inventories": "InventoryNet",
	}
	if !reflect.DeepEqual(fy.Basis, wantBasis) {
		t.Fatalf("basis = %v", fy.Basis)
	}
	if !reflect.DeepEqual(fy.Missing, []string{"paid_in_capital: " + edgarPaidInNotUsed}) {
		t.Fatalf("missing = %v", fy.Missing)
	}
	for _, r := range ef.Reports {
		for _, m := range r.Missing {
			if strings.Contains(m, "not_mapped") {
				t.Fatalf("%s still not_mapped: %v", r.Report.Period, r.Missing)
			}
		}
	}
	if ef.DPSBasis != DPSBasisReported || ef.DPS == nil || ef.DPS.Value != "1.06" {
		t.Fatalf("dps = %+v", ef.DiscDPS)
	}
}

// 표본에 없는 모양(D10 53 · 55): 파생본마다 2026 FY(접수 aaplFY2026) 보고서의 값 · 근거 · 결측.
func TestEdgarUSDerivedShapes(t *testing.T) {
	cases := []struct {
		name  string
		edit  func(map[string]any)
		field string // 보는 항목
		value string // "" 이면 값 없음
		basis string // "" 이면 근거 없음
		miss  string // "" 이면 그 항목 결측 없음
	}{
		{"no Inventory prefix concept → 0 with basis", usDeleteInventoryPrefix, "inventories", "0", edgarBasisNoInventory, ""},
		{"detail concepts only → missing", func(us map[string]any) { delete(us, "InventoryNet") }, "inventories", "", "", edgarMissInventoryDetailOnly},
		{"InventoryNet without fact at that end → missing", usDropAccn("InventoryNet", aaplFY2026), "inventories", "", "", "concept_absent"},
		{"InventoryNet key with no facts at all, no other prefix → missing (not 0)",
			usChain(usDropAccn("InventoryNet", ""), func(us map[string]any) {
				for k := range us {
					if strings.HasPrefix(k, "Inventory") && k != "InventoryNet" {
						delete(us, k)
					}
				}
			}), "inventories", "", "", "concept_absent"},
		{"current both absent", func(us map[string]any) { delete(us, "AssetsCurrent"); delete(us, "LiabilitiesCurrent") }, "current_assets", "", "", "concept_absent"},
		{"current both absent (liabilities)", func(us map[string]any) { delete(us, "AssetsCurrent"); delete(us, "LiabilitiesCurrent") }, "current_liabilities", "", "", "concept_absent"},
		{"current liabilities only absent", func(us map[string]any) { delete(us, "LiabilitiesCurrent") }, "current_assets", "173857000000", "AssetsCurrent", ""},
		{"noncontrolling-inclusive concept only", usRename("StockholdersEquity", usNCIConcept), "total_equity", "112093000000", usNCIConcept, ""},
		{"noncontrolling-inclusive only: equity owners not filled from it", usRename("StockholdersEquity", usNCIConcept), "equity_owners", "", "", "concept_absent"},
		{"both equity concepts → first", usCopy("StockholdersEquity", usNCIConcept), "total_equity", "112093000000", "StockholdersEquity", ""},
		{"first concept present but no fact at that end → second", usChain(usCopy("StockholdersEquity", usNCIConcept), usDropAccn("StockholdersEquity", aaplFY2026)),
			"total_equity", "112093000000", usNCIConcept, ""},
		{"first lacks that end, no second → missing", usDropAccn("StockholdersEquity", aaplFY2026), "total_equity", "", "", "concept_absent"},
	}
	get := map[string]func(ValReport) *string{
		"inventories": func(v ValReport) *string { return v.Inventories }, "current_assets": func(v ValReport) *string { return v.CurrentAssets },
		"current_liabilities": func(v ValReport) *string { return v.CurrentLiabilities }, "total_equity": func(v ValReport) *string { return v.TotalEquity },
		"equity_owners": func(v ValReport) *string { return v.EquityOwners },
	}
	for _, tc := range cases {
		ef := usParse(t, usDerive(t, tc.edit))
		r := usReport(t, ef, 2026, ValKindFY)
		got := get[tc.field](r.Report)
		if (tc.value == "") != (got == nil) || (got != nil && *got != tc.value) {
			t.Errorf("%s: %s = %s, want %q", tc.name, tc.field, valStr(got), tc.value)
		}
		if b := r.Basis[tc.field]; b != tc.basis {
			t.Errorf("%s: basis %s = %q, want %q", tc.name, tc.field, b, tc.basis)
		}
		var miss string
		for _, m := range r.Missing {
			if f, reason, ok := strings.Cut(m, ": "); ok && f == tc.field {
				miss = reason
			}
		}
		if miss != tc.miss {
			t.Errorf("%s: missing %s = %q, want %q (all %v)", tc.name, tc.field, miss, tc.miss, r.Missing)
		}
	}
	// 1순위가 그 기말에만 빠진 파생본에서 다른 보고서(2026 Q3)는 1순위를 씀.
	ef := usParse(t, usDerive(t, usChain(usCopy("StockholdersEquity", usNCIConcept), usDropAccn("StockholdersEquity", aaplFY2026))))
	if q3 := usReport(t, ef, 2026, ValKindQ3); q3.Basis["total_equity"] != "StockholdersEquity" {
		t.Fatalf("2026 Q3 total equity basis = %q", q3.Basis["total_equity"])
	}
}

// 주당 배당 2순위 CashPaid(D10 56): 1순위가 그 10-K 에 없을 때만, 값 옆 근거는 지급 기준.
func TestEdgarDPSCashPaidSecondPriority(t *testing.T) {
	cases := []struct {
		name   string
		edit   func(map[string]any)
		value  string
		basis  string
		reason string
	}{
		{"cash paid only → paid basis", usRename(edgarDPSConcept, usCashPaidDPS), "1.06", DPSBasisCashPaid, ""},
		{"both → declared", usCopy(edgarDPSConcept, usCashPaidDPS), "1.06", DPSBasisReported, ""},
		{"declared lacks that 10-K, cash paid has it → paid", usChain(usCopy(edgarDPSConcept, usCashPaidDPS), usDropAccn(edgarDPSConcept, aaplFY2026)), "1.06", DPSBasisCashPaid, ""},
		{"neither → existing three-year rule", func(us map[string]any) { delete(us, edgarDPSConcept) }, "", "", edgarDPSHistoryShort},
	}
	for _, tc := range cases {
		ef := usParse(t, usDerive(t, tc.edit))
		dpsInvariant(t, tc.name, ef.DiscDPS)
		got := ""
		if ef.DPS != nil {
			got = ef.DPS.Value
			if ef.DPS.FilingID != aaplFY2026 || ef.DPS.Name != "dps" || ef.DPS.Unit != "USD" {
				t.Errorf("%s: fact = %+v", tc.name, ef.DPS)
			}
		}
		if got != tc.value || ef.DPSBasis != tc.basis || ef.DPSReason != tc.reason {
			t.Errorf("%s: dps %q basis %q reason %q", tc.name, got, ef.DPSBasis, ef.DPSReason)
		}
	}
}

// ---- 재무 필터(D10 47 · 54) ----

func usFin(sic string) FinInput {
	in := finBase()
	in.Market, in.SIC, in.IndustryCode, in.Peers = MarketUS, sic, "", nil
	return in
}

func TestFinUSCapitalImpairment(t *testing.T) {
	for _, tc := range []struct {
		name, totalEq string
		paidIn        *string
		status        string
		reason        string
	}{
		{"positive", "1", valS("1000"), FinStatusPass, ""},
		{"zero is impaired (≤ 0)", "0", valS("1000"), FinStatusExclude, FinReasonCapitalImpaired},
		{"negative", "-1", valS("1000"), FinStatusExclude, FinReasonCapitalImpaired},
		{"paid-in not used: equity below paid-in still passes", "1", valS("999999"), FinStatusPass, ""},
		{"paid-in absent does not hold", "1", nil, FinStatusPass, ""},
	} {
		in := usFin("3571")
		finFY(&in).TotalEquity, finFY(&in).PaidInCapital = valS(tc.totalEq), tc.paidIn
		r, err := FinEvaluate(in)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if c := finCheckOf(t, r, FinCheckCapitalImpairment); c.Status != tc.status || c.Reason != tc.reason {
			t.Errorf("%s: %+v", tc.name, c)
		}
	}
	in := usFin("3571")
	finFY(&in).TotalEquity = nil
	r, err := FinEvaluate(in)
	if c := finCheckOf(t, r, FinCheckCapitalImpairment); err != nil || c.Status != FinStatusHold || c.Reason != FinReasonInputMissing ||
		!reflect.DeepEqual(c.Missing, []string{"2025/FY total_equity"}) {
		t.Fatalf("US total equity missing: %+v %v", c, err)
	}
}

// US 규칙(자본총계 ≤ 0)이 KR 입력에 새지 않음: KR 은 자본총계 < 자본금 그대로.
func TestFinKRCapitalRuleUnchanged(t *testing.T) {
	for _, m := range []Market{"", MarketKR} {
		in := finBase()
		in.Market = m
		finFY(&in).TotalEquity, finFY(&in).PaidInCapital = valS("0"), valS("0")
		r, err := FinEvaluate(in)
		if c := finCheckOf(t, r, FinCheckCapitalImpairment); err != nil || c.Status != FinStatusPass {
			t.Errorf("market %q: equity 0 = paid-in 0 → %+v %v", m, c, err)
		}
		finFY(&in).TotalEquity, finFY(&in).PaidInCapital = valS("999"), valS("1000")
		r, err = FinEvaluate(in)
		if c := finCheckOf(t, r, FinCheckCapitalImpairment); err != nil || c.Status != FinStatusExclude {
			t.Errorf("market %q: equity < paid-in → %+v %v", m, c, err)
		}
		finFY(&in).PaidInCapital = nil
		r, err = FinEvaluate(in)
		if c := finCheckOf(t, r, FinCheckCapitalImpairment); err != nil || c.Status != FinStatusHold {
			t.Errorf("market %q: paid-in absent → %+v %v", m, c, err)
		}
	}
}

func TestFinUSQuickRatio(t *testing.T) {
	type row struct {
		name         string
		ca, cl, inv  *string
		sic          string
		status       string
		reason       string
		notApplicale bool
		missingSIC   bool
	}
	none := (*string)(nil)
	rows := []row{
		{"both absent, SIC 6021 → not applicable", none, none, valS("0"), "6021", FinStatusNotApplicable, FinReasonNoCurrentSplit, true, false},
		{"both absent, inventory absent too, SIC 6021", none, none, none, "6021", FinStatusNotApplicable, FinReasonNoCurrentSplit, true, false},
		{"both absent, SIC 5999", none, none, valS("0"), "5999", FinStatusHold, FinReasonInputMissing, false, false},
		{"both absent, SIC 6000", none, none, valS("0"), "6000", FinStatusNotApplicable, FinReasonNoCurrentSplit, true, false},
		{"both absent, SIC 6999", none, none, valS("0"), "6999", FinStatusNotApplicable, FinReasonNoCurrentSplit, true, false},
		{"both absent, SIC 7000", none, none, valS("0"), "7000", FinStatusHold, FinReasonInputMissing, false, false},
		{"both absent, SIC 3571", none, none, valS("0"), "3571", FinStatusHold, FinReasonInputMissing, false, false},
		{"both absent, SIC absent → missing (fail-closed)", none, none, valS("0"), "", FinStatusHold, FinReasonInputMissing, false, true},
		{"current assets only absent, SIC 6021 → missing", none, valS("1000"), valS("0"), "6021", FinStatusHold, FinReasonInputMissing, false, false},
		{"current liabilities only absent, SIC 6021 → missing", valS("2000"), none, valS("0"), "6021", FinStatusHold, FinReasonInputMissing, false, false},
		{"both present, SIC 6021 → computed", valS("2000"), valS("1000"), valS("500"), "6021", FinStatusPass, "", false, false},
		{"liabilities 0, SIC 6021 → KR K rule not applied", valS("2000"), valS("0"), valS("500"), "6021", FinStatusHold, FinReasonCurrentLiabZero, false, false},
	}
	for _, tc := range rows {
		in := usFin(tc.sic)
		fy := finFY(&in)
		fy.CurrentAssets, fy.CurrentLiabilities, fy.Inventories = tc.ca, tc.cl, tc.inv
		r, err := FinEvaluate(in)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		c := finCheckOf(t, r, FinCheckQuickRatio)
		if c.Status != tc.status || c.Reason != tc.reason {
			t.Errorf("%s: %+v", tc.name, c)
		}
		if got := slices.Contains(r.NotApplicable, FinCheckQuickRatio); got != tc.notApplicale {
			t.Errorf("%s: not applicable list %v", tc.name, r.NotApplicable)
		}
		if got := slices.Contains(c.Missing, "sic"); got != tc.missingSIC {
			t.Errorf("%s: missing %v", tc.name, c.Missing)
		}
		if r.SIC != tc.sic {
			t.Errorf("%s: result sic %q", tc.name, r.SIC)
		}
	}
}

// KR 금융업(K) 규칙이 US 에 새지 않는 것은 위 「liabilities 0」 · 「inventory present」 행이 고정함.
// 반대로 US 의 SIC 규칙이 KR 에 새지 않음: KR K 업종에서 유동 둘 다 없고 재고가 있으면 지금처럼 결측 보류.
func TestFinKRQuickRuleUnaffectedByUS(t *testing.T) {
	in := finBase()
	in.IndustryCode, in.Peers = "64110", finPeers(5, "64190", "100", "100")
	fy := finFY(&in)
	fy.CurrentAssets, fy.CurrentLiabilities, fy.Inventories = nil, nil, valS("0")
	r, err := FinEvaluate(in)
	if c := finCheckOf(t, r, FinCheckQuickRatio); err != nil || c.Status != FinStatusHold || r.SIC != "" {
		t.Fatalf("KR K with inventory = %+v sic %q %v", c, r.SIC, err)
	}
	fy.Inventories = nil
	r, err = FinEvaluate(in)
	if c := finCheckOf(t, r, FinCheckQuickRatio); err != nil || c.Status != FinStatusNotApplicable {
		t.Fatalf("KR K all absent = %+v %v", c, err)
	}
}

func TestFinMarketGuards(t *testing.T) {
	bad := []func(*FinInput){
		func(in *FinInput) { in.Market = "JP" },
		func(in *FinInput) { in.Market, in.SIC = MarketUS, "3571" }, // KSIC 업종 코드가 남아 있음
		func(in *FinInput) { in.SIC = "3571" },
		func(in *FinInput) { in.Market, in.SIC = MarketKR, "6021" },
	}
	for i, f := range bad {
		in := finBase()
		f(&in)
		if _, err := FinEvaluate(in); err == nil {
			t.Errorf("case %d accepted: market %q industry %q sic %q", i, in.Market, in.IndustryCode, in.SIC)
		}
	}
}

// AAPL 실표본 그대로 필터에: 자본잠식 통과(자본총계 값), 당좌비율 = (유동자산 − 재고) ÷ 유동부채.
func TestFinUSFromAAPLSample(t *testing.T) {
	ef := usParse(t, discFixture(t, usFixture))
	subs, err := parseEdgarSubmissions(discFixture(t, "edgar-02-submissions-aapl-excerpt.json"), aaplCIK)
	if err != nil {
		t.Fatal(err)
	}
	in := FinInput{Symbol: "AAPL", AsOf: "2026-12-07", Market: MarketUS, SIC: subs.SIC, LatestFiscalYear: 2026, LatestQuarter: 4, ConvertibleBondChecked: true}
	for _, r := range ef.Reports {
		in.Reports = append(in.Reports, r.Report)
	}
	r, err := FinEvaluate(in)
	if err != nil {
		t.Fatal(err)
	}
	if c := finCheckOf(t, r, FinCheckCapitalImpairment); c.Status != FinStatusPass || c.Value != "112093000000" {
		t.Fatalf("capital = %+v", c)
	}
	want, _ := new(big.Rat).SetString("159316000000/169915000000") // (173857000000 − 14541000000) ÷ 169915000000
	if c := finCheckOf(t, r, FinCheckQuickRatio); c.Status != FinStatusPass || c.Value != want.RatString() {
		t.Fatalf("quick = %+v want %s", c, want.RatString())
	}
	if r.SIC != "3571" || r.NotApplicable != nil {
		t.Fatalf("sic %q not applicable %v", r.SIC, r.NotApplicable)
	}
}

// 합성(오류 · 경계 경로 전용 — edgarSynthFacts 와 같은 관례): 1순위가 그 기말에 충돌(value_conflict)하면 2순위로 가리지 않고 결측.
func TestEdgarUSPriorityConflictNotMasked(t *testing.T) {
	f := func(val int) map[string]any {
		return edgarFact("", "2026-09-26", val, aaplFY2026, 2026, "FY", "10-K", "2026-11-03")
	}
	b, err := json.Marshal(map[string]any{"cik": aaplCIK, "facts": map[string]any{"us-gaap": map[string]any{
		"StockholdersEquity": map[string]any{"units": map[string]any{"USD": []any{f(1), f(2)}}},
		usNCIConcept:         map[string]any{"units": map[string]any{"USD": []any{f(3)}}},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	r := usReport(t, usParse(t, b), 2026, ValKindFY)
	if r.Report.TotalEquity != nil || r.Basis["total_equity"] != "" || !slices.Contains(r.Missing, "total_equity: value_conflict") {
		t.Fatalf("total equity = %s basis %v missing %v", valStr(r.Report.TotalEquity), r.Basis, r.Missing)
	}
}
