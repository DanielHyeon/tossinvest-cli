package main

// l1r_report_test.go 는 L1r 로트(tasks 3.36)의 리포트 시험임 — 리포트 글만 바꿈(판정 · 신호 기록 0줄).
// 기대값 출처 — 「사람」(D10 115 확인 거리 둘): 「`refresh_deferred` 포함 건: 「안 산 후보」 총계에는 넣되, `logical_unjudgeable`과 분리해 두 줄로 적으세요.」 ·
// 「같은 종목이 연속 며칠 막혔는지(최대·평균 N거래일)를 한 줄 더 붙여 주세요. 판단의 근거는 지속 쪽입니다.」
// 「Manager」(D10 115 (다) · (라), L1r 브리프): 기록 없는 표지는 셋째 수 · 메우기 원문 없음은 판정 불가 쪽 · 「연속」 = 그 시장 거래일 달력에서 붙은 날,
// 신호 단계가 없는 거래일 · L1 전 기록 단계에서 끊음 · 구간 0 이면 「해당 없음」 · 최대 구간 동률은 정렬 순서 첫째.
// 기대 문구 · 수는 손으로 셈(아래 표). 종목 기호 · 날짜는 전부 지어낸 값임.

import (
	"strings"
	"testing"
)

// l1rStage 는 거래일 달력 cal 의 d 까지를 단계 입력의 거래일 목록으로 단 신호 단계임(on = 논리 손절 표지).
func l1rStage(cal []string, d string, on bool, recs []LaneALogicRecord, sigs []CandidateSignal) synthStage {
	var days []string
	for _, x := range cal {
		if x <= d {
			days = append(days, x)
		}
	}
	return synthStage{in: StageInput{Day: DayInput{TradingDays: days, LaneALogicStop: on}, LaneALogic: recs}, sigs: sigs}
}

// l1rRec 는 판정 불가(LogicStop nil) 기록 하나임.
func l1rRec(sym string, missing ...string) LaneALogicRecord {
	return LaneALogicRecord{Symbol: sym, Missing: missing}
}

