package main

import (
	"math/big"
	"strconv"
)

// 레인 A 채점 항목 상태. 항목 7(수급·차트)은 다른 로트 몫이라 여기서 만들지 않음.
const (
	ScoreStatusScored       = "scored"
	ScoreStatusMissing      = "missing"
	ScoreStatusNotEvaluated = "NOT_EVALUATED"

	ScoreReasonInputMissing     = "input_missing"
	ScoreReasonNoOfficialSource = "no_official_source"
	ScoreReasonRevenueNonPos    = "ttm_revenue_nonpositive"
	// ScoreReasonLiabilitiesNeg 는 부채총계 음수(깨진 재무)로 항목 4 를 미채점한 사유임(외부 리뷰 둘째 라운드 9번, 사람 회신 2026-12-15).
	ScoreReasonLiabilitiesNeg = "total_liabilities_negative"
	// ScoreReasonConceptMixed 는 그 채점 항목이 함께 읽은 값들의 개념이 하나로 같지 않아 미채점한 사유임(사람 결정 1, 2026-12-23, D10 165).
	ScoreReasonConceptMixed = "concept_mixed"
	// ScoreReasonPeriodLength 는 전년 같은 분기와 단독 분기 길이가 scoreQuarterDaysDiffMax 일을 넘게 달라 항목 2 를 미채점한 사유임(사람 결정 3, D10 165).
	ScoreReasonPeriodLength = "period_length_mismatch"
	ScoreNoteBuyback        = "buyback NOT_EVALUATED"

	// scoreQuarterDaysDiffMax 는 항목 2 가 견주는 두 단독 분기의 허용 일수 차이임 — 7일은 통과(53주 연도의 14주 분기 98일 대 91일), 넘으면 결측.
	scoreQuarterDaysDiffMax = 7

	// ScoreSubtotalMax 는 항목 2·3·4·6 의 만점 합(각 2점).
	ScoreSubtotalMax = 8
)

// ScoreInput 은 종목 하나의 채점 입력임(KR·US 공통, 재무는 정규화된 정기보고서).
type ScoreInput struct {
	Symbol           string      `json:"symbol"`
	LatestFiscalYear int         `json:"latest_fiscal_year"`
	LatestQuarter    int         `json:"latest_quarter"`
	Reports          []ValReport `json:"reports"`
	DPS              *ValFact    `json:"dps,omitempty"` // 직전 연도 주당 배당
	ObservedPrice    string      `json:"observed_price"`
	Basis            ValBases    `json:"-"` // 값마다의 개념 · 기간(EDGAR 만). nil(KR)이면 개념 섞임 · 기간 차이를 보지 않음
}

// ScoreItem 은 항목 하나의 결과임. Points 는 채점된 항목만 가짐(결측·NOT_EVALUATED 는 nil — 0 과 구분).
// Values 는 채점된 항목의 계산 값이거나, 개념 섞임 · 기간 차이 결측의 근거(「기간 항목」 → 개념, 단독 분기 일수)임 — 그 밖 결측은 비움.
type ScoreItem struct {
	Item    int               `json:"item"`
	Status  string            `json:"status"`
	Points  *int              `json:"points,omitempty"`
	Reason  string            `json:"reason,omitempty"`
	Missing []string          `json:"missing,omitempty"`
	Values  map[string]string `json:"values,omitempty"`
	Note    string            `json:"note,omitempty"`
}

// ScoreResult 는 항목 1~6 결과와 소계임. 항목 2·3·4·6 중 하나라도 결측이면 Subtotal 은 nil(「결측」).
type ScoreResult struct {
	Symbol         string      `json:"symbol"`
	Items          []ScoreItem `json:"items"`
	Subtotal       *int        `json:"subtotal,omitempty"`
	SubtotalStatus string      `json:"subtotal_status"`
	SubtotalMax    int         `json:"subtotal_max"`
	Read           []ValFact   `json:"-"` // 항목 2 · 3 · 4 가 실제로 읽은 값들(그 항목이 결측으로 끝났어도 넣음. 오류로 끝나면 그 앞에서 끝난 항목까지) — 근거 기록(laneAInputNotes)을 거르는 데만 씀, 기록에 싣지 않음
}

