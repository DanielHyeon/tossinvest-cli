package main

// opendart.go 는 OpenDART 응답 해석기와 가져오기임(design D2 · D3 · D6, tasks 3.10 의 OpenDART 부분).
// 근거 모양은 표본 실측(2026-12-07, analysis/measurements/disclosure-samples-2026-12-07.md · testdata/disclosure/dart-*)뿐임.
// 표본에 없는 모양(표기 밖 숫자, 처음 보는 필드 값)은 추측으로 풀지 않고 오류(확인 불가)로 둠.
// 오류 문구에는 필드 이름 · 행 번호만 싣고 본문 값은 싣지 않음.

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// 정기보고서 코드. 네 모양 모두 표본 실측(11011 · 11014 는 첫 표본, 11013 · 11012 는 D10 41 표본 dart-09~12).
const (
	dartReprtFY = "11011"
	dartReprtH1 = "11012" // 반기
	dartReprtQ1 = "11013" // 1분기
	dartReprtQ3 = "11014"
)

var (
	dartCorpCodeShape  = regexp.MustCompile(`^[0-9]{8}$`)
	dartStockCodeShape = regexp.MustCompile(`^[0-9A-Z]{6}$`) // 전체 corpCode 표본: 숫자 6자리 3,945 · 영숫자 6자리 79
	dartRceptNoShape   = regexp.MustCompile(`^[0-9]{14}$`)
	dartDateShape      = regexp.MustCompile(`^[0-9]{8}$`)
	dartAmountShape    = regexp.MustCompile(`^-?[0-9]+$`)               // fnlttSinglAcntAll 금액: 부호 있는 정수, 쉼표 없음
	dartGroupedShape   = regexp.MustCompile(`^[0-9]{1,3}(,[0-9]{3})*$`) // alotMatter · stockTotqySttus 숫자: 세 자리 쉼표
	dartStlmDtShape    = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}$`)
)

// dartCorpCodeMaxXML 은 corpCode zip 안 XML 의 풀린 크기 상한임(표본 30,433,188 B).
const dartCorpCodeMaxXML = 128 << 20

// ---- corpCode ----

// parseDartCorpCodes 는 corpCode.xml zip 을 종목코드 → 고유번호 표로 풂. 상장 종목(종목코드 있음)만 담음.
// 멤버는 CORPCODE.xml 하나여야 하고, 종목코드가 겹치면 고르지 않고 응답 전체를 오류로 둠(표본 전체에 겹침 0).
func parseDartCorpCodes(body []byte) (map[string]string, error) {
	zr, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		return nil, errors.New("corpCode: not a zip")
	}
	if len(zr.File) != 1 || zr.File[0].Name != "CORPCODE.xml" {
		return nil, errors.New("corpCode: want exactly one member CORPCODE.xml")
	}
	rc, err := zr.File[0].Open()
	if err != nil {
		return nil, errors.New("corpCode: member not readable")
	}
	defer rc.Close()
	raw, err := io.ReadAll(io.LimitReader(rc, dartCorpCodeMaxXML+1))
	if err != nil || len(raw) > dartCorpCodeMaxXML {
		return nil, errors.New("corpCode: member not readable or too large")
	}
	var doc struct {
		List []struct {
			CorpCode  string `xml:"corp_code"`
			StockCode string `xml:"stock_code"`
		} `xml:"list"`
	}
	if err := xml.Unmarshal(raw, &doc); err != nil {
		return nil, errors.New("corpCode: xml shape")
	}
	out := map[string]string{}
	for i, l := range doc.List {
		if !dartCorpCodeShape.MatchString(l.CorpCode) {
			return nil, fmt.Errorf("corpCode: list %d corp_code shape", i)
		}
		stock := strings.TrimSpace(l.StockCode) // 비상장은 공백 한 칸(표본)
		if stock == "" {
			continue
		}
		if !dartStockCodeShape.MatchString(stock) {
			return nil, fmt.Errorf("corpCode: list %d stock_code shape", i)
		}
		if _, dup := out[stock]; dup {
			return nil, fmt.Errorf("corpCode: list %d stock_code repeated", i)
		}
		out[stock] = l.CorpCode
	}
	if len(out) == 0 {
		return nil, errors.New("corpCode: no listed company")
	}
	return out, nil
}

// dartCorpCodes 는 corpCode.xml 을 읽음. 성공 본문은 zip(PK), 오류 본문은 HTTP 200 + XML <result><status>(표본 dart-00).
func (c *discClient) dartCorpCodes(ctx context.Context) (map[string]string, error) {
	const path = "/api/corpCode.xml"
	endpoint := dartHost + path
	body, err := c.get(ctx, &c.dart, dartHost, path, nil)
	if err != nil {
		return nil, err
	}
	if !bytes.HasPrefix(body, []byte("PK")) {
		var res struct {
			Status *string `xml:"status"`
		}
		if xml.Unmarshal(body, &res) != nil || res.Status == nil {
			return nil, discFail(&c.dart, endpoint, discReasonSchema, "neither zip nor status xml")
		}
		if err := c.dartStatus(endpoint, *res.Status); err != nil {
			return nil, err
		}
		return nil, discFail(&c.dart, endpoint, discReasonSchema, "status ok without zip")
	}
	m, err := parseDartCorpCodes(body)
	if err != nil {
		return nil, discSchema(&c.dart, endpoint, err)
	}
	return m, nil
}

// ---- 기업개황 ----

// DartCompany 는 기업개황에서 쓰는 값임. IndustryCode 는 원문 그대로(빈 값이면 빈 값 — 업종을 추측하지 않음, design D6).
type DartCompany struct {
	CorpCode     string `json:"corp_code"`
	StockCode    string `json:"stock_code"`
	IndustryCode string `json:"industry_code"`
}

func parseDartCompany(body []byte, corp string) (DartCompany, error) {
	var d struct {
		CorpCode   *string `json:"corp_code"`
		StockCode  *string `json:"stock_code"`
		IndutyCode *string `json:"induty_code"`
	}
	if json.Unmarshal(body, &d) != nil || d.CorpCode == nil || d.StockCode == nil || d.IndutyCode == nil {
		return DartCompany{}, errors.New("company: json shape")
	}
	if *d.CorpCode != corp {
		return DartCompany{}, errors.New("company: corp_code differs from request")
	}
	return DartCompany{CorpCode: *d.CorpCode, StockCode: *d.StockCode, IndustryCode: *d.IndutyCode}, nil
}

func (c *discClient) dartCompany(ctx context.Context, corp string) (DartCompany, error) {
	const path = "/api/company.json"
	if !dartCorpCodeShape.MatchString(corp) {
		return DartCompany{}, errors.New("a233: opendart corp code shape")
	}
	body, err := c.dartJSONBody(ctx, path, url.Values{"corp_code": {corp}})
	if err != nil {
		return DartCompany{}, err
	}
	co, err := parseDartCompany(body, corp)
	if err != nil {
		return DartCompany{}, discSchema(&c.dart, dartHost+path, err)
	}
	return co, nil
}

// ---- 단일회사 전체 재무제표(fnlttSinglAcntAll, 연결 CFS) ----

// DiscReport 는 정기보고서 하나의 정규화 값과 결측 사유(「항목: 사유」, 정렬)임.
type DiscReport struct {
	Report  ValReport `json:"report"`
	Missing []string  `json:"missing,omitempty"`
	// Basis 는 항목 → 값의 근거(EDGAR 만): 값을 읽은 us-gaap 개념 이름, 또는 사실 없이 정한 값의 근거 코드(재고 0 = no_inventory_concept).
	Basis map[string]string `json:"basis,omitempty"`
	// WideDays 는 항목 → 흐름 값의 실제 기간(일)임(EDGAR 만) — 옛 허용 폭 ± 7일 밖에서 받아들인 값만 적음(사람 승인 2026-12-23, D10 164).
	WideDays map[string]int `json:"wide_duration_days,omitempty"`
	// FlowDays 는 항목 → 받아들인 흐름 값 전부의 실제 기간(일)임(EDGAR 만) — 전년 같은 분기와 길이를 견주는 데 씀(laneABases). 기록에 싣지 않음.
	FlowDays map[string]int `json:"-"`
}

// 결측 사유.
const (
	dartMissAbsent    = "account_absent"        // 그 재무제표에 그 account_id 가 없음
	dartMissEmpty     = "amount_empty"          // 금액이 빈 문자열
	dartMissDuplicate = "duplicate_account_id"  // 한 재무제표 안에 같은 account_id 가 둘 이상 — 고르지 않음
	dartMissConflict  = "operating_id_conflict" // 영업이익 두 ID 의 값이 다름 — 고르지 않음
)

// dartAccount 는 ValReport 항목 하나와 그 account_id 들임. flow 면 손익계산서(IS, 없으면 CIS), 아니면 재무상태표(BS).
// 영업이익만 ID 가 둘(삼성 dart_OperatingIncomeLoss · KB ifrs-full_ProfitLossFromOperatingActivities — 표본).
type dartAccount struct {
	name string
	ids  []string
	flow bool
	set  func(*ValReport, *string)
}

var dartAccounts = []dartAccount{
	{"revenue", []string{"ifrs-full_Revenue"}, true, func(r *ValReport, v *string) { r.Revenue = v }},
	{"operating_income", []string{"dart_OperatingIncomeLoss", "ifrs-full_ProfitLossFromOperatingActivities"}, true, func(r *ValReport, v *string) { r.OperatingIncome = v }},
	{"net_income_owners", []string{"ifrs-full_ProfitLossAttributableToOwnersOfParent"}, true, func(r *ValReport, v *string) { r.NetIncomeOwners = v }},
	{"equity_owners", []string{"ifrs-full_EquityAttributableToOwnersOfParent"}, false, func(r *ValReport, v *string) { r.EquityOwners = v }},
	{"total_equity", []string{"ifrs-full_Equity"}, false, func(r *ValReport, v *string) { r.TotalEquity = v }},
	{"paid_in_capital", []string{"ifrs-full_IssuedCapital"}, false, func(r *ValReport, v *string) { r.PaidInCapital = v }},
	{"total_liabilities", []string{"ifrs-full_Liabilities"}, false, func(r *ValReport, v *string) { r.TotalLiabilities = v }},
	{"current_assets", []string{"ifrs-full_CurrentAssets"}, false, func(r *ValReport, v *string) { r.CurrentAssets = v }},
	{"inventories", []string{"ifrs-full_Inventories"}, false, func(r *ValReport, v *string) { r.Inventories = v }},
	{"current_liabilities", []string{"ifrs-full_CurrentLiabilities"}, false, func(r *ValReport, v *string) { r.CurrentLiabilities = v }},
}

type dartAcntRow struct {
	RceptNo   string  `json:"rcept_no"`
	ReprtCode string  `json:"reprt_code"`
	BsnsYear  string  `json:"bsns_year"`
	CorpCode  string  `json:"corp_code"`
	SjDiv     string  `json:"sj_div"`
	AccountID string  `json:"account_id"`
	Currency  string  `json:"currency"`
	Thstrm    *string `json:"thstrm_amount"`
	ThstrmAdd *string `json:"thstrm_add_amount"` // 분기 · 반기 보고서 손익의 누적(표본 11013 · 11012 · 11014)
}

// dartAmount 는 행 하나의 쓸 금액을 고름. 사업보고서는 thstrm_amount, 분기 · 반기 보고서(11013 · 11012 · 11014) 손익은
// 회계연도 첫날부터의 누적 thstrm_add_amount(thstrm_amount 는 그 분기 3개월 — 표본 삼성 Σ 3개월 = 3분기 누적),
// 재무상태표는 기말 thstrm_amount.
func dartAmount(row dartAcntRow, reprt string, flow bool) *string {
	if reprt != dartReprtFY && flow {
		return row.ThstrmAdd
	}
	return row.Thstrm
}

// parseDartFinancials 는 fnlttSinglAcntAll 응답 하나를 ValReport 로 풂. 행은 모두 요청한 회사 · 연도 · 보고서여야 하고
// 접수번호 · 통화(KRW)가 서로 같아야 함. 값은 sj_div 로 먼저 거른 뒤 account_id 로 찾음(자본변동표 SCE 는 같은 ID 를 반복함).
func parseDartFinancials(body []byte, corp string, year int, reprt, observedAt string) (DiscReport, error) {
	kind := map[string]string{dartReprtFY: ValKindFY, dartReprtQ1: ValKindQ1, dartReprtH1: ValKindH1, dartReprtQ3: ValKindQ3}[reprt]
	if kind == "" {
		return DiscReport{}, fmt.Errorf("fnltt: report code %w", errUnmeasured)
	}
	var d struct {
		List []dartAcntRow `json:"list"`
	}
	if json.Unmarshal(body, &d) != nil {
		return DiscReport{}, errors.New("fnltt: json shape")
	}
	if len(d.List) == 0 {
		return DiscReport{}, errors.New("fnltt: empty list")
	}
	first := d.List[0]
	if !dartRceptNoShape.MatchString(first.RceptNo) {
		return DiscReport{}, errors.New("fnltt: rcept_no shape")
	}
	if first.Currency != "KRW" {
		return DiscReport{}, fmt.Errorf("fnltt: currency %w", errUnmeasured)
	}
	hasIS := false
	for i, r := range d.List {
		switch {
		case r.ReprtCode != reprt:
			return DiscReport{}, fmt.Errorf("fnltt: row %d reprt_code differs from request", i)
		case r.BsnsYear != strconv.Itoa(year):
			return DiscReport{}, fmt.Errorf("fnltt: row %d bsns_year differs from request", i)
		case r.CorpCode != corp:
			return DiscReport{}, fmt.Errorf("fnltt: row %d corp_code differs from request", i)
		case r.RceptNo != first.RceptNo:
			return DiscReport{}, fmt.Errorf("fnltt: row %d rcept_no differs", i)
		case r.Currency != first.Currency:
			return DiscReport{}, fmt.Errorf("fnltt: row %d currency differs", i)
		}
		hasIS = hasIS || r.SjDiv == "IS"
	}
	flowDiv := "CIS" // 손익계산서(IS)가 따로 있으면 IS, 없으면 포괄손익계산서(CIS) — KB 표본은 CIS 만
	if hasIS {
		flowDiv = "IS"
	}

	out := DiscReport{Report: ValReport{FiscalYear: year, Kind: kind, Currency: first.Currency, FilingID: first.RceptNo,
		Period: fmt.Sprintf("%d %s", year, kind), ObservedAt: observedAt}}
	for _, a := range dartAccounts {
		div := "BS"
		if a.flow {
			div = flowDiv
		}
		// ID 마다 값 하나를 찾음. 중복은 다른 ID 에 값이 있어도 그 항목 전체를 결측으로 둠(고르지 않음).
		var found []string
		dup, empty := false, false
		for _, id := range a.ids {
			var hits []dartAcntRow
			for _, r := range d.List {
				if r.SjDiv == div && r.AccountID == id {
					hits = append(hits, r)
				}
			}
			if len(hits) == 0 {
				continue
			}
			if len(hits) > 1 {
				dup = true
				continue
			}
			v := dartAmount(hits[0], reprt, a.flow)
			if v == nil {
				return DiscReport{}, fmt.Errorf("fnltt: %s amount field %w", a.name, errUnmeasured)
			}
			if *v == "" {
				empty = true
				continue
			}
			if !dartAmountShape.MatchString(*v) {
				return DiscReport{}, fmt.Errorf("fnltt: %s amount shape", a.name)
			}
			found = append(found, *v)
		}
		switch {
		case dup:
			out.Missing = append(out.Missing, a.name+": "+dartMissDuplicate)
		case len(found) == 0 && empty:
			out.Missing = append(out.Missing, a.name+": "+dartMissEmpty)
		case len(found) == 0:
			out.Missing = append(out.Missing, a.name+": "+dartMissAbsent)
		case slices.ContainsFunc(found, func(v string) bool { return v != found[0] }):
			out.Missing = append(out.Missing, a.name+": "+dartMissConflict)
		default:
			v := found[0]
			a.set(&out.Report, &v)
		}
	}
	slices.Sort(out.Missing)
	return out, nil
}

// dartFinancials 는 연결재무제표(fs_div=CFS — 표본과 같음)를 읽음. 보고서 코드는 네 정기보고서만, 그 밖은 요청 전에 거절함.
func (c *discClient) dartFinancials(ctx context.Context, corp string, year int, reprt, observedAt string) (DiscReport, error) {
	const path = "/api/fnlttSinglAcntAll.json"
	switch reprt {
	case dartReprtFY, dartReprtQ1, dartReprtH1, dartReprtQ3:
	default:
		return DiscReport{}, fmt.Errorf("a233: opendart report code %q unknown", reprt)
	}
	if !dartCorpCodeShape.MatchString(corp) || year < 2000 || year > 9999 {
		return DiscReport{}, errors.New("a233: opendart corp code or year shape")
	}
	body, err := c.dartJSONBody(ctx, path, url.Values{"corp_code": {corp}, "bsns_year": {strconv.Itoa(year)}, "reprt_code": {reprt}, "fs_div": {"CFS"}})
	if err != nil {
		return DiscReport{}, err
	}
	r, err := parseDartFinancials(body, corp, year, reprt, observedAt)
	if err != nil {
		return DiscReport{}, discSchema(&c.dart, dartHost+path, err)
	}
	return r, nil
}

// ---- 배당(alotMatter) · 주식 총수(stockTotqySttus) ----

// alotMatter 의 주당 현금배당금 결측 사유.
const (
	dartDPSDashWithHistory = "dps_dash_with_history" // 당기 "-" 인데 전기 · 전전기에 값 — 정보 없음(무배당으로 보지 않음)
	dartDPSAbsent          = "dps_row_absent"        // 표 자체가 없음 — 무배당의 증거가 아님(D10 44)
	dartDPSDuplicate       = "dps_row_duplicate"
	dartDPSSe              = "주당 현금배당금(원)"
	dartCommonStock        = "보통주"
)

type dartSeRow struct {
	RceptNo  string `json:"rcept_no"`
	CorpCode string `json:"corp_code"`
	Se       string `json:"se"`
	StockKnd string `json:"stock_knd"`
	Thstrm   string `json:"thstrm"`
	StlmDt   string `json:"stlm_dt"`
}

// dartGrouped 는 세 자리 쉼표 정수를 쉼표 없는 문자열로 바꿈. "-" 는 nil(결측), 그 밖 표기는 오류.
func dartGrouped(field, v string) (*string, error) {
	if v == "-" {
		return nil, nil
	}
	if !dartGroupedShape.MatchString(v) {
		return nil, fmt.Errorf("%s: number shape", field)
	}
	s := strings.ReplaceAll(v, ",", "")
	return &s, nil
}

func dartSeRows(body []byte, corp, what string) ([]dartSeRow, error) {
	var d struct {
		List []dartSeRow `json:"list"`
	}
	if json.Unmarshal(body, &d) != nil {
		return nil, fmt.Errorf("%s: json shape", what)
	}
	for i, r := range d.List {
		if r.CorpCode != corp {
			return nil, fmt.Errorf("%s: row %d corp_code differs from request", what, i)
		}
		if !dartRceptNoShape.MatchString(r.RceptNo) || r.RceptNo != d.List[0].RceptNo {
			return nil, fmt.Errorf("%s: row %d rcept_no shape or differs", what, i)
		}
		if !dartStlmDtShape.MatchString(r.StlmDt) {
			return nil, fmt.Errorf("%s: row %d stlm_dt shape", what, i)
		}
	}
	return d.List, nil
}

// parseDartDPS 는 보통주 주당 현금배당금을 풂. se 는 정확히 「주당 현금배당금(원)」만(부분 일치 없음).
// 세 칸(당기 thstrm · 전기 frmtrm · 전전기 lwfr)을 다 읽음(D10 44): 당기 값 → 그 값, 셋 다 "-" → 0(no_dividend_3y),
// 당기만 "-" 이고 전기나 전전기에 값 → 결측. 세 칸 중 하나라도 모양 밖이면 오류.
// Period 는 결산일(stlm_dt) — 기간 이름표로만 쓰고 배당락일 · 기준일로 쓰지 않음.
func parseDartDPS(body []byte, corp, observedAt string) (DiscDPS, error) {
	var d struct {
		List []struct {
			dartSeRow
			Frmtrm string `json:"frmtrm"`
			Lwfr   string `json:"lwfr"`
		} `json:"list"`
	}
	if _, err := dartSeRows(body, corp, "alotMatter"); err != nil {
		return DiscDPS{}, err
	}
	if json.Unmarshal(body, &d) != nil {
		return DiscDPS{}, errors.New("alotMatter: json shape")
	}
	var hit []int
	for i, r := range d.List {
		if r.Se == dartDPSSe && r.StockKnd == dartCommonStock {
			hit = append(hit, i)
		}
	}
	switch len(hit) {
	case 0:
		return dpsMissing(dartDPSAbsent), nil
	case 1:
	default:
		return dpsMissing(dartDPSDuplicate), nil
	}
	r := d.List[hit[0]]
	var cells [3]*string
	for i, v := range []string{r.Thstrm, r.Frmtrm, r.Lwfr} {
		var err error
		if cells[i], err = dartGrouped("alotMatter dps", v); err != nil {
			return DiscDPS{}, err
		}
	}
	f := ValFact{Name: "dps", Unit: "KRW", FilingID: r.RceptNo, Period: r.StlmDt, ObservedAt: observedAt}
	switch {
	case cells[0] != nil:
		f.Value = *cells[0]
		return dpsReported(f), nil
	case cells[1] == nil && cells[2] == nil:
		return dpsNoDividend3y(f), nil
	default:
		return dpsMissing(dartDPSDashWithHistory), nil
	}
}

// 적정가 주식수 근거(D10 43): 유통주식수(보통주 distb_stock_co), 없거나 0 이면 발행주식수(istc_totqy)로 「대체」.
// 0 을 "-" 와 같게 보는 것은 a235 사람 조건 「값이 없거나 0이면 결측으로 표시(0으로 채우지 말 것)」을 KR 주식수로 넓힌 Manager 해석.
const (
	DartSharesBasisOutstanding      = "outstanding"
	DartSharesBasisIssuedSubstitute = "issued_substitute" // 「대체」 표시
	DartSharesMissing               = "shares_absent"     // 둘 다 "-" 이거나 0 — 0 으로 채우지 않음
)

// DartSharesPick 은 ValInput.Shares 에 넣을 값과 그 근거임. Shares 가 nil 이면 Missing 이 있음.
type DartSharesPick struct {
	Shares  *ValFact `json:"shares,omitempty"`
	Basis   string   `json:"shares_basis,omitempty"`
	Missing string   `json:"shares_missing,omitempty"`
}

// dartPositive 는 dartGrouped 가 쉼표를 뗀 숫자 문자열이 0 보다 큰지 봄(nil = "-", "0" · "000" 은 0).
func dartPositive(v *string) bool { return v != nil && strings.TrimLeft(*v, "0") != "" }

func dartValShares(s DartShares, observedAt string) DartSharesPick {
	f := ValFact{Name: "shares", Unit: "shares", FilingID: s.FilingID, Period: s.Period, ObservedAt: observedAt}
	switch {
	case dartPositive(s.Outstanding):
		f.Value = *s.Outstanding
		return DartSharesPick{Shares: &f, Basis: DartSharesBasisOutstanding}
	case dartPositive(s.Issued):
		f.Value = *s.Issued
		return DartSharesPick{Shares: &f, Basis: DartSharesBasisIssuedSubstitute}
	default:
		return DartSharesPick{Missing: DartSharesMissing}
	}
}

// DartShares 는 주식 총수 보통주 행의 발행 · 자기주식 · 유통 주식수임(nil = "-").
// 적정가 주식수 선택은 dartValShares(D10 43)가 함 — 여기서는 원 값 셋을 그대로 둠.
type DartShares struct {
	Issued      *string `json:"issued,omitempty"`      // istc_totqy
	Treasury    *string `json:"treasury,omitempty"`    // tesstk_co
	Outstanding *string `json:"outstanding,omitempty"` // distb_stock_co
	FilingID    string  `json:"filing_id"`
	Period      string  `json:"period"`
}

func parseDartShares(body []byte, corp string) (DartShares, error) {
	var d struct {
		List []struct {
			dartSeRow
			Istc  string `json:"istc_totqy"`
			Tes   string `json:"tesstk_co"`
			Distb string `json:"distb_stock_co"`
		} `json:"list"`
	}
	if _, err := dartSeRows(body, corp, "stockTotqySttus"); err != nil {
		return DartShares{}, err
	}
	if json.Unmarshal(body, &d) != nil {
		return DartShares{}, errors.New("stockTotqySttus: json shape")
	}
	var out *DartShares
	for _, r := range d.List {
		if r.Se != dartCommonStock {
			continue
		}
		if out != nil {
			return DartShares{}, errors.New("stockTotqySttus: common stock row repeated")
		}
		s := DartShares{FilingID: r.RceptNo, Period: r.StlmDt}
		var err error
		if s.Issued, err = dartGrouped("stockTotqySttus issued", r.Istc); err != nil {
			return DartShares{}, err
		}
		if s.Treasury, err = dartGrouped("stockTotqySttus treasury", r.Tes); err != nil {
			return DartShares{}, err
		}
		if s.Outstanding, err = dartGrouped("stockTotqySttus outstanding", r.Distb); err != nil {
			return DartShares{}, err
		}
		out = &s
	}
	if out == nil {
		return DartShares{}, errors.New("stockTotqySttus: common stock row absent")
	}
	return *out, nil
}

func (c *discClient) dartReportRows(ctx context.Context, path, corp string, year int) ([]byte, error) {
	if !dartCorpCodeShape.MatchString(corp) || year < 2000 || year > 9999 {
		return nil, errors.New("a233: opendart corp code or year shape")
	}
	return c.dartJSONBody(ctx, path, url.Values{"corp_code": {corp}, "bsns_year": {strconv.Itoa(year)}, "reprt_code": {dartReprtFY}})
}

// dartDPS 는 사업보고서의 배당 사항을 읽음(표본과 같은 reprt_code 11011).
func (c *discClient) dartDPS(ctx context.Context, corp string, year int, observedAt string) (DiscDPS, error) {
	const path = "/api/alotMatter.json"
	body, err := c.dartReportRows(ctx, path, corp, year)
	if err != nil {
		return DiscDPS{}, err
	}
	dps, err := parseDartDPS(body, corp, observedAt)
	if err != nil {
		return DiscDPS{}, discSchema(&c.dart, dartHost+path, err)
	}
	return dps, nil
}

// dartShares 는 사업보고서의 주식 총수를 읽음.
func (c *discClient) dartShares(ctx context.Context, corp string, year int) (DartShares, error) {
	const path = "/api/stockTotqySttus.json"
	body, err := c.dartReportRows(ctx, path, corp, year)
	if err != nil {
		return DartShares{}, err
	}
	s, err := parseDartShares(body, corp)
	if err != nil {
		return DartShares{}, discSchema(&c.dart, dartHost+path, err)
	}
	return s, nil
}

// ---- 공시 목록(list.json, 주요사항보고 B) · 전환사채 발행결정 ----

const (
	dartListPageCount = 100 // 표본과 같은 쪽 크기
	dartCBDecision    = "주요사항보고서(전환사채권발행결정)"
	dartCBPhrase      = "전환사채권발행결정" // 이 말을 포함하지만 dartCBDecision 과 정확히 같지 않으면 보류(D10 45)
)

// DartListRow 는 공시 목록 한 줄임. StockCode 는 비상장이면 빈 값(표본 17/100).
type DartListRow struct {
	CorpCode   string
	StockCode  string
	ReportName string
	RceptNo    string
	RceptDt    string
}

// DartListPage 는 목록 한 쪽임.
type DartListPage struct {
	TotalPage  int
	TotalCount int
	Rows       []DartListRow
}

// parseDartListPage 는 목록 한 쪽을 풂. page_no 가 요청과 같고 page_count 가 100 이어야 함(쪽 번호 · 크기는 JSON 정수 — 표본).
func parseDartListPage(body []byte, pageNo int) (DartListPage, error) {
	var d struct {
		PageNo     *int `json:"page_no"`
		PageCount  *int `json:"page_count"`
		TotalCount *int `json:"total_count"`
		TotalPage  *int `json:"total_page"`
		List       []struct {
			CorpCode  string `json:"corp_code"`
			StockCode string `json:"stock_code"`
			ReportNm  string `json:"report_nm"`
			RceptNo   string `json:"rcept_no"`
			RceptDt   string `json:"rcept_dt"`
		} `json:"list"`
	}
	if json.Unmarshal(body, &d) != nil || d.PageNo == nil || d.PageCount == nil || d.TotalCount == nil || d.TotalPage == nil {
		return DartListPage{}, errors.New("list: json shape")
	}
	if *d.PageNo != pageNo || *d.PageCount != dartListPageCount || *d.TotalPage < 1 || *d.TotalCount < 0 || len(d.List) > dartListPageCount {
		return DartListPage{}, errors.New("list: paging fields")
	}
	p := DartListPage{TotalPage: *d.TotalPage, TotalCount: *d.TotalCount}
	for i, r := range d.List {
		if !dartCorpCodeShape.MatchString(r.CorpCode) || !dartRceptNoShape.MatchString(r.RceptNo) || !dartDateShape.MatchString(r.RceptDt) {
			return DartListPage{}, fmt.Errorf("list: row %d code or date shape", i)
		}
		if r.StockCode != "" && !dartStockCodeShape.MatchString(r.StockCode) {
			return DartListPage{}, fmt.Errorf("list: row %d stock_code shape", i)
		}
		p.Rows = append(p.Rows, DartListRow{CorpCode: r.CorpCode, StockCode: r.StockCode, ReportName: r.ReportNm, RceptNo: r.RceptNo, RceptDt: r.RceptDt})
	}
	return p, nil
}

// dartIsCBDecision 은 공시 이름이 전환사채권 발행결정인지 봄. 앞의 대괄호 머리([기재정정] · [첨부추가] 등)를 뗀 뒤 정확히 같아야 함
// (자기전환사채 만기전취득 · 매도결정은 다른 공시 — 표본에 있음).
func dartIsCBDecision(name string) bool {
	for strings.HasPrefix(name, "[") {
		end := strings.IndexByte(name, ']')
		if end < 0 {
			return false
		}
		name = name[end+1:]
	}
	return name == dartCBDecision
}

// DartCBList 는 기간 안 상장 종목의 전환사채 발행결정(Filings)과 보류(Held — 종목별 접수번호)임.
// Held 에 든 종목은 그 종목의 재무 필터 CB 항목을 보류로 둬야 함(D10 45 — 「포함하면 보류. 필터가 느슨해지는 쪽은 위험」).
// 기존 FinInput 에는 보류를 실을 자리가 없어 따로 돌려줌(finfilter.go 는 고치지 않음 — 보고 대상). 공시 이름 원문은 싣지 않음.
type DartCBList struct {
	Filings map[string][]FinFiling `json:"filings"`
	Held    map[string][]string    `json:"held"`
	// Originals 는 종목별 원 공시(대괄호 머리 없는 발행결정 행) 접수번호임 — 상세가 결정 전건을 실었는지 셀 기준(외부 리뷰 둘째 라운드 8번 「가」).
	// 정정본([기재정정] 등)은 상세에서 원 공시를 대신하므로 세지 않음. 디스크에 따로 저장되지 않고 캐시된 목록 원문에서 매번 다시 만듦.
	Originals map[string][]string `json:"originals"`
}

func newDartCBList() DartCBList {
	return DartCBList{Filings: map[string][]FinFiling{}, Held: map[string][]string{}, Originals: map[string][]string{}}
}

// addConvertibleBonds 는 목록 줄 중 상장 종목의 전환사채 발행결정을 종목별로 더함. 날짜는 접수일 rcept_dt
// (접수번호 앞 8자리와 다를 수 있음 — 표본 066970). 이름이 dartCBPhrase 를 포함하지만 정확히 같지 않으면 보류로 더함
// (닫히지 않은 대괄호 머리 · 꼬리 덧붙임 · 머리 없는 이름 모두 — 원문 이름에서 포함을 봄).
func addConvertibleBonds(m DartCBList, rows []DartListRow) {
	for _, r := range rows {
		if r.StockCode == "" {
			continue
		}
		switch {
		case dartIsCBDecision(r.ReportName):
			date := r.RceptDt[:4] + "-" + r.RceptDt[4:6] + "-" + r.RceptDt[6:]
			m.Filings[r.StockCode] = append(m.Filings[r.StockCode], FinFiling{FilingID: r.RceptNo, Date: date})
			if !strings.HasPrefix(r.ReportName, "[") {
				m.Originals[r.StockCode] = append(m.Originals[r.StockCode], r.RceptNo)
			}
		case strings.Contains(r.ReportName, dartCBPhrase):
			m.Held[r.StockCode] = append(m.Held[r.StockCode], r.RceptNo)
		}
	}
}

// dartConvertibleBonds 는 기간(YYYYMMDD, 양 끝 포함)의 주요사항보고 목록을 3개월 이하 창마다 끝 쪽까지 읽어 전환사채 발행결정을 종목별로 돌려줌(dartCBCollectWindows).
// 한 쪽이라도 실패(상한 · 걸쇠 · 오류)하거나 총건수 · 총쪽수가 쪽 사이에 바뀌면 전체를 오류로 둠 —
// 부분 목록으로 「공시 없음」을 만들지 않음(FinInput.ConvertibleBondChecked 는 오류가 없을 때만 true).
func (c *discClient) dartConvertibleBonds(ctx context.Context, bgn, end string) (DartCBList, error) {
	const path = "/api/list.json"
	for _, d := range []string{bgn, end} {
		if _, err := time.Parse("20060102", d); err != nil || !dartDateShape.MatchString(d) {
			return DartCBList{}, errors.New("a233: opendart list date shape")
		}
	}
	return c.dartCBCollectWindows(bgn, end, func(wb, we string, page int) (DartListPage, error) {
		body, err := c.dartJSONBody(ctx, path, dartCBListQuery(wb, we, page))
		if err != nil {
			return DartListPage{}, err
		}
		return c.dartCBPage(body, page)
	})
}

// dartCBListWindowMonths 는 전환사채 목록(list.json — corp_code 없이 시장 전체를 물음) 한 질의의 창 길이(달)임(D10 84).
// OpenDART 공시검색 개발가이드 「고유번호(corp_code)가 없는 경우 검색기간은 3개월로 제한」(review §37) 때문에 12개월 창을 이 길이로 나눠 물음.
// 창의 셈은 12개월 창(dartCBWindow — 1년 전 같은 날 ~ 단계 날짜, 양 끝 포함)과 같은 관례(N달 전 같은 날 ~ 창 끝)라 12 로 두면 지금의 12개월 한 번 질의 그대로임 —
// 12개월 창 실측에서 전체가 돌아오면 이 상수 하나로 되돌림(D10 84 Manager 순서). 서버가 「3개월」 을 어떻게 세는지는 미실측임(보고 — Manager 결정 필요).
const dartCBListWindowMonths = 3

// dartCBListWindows 는 기간 [bgn, end](YYYYMMDD, 양 끝 포함)를 빈틈 · 겹침 없이 months 달 이하 창으로 나눔(최근 창부터).
// 창 = 창 끝에서 months 달 전 같은 날 ~ 창 끝, 다음 창은 앞 창 시작 전날에서 끝남, 마지막 창은 bgn 에서 자름.
// 달 끝 날짜는 time.AddDate 의 넘김(예: 5월 31일 − 3달 = 3월 3일)을 그대로 씀 — 창이 짧아질 뿐 빈틈 · 겹침은 생기지 않음(다음 창 끝 = 이 창 시작 전날).
func dartCBListWindows(bgn, end string, months int) ([][2]string, error) {
	b, e1 := time.Parse("20060102", bgn)
	e, e2 := time.Parse("20060102", end)
	if e1 != nil || e2 != nil || !dartDateShape.MatchString(bgn) || !dartDateShape.MatchString(end) || b.After(e) || months < 1 {
		return nil, errors.New("a233: opendart list window shape")
	}
	var out [][2]string
	for !e.Before(b) {
		s := e.AddDate(0, -months, 0)
		if s.Before(b) {
			s = b
		}
		out = append(out, [2]string{s.Format("20060102"), e.Format("20060102")})
		e = s.AddDate(0, 0, -1)
	}
	return out, nil
}

// dartCBCollectWindows 는 [bgn, end] 를 dartCBListWindows 창들로 나눠 창마다 쪽을 끝까지 읽고(dartCBCollect — 쪽 읽기는 get) 합침.
// 한 창이라도 실패하면 전체 오류 — 나머지 창만으로 「공시 없음」을 만들지 않음(D10 84 — 지금 규칙 그대로). 합치는 순서는 최근 창부터(한 번 질의의 최신순과 같게).
// 창은 접수일 기준으로 겹치지 않으므로 같은 공시가 두 창에 나오지 않음(서버가 창 밖 행을 섞어 주면 중복될 수 있음 — 재무 필터 · 상세 조회는 중복에 판정이 바뀌지 않고, 상세 전건 대조는 laneBLoad 가 서로 다른 접수번호로 세어 중복을 걷어 냄).
func (c *discClient) dartCBCollectWindows(bgn, end string, get func(wb, we string, page int) (DartListPage, error)) (DartCBList, error) {
	ws, err := dartCBListWindows(bgn, end, dartCBListWindowMonths)
	if err != nil {
		return DartCBList{}, err
	}
	out := newDartCBList()
	for _, w := range ws {
		part, err := c.dartCBCollect(func(page int) (DartListPage, error) { return get(w[0], w[1], page) })
		if err != nil {
			return DartCBList{}, err
		}
		for k, v := range part.Filings {
			out.Filings[k] = append(out.Filings[k], v...)
		}
		for k, v := range part.Held {
			out.Held[k] = append(out.Held[k], v...)
		}
		for k, v := range part.Originals { // 안 옮기면 세션 경로에서 원 공시 수가 0 이 되어 상세 전건 대조가 조용히 꺼짐
			out.Originals[k] = append(out.Originals[k], v...)
		}
	}
	return out, nil
}

// dartCBTotalsMoved 는 「쪽 사이 총계 바뀜」 실패의 Detail 임 — 공시 세션이 그 창의 쪽 캐시를 지울지 가르는 데 씀(dartCBListTotalsMoved).
const dartCBTotalsMoved = "list: totals moved between pages"

// dartCBRowsMismatch 는 「받은 행 수 합 ≠ total_count」 실패의 Detail 머리임(뒤에 「 (total_count N, rows M)」 — 두 수만 실음, 회사 · 접수번호는 싣지 않음).
const dartCBRowsMismatch = "list: rows received differ from total_count"

// dartCBListTotalsMoved 는 err 가 목록 총계 실패(「쪽 사이 총계 바뀜」 · 「받은 행 수 ≠ 총건수」)인지임(타입 · 사유 · 고정 Detail 로만 가름).
// 둘 다 그 창의 쪽 캐시를 지워야 같은 날 다시 돌릴 때 어긋난 쪽을 캐시에서 다시 읽어 같은 실패에 묶이지 않음(review §37 캐시 고착과 같은 까닭).
func dartCBListTotalsMoved(err error) bool {
	var de *discError
	return errors.As(err, &de) && de.Reason == discReasonSchema && (de.Detail == dartCBTotalsMoved || strings.HasPrefix(de.Detail, dartCBRowsMismatch))
}

// dartCBListQuery 는 전환사채 목록 한 쪽의 질의임(키 제외).
func dartCBListQuery(bgn, end string, page int) url.Values {
	return url.Values{"bgn_de": {bgn}, "end_de": {end}, "pblntf_ty": {"B"}, "page_no": {strconv.Itoa(page)}, "page_count": {strconv.Itoa(dartListPageCount)}}
}

// dartCBPage 는 목록 한 쪽 본문을 풂(모양 불일치는 schema 실패).
func (c *discClient) dartCBPage(body []byte, page int) (DartListPage, error) {
	p, err := parseDartListPage(body, page)
	if err != nil {
		return DartListPage{}, discSchema(&c.dart, dartHost+"/api/list.json", err)
	}
	return p, nil
}

// dartCBCollect 는 쪽을 1 부터 끝 쪽까지 읽어 모음(쪽 읽기는 get — 클라이언트 직접 · 공시 세션 캐시 경유가 같은 모음 규칙을 씀).
// 한 쪽이라도 실패하거나 총건수 · 총쪽수가 쪽 사이에 바뀌거나, 끝 쪽까지 받은 행 수의 합(걸러내기 전)이 total_count 와 다르면 전체 오류 —
// 부분 목록으로 「공시 없음」을 만들지 않음(「총 1건 · 0줄」 을 「발행결정 없음」 으로 통과시키지 않음 — 사람 결정 2026-12-15 7번).
func (c *discClient) dartCBCollect(get func(page int) (DartListPage, error)) (DartCBList, error) {
	out := newDartCBList()
	var first DartListPage
	rows := 0 // 모든 쪽이 준 행 수의 합 — 상장 여부 · 공시 이름으로 거르기 전 원 행 수
	for page := 1; ; page++ {
		p, err := get(page)
		if err != nil {
			return DartCBList{}, err
		}
		if page == 1 {
			first = p
		} else if p.TotalPage != first.TotalPage || p.TotalCount != first.TotalCount {
			return DartCBList{}, discFail(&c.dart, dartHost+"/api/list.json", discReasonSchema, dartCBTotalsMoved)
		}
		addConvertibleBonds(out, p.Rows)
		rows += len(p.Rows)
		if page >= p.TotalPage {
			if rows != first.TotalCount {
				// 덜 오거나 더 온 목록은 확인 불가 — 「쪽 사이 총계 바뀜」 과 같은 종류(schema)로 끝내고, 무엇이 달랐는지 두 수만 실음
				return DartCBList{}, discFail(&c.dart, dartHost+"/api/list.json", discReasonSchema, fmt.Sprintf("%s (total_count %d, rows %d)", dartCBRowsMismatch, first.TotalCount, rows))
			}
			return out, nil
		}
	}
}