// TestL1rReportSplitAndStreak 는 두 갈래 합 = 총계 · 기록 없는 표지 · 연속(사흘 · 신호 단계가 없는 거래일 끊김 · L1 전 단계 끊김 · 동률 · 평균 반올림) · (가)/(나) 기준이
// 다른 값 · KR/US 안 섞임을 한 픽스처로 글자 전체 고정함.
// KR 달력 01-04 05 06 07 08 11 12 13(07 은 단계 기록 없음, 11 은 L1 전 기록 단계):
//
//	04: A 나(기록 undecided → 판정 불가) · B 가만(total_below_8, 기록 refresh_deferred → 수집 미룸) · E 가만(기록 없음) · H 보유(표지 있어도 뺌)
//	05: A 나(refresh_deferred → 수집 미룸) · B 가만(판정 불가)
//	06: A 나(판정 불가) · B 가만(판정 불가)
//	08: A 나(판정 불가) · B 가만(판정 불가)            ← 07 기록 없음이라 06 과 끊김
//	11: L1 전 기록(표지 꺼짐) — A 신호에 표지를 일부러 달아도 세지 않음
//	12: A 나(판정 불가)                                 ← 11 이 L1 전 단계라 08 과 끊김(그 사이 막힌 날로 세지 않음)
//	13: C 가만(기록 cb_list_backfill_no_original → 판정 불가 쪽)
//
// (가) 총계 11건 · 4종목 = 판정 불가 8(04 A · 05 B · 06 A B · 08 A B · 12 A · 13 C) + 수집 미룸 2(04 B · 05 A) + 기록 없음 1(04 E).
// (나) 5건 · 1종목 = 판정 불가 4 + 수집 미룸 1.
// 연속 (가): A 04~06(3) · 08(1) · 12(1), B 04~06(3) · 08(1), C 13(1), E 04(1) → 7구간 · 4종목 · 최대 3(동률 A · B → 정렬 첫째 A) · 평균 11/7 = 1.571… → 1.57.
// 연속 (나): A 04~06(3) · 08(1) · 12(1) → 3구간 · 1종목 · 최대 3 · 평균 5/3 = 1.666… → 1.67(버림이면 1.66).
// US 달력 01-05 06: A 나 두 날(판정 불가) — KR 과 같은 기호여도 섞지 않음 → 2건 · 1종목, 1구간 · 최대 2 · 평균 2.00.
func TestL1rReportSplitAndStreak(t *testing.T) {
	root := t.TempDir()
	kr := []string{"2027-01-04", "2027-01-05", "2027-01-06", "2027-01-07", "2027-01-08", "2027-01-11", "2027-01-12", "2027-01-13"}
	und, def, bf := "logic_stop_undecided", disclosureGapDeferred, discDocCBList+"_"+disclosureGapBackfill
	ksig := map[string]synthStage{
		kr[0]: l1rStage(kr, kr[0], true,
			[]LaneALogicRecord{l1rRec("A", und), l1rRec("B", def), {Symbol: "H", Held: true, Missing: []string{und}}},
			[]CandidateSignal{l1Sig("A", ReasonLogicalUnjudgeable, true), l1Sig("B", "total_below_8", true), l1Sig("E", "total_below_8", true), l1Sig("H", ReasonLogicalUnjudgeable, true)}),
		kr[1]: l1rStage(kr, kr[1], true, []LaneALogicRecord{l1rRec("A", def), l1rRec("B", und)},
			[]CandidateSignal{l1Sig("A", ReasonLogicalUnjudgeable, true), l1Sig("B", "total_below_8", true)}),
		kr[2]: l1rStage(kr, kr[2], true, []LaneALogicRecord{l1rRec("A", und), l1rRec("B", und)},
			[]CandidateSignal{l1Sig("A", ReasonLogicalUnjudgeable, true), l1Sig("B", "total_below_8", true)}),
		kr[4]: l1rStage(kr, kr[4], true, []LaneALogicRecord{l1rRec("A", und), l1rRec("B", und)},
			[]CandidateSignal{l1Sig("A", ReasonLogicalUnjudgeable, true), l1Sig("B", "total_below_8", true)}),
		kr[5]: l1rStage(kr, kr[5], false, nil, []CandidateSignal{l1Sig("A", ReasonLogicalUnjudgeable, true)}),
		kr[6]: l1rStage(kr, kr[6], true, []LaneALogicRecord{l1rRec("A", und)}, []CandidateSignal{l1Sig("A", ReasonLogicalUnjudgeable, true)}),
		kr[7]: l1rStage(kr, kr[7], true, []LaneALogicRecord{l1rRec("C", bf)}, []CandidateSignal{l1Sig("C", "total_below_8", true)}),
	}
	for _, d := range kr {
		s, ok := ksig[d]
		if !ok {
			continue
		}
		writeSynth(t, root, MarketKR, d, StageFills, synthStage{})
		writeSynth(t, root, MarketKR, d, stageSignals, s)
	}
	us := []string{"2027-01-05", "2027-01-06"}
	for _, d := range us {
		writeSynth(t, root, MarketUS, d, StageFills, synthStage{})
		writeSynth(t, root, MarketUS, d, stageSignals, l1rStage(us, d, true, []LaneALogicRecord{l1rRec("A", und)}, []CandidateSignal{l1Sig("A", ReasonLogicalUnjudgeable, true)}))
	}
	got := l1ReportSection(t, root, kr[7])
	want := "\n\n" +
		"- KR 기록(종목 · 일): 사유 0건 · 판정 불가 11건 · 사유 없음 0건(L1 전 기록 신호 단계 1개 — 논리 손절 검사 없음, 세지 않음)\n" +
		"  - 판정 불가: 2027-01-04 A 후보\n" +
		"  - 판정 불가: 2027-01-04 B 후보\n" +
		"  - 판정 불가: 2027-01-04 H 보유\n" +
		"  - 판정 불가: 2027-01-05 A 후보\n" +
		"  - 판정 불가: 2027-01-05 B 후보\n" +
		"  - 판정 불가: 2027-01-06 A 후보\n" +
		"  - 판정 불가: 2027-01-06 B 후보\n" +
		"  - 판정 불가: 2027-01-08 A 후보\n" +
		"  - 판정 불가: 2027-01-08 B 후보\n" +
		"  - 판정 불가: 2027-01-12 A 후보\n" +
		"  - 판정 불가: 2027-01-13 C 후보\n" +
		"- KR 판정 불가로 안 산 후보(가격 선판정 통과 · 논리 손절 판정 불가, 보유 종목 제외): 11건(후보 · 일) · 4종목\n" +
		"- KR 위 총계 중 판정 불가(문서를 받았거나 받을 수 없어 못 정함 — 그 단계 기록 결측에 refresh_deferred 없음, 메우기 원문 없음 포함): 8건(후보 · 일)\n" +
		"- KR 위 총계 중 수집 미룸(공시 한도로 그 회차에 문서를 못 받음 — 그 단계 기록 결측에 refresh_deferred, 판정 결과 아님): 2건(후보 · 일)\n" +
		"- KR 위 총계 중 기록 없음(신호 표지는 있으나 그 단계 논리 손절 기록에 그 종목 줄 없음): 1건(후보 · 일)\n" +
		"- KR 경고: 위 「기록 없음」 은 정상 실행(run)이 쓴 단계에서는 생기지 않는 수임 — 그 신호 단계 inputs.json 의 논리 손절 기록을 확인할 것\n" + // R1m ③ 경고(기록 없음 ≠ 0)
		"- KR 그중 판정 불가 하나 때문에 못 산 후보(다른 조건 전부 통과 — 신호 사유 logical_unjudgeable): 5건(후보 · 일) · 1종목(건수 가름 — 판정 불가 4 · 수집 미룸 1)\n" +
		"- KR 같은 종목이 연속 막힌 거래일(그 단계 입력의 거래일 목록에서 바로 앞 거래일에도 막혀야 이음 — 신호 단계가 없는 거래일 · L1 전 기록 단계에서 끊음): " +
		"(가) 기준(가격 선판정 통과 · 판정 불가) 구간 7개 · 4종목 · 최대 3거래일(A 2027-01-04~2027-01-06) · 평균 1.57거래일 / " +
		"(나) 기준(신호 사유 logical_unjudgeable) 구간 3개 · 1종목 · 최대 3거래일(A 2027-01-04~2027-01-06) · 평균 1.67거래일\n" +
		"- KR 멈춘 역배열 추가 매수(leg_blocked logical_unjudgeable, 단계 소비 없음): 0건\n" +
		"- US 기록(종목 · 일): 사유 0건 · 판정 불가 2건 · 사유 없음 0건\n" +
		"  - 판정 불가: 2027-01-05 A 후보\n" +
		"  - 판정 불가: 2027-01-06 A 후보\n" +
		"- US 판정 불가로 안 산 후보(가격 선판정 통과 · 논리 손절 판정 불가, 보유 종목 제외): 2건(후보 · 일) · 1종목\n" +
		"- US 위 총계 중 판정 불가(문서를 받았거나 받을 수 없어 못 정함 — 그 단계 기록 결측에 refresh_deferred 없음, 메우기 원문 없음 포함): 2건(후보 · 일)\n" +
		"- US 위 총계 중 수집 미룸(공시 한도로 그 회차에 문서를 못 받음 — 그 단계 기록 결측에 refresh_deferred, 판정 결과 아님): 0건(후보 · 일)\n" +
		"- US 그중 판정 불가 하나 때문에 못 산 후보(다른 조건 전부 통과 — 신호 사유 logical_unjudgeable): 2건(후보 · 일) · 1종목(건수 가름 — 판정 불가 2 · 수집 미룸 0)\n" +
		"- US 같은 종목이 연속 막힌 거래일(그 단계 입력의 거래일 목록에서 바로 앞 거래일에도 막혀야 이음 — 신호 단계가 없는 거래일 · L1 전 기록 단계에서 끊음): " +
		"(가) 기준(가격 선판정 통과 · 판정 불가) 구간 1개 · 1종목 · 최대 2거래일(A 2027-01-05~2027-01-06) · 평균 2.00거래일 / " +
		"(나) 기준(신호 사유 logical_unjudgeable) 구간 1개 · 1종목 · 최대 2거래일(A 2027-01-05~2027-01-06) · 평균 2.00거래일\n" +
		"- US 멈춘 역배열 추가 매수(leg_blocked logical_unjudgeable, 단계 소비 없음): 0건\n" +
		"- US 전환사채(②) · 감사의견(③): 자동 판정 없음(D10 82 5번 — US 는 분기 영업이익 ① 만 판정, 통과로 세지 않음)\n"
	if got != want {
		t.Errorf("section\n%s\nwant\n%s", got, want)
	}
}

