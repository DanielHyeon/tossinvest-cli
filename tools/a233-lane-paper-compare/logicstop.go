package main

// logicstop.go 는 논리 손절 판정임(사람 결정 D10 82 — v6. D10 66 의 ① ② ③ 을 대체, ④ 판정 불가는 그대로).
// 입력은 레인과 무관함(정기보고서 · 전환사채 발행결정 상세 · 접수번호) — 레인 B 조립(assemble_laneb.go)이 지금 쓰고, 레인 A 는 후속 로트 L1 이 붙임.
// 「논리 손절은 상태가 아니라 사건을 잡는 자리」(사람 원문): TTM 적자(상태)는 보지 않고 흑자 → 적자 전환(사건)만 봄. 재무 필터의 TTM 검사는 그대로(신규 매수 제외용).
// 관리종목 · 상장폐지 / 횡령 · 배임 / 재무제표 재작성은 출처 · 표본 전이라 넣지 않음(D10 82). 감사의견은 D10 74 그대로(보유 정리 없음).

import (
	"fmt"
	"math/big"
	"slices"
)

const (
	// LogicStopOperatingTurn 은 ① 적자 전환 사유임: 최근 분기(단독) 영업이익 < 0 그리고 그 직전 4개 분기(단독) 영업이익 합 > 0.
	LogicStopOperatingTurn = "operating_loss_turn"
	// LogicStopConvertibleBond 는 ② 전환사채 사유임: 최근 12개월 발행결정 가운데 건별 권면총액 ÷ 자본총계(최근 정기보고서) ≥ 30%(합산하지 않음).
	LogicStopConvertibleBond = "convertible_bond_ratio"
)

// logicStopCBRatioMin 은 ② 의 문턱(30%)임 — 지금은 Go 상수 하나(후속 로트 R1 이 rules.json logicStopAuto.rules.cb_issue.ratio_min 으로 옮김).
var logicStopCBRatioMin = big.NewRat(3, 10)

// LogicStopInput 은 논리 손절 판정 입력임(레인 무관).
// Reports = 단계 날짜까지 접수된 정기보고서(최신 = LatestFiscalYear · LatestQuarter). CBChecked = 최근 12개월 발행결정 상세를 끝까지 확인했는가
// (목록 · 상세 조회가 성공 — false 면 ② 를 판정 불가로 둠). CBDecisions = 그 12개월 안 발행결정(상세, 단계 날짜까지 접수된 것).
type LogicStopInput struct {
	LatestFiscalYear int
	LatestQuarter    int
	Reports          []ValReport
	CBChecked        bool
	CBDecisions      []DartCBDecision
}

// LogicStopCB 는 발행결정 한 건의 비율 기록임. Ratio 는 권면총액 ÷ 자본총계(정확한 유리수 문자열), 못 내면 "" 이고 Unknown 에 사유.
type LogicStopCB struct {
	FilingID string `json:"filing_id"`
	Ratio    string `json:"ratio,omitempty"`
	Unknown  string `json:"unknown,omitempty"`
}

// LogicStopResult 는 판정 결과임. Reason nil = 판정 불가(④ — 신규 매수 · 물타기 중단, 보유 유지), "" = 사유 없음, 그 밖 = 사유 코드.
// FilingID 는 사유의 근거 접수번호(① 최신 정기보고서 · ② 그 발행결정) — 근거 없는 사유는 내지 않음(D10 82 (바)).
// Ratio 는 ② 사유 건의 비율, CB 는 확인한 발행결정 건별 비율(사유 유무와 무관하게 남김), Missing 은 판정 불가 · 기록용 결측 이름표.
type LogicStopResult struct {
	Reason   *string
	FilingID string
	Ratio    string
	CB       []LogicStopCB
	Missing  []string
}

