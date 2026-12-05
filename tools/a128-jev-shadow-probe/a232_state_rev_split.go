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

// pairedByStateRev 는 짝 집계를 current 행의 state_rev 로 나눔(a232 design D1).
// 짝 열쇠에 넣지 않는 이유: initial 행은 늘 initial-fields-v1 이라 열쇠에 넣으면 짝이 안 됨. 짝이 된 뒤 current 쪽 판본으로 묶음.
// 판본이 다른 짝(재빌드 전 a128-s3 · 뒤 a128-s5)을 한 합계로 섞으면 p 의 모집단이 다른 수치가 조용히 합쳐짐.
type pairedByStateRev map[string]*pairedStats

// add 는 한 쌍을 current 판본 묶음에 더함. J2 행이면 initial-current 차이와 0.6 교차를 셈(편집 전 renderProfileComparison 과 같은 식).
func (m pairedByStateRev) add(current, initial judgmentRow) {
	s := m[current.StateRev]
	if s == nil {
		s = &pairedStats{}
		m[current.StateRev] = s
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

// single 은 판본이 하나 이하일 때 그 집계와 true 를 돌려줌(짝 0 이면 0 값) — 이때 출력은 편집 전과 바이트 같음(design D2).
// 판본이 둘 이상이면 합계를 만들지 않고 false.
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

// writePairedByStateRev 는 판본이 둘 이상일 때 판본 이름 순으로 판본마다 블록(이름 · 짝 수 · J2 줄)을 씀. 판본을 합친 줄은 없음.
// 이름은 %q — 옛 행의 빈 판본도 `""` 로 보이게 함.
func writePairedByStateRev(b *strings.Builder, m pairedByStateRev) {
	revs := make([]string, 0, len(m))
	for rev := range m {
		revs = append(revs, rev)
	}
	sort.Strings(revs)
	for _, rev := range revs {
		fmt.Fprintf(b, "\n## current state_rev %q\n\nPaired question rows: %d.\n", rev, m[rev].paired)
		writeJ2Line(b, *m[rev])
	}
}
