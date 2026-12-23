package main

// assemble_lanea_logic.go 는 신호 단계의 레인 A 논리 손절 조립임(L1, tasks 3.28 — 사람 결정 D10 82 5번 · D10 113 · D10 114).
// 판정 함수는 logicstop.go LogicStopDecide 하나(새 판정 코드 없음). 이 파일은 문서를 받아 그 함수에 넣고 결과를 CandidateA.LogicStop 과 기록(lane_a_logic_stops)에 옮김.
// 대상(D10 113 (a)): 계좌 A 열린 포지션 종목(가격 선판정 · 후보군과 무관 — 공급자가 후보군 밖이면 뒤에 붙임) ∪ 가격 선판정을 통과한 후보군 후보.
// 가격 탈락 비보유 후보는 공시 호출 0(D10 50). 받는 순서는 보유 먼저(D10 72), 기록 순서는 후보 순서.
// KR: 레인 B 가 이미 쓰는 조회 그대로(laneBLoad — 정기보고서 · 감사의견 · 전환사채 목록과 상세, 주식 총수도 함께 받음) — 새 조회 종류 0.
// US: ① 적자 전환만(EDGAR companyfacts — 점수가 이미 받는 문서). ② 전환사채 · ③ 감사의견은 「자동 판정 없음」(not_judged)으로 기록하고 막지 않음.
// 실패 구분은 레인 A · B 조립과 같음: 종목 하나의 결정적 실패는 그 종목만 판정 불가(사유 기록), 시장 전체 문서의 그 밖 실패 · 일시 실패는 오류(단계 미기록),
// 한도는 단계를 쓰고 다 못 받은 종목을 refresh_deferred 판정 불가, 메우기 원문 없음은 그 사유로 판정 불가(D10 71 · 72).
// 판정 불가는 매도를 만들지 않음(신규 매수 · 역배열 추가 매수만 멈춤) — 받지 못한 것을 「사유 없음」 으로도, 사유로도 바꾸지 않음.
// 감사의견 통과 상수(DartAuditPass)가 opendart_audit.go(net/url)에 있어 리포트가 닿지 않는 이 파일에 둠(offline_reach 시험).

import (
	"context"
	"errors"
	"fmt"
	"slices"
)

// laneALogicUSNotJudged 는 US 에서 자동 판정하지 않는 논리 손절 사유 코드임(D10 82 5번 — 기록 · 리포트에 「자동 판정 없음」, 통과로 적지 않음).
var laneALogicUSNotJudged = []string{LogicStopConvertibleBond, LogicStopAuditNonClean}

// laneALogicUSDecide 는 US ① 만 보는 얇은 판정임: LogicStopDecide 를 고치지 않고 ② · ③ 을 「해당 없음」 입력(발행결정 확인 끝 · 0건, 감사의견 통과)으로 부름.
// 그 합성 입력은 판정을 통과시키는 자리일 뿐이라 결과의 CB 를 비우고, 호출자는 기록에 감사의견 · 전환사채 값을 싣지 않음(not_judged 로 적음).
// US 판정 불가는 ① 을 못 정할 때뿐(최근 분기 · 직전 4분기 결측, 근거 접수번호 없음) — ② · ③ 결측 때문에 US 매수가 0 이 되지 않게 함.
// basis 는 값마다의 개념임 — ① 이 읽은 영업이익 개념이 섞여도 판정 불가(D10 165).
func laneALogicUSDecide(y, q int, reports []ValReport, basis ValBases) (LogicStopResult, error) {
	res, err := LogicStopDecide(LogicStopInput{LatestFiscalYear: y, LatestQuarter: q, Reports: reports, Basis: basis, CBChecked: true,
		Audit: &LogicStopAudit{Outcome: string(DartAuditPass)}})
	res.CB = nil
	return res, err
}

// laneAInUniverse 는 sym 이 그 단계 후보군 멤버인지임(후보군 기록이 없는 입력 — 시험 · 조립기 단독 — 은 모두 멤버로 봄).
// 후보군 밖 보유 종목은 점수를 매기지 않음(신규 매수 대상이 아님 — 논리 손절 문서만, 브리프 「보유 종목 입력」).
func laneAInUniverse(u *UniverseRecord, sym string) bool {
	return u == nil || slices.ContainsFunc(u.Members, func(mb UniverseMember) bool { return mb.Symbol == sym })
}

