package main

// lanea_logic.go 는 레인 A 논리 손절(L1, tasks 3.28 — 사람 결정 D10 82 5번 · D10 114)의 계산 쪽 조각임.
// 판정 함수는 logicstop.go LogicStopDecide 하나(새 판정 코드 없음) — 여기는 그 결과를 신호 단계가 읽는 자리와 기록 타입뿐.
// 리포트가 닿는 파일이라 네트워크 · 공식 클라이언트를 import 하지 않음(offline_reach_test). 조립은 assemble_lanea_logic.go.

import "slices"

// ReasonLogicalUnjudgeable 은 레인 A 논리 손절 판정 불가로 사지 않음 · 역배열 추가 매수를 멈춤의 사유임(사람 원문 D10 114 ② 의 글자).
// 레인 B 의 input_missing · logic_stop_unknown 은 바꾸지 않음(D10 114 (가)).
const ReasonLogicalUnjudgeable = "logical_unjudgeable"

// LaneALogicRecord 는 레인 A 종목 하나의 논리 손절 판정 기록임(L1 — 만드는 코드는 assemble_lanea_logic.go). 대상 = 계좌 A 보유 종목(가격 · 후보군과 무관) ∪ 가격 통과 후보.
// LogicStop 은 CandidateA.LogicStop 과 같은 값(nil = 판정 불가). LogicStopFiling · Ratio · CB · Audit 는 LaneBRecord 와 같은 뜻(KR 만 — US 는 늘 빈 값).
// NotJudged 는 그 시장에서 자동 판정하지 않는 사유 코드임(US = 전환사채 · 감사의견 — D10 82 5번 「US는 분기 영업이익만 자동 판정」, 통과로 적지 않음).
// Missing 은 결측 · 판정 불가 까닭(정렬 · 중복 없음, 빈 목록 = 결측 없음).
type LaneALogicRecord struct {
	Symbol          string          `json:"symbol"`
	Held            bool            `json:"held,omitempty"`   // 계좌 A 열린 포지션 — 가격 선판정과 무관하게 받음(D10 113 (a))
	Latest          string          `json:"latest,omitempty"` // 단계 날짜까지 접수된 최신 정기보고서(「연도 종류」)
	LogicStop       *string         `json:"logic_stop"`
	LogicStopFiling string          `json:"logic_stop_filing,omitempty"`
	LogicStopRatio  string          `json:"logic_stop_ratio,omitempty"`
	CB              []LogicStopCB   `json:"convertible_bonds,omitempty"`
	Audit           *LogicStopAudit `json:"audit,omitempty"`
	NotJudged       []string        `json:"not_judged,omitempty"`
	Missing         []string        `json:"missing"`
	// CBCovered 는 LaneBRecord.CBCovered 와 같은 뜻(r1e6 — 같은 적재 laneBLoad 의 덮임 수, 관측만 · 판정에 안 씀). 0 이면 안 찍힘 — 옛 기록 바이트 불변.
	CBCovered int `json:"cvbd_covered_by_amendment,omitempty"`
	// InputNotes 는 ① 적자 전환이 실제로 읽은 영업이익의 근거임(US 만 — 2순위 개념 이름 · 옛 ± 7일 밖 실제 일수, 채점 기록과 같은 모양. 사람 결정 2, D10 165).
	// 적을 것이 없으면 안 찍힘 — 옛 기록 바이트 불변.
	InputNotes []LaneAInputNote `json:"input_notes,omitempty"`
}

// laneAHeld 는 직전 원장의 시장 m 계좌 A 열린 포지션 종목임(정렬 · 중복 없음 — 대기 주문 · 레인 B 계좌 제외, laneBHeld 와 짝).
// 공급자가 이 종목들을 후보군 밖이어도 CandidatesA 에 넣고 조립기가 가격 선판정과 무관하게 논리 손절 문서를 받음(D10 113 (a)).
func laneAHeld(prev Ledger, m Market) []string {
	var out []string
	for _, a := range prev.Accounts {
		if a.ID != AccountA {
			continue
		}
		for _, p := range a.Positions {
			if p.Market == m {
				out = append(out, p.Symbol)
			}
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// laneALogic 은 계좌 A 보유 종목 하나의 논리 손절 입력임: (사유 코드, 판정 불가). 둘 다 비면 사유 없음 또는 검사 없는 단계.
// 표지가 꺼진 단계(L1 전 기록)는 ("", false) — 옛 기록 재계산이 L1 전 판정 그대로. 표지가 켜졌는데 그 종목 줄이 없거나 nil 이면 판정 불가:
// 매도를 만들지 않는 쪽(사람이 가장 싫어하는 방향은 「안 팔아야 할 것을 파는 것」)이고, 역배열 추가 매수만 멈춤.
func (c *dayCtx) laneALogic(sym string) (string, bool) {
	if !c.in.LaneALogicStop {
		return "", false
	}
	for _, cand := range c.in.CandidatesA {
		if cand.Symbol != sym {
			continue
		}
		if cand.LogicStop == nil {
			return "", true
		}
		return *cand.LogicStop, false
	}
	return "", true
}
