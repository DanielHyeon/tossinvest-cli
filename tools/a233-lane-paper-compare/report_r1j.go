package main

// report_r1j.go 는 창 확인 · 지수 봉 구멍 등급의 리포트 줄임(r1j — design D10 137 (자) · D10 138 (나), 사람 회신 2026-12-17 14:52 「구멍이 있는데 매수는
// 계속되는 경우, 왜 계속되는지가 리포트만 보고 읽혀야 한다」 · 16:05 「답하지 않으면 … 그 사실을 리포트 첫 줄에 적는다」).
// 리포트만 읽고 「구멍이 있는데 왜 사는지 · 왜 덜 사는지 · 왜 안 사는지」 가 읽히게: 구멍 줄(k · 날짜 · 최근 20봉 구간 안 수 · 등급 · 이유) ·
// 판정 불가 일수 줄(새 사유 셋) · 보유 초과 · 매도 안 함 줄 · 창 끝 물음이 「답하지 않음」 인 시장의 첫 줄.

import (
	"fmt"
	"math/big"
	"strings"
)

// windowEndFirstLines 는 리포트 맨 첫 줄들임: 시장의 마지막 단계(기준일까지)가 창 끝 물음에 「답하지 않음」 이면 그 시장 한 줄 — 그 밖이면 없음(첫 줄 그대로).
func (r *reporter) windowEndFirstLines() string {
	var out strings.Builder
	for _, m := range []Market{MarketKR, MarketUS} {
		if ls := r.st[m]; len(ls) > 0 && ls[len(ls)-1].in.Day.CalendarWindowEnd == windowEndNoAnswer {
			fmt.Fprintf(&out, "%s 공식 달력이 창 끝 날짜에 답하지 않음 — 창 확인 미완료 · 새 매수 0\n", m)
		}
	}
	return out.String()
}

// indexWindowLine 은 새 판정 불가 사유 셋의 신호 단계 일수 줄임(지수 봉 결손 줄 바로 뒤 — 0 이면 0일, 상태 없는 시장은 「기록 없음」).
func (r *reporter) indexWindowLine(line func(string, ...any), perMarket func(func(Market) string) string) {
	codes := []string{ReasonIndexWindowUnverified, ReasonIndexGapsOverLimit, ReasonIndexRecentGapsOverLimit}
	line("창 확인 · 지수 봉 구멍 수로 국면 판정 불가(매수 금지 — 신호 단계 일수): %s", perMarket(func(m Market) string {
		days := map[string][]string{}
		for _, l := range r.stages(m, stageSignals) {
			c := l.acc.Ledger.Progress[m].Regime.Code
			days[c] = append(days[c], l.ref.day)
		}
		var parts []string
		for _, c := range codes {
			s := fmt.Sprintf("%s %d일", c, len(days[c]))
			if len(days[c]) > 0 {
				s += "(" + strings.Join(days[c], ", ") + ")"
			}
			parts = append(parts, s)
		}
		return strings.Join(parts, " · ")
	}))
}

// gapGrade 는 k 의 등급 이름과 이유 문장임(사람 회신 2026-12-17 16:05 등급 표 — 문장은 design D10 137 (자) 글자 그대로). cap 은 하향 전 상한임 —
// 국면 이름이 아니라 그 시장에서 매수하는 계좌의 상한(accountCap)을 받음: US 계좌 A 는 중립 · 200일선 아래면 이미 0.50 이라 「0.70 → 0.50」 이 아님(외부 리뷰 d2-3).
func gapGrade(k int, cap *big.Rat) (string, string) {
	switch {
	case k > indexGapDowngradeMax:
		return "새 매수 0", "새 매수 0"
	case gapDowngrade(k):
		return "매수 상한 한 칸 아래", fmt.Sprintf("매수 상한 한 칸 아래(%s → %s) — 정정 매도 없음", cap.FloatString(2), gapCapDown(cap).FloatString(2))
	}
	return "정상 계산", fmt.Sprintf("구멍 %d — 정상 계산(200봉 가운데 %d봉이 밀림)", k, k)
}

