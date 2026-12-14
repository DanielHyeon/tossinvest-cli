package main

// l1_report_test.go 는 L1 로트(tasks 3.28)의 리포트 · verify 시험임.
// 기대값 출처 — 「사람」(D10 114 ①): 「판정 불가로 안 산 후보가 몇 건인지, 그중 가격 조건이 계속 맞았던 게 몇 건인지를 나눠서 리포트에 적어 주세요.」
// D10 82 5번: 「KR은 L1(공시), US는 분기 영업이익만 자동 판정. 나머지는 리포트에 「자동 판정 없음」」 · 「조용히 빠지면 「신호가 없었다」와 구분되지 않는다.」
// 「Manager」(브리프): (가) 가격 선판정 통과 · 판정 불가 후보(후보 · 일)와 종목 수, (나) 그중 신호 사유 logical_unjudgeable — 한 줄씩, 0 이어도 줄.
// 종목 기호 · 날짜 · 접수번호는 전부 지어낸 값임.

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// l1ReportSection 은 리포트 본문의 레인 A 논리 손절 절(머리부터 다음 절 전까지)임.
func l1ReportSection(t *testing.T, root, asOf string) string {
	t.Helper()
	_, body := w3cbReport(t, root, asOf)
	i := strings.Index(body, l1ReportHead)
	if i < 0 {
		t.Fatalf("no lane A logic stop section\n%s", body)
	}
	s := body[i+len(l1ReportHead):]
	if j := strings.Index(s, "\n## "); j >= 0 {
		s = s[:j]
	}
	return s
}

// l1Sig 는 레인 A 신호 기록 하나임.
func l1Sig(sym, reason string, unjudgeable bool) CandidateSignal {
	return CandidateSignal{Lane: "A", Symbol: sym, Reason: reason, Pass: reason == "", LogicUnjudgeable: unjudgeable, CloseSource: dailyCloseSource[MarketKR]}
}

