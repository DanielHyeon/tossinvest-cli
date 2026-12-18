package main

import (
	"math/big"
	"slices"
)

// regime_index_guard.go 는 지수 봉 가드임(외부 리뷰 셋째 묶음 지적 1 — 사람 회신 2026-12-17 둘째 1 · 2):
// 국면이 읽는 봉(asOf 이하 마지막 200봉) 안에 거래일인데 봉이 없는 날(가운데 구멍)이나 고가 · 저가가 깨진 봉이 있으면 그날 국면은 판정 불가.
// 판정 불가의 뜻은 매수 금지(사람 「모르면 안 산다」) — 처분은 기존 판정 불가(ma200_unavailable · regime_bar_stale)와 같은 길(regimeUnjudged).
// 「휴장」 과 같은 코드를 쓰지 않음 — 휴장인 날은 거래일 목록에 없으므로 구멍으로 세지 않음.

// 지수 봉 가드의 사유 코드(원장 · 리포트에 글자 그대로 — 사람 「index_bar_missing 과 index_bar_malformed 는 다른 코드」).
const (
	ReasonIndexBarMissing   = "index_bar_missing"
	ReasonIndexBarMalformed = "index_bar_malformed"
	// r1j(design D10 135 ~ 138) 새 사유 셋 — 글자는 Manager 가 정함(원인이 다르면 글자가 다름, 사람 D10 132 「다른 코드」).
	ReasonIndexWindowUnverified    = "index_window_unverified"      // 창 확인(직전 영업일 사슬로 200봉 창 끝까지 걷기)이 아직 창 끝에 닿지 못함(X > W0)
	ReasonIndexGapsOverLimit       = "index_gaps_over_limit"        // 200봉 창 안 구멍 수 k 가 10 이상(사람 회신 2026-12-17 16:05)
	ReasonIndexRecentGapsOverLimit = "index_recent_gaps_over_limit" // 최근 20봉 구간 안 구멍 수 m 이 3 이상(사람 회신 2026-12-17 16:38)
)

// 구멍 등급 경계(사람 회신 2026-12-17 16:05 · 16:38 — 사람이 정한 숫자, 바꾸지 않음):
// k 0 ~ indexGapNormalMax 정상 계산 · indexGapNormalMax+1 ~ indexGapDowngradeMax 체결 때 매수 상한 한 칸 아래 · 그 위는 판정 불가(index_gaps_over_limit).
// m ≥ indexRecentGapLimit 이면 k 와 무관하게 판정 불가(index_recent_gaps_over_limit).
const (
	indexGapNormalMax    = 2
	indexGapDowngradeMax = 9
	indexRecentGapLimit  = 3
)

// regimeUnjudgedCodes 는 국면 판정 불가(데이터 결손) 사유 코드의 유일한 목록임 — 체결 · 신호 판정(newDayCtx)과 리포트 두 줄이 모두 regimeUnjudged 로 이 목록을 봄
// (목록을 자리마다 베끼면 새 사유가 어느 목록에서 빠짐). 판정 불가면 방어로 표시 · 새 포지션 없음 · 「악화」 로 세지 않음(감축 매도 없음) · 손절 · 익절은 그대로.
var regimeUnjudgedCodes = []string{ReasonMA200Unavailable, ReasonRegimeBarStale, ReasonIndexBarMissing, ReasonIndexBarMalformed,
	ReasonIndexWindowUnverified, ReasonIndexGapsOverLimit, ReasonIndexRecentGapsOverLimit}

// windowUnverified 는 창 확인이 아직 창 끝에 닿지 못했는지의 유일한 판정임(「완료 = X ≤ W0」 — 공급자의 걷기와 RegimeAt 이 함께 씀).
// x 가 빈 값이면 창 확인 검사를 하지 않음(이 칸 전 기록 · 공급자 없는 시험 입력 — lane_a_logic_stop 과 같은 관례).
func windowUnverified(x, w0 string) bool { return x != "" && x > w0 }

// gapDowngrade 는 k 가 하향 등급(3 ~ 9)인지임 — 체결 때 매수 상한(placeBuy)과 「보유 초과 · 매도 안 함」 기록(regimeCapCheck)이 같이 읽음.
func gapDowngrade(k int) bool { return k > indexGapNormalMax && k <= indexGapDowngradeMax }

// gapCapLadder 는 상한 사다리임(공격 90% → 중립 70% → 방어 50%, v4 §1 의 regimeCaps 와 같은 값).
var gapCapLadder = []string{"0.9", "0.7", "0.5"}

// gapCapDown 은 상한을 사다리에서 한 칸 아래로 읽음(D10 137 (마)) — cap 보다 작은 첫 칸, 없으면(이미 50%) cap 그대로.
func gapCapDown(cap *big.Rat) *big.Rat {
	for _, s := range gapCapLadder {
		if r := ratio(s); r.Cmp(cap) < 0 {
			return r
		}
	}
	return cap
}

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
