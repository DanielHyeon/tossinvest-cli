package main

// assemble_lanea_notes.go 는 US 채점과 논리 손절의 입력 근거 기록(LaneAScore.InputNotes · LaneALogicRecord.InputNotes)을 만듦(사람 승인 2026-12-23, design D10 164 · 165).
// 근거 기록은 판정을 바꾸지 않음. 다만 laneABases 는 기록이 아니라 판정 입력(개념 섞임 · 전년 기간 차이를 가르는 근거 묶음)을 만듦 — 고치면 판정이 바뀜.
// 기록하는 까닭: 2순위 개념 · 부채총계 유도 · 넓힌 기간 허용 폭이 실제로 쓰인 자리와 공시 형식 오류의 세부 사유를 기록에 남겨
// 리포트(report_input_notes.go)와 측정이 셀 수 있게 함.

import (
	"errors"
	"fmt"
	"slices"
)

// laneANotedFields 는 근거를 기록하는 항목임 — 채점(항목 2 · 3 · 4)이 읽는 재무 항목. 논리 손절 ① 의 근거도 이 목록으로 거름(① 이 읽는 영업이익이 여기 듦). 자본 쪽 개념 선택은 D10 53 의 옛 규칙이라 적지 않음.
var laneANotedFields = []string{"revenue", "operating_income", "net_income_owners", edgarLiabilitiesField}

// laneAInputNotes 는 판정이 실제로 읽은 값(read — 채점은 ScoreResult.Read, US 논리 손절 ① 은 LogicStopResult.OperatingFacts)의 근거 기록임.
// (접수번호, 항목) 쌍이 read 에 있는 자리만 적음 — 읽지 않은 보고서 · 항목이 근거처럼 보이지 않게 함(D10 166). 읽기 규칙(전년 동기 · TTM)은 여기 다시 쓰지 않음.
// 순서는 보고서 순(회계연도 · 종류) → 항목 순.
// 항목마다 1순위 개념이 아닌 근거(2순위 이름 · 유도 산식)와 옛 허용 폭 밖 기간 일수를 한 기록에 같이 적음. 둘 다 없으면 기록 없음.
func laneAInputNotes(reports []DiscReport, read []ValFact) []LaneAInputNote {
	primary := map[string]string{}
	for _, c := range edgarConcepts {
		primary[c.field] = c.concepts[0]
	}
	var out []LaneAInputNote
	for _, r := range reports {
		period := fmt.Sprintf("%d %s", r.Report.FiscalYear, r.Report.Kind)
		for _, f := range laneANotedFields {
			if !slices.ContainsFunc(read, func(v ValFact) bool { return v.FilingID == r.Report.FilingID && v.Name == f }) {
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
