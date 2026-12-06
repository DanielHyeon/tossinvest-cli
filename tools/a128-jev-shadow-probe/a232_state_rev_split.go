package main

import (
	"fmt"
	"sort"
	"strings"
)

// pairedStats 는 정확히 한 쌍(current ↔ initial)인 묶음의 집계 — 짝 수 · J2 차이 합 · 0.6 문턱 교차 수.
type pairedStats struct {
	paired, crossings, nJ2 int
	delta                  float64
}

// revPair 는 한 쌍의 (current 행 state_rev, initial 행 state_rev) — 짝 집계의 묶음 열쇠.
type revPair struct{ current, initial string }

// pairedByStateRev 는 짝 집계를 (current 판본, initial 판본) 짝으로 나눔(a232 design D1).
// 짝 열쇠에 넣지 않는 이유: current 와 initial 의 판본 값이 서로 달라(a128-s3 ↔ initial-fields-v1) 열쇠에 넣으면 짝이 안 됨.
// 짝이 된 뒤 두 쪽 판본으로 묶음 — 어느 쪽 입력 모양이 바뀌어도(재빌드 뒤 a128-s5, initial-fields-v2) 모집단이 다른 수치를 한 합계로 섞지 않음.
type pairedByStateRev map[revPair]*pairedStats

// add 는 한 쌍을 판본 짝 묶음에 더함. J2 행이면 initial-current 차이와 0.6 교차를 셈(편집 전 renderProfileComparison 과 같은 식).
func (m pairedByStateRev) add(current, initial judgmentRow) {
	key := revPair{current.StateRev, initial.StateRev}
	s := m[key]
	if s == nil {
		s = &pairedStats{}
		m[key] = s
	}
	s.paired++
	if current.QuestionID == screenRedFlagQuestion {
		a, b := current.P, initial.P
		s.delta += b - a
		s.nJ2++
		if (a >= 0.6) != (b >= 0.6) {
			s.crossings++
		}
	}
}

// single 은 판본 짝이 하나 이하일 때 그 집계와 true 를 돌려줌(짝 0 이면 0 값) — 이때 출력은 편집 전과 바이트 같음(design D2).
// 판본 짝이 둘 이상이면 합계를 만들지 않고 false.
func (m pairedByStateRev) single() (pairedStats, bool) {
	if len(m) > 1 {
		return pairedStats{}, false
	}
	for _, s := range m {
		return *s, true
	}
	return pairedStats{}, true
}

// writeJ2Line 은 J2 차이 줄을 씀 — 편집 전 renderProfileComparison 끝의 두 갈래 문구 그대로.
func writeJ2Line(b *strings.Builder, s pairedStats) {
	if s.nJ2 > 0 {
		fmt.Fprintf(b, "J2 mean initial-current: %.6f; threshold 0.6 crossings: %d / %d.\n", s.delta/float64(s.nJ2), s.crossings, s.nJ2)
	} else {
		fmt.Fprintln(b, "J2 difference: unavailable (no paired J2 rows).")
	}
}

// writePairedByStateRev 는 판본 짝이 둘 이상일 때 (current, initial) 이름 순으로 짝마다 블록(이름 · 짝 수 · J2 줄)을 씀.
// 판본을 합친 줄은 없음. 이름은 %q — 옛 행의 빈 판본도 `""` 로 보이게 함.
func writePairedByStateRev(b *strings.Builder, m pairedByStateRev) {
	revs := make([]revPair, 0, len(m))
	for rev := range m {
		revs = append(revs, rev)
	}
	sort.Slice(revs, func(i, j int) bool {
		if revs[i].current != revs[j].current {
			return revs[i].current < revs[j].current
		}
		return revs[i].initial < revs[j].initial
	})
	for _, rev := range revs {
		fmt.Fprintf(b, "\n## current state_rev %q, initial state_rev %q\n\nPaired question rows: %d.\n", rev.current, rev.initial, m[rev].paired)
		writeJ2Line(b, *m[rev])
	}
}