// TestL1rSplitOnlyOneSide 는 수집 미룸만 · 판정 불가만인 시장을 가름(KR = 수집 미룸만 · (나) 도 미룸만, US = 판정 불가만 · (나) 0 → (나) 기준 「해당 없음」).
// 거래일 목록이 그날 하나뿐인 단계(앞 거래일 모름)는 이어 붙이지 않음 — KR 두 날이 각자 한 구간.
func TestL1rSplitOnlyOneSide(t *testing.T) {
	root := t.TempDir()
	d1, d2 := "2027-01-04", "2027-01-05"
	for _, d := range []string{d1, d2} {
		writeSynth(t, root, MarketKR, d, StageFills, synthStage{})
		writeSynth(t, root, MarketKR, d, stageSignals, synthStage{in: StageInput{Day: DayInput{LaneALogicStop: true}, LaneALogic: []LaneALogicRecord{l1rRec("P", disclosureGapDeferred)}},
			sigs: []CandidateSignal{l1Sig("P", ReasonLogicalUnjudgeable, true)}})
	}
	writeSynth(t, root, MarketUS, d1, StageFills, synthStage{})
	writeSynth(t, root, MarketUS, d1, stageSignals, synthStage{in: StageInput{Day: DayInput{LaneALogicStop: true}, LaneALogic: []LaneALogicRecord{l1rRec("Q", "operating_income_missing")}},
		sigs: []CandidateSignal{l1Sig("Q", "total_below_8", true)}})
	sec := l1ReportSection(t, root, d2)
	w3cbWant(t, "section", sec,
		"- KR 판정 불가로 안 산 후보(가격 선판정 통과 · 논리 손절 판정 불가, 보유 종목 제외): 2건(후보 · 일) · 1종목\n"+
			"- KR 위 총계 중 판정 불가(문서를 받았거나 받을 수 없어 못 정함 — 그 단계 기록 결측에 refresh_deferred 없음, 메우기 원문 없음 포함): 0건(후보 · 일)\n"+
			"- KR 위 총계 중 수집 미룸(공시 한도로 그 회차에 문서를 못 받음 — 그 단계 기록 결측에 refresh_deferred, 판정 결과 아님): 2건(후보 · 일)\n"+
			"- KR 그중 판정 불가 하나 때문에 못 산 후보(다른 조건 전부 통과 — 신호 사유 logical_unjudgeable): 2건(후보 · 일) · 1종목(건수 가름 — 판정 불가 0 · 수집 미룸 2)\n",
		"(가) 기준(가격 선판정 통과 · 판정 불가) 구간 2개 · 1종목 · 최대 1거래일(P 2027-01-04~2027-01-04) · 평균 1.00거래일 / "+
			"(나) 기준(신호 사유 logical_unjudgeable) 구간 2개 · 1종목 · 최대 1거래일(P 2027-01-04~2027-01-04) · 평균 1.00거래일\n",
		"- US 위 총계 중 판정 불가(문서를 받았거나 받을 수 없어 못 정함 — 그 단계 기록 결측에 refresh_deferred 없음, 메우기 원문 없음 포함): 1건(후보 · 일)\n"+
			"- US 위 총계 중 수집 미룸(공시 한도로 그 회차에 문서를 못 받음 — 그 단계 기록 결측에 refresh_deferred, 판정 결과 아님): 0건(후보 · 일)\n"+
			"- US 그중 판정 불가 하나 때문에 못 산 후보(다른 조건 전부 통과 — 신호 사유 logical_unjudgeable): 0건(후보 · 일) · 0종목(건수 가름 — 판정 불가 0 · 수집 미룸 0)\n",
		"(가) 기준(가격 선판정 통과 · 판정 불가) 구간 1개 · 1종목 · 최대 1거래일(Q 2027-01-04~2027-01-04) · 평균 1.00거래일 / "+
			"(나) 기준(신호 사유 logical_unjudgeable) 구간 0개 — 최대 · 평균 해당 없음\n")
	for _, no := range []string{"기록 없음(신호 표지는", "평균 0", "최대 0"} {
		if strings.Contains(sec, no) {
			t.Errorf("section carries %q\n%s", no, sec)
		}
	}
}

