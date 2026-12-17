package main

import (
	"fmt"
	"strings"
)

// report_r1i.go 는 지수 봉 결손 줄임(외부 리뷰 셋째 묶음 지적 1 — 사람 회신 2026-12-17 둘째 1 · 2 「index_bar_missing 일수를 세고, 0이면 0이라고 적는다」).
// 신호 단계 국면 코드(원장 Progress.Regime.Code — 글자 그대로)로 시장마다 두 코드의 일수와 날짜를 셈. 「휴장」 은 다른 낱말 · 다른 코드라 같은 줄에 섞지 않음 —
// 휴장일은 거래일 목록에 없으므로 구멍으로 세지 않는다는 것을 줄 끝에 적음.

// indexBarDefectLine 은 머리(한계)의 한 줄을 냄: 시장별 「index_bar_missing N일(날짜) · index_bar_malformed N일(날짜)」, 0 이면 0일. 상태 없는 시장은 perMarket 이 「기록 없음」.
// 두 쪽에 다 센 날(겹친 날)이 있으면 그 시장 끝에 「(겹친 날 N일은 두 쪽에 다 셈)」 — 0 이면 안 붙임(r1i 셋째 지시 6번).
func (r *reporter) indexBarDefectLine(line func(string, ...any), perMarket func(func(Market) string) string) {
	line("지수 봉 결손으로 국면 판정 불가(매수 금지 — 신호 단계 일수): %s (휴장일은 거래일 목록에 없어 세지 않음 — 휴장과 다른 코드)", perMarket(func(m Market) string {
		days := map[string][]string{}
		overlap := 0
		for _, l := range r.stages(m, stageSignals) {
			// 코드 또는 그 코드의 날짜 칸으로 셈 — 구멍 · 결함 봉이 같은 날 함께 나면 코드는 malformed 하나지만 날짜 칸은 둘 다라
			// 두 쪽에 다 셈(겹친 날). 가드가 쓰는 상태에서는 코드가 있으면 그 날짜 칸도 있으므로(RegimeAt) 겹치지 않은 날은 셈이 그대로임.
			g := l.acc.Ledger.Progress[m].Regime
			miss := g.Code == ReasonIndexBarMissing || g.IndexBarMissing != ""
			bad := g.Code == ReasonIndexBarMalformed || g.IndexBarMalformed != ""
			if miss {
				days[ReasonIndexBarMissing] = append(days[ReasonIndexBarMissing], l.ref.day)
			}
			if bad {
				days[ReasonIndexBarMalformed] = append(days[ReasonIndexBarMalformed], l.ref.day)
			}
			if miss && bad {
				overlap++
			}
		}
		var parts []string
		for _, c := range []string{ReasonIndexBarMissing, ReasonIndexBarMalformed} {
			s := fmt.Sprintf("%s %d일", c, len(days[c]))
			if len(days[c]) > 0 {
				s += "(" + strings.Join(days[c], ", ") + ")"
			}
			parts = append(parts, s)
		}
		out := strings.Join(parts, " · ")
		if overlap > 0 {
			out += fmt.Sprintf(" (겹친 날 %d일은 두 쪽에 다 셈)", overlap)
		}
		return out
	}))
}
