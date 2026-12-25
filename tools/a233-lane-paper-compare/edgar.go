package main

// edgar.go 는 EDGAR 응답 해석기와 가져오기임(design D2 · D3, tasks 3.10 의 EDGAR 부분).
// 근거 모양은 표본 실측(2026-12-07, testdata/disclosure/edgar-*)뿐임. 표본에 없는 모양은 추측으로 풀지 않고 오류(확인 불가)로 둠.
// 오류 문구에는 필드 이름 · 위치만 싣고 본문 값은 싣지 않음(Notes 는 공개 접수번호만 담음).

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// discReasonCoverage 는 submissions 의 recent 가 필요한 기간을 덮지 못함(옛 쪽 files 는 읽지 않음)임.
const discReasonCoverage = "submissions_coverage"

var (
	edgarAccnShape   = regexp.MustCompile(`^[0-9]{10}-[0-9]{2}-[0-9]{6}$`)
	edgarCIK10Shape  = regexp.MustCompile(`^[0-9]{10}$`)
	edgarFactsCIKRaw = regexp.MustCompile(`^([0-9]+|"[0-9]+")$`)   // companyfacts cik 의 JSON 원문: 숫자 또는 숫자만 든 문자열
	edgarValShape    = regexp.MustCompile(`^-?[0-9]+(\.[0-9]+)?$`) // companyfacts val: 정수 또는 소수(표본 int 154 · float 75), 지수 표기 없음
	edgarForm4Doc    = regexp.MustCompile(`^xsl[A-Za-z0-9]+/([A-Za-z0-9_-]+\.xml)$`)
	edgarTxCodeShape = regexp.MustCompile(`^[A-Z]$`)
	edgarSICShape    = regexp.MustCompile(`^[0-9]{4}$`) // 표본 AAPL "3571" · JPM "6021"(JSON 문자열)
)

// ---- 티커 → CIK ----

// parseEdgarTickers 는 company_tickers.json 을 티커 → CIK 표로 풂. cik_str 은 JSON 정수(표본). 티커가 겹치면 응답 전체 오류.
func parseEdgarTickers(body []byte) (map[string]int, error) {
	var d map[string]struct {
		CikStr *int    `json:"cik_str"`
		Ticker *string `json:"ticker"`
	}
	if json.Unmarshal(body, &d) != nil || len(d) == 0 {
		return nil, errors.New("tickers: json shape")
	}
	out := map[string]int{}
	for _, v := range d { // 키(응답 값)는 오류 문구에 싣지 않음
		if v.CikStr == nil || v.Ticker == nil || *v.CikStr <= 0 || *v.Ticker == "" {
			return nil, errors.New("tickers: entry fields")
		}
		if _, dup := out[*v.Ticker]; dup {
			return nil, errors.New("tickers: ticker repeated")
		}
		out[*v.Ticker] = *v.CikStr
	}
	return out, nil
}

func (c *discClient) edgarTickers(ctx context.Context) (map[string]int, error) {
	const path = "/files/company_tickers.json"
	body, err := c.get(ctx, &c.edgar, edgarWWWHost, path, nil)
	if err != nil {
		return nil, err
	}
	m, err := parseEdgarTickers(body)
	if err != nil {
		return nil, discSchema(&c.edgar, edgarWWWHost+path, err)
	}
	return m, nil
}

// ---- submissions ----

// EdgarFiling 은 submissions recent 의 한 줄임.
type EdgarFiling struct {
	Accession       string `json:"accession"`
	FilingDate      string `json:"filing_date"`
	ReportDate      string `json:"report_date"`
	Form            string `json:"form"`
	Items           string `json:"items"`
	PrimaryDocument string `json:"primary_document"`
}

// EdgarSubmissions 는 recent 목록과 그 목록이 덮는 범위임. CoveredFrom 은 옛 쪽(files)의 마지막 날 다음 날(옛 쪽이 없으면 빈 값 = 전부).
// 옛 쪽은 읽지 않음 — 그 앞 날짜가 필요한 판정은 확인 불가(OlderFiles 는 기록용 쪽 수).
type EdgarSubmissions struct {
	Filings     []EdgarFiling `json:"filings"`
	CoveredFrom string        `json:"covered_from,omitempty"`
	OlderFiles  int           `json:"older_files"`
	SIC         string        `json:"sic,omitempty"` // 숫자 4자리일 때만, 아니면 ""(없음). 쓰임은 레인 A 의 업종 2자리(Sector — 배선 로트)뿐, 재무 필터는 읽지 않음(US 분기 없음 — 사람 결정 2026-12-07)
}

