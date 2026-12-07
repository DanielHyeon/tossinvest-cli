package main

import (
	"fmt"
	"math/big"
	"slices"
)

// 레인 B 재무 필터 결과 상태. 검사 하나라도 exclude 면 제외, 아니고 하나라도 hold 면 보류.
// not_applicable 은 검사 상태에만 쓰고 종합 판정에서는 통과와 같게 셈(사람 결정 2026-12-07).
const (
	FinStatusPass          = "pass"
	FinStatusExclude       = "exclude"
	FinStatusHold          = "hold"
	FinStatusNotApplicable = "not_applicable"
)

// 검사 이름(결과 Checks 의 순서 = 이 순서).
const (
	FinCheckOperatingIncome   = "ttm_operating_income"
	FinCheckNetIncome         = "ttm_net_income"
	FinCheckCapitalImpairment = "capital_impairment"
	FinCheckROE               = "roe"
	FinCheckDebtIndustry      = "debt_ratio_vs_industry"
	FinCheckDebtCap           = "debt_ratio_section_cap"
	FinCheckQuickRatio        = "quick_ratio"
	FinCheckConvertibleBond   = "convertible_bond_12m"
)

// 사유 코드.
const (
	FinReasonOperatingLoss      = "ttm_operating_loss"
	FinReasonNetLoss            = "ttm_net_loss"
	FinReasonCapitalImpaired    = "capital_impaired"
	FinReasonROEBelow           = "roe_below_15pct"
	FinReasonBPSNonPositive     = "bps_nonpositive"
	FinReasonDebtAboveIndustry  = "debt_ratio_above_industry_average"
	FinReasonDebtAboveCap       = "debt_ratio_above_section_cap"
	FinReasonEquityNonPositive  = "total_equity_nonpositive"
	FinReasonQuickBelow         = "quick_ratio_below_67pct"
	FinReasonConvertibleBond    = "convertible_bond_decision_12m"
	FinReasonInputMissing       = "input_missing"
	FinReasonPeersBelowMin      = "industry_peers_below_5"
	FinReasonPeerQueryFailed    = "industry_peer_query_failed"
	FinReasonIndustryCodeAbsent = "industry_code_missing"
	FinReasonCBUnchecked        = "convertible_bond_unchecked"
	FinReasonNoSectionCap       = "section_without_cap"
	FinReasonCurrentLiabZero    = "current_liabilities_nonpositive"
	FinReasonNoCurrentSplit     = "financial_no_current_classification"
)

// FinPeer 는 업종 평균 부채비율의 비교 기업 하나임(최근 분기말 값).
type FinPeer struct {
	Symbol           string  `json:"symbol"`
	IndustryCode     string  `json:"industry_code"`
	TotalLiabilities *string `json:"total_liabilities,omitempty"`
	TotalEquity      *string `json:"total_equity,omitempty"`
	// QueryFailed 는 이 비교 기업의 조회(기업개황 · 재무)가 실패했다는 표지임(상한 · 걸쇠 · 오류 · 해석 실패 — 사람 결정 D10 65).
	// 값이 nil 인 「받았는데 값 없음」(세지 않고 skipped)과 다름 — 참이면 그 중분류의 업종 평균 검사는 보류(남은 기업만으로 평균을 내지 않음, D10 65 Manager 해석).
	// 업종 코드가 비어 있으면(기업개황 조회 실패 등) 어느 중분류인지 몰라 모든 중분류의 업종 평균 검사를 보류함(그 기업이 같은 중분류일 수 있음).
	QueryFailed bool `json:"query_failed,omitempty"`
}

// FinFiling 은 전환사채권 발행결정 공시 하나임. Date 는 접수일(YYYY-MM-DD).
type FinFiling struct {
	FilingID string `json:"filing_id"`
	Date     string `json:"date"`
}