// 채점 문턱(design D5). 모두 정확한 유리수 비교라 반올림 방향이 없음.
var (
	scoreOPMHigh   = big.NewRat(20, 100) // 영업이익률 20%
	scoreROEHigh   = big.NewRat(15, 100) // ROE 15%
	scoreProfitLow = big.NewRat(10, 100) // 둘 중 하나 10%
	scoreDebtHigh  = big.NewRat(1, 1)    // 부채비율 100% — 이하면 2점
	scoreDebtLow   = big.NewRat(2, 1)    // 부채비율 200% — 이하면 1점, 초과면 0점
	scoreYieldHigh = big.NewRat(2, 100)  // 배당수익률 2%
)

// scoreGrowth 는 항목 2 — 최근 분기 매출·영업이익이 전년 같은 분기보다 **엄격히** 큰 수(0~2)임. 보합은 증가가 아님.
func scoreGrowth(revCur, revPrev, oiCur, oiPrev *big.Rat) int {
	n := 0
	if revCur.Cmp(revPrev) > 0 {
		n++
	}
	if oiCur.Cmp(oiPrev) > 0 {
		n++
	}
	return n
}

// scoreProfitability 는 항목 3 — 영업이익률(TTM) ≥ 20% **또는** ROE ≥ 15% 면 2, 둘 중 하나라도 ≥ 10% 면 1.
// roe 가 nil(지배주주 자본 ≤ 0 이라 정의 안 됨)이면 ROE 는 어느 문턱도 못 넘은 것으로 봄.
func scoreProfitability(opm, roe *big.Rat) int {
	at := func(v, bound *big.Rat) bool { return v != nil && v.Cmp(bound) >= 0 }
	switch {
	case at(opm, scoreOPMHigh) || at(roe, scoreROEHigh):
		return laneAItemPointsMax
	case at(opm, scoreProfitLow) || at(roe, scoreProfitLow):
		return 1 // 만점의 절반이 아님 — 별개의 부분 점수
	}
	return 0
}

// scoreLeverage 는 항목 4 — 부채비율 100% 이하 2점 / 100% 초과 ~ 200% 이하 1점 / 200% 초과 0점(사람 확정 2026-12-07, design D5 · D10 64).
// 세 칸이 겹치지도 비지도 않음: 정확히 100% 는 2점, 정확히 200% 는 1점. nil(자본총계 ≤ 0)은 무한대라 0점. 업종 평균 · KSIC 는 쓰지 않음.
func scoreLeverage(ratio *big.Rat) int {
	switch {
	case ratio == nil:
		return 0
	case ratio.Cmp(scoreDebtHigh) <= 0:
		return laneAItemPointsMax
	case ratio.Cmp(scoreDebtLow) <= 0:
		return 1 // 만점의 절반이 아님 — 별개의 부분 점수
	}
	return 0
}

// scoreYield 는 항목 6 — 배당수익률 ≥ 2% 면 2, 0 보다 크면 1, 0 이면 0.
func scoreYield(y *big.Rat) int {
	switch {
	case y.Cmp(scoreYieldHigh) >= 0:
		return laneAItemPointsMax
	case y.Sign() > 0:
		return 1 // 만점의 절반이 아님 — 별개의 부분 점수
	}
	return 0
}

func scoreScored(item, points int, values map[string]string) ScoreItem {
	return ScoreItem{Item: item, Status: ScoreStatusScored, Points: &points, Values: values}
}

func scoreMissing(item int, reason string, missing []string) ScoreItem {
	return ScoreItem{Item: item, Status: ScoreStatusMissing, Reason: reason, Missing: missing}
}

// scoreUnfit 은 값은 다 있으나 서로 견줄 수 없어 미채점한 항목임(개념 섞임 · 기간 차이) — 근거를 values 에 남김.
func scoreUnfit(item int, reason string, values map[string]string) ScoreItem {
	return ScoreItem{Item: item, Status: ScoreStatusMissing, Reason: reason, Values: values}
}

// scoreRatString 은 nil 이면 ""(정의 안 됨)임.
func scoreRatString(r *big.Rat) string {
	if r == nil {
		return ""
	}
	return r.RatString()
}