func parseEdgarSubmissions(body []byte, cik int) (EdgarSubmissions, error) {
	var d struct {
		Cik     *string         `json:"cik"`
		Sic     json.RawMessage `json:"sic"`
		Filings struct {
			Recent struct {
				Accession *[]string `json:"accessionNumber"`
				Filing    *[]string `json:"filingDate"`
				Report    *[]string `json:"reportDate"`
				Form      *[]string `json:"form"`
				Items     *[]string `json:"items"`
				Primary   *[]string `json:"primaryDocument"`
			} `json:"recent"`
			Files []struct {
				FilingTo *string `json:"filingTo"`
			} `json:"files"`
		} `json:"filings"`
	}
	if json.Unmarshal(body, &d) != nil || d.Cik == nil {
		return EdgarSubmissions{}, errors.New("submissions: json shape")
	}
	if *d.Cik != fmt.Sprintf("%010d", cik) {
		return EdgarSubmissions{}, errors.New("submissions: cik differs from request")
	}
	r := d.Filings.Recent
	cols := []*[]string{r.Accession, r.Filing, r.Report, r.Form, r.Items, r.Primary}
	if slices.Contains(cols, nil) {
		return EdgarSubmissions{}, errors.New("submissions: recent column absent")
	}
	n := len(*r.Accession)
	for _, col := range cols {
		if len(*col) != n {
			return EdgarSubmissions{}, errors.New("submissions: recent columns differ in length")
		}
	}
	out := EdgarSubmissions{OlderFiles: len(d.Filings.Files)}
	// SIC 가 없거나 · 문자열이 아니거나 · 숫자 4자리가 아니면 ""(없음) — 해석 실패로 올리지 않음(SIC 하나로 Form 4 · 8-K 까지 잃지 않게)
	if s := ""; json.Unmarshal(d.Sic, &s) == nil && edgarSICShape.MatchString(s) {
		out.SIC = s
	}
	var lastOlder string
	for i, f := range d.Filings.Files {
		if f.FilingTo == nil {
			return EdgarSubmissions{}, fmt.Errorf("submissions: files %d filingTo absent", i)
		}
		if _, err := valParseDay("submissions files filingTo", *f.FilingTo); err != nil {
			return EdgarSubmissions{}, fmt.Errorf("submissions: files %d filingTo shape", i)
		}
		lastOlder = max(lastOlder, *f.FilingTo)
	}
	if lastOlder != "" {
		d, _ := valParseDay("", lastOlder)
		out.CoveredFrom = d.AddDate(0, 0, 1).Format("2006-01-02")
	}
	for i := range n {
		f := EdgarFiling{Accession: (*r.Accession)[i], FilingDate: (*r.Filing)[i], ReportDate: (*r.Report)[i], Form: (*r.Form)[i], Items: (*r.Items)[i], PrimaryDocument: (*r.Primary)[i]}
		if !edgarAccnShape.MatchString(f.Accession) {
			return EdgarSubmissions{}, fmt.Errorf("submissions: recent %d accessionNumber shape", i)
		}
		if _, err := valParseDay("", f.FilingDate); err != nil {
			return EdgarSubmissions{}, fmt.Errorf("submissions: recent %d filingDate shape", i)
		}
		if lastOlder != "" && f.FilingDate <= lastOlder {
			return EdgarSubmissions{}, fmt.Errorf("submissions: recent %d overlaps older files", i)
		}
		out.Filings = append(out.Filings, f)
	}
	return out, nil
}

func (c *discClient) edgarSubmissions(ctx context.Context, cik int) (EdgarSubmissions, error) {
	path := fmt.Sprintf("/submissions/CIK%010d.json", cik)
	body, err := c.get(ctx, &c.edgar, edgarDataHost, path, nil)
	if err != nil {
		return EdgarSubmissions{}, err
	}
	s, err := parseEdgarSubmissions(body, cik)
	if err != nil {
		return EdgarSubmissions{}, discSchema(&c.edgar, edgarDataHost+path, err)
	}
	return s, nil
}

// edgarEarnings8K 는 실적 8-K(항목 목록에 정확히 2.02 가 있는 8-K, 8-K/A 제외)를 recent 순서(최신 먼저) 그대로 돌려줌.
// 분기 대응(직전 연도 같은 분기)은 이 함수 밖 몫임. recent 가 덮지 못한 기간은 CoveredFrom 으로 판단함.
func edgarEarnings8K(s EdgarSubmissions) []EdgarFiling {
	var out []EdgarFiling
	for _, f := range s.Filings {
		if f.Form == "8-K" && slices.Contains(strings.Split(f.Items, ","), "2.02") {
			out = append(out, f)
		}
	}
	return out
}

// ---- Form 4 ----

// edgarForm4Path 는 Form 4 원문 XML 경로임. primaryDocument 의 xsl 변환 머리(xslF345X06/ — 표본)를 떼면 원문 XML.
func edgarForm4Path(cik int, f EdgarFiling) (string, error) {
	m := edgarForm4Doc.FindStringSubmatch(f.PrimaryDocument)
	if m == nil || !edgarAccnShape.MatchString(f.Accession) || cik <= 0 {
		return "", fmt.Errorf("form 4 primary document %w", errUnmeasured)
	}
	return fmt.Sprintf("/Archives/edgar/data/%d/%s/%s", cik, strings.ReplaceAll(f.Accession, "-", ""), m[1]), nil
}

// edgarBool 은 Form 4 관계 불리언임. 표본 표기 true · false(AAPL) · 1 · 0(JPM), 요소 없음은 false(JPM 의 isDirector).
func edgarBool(field string, p *string) (bool, error) {
	if p == nil {
		return false, nil
	}
	switch *p {
	case "true", "1":
		return true, nil
	case "false", "0":
		return false, nil
	}
	return false, fmt.Errorf("form 4: %s boolean shape", field)
}

