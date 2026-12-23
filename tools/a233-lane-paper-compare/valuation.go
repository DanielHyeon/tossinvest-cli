package main

import (
	"fmt"
	"math/big"
	"slices"
	"sort"
	"strings"
	"time"
)

// 레인 B 적정가 모델 식별자(proposal 「모델 식별자와 입력 스냅샷」). 이 둘 밖의 값은 레코드 검증에서 거부함.
const (
	ValModelPrecise = "laneB-precise-v1" // (EPS × 5.5 + BPS × 0.45 + DPS × 4) × 0.9 — 판정에 씀
	ValModelQuick   = "laneB-quick-v1"   // (EPS × 10 + BPS) / 2 — 기록만
)

// 정기보고서 종류. 흐름 값(매출·영업이익·순이익)은 회계연도 첫날부터의 누적으로 옴.
const (
	ValKindQ1 = "Q1" // 1분기보고서(1분기 누적 = 1분기 단독)
	ValKindH1 = "H1" // 반기보고서(1~2분기 누적)
	ValKindQ3 = "Q3" // 3분기보고서(1~3분기 누적)
	ValKindFY = "FY" // 사업보고서(연간)
)

const (
	ValStatusOK   = "ok"
	ValStatusHold = "HOLD" // 리포트 표기 「HOLD(입력 결측)」

	ValReasonInputMissing = "input_missing"
	ValReasonUnknownModel = "unknown_valuation_model"

	ValDecisionBuy        = "buy_candidate" // 상승여력 50% 이상
	ValDecisionReady      = "ready"         // 30% 이상 50% 미만, 기록만
	ValDecisionNone       = "none"
	ValDecisionRecordOnly = "record_only" // 간이식 레코드 — 판정에 쓰지 않음
)

// ValReport 는 정기보고서 하나의 정규화된 값임(원 응답 필드 이름에 묶지 않음). 값은 부호 있는 10진 문자열, nil 은 결측.
type ValReport struct {
	FiscalYear int    `json:"fiscal_year"`
	Kind       string `json:"kind"`
	Currency   string `json:"currency"`
	FilingID   string `json:"filing_id"`   // 공시 접수번호
	Period     string `json:"period"`      // 회계 기간
	ObservedAt string `json:"observed_at"` // 조회 시각

	// 누적 흐름 값
	Revenue         *string `json:"revenue,omitempty"`
	OperatingIncome *string `json:"operating_income,omitempty"`
	NetIncomeOwners *string `json:"net_income_owners,omitempty"` // 지배주주 순이익

	// 보고 기간 말 시점 값
	EquityOwners       *string `json:"equity_owners,omitempty"` // 지배주주 자본
	TotalEquity        *string `json:"total_equity,omitempty"`
	PaidInCapital      *string `json:"paid_in_capital,omitempty"`
	TotalLiabilities   *string `json:"total_liabilities,omitempty"`
	CurrentAssets      *string `json:"current_assets,omitempty"`
	Inventories        *string `json:"inventories,omitempty"`
	CurrentLiabilities *string `json:"current_liabilities,omitempty"`
}

// ValFact 는 공시 값 하나와 출처임. name·unit 만 weeklyvaluelane.FinancialInput 과 같은 이름표이고,
// 값은 value(통화 단위 10진, US 는 소수 가능)라 value_minor(정수 최소 단위)와 다름 — 옮길 때 KRW 는 같은 자릿수, USD 는 센트 환산 필요.
type ValFact struct {
	Name       string `json:"name"`
	Value      string `json:"value"`
	Unit       string `json:"unit"`
	FilingID   string `json:"filing_id"`
	Period     string `json:"period"`
	ObservedAt string `json:"observed_at"`
}

// ValBasis 는 보고서 항목 값 하나의 근거임: 값을 읽은 개념 이름과 흐름 값의 실제 기간(일 — 시점 값은 0). 출처가 개념을 고르는 EDGAR 만 있음.
type ValBasis struct {
	Concept string
	Days    int
}

// ValBases 는 접수번호(ValReport.FilingID) → 항목 이름(valItem.name) → 근거임. nil 이면 근거를 모르는 출처(KR — 계정 하나로 고정)라 개념 · 기간 검사를 하지 않음.
// 기록(JSON)에 싣지 않음 — 판정에만 쓰고, 남길 것은 결과(ScoreItem.Values · input_notes)에 적음(사람 결정 2026-12-23, D10 165).
type ValBases map[string]map[string]ValBasis

