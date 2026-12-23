package main

// w3b_review_test.go 는 W3b 자기 리뷰(gstack review — 시험 전문 · 적대 리뷰)가 짚은 미고정 갈래를 닫는 시험임. 입력은 testdata 실표본 + 합성 본문 · 메모리 전송뿐(실호출 0).

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"testing"
)

// TestLogicStopDecideCBEvidence 는 ② 의 근거 규칙을 고정함: 문턱을 넘는 건에 접수번호가 없으면 판정 불가(① 과 같음 — D10 82 (바)),
// 문턱을 넘는 건이 여럿이고 비율이 같으면 앞선 접수번호가 근거.
func TestLogicStopDecideCBEvidence(t *testing.T) {
	flat := lsReports(t, "1000", lsSeq("1", "1", "1", "1", "1", "1", "1")...)
	res, err := LogicStopDecide(LogicStopInput{LatestFiscalYear: 2026, LatestQuarter: 3, Reports: flat, CBChecked: true, Audit: lsAuditPass,
		CBDecisions: []DartCBDecision{lsCB("", "500")}})
	if err != nil || res.Reason != nil || !slices.Contains(res.Missing, "logic_stop_filing_absent") {
		t.Errorf("CB over the threshold without a filing id: %s %v missing %v, want undecided", res, err, res.Missing)
	}
	res, _ = LogicStopDecide(LogicStopInput{LatestFiscalYear: 2026, LatestQuarter: 3, Reports: flat, CBChecked: true, Audit: lsAuditPass,
		CBDecisions: []DartCBDecision{lsCB("", "500"), lsCB("20260601000001", "400")}})
	if res.Reason == nil || *res.Reason != LogicStopConvertibleBond || res.FilingID != "20260601000001" {
		t.Errorf("a confirmed CB reason beside an id-less one: %s, want the confirmed reason", res)
	}
	res, _ = LogicStopDecide(LogicStopInput{LatestFiscalYear: 2026, LatestQuarter: 3, Reports: flat, CBChecked: true, Audit: lsAuditPass,
		CBDecisions: []DartCBDecision{lsCB("20260701000001", "400"), lsCB("20260601000001", "400")}})
	if res.Reason == nil || res.FilingID != "20260601000001" || res.Ratio != "2/5" {
		t.Errorf("equal ratios: %s, want the earlier filing 20260601000001 at 2/5", res)
	}
}

// TestAssembleLaneBLookAhead 는 단계 날짜 뒤 접수 문서를 쓰지 않음을 고정함:
// 주식 총수가 단계 뒤 접수면 shares_filed_after_stage · 상승여력 nil, 목록에 있는 발행결정의 상세가 전부 단계 뒤 접수면 cvbd_unmatched · 판정 불가.
func TestAssembleLaneBLookAhead(t *testing.T) {
	docs := laneBDocs(t)
	docs.docs["shares 00126380 2025"] = []byte(strings.ReplaceAll(string(docs.docs["shares 00126380 2025"]), "20260310002820", "20261201002820"))
	docs.docs["list 1"] = laneBCBPage(t, laneBCBUnrelated, [4]string{"00126380", "005930", laneBCBName, "20260520000002"})
	docs.docs["cvbd 00126380"] = laneBCvbd(t, "00126380", [2]string{"20261201000009", "999,999,999,999,999"})
	in := laneBDay(t, krDay, map[string][]dspec{"005930": laneBBase(300)}, "005930")
	if _, err := laneBAssemble(t, &in, &discMem{resp: laneBResp(docs)}, 1000); err != nil {
		t.Fatal(err)
	}
	r, c := laneBRec(t, in, "005930"), laneBCand(t, in, "005930")
	if !slices.Contains(r.Missing, "shares_filed_after_stage") || c.Upside != nil {
		t.Errorf("shares filed after the stage: record %+v upside %v, want shares_filed_after_stage · no upside", r, c.Upside)
	}
	if !slices.Contains(r.Missing, "cvbd_unmatched") || r.LogicStop != nil || r.CB != nil {
		t.Errorf("listed CB whose only detail is filed after the stage: %+v, want cvbd_unmatched · undecided", r)
	}
}

// TestAssembleLaneBLimits 는 한도의 나머지 두 자리를 고정함: 시장 전체 문서에서 한도면 받을 종목 전원(보유 포함) refresh_deferred · 단계는 씀,
// 비교 기업 차례에서 한도면 그 비교 기업은 QueryFailed(오류 아님) · 보유는 판정 · 신규 후보는 refresh_deferred.
// 비교 기업의 최신 정기보고서 일시 실패(5xx)는 QueryFailed 로 삼키지 않고 오류.
func TestAssembleLaneBLimits(t *testing.T) {
	world := func() StageInput {
		return laneBDay(t, krDay, map[string][]dspec{"005930": laneBBase(300), "000100": laneBAbove()}, "005930", "000100")
	}
	in := world()
	if _, err := laneBAssemble(t, &in, &discMem{resp: laneBResp(laneBDocs(t))}, 1, "000100"); err != nil {
		t.Fatalf("limit on market-wide documents dropped the stage: %v", err)
	}
	for _, sym := range []string{"005930", "000100"} {
		if r := laneBRec(t, in, sym); !slices.Equal(r.Missing, []string{disclosureGapDeferred}) || r.LogicStop != nil {
			t.Errorf("%s after a market-document limit: %+v, want refresh_deferred only", sym, r)
		}
	}
	full := world()
	if _, err := laneBAssemble(t, &full, &discMem{resp: laneBResp(laneBDocs(t))}, 1000, "000100"); err != nil {
		t.Fatal(err)
	}
	c := full.LaneBCalls
	in = world()
	if _, err := laneBAssemble(t, &in, &discMem{resp: laneBResp(laneBDocs(t))}, c.Market+c.Held+1, "000100"); err != nil {
		t.Fatalf("limit during peers dropped the stage: %v", err)
	}
	if r := laneBRec(t, in, "000100"); len(r.Missing) != 0 || r.LogicStop == nil {
		t.Errorf("held 000100 %+v, want judged", r)
	}
	if r := laneBRec(t, in, "005930"); !slices.Equal(r.Missing, []string{disclosureGapDeferred}) {
		t.Errorf("new candidate after a peer-phase limit: %+v, want refresh_deferred only", r)
	}
	hot := laneBDocs(t)
	hot.status["fnltt 00126380 2026 11014"] = http.StatusBadGateway
	ids := map[string]string{"005930": "00126380"}
	if _, err := laneBPeer(context.Background(), testDiscSession(t, MarketKR, t.TempDir(), 1000, &discMem{resp: laneBResp(hot)}, discTestAt), ids, "005930", krDay); err == nil {
		t.Errorf("5xx on the peer's latest periodic report accepted as QueryFailed")
	}
}