// scoreGrowthDays 는 항목 2 가 견주는 단독 분기의 일수(매출 · 영업이익 각각 올해 · 전년 · 차이)와, 하나라도 차이가 문턱을 넘는지임.
// 누적이 아니라 단독 분기로 잼: 53주 연도의 한 주가 앞 분기에 들면 뒤 분기의 누적만 밀리고 견주는 분기는 같음. 단독 = 그 분기 누적 − 직전 누적(1분기는 누적 그대로).
// 입력 결측이 없을 때만 부름 — 견주는 보고서가 다 있어 toDate 의 0 이 일수로 쓰이지 않음(최신이 1분기면 올해 · 전년 1분기 둘, 그 밖은 직전 누적까지 넷). Basis 가 nil(KR)이면 일수가 모두 0 이라 넘는 것이 없음.
func scoreGrowthDays(in ScoreInput) (map[string]string, bool) {
	values, over := map[string]string{}, false
	for _, it := range []valItem{valItemRevenue, valItemOperating} {
		toDate := func(year, q int) int { // 회계연도 첫날부터 q 분기 말까지
			for _, r := range in.Reports {
				if r.FiscalYear == year && r.Kind == valKindOf(q) {
					return in.Basis[r.FilingID][it.name].Days
				}
			}
			return 0
		}
		quarter := func(year int) int {
			d := toDate(year, in.LatestQuarter)
			if in.LatestQuarter > 1 {
				d -= toDate(year, in.LatestQuarter-1)
			}
			return d
		}
		cur, prior := quarter(in.LatestFiscalYear), quarter(in.LatestFiscalYear-1)
		diff := max(cur-prior, prior-cur)
		over = over || diff > scoreQuarterDaysDiffMax
		values[it.name+"_q_days"], values[it.name+"_q_prior_year_days"], values[it.name+"_q_days_diff"] = strconv.Itoa(cur), strconv.Itoa(prior), strconv.Itoa(diff)
	}
	return values, over
}