// assembleLaneALogic 은 in 의 레인 A 후보에 논리 손절 입력(CandidateA.LogicStop)을 채우고 lane_a_logic_stops 를 적음. 단계 표지(LaneALogicStop)를 늘 켬 —
// 대상이 0 이어도 켜서 「이 단계는 L1 규칙으로 판정됐다」 를 남김(꺼진 단계는 L1 전 기록으로 읽힘).
func assembleLaneALogic(ctx context.Context, ds *discSession, in *StageInput) error {
	c, err := newDayCtx(in.Day, RegimeResult{})
	if err != nil {
		return err // SignalPhase 도 같은 입력에서 실패함(구조 결함) — 쓰지 않음
	}
	in.Day.LaneALogicStop = true
	var heldA []string
	if ds != nil {
		heldA = ds.heldA
	}
	var judge []int // 대상 후보 자리(후보 순서)
	for i, cand := range in.Day.CandidatesA {
		// 보유는 가격 선판정 · 후보군과 무관하게 받음(D10 113 (a)). 비보유는 후보군 안 · 가격 통과만(D10 50 — 떨어진 후보는 공시 호출 0).
		if slices.Contains(heldA, cand.Symbol) || laneAInUniverse(in.Universe, cand.Symbol) && laneAPriceScreen(c, cand.Symbol) == "" {
			judge = append(judge, i)
		}
	}
	if len(judge) == 0 {
		return nil
	}
	if ds == nil {
		return errors.New("a233: lane A logic stop needs a disclosure session (run opens it)")
	}
	m, day := in.Day.Market, in.Day.Date
	recs := make([]LaneALogicRecord, len(judge))
	srcs := make([][]SourceRecord, len(judge))
	// 1) 시장 전체 문서: KR 법인코드 표 + 전환사채 목록(레인 B 와 같은 문서 · 캐시), US 티커 표.
	var ids map[string]string
	var cb DartCBList
	var ciks map[string]int
	doc := discDocCorpCode
	if m == MarketKR {
		if ids, err = ds.dartCorpCodes(ctx, day); err == nil {
			doc = discDocCBList
			cb, err = ds.dartCBList(ctx, day)
		}
	} else {
		doc = discDocTickers
		ciks, err = ds.edgarTickers(ctx, day)
	}
	src := ds.take()
	if err != nil {
		// 한도면 대상 전원 refresh_deferred, 메우기 원문 없음이면 전원 그 사유(단계는 씀) — 판정 불가라 매도 · 신규 매수 · 추가 매수 모두 없음.
		// 그 밖 실패는 단계를 쓰지 않음(레인 A 점수 · 레인 B 의 표와 같은 규칙 — 결정적 실패로 보면 전원이 판정 불가로 한 번만 쓰는 단계에 굳음).
		why := ""
		if discLimit(err) {
			why = disclosureGapDeferred
		} else if w, ok := discMissReason(doc, err); ok && discBackfillMiss(w) {
			why = w
		} else {
			return fmt.Errorf("a233: lane A logic stop %s %s %s: %w", m, day, doc, err)
		}
		for k := range judge {
			recs[k] = LaneALogicRecord{Missing: []string{why}}
		}
	} else {
		// 2) 종목마다 — 보유 먼저(D10 72 「보유 종목 먼저 갱신」), 그 안은 후보 순서.
		for _, k := range laneAFetchOrder(in.Day.CandidatesA, judge, heldA) {
			sym := in.Day.CandidatesA[judge[k]].Symbol
			if m == MarketKR {
				recs[k], err = laneALogicKR(ctx, ds, ids, cb, sym, day)
			} else {
				recs[k], err = laneALogicUS(ctx, ds, ciks, sym, day)
			}
			srcs[k] = ds.take()
			if err != nil {
				if !discLimit(err) {
					return fmt.Errorf("a233: lane A logic stop %s %s %s: %w", m, day, sym, err)
				}
				// 일부만 받은 종목도 통째로 판정 불가(부분 문서로 판정하지 않음). 받은 문서는 캐시에 남아 다음 회차가 이어 받음.
				recs[k], srcs[k] = LaneALogicRecord{Missing: []string{disclosureGapDeferred}}, nil
			}
		}
	}
	// 3) 기록은 후보 순서. 판정 결과(nil = 판정 불가)를 후보 입력에 옮김. 출처: 시장 전체 → 종목마다.
	for k, i := range judge {
		cand := &in.Day.CandidatesA[i]
		r := recs[k]
		r.Symbol, r.Held = cand.Symbol, slices.Contains(heldA, cand.Symbol)
		if m == MarketUS {
			r.NotJudged = slices.Clone(laneALogicUSNotJudged)
		}
		r.Missing = laneBDone(r.Missing)
		cand.LogicStop = r.LogicStop
		in.LaneALogic = append(in.LaneALogic, r)
		src = append(src, srcs[k]...)
	}
	in.Sources = append(in.Sources, src...)
	return nil
}