// gapLine 은 구멍 줄임(시장마다): 마지막 신호 단계의 k · 구멍 날짜 · 그중 최근 20봉 구간 안 수 m · 등급 · 이유 문장 · 기간 안 등급별 날 수(0 이면 0) ·
// 창 확인 완료 여부(X · W0 — 마지막 단계 입력에서). 신호 단계가 없는 시장은 「신호 단계 없음」.
// 이유 문장은 마지막 신호 단계가 판정 불가(regimeUnjudged)면 「새 매수 0 — 국면 판정 불가(<사유>)」, 판정된 단계면 gapGrade 의 k 등급 문장임.
func (r *reporter) gapLine(line func(string, ...any), perMarket func(func(Market) string) string) {
	line("지수 봉 구멍(200봉 창 — 영업일인데 봉이 없는 날, 누가 찾았든 같은 규칙): %s", perMarket(func(m Market) string {
		sig := r.stages(m, stageSignals)
		if len(sig) == 0 {
			return "신호 단계 없음"
		}
		n := map[string]int{}
		for _, l := range sig {
			g, _ := gapGrade(l.acc.Ledger.Progress[m].Regime.IndexGapCount, new(big.Rat)) // 등급 이름만 씀 — 상한은 안 읽음
			n[g]++
		}
		last := sig[len(sig)-1]
		g := last.acc.Ledger.Progress[m].Regime
		// 상한은 계좌 A 것: KR 은 세 계좌 모두 국면 상한 그대로라 같고, US 는 계좌 A 만 매수함(체결 때 placeBuy 가 읽는 값과 같은 한 곳).
		_, why := gapGrade(g.IndexGapCount, accountCap(AccountA, m, g))
		if regimeUnjudged(g.Code) {
			// 그 단계가 판정 불가면 실제는 새 매수 0 — k 등급 문장 대신 사유 글자를 적음(r1j2 — D10 141 (나), k ≥ 10 도 index_gaps_over_limit 로 이 꼴).
			why = "새 매수 0 — 국면 판정 불가(" + g.Code + ")"
		}
		dates := "없음"
		if g.IndexBarMissing != "" {
			dates = strings.ReplaceAll(g.IndexBarMissing, " ", ", ")
		}
		return fmt.Sprintf("지금 k=%d(%s · 그중 최근 20봉 구간 안 %d) — %s · 기간 안 정상 계산 %d일 · 매수 상한 한 칸 아래 %d일 · 새 매수 0 %d일 · %s",
			g.IndexGapCount, dates, g.IndexRecentGapCount, why, n["정상 계산"], n["매수 상한 한 칸 아래"], n["새 매수 0"], r.windowState(m, last))
	}))
}

// windowState 는 그 단계의 창 확인 완료 여부임(X · W0). X 가 빈 값이면 이 칸 전 단계라 「창 확인 기록 없음」.
func (r *reporter) windowState(m Market, l loaded) string {
	x := l.in.Day.CalendarCheckedFrom
	if x == "" {
		return "창 확인 기록 없음"
	}
	_, w0, err := windowOldest(m, l.in.Day.IndexDaily)
	if err != nil {
		r.fail(err)
	}
	if windowUnverified(x, w0) {
		return fmt.Sprintf("창 확인 미완료(확인한 가장 이른 날 %s > 창의 가장 오래된 봉 %s)", x, w0)
	}
	return fmt.Sprintf("창 확인 완료(확인한 가장 이른 날 %s ≤ 창의 가장 오래된 봉 %s)", x, w0)
}

// holdExcessLine 은 「보유 초과 · 매도 안 함」 줄임(gap_cap_excess_held 사건 — 사람 D10 138 「보유 초과 · 매도 안 함 · 사유: 자료 구멍 k」로 남겨
// 「왜 상한을 넘고 있나」 가 읽히게). 계좌 · 시장마다 날 수와 날짜(0 이면 0일). 상태 없는 시장은 「기록 없음」.
func (r *reporter) holdExcessLine(line func(string, ...any)) {
	var rows []string
	for _, id := range reportAccounts {
		for _, m := range []Market{MarketKR, MarketUS} {
			if len(r.st[m]) == 0 {
				rows = append(rows, id+" "+string(m)+" "+reportNoRecord)
				continue
			}
			var items []string
			for _, l := range r.stages(m, stageSignals) {
				for _, e := range l.acc.Events {
					if e.Kind != EventGapCapExcessHeld || e.Account != id {
						continue
					}
					k, _, _ := strings.Cut(strings.TrimPrefix(e.Detail, "k="), " ")
					items = append(items, l.ref.day+" 보유 초과 · 매도 안 함 · 사유: 자료 구멍 k="+k)
				}
			}
			row := fmt.Sprintf("%s %s %d일", id, m, len(items))
			if len(items) > 0 {
				row += " — " + strings.Join(items, " · ")
			}
			rows = append(rows, row)
		}
	}
	line("보유 초과 · 매도 안 함(gap_cap_excess_held — 지수 봉 구멍 k 3 ~ 9 로 매수 상한만 한 칸 내려간 날 노출이 그 상한을 넘음, 주문 없음 · 계좌 · 시장 · 날 수)%s", subItems(rows))
}