// parseForm4 는 Form 4 원문 XML 의 비파생 거래(nonDerivativeTransaction)를 Form4Transaction 으로 풂.
// 보유(nonDerivativeHolding) · 파생 표(derivativeTable)는 읽지 않음. 수량은 Form4Transaction 에 칸이 없어 읽지 않음.
// 보고자는 정확히 한 명(여럿인 공동 신고는 표본에 없음).
func parseForm4(body []byte, issuerCIK int, accn string) ([]Form4Transaction, error) {
	var d struct {
		XMLName      xml.Name `xml:"ownershipDocument"`
		DocumentType string   `xml:"documentType"`
		IssuerCik    string   `xml:"issuer>issuerCik"`
		Owners       []struct {
			Cik      string  `xml:"reportingOwnerId>rptOwnerCik"`
			Director *string `xml:"reportingOwnerRelationship>isDirector"`
			Officer  *string `xml:"reportingOwnerRelationship>isOfficer"`
			TenPct   *string `xml:"reportingOwnerRelationship>isTenPercentOwner"`
		} `xml:"reportingOwner"`
		Txs []struct {
			Date string `xml:"transactionDate>value"`
			Code string `xml:"transactionCoding>transactionCode"`
		} `xml:"nonDerivativeTable>nonDerivativeTransaction"`
	}
	if err := xml.NewDecoder(bytes.NewReader(body)).Decode(&d); err != nil {
		return nil, errors.New("form 4: xml shape")
	}
	if d.DocumentType != "4" {
		return nil, fmt.Errorf("form 4: document type %w", errUnmeasured)
	}
	if !edgarCIK10Shape.MatchString(d.IssuerCik) {
		return nil, errors.New("form 4: issuer cik shape")
	}
	if n, _ := strconv.Atoi(d.IssuerCik); n != issuerCIK {
		return nil, errors.New("form 4: issuer cik differs from request")
	}
	if len(d.Owners) != 1 {
		return nil, fmt.Errorf("form 4: reporting owner count %w", errUnmeasured)
	}
	o := d.Owners[0]
	if !edgarCIK10Shape.MatchString(o.Cik) {
		return nil, errors.New("form 4: owner cik shape")
	}
	var rel [3]bool
	for i, b := range []struct {
		name string
		p    *string
	}{{"isOfficer", o.Officer}, {"isDirector", o.Director}, {"isTenPercentOwner", o.TenPct}} {
		v, err := edgarBool(b.name, b.p)
		if err != nil {
			return nil, err
		}
		rel[i] = v
	}
	var out []Form4Transaction
	for i, tx := range d.Txs {
		if _, err := valParseDay("", tx.Date); err != nil {
			return nil, fmt.Errorf("form 4: transaction %d date shape", i)
		}
		if !edgarTxCodeShape.MatchString(tx.Code) {
			return nil, fmt.Errorf("form 4: transaction %d code shape", i)
		}
		out = append(out, Form4Transaction{ReporterID: o.Cik, IsOfficer: rel[0], IsDirector: rel[1], IsTenPercentOwner: rel[2], Code: tx.Code, Date: tx.Date, AccessionNumber: accn})
	}
	return out, nil
}

// edgarForm4Input 은 판정일 기준 30일 창(form4WindowDays — Form4Cluster 와 같은 창)에 접수된 Form 4 를 전부 읽어 Form4Input 을 만듦.
// 창 시작을 recent 가 못 덮거나, 창 안 Form 4 하나라도 읽기 · 해석에 실패하거나, 창 안에 4/A(표본 발췌에 없음)가 있으면
// Responded=false 와 그 사유를 돌려줌(0 건으로 대체하지 않음). 판정일 뒤 접수분은 읽지 않음(as-of).
func (c *discClient) edgarForm4Input(ctx context.Context, symbol string, cik int, subs EdgarSubmissions, asOf string) (Form4Input, error) {
	return c.edgarForm4Read(ctx, symbol, cik, subs, asOf, func(_ EdgarFiling, path string) ([]byte, error) {
		return c.get(ctx, &c.edgar, edgarWWWHost, path, nil)
	})
}

// edgarForm4Read 는 edgarForm4Input 의 몸통임 — 원문 한 건을 받는 자리(get)만 바꿔 공시 세션이 접수번호 캐시를 끼움(W2b). 창 · 4/A · 해석 규칙은 그대로.
func (c *discClient) edgarForm4Read(ctx context.Context, symbol string, cik int, subs EdgarSubmissions, asOf string, get func(f EdgarFiling, path string) ([]byte, error)) (Form4Input, error) {
	unavailable := Form4Input{Symbol: symbol}
	end, err := valParseDay("as-of", asOf)
	if err != nil {
		return unavailable, err
	}
	start := end.AddDate(0, 0, -(form4WindowDays - 1)).Format("2006-01-02")
	subsEndpoint := edgarDataHost + fmt.Sprintf("/submissions/CIK%010d.json", cik)
	if subs.CoveredFrom != "" && subs.CoveredFrom > start {
		return unavailable, discFail(&c.edgar, subsEndpoint, discReasonCoverage, "window start before recent")
	}
	in := Form4Input{Symbol: symbol, Responded: true, Transactions: []Form4Transaction{}}
	for _, f := range subs.Filings {
		if f.FilingDate < start || f.FilingDate > asOf {
			continue
		}
		switch f.Form {
		case "4":
		case "4/A":
			return unavailable, discFail(&c.edgar, subsEndpoint, discReasonUnmeasured, "form 4/A in window")
		default:
			continue
		}
		path, err := edgarForm4Path(cik, f)
		if err != nil {
			return unavailable, discSchema(&c.edgar, edgarWWWHost, err)
		}
		body, err := get(f, path)
		if err != nil {
			return unavailable, err
		}
		txs, err := parseForm4(body, cik, f.Accession)
		if err != nil {
			return unavailable, discSchema(&c.edgar, edgarWWWHost+path, err)
		}
		in.Transactions = append(in.Transactions, txs...)
	}
	return in, nil
}

// ---- companyfacts ----