// ScoreEvaluate 는 레인 A 채점 항목 1~6 을 순서대로 냄. 1·5 는 공식 출처가 없어 NOT_EVALUATED, 7 은 다른 로트 몫.
// 항목 2·3·4·6 중 하나라도 입력이 빠지면 그 항목은 결측(점수 nil)이고 소계도 결측 — 0 으로 세지 않음.
func ScoreEvaluate(in ScoreInput) (ScoreResult, error) {
	res := ScoreResult{Symbol: in.Symbol, SubtotalMax: ScoreSubtotalMax}
	if err := valCheckLatest(in.LatestQuarter); err != nil {
		return res, err
	}
	price, err := valParsePositive("observed price", in.ObservedPrice)
	if err != nil {
		return res, err
	}
	vr, err := valNewReader(in.Reports)
	if err != nil {
		return res, err
	}
	y, q := in.LatestFiscalYear, in.LatestQuarter
	notEvaluated := func(item int) ScoreItem {
		return ScoreItem{Item: item, Status: ScoreStatusNotEvaluated, Reason: ScoreReasonNoOfficialSource}
	}

	// 항목 2 — 전년 같은 분기 대비(계절성 때문에 직전 분기가 아님).
	var growth [4]*big.Rat
	for i, a := range []struct {
		year int
		it   valItem
	}{{y, valItemRevenue}, {y - 1, valItemRevenue}, {y, valItemOperating}, {y - 1, valItemOperating}} {
		if growth[i], err = vr.quarter(a.year, q, a.it); err != nil {
			return res, err
		}
	}
	// 사유는 하나만, 이 순서로: 입력 결측 → 개념 섞임 → 기간 차이(D10 165 (라)).
	var read []ValFact
	item2 := scoreMissing(2, ScoreReasonInputMissing, nil)
	if read, item2.Missing = vr.take(); len(item2.Missing) == 0 {
		if mixed := valMixedConcepts(read, in.Basis); len(mixed) > 0 {
			item2 = scoreUnfit(2, ScoreReasonConceptMixed, mixed)
		} else if days, over := scoreGrowthDays(in); over {
			item2 = scoreUnfit(2, ScoreReasonPeriodLength, days)
		} else {
			item2 = scoreScored(2, scoreGrowth(growth[0], growth[1], growth[2], growth[3]), map[string]string{
				"revenue_q": growth[0].RatString(), "revenue_q_prior_year": growth[1].RatString(),
				"operating_income_q": growth[2].RatString(), "operating_income_q_prior_year": growth[3].RatString(),
			})
		}
	}
	res.Read = append(res.Read, read...)

	// 항목 3 — 영업이익률(TTM 영업이익 ÷ TTM 매출)과 ROE(TTM 지배주주 순이익 ÷ 최근 분기말 지배주주 자본).
	rev, err := vr.ttm(y, q, valItemRevenue)
	if err != nil {
		return res, err
	}
	oi, err := vr.ttm(y, q, valItemOperating)
	if err != nil {
		return res, err
	}
	ni, err := vr.ttm(y, q, valItemNetIncome)
	if err != nil {
		return res, err
	}
	eqOwners, err := vr.read(y, valKindOf(q), valItemEquityOwners)
	if err != nil {
		return res, err
	}
	item3 := scoreMissing(3, ScoreReasonInputMissing, nil)
	if read, item3.Missing = vr.take(); len(item3.Missing) == 0 {
		if mixed := valMixedConcepts(read, in.Basis); len(mixed) > 0 {
			item3 = scoreUnfit(3, ScoreReasonConceptMixed, mixed)
		} else if rev.Sign() <= 0 {
			item3 = scoreMissing(3, ScoreReasonRevenueNonPos, nil) // 영업이익률이 정의되지 않음
		} else {
			opm, roe := new(big.Rat).Quo(oi, rev), finRatio(ni, eqOwners)
			item3 = scoreScored(3, scoreProfitability(opm, roe), map[string]string{
				"operating_margin_ttm": opm.RatString(), "roe": scoreRatString(roe),
			})
		}
	}
	res.Read = append(res.Read, read...)

	// 항목 4 — 부채비율 = 부채총계 ÷ 자본총계(최근 분기말).
	liab, err := vr.read(y, valKindOf(q), valItemLiabilities)
	if err != nil {
		return res, err
	}
	eq, err := vr.read(y, valKindOf(q), valItemTotalEquity)
	if err != nil {
		return res, err
	}
	item4 := scoreMissing(4, ScoreReasonInputMissing, nil)
	if read, item4.Missing = vr.take(); len(item4.Missing) == 0 {
		if liab.Sign() < 0 {
			// 음수 부채총계는 비율을 음수로 만들어 만점(2)이 붙음 — 0점 채점이 아니라 미채점(점수 칸 없음)으로 둬 소계 결측 규칙을 탐
			item4 = scoreMissing(4, ScoreReasonLiabilitiesNeg, nil)
		} else {
			ratio := finRatio(liab, eq)
			item4 = scoreScored(4, scoreLeverage(ratio), map[string]string{"debt_ratio": scoreRatString(ratio)})
		}
	}
	res.Read = append(res.Read, read...)

	// 항목 6 — 배당수익률 = 직전 연도 DPS ÷ 관측가. 자사주는 공식 출처로 판정하지 않음.
	item6 := scoreMissing(6, ScoreReasonInputMissing, []string{"dps"})
	if in.DPS != nil {
		dps, err := parseDecimal("dps", in.DPS.Value)
		if err != nil {
			return res, err
		}
		yield := new(big.Rat).Quo(dps, price)
		item6 = scoreScored(6, scoreYield(yield), map[string]string{"dividend_yield": yield.RatString()})
	}
	item6.Note = ScoreNoteBuyback

	res.Items = []ScoreItem{notEvaluated(1), item2, item3, item4, notEvaluated(5), item6}
	sum := 0
	for _, it := range res.Items {
		switch it.Status {
		case ScoreStatusMissing:
			res.SubtotalStatus = ScoreStatusMissing
			return res, nil
		case ScoreStatusScored:
			sum += *it.Points
		}
	}
	res.Subtotal, res.SubtotalStatus = &sum, ScoreStatusScored
	return res, nil
}
