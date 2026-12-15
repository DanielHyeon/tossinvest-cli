package main

// report_cvbd.go 는 전환사채 발행결정 확인 셈 줄임(r1e5 — 사람 회신 2026-12-15 「장치 둘」 리포트 카운터, D10 128 (마) · 129).
// 덮임이 많다는 것은 데이터로 확인 못 한 것을 규칙으로 메우고 있다는 뜻이라 확인 단위 규칙의 결과를 따로 셈(판정에는 안 씀).
// 리포트 경로라 네트워크 · 공식 클라이언트를 import 하지 않음(offline_reach_test). 사유 글자는 상태 계층(state.go) 상수.

import "slices"

// cvbdCountLine 은 KR 신호 단계 레인 B 기록(종목 · 일)에서 셋을 따로 셈 — 0 이어도 찍음(줄을 빼지 않음):
// 정정본에 덮여 확인된 행 수 합(CBCovered) · 확인 단위 미확인 기록 수(cvbd_detail_incomplete) · 보류 행 미확인 기록 수(cvbd_held_unconfirmed).
// 기록이 없으면 0 이 아니라 「기록 없음」(감사의견 줄과 같은 꼴).
func (r *reporter) cvbdCountLine(line func(string, ...any)) {
	const pre = "전환사채 발행결정 확인(레인 B — 종목·일 기록): "
	if !r.laneBRecorded() {
		line("%sKR %s%s", pre, reportNoRecord, laneBOnlyUS)
		return
	}
	covered, incomplete, held := 0, 0, 0
	for _, l := range r.stages(MarketKR, stageSignals) {
		for _, rec := range l.in.LaneBRecords {
			covered += rec.CBCovered
			if slices.Contains(rec.Missing, cvbdDetailIncomplete) {
				incomplete++
			}
			if slices.Contains(rec.Missing, cvbdHeldUnconfirmed) {
				held++
			}
		}
	}
	line("%sKR 정정본에 덮여 확인된 행(%s) %d행 · 확인 단위 미확인 판정 불가(%s) %d건 · 보류 행 상세 없음 판정 불가(%s) %d건%s",
		pre, "cvbd_covered_by_amendment", covered, cvbdDetailIncomplete, incomplete, cvbdHeldUnconfirmed, held, laneBOnlyUS)
}