// EdgarFacts 는 companyfacts 하나에서 만든 정기보고서들과 직전 회계연도 주당 배당임.
type EdgarFacts struct {
	Reports []DiscReport `json:"reports"`
	DiscDPS
	Notes []string `json:"notes,omitempty"` // 버린 접수번호와 이유
	// LatestDropped 는 버린 접수(판정일까지 접수된 10-K · 10-Q 중 fy · fp null · 짝 불일치 · 같은 (회계연도, 종류) 중복 주장) 가운데 접수일이
	// 채택한 최신 보고서(Reports 의 마지막)의 접수일 이상인 것의 접수번호임(여럿이면 접수일이 가장 늦은 것, 없으면 ""). 값이 있으면 Reports 의
	// 마지막은 「가장 최근 공시」 가 아닐 수 있음 — 읽는 자리(레인 A 점수 · 논리 손절)가 결측 edgarMissLatestDropped 로 멈춤(리뷰 C2, 사람 결정 2026-12-21).
	LatestDropped string `json:"latest_dropped,omitempty"`
}

// edgarMissLatestDropped 는 EdgarFacts.LatestDropped 가 있을 때 그 종목의 결측 사유임(0 · 옛 보고서로 채우지 않음).
const edgarMissLatestDropped = "latest_report_dropped"

// US 주당 배당 결측 사유(D10 44).
const (
	edgarDPSAbsentWithHistory = "dps_absent_with_history" // 최근 10-K 에 값이 없지만 최근 3개 회계연도 10-K 안에 배당 값이 있음
	edgarDPSHistoryShort      = "dps_history_short"       // 연속 3개 회계연도 10-K 가 없음 — 무배당을 증명 못 함(Manager 해석)
)

// US 개념 표(us-gaap, 단위 USD). 지배주주 순이익 = NetIncomeLoss, 지배주주 자본 = StockholdersEquity.
// 자본총계 · 유동자산 · 유동부채는 사람 확정 매핑(D10 53). concepts 는 우선순위 순 — 앞 개념이 그 접수번호 · 기말에 사실이 없을 때만 다음을 봄.
// 재고는 접두 규칙(D10 55)이라 표 밖(edgarInventory), 납입자본은 US 에서 쓰지 않음(D10 47 — not_used_us).
// 유동자산 · 유동부채 · 재고는 기록만, 판정에 안 씀 — 레인 A 채점은 읽지 않고 그것을 읽는 레인 B 재무 필터는 KR 전용임(사람 결정 2026-12-07).
// 매출 2순위 Revenues · 지배주주 순이익 2순위 NetIncomeLossAvailableToCommonStockholdersBasic 은 사람 승인 2026-12-23(D10 164) —
// 첫 실측에서 1순위 이름을 안 쓰는 회사가 채점 결측이었음(PEP · ELV · CIEN · CMI). 순이익 2순위는 우선주 배당만큼 작아지는 보수 방향.
// 부채총계는 개념이 하나뿐이고, 그 기말에 사실이 없을 때만 유도함(edgarDerivedLiabilities).
var edgarConcepts = []struct {
	field    string
	concepts []string
	flow     bool
	set      func(*ValReport, *string)
}{
	{"revenue", []string{"RevenueFromContractWithCustomerExcludingAssessedTax", "Revenues"}, true, func(r *ValReport, v *string) { r.Revenue = v }},
	{"operating_income", []string{"OperatingIncomeLoss"}, true, func(r *ValReport, v *string) { r.OperatingIncome = v }},
	{"net_income_owners", []string{"NetIncomeLoss", "NetIncomeLossAvailableToCommonStockholdersBasic"}, true, func(r *ValReport, v *string) { r.NetIncomeOwners = v }},
	{"equity_owners", []string{"StockholdersEquity"}, false, func(r *ValReport, v *string) { r.EquityOwners = v }},
	{edgarLiabilitiesField, []string{"Liabilities"}, false, func(r *ValReport, v *string) { r.TotalLiabilities = v }},
	{edgarTotalEquityField, []string{"StockholdersEquity", "StockholdersEquityIncludingPortionAttributableToNoncontrollingInterest"}, false, func(r *ValReport, v *string) { r.TotalEquity = v }},
	{"current_assets", []string{"AssetsCurrent"}, false, func(r *ValReport, v *string) { r.CurrentAssets = v }},
	{"current_liabilities", []string{"LiabilitiesCurrent"}, false, func(r *ValReport, v *string) { r.CurrentLiabilities = v }},
}

const (
	edgarLiabilitiesField = "total_liabilities"
	edgarTotalEquityField = "total_equity"
	// edgarLSEConcept 은 「부채와 자본 합계」 임 — 회사가 Liabilities 를 안 적을 때 부채총계를 유도하는 데만 씀(사람 승인 2026-12-23, D10 164).
	edgarLSEConcept = "LiabilitiesAndStockholdersEquity"
)

// 흐름 값의 기간 규칙(edgarPick). 기준은 분기 수 × edgarQuarterDays 일.
const (
	edgarQuarterDays = 91
	// edgarFlowToleranceDays 는 재무 항목(매출 · 영업이익 · 순이익)의 허용 폭(± 일)임. 12 · 16주 분기 달력(PEP 83 · 167 · 251일, KR 111 · 195일)을
	// 받으려고 7 에서 28 로 넓힘(사람 승인 2026-12-23, D10 164). 분기 수별 구간이 서로 겹치지 않아야 함(2 × 폭 < 기준 — 시험이 고정).
	edgarFlowToleranceDays = 28
	// edgarNarrowToleranceDays 는 옛 허용 폭임. 주당 배당은 이 폭 그대로이고(이번 변경 밖),
	// 재무 항목이 이 폭 밖에서 받아들여지면 실제 일수를 기록에 남김(DiscReport.WideDays).
	edgarNarrowToleranceDays = 7
)