// laneALogicKR 은 KR 종목 하나의 논리 손절임: 레인 B 와 같은 문서(laneBLoad)를 받고 laneBJudge 와 같은 방식으로 LogicStopDecide 를 부름.
// 결정적 실패는 기록의 Missing(판정 불가), 일시 실패 · 한도는 오류.
func laneALogicKR(ctx context.Context, ds *discSession, ids map[string]string, cb DartCBList, sym, day string) (LaneALogicRecord, error) {
	var rec LaneALogicRecord
	var sl laneBSlot
	if err := laneBLoad(ctx, ds, ids, cb, &sl, sym, day); err != nil {
		return rec, err
	}
	rec.Missing = append(rec.Missing, sl.d.missing...)
	rec.CBCovered = sl.covered // 일찍 돌아가는 갈래보다 앞에 실음(r1e6 — 정기보고서가 없으면 laneBLoad 가 전환사채 앞에서 돌아가 늘 0)
	if sl.d.p.latestQ == 0 {
		rec.Missing = append(rec.Missing, "logic_stop_undecided") // 정기보고서를 못 받음 → 판정 불가(④)
		return rec, nil
	}
	rec.Latest = fmt.Sprintf("%d %s", sl.d.p.latestY, valKindOf(sl.d.p.latestQ))
	ls, err := LogicStopDecide(LogicStopInput{LatestFiscalYear: sl.d.p.latestY, LatestQuarter: sl.d.p.latestQ, Reports: sl.d.p.list(),
		CBChecked: sl.cbOK, CBDecisions: sl.cb, Audit: sl.audit})
	rec.Audit = sl.audit
	if err != nil {
		rec.Missing = append(rec.Missing, "logic_stop_invalid") // 그 종목 보고서 모양 결함 — 판정 불가(그 종목만)
	} else {
		rec.LogicStop, rec.LogicStopFiling, rec.LogicStopRatio, rec.CB = ls.Reason, ls.FilingID, ls.Ratio, ls.CB
	}
	if rec.LogicStop == nil {
		rec.Missing = append(append(rec.Missing, "logic_stop_undecided"), ls.Missing...)
	}
	return rec, nil
}

// laneALogicUS 는 US 종목 하나의 논리 손절(① 만)임: 티커 → CIK → companyfacts(판정일 = 단계 날짜) → laneALogicUSDecide.
// 최신 정기보고서는 점수와 같음(companyfacts 가 단계 날짜까지 접수로 남긴 보고서 중 (회계연도, 종류)가 가장 늦은 것).
func laneALogicUS(ctx context.Context, ds *discSession, ciks map[string]int, sym, day string) (LaneALogicRecord, error) {
	var rec LaneALogicRecord
	cik, ok := ciks[sym]
	if !ok {
		rec.Missing = append(rec.Missing, "cik_absent")
		return rec, nil
	}
	ef, err := ds.edgarCompanyFacts(ctx, cik, day)
	if err != nil {
		w, ok := discMissReason(discDocCompanyFacts, err)
		if !ok {
			return rec, err
		}
		rec.Missing = append(rec.Missing, w)
		return rec, nil
	}
	if len(ef.Reports) == 0 {
		rec.Missing = append(rec.Missing, "no_periodic_report")
		return rec, nil
	}
	if ef.LatestDropped != "" {
		// 더 늦게 접수된 보고서를 해석이 버림 — 아래 last 는 최신이 아닐 수 있어 ① 을 판정하지 않음(판정 불가, 리뷰 C2). 점수(assemble_lanea.go)와 같은 판정.
		rec.Missing = append(rec.Missing, edgarMissLatestDropped)
		return rec, nil
	}
	last := ef.Reports[len(ef.Reports)-1].Report // parseEdgarFacts 가 (회계연도, 종류) 순으로 정렬함
	rec.Latest = fmt.Sprintf("%d %s", last.FiscalYear, last.Kind)
	reports := make([]ValReport, 0, len(ef.Reports))
	for _, r := range ef.Reports {
		reports = append(reports, r.Report)
	}
	ls, err := laneALogicUSDecide(last.FiscalYear, usQuarterOf[last.Kind], reports, laneABases(ef.Reports))
	if err != nil {
		rec.Missing = append(rec.Missing, "logic_stop_invalid")
	} else {
		rec.LogicStop, rec.LogicStopFiling = ls.Reason, ls.FilingID
		rec.InputNotes = laneALogicNotes(ef.Reports, ls.OperatingFacts, last.FiscalYear)
	}
	if rec.LogicStop == nil {
		rec.Missing = append(append(rec.Missing, "logic_stop_undecided"), ls.Missing...)
	}
	return rec, nil
}