// TestL1rLongestNotFirst 는 첫 판 변이 뒤 BTM 점검에서 더함(변이 S06 · C07 이 이 시험 전에 살아남음 — mutation/l1r-mutations.txt 2판):
// 최대 구간이 (종목, 시작일) 정렬 첫째가 아닌 경우와 (나) 괄호의 「기록 없음」 수.
// KR 달력 01-04 05 06: 04 P 가만(판정 불가) · Q 나(판정 불가), 05 Q 나(기록 줄 없음), 06 Q 나(판정 불가).
// (가) 4건 · 2종목 = 판정 불가 3 + 수집 미룸 0 + 기록 없음 1. (나) 3건 · 1종목(건수 가름 — 판정 불가 2 · 수집 미룸 0 · 기록 없음 1).
// 연속 (가): P 04(1) · Q 04~06(3) → 2구간 · 2종목 · 최대 3(Q — 정렬 둘째) · 평균 4/2 = 2.00. (나): Q 04~06 → 1구간 · 최대 3 · 평균 3.00.
func TestL1rLongestNotFirst(t *testing.T) {
	root := t.TempDir()
	cal := []string{"2027-01-04", "2027-01-05", "2027-01-06"}
	und := "logic_stop_undecided"
	st := []synthStage{
		l1rStage(cal, cal[0], true, []LaneALogicRecord{l1rRec("P", und), l1rRec("Q", und)},
			[]CandidateSignal{l1Sig("P", "total_below_8", true), l1Sig("Q", ReasonLogicalUnjudgeable, true)}),
		l1rStage(cal, cal[1], true, nil, []CandidateSignal{l1Sig("Q", ReasonLogicalUnjudgeable, true)}),
		l1rStage(cal, cal[2], true, []LaneALogicRecord{l1rRec("Q", und)}, []CandidateSignal{l1Sig("Q", ReasonLogicalUnjudgeable, true)}),
	}
	for i, d := range cal {
		writeSynth(t, root, MarketKR, d, StageFills, synthStage{})
		writeSynth(t, root, MarketKR, d, stageSignals, st[i])
	}
	sec := l1ReportSection(t, root, cal[2])
	w3cbWant(t, "section", sec,
		"- KR 판정 불가로 안 산 후보(가격 선판정 통과 · 논리 손절 판정 불가, 보유 종목 제외): 4건(후보 · 일) · 2종목\n"+
			"- KR 위 총계 중 판정 불가(문서를 받았거나 받을 수 없어 못 정함 — 그 단계 기록 결측에 refresh_deferred 없음, 메우기 원문 없음 포함): 3건(후보 · 일)\n"+
			"- KR 위 총계 중 수집 미룸(공시 한도로 그 회차에 문서를 못 받음 — 그 단계 기록 결측에 refresh_deferred, 판정 결과 아님): 0건(후보 · 일)\n"+
			"- KR 위 총계 중 기록 없음(신호 표지는 있으나 그 단계 논리 손절 기록에 그 종목 줄 없음): 1건(후보 · 일)\n"+
			"- KR 경고: 위 「기록 없음」 은 정상 실행(run)이 쓴 단계에서는 생기지 않는 수임 — 그 신호 단계 inputs.json 의 논리 손절 기록을 확인할 것\n"+ // R1m ③ 경고(기록 없음 ≠ 0)
			"- KR 그중 판정 불가 하나 때문에 못 산 후보(다른 조건 전부 통과 — 신호 사유 logical_unjudgeable): 3건(후보 · 일) · 1종목(건수 가름 — 판정 불가 2 · 수집 미룸 0 · 기록 없음 1)\n",
		"(가) 기준(가격 선판정 통과 · 판정 불가) 구간 2개 · 2종목 · 최대 3거래일(Q 2027-01-04~2027-01-06) · 평균 2.00거래일 / "+
			"(나) 기준(신호 사유 logical_unjudgeable) 구간 1개 · 1종목 · 최대 3거래일(Q 2027-01-04~2027-01-06) · 평균 3.00거래일\n")
}