// TestL1ReportUnjudgeableCounts 는 (가) > (나) > 0 인 픽스처로 리포트 절을 글자 전체로 고정함:
//   - KR 첫날: 계좌 A 보유 X(기록의 held — 사유 audit_nonclean, 추가 매수 멈춤 1건) — 보유라 (가) · (나) 에서 뺌(신호에 표지가 있어도).
//     A(판정 불가 · 다른 조건 다 통과 → logical_unjudgeable), B(판정 불가 · 점수 미달 total_below_8 에 가려짐), C(사유 없음).
//   - KR 둘째 날: A 다시 logical_unjudgeable.
//     → (가) 3건(A 2일 · B 1일) · 2종목, (나) 2건 · 1종목. 기록: 사유 1 · 판정 불가 4(X 보유는 사유라 아님 — A 2 · B 1 · D 1) · 사유 없음 1.
//   - KR 셋째 날: L1 전 기록(표지 없음) — 판정 대상 밖으로 따로 셈.
//   - US: 한 단계 기록(사유 없음 1) — (가) · (나) 0 줄과 ② · ③ 「자동 판정 없음」 줄.
func TestL1ReportUnjudgeableCounts(t *testing.T) {
	root := t.TempDir()
	d1, d2, d3 := "2027-01-04", "2027-01-05", "2027-01-06"
	day1 := synthStage{
		in: StageInput{Day: DayInput{LaneALogicStop: true}, LaneALogic: []LaneALogicRecord{
			{Symbol: "A", Missing: []string{"audit_unread", "logic_stop_undecided"}},
			{Symbol: "B", Missing: []string{"logic_stop_undecided"}},
			{Symbol: "C", LogicStop: l1Stop(""), Missing: []string{}},
			{Symbol: "X", Held: true, LogicStop: l1Stop(LogicStopAuditNonClean), LogicStopFiling: "20261201000001", Missing: []string{}},
		}},
		sigs:   []CandidateSignal{l1Sig("A", ReasonLogicalUnjudgeable, true), l1Sig("B", "total_below_8", true), l1Sig("C", "", false), l1Sig("X", ReasonLogicalUnjudgeable, true)},
		events: []Event{{Account: AccountA, Market: MarketKR, Symbol: "X", Kind: EventLegBlocked, Reason: ReasonLogicalUnjudgeable}},
	}
	day2 := synthStage{
		in: StageInput{Day: DayInput{LaneALogicStop: true}, LaneALogic: []LaneALogicRecord{
			{Symbol: "A", Missing: []string{"logic_stop_undecided"}},
			{Symbol: "D", Held: true, Missing: []string{"refresh_deferred"}},
		}},
		sigs: []CandidateSignal{l1Sig("A", ReasonLogicalUnjudgeable, true)},
	}
	for i, s := range []synthStage{day1, day2, {}} {
		d := []string{d1, d2, d3}[i]
		writeSynth(t, root, MarketKR, d, StageFills, synthStage{})
		writeSynth(t, root, MarketKR, d, stageSignals, s)
	}
	writeSynth(t, root, MarketUS, d1, StageFills, synthStage{})
	writeSynth(t, root, MarketUS, d1, stageSignals, synthStage{in: StageInput{Day: DayInput{LaneALogicStop: true}, LaneALogic: []LaneALogicRecord{
		{Symbol: "SYNC", LogicStop: l1Stop(""), NotJudged: []string{LogicStopConvertibleBond, LogicStopAuditNonClean}, Missing: []string{}}}}})
	got := l1ReportSection(t, root, d3)
	want := "\n\n" +
		"- KR 기록(종목 · 일): 사유 1건 · 판정 불가 4건 · 사유 없음 1건(L1 전 기록 신호 단계 1개 — 논리 손절 검사 없음, 세지 않음)\n" +
		"  - 사유: " + d1 + " X 보유 · audit_nonclean · 접수번호 20261201000001\n" +
		"  - 판정 불가: " + d1 + " A 후보\n" +
		"  - 판정 불가: " + d1 + " B 후보\n" +
		"  - 판정 불가: " + d2 + " A 후보\n" +
		"  - 판정 불가: " + d2 + " D 보유\n" +
		"- KR 판정 불가로 안 산 후보(가격 선판정 통과 · 논리 손절 판정 불가, 보유 종목 제외): 3건(후보 · 일) · 2종목\n" +
		"- KR 위 총계 중 판정 불가(문서를 받았거나 받을 수 없어 못 정함 — 그 단계 기록 결측에 refresh_deferred 없음, 메우기 원문 없음 포함): 3건(후보 · 일)\n" +
		"- KR 위 총계 중 수집 미룸(공시 한도로 그 회차에 문서를 못 받음 — 그 단계 기록 결측에 refresh_deferred, 판정 결과 아님): 0건(후보 · 일)\n" +
		"- KR 그중 판정 불가 하나 때문에 못 산 후보(다른 조건 전부 통과 — 신호 사유 logical_unjudgeable): 2건(후보 · 일) · 1종목(건수 가름 — 판정 불가 2 · 수집 미룸 0)\n" +
		"- KR 같은 종목이 연속 막힌 거래일(그 단계 입력의 거래일 목록에서 바로 앞 거래일에도 막혀야 이음 — 신호 단계가 없는 거래일 · L1 전 기록 단계에서 끊음): " +
		"(가) 기준(가격 선판정 통과 · 판정 불가) 구간 3개 · 2종목 · 최대 1거래일(A " + d1 + "~" + d1 + ") · 평균 1.00거래일 / " +
		"(나) 기준(신호 사유 logical_unjudgeable) 구간 2개 · 1종목 · 최대 1거래일(A " + d1 + "~" + d1 + ") · 평균 1.00거래일\n" +
		"- KR 멈춘 역배열 추가 매수(leg_blocked logical_unjudgeable, 단계 소비 없음): 1건\n" +
		"- US 기록(종목 · 일): 사유 0건 · 판정 불가 0건 · 사유 없음 1건\n" +
		"- US 판정 불가로 안 산 후보(가격 선판정 통과 · 논리 손절 판정 불가, 보유 종목 제외): 0건(후보 · 일) · 0종목\n" +
		"- US 위 총계 중 판정 불가(문서를 받았거나 받을 수 없어 못 정함 — 그 단계 기록 결측에 refresh_deferred 없음, 메우기 원문 없음 포함): 0건(후보 · 일)\n" +
		"- US 위 총계 중 수집 미룸(공시 한도로 그 회차에 문서를 못 받음 — 그 단계 기록 결측에 refresh_deferred, 판정 결과 아님): 0건(후보 · 일)\n" +
		"- US 그중 판정 불가 하나 때문에 못 산 후보(다른 조건 전부 통과 — 신호 사유 logical_unjudgeable): 0건(후보 · 일) · 0종목(건수 가름 — 판정 불가 0 · 수집 미룸 0)\n" +
		"- US 같은 종목이 연속 막힌 거래일(그 단계 입력의 거래일 목록에서 바로 앞 거래일에도 막혀야 이음 — 신호 단계가 없는 거래일 · L1 전 기록 단계에서 끊음): " +
		"(가) 기준(가격 선판정 통과 · 판정 불가) 구간 0개 — 최대 · 평균 해당 없음 / (나) 기준(신호 사유 logical_unjudgeable) 구간 0개 — 최대 · 평균 해당 없음\n" +
		"- US 멈춘 역배열 추가 매수(leg_blocked logical_unjudgeable, 단계 소비 없음): 0건\n" +
		"- US 전환사채(②) · 감사의견(③): 자동 판정 없음(D10 82 5번 — US 는 분기 영업이익 ① 만 판정, 통과로 세지 않음)\n"
	if got != want {
		t.Errorf("section\n%s\nwant\n%s", got, want)
	}
}