const (
	edgarInventoryConcept = "InventoryNet"
	edgarInventoryPrefix  = "Inventory"                            // 대소문자 그대로(D10 55)
	edgarDPSCashPaid      = "CommonStockDividendsPerShareCashPaid" // 주당 배당 2순위(D10 56), 단위 USD/shares
)

const edgarDPSConcept = "CommonStockDividendsPerShareDeclared" // 단위 USD/shares

const (
	edgarBasisNoInventory        = "no_inventory_concept"  // 회사 companyfacts 에 Inventory 접두 개념이 하나도 없어 0 으로 정함(D10 55)
	edgarMissInventoryDetailOnly = "inventory_detail_only" // InventoryNet 없이 세부 Inventory 개념만 있음 — 결측(D10 55)
	edgarPaidInNotUsed           = "not_used_us"           // US 는 납입자본을 쓰지 않음(D10 47)
)

// edgarDividendEvidence 는 「배당 이력 있음」의 증거로 세는 us-gaap 개념들임(Manager 해석, 2026-12-07 — 사람 원문 「무배당과 정보없음은 다릅니다」).
// 무배당 0 은 이 목록 어디에도 세 10-K 접수번호의 0 이 아닌 사실이 없을 때만. 주당 값은 edgarDPSConcept 에서만 읽음(다른 개념에서 짓지 않음).
var edgarDividendEvidence = []string{
	edgarDPSConcept, edgarDPSCashPaid, "PaymentsOfDividends", "PaymentsOfDividendsCommonStock",
	"PaymentsOfOrdinaryDividends", "Dividends", "DividendsCommonStock", "DividendsCommonStockCash", "DividendsCash",
}

// edgarNonZero 는 값이 0 이 아닌지 봄. 읽을 수 없는 값은 0 이 아닌 쪽(증거 있음 → 결측)으로 셈 — 0 을 늘리는 쪽으로 틀리지 않게.
func edgarNonZero(v json.Number) bool {
	r, ok := new(big.Rat).SetString(string(v))
	return !ok || r.Sign() != 0
}

// edgarKinds 는 fp → (보고서 종류, 누적 분기 수, 허용 form)임. fy · fp 는 사실이 아니라 **접수 문서**의 회계연도 · 기간임(표본).
var edgarKinds = map[string]struct {
	kind     string
	quarters int
	form     string
}{"Q1": {ValKindQ1, 1, "10-Q"}, "Q2": {ValKindH1, 2, "10-Q"}, "Q3": {ValKindQ3, 3, "10-Q"}, "FY": {ValKindFY, 4, "10-K"}}

type edgarRawFact struct {
	Start *string     `json:"start"`
	End   string      `json:"end"`
	Val   json.Number `json:"val"`
	Accn  string      `json:"accn"`
	Fy    *int        `json:"fy"`
	Fp    *string     `json:"fp"`
	Form  string      `json:"form"`
	Filed string      `json:"filed"`
}

type edgarAccn struct {
	fy               int
	fp               *string
	fyNull           bool
	form, filed, end string
	kind             string
	quarters         int
}

// edgarPick 은 접수번호 하나 · 개념 하나의 값을 고름. 기말(end) 사실만, 흐름은 가장 이른 start(누적)이고 기간이 분기 수 × 91일 ± tol 일이어야 함.
// days 는 흐름 값의 실제 기간(일)임 — 시점 값 · 결측은 0.
func edgarPick(facts []edgarRawFact, accn string, a edgarAccn, flow bool, tol int) (v string, days int, reason string) {
	var hits []edgarRawFact
	for _, f := range facts {
		if f.Accn == accn && f.End == a.end && (f.Start != nil) == flow {
			hits = append(hits, f)
		}
	}
	if len(hits) == 0 {
		return "", 0, "concept_absent"
	}
	if flow {
		minStart := *hits[0].Start
		for _, f := range hits {
			minStart = min(minStart, *f.Start)
		}
		hits = slices.DeleteFunc(hits, func(f edgarRawFact) bool { return *f.Start != minStart })
		s, _ := valParseDay("", minStart)
		e, _ := valParseDay("", a.end)
		days = int(e.Sub(s).Hours() / 24)
		if want := a.quarters * edgarQuarterDays; days < want-tol || days > want+tol {
			return "", 0, "duration_mismatch"
		}
	}
	for _, f := range hits {
		if f.Val != hits[0].Val {
			return "", 0, "value_conflict"
		}
	}
	return string(hits[0].Val), days, ""
}

// edgarOutsideNarrow 는 받아들인 흐름 기간이 옛 허용 폭(± edgarNarrowToleranceDays) 밖인지임 — 밖이면 실제 일수를 기록에 남김.
func edgarOutsideNarrow(days, quarters int) bool {
	want := quarters * edgarQuarterDays
	return days < want-edgarNarrowToleranceDays || days > want+edgarNarrowToleranceDays
}

// edgarPickOrdered 는 우선순위 개념들 중 그 접수번호 · 기말에 사실이 있는 첫 개념의 값과 그 개념 이름임.
// 앞 개념이 concept_absent(개념이 없거나 그 기말 사실이 없음)일 때만 다음을 봄 — 충돌 · 기간 불일치는 뒤 개념으로 가리지 않음.
func edgarPickOrdered(byConcept map[string][]edgarRawFact, concepts []string, accn string, a edgarAccn, flow bool, tol int) (v, concept string, days int, reason string) {
	for _, c := range concepts {
		if v, days, reason = edgarPick(byConcept[c], accn, a, flow, tol); reason != "concept_absent" {
			return v, c, days, reason
		}
	}
	return "", "", 0, reason
}