// ValInput 은 종목 하나의 적정가 계산 입력임. LatestQuarter 는 최근 분기(1~4, 4 = 사업보고서).
type ValInput struct {
	Symbol           string      `json:"symbol"`
	LatestFiscalYear int         `json:"latest_fiscal_year"`
	LatestQuarter    int         `json:"latest_quarter"`
	Reports          []ValReport `json:"reports"`
	Shares           *ValFact    `json:"shares,omitempty"` // 주식수
	DPS              *ValFact    `json:"dps,omitempty"`    // 직전 회계연도 주당 배당
	ObservedPrice    string      `json:"observed_price"`   // 관측가(종가 문자열)
}

// ValAmount 는 EPS·BPS·DPS 하나의 값(정확한 유리수 문자열)·정의·출처임.
type ValAmount struct {
	Value      string    `json:"value,omitempty"`
	Definition string    `json:"definition"`
	Sources    []ValFact `json:"sources"`
}

// ValRecord 는 모델 하나의 적정가 레코드임.
type ValRecord struct {
	ValuationModel string     `json:"valuation_model"`
	Symbol         string     `json:"symbol"`
	Status         string     `json:"status"`
	Reason         string     `json:"reason,omitempty"`
	Missing        []string   `json:"missing,omitempty"`
	EPS            ValAmount  `json:"eps"`
	BPS            ValAmount  `json:"bps"`
	DPS            *ValAmount `json:"dps,omitempty"` // 간이식은 DPS 를 쓰지 않아 비움
	FairValueMinor string     `json:"fair_value_minor,omitempty"`
	ObservedPrice  string     `json:"observed_price"`
	Upside         string     `json:"upside,omitempty"`
	Decision       string     `json:"decision,omitempty"`
}

// 값 정의(레코드에 그대로 실음).
const (
	valDefEPS = "최근 4개 분기 지배주주 순이익 합(TTM — 정기보고서 누적 값을 분기 단독으로 환원해 더함) ÷ 주식수"
	valDefBPS = "최근 분기말 지배주주 자본 ÷ 주식수"
	valDefDPS = "직전 회계연도 주당 배당"
)

var (
	valUpsideBuy   = big.NewRat(1, 2)  // 50%
	valUpsideReady = big.NewRat(3, 10) // 30%
	// recordValuationQuickEPSMult 는 간이식(기록만 — 판정에 안 씀)의 EPS 배수임(사람 표 행 28, R1m 이 식 안 숫자를 이름으로 뽑음).
	recordValuationQuickEPSMult = big.NewRat(10, 1)
	// 정밀 모델 계수 — rules 파일 laneB.formula = (EPS × valCoefEPS + BPS × valCoefBPS + DPS × valCoefDPS) × valCoefScale(R1 이 ValFairValue 안 리터럴을 뽑음).
	valCoefEPS   = big.NewRat(11, 2) // 5.5
	valCoefBPS   = big.NewRat(9, 20) // 0.45
	valCoefDPS   = big.NewRat(4, 1)  // 4
	valCoefScale = big.NewRat(9, 10) // 0.9
)

// valItem 은 보고서 항목 하나(이름 + 읽는 함수)임. 이름은 결측 목록·출처 기록에 씀.
type valItem struct {
	name string
	get  func(*ValReport) *string
}

var (
	valItemRevenue      = valItem{"revenue", func(r *ValReport) *string { return r.Revenue }}
	valItemOperating    = valItem{"operating_income", func(r *ValReport) *string { return r.OperatingIncome }}
	valItemNetIncome    = valItem{"net_income_owners", func(r *ValReport) *string { return r.NetIncomeOwners }}
	valItemEquityOwners = valItem{"equity_owners", func(r *ValReport) *string { return r.EquityOwners }}
	valItemTotalEquity  = valItem{"total_equity", func(r *ValReport) *string { return r.TotalEquity }}
	valItemPaidIn       = valItem{"paid_in_capital", func(r *ValReport) *string { return r.PaidInCapital }}
	valItemLiabilities  = valItem{"total_liabilities", func(r *ValReport) *string { return r.TotalLiabilities }}
	valItemCurAssets    = valItem{"current_assets", func(r *ValReport) *string { return r.CurrentAssets }}
	valItemInventories  = valItem{"inventories", func(r *ValReport) *string { return r.Inventories }}
	valItemCurLiab      = valItem{"current_liabilities", func(r *ValReport) *string { return r.CurrentLiabilities }}
)

// valKindOf 는 분기 번호(1~4)에 해당하는 누적 보고서 종류임.
func valKindOf(q int) string { return [...]string{ValKindQ1, ValKindH1, ValKindQ3, ValKindFY}[q-1] }

