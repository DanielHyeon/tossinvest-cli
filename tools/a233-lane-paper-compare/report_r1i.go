package main

import (
	"fmt"
	"strings"
)

// report_r1i.go 는 지수 봉 결손 줄임(외부 리뷰 셋째 묶음 지적 1 — 사람 회신 2026-12-17 둘째 1 · 2 「index_bar_missing 일수를 세고, 0이면 0이라고 적는다」).
// 신호 단계 국면 코드(원장 Progress.Regime.Code — 글자 그대로)로 시장마다 두 코드의 일수와 날짜를 셈. 「휴장」 은 다른 낱말 · 다른 코드라 같은 줄에 섞지 않음 —
// 휴장일은 거래일 목록에 없으므로 구멍으로 세지 않는다는 것을 줄 끝에 적음.

// indexBarDefectLine 은 머리(한계)의 한 줄을 냄: 시장별 「index_bar_missing N일(날짜) · index_bar_malformed N일(날짜)」, 0 이면 0일. 상태 없는 시장은 perMarket 이 「기록 없음」.
func (r *reporter) indexBarDefectLine(line func(string, ...any), perMarket func(func(Market) string) string) {
	line("지수 봉 결손으로 국면 판정 불가(매수 금지 — 신호 단계 일수): %s (휴장일은 거래일 목록에 없어 세지 않음 — 휴장과 다른 코드)", perMarket(func(m Market) string {
		days := map[string][]string{}
		for _, l := range r.stages(m, stageSignals) {
			if c := l.acc.Ledger.Progress[m].Regime.Code; c == ReasonIndexBarMissing || c == ReasonIndexBarMalformed {
				days[c] = append(days[c], l.ref.day)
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
		return strings.Join(parts, " · ")
	}))
}
