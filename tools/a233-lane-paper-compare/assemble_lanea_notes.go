package main

// assemble_lanea_notes.go 는 US 채점 입력의 근거 기록(LaneAScore.InputNotes)을 만듦(사람 승인 2026-12-23, design D10 164).
// 판정은 바꾸지 않음 — 2순위 개념 · 부채총계 유도 · 넓힌 기간 허용 폭이 실제로 쓰인 자리와 공시 형식 오류의 세부 사유를 기록에 남겨
// 리포트(report_input_notes.go)와 측정이 셀 수 있게 함.

import (
	"errors"
	"fmt"
	"slices"
)

// laneANotedFields 는 근거를 기록하는 항목임 — 채점(항목 2 · 3 · 4)이 읽는 재무 항목. 자본 쪽 개념 선택은 D10 53 의 옛 규칙이라 적지 않음.
var laneANotedFields = []string{"revenue", "operating_income", "net_income_owners", edgarLiabilitiesField}

// laneAScoreYearsBack 은 채점이 최신 회계연도에서 거슬러 읽는 해의 수임(전년 같은 분기 · TTM — score.go ScoreEvaluate). 그보다 옛 보고서는 기록하지 않음.
const laneAScoreYearsBack = 1

// laneAInputNotes 는 채점이 읽는 보고서들(최신 회계연도와 그 전 해)에서 근거 기록을 뽑음. 순서는 보고서 순(회계연도 · 종류) → 항목 순.
// 항목마다 1순위 개념이 아닌 근거(2순위 이름 · 유도 산식)와 옛 허용 폭 밖 기간 일수를 한 기록에 같이 적음. 둘 다 없으면 기록 없음.
// 부채총계는 마지막 보고서(laneAScoreUS 의 last) 것만 적음 — 항목 4 가 그 보고서의 부채만 읽어, 앞 보고서의 유도는 채점에 쓰이지 않음.
func laneAInputNotes(reports []DiscReport, lastFY int) []LaneAInputNote {
	primary := map[string]string{}
	for _, c := range edgarConcepts {
		primary[c.field] = c.concepts[0]
	}
	var out []LaneAInputNote
	for i, r := range reports {
		if r.Report.FiscalYear < lastFY-laneAScoreYearsBack {
			continue
		}
		period := fmt.Sprintf("%d %s", r.Report.FiscalYear, r.Report.Kind)
		for _, f := range laneANotedFields {
			if f == edgarLiabilitiesField && i != len(reports)-1 {
				continue
			}
			n := LaneAInputNote{Period: period, Field: f, Days: r.WideDays[f]}
			if b := r.Basis[f]; b != "" && b != primary[f] {
				n.Basis = b
			}
			if n.Basis != "" || n.Days != 0 {
				out = append(out, n)
			}
		}
	}
	return out
}

// laneABases 는 해석한 보고서들의 근거를 판정 함수가 읽는 모양(접수번호 → 항목 → 개념 · 일수)으로 묶음(D10 165 (가)).
func laneABases(reports []DiscReport) ValBases {
	out := ValBases{}
	for _, r := range reports {
		m := map[string]ValBasis{}
		for f, c := range r.Basis {
			m[f] = ValBasis{Concept: c, Days: r.FlowDays[f]}
		}
		out[r.Report.FilingID] = m
	}
	return out
}

// laneALogicNotes 는 US 논리 손절 ① 의 근거 기록임(사람 결정 2 — 2순위 개념 이름 · 옛 ± 7일 밖 실제 일수). read 는 ① 이 실제로 읽은 값들
// (LogicStopResult.OperatingFacts)이고, 그 보고서의 영업이익만 적음 — 판정에 안 쓴 보고서 · 항목이 근거처럼 보이지 않게 함.
func laneALogicNotes(reports []DiscReport, read []ValFact, lastFY int) []LaneAInputNote {
	var used []DiscReport
	for _, r := range reports {
		if slices.ContainsFunc(read, func(f ValFact) bool { return f.FilingID == r.Report.FilingID }) {
			used = append(used, r)
		}
	}
	var out []LaneAInputNote
	for _, n := range laneAInputNotes(used, lastFY) { // ① 이 읽는 해(최신 회계연도와 그 전 해)는 채점과 같음
		if n.Field == valItemOperating.name {
			out = append(out, n)
		}
	}
	return out
}

// laneANoteFormat 은 공시 형식 오류(schema · unmeasured_shape)의 세부 사유를 기록에 더함. 그 밖 실패(HTTP 상태 · 본문 상한 · 메우기 원문 없음)는 적지 않음 —
// 세부 문구가 본문 값을 담지 않는다고 고정된 것은 해석기 오류뿐임(disclosure_http.go discSchema).
// LaneAScore 의 메서드로 두지 않음 — 그 타입은 리포트 · verify 가 읽는 상태 계층이라, 메서드가 네트워크 파일의 선언(discError)에 닿으면
// 오프라인 도달 시험(offline_reach_test.go)이 깨짐.
func laneANoteFormat(r *LaneAScore, doc string, err error) {
	var de *discError
	if errors.As(err, &de) && (de.Reason == discReasonSchema || de.Reason == discReasonUnmeasured) && de.Detail != "" {
		r.InputNotes = append(r.InputNotes, LaneAInputNote{Field: doc, Detail: de.Detail})
	}
}