// valParseSigned 는 부호 있는 10진 문자열을 읽음(적자·분기 환원 음수). 형식 검사는 parseDecimal 한 곳에 맡김.
func valParseSigned(field, v string) (*big.Rat, error) {
	r, err := parseDecimal(field, strings.TrimPrefix(v, "-"))
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(v, "-") {
		r.Neg(r)
	}
	return r, nil
}

// valParsePositive 는 0 보다 큰 값만 받음(주식수·관측가 — 나눗셈 분모).
func valParsePositive(field, v string) (*big.Rat, error) {
	r, err := parseDecimal(field, v)
	if err != nil {
		return nil, err
	}
	if r.Sign() <= 0 {
		return nil, fmt.Errorf("a233: %s must be positive, got %q", field, v)
	}
	return r, nil
}

// valParseDay 는 YYYY-MM-DD 날짜를 읽음. 날짜 비교는 이 값으로만 함.
func valParseDay(field, v string) (time.Time, error) {
	d, err := time.Parse("2006-01-02", v)
	if err != nil {
		return time.Time{}, fmt.Errorf("a233: bad %s date %q", field, v)
	}
	return d, nil
}

// valReader 는 한 종목의 정기보고서 묶음을 읽으면서 쓴 출처와 결측을 모음.
// 결측은 0 으로 채우지 않고 이름만 남김 — 첫 결측에서 멈추지 않아 레코드에 빠진 것 전부가 실림.
type valReader struct {
	reports []ValReport
	facts   []ValFact
	missing []string
}

// valNewReader 는 보고서 종류·중복을 먼저 확인함. 같은 (연도, 종류)가 둘이면 고르지 않고 거절함(정정 공시는 호출자가 최신 하나만 넘김).
func valNewReader(reports []ValReport) (*valReader, error) {
	seen := map[string]bool{}
	for _, r := range reports {
		switch r.Kind {
		case ValKindQ1, ValKindH1, ValKindQ3, ValKindFY:
		default:
			return nil, fmt.Errorf("a233: unknown report kind %q", r.Kind)
		}
		key := fmt.Sprintf("%d/%s", r.FiscalYear, r.Kind)
		if seen[key] {
			return nil, fmt.Errorf("a233: duplicate report %s", key)
		}
		seen[key] = true
	}
	return &valReader{reports: reports}, nil
}

// read 는 (year, kind) 보고서의 항목 값을 읽음. 보고서나 항목이 없으면 결측으로 남기고 nil.
func (vr *valReader) read(year int, kind string, it valItem) (*big.Rat, error) {
	label := fmt.Sprintf("%d/%s %s", year, kind, it.name)
	for i := range vr.reports {
		r := &vr.reports[i]
		if r.FiscalYear != year || r.Kind != kind {
			continue
		}
		v := it.get(r)
		if v == nil {
			break
		}
		x, err := valParseSigned(label, *v)
		if err != nil {
			return nil, err
		}
		vr.facts = append(vr.facts, ValFact{Name: it.name, Value: *v, Unit: r.Currency, FilingID: r.FilingID, Period: r.Period, ObservedAt: r.ObservedAt})
		return x, nil
	}
	vr.missing = append(vr.missing, label)
	return nil, nil
}

// quarter 는 분기 단독 흐름 값임. 1분기는 누적 그대로, 그 밖은 이번 누적 − 직전 누적
// (예: 3분기 단독 = 3분기 누적 − 반기 누적, 4분기 단독 = 사업보고서 연간 − 3분기 누적). 둘 중 하나라도 없으면 nil.
func (vr *valReader) quarter(year, q int, it valItem) (*big.Rat, error) {
	cur, err := vr.read(year, valKindOf(q), it)
	if err != nil || q == 1 {
		return cur, err
	}
	prev, err := vr.read(year, valKindOf(q-1), it)
	if err != nil || cur == nil || prev == nil {
		return nil, err
	}
	return new(big.Rat).Sub(cur, prev), nil
}

// ttm 은 (year, q) 로 끝나는 최근 4개 분기 단독 값의 합임. 한 분기라도 없으면 nil(결측은 모두 기록됨).
func (vr *valReader) ttm(year, q int, it valItem) (*big.Rat, error) {
	sum, complete := new(big.Rat), true
	for k := 0; k < 4; k++ {
		y, qq := year, q-k
		if qq <= 0 {
			y, qq = y-1, qq+4
		}
		v, err := vr.quarter(y, qq, it)
		if err != nil {
			return nil, err
		}
		if v == nil {
			complete = false
			continue
		}
		sum.Add(sum, v)
	}
	if !complete {
		return nil, nil
	}
	return sum, nil
}