// edgarDerivedLiabilities 는 회사가 Liabilities 를 그 기말에 안 적었을 때의 부채총계임(사람 승인 2026-12-23, D10 164):
// 부채와 자본 합계(edgarLSEConcept) − 자본총계(그 보고서가 고른 값). 자본총계가 지배주주 자본이면 비지배지분 · 임시 자본이 부채 쪽에 남아
// 부채비율이 높게 나오는 보수 방향임. 자본총계가 결측이거나 합계가 그 기말에 없으면 결측(0 으로 채우지 않음), 합계가 충돌이면 그 사유.
// basis 는 산식 글자(「합계 개념 - 자본총계 개념」)임 — 유도한 값임을 기록에서 가를 수 있게 함.
func edgarDerivedLiabilities(lse []edgarRawFact, accn string, a edgarAccn, equity *string, equityConcept string) (v, basis, reason string) {
	if equity == nil {
		return "", "", "concept_absent"
	}
	total, _, reason := edgarPick(lse, accn, a, false, 0)
	if reason != "" {
		return "", "", reason
	}
	v, err := edgarDecimalSub(total, *equity)
	if err != nil {
		return "", "", "value_shape" // 방어용, 도달 경로 없음 — 두 값 다 read 의 값 모양 검사(edgarValShape)를 지났고 valParseSigned 가 같은 모양(음수 포함)을 받음
	}
	return v, edgarLSEConcept + " - " + equityConcept, ""
}

// edgarDecimalSub 는 10진 글자 a − b 를 10진 글자로 돌려줌(정확한 유리수 — 소수 자릿수는 둘 중 긴 쪽). 자본 잠식 회사의 자본총계가 음수라 부호를 받음.
func edgarDecimalSub(a, b string) (string, error) {
	x, err := valParseSigned("minuend", a)
	if err != nil {
		return "", err
	}
	y, err := valParseSigned("subtrahend", b)
	if err != nil {
		return "", err
	}
	frac := func(s string) int {
		if _, f, ok := strings.Cut(s, "."); ok {
			return len(f)
		}
		return 0
	}
	return new(big.Rat).Sub(x, y).FloatString(max(frac(a), frac(b))), nil
}

// edgarInventory 는 재고 값 · 근거 · 결측 사유임(D10 55). InventoryNet 사실이 그 기말에 있으면 그 값,
// 회사 companyfacts 전체에 Inventory 접두 개념이 하나도 없으면 0(근거 no_inventory_concept), InventoryNet 없이 세부 개념만 있으면
// inventory_detail_only, InventoryNet 개념은 있는데 그 기말 사실이 없으면 그 사유(결측 — 0 으로 채우지 않음).
// 회사 전체에서 봄(접수번호 하나보다 넓어 0 을 덜 만듦 — Manager 해석).
// 기록만, 판정에 안 씀 — 재고를 읽는 레인 B 재무 필터는 KR 전용임(사람 결정 2026-12-07).
func edgarInventory(facts []edgarRawFact, hasNet, hasPrefix bool, accn string, a edgarAccn) (v, basis, reason string) {
	v, _, reason = edgarPick(facts, accn, a, false, 0)
	switch {
	case reason == "":
		return v, edgarInventoryConcept, ""
	case !hasPrefix:
		return "0", edgarBasisNoInventory, ""
	case !hasNet:
		return "", "", edgarMissInventoryDetailOnly
	}
	return "", "", reason
}

// parseEdgarFactsCIK 는 companyfacts 맨 위 cik 칸의 JSON 원문을 정수로 읽음. EDGAR 가 cik 를 숫자로도 문자열로도 보냄(2026-12-25 실측 문자열 5사) —
// 둘 다 받아 숫자로 비교함. 원문 글자로 판정하므로 부호 · 소수 · 지수 · 공백 · 이스케이프가 든 것은 거절함.
func parseEdgarFactsCIK(raw json.RawMessage) (int, bool) {
	if !edgarFactsCIKRaw.Match(raw) {
		return 0, false
	}
	n, err := strconv.Atoi(strings.Trim(string(raw), `"`))
	return n, err == nil // 오류는 정수 범위 초과뿐
}

