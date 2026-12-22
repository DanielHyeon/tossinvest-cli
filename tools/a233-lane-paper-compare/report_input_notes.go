package main

// report_input_notes.go 는 US 채점 입력 근거 기록(LaneAScore.InputNotes)의 리포트 줄임(사람 승인 2026-12-23, design D10 164).

import (
	"fmt"
	"slices"
	"strings"
)

// usInputNotesLines 는 US 채점 입력 근거를 종목 · 일 건수로 냄. 레인 A US 기록이 없으면 줄 없음(usEarningsReasonLine 과 같은 규칙).
//   - 첫 줄: 부채총계 유도(산식) · 2순위 개념(매출 · 순이익) · 옛 ± 7일 밖 기간(종목별 실제 일수).
//   - 둘째 줄: 공시 형식 오류의 세부 사유(문서 · 해석기 문구).
//
// 건수는 그런 기록이 하나라도 있는 채점 기록 수임(종목 · 일) — 보고서 · 항목마다 세지 않음.
func (r *reporter) usInputNotesLines(line func(string, ...any)) {
	scores, recorded := r.laneAScoresOf(MarketUS)
	if !recorded {
		return
	}
	type group struct {
		n    int
		syms []string
		text map[string][]string // 근거 글자 → 종목(유도 산식 · 개념 이름), 또는 종목 → 일수
	}
	derived, revenue, income, wide, format := &group{text: map[string][]string{}}, &group{text: map[string][]string{}}, &group{text: map[string][]string{}}, &group{text: map[string][]string{}}, &group{text: map[string][]string{}}
	add := func(g *group, key, val string) {
		if !slices.Contains(g.text[key], val) {
			g.text[key] = append(g.text[key], val)
		}
	}
	for _, s := range scores {
		hit := map[*group]bool{}
		for _, n := range s.InputNotes {
			switch {
			case n.Detail != "":
				hit[format] = true
				add(format, s.Symbol+" "+n.Field, n.Detail)
			case n.Basis != "" && n.Field == edgarLiabilitiesField:
				hit[derived] = true
				add(derived, n.Basis, s.Symbol)
			case n.Basis != "" && n.Field == "revenue":
				hit[revenue] = true
				add(revenue, n.Basis, s.Symbol)
			case n.Basis != "":
				hit[income] = true
				add(income, n.Field+" "+n.Basis, s.Symbol)
			}
			if n.Days != 0 {
				hit[wide] = true
				add(wide, s.Symbol, fmt.Sprintf("%d", n.Days))
			}
		}
		for g := range hit {
			g.n++
		}
	}
	// part 는 「이름 건수(근거: 종목 · 종목 / …)」 한 토막임 — 0 이면 건수만.
	part := func(name string, g *group) string {
		if g.n == 0 {
			return name + " 0"
		}
		var bits []string
		for _, k := range sortedKeys(g.text) {
			v := slices.Clone(g.text[k])
			slices.Sort(v)
			bits = append(bits, k+": "+strings.Join(v, " · "))
		}
		return fmt.Sprintf("%s %d(%s)", name, g.n, strings.Join(bits, " / "))
	}
	line("US 채점 입력 근거(종목 · 일 건수 — 1순위가 아닌 길로 읽은 값, D10 164): %s", strings.Join([]string{
		part("부채총계 유도", derived), part("매출 2순위 개념", revenue), part("그 밖 2순위 개념", income),
		part(fmt.Sprintf("옛 ± %d일 밖 기간(실제 일수)", edgarNarrowToleranceDays), wide),
	}, " · "))
	line("US 공시 형식 오류 세부(종목 · 일 건수 — 종목 문서: 해석기 문구): %s", part("기록", format))
}
