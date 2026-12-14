package main

// r1m_report_warn_test.go 는 R1m ③(사람 결정 D10 117 — 「기록 없음」 경고 한 줄)의 시험임. 기대 문구는 손으로 적음 — 종목 기호 · 날짜는 지어낸 값.
// 「기록 없음」 = 신호 표지(lane_a_logic_stop)는 켜졌는데 그 단계 논리 손절 기록에 그 후보 줄이 없는 수. run 은 표지를 켠 단계에 가격 선판정을
// 통과한 후보 · 보유 종목마다 기록을 쓰므로(assembleLaneALogic — 판정 자리 = 보유 ∪ 후보군 안 가격 통과, 신호 표지 = 같은 laneACheck 가격 통과) 정상 실행에서는 0 임.

import (
	"strings"
	"testing"
)

// r1mWarnLine 은 경고 줄임(KR) — report_l1.go 의 글과 같아야 함(손으로 적음).
const r1mWarnLine = "- KR 경고: 위 「기록 없음」 은 정상 실행(run)이 쓴 단계에서는 생기지 않는 수임 — 그 신호 단계 inputs.json 의 논리 손절 기록을 확인할 것\n"

// TestR1mReportNoRecordWarning 은 「기록 없음」 이 0 이 아니면 그 줄 바로 아래 경고 한 줄, 0 이면 경고 없음을 고정함.
// KR 달력 01-04: P 후보 — 표지 켜짐 · 신호 판정 불가 · 기록 줄 없음 → 기록 없음 1. US 01-04: Q 후보 — 기록 있음(판정 불가) → 기록 없음 0.
func TestR1mReportNoRecordWarning(t *testing.T) {
	root := t.TempDir()
	cal := []string{"2027-01-04"}
	writeSynth(t, root, MarketKR, cal[0], StageFills, synthStage{})
	writeSynth(t, root, MarketKR, cal[0], stageSignals, l1rStage(cal, cal[0], true, nil, []CandidateSignal{l1Sig("P", ReasonLogicalUnjudgeable, true)}))
	writeSynth(t, root, MarketUS, cal[0], StageFills, synthStage{})
	writeSynth(t, root, MarketUS, cal[0], stageSignals, l1rStage(cal, cal[0], true, []LaneALogicRecord{l1rRec("Q", "logic_stop_undecided")},
		[]CandidateSignal{l1Sig("Q", ReasonLogicalUnjudgeable, true)}))
	sec := l1ReportSection(t, root, cal[0])
	w3cbWant(t, "section", sec,
		"- KR 위 총계 중 기록 없음(신호 표지는 있으나 그 단계 논리 손절 기록에 그 종목 줄 없음): 1건(후보 · 일)\n"+
			r1mWarnLine+
			"- KR 그중 판정 불가 하나 때문에 못 산 후보(다른 조건 전부 통과 — 신호 사유 logical_unjudgeable): 1건(후보 · 일) · 1종목(건수 가름 — 판정 불가 0 · 수집 미룸 0 · 기록 없음 1)\n")
	if n := strings.Count(sec, "경고: 위 「기록 없음」"); n != 1 {
		t.Errorf("경고 줄 %d 개, want 1(KR 만 — US 는 기록 없음 0)\n%s", n, sec)
	}
	if strings.Contains(sec, "- US 경고:") || strings.Contains(sec, "- US 위 총계 중 기록 없음") {
		t.Errorf("US 는 기록 없음 0 — 그 줄 · 경고가 없어야 함\n%s", sec)
	}
}