// FinInput 은 종목 하나의 재무 필터 입력임. AsOf 는 판정일(YYYY-MM-DD) — 「오늘」을 읽지 않으려 인자로 받음.
type FinInput struct {
	Symbol           string      `json:"symbol"`
	AsOf             string      `json:"as_of"`
	IndustryCode     string      `json:"industry_code"` // KSIC(기업개황), 앞 2자리 = 중분류
	LatestFiscalYear int         `json:"latest_fiscal_year"`
	LatestQuarter    int         `json:"latest_quarter"`
	Reports          []ValReport `json:"reports"`
	Peers            []FinPeer   `json:"peers"`
	// 전환사채 공시 목록을 실제로 조회했는지. false 면 목록이 비어 있어도 「없음」이 아니라 보류임.
	ConvertibleBondChecked bool        `json:"convertible_bond_checked"`
	ConvertibleBondFilings []FinFiling `json:"convertible_bond_filings"`
}

// FinCheck 는 검사 하나의 결과임. Value 는 정확한 유리수 문자열.
type FinCheck struct {
	Check   string   `json:"check"`
	Status  string   `json:"status"`
	Reason  string   `json:"reason,omitempty"`
	Value   string   `json:"value,omitempty"`
	Missing []string `json:"missing,omitempty"`
}

// FinResult 는 재무 필터 결과임. Reasons 는 제외 사유(검사 순서).
type FinResult struct {
	Symbol          string     `json:"symbol"`
	Status          string     `json:"status"`
	Reasons         []string   `json:"reasons,omitempty"`
	Checks          []FinCheck `json:"checks"`
	Section         string     `json:"ksic_section,omitempty"`
	PeerCount       int        `json:"industry_peer_count"`
	PeerSkipped     int        `json:"industry_peer_skipped"`
	IndustryAverage string     `json:"industry_average_debt_ratio,omitempty"`
	// NotApplicable 은 적용 불가로 통과한 검사 이름 목록(검사 순서)임. 리포트가 항목별 기여 분석에서 뺄 때 씀.
	NotApplicable []string `json:"not_applicable,omitempty"`
}

var (
	finROEMin       = big.NewRat(15, 100) // ROE 15% 미만 제외
	finQuickMin     = big.NewRat(67, 100) // 당좌비율 67% 미만 제외
	finPeerMin      = 5                   // 업종 평균을 낼 최소 비교 기업 수(미만이면 그 검사만 적용 불가 통과 — 사람 결정 D10 65)
	finCBWindowYear = 1                   // 전환사채 발행결정 공시를 보는 기간(년)
)

// finKSICSections 는 필터가 따로 다루는 KSIC 대분류와 그 중분류(앞 2자리) 범위임 — 범위 표는 이 한 곳에만 둠.
// 출처: 통계청 한국표준산업분류 제10차 개정(2017) 대분류 C 제조업 = 중분류 10~34, F 건설업 = 41~42,
// K 금융 및 보험업 = 64(금융업)·65(보험 및 연금업)·66(금융 및 보험 관련 서비스업). 11차 개정 대조는 안 했음.
// 상한은 사람 확정(2026-12-07, design D6 (b)): 제조 100% 이하, 건설 600% 이하. cap nil 은 상한 없음(업종 평균(a)만 봄).
// K 는 유동/비유동 구분이 없는 것이 정상이라 유동부채 ≤ 0 이면 당좌비율 적용 불가(사람 결정 2026-12-07).
// 유동부채 결측은 유동자산 · 재고자산도 다 없을 때만 적용 불가이고, 하나라도 있으면 추출 누락이라 결측 보류(Manager 결정 2026-12-07).
var finKSICSections = []struct {
	section string
	lo, hi  int
	cap     *big.Rat
}{
	{"C", 10, 34, big.NewRat(1, 1)},
	{"F", 41, 42, big.NewRat(6, 1)},
	{finSectionFinancial, 64, 66, nil},
}

const finSectionFinancial = "K"

// finDivision 은 KSIC 코드 앞 2자리(중분류)임. 빈 코드는 ""(결측), 숫자가 아니면 오류.
func finDivision(code string) (string, error) {
	if code == "" {
		return "", nil
	}
	if len(code) < 2 || code[0] < '0' || code[0] > '9' || code[1] < '0' || code[1] > '9' {
		return "", fmt.Errorf("a233: bad industry code %q", code)
	}
	return code[:2], nil
}

// finSection 은 KSIC 코드의 대분류 중 표에 있는 C·F·K 만 돌려주고 그 밖(빈 코드 포함)은 "" 임.
func finSection(code string) string {
	div, err := finDivision(code)
	if err != nil || div == "" {
		return ""
	}
	n := int(div[0]-'0')*10 + int(div[1]-'0')
	for _, s := range finKSICSections {
		if n >= s.lo && n <= s.hi {
			return s.section
		}
	}
	return ""
}

