package main

// report_cvbd.go 는 전환사채 발행결정 확인 셈 줄임(r1e5 — 사람 회신 2026-12-15 「장치 둘」 리포트 카운터, D10 128 (마) · 129).
// 덮임이 많다는 것은 데이터로 확인 못 한 것을 규칙으로 메우고 있다는 뜻이라 확인 단위 규칙의 결과를 따로 셈(판정에는 안 씀).
// r1e6(사람 승인 2026-12-16): 레인 A 논리 손절도 같은 적재(laneBLoad)를 쓰므로 레인마다 따로 셈(한 종목이 두 레인에 다 있을 수 있어 합치지 않음),
// 값마다 「종목·일 합」 과 「서로 다른 종목 수」 — 합만 찍으면 덮임 하나가 열흘이면 10 으로 보여 「두 자릿수면 단위 규칙을 다시 연다」 기준이 종목 하나로도 걸림.
// 리포트 경로라 네트워크 · 공식 클라이언트를 import 하지 않음(offline_reach_test). 사유 글자는 상태 계층(state.go) 상수.

import (
	"fmt"
	"slices"
)

// cvbdTally 는 한 레인의 셋(정정본 덮임 · 확인 단위 미확인 · 보류 행 미확인)을 종목·일 합(sum)과 서로 다른 종목(syms)으로 셈.
type cvbdTally struct {
	sum  [3]int
	syms [3]map[string]bool
}

// add 는 기록 하나(종목 · 일)를 더함 — 값이 0 인 칸은 종목 수에도 안 셈.
func (c *cvbdTally) add(sym string, covered int, missing []string) {
	for i, n := range [3]int{covered, cvbdHas(missing, cvbdDetailIncomplete), cvbdHas(missing, cvbdHeldUnconfirmed)} {
		if n == 0 {
			continue
		}
		c.sum[i] += n
		if c.syms[i] == nil {
			c.syms[i] = map[string]bool{}
		}
		c.syms[i][sym] = true
	}
}

// text 는 세 값을 「합 / 종목 수」 로 — 0 이어도 찍음(줄을 빼지 않음).
func (c *cvbdTally) text() string {
	return fmt.Sprintf("정정본에 덮여 확인된 행(cvbd_covered_by_amendment) %d행 / %d종목 · 확인 단위 미확인 판정 불가(%s) %d건 / %d종목 · 보류 행 상세 없음 판정 불가(%s) %d건 / %d종목",
		c.sum[0], len(c.syms[0]), cvbdDetailIncomplete, c.sum[1], len(c.syms[1]), cvbdHeldUnconfirmed, c.sum[2], len(c.syms[2]))
}

func cvbdHas(missing []string, why string) int {
	if slices.Contains(missing, why) {
		return 1
	}
	return 0
}

// cvbdLaneAUS 는 레인 A US 꼬리임 — US 는 전환사채를 자동 판정하지 않음(NotJudged, D10 82 5번 — report_l1.go 와 같은 뜻).
const cvbdLaneAUS = " · US — 전환사채 자동 판정 없음(not_judged — D10 82 5번)"

// cvbdCountLine 은 KR 신호 단계에서 레인 B 기록(LaneBRecords)과 레인 A 논리 손절 기록(LaneALogic — 표지 lane_a_logic_stop 이 켜진 단계만,
// report_l1.go 와 같은 판별)을 레인마다 따로 셈. 기록이 없는 레인은 0 이 아니라 「기록 없음」(감사의견 줄과 같은 꼴).
func (r *reporter) cvbdCountLine(line func(string, ...any)) {
	const pre = "전환사채 발행결정 확인(레인 %s — 종목·일 합 / 서로 다른 종목 수): KR "
	var a, b cvbdTally
	aOn := false
	for _, l := range r.stages(MarketKR, stageSignals) {
		for _, rec := range l.in.LaneBRecords {
			b.add(rec.Symbol, rec.CBCovered, rec.Missing)
		}
		if l.in.Day.LaneALogicStop {
			aOn = true
			for _, rec := range l.in.LaneALogic {
				a.add(rec.Symbol, rec.CBCovered, rec.Missing)
			}
		}
	}
	bText, aText := reportNoRecord, reportNoRecord
	if r.laneBRecorded() {
		bText = b.text()
	}
	if aOn {
		aText = a.text()
	}
	line(pre+"%s%s", "B", bText, laneBOnlyUS)
	line(pre+"%s%s", "A 논리 손절", aText, cvbdLaneAUS)
}
