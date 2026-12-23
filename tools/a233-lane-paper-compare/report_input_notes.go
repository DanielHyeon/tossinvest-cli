package main

// report_input_notes.go 는 US 채점 입력 근거 기록(LaneAScore.InputNotes)의 리포트 줄임(사람 승인 2026-12-23, design D10 164).
// 개념 섞임 · 전년 기간 차이 결측과 US 논리 손절의 근거 줄(LaneALogicRecord.InputNotes)도 여기 둠(사람 결정 2026-12-23, D10 165).

import (
	"fmt"
	"slices"
	"strings"
)

// noteGroup 은 근거 한 갈래의 건수(n — 종목 · 일)와 근거 글자임(text: 유도 산식 · 개념 이름 → 종목, 또는 종목 → 일수 · 채점 항목).
type noteGroup struct {
	n    int
	text map[string][]string
}

func newNoteGroup() *noteGroup { return &noteGroup{text: map[string][]string{}} }

// add 는 근거 하나를 더함(같은 글자는 한 번). 건수는 기록마다 한 번만 세야 해서 여기서 올리지 않음.
func (g *noteGroup) add(key, val string) {
	if !slices.Contains(g.text[key], val) {
		g.text[key] = append(g.text[key], val)
	}
}

// part 는 「이름 건수(근거: 종목 · 종목 / …)」 한 토막임 — 0 이면 건수만.
func (g *noteGroup) part(name string) string {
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

// noteWideName 은 옛 허용 폭 밖 기간 토막의 이름임(채점 · 논리 손절 두 줄이 같은 글자).
func noteWideName() string {
	return fmt.Sprintf("옛 ± %d일 밖 기간(실제 일수)", edgarNarrowToleranceDays)
}

// usInputNotesLines 는 US 채점 입력 근거를 종목 · 일 건수로 냄. 레인 A US 기록이 없으면 줄 없음(usEarningsReasonLine 과 같은 규칙).
//   - 첫 줄: 부채총계 유도(산식) · 2순위 개념(매출 · 순이익) · 옛 ± 7일 밖 기간(종목별 실제 일수) · 개념 섞임 결측(채점 항목) · 전년 기간 차이 결측(올해 대 전년 일수).
//   - 둘째 줄: 공시 형식 오류의 세부 사유(문서 · 해석기 문구).
//
// 건수는 그런 기록이 하나라도 있는 채점 기록 수임(종목 · 일) — 보고서 · 항목마다 세지 않음.
func (r *reporter) usInputNotesLines(line func(string, ...any)) {
	scores, recorded := r.laneAScoresOf(MarketUS)
	if !recorded {
		return
	}
	derived, revenue, income, wide, format, mixed, length := newNoteGroup(), newNoteGroup(), newNoteGroup(), newNoteGroup(), newNoteGroup(), newNoteGroup(), newNoteGroup()
	for _, s := range scores {
		hit := map[*noteGroup]bool{}
		for _, n := range s.InputNotes {
			switch {
			case n.Detail != "":
				hit[format] = true
				format.add(s.Symbol+" "+n.Field, n.Detail)
			case n.Basis != "" && n.Field == edgarLiabilitiesField:
				hit[derived] = true
				derived.add(n.Basis, s.Symbol)
			case n.Basis != "" && n.Field == "revenue":
				hit[revenue] = true
				revenue.add(n.Basis, s.Symbol)
			case n.Basis != "":
				hit[income] = true
				income.add(n.Field+" "+n.Basis, s.Symbol)
			}
			if n.Days != 0 {
				hit[wide] = true
				wide.add(s.Symbol, fmt.Sprintf("%d", n.Days))
			}
		}
		if s.Score != nil {
			for _, it := range s.Score.Items {
				switch it.Reason {
				case ScoreReasonConceptMixed:
					hit[mixed] = true
					mixed.add(s.Symbol, fmt.Sprintf("항목%d", it.Item))
				case ScoreReasonPeriodLength:
					hit[length] = true
					days := func(name string) string { // 채점이 적은 근거(score.go scoreGrowthDays)를 옮겨 적음 — 다시 계산하지 않음
						return it.Values[name+"_q_days"] + "일 대 " + it.Values[name+"_q_prior_year_days"] + "일"
					}
					length.add(s.Symbol, "매출 "+days(valItemRevenue.name)+" · 영업이익 "+days(valItemOperating.name))
				}
			}
		}
		for g := range hit {
			g.n++
		}
	}
	line("US 채점 입력 근거(종목 · 일 건수 — 1순위가 아닌 길로 읽은 값과 개념 · 기간이 안 맞아 둔 결측, D10 164 · 165): %s", strings.Join([]string{
		derived.part("부채총계 유도"), revenue.part("매출 2순위 개념"), income.part("그 밖 2순위 개념"), wide.part(noteWideName()),
		mixed.part("개념 섞임 결측"), length.part("전년 기간 차이 결측"),
	}, " · "))
	line("US 공시 형식 오류 세부(종목 · 일 건수 — 종목 문서: 해석기 문구): %s", format.part("기록"))
}

// usLogicNotesLine 은 US 논리 손절 ① 이 읽은 영업이익의 근거를 종목 · 일 건수로 냄(사람 결정 2, D10 165). 레인 A 논리 손절을 판정한 US 단계가 없으면 줄 없음.
// 이 줄의 근거는 매도 판정의 입력임 — 채점 줄과 섞지 않음.
func (r *reporter) usLogicNotesLine(line func(string, ...any)) {
	second, wide, mixed := newNoteGroup(), newNoteGroup(), newNoteGroup()
	judged := false
	for _, l := range r.stages(MarketUS, stageSignals) {
		judged = judged || l.in.Day.LaneALogicStop
		for _, rec := range l.in.LaneALogic {
			hit := map[*noteGroup]bool{}
			for _, n := range rec.InputNotes {
				if n.Basis != "" {
					hit[second] = true
					second.add(n.Basis, rec.Symbol)
				}
				if n.Days != 0 {
					hit[wide] = true
					wide.add(rec.Symbol, fmt.Sprintf("%d", n.Days))
				}
			}
			if slices.Contains(rec.Missing, logicStopMissConceptMixed) {
				hit[mixed] = true
				mixed.add(valItemOperating.name, rec.Symbol)
			}
			for g := range hit {
				g.n++
			}
		}
	}
	if !judged {
		return
	}
	line("US 논리 손절 입력 근거(종목 · 일 건수 — ① 적자 전환이 읽은 영업이익, D10 165): %s", strings.Join([]string{
		second.part("2순위 개념"), wide.part(noteWideName()), mixed.part("개념 섞임 판정 불가"),
	}, " · "))
}
