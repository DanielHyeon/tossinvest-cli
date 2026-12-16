package main

// r1e6_report_test.go 는 전환사채 발행결정 확인 셈 줄의 수리를 고정함(사람 승인 2026-12-16 「리포트에 레인 A 포함 · 서로 다른 종목 수 표시」):
//   - 레인 A 논리 손절 기록에 덮임 수가 실림(같은 적재 laneBLoad — 레인 B 와 같은 값).
//   - 리포트는 레인마다 따로 셈 · 값마다 「종목·일 합 / 서로 다른 종목 수」 · 0 이면 0 · 기록 없는 레인은 「기록 없음」.
//   - 여러 날을 다 셈(첫 날 · 마지막 날만이 아님 — Manager R10), 레인 A 와 B 값을 서로 다르게 줘 맞바꿈 · 합과 종목 수 맞바꿈이 보이게 함.
// 입력은 전부 지어낸 값 · 메모리 전송 · 합성 상태 폴더뿐(실호출 0).

import (
	"fmt"
	"testing"
)

// TestR1e6LaneACoveredRecorded 는 레인 A 조립에서 덮임 수가 기록에 실림을 고정함: 원 공시 + 정정본(상세 = 정정본) → 확인 완료 · 덮임 1.
// 정기보고서를 못 받아 일찍 돌아가는 갈래(laneALogicKR B2)에서는 laneBLoad 가 전환사채 앞에서 돌아가 덮임이 늘 0 — 그 갈래의 값은 시험으로 가를 수 없음(보고).
func TestR1e6LaneACoveredRecorded(t *testing.T) {
	d := l1tKRDocs(t, [2]string{l1tCorpS, l1tSymS})
	d.docs["list 1"] = laneBCBPage(t, laneBCBUnrelated,
		[4]string{l1tCorpS, l1tSymS, laneBCBName, "20260520000007"}, [4]string{l1tCorpS, l1tSymS, "[기재정정]" + laneBCBName, "20260521000007"})
	d.docs["cvbd "+l1tCorpS] = laneBCvbd(t, l1tCorpS, [2]string{"20260521000007", r1e5Small})
	in := l1tLogicKR(t, d)
	l1tNoReason(t, "lane A: original + correction, detail = correction", in)
	if r := l1Rec(t, in, l1tSymS); r.CBCovered != 1 {
		t.Errorf("lane A record covered %d, want 1 — the lane A logic record must carry laneBLoad's covered count", r.CBCovered)
	}
}

// r1e6Line 은 레인 하나의 셈 줄임(합 / 종목 수 셋씩).
func r1e6Line(lane, tail string, v [6]int) string {
	return fmt.Sprintf("- 전환사채 발행결정 확인(레인 %s — 종목·일 합 / 서로 다른 종목 수): KR 정정본에 덮여 확인된 행(cvbd_covered_by_amendment) %d행 / %d종목 · "+
		"확인 단위 미확인 판정 불가(cvbd_detail_incomplete) %d건 / %d종목 · 보류 행 상세 없음 판정 불가(cvbd_held_unconfirmed) %d건 / %d종목%s\n",
		lane, v[0], v[1], v[2], v[3], v[4], v[5], tail)
}

const (
	r1e6TailB = " · US — (레인 B 는 KR 전용)"
	r1e6TailA = " · US — 전환사채 자동 판정 없음(not_judged — D10 82 5번)"
)

func r1e6NoRecord(lane, tail string) string {
	return "- 전환사채 발행결정 확인(레인 " + lane + " — 종목·일 합 / 서로 다른 종목 수): KR " + reportNoRecord + tail + "\n"
}