// TestL1rTieSortsNotInsertion 은 자기 리뷰(gstack review — testing 전문가)가 짚은 것을 고정함: 최대 구간 동률은 넣은 순서가 아니라 (종목, 시작일) 정렬 첫째.
// KR 달력 01-04 05: 두 날 다 신호 · 기록 순서가 B 다음 A(후보 순서는 기호 순이 아닐 수 있음) — 둘 다 가만 2거래일 동률 → 최대는 A.
func TestL1rTieSortsNotInsertion(t *testing.T) {
	root := t.TempDir()
	cal := []string{"2027-01-04", "2027-01-05"}
	und := "logic_stop_undecided"
	for _, d := range cal {
		writeSynth(t, root, MarketKR, d, StageFills, synthStage{})
		writeSynth(t, root, MarketKR, d, stageSignals, l1rStage(cal, d, true, []LaneALogicRecord{l1rRec("B", und), l1rRec("A", und)},
			[]CandidateSignal{l1Sig("B", "total_below_8", true), l1Sig("A", "total_below_8", true)}))
	}
	w3cbWant(t, "section", l1ReportSection(t, root, cal[1]),
		"(가) 기준(가격 선판정 통과 · 판정 불가) 구간 2개 · 2종목 · 최대 2거래일(A 2027-01-04~2027-01-05) · 평균 2.00거래일 / "+
			"(나) 기준(신호 사유 logical_unjudgeable) 구간 0개 — 최대 · 평균 해당 없음\n")
}