// LogicStopDecide 는 ① → ② 순으로 보고, 걸린 사유가 있으면 그 사유(판정 불가가 섞여 있어도 확정된 사유가 이김), 아니고 못 정한 것이 있으면 nil,
// 다 아니면 "" 를 돌려줌. 형식이 틀린 입력(보고서 종류 · 중복 · 숫자 모양)은 보류가 아니라 오류임(호출자가 그 종목만 결측으로 둠).
func LogicStopDecide(in LogicStopInput) (LogicStopResult, error) {
	var res LogicStopResult
	if err := valCheckLatest(in.LatestQuarter); err != nil {
		return res, err
	}
	vr, err := valNewReader(in.Reports)
	if err != nil {
		return res, err
	}
	y, q := in.LatestFiscalYear, in.LatestQuarter
	latest := slices.IndexFunc(in.Reports, func(r ValReport) bool { return r.FiscalYear == y && r.Kind == valKindOf(q) })
	undecided := false

	// ① 적자 전환. 최근 분기가 0 이상이면 직전 4분기를 읽지 않고 끊음 — 옛 보고서가 없다는 이유로 판정 불가가 되는 종목을 늘리지 않게(D10 82).
	turn := false
	cur, err := vr.quarter(y, q, valItemOperating)
	if err != nil {
		return res, err
	}
	switch {
	case cur == nil:
		undecided = true
	case cur.Sign() < 0:
		// 한 분기 앞에서 끝나는 4개 분기 단독 합 — q-1 = 0(최신 1분기)은 ttm 이 전년 4분기로 넘김(valuation.go).
		prior, err := vr.ttm(y, q-1, valItemOperating)
		if err != nil {
			return res, err
		}
		switch {
		case prior == nil:
			undecided = true
		case prior.Sign() > 0:
			if latest >= 0 && in.Reports[latest].FilingID != "" {
				turn = true
			} else {
				undecided = true // 근거 접수번호 없음 — 매도를 만들지 않음
				vr.missing = append(vr.missing, "logic_stop_filing_absent")
			}
		}
	}

	// ② 전환사채 — 건별 비율. 비율의 분모는 최신 정기보고서의 자본총계.
	var best *big.Rat
	bestID := ""
	if !in.CBChecked {
		undecided = true
	} else if len(in.CBDecisions) > 0 {
		var equity *big.Rat
		if latest >= 0 {
			if equity, err = vr.read(y, valKindOf(q), valItemTotalEquity); err != nil {
				return res, err
			}
		}
		for _, d := range in.CBDecisions {
			r, why := dartCBFaceToEquity(d, equity)
			rec := LogicStopCB{FilingID: d.FilingID, Unknown: why}
			if r == nil {
				undecided = true
			} else {
				rec.Ratio = r.RatString()
				switch {
				case r.Cmp(logicStopCBRatioMin) < 0:
				case d.FilingID == "":
					undecided = true // 문턱을 넘지만 근거 접수번호 없음 — 「사유 없음」으로도, 매도로도 만들지 않음(① 과 같음)
					vr.missing = append(vr.missing, "logic_stop_filing_absent")
				case best == nil || r.Cmp(best) > 0 || (r.Cmp(best) == 0 && d.FilingID < bestID):
					// 여러 건이 문턱을 넘으면 가장 큰 비율(같으면 앞선 접수번호)을 근거로 둠 — 어느 건이든 사유는 같음.
					best, bestID = r, d.FilingID
				}
			}
			res.CB = append(res.CB, rec)
		}
	}
	_, res.Missing = vr.take()

	switch {
	case turn:
		reason := LogicStopOperatingTurn
		res.Reason, res.FilingID = &reason, in.Reports[latest].FilingID
	case best != nil:
		reason := LogicStopConvertibleBond
		res.Reason, res.FilingID, res.Ratio = &reason, bestID, best.RatString()
	case undecided:
	default:
		none := ""
		res.Reason = &none
	}
	return res, nil
}

// String 은 시험 · 기록 출력용 요약임.
func (r LogicStopResult) String() string {
	if r.Reason == nil {
		return "<undecided>"
	}
	return fmt.Sprintf("%q %s %s", *r.Reason, r.FilingID, r.Ratio)
}
