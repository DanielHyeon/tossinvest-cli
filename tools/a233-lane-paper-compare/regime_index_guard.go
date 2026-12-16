package main

import "slices"

// regime_index_guard.go 는 지수 봉 가드임(외부 리뷰 셋째 묶음 지적 1 — 사람 회신 2026-12-17 둘째 1 · 2):
// 국면이 읽는 봉(asOf 이하 마지막 200봉) 안에 거래일인데 봉이 없는 날(가운데 구멍)이나 고가 · 저가가 깨진 봉이 있으면 그날 국면은 판정 불가.
// 판정 불가의 뜻은 매수 금지(사람 「모르면 안 산다」) — 처분은 기존 판정 불가(ma200_unavailable · regime_bar_stale)와 같은 길(regimeUnjudged).
// 「휴장」 과 같은 코드를 쓰지 않음 — 휴장인 날은 거래일 목록에 없으므로 구멍으로 세지 않음.

// 지수 봉 가드의 사유 코드(원장 · 리포트에 글자 그대로 — 사람 「index_bar_missing 과 index_bar_malformed 는 다른 코드」).
const (
	ReasonIndexBarMissing   = "index_bar_missing"
	ReasonIndexBarMalformed = "index_bar_malformed"
)

// regimeUnjudgedCodes 는 국면 판정 불가(데이터 결손) 사유 코드의 유일한 목록임 — 체결 · 신호 판정(newDayCtx)과 리포트 두 줄이 모두 regimeUnjudged 로 이 목록을 봄
// (목록을 자리마다 베끼면 새 사유가 어느 목록에서 빠짐). 판정 불가면 방어로 표시 · 새 포지션 없음 · 「악화」 로 세지 않음(감축 매도 없음) · 손절 · 익절은 그대로.
var regimeUnjudgedCodes = []string{ReasonMA200Unavailable, ReasonRegimeBarStale, ReasonIndexBarMissing, ReasonIndexBarMalformed}

// regimeUnjudged 는 국면 코드가 판정 불가(데이터 결손)인지임.
func regimeUnjudged(code string) bool { return slices.Contains(regimeUnjudgedCodes, code) }

// indexBarDefects 는 국면이 읽는 봉 win(날짜 오름차순, 200봉)의 결함 날짜를 돌려줌:
//   - malformed = 고가 · 저가가 양수 10진으로 안 읽히거나 고가 < 저가인 봉의 날짜(고가 = 저가는 결함 아님 — 종가는 dailyCloses 가 이미 읽음).
//   - missing = 가장 오래된 봉 날짜 초과 ~ 마지막 봉 날짜 미만의 거래일 목록 날짜 가운데 봉이 없는 날. 마지막 봉 뒤 빈 날은 낡음 규칙이 셈(여기서 세지 않음 — 판정이 둘이 되지 않게).
func indexBarDefects(win []dailyClose, tradingDays []string) (malformed, missing []string) {
	if len(win) == 0 {
		return nil, nil
	}
	have := make(map[string]bool, len(win))
	for _, d := range win {
		have[d.date] = true
		h, errH := parsePrice("index daily high", d.high)
		l, errL := parsePrice("index daily low", d.low)
		if errH != nil || errL != nil || h.Cmp(l) < 0 {
			malformed = append(malformed, d.date)
		}
	}
	first, last := win[0].date, win[len(win)-1].date
	for _, d := range tradingDays {
		if d > first && d < last && !have[d] {
			missing = append(missing, d)
		}
	}
	slices.Sort(missing)
	return malformed, slices.Compact(missing)
}