// TestAssembleLaneBCBIntoFinFilter 는 목록의 전환사채가 재무 필터에 닿음을 고정함: 목록의 발행결정은 필터 CB 검사의 제외 근거(접수번호),
// 「포함하지만 같지 않은」 이름만 있는 종목은 CB 검사 보류(D10 45 — 상세 조회와 무관).
func TestAssembleLaneBCBIntoFinFilter(t *testing.T) {
	docs := laneBDocs(t)
	docs.docs["list 1"] = laneBCBPage(t, laneBCBUnrelated, [4]string{"00126380", "005930", laneBCBName, "20260520000002"},
		[4]string{"00000200", "000200", "주요사항보고서(전환사채권발행결정 철회)", "20261020000001"})
	docs.docs["cvbd 00126380"] = laneBCvbd(t, "00126380", [2]string{"20260520000002", "1,000"})
	in := laneBDay(t, krDay, map[string][]dspec{"005930": laneBBase(300), "000200": laneBBase(300)}, "005930", "000200")
	if _, err := laneBAssemble(t, &in, &discMem{resp: laneBResp(docs)}, 1000); err != nil {
		t.Fatal(err)
	}
	cbCheck := func(sym string) FinCheck {
		for _, f := range in.FinResults {
			if f.Symbol == sym {
				for _, c := range f.Checks {
					if c.Check == FinCheckConvertibleBond {
						return c
					}
				}
			}
		}
		t.Fatalf("no CB check for %s in %+v", sym, in.FinResults)
		return FinCheck{}
	}
	if c := cbCheck("005930"); c.Status != FinStatusExclude || c.Value != "20260520000002" {
		t.Errorf("samsung CB check %+v, want exclude on the listed filing", c)
	}
	if c := cbCheck("000200"); c.Status != FinStatusHold || c.Reason != FinReasonCBUnchecked {
		t.Errorf("000200 CB check %+v, want hold (ambiguous list name)", c)
	}
}

// TestLaneABDiscAssemblesBothLanes 는 생산 조립기가 KR 단계에서 레인 A 다음 레인 B 까지 돎을 고정함(KR run 이 쓰는 배선 — design D10 169).
func TestLaneABDiscAssemblesBothLanes(t *testing.T) {
	in := laneBDay(t, krDay, map[string][]dspec{"005930": laneBBase(300)}, "005930")
	ds := testDiscSession(t, MarketKR, t.TempDir(), 1000, &discMem{resp: laneBResp(laneBDocs(t))}, discTestAt)
	if err := (laneABDisc{}).Assemble(context.Background(), ds, &in); err != nil {
		t.Fatal(err)
	}
	if in.LaneAScores == nil || in.LaneBCalls == nil || len(in.LaneBRecords) != 1 {
		t.Errorf("lane A scores %v lane B calls %v records %d, want both lanes assembled", in.LaneAScores, in.LaneBCalls, len(in.LaneBRecords))
	}
}

// TestLaneBJudgeRecordsLogicStopCause 는 논리 손절 판정 불가의 까닭(LogicStopResult.Missing — 빠진 보고서)이 기록에 남음을 고정함.
// 최신 3분기 누적만 있고 반기가 없으면 3분기 단독 값을 못 내 판정 불가 — 기록에 logic_stop_undecided 와 그 반기 이름표가 함께 있어야 함.
func TestLaneBJudgeRecordsLogicStopCause(t *testing.T) {
	neg := "-5"
	q3 := ValReport{FiscalYear: 2026, Kind: valKindOf(3), FilingID: "20261110000001", OperatingIncome: &neg}
	sl := &laneBSlot{held: true, cbOK: true, d: krStockDocs{p: krPeriodic{latestY: 2026, latestQ: 3, reports: map[string]DiscReport{"2026/Q3": {Report: q3}}}}}
	cand := CandidateB{Symbol: "000100"}
	laneBJudge(&cand, sl, krDay, "", DartCBList{}, nil)
	if cand.LogicStop != nil || !slices.Contains(sl.rec.Missing, "logic_stop_undecided") ||
		!slices.ContainsFunc(sl.rec.Missing, func(m string) bool { return strings.HasPrefix(m, "2026/") && m != "2026/Q3" }) {
		t.Errorf("undecided logic stop record %v, want logic_stop_undecided with the missing report label", sl.rec.Missing)
	}
}