// TestL1ReportZeroAndUnseen 는 둘 다 0 인 픽스처와 「못 봄」 을 가름: KR 은 표지 켠 단계가 있고 판정 불가 0 → 0 줄을 다 냄,
// US 는 신호 단계가 L1 전 기록뿐 → 0 이 아니라 「기록 없음(L1 전 기록만)」.
func TestL1ReportZeroAndUnseen(t *testing.T) {
	root := t.TempDir()
	d := "2027-01-04"
	writeSynth(t, root, MarketKR, d, StageFills, synthStage{})
	writeSynth(t, root, MarketKR, d, stageSignals, synthStage{in: StageInput{Day: DayInput{LaneALogicStop: true}}, sigs: []CandidateSignal{l1Sig("C", "no_entry_setup", false)}})
	writeSynth(t, root, MarketUS, d, StageFills, synthStage{})
	writeSynth(t, root, MarketUS, d, stageSignals, synthStage{})
	got := l1ReportSection(t, root, d)
	want := "\n\n" +
		"- KR 기록(종목 · 일): 사유 0건 · 판정 불가 0건 · 사유 없음 0건\n" +
		"- KR 판정 불가로 안 산 후보(가격 선판정 통과 · 논리 손절 판정 불가, 보유 종목 제외): 0건(후보 · 일) · 0종목\n" +
		"- KR 위 총계 중 판정 불가(문서를 받았거나 받을 수 없어 못 정함 — 그 단계 기록 결측에 refresh_deferred 없음, 메우기 원문 없음 포함): 0건(후보 · 일)\n" +
		"- KR 위 총계 중 수집 미룸(공시 한도로 그 회차에 문서를 못 받음 — 그 단계 기록 결측에 refresh_deferred, 판정 결과 아님): 0건(후보 · 일)\n" +
		"- KR 그중 판정 불가 하나 때문에 못 산 후보(다른 조건 전부 통과 — 신호 사유 logical_unjudgeable): 0건(후보 · 일) · 0종목(건수 가름 — 판정 불가 0 · 수집 미룸 0)\n" +
		"- KR 같은 종목이 연속 막힌 거래일(그 단계 입력의 거래일 목록에서 바로 앞 거래일에도 막혀야 이음 — 신호 단계가 없는 거래일 · L1 전 기록 단계에서 끊음): " +
		"(가) 기준(가격 선판정 통과 · 판정 불가) 구간 0개 — 최대 · 평균 해당 없음 / (나) 기준(신호 사유 logical_unjudgeable) 구간 0개 — 최대 · 평균 해당 없음\n" +
		"- KR 멈춘 역배열 추가 매수(leg_blocked logical_unjudgeable, 단계 소비 없음): 0건\n" +
		"- US " + reportNoRecord + "(L1 전 기록 신호 단계 1개뿐 — 논리 손절 검사 없음)\n"
	if got != want {
		t.Errorf("section\n%s\nwant\n%s", got, want)
	}
}

// l1World 는 krWorld 의 레인 A 후보 P 에 논리 손절 입력 ls 를 얹고 단계 표지를 켜는 공급자임(on=false 면 L1 전 기록과 같은 입력).
func l1World(t *testing.T, ls *string, on bool) (world, Supplier) {
	t.Helper()
	w := krWorld(t, dspec{"1050", "1060", "990", "1050", "1000"})
	w.candA = []CandidateA{l1Cand("P", ls)}
	return w, func(_ Ledger, day, stage string) (StageInput, error) {
		in := StageInput{Stage: stage, Day: w.sc.input(day, w.candA, w.candB)}
		in.Day.LaneALogicStop = on
		if stage == StageFills {
			f := w.fills(t, day, false)
			in.Fills = &f
		}
		return in, nil
	}
}