// parseEdgarFacts 는 companyfacts 를 정기보고서들로 풂. 10-K · 10-Q 만(10-K/A 등 정정 · 8-K 는 버림), 판정일까지 접수된 것만,
// 접수번호마다 기말 = 그 접수번호 사실 중 가장 늦은 end(비교 기간 사실도 같은 접수번호를 씀 — 표본).
// 같은 (회계연도, 종류) 를 두 접수번호가 주장하면 둘 다 버림. 주당 배당은 판정일까지 가장 늦게 접수된 10-K 의 연간 값.
func parseEdgarFacts(body []byte, cik int, asOf, observedAt string) (EdgarFacts, error) {
	if _, err := valParseDay("as-of", asOf); err != nil {
		return EdgarFacts{}, err
	}
	var d struct {
		Cik   json.RawMessage `json:"cik"`
		Facts map[string]map[string]struct {
			Units map[string][]edgarRawFact `json:"units"`
		} `json:"facts"`
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	if dec.Decode(&d) != nil {
		return EdgarFacts{}, errors.New("companyfacts: json shape")
	}
	got, ok := parseEdgarFactsCIK(d.Cik)
	if !ok {
		return EdgarFacts{}, errors.New("companyfacts: json shape")
	}
	if got != cik {
		return EdgarFacts{}, errors.New("companyfacts: cik differs from request")
	}
	us, ok := d.Facts["us-gaap"]
	if !ok {
		return EdgarFacts{}, fmt.Errorf("companyfacts: us-gaap %w", errUnmeasured)
	}
	byConcept := map[string][]edgarRawFact{}
	read := func(concept, unit string) error {
		facts := us[concept].Units[unit]
		for i, f := range facts {
			if !edgarAccnShape.MatchString(f.Accn) || !edgarValShape.MatchString(string(f.Val)) {
				return fmt.Errorf("companyfacts: %s %d accn or val shape", concept, i)
			}
			for _, day := range []string{f.End, f.Filed} {
				if _, err := valParseDay("", day); err != nil {
					return fmt.Errorf("companyfacts: %s %d date shape", concept, i)
				}
			}
			if f.Start != nil {
				if _, err := valParseDay("", *f.Start); err != nil || *f.Start > f.End {
					return fmt.Errorf("companyfacts: %s %d start shape", concept, i)
				}
			}
		}
		byConcept[concept] = facts
		return nil
	}
	for _, c := range edgarConcepts {
		for _, concept := range c.concepts {
			if err := read(concept, "USD"); err != nil {
				return EdgarFacts{}, err
			}
		}
	}
	for _, c := range []string{edgarInventoryConcept, edgarLSEConcept} {
		if err := read(c, "USD"); err != nil {
			return EdgarFacts{}, err
		}
	}
	for _, c := range []string{edgarDPSConcept, edgarDPSCashPaid} {
		if err := read(c, "USD/shares"); err != nil {
			return EdgarFacts{}, err
		}
	}
	_, hasNet := us[edgarInventoryConcept]
	hasPrefix := false
	for k := range us {
		hasPrefix = hasPrefix || strings.HasPrefix(k, edgarInventoryPrefix)
	}

	// 접수번호별 머리(fy · fp · form · filed 일치 확인)와 기말.
	accns := map[string]*edgarAccn{}
	var order []string
	for _, facts := range byConcept {
		for _, f := range facts {
			if f.Form != "10-K" && f.Form != "10-Q" {
				continue
			}
			a, seen := accns[f.Accn]
			if !seen {
				a = &edgarAccn{fyNull: f.Fy == nil, fp: f.Fp, form: f.Form, filed: f.Filed, end: f.End}
				if f.Fy != nil {
					a.fy = *f.Fy
				}
				accns[f.Accn] = a
				order = append(order, f.Accn)
				continue
			}
			if (f.Fy == nil) != a.fyNull || (f.Fy != nil && *f.Fy != a.fy) || (f.Fp == nil) != (a.fp == nil) || (f.Fp != nil && *f.Fp != *a.fp) || f.Form != a.form || f.Filed != a.filed {
				return EdgarFacts{}, errors.New("companyfacts: accession header differs between facts")
			}
			a.end = max(a.end, f.End)
		}
	}
	slices.Sort(order)

	var out EdgarFacts
	byKey := map[string][]string{} // "fy kind" → 접수번호들
	// dropped 는 버린 접수 중 접수일이 가장 늦은 것임(같은 날이면 먼저 본 것 — order · keys 가 정렬돼 있어 결정적). 판정일 뒤 접수는 버림이 아니라 아직 없는 것.
	dropped := ""
	drop := func(accn string) {
		if dropped == "" || accns[accn].filed > accns[dropped].filed {
			dropped = accn
		}
	}
	for _, accn := range order {
		a := accns[accn]
		if a.filed > asOf {
			continue
		}
		if a.fyNull || a.fp == nil {
			out.Notes = append(out.Notes, accn+": fy or fp null")
			drop(accn)
			continue
		}
		k, ok := edgarKinds[*a.fp]
		if !ok || k.form != a.form {
			out.Notes = append(out.Notes, accn+": fp and form not a measured pair")
			drop(accn)
			continue
		}
		a.kind, a.quarters = k.kind, k.quarters
		key := fmt.Sprintf("%d %s", a.fy, a.kind)
		byKey[key] = append(byKey[key], accn)
	}
	keys := make([]string, 0, len(byKey))
	for k := range byKey {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	var latestFY string // 판정일까지 가장 늦게 접수된 10-K
	for _, key := range keys {
		if len(byKey[key]) > 1 {
			out.Notes = append(out.Notes, key+": claimed by "+strings.Join(byKey[key], ", ")+" — dropped")
			for _, accn := range byKey[key] {
				drop(accn)
			}
			continue
		}
		accn := byKey[key][0]
		a := accns[accn]
		r := DiscReport{Report: ValReport{FiscalYear: a.fy, Kind: a.kind, Currency: "USD", FilingID: accn, Period: key, ObservedAt: observedAt}}
		r.Basis = map[string]string{}
		liabilitiesAbsent := false
		r.FlowDays = map[string]int{}
		for _, c := range edgarConcepts {
			v, concept, days, reason := edgarPickOrdered(byConcept, c.concepts, accn, *a, c.flow, edgarFlowToleranceDays)
			switch {
			case reason == "concept_absent" && c.field == edgarLiabilitiesField:
				liabilitiesAbsent = true // 자본총계를 고른 뒤 아래에서 유도 — 충돌 · 그 밖 사유는 유도로 가리지 않음
			case reason != "":
				r.Missing = append(r.Missing, c.field+": "+reason)
			default:
				c.set(&r.Report, &v)
				r.Basis[c.field] = concept
				if c.flow {
					r.FlowDays[c.field] = days
				}
				if c.flow && edgarOutsideNarrow(days, a.quarters) {
					if r.WideDays == nil {
						r.WideDays = map[string]int{}
					}
					r.WideDays[c.field] = days
				}
			}
		}
		if liabilitiesAbsent {
			if v, basis, reason := edgarDerivedLiabilities(byConcept[edgarLSEConcept], accn, *a, r.Report.TotalEquity, r.Basis[edgarTotalEquityField]); reason != "" {
				r.Missing = append(r.Missing, edgarLiabilitiesField+": "+reason)
			} else {
				r.Report.TotalLiabilities = &v
				r.Basis[edgarLiabilitiesField] = basis
			}
		}
		if v, basis, reason := edgarInventory(byConcept[edgarInventoryConcept], hasNet, hasPrefix, accn, *a); reason != "" {
			r.Missing = append(r.Missing, "inventories: "+reason)
		} else {
			r.Report.Inventories = &v
			r.Basis["inventories"] = basis
		}
		r.Missing = append(r.Missing, "paid_in_capital: "+edgarPaidInNotUsed)
		slices.Sort(r.Missing)
		out.Reports = append(out.Reports, r)
		if a.kind == ValKindFY && (latestFY == "" || a.filed > accns[latestFY].filed) {
			latestFY = accn
		}
	}
	kindOrder := map[string]int{ValKindQ1: 1, ValKindH1: 2, ValKindQ3: 3, ValKindFY: 4}
	slices.SortFunc(out.Reports, func(x, y DiscReport) int {
		if x.Report.FiscalYear != y.Report.FiscalYear {
			return x.Report.FiscalYear - y.Report.FiscalYear
		}
		return kindOrder[x.Report.Kind] - kindOrder[y.Report.Kind]
	})
	// 채택한 최신 보고서보다 늦게(같은 날 포함 — 같은 날은 앞뒤를 가를 수 없음) 접수된 버린 접수가 있으면 표지. 채택분이 없으면 읽는 자리가 no_periodic_report 로 멈춤.
	if n := len(out.Reports); n > 0 && dropped != "" && accns[dropped].filed >= accns[out.Reports[n-1].Report.FilingID].filed {
		out.LatestDropped = dropped
	}

	var evidence []edgarRawFact // 단위 무관(USD · USD/shares 등) — 있는지만 셈
	for _, c := range edgarDividendEvidence {
		for _, facts := range us[c].Units {
			evidence = append(evidence, facts...)
		}
	}
	out.DiscDPS = edgarDPS(byConcept, evidence, accns, byKey, latestFY, observedAt)
	return out, nil
}

// dividendUSNoDividendFiscalYears 는 US 무배당(no_dividend_3y) 판정에 보는 회계연도 수임(fy · fy−1 · fy−2 — 사람 표 행 41, R1m 이 식 안 숫자를 이름으로 뽑음).
const dividendUSNoDividendFiscalYears = 3

// edgarDPS 는 판정일까지 가장 늦게 접수된 10-K 의 주당 배당임(D10 44 · 56). 그 10-K 에 Declared 값이 있으면 그 값(reported),
// Declared 사실이 없고 CashPaid 값이 있으면 그 값(cash_paid — 지급 기준 표시),
// 둘 다 없으면(concept_absent) 회계연도 fy · fy−1 · fy−2 의 10-K(각각 한 접수번호)를 보고
// 셋 어디에도 배당 증거(edgarDividendEvidence 의 0 이 아닌 사실)가 없을 때만 0(no_dividend_3y), 하나라도 있으면 결측,
// 세 해 중 빈 해가 있으면 결측. 증거는 그 접수번호의 모든 기간을 셈(최근 10-K 의 비교 기간 값도 이력임).
func edgarDPS(byConcept map[string][]edgarRawFact, evidence []edgarRawFact, accns map[string]*edgarAccn, byKey map[string][]string, latestFY, observedAt string) DiscDPS {
	if latestFY == "" {
		return dpsMissing("dps_no_annual_report")
	}
	a := accns[latestFY]
	f := ValFact{Name: "dps", Unit: "USD", FilingID: latestFY, Period: a.end, ObservedAt: observedAt}
	// 주당 배당은 옛 허용 폭 그대로임 — 폭을 넓힌 것은 재무 항목뿐(사람 승인 2026-12-23, D10 164).
	v, concept, _, reason := edgarPickOrdered(byConcept, []string{edgarDPSConcept, edgarDPSCashPaid}, latestFY, *a, true, edgarNarrowToleranceDays)
	if reason == "" {
		f.Value = v
		if concept == edgarDPSCashPaid {
			return dpsCashPaid(f)
		}
		return dpsReported(f)
	}
	if reason != "concept_absent" {
		return dpsMissing("dps_" + reason)
	}
	var three []string
	for y := a.fy; y > a.fy-dividendUSNoDividendFiscalYears; y-- {
		ks := byKey[fmt.Sprintf("%d %s", y, ValKindFY)]
		if len(ks) != 1 {
			return dpsMissing(edgarDPSHistoryShort)
		}
		three = append(three, ks[0])
	}
	if slices.ContainsFunc(evidence, func(x edgarRawFact) bool { return slices.Contains(three, x.Accn) && edgarNonZero(x.Val) }) {
		return dpsMissing(edgarDPSAbsentWithHistory)
	}
	return dpsNoDividend3y(f)
}

func (c *discClient) edgarCompanyFacts(ctx context.Context, cik int, asOf, observedAt string) (EdgarFacts, error) {
	path := fmt.Sprintf("/api/xbrl/companyfacts/CIK%010d.json", cik)
	body, err := c.get(ctx, &c.edgar, edgarDataHost, path, nil)
	if err != nil {
		return EdgarFacts{}, err
	}
	ef, err := parseEdgarFacts(body, cik, asOf, observedAt)
	if err != nil {
		return EdgarFacts{}, discSchema(&c.edgar, edgarDataHost+path, err)
	}
	return ef, nil
}