// finRatio 는 a ÷ b 이고 b ≤ 0 이면 nil(정의 안 됨)임.
func finRatio(a, b *big.Rat) *big.Rat {
	if b.Sign() <= 0 {
		return nil
	}
	return new(big.Rat).Quo(a, b)
}

// finNonNegative 는 음수일 수 없는 대차 항목의 음수를 오류로 거절함. 오류에 필드 이름과 입력 값 문자열을 담음.
func finNonNegative(owner, field string, v *big.Rat, raw string) error {
	if v != nil && v.Sign() < 0 {
		return fmt.Errorf("a233: %s %s is negative: %q", owner, field, raw)
	}
	return nil
}

func finHold(check, reason string, missing []string) FinCheck {
	return FinCheck{Check: check, Status: FinStatusHold, Reason: reason, Missing: missing}
}

// finCompare 는 값 하나를 문턱과 비교한 검사 결과를 만듦. exclude 가 참이면 제외.
func finCompare(check string, v *big.Rat, exclude bool, reason string) FinCheck {
	c := FinCheck{Check: check, Status: FinStatusPass, Value: v.RatString()}
	if exclude {
		c.Status, c.Reason = FinStatusExclude, reason
	}
	return c
}

// finIndustryAverage 는 같은 KSIC 중분류 비교 기업의 부채비율(부채총계 ÷ 자본총계) 단순 평균임.
// 값이 빠졌거나 자본총계 ≤ 0(비율 정의 안 됨)인 기업은 세지 않고 skipped 로 셈. 종목 자신이 섞이면 호출자 결함이라 오류.
// 같은 중분류 기업의 부채총계가 음수이거나 형식이 깨졌으면 자본총계 결측으로 건너뛸 기업이어도 자료 결함이라 오류(기업 기호를 담음).
// 조회 실패 기업(QueryFailed)은 같은 중분류이거나 업종 코드가 비었으면 failed 로 돌려줌(값은 읽지 않음) — 호출자가 그 검사를 보류함.
func finIndustryAverage(in FinInput, div string) (avg *big.Rat, count, skipped int, failed []string, err error) {
	sum := new(big.Rat)
	for _, p := range in.Peers {
		if p.Symbol == in.Symbol {
			return nil, 0, 0, nil, fmt.Errorf("a233: subject %q listed among its own industry peers", in.Symbol)
		}
		pd, err := finDivision(p.IndustryCode)
		if err != nil {
			return nil, 0, 0, nil, err
		}
		if p.QueryFailed && (pd == div || pd == "") {
			failed = append(failed, "peer "+p.Symbol)
			continue
		}
		if pd != div {
			continue
		}
		if p.TotalLiabilities == nil {
			skipped++
			continue
		}
		// 부채총계는 자본총계 결측으로 건너뛸 기업이어도 먼저 읽어 음수를 거절함(음수는 결측이 아니라 자료 결함).
		l, err := valParseSigned("peer "+p.Symbol+" total liabilities", *p.TotalLiabilities)
		if err != nil {
			return nil, 0, 0, nil, err
		}
		if err := finNonNegative("peer "+p.Symbol, valItemLiabilities.name, l, *p.TotalLiabilities); err != nil {
			return nil, 0, 0, nil, err
		}
		if p.TotalEquity == nil {
			skipped++
			continue
		}
		e, err := valParseSigned("peer "+p.Symbol+" total equity", *p.TotalEquity)
		if err != nil {
			return nil, 0, 0, nil, err
		}
		r := finRatio(l, e)
		if r == nil {
			skipped++
			continue
		}
		sum.Add(sum, r)
		count++
	}
	if count == 0 {
		return nil, 0, skipped, failed, nil
	}
	return sum.Quo(sum, big.NewRat(int64(count), 1)), count, skipped, failed, nil
}