// TestL1VerifyRecomputes 는 verify 를 잼(브리프 시험 10):
//   - L1 로 쓴 단계(표지 켬 · P 판정 불가): 다시 계산해 같은 바이트(6단계), 신호 기록에 logical_unjudgeable 과 표지가 실림, P 매수 없음.
//   - L1 전 형식 기록(표지 · logic_stop 필드 없음 — 옛 조립기의 inputs.json 과 같은 바이트): verify 는 옛 규칙(검사 없음)으로 다시 계산해 통과(6단계) —
//     조용히 통과가 아니라 리포트가 「L1 전 기록 신호 단계 n개」 로 셈. 같은 입력에 L1 규칙을 강제로 켜면 신호 바이트가 갈림(옛 기록을 새 규칙으로 재계산하면 깨짐).
func TestL1VerifyRecomputes(t *testing.T) {
	root := t.TempDir()
	w, sup := l1World(t, nil, true)
	for i := 299; i <= 301; i++ {
		for _, st := range []string{StageFills, stageSignals} {
			if err := Run(root, MarketKR, w.sc.days[i], st, w.sc.days, sup); err != nil {
				t.Fatal(err)
			}
		}
	}
	if n, err := Verify(root); err != nil || n != 6 {
		t.Fatalf("Verify L1 state = %d, %v; want 6, nil", n, err)
	}
	d := w.sc.days[299]
	sigs, err := os.ReadFile(stagePath(root, MarketKR, d, stageSignals, "signals.json"))
	if err != nil || !bytes.Contains(sigs, []byte(`"reason":"logical_unjudgeable"`)) || !bytes.Contains(sigs, []byte(`"logic_unjudgeable":true`)) {
		t.Errorf("L1 signals.json lacks the reason or the flag: %s %v", sigs, err)
	}
	inRaw, err := os.ReadFile(stagePath(root, MarketKR, d, stageSignals, "inputs.json"))
	if err != nil || !bytes.Contains(inRaw, []byte(`"lane_a_logic_stop":true`)) {
		t.Errorf("L1 inputs.json lacks the stage flag: %v", err)
	}
	acc, err := os.ReadFile(stagePath(root, MarketKR, w.sc.days[300], StageFills, "accounts.json"))
	if err != nil || bytes.Contains(acc, []byte(`"symbol":"P","side":"buy"`)) {
		t.Errorf("P bought although undecided (%v)", err)
	}

	old := t.TempDir()
	_, supOld := l1World(t, nil, false)
	for i := 299; i <= 301; i++ {
		for _, st := range []string{StageFills, stageSignals} {
			if err := Run(old, MarketKR, w.sc.days[i], st, w.sc.days, supOld); err != nil {
				t.Fatal(err)
			}
		}
	}
	oldIn, err := os.ReadFile(stagePath(old, MarketKR, d, stageSignals, "inputs.json"))
	var oldStage StageInput
	if err != nil || bytes.Contains(oldIn, []byte("lane_a_logic_stop")) || json.Unmarshal(oldIn, &oldStage) != nil || oldStage.Day.CandidatesA[0].LogicStop != nil {
		t.Fatalf("old-format inputs.json carries L1 fields (%v)", err)
	}
	if n, err := Verify(old); err != nil || n != 6 {
		t.Fatalf("Verify old-format state = %d, %v; want 6, nil (replayed without the check)", n, err)
	}
	stored, err := os.ReadFile(stagePath(old, MarketKR, d, stageSignals, "signals.json"))
	if err != nil {
		t.Fatal(err)
	}
	forced := bytes.Replace(oldIn, []byte(`"dividends":`), []byte(`"lane_a_logic_stop":true,"dividends":`), 1)
	prevAcc, err := os.ReadFile(stagePath(old, MarketKR, d, StageFills, "accounts.json"))
	if err != nil {
		t.Fatal(err)
	}
	var prev StageAccounts
	if err := json.Unmarshal(prevAcc, &prev); err != nil {
		t.Fatal(err)
	}
	got, _, err := computeStage(prev.Ledger, MarketKR, d, stageSignals, forced)
	if err != nil || bytes.Equal(got[1], stored) || !bytes.Contains(got[1], []byte(`"reason":"logical_unjudgeable"`)) {
		t.Errorf("old inputs with the L1 rule forced on: err %v, signals equal %v — want a different recompute", err, bytes.Equal(got[1], stored))
	}
	if sec := l1ReportSection(t, old, w.sc.days[301]); !strings.Contains(sec, "- KR "+reportNoRecord+"(L1 전 기록 신호 단계 3개뿐 — 논리 손절 검사 없음)") {
		t.Errorf("old-format report section does not name the pre-L1 stages:\n%s", sec)
	}
}