// take 는 지금까지 모은 출처·결측을 정렬·중복 제거해 꺼내고 비움(같은 보고서를 두 분기 환원에서 읽음).
func (vr *valReader) take() ([]ValFact, []string) {
	facts, missing := vr.facts, vr.missing
	vr.facts, vr.missing = nil, nil
	sort.Slice(facts, func(i, j int) bool {
		a, b := facts[i], facts[j]
		if a.Name != b.Name {
			return a.Name < b.Name
		}
		if a.Period != b.Period {
			return a.Period < b.Period
		}
		return a.FilingID < b.FilingID
	})
	facts = slices.CompactFunc(facts, func(a, b ValFact) bool { return a == b })
	sort.Strings(missing)
	return facts, slices.Compact(missing)
}

// valMixedConcepts 는 실제로 읽은 값들(valReader.take 의 사실 목록)을 항목 이름별로 묶어, 개념이 하나로 같지 않은 이름의 「기간 항목」 → 개념을 전부 돌려줌(빈 표 = 섞임 없음).
// 서로 다른 개념의 값을 빼거나 견주면 회사가 바뀐 것이 아니라 정의가 바뀐 차이를 실적으로 읽게 됨(사람 결정 1, D10 165).
// 읽기 규칙(전년 동기 · 누적 차감 · TTM)을 여기 다시 쓰지 않음 — 읽은 목록을 그대로 받음. 근거를 넘겼는데 그 값의 근거가 없으면 같다고 확인할 수 없어 섞임 쪽으로 닫음.
func valMixedConcepts(facts []ValFact, basis ValBases) map[string]string {
	out := map[string]string{}
	if basis == nil {
		return out
	}
	first, mixed := map[string]string{}, map[string]bool{}
	for _, f := range facts {
		c := basis[f.FilingID][f.Name].Concept
		if _, seen := first[f.Name]; !seen {
			first[f.Name] = c
		}
		if c == "" || c != first[f.Name] {
			mixed[f.Name] = true
		}
	}
	for _, f := range facts {
		if mixed[f.Name] {
			out[f.Period+" "+f.Name] = basis[f.FilingID][f.Name].Concept
		}
	}
	return out
}

// valCheckLatest 는 최근 분기 번호를 확인함.
func valCheckLatest(q int) error {
	if q < 1 || q > 4 {
		return fmt.Errorf("a233: latest quarter must be 1..4, got %d", q)
	}
	return nil
}

// valFloor 는 원 단위 내림(음의 무한대 쪽)임. big.Int.Div 는 유클리드 나눗셈이고 Rat 분모는 항상 양수라 floor 와 같음.
func valFloor(r *big.Rat) *big.Int { return new(big.Int).Div(r.Num(), r.Denom()) }

// ValFairValue 는 모델 식에 정확한 유리수 EPS·BPS·DPS 를 넣고 원 단위로 **내림**한 적정가임. 모르는 모델은 오류.
func ValFairValue(model string, eps, bps, dps *big.Rat) (*big.Int, error) {
	v := new(big.Rat)
	switch model {
	case ValModelPrecise:
		// (EPS × 5.5 + BPS × 0.45 + DPS × 4) × 0.9
		v.Add(v, new(big.Rat).Mul(eps, valCoefEPS))
		v.Add(v, new(big.Rat).Mul(bps, valCoefBPS))
		v.Add(v, new(big.Rat).Mul(dps, valCoefDPS))
		v.Mul(v, valCoefScale)
	case ValModelQuick:
		// (EPS × 10 + BPS) / 2
		v.Add(new(big.Rat).Mul(eps, recordValuationQuickEPSMult), bps)
		v.Mul(v, big.NewRat(1, 2))
	default:
		return nil, fmt.Errorf("a233: %s %q", ValReasonUnknownModel, model)
	}
	return valFloor(v), nil
}

// ValDecide 는 상승여력 = (적정가 − 관측가) ÷ 관측가(정확한 유리수, 반올림 없음)와 판정임.
// 50% 이상 매수 후보, 30% 이상 50% 미만 「준비」(기록만), 그 밖 없음. price 는 양수여야 함(호출자가 확인).
func ValDecide(fair *big.Int, price *big.Rat) (*big.Rat, string) {
	up := new(big.Rat).SetInt(fair)
	up.Sub(up, price).Quo(up, price)
	switch {
	case up.Cmp(valUpsideBuy) >= 0:
		return up, ValDecisionBuy
	case up.Cmp(valUpsideReady) >= 0:
		return up, ValDecisionReady
	default:
		return up, ValDecisionNone
	}
}