// FinEvaluate 는 레인 B 재무 필터임. 검사 여덟을 정해진 순서로 모두 돌려 기록하고,
// 하나라도 제외면 제외(결측이 섞여 있어도 이미 확정된 제외는 제외), 아니고 하나라도 보류면 보류, 모두 통과면 통과.
// 적용 불가(not_applicable)는 통과와 같게 세고 그 검사 이름만 NotApplicable 에 남김. 음수일 수 없는 대차 항목의 음수는 오류임.
// 결측은 통과도 제외도 아닌 보류임 — 0 으로 채우지 않음.
func FinEvaluate(in FinInput) (FinResult, error) {
	res := FinResult{Symbol: in.Symbol}
	if err := valCheckLatest(in.LatestQuarter); err != nil {
		return res, err
	}
	asOf, err := valParseDay("as-of", in.AsOf)
	if err != nil {
		return res, err
	}
	div, err := finDivision(in.IndustryCode)
	if err != nil {
		return res, err
	}
	res.Section = finSection(in.IndustryCode)
	vr, err := valNewReader(in.Reports)
	if err != nil {
		return res, err
	}
	y, q := in.LatestFiscalYear, in.LatestQuarter
	k := valKindOf(q)

	// 1·2. TTM 영업이익·순이익(지배주주) < 0 이면 제외. 0 은 적자가 아님.
	ttmCheck := func(check string, it valItem, reason string) (FinCheck, *big.Rat, error) {
		v, err := vr.ttm(y, q, it)
		_, missing := vr.take()
		if err != nil || v == nil {
			return finHold(check, FinReasonInputMissing, missing), nil, err
		}
		return finCompare(check, v, v.Sign() < 0, reason), v, nil
	}
	oiCheck, _, err := ttmCheck(FinCheckOperatingIncome, valItemOperating, FinReasonOperatingLoss)
	if err != nil {
		return res, err
	}
	niCheck, ni, err := ttmCheck(FinCheckNetIncome, valItemNetIncome, FinReasonNetLoss)
	if err != nil {
		return res, err
	}

	// 최근 분기말 대차 값.
	read := func(it valItem) (*big.Rat, error) { return vr.read(y, k, it) }
	// readNonNeg 는 음수일 수 없는 항목(자본금·부채총계·유동자산·재고자산)을 읽고 음수면 오류(사람 결정 2026-12-07).
	// 오류에 담을 입력 문자열은 (연도, 종류) 보고서에서 직접 읽음 — 리더 내부 기록 순서에 기대지 않음(중복 보고서는 리더가 이미 거절).
	// 유동부채 음수는 오류가 아니라 당좌비율 규칙에서 다룸.
	readNonNeg := func(it valItem) (*big.Rat, error) {
		v, err := read(it)
		if err != nil || v == nil { // 부호 판정은 finNonNegative 한 곳에만 둠(두 곳에 두면 서로를 가림)
			return v, err
		}
		raw := ""
		for i := range in.Reports {
			if r := &in.Reports[i]; r.FiscalYear == y && r.Kind == k {
				raw = *it.get(r)
			}
		}
		return v, finNonNegative(in.Symbol, fmt.Sprintf("%d/%s %s", y, k, it.name), v, raw)
	}
	totalEq, err := read(valItemTotalEquity)
	if err != nil {
		return res, err
	}
	paidIn, err := readNonNeg(valItemPaidIn)
	if err != nil {
		return res, err
	}
	_, capMissing := vr.take()

	// 3. 자본잠식: 자본총계 < 자본금.
	var capCheck FinCheck
	if len(capMissing) > 0 {
		capCheck = finHold(FinCheckCapitalImpairment, FinReasonInputMissing, capMissing)
	} else {
		capCheck = finCompare(FinCheckCapitalImpairment, totalEq, totalEq.Cmp(paidIn) < 0, FinReasonCapitalImpaired)
	}

	// 4. ROE = EPS ÷ BPS = TTM 지배주주 순이익 ÷ 지배주주 자본(주식수는 약분됨). BPS ≤ 0 이면 ROE 가 정의되지 않아 제외.
	eqOwners, err := read(valItemEquityOwners)
	if err != nil {
		return res, err
	}
	_, roeMissing := vr.take()
	var roeCheck FinCheck
	switch {
	case eqOwners != nil && eqOwners.Sign() <= 0: // 순이익과 무관하게 확정 — 순이익 결측이 이 제외를 가리지 않게 먼저 봄
		roeCheck = FinCheck{Check: FinCheckROE, Status: FinStatusExclude, Reason: FinReasonBPSNonPositive}
	case ni == nil || eqOwners == nil:
		roeCheck = finHold(FinCheckROE, FinReasonInputMissing, slices.Concat(niCheck.Missing, roeMissing))
	default:
		roe := new(big.Rat).Quo(ni, eqOwners)
		roeCheck = finCompare(FinCheckROE, roe, roe.Cmp(finROEMin) < 0, FinReasonROEBelow)
	}

	// 5·6. 부채비율 = 부채총계 ÷ 자본총계. (a) 업종 평균 이하 **그리고** (b) 대분류 절대 상한 이하여야 통과(사람 확정 D6).
	liab, err := readNonNeg(valItemLiabilities)
	if err != nil {
		return res, err
	}
	_, debtMissing := vr.take()
	if totalEq == nil {
		debtMissing = append(debtMissing, fmt.Sprintf("%d/%s %s", y, k, valItemTotalEquity.name))
	}
	var debt *big.Rat
	if len(debtMissing) == 0 {
		debt = finRatio(liab, totalEq)
	}
	debtCheck := func(check string, bound *big.Rat, reason string) FinCheck {
		switch {
		case totalEq != nil && totalEq.Sign() <= 0: // 비율이 무한대라 어느 문턱도 넘음 — 부채 결측이 이 제외를 가리지 않게 먼저 봄
			return FinCheck{Check: check, Status: FinStatusExclude, Reason: FinReasonEquityNonPositive}
		case len(debtMissing) > 0:
			return finHold(check, FinReasonInputMissing, debtMissing)
		default:
			return finCompare(check, debt, debt.Cmp(bound) > 0, reason)
		}
	}
	var indCheck FinCheck
	var avg *big.Rat
	var failed []string
	if div != "" { // 업종 코드가 없으면 빈 코드 기업을 「같은 업종」으로 세지 않음
		var count, skipped int
		if avg, count, skipped, failed, err = finIndustryAverage(in, div); err != nil {
			return res, err
		}
		res.PeerCount, res.PeerSkipped = count, skipped
	}
	count := res.PeerCount
	switch {
	case div == "":
		indCheck = finHold(FinCheckDebtIndustry, FinReasonIndustryCodeAbsent, nil)
	// 조회 실패가 5개 미만보다 앞섬: N/A 는 「조회는 다 됐는데 5개 미만」일 때만이고(D10 65 원문 「「조회는 다 됐는데 5개 미만」(→ N/A 통과)과
	// 「조회 실패」(→ 보류)는 다른 상태이며 섞지 않는다」), 실패한 기업이 있으면 표본이 5개 이상이었을 수 있어 N/A 인지도 알 수 없음.
	case len(failed) > 0:
		indCheck = finHold(FinCheckDebtIndustry, FinReasonPeerQueryFailed, failed)
	// 자기 자본총계 ≤ 0 이면 비율이 무한대라 평균이 없어도 넘음 — N/A 통과보다 먼저 제외(Manager 결정, 보수 방향 · 사람 지시 아님).
	// 지금은 자본잠식 검사가 우연히 대신 막고 있을 뿐이라 이 항목 자체가 제외를 내게 함.
	case totalEq != nil && totalEq.Sign() <= 0:
		indCheck = FinCheck{Check: FinCheckDebtIndustry, Status: FinStatusExclude, Reason: FinReasonEquityNonPositive}
	// 같은 중분류 표본 5개 미만: 그 항목만 적용 불가 통과 + 목록(사람 결정 D10 65 — 금융업 당좌비율 N/A 와 같은 처리, 빠진 항목은 남김).
	case count < finPeerMin:
		indCheck = FinCheck{Check: FinCheckDebtIndustry, Status: FinStatusNotApplicable, Reason: FinReasonPeersBelowMin, Missing: debtMissing}
	default:
		res.IndustryAverage = avg.RatString()
		indCheck = debtCheck(FinCheckDebtIndustry, avg, FinReasonDebtAboveIndustry)
	}
	var capDebtCheck FinCheck
	switch {
	case div == "":
		capDebtCheck = finHold(FinCheckDebtCap, FinReasonIndustryCodeAbsent, nil)
	default:
		capDebtCheck = FinCheck{Check: FinCheckDebtCap, Status: FinStatusPass, Reason: FinReasonNoSectionCap}
		for _, s := range finKSICSections {
			if s.section == res.Section && s.cap != nil {
				capDebtCheck = debtCheck(FinCheckDebtCap, s.cap, FinReasonDebtAboveCap)
			}
		}
	}

	// 7. 당좌비율 = (유동자산 − 재고자산) ÷ 유동부채 < 67% 이면 제외(사람 결정 2026-12-07):
	//    K 금융·보험 + 유동부채 ≤ 0(값 있음) → 적용 불가(통과로 셈, 유동 구분 없음이 정상),
	//    K + 유동부채 결측 + 유동자산 · 재고자산 모두 결측 → 적용 불가(유동 구분 자체가 없음 — Manager 결정),
	//    K + 유동부채 결측인데 유동자산 · 재고자산 중 하나라도 있음 → 유동 구분이 있다는 증거라 추출 누락으로 보고 결측 보류,
	//    그 밖 업종(빈 코드 포함) + 유동부채 ≤ 0 → 보류, 결측 → 보류.
	ca, err := readNonNeg(valItemCurAssets)
	if err != nil {
		return res, err
	}
	inv, err := readNonNeg(valItemInventories)
	if err != nil {
		return res, err
	}
	cl, err := read(valItemCurLiab)
	if err != nil {
		return res, err
	}
	_, quickMissing := vr.take()
	var quickCheck FinCheck
	switch {
	case res.Section == finSectionFinancial && (cl != nil && cl.Sign() <= 0 || cl == nil && ca == nil && inv == nil):
		quickCheck = FinCheck{Check: FinCheckQuickRatio, Status: FinStatusNotApplicable, Reason: FinReasonNoCurrentSplit, Missing: quickMissing}
	case len(quickMissing) > 0:
		quickCheck = finHold(FinCheckQuickRatio, FinReasonInputMissing, quickMissing)
	case cl.Sign() <= 0:
		quickCheck = finHold(FinCheckQuickRatio, FinReasonCurrentLiabZero, nil)
	default:
		qr := new(big.Rat).Quo(new(big.Rat).Sub(ca, inv), cl)
		quickCheck = finCompare(FinCheckQuickRatio, qr, qr.Cmp(finQuickMin) < 0, FinReasonQuickBelow)
	}

	// 8. 판정일 포함 최근 12개월(1년 전 같은 날 ~ 판정일, 양끝 포함) 전환사채 발행결정 공시가 있으면 제외.
	// 판정일 뒤 공시는 미래 정보라 오류. 조회하지 않았으면 보류.
	cbCheck := FinCheck{Check: FinCheckConvertibleBond, Status: FinStatusPass}
	from := asOf.AddDate(-finCBWindowYear, 0, 0)
	for _, f := range in.ConvertibleBondFilings {
		d, err := valParseDay("convertible bond filing", f.Date)
		if err != nil {
			return res, err
		}
		if d.After(asOf) {
			return res, fmt.Errorf("a233: convertible bond filing %s dated %s after as-of %s", f.FilingID, f.Date, in.AsOf)
		}
		if !d.Before(from) {
			cbCheck = FinCheck{Check: FinCheckConvertibleBond, Status: FinStatusExclude, Reason: FinReasonConvertibleBond, Value: f.FilingID}
		}
	}
	if !in.ConvertibleBondChecked && cbCheck.Status == FinStatusPass {
		cbCheck = finHold(FinCheckConvertibleBond, FinReasonCBUnchecked, nil)
	}

	res.Checks = []FinCheck{oiCheck, niCheck, capCheck, roeCheck, indCheck, capDebtCheck, quickCheck, cbCheck}
	res.Status = FinStatusPass
	for _, c := range res.Checks {
		switch c.Status {
		case FinStatusExclude:
			res.Status = FinStatusExclude
			res.Reasons = append(res.Reasons, c.Reason)
		case FinStatusHold:
			if res.Status == FinStatusPass {
				res.Status = FinStatusHold
			}
		case FinStatusNotApplicable: // 종합에서는 통과와 같음 — 목록에만 남김
			res.NotApplicable = append(res.NotApplicable, c.Check)
		}
	}
	return res, nil
}
