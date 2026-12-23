package main

// logicstop.go 는 논리 손절 판정임(사람 결정 D10 82 — v6. D10 66 의 ① ② ③ 을 대체, ④ 판정 불가는 그대로).
// 입력은 레인과 무관함(정기보고서 · 전환사채 발행결정 상세 · 접수번호) — 레인 B 조립(assemble_laneb.go)이 지금 쓰고, 레인 A 는 후속 로트 L1 이 붙임.
// 「논리 손절은 상태가 아니라 사건을 잡는 자리」(사람 원문): TTM 적자(상태)는 보지 않고 흑자 → 적자 전환(사건)만 봄. 재무 필터의 TTM 검사는 그대로(신규 매수 제외용).
// 관리종목 · 상장폐지 / 횡령 · 배임 / 재무제표 재작성은 출처 · 표본 전이라 넣지 않음(D10 82).
// ③ LS1 감사의견(D10 84 사람 회신 3 「v7대로 매도」): 최근 사업보고서 당기 감사의견이 비적정이면 보유 정리, 확인 불가 · 못 읽음은 판정 불가(매도 없음 · 신규 매수 · 물타기 중단).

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
	// LogicStopAuditNonClean 은 ③ LS1 감사의견 사유임: 최근 사업보고서(단계 날짜까지 접수) 당기 감사의견이 비적정(부적정 · 비적정 · 한정 · 의견거절 — opendart_audit.go 판정).
	LogicStopAuditNonClean = "audit_nonclean"

	// logicStopMissConceptMixed 는 ① 이 함께 읽은 영업이익 값들의 개념이 섞여 ① 을 못 정한 까닭임(사유가 아니라 결측 이름표 — 사람 결정 2, 2026-12-23, D10 165).
	logicStopMissConceptMixed = "logic_stop_concept_mixed"
)

// logicStopCBRatioMin 은 ② 의 문턱(30%)임 — Go 상수 하나가 정본(R1 은 rules 파일 거울의 logicStopAuto.rules.cb_issue.ratio_min 에 찍기만 함 — 정본 뒤집기는 별도 로트, D10 110).
var logicStopCBRatioMin = big.NewRat(3, 10)

// LogicStopInput 은 논리 손절 판정 입력임(레인 무관).
// Reports = 단계 날짜까지 접수된 정기보고서(최신 = LatestFiscalYear · LatestQuarter). CBChecked = 최근 12개월 발행결정 상세를 끝까지 확인했는가
// (목록 · 상세 조회가 성공 — false 면 ② 를 판정 불가로 둠). CBDecisions = 그 12개월 안 발행결정(상세, 단계 날짜까지 접수된 것).
// Audit = 최근 사업보고서 당기 감사의견(단계 날짜까지 접수) — nil 이면 못 읽음(③ 판정 불가).
// Basis = 값마다의 개념(EDGAR 만) — nil(KR)이면 ① 의 개념 섞임을 보지 않음.
type LogicStopInput struct {
	LatestFiscalYear int
	LatestQuarter    int
	Reports          []ValReport
	CBChecked        bool
	CBDecisions      []DartCBDecision
	Audit            *LogicStopAudit
	Basis            ValBases
}

// LogicStopAudit 는 ③ 의 입력이자 레인 B 기록(LaneBRecord.Audit)임 — DartAuditVerdict 에서 판정 · 기록에 쓰는 값만 옮김.
// Outcome 은 DartAuditOutcome 의 문자열(nonclean · pass · unconfirmed), Reason 은 확인 불가 사유, Word 는 걸린 비적정 낱말,
// Sentence 는 원문 문장(비적정 · 확인 불가 — 「사유에 접수번호와 원문 문장을 그대로 남긴다」), FilingID 는 그 사업보고서 접수번호.
// 타입을 이 파일에 두는 까닭: 기록 타입은 리포트가 닿는데 opendart_audit.go 는 net/url 을 들임(offline_reach 시험 — 리포트 경로에 네트워크 파일 금지).
type LogicStopAudit struct {
	Outcome  string `json:"outcome"`
	Reason   string `json:"reason,omitempty"`
	Word     string `json:"word,omitempty"`
	Sentence string `json:"sentence,omitempty"`
	FilingID string `json:"filing_id,omitempty"`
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
// OperatingFacts 는 ① 이 실제로 읽은 영업이익 값들임(최근 분기가 0 이상이면 직전 4분기는 없음) — 호출자가 근거 기록을 이 목록으로 거름.
type LogicStopResult struct {
	Reason   *string
	FilingID string
	Ratio    string
	CB       []LogicStopCB
	Missing  []string

	OperatingFacts []ValFact
}

// LogicStopDecide 는 ① → ② → ③ 순으로 보고, 걸린 사유가 있으면 그 사유(판정 불가가 섞여 있어도 확정된 사유가 이김), 아니고 못 정한 것이 있으면 nil,
// 다 아니면 "" 를 돌려줌. 사유가 여럿이면 앞 순서(① → ② → ③)를 근거로 둠 — 문서에 우선순위가 없어 고정 순서로 둠(Manager 결정 필요로 보고). 형식이 틀린 입력(보고서 종류 · 중복 · 숫자 모양)은 보류가 아니라 오류임(호출자가 그 종목만 결측으로 둠).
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

	// ① 이 읽은 값들의 개념이 섞이면 ① 은 판정 불가임 — 정의가 다른 값끼리 뺀 부호로 매도도 「사유 없음」 도 만들지 않음(D10 165 (마)②).
	// take 가 비운 결측은 되돌려 놓음(② · ③ 의 결측과 함께 끝에서 꺼냄).
	res.OperatingFacts, vr.missing = vr.take()
	if len(valMixedConcepts(res.OperatingFacts, in.Basis)) > 0 {
		turn, undecided = false, true
		vr.missing = append(vr.missing, logicStopMissConceptMixed)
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
	// ③ LS1 감사의견(D10 84). 비적정이어도 근거 접수번호가 없으면 매도를 만들지 않고 보류(「근거 필수」).
	// 확인 불가 · 못 읽음 · 모르는 갈래는 판정 불가 — 매도 없음, 신규 매수 · 물타기 중단(「확인 불가는 매도 없음 · 미정」).
	audit := false
	switch a := in.Audit; {
	case a == nil:
		undecided = true
		vr.missing = append(vr.missing, "audit_unread")
	case a.Outcome == string(DartAuditPass):
	case a.Outcome == string(DartAuditNonClean) && a.FilingID != "":
		audit = true
	case a.Outcome == string(DartAuditNonClean):
		undecided = true
		vr.missing = append(vr.missing, "logic_stop_filing_absent")
	case a.Outcome == string(DartAuditUnconfirmed) && a.Reason != "":
		undecided = true
		vr.missing = append(vr.missing, a.Reason)
	default:
		undecided = true // 사유 없는 확인 불가 · 모르는 갈래 — 매도로도 「사유 없음」으로도 만들지 않음
		vr.missing = append(vr.missing, "audit_unread")
	}
	_, res.Missing = vr.take()

	switch {
	case turn:
		reason := LogicStopOperatingTurn
		res.Reason, res.FilingID = &reason, in.Reports[latest].FilingID
	case best != nil:
		reason := LogicStopConvertibleBond
		res.Reason, res.FilingID, res.Ratio = &reason, bestID, best.RatString()
	case audit:
		reason := LogicStopAuditNonClean
		res.Reason, res.FilingID = &reason, in.Audit.FilingID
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