// TestR1e6ReportCountsPerLane 은 셈 줄을 고정함.
func TestR1e6ReportCountsPerLane(t *testing.T) {
	none := ""
	days := []string{"2027-01-04", "2027-01-05", "2027-01-06"}
	inc, held := []string{"cvbd_detail_incomplete", "logic_stop_undecided"}, []string{"cvbd_held_unconfirmed", "logic_stop_undecided"}
	// 레인 B: P 가 사흘 덮임 1 · 둘째 날 Q 덮임 2, 미확인은 첫 날 R · 셋째 날 R(합 2 · 종목 1), 보류는 첫 날 · 셋째 날 S(합 2 · 종목 1 — 보류 칸도 합 ≠ 종목 수, r1e6 첫 판 생존 E4c · E5c 닫음).
	// 레인 A: 첫 날 P 덮임 3 · 둘째 날 보류 T · U 둘(합 2 · 종목 2) · 셋째 날 미확인 V — 레인 B 와 칸마다 값이 다름.
	b := [][]LaneBRecord{
		{{Symbol: "P", Missing: []string{}, LogicStop: &none, CBCovered: 1}, {Symbol: "R", Missing: inc}, {Symbol: "S", Missing: held}},
		{{Symbol: "P", Missing: []string{}, LogicStop: &none, CBCovered: 1}, {Symbol: "Q", Missing: []string{}, LogicStop: &none, CBCovered: 2}},
		{{Symbol: "P", Missing: []string{}, LogicStop: &none, CBCovered: 1}, {Symbol: "R", Missing: inc}, {Symbol: "S", Missing: held}},
	}
	a := [][]LaneALogicRecord{
		{{Symbol: "P", Missing: []string{}, LogicStop: &none, CBCovered: 3}},
		{{Symbol: "T", Missing: held}, {Symbol: "U", Missing: held}},
		{{Symbol: "V", Missing: inc}},
	}
	write := func(root string, withA, withB bool) {
		for i, d := range days {
			in := StageInput{Day: DayInput{TradingDays: days[:i+1]}}
			if withB {
				in.LaneBRecords = b[i]
			}
			if withA {
				in.Day.LaneALogicStop, in.LaneALogic = true, a[i]
			}
			writeSynth(t, root, MarketKR, d, StageFills, synthStage{})
			writeSynth(t, root, MarketKR, d, stageSignals, synthStage{in: in})
		}
	}
	last := days[len(days)-1]
	both := t.TempDir()
	write(both, true, true)
	head, _ := w3cbReport(t, both, last)
	// 레인 B: 덮임 합 1+1+2+1=5 · 종목 P Q 2 / 미확인 2 · 종목 R 1 / 보류 2 · 종목 S 1.
	w3cbWant(t, "lane B, three days", head, r1e6Line("B", r1e6TailB, [6]int{5, 2, 2, 1, 2, 1}))
	// 레인 A: 덮임 3 · 종목 1 / 미확인 1 · 종목 1 / 보류 2 · 종목 2.
	w3cbWant(t, "lane A, three days", head, r1e6Line("A 논리 손절", r1e6TailA, [6]int{3, 1, 1, 1, 2, 2}))

	onlyB := t.TempDir()
	write(onlyB, false, true)
	headB, _ := w3cbReport(t, onlyB, last)
	w3cbWant(t, "only lane B recorded", headB, r1e6Line("B", r1e6TailB, [6]int{5, 2, 2, 1, 2, 1}), r1e6NoRecord("A 논리 손절", r1e6TailA))
	onlyA := t.TempDir()
	write(onlyA, true, false)
	headA, _ := w3cbReport(t, onlyA, last)
	w3cbWant(t, "only lane A recorded", headA, r1e6NoRecord("B", r1e6TailB), r1e6Line("A 논리 손절", r1e6TailA, [6]int{3, 1, 1, 1, 2, 2}))

	// 0: 두 레인 다 기록은 있고 값이 없음 → 0 / 0.
	flat := t.TempDir()
	writeSynth(t, flat, MarketKR, days[0], StageFills, synthStage{})
	writeSynth(t, flat, MarketKR, days[0], stageSignals, synthStage{in: StageInput{Day: DayInput{LaneALogicStop: true},
		LaneBRecords: []LaneBRecord{{Symbol: "W", Missing: []string{}, LogicStop: &none}}, LaneALogic: []LaneALogicRecord{{Symbol: "W", Missing: []string{}, LogicStop: &none}}}})
	head0, _ := w3cbReport(t, flat, days[0])
	w3cbWant(t, "zero", head0, r1e6Line("B", r1e6TailB, [6]int{}), r1e6Line("A 논리 손절", r1e6TailA, [6]int{}))

	// 기록 없음: 두 레인 다.
	empty := closesState(t, days[0], 0, func(int) [3]int { return [3]int{} })
	headE, _ := w3cbReport(t, empty, days[0])
	w3cbWant(t, "no record", headE, r1e6NoRecord("B", r1e6TailB), r1e6NoRecord("A 논리 손절", r1e6TailA))
}