// ValEvaluate 는 정밀식·간이식 레코드 둘을 이 순서로 만듦. 입력이 빠지면 0 으로 채우지 않고 HOLD(입력 결측) 레코드를 냄.
// 형식이 틀린 입력(모르는 보고서 종류·중복·잘못된 숫자·0 이하 주식수·관측가)은 보류가 아니라 오류임 — 호출자 결함.
func ValEvaluate(in ValInput) ([]ValRecord, error) {
	if err := valCheckLatest(in.LatestQuarter); err != nil {
		return nil, err
	}
	price, err := valParsePositive("observed price", in.ObservedPrice)
	if err != nil {
		return nil, err
	}
	vr, err := valNewReader(in.Reports)
	if err != nil {
		return nil, err
	}
	ttm, err := vr.ttm(in.LatestFiscalYear, in.LatestQuarter, valItemNetIncome)
	if err != nil {
		return nil, err
	}
	epsFacts, epsMissing := vr.take()
	equity, err := vr.read(in.LatestFiscalYear, valKindOf(in.LatestQuarter), valItemEquityOwners)
	if err != nil {
		return nil, err
	}
	bpsFacts, bpsMissing := vr.take()

	var shares, dps *big.Rat
	var sharesMissing, dpsMissing []string
	if in.Shares == nil {
		sharesMissing = []string{"shares"}
	} else if shares, err = valParsePositive("shares", in.Shares.Value); err != nil {
		return nil, err
	} else {
		epsFacts, bpsFacts = append(epsFacts, *in.Shares), append(bpsFacts, *in.Shares)
	}
	var dpsFacts []ValFact
	if in.DPS == nil {
		dpsMissing = []string{"dps"}
	} else if dps, err = parseDecimal("dps", in.DPS.Value); err != nil {
		return nil, err
	} else {
		dpsFacts = []ValFact{*in.DPS}
	}

	eps := ValAmount{Definition: valDefEPS, Sources: epsFacts}
	bps := ValAmount{Definition: valDefBPS, Sources: bpsFacts}
	dpsAmt := ValAmount{Definition: valDefDPS, Sources: dpsFacts}
	var epsV, bpsV *big.Rat
	if ttm != nil && shares != nil {
		epsV = new(big.Rat).Quo(ttm, shares)
		eps.Value = epsV.RatString()
	}
	if equity != nil && shares != nil {
		bpsV = new(big.Rat).Quo(equity, shares)
		bps.Value = bpsV.RatString()
	}
	if dps != nil {
		dpsAmt.Value = dps.RatString()
	}

	// 모델마다 쓰는 입력의 결측만 그 레코드를 보류시킴(간이식은 DPS 를 쓰지 않음).
	baseMissing := slices.Concat(epsMissing, bpsMissing, sharesMissing)
	precise := valRecord(in, ValModelPrecise, eps, bps, &dpsAmt, slices.Concat(baseMissing, dpsMissing), epsV, bpsV, dps, price)
	quick := valRecord(in, ValModelQuick, eps, bps, nil, baseMissing, epsV, bpsV, new(big.Rat), price)
	return []ValRecord{precise, quick}, nil
}

// valRecord 는 레코드 하나를 채움. 결측이 있으면 값·판정 없이 HOLD 로 둠.
func valRecord(in ValInput, model string, eps, bps ValAmount, dps *ValAmount, missing []string, epsV, bpsV, dpsV *big.Rat, price *big.Rat) ValRecord {
	r := ValRecord{ValuationModel: model, Symbol: in.Symbol, EPS: eps, BPS: bps, DPS: dps, ObservedPrice: in.ObservedPrice}
	sort.Strings(missing)
	if len(missing) > 0 {
		r.Status, r.Reason, r.Missing = ValStatusHold, ValReasonInputMissing, slices.Compact(missing)
		return r
	}
	fair, _ := ValFairValue(model, epsV, bpsV, dpsV) // 모델은 위 두 상수뿐이라 오류 없음
	up, decision := ValDecide(fair, price)
	if model != ValModelPrecise {
		decision = ValDecisionRecordOnly
	}
	r.Status, r.FairValueMinor, r.Upside, r.Decision = ValStatusOK, fair.String(), up.RatString(), decision
	return r
}

// ValValidateRecord 는 저장된 레코드를 읽을 때(리포트·재계산 검증) 모델 식별자를 확인함. 없거나 모르는 값은 거부.
func ValValidateRecord(r ValRecord) error {
	switch r.ValuationModel {
	case ValModelPrecise, ValModelQuick:
		return nil
	}
	return fmt.Errorf("a233: %s %q in record for %q", ValReasonUnknownModel, r.ValuationModel, r.Symbol)
}
