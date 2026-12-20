package main

import (
	"fmt"
	"math/big"
	"slices"
	"sort"
	"strings"
	"time"
)

// History 는 시장 지수 일봉 이력의 깊이 기록임(design D7 — inputs.json·리포트 첫머리).
type History struct {
	Bars           int    `json:"bars"`
	OldestDate     string `json:"oldest_date"`
	FirstMA200Date string `json:"first_ma200_date,omitempty"`
}

// RegimeResult 는 하루의 국면 판정임. Code 가 있으면 규칙 밖 판정(판정 불가 → 방어, 또는 정해진 대체)이라 날 수를 셀 수 있음.
// Reason 은 사람이 읽는 사유(코드 또는 사람이 정한 문구)임.
type RegimeResult struct {
	AsOf        string `json:"as_of"`
	Regime      string `json:"regime"`
	Reason      string `json:"reason,omitempty"`
	Code        string `json:"code,omitempty"`
	Bars        int    `json:"bars"`                    // asOf 이하 봉 수
	LastBarDate string `json:"last_bar_date,omitempty"` // 판정에 쓴 마지막 봉 날짜(asOf 와 다를 수 있음)
	CloseSource string `json:"close_source"`            // 일봉 종가 출처 표지
	// 지수 봉 가드(regime_index_guard.go)가 찾은 날짜 — 판정에 쓰는 200봉 창을 읽은 갈래(봉 ≥ 200 · 낡음 아님)면 코드와 무관하게 적음(r1j — D10 138 (라)
	// 「어느 갈래로 서든 k · m · 구멍 날짜는 기록에 남긴다」). IndexBarMissing = 창 안 구멍 날짜 전부(k 개), IndexBarMalformed = 결함 봉 날짜.
	// 날짜는 오름차순 · 공백 구분 한 글자열(RegimeResult 를 == 로 견주는 자리가 있어 목록 대신 글자열). 없으면 칸이 생략됨(omitempty) —
	// 구멍 · 결함 없는 단계의 다시 계산한 바이트가 이 칸 없던 때와 같음.
	IndexBarMissing   string `json:"index_bar_missing_dates,omitempty"`
	IndexBarMalformed string `json:"index_bar_malformed_dates,omitempty"`
	// r1j 칸(전부 omitempty — 구멍 없는 입력은 바이트 그대로):
	// IndexBarMissingLast = 마지막 봉 바로 앞 영업일의 구멍 날짜(그 구멍이 있을 때만 — index_bar_missing 의 근거, 리포트가 그 일수를 이 칸으로 셈).
	// IndexGapCount = k(창 안 구멍 수), IndexRecentGapCount = m(최근 20봉 구간 안 구멍 수).
	// CalendarCheckedFrom · WindowOldest = 창 확인이 닿은 가장 이른 날 X 와 창의 가장 오래된 봉 날짜 W0 — index_window_unverified 일 때만(어디까지 확인했는지).
	IndexBarMissingLast string `json:"index_bar_missing_last,omitempty"`
	IndexGapCount       int    `json:"index_gap_count,omitempty"`
	IndexRecentGapCount int    `json:"index_recent_gap_count,omitempty"`
	CalendarCheckedFrom string `json:"calendar_checked_from,omitempty"`
	WindowOldest        string `json:"window_oldest,omitempty"`
}

const (
	RegimeOffense = "offense"
	RegimeNeutral = "neutral"
	RegimeDefense = "defense"

	ReasonMA200Unavailable = "ma200_unavailable"
	ReasonRegimeBarStale   = "regime_bar_stale"
	// ReasonRegimeUnavailable 은 국면 판정 불가 날에 주문을 안 낸 사유임: 새 포지션(not_held), 보유 종목 추가 매수(레인 B 레그 leg_blocked · 물타기
	// averaging_blocked, 레인 A 역배열 차수 leg_blocked — 사람 결정 2026-12-21 「모르면 안 산다」, design D10 144 (사)).
	ReasonRegimeUnavailable = "regime_unavailable"

	// 20일선 아래·200일선 위 조합은 v4 규칙에 없어 사람이 중립 70% 로 정함(결정 5b, 2026-12-07). 문구는 사람 지정 그대로,
	// 코드는 리포트가 이 조합으로 판정한 날 수를 세는 데 씀(30% 초과 시 경고).
	ReasonBelow20Above200 = "20일선 아래·200일선 위 — 중립 70%"
	CodeBelow20Above200   = "below20_above200"

	// regimeStaleTradingDays 는 마지막 봉이 관측일보다 이만큼(거래일) 이상 낡으면 판정 불가로 두는 문턱임(사람 결정 5).
	regimeStaleTradingDays = 2
)

// dailyCloseSource 는 시장별 일봉 종가 출처 표지임(design D10-31). KR 은 실측으로 확정(사람 확정 2026-12-07),
// US 는 아직 미확정이라 그 문구를 그대로 실음. 바뀌면 이 표 한 곳만 고침.
var dailyCloseSource = map[Market]string{
	MarketKR: "KR 종목 일봉 = NXT 08:01 시가 ~ 20:00 종가 · KOSPI 지수 일봉 = 정규장(측정 2026-12-07)",
	MarketUS: "종가 출처 미확정",
}

// regimeCaps 는 국면별 총 노출 상한임(v4 §1: 공격 90% / 중립 70% / 방어 50%).
var regimeCaps = map[string]string{RegimeOffense: "0.9", RegimeNeutral: "0.7", RegimeDefense: "0.5"}

// RegimeCap 은 국면의 총 노출 상한(비율 10진 문자열)임. 모르는 국면은 방어 상한으로 둠.
func RegimeCap(regime string) string {
	if c, ok := regimeCaps[regime]; ok {
		return c
	}
	return regimeCaps[RegimeDefense]
}

// 이평 길이(일). 200일선은 국면 판정의 필수 입력이라 봉이 모자라면 계산하지 않고 판정 불가로 둠(D7).
const (
	ma20Days  = 20
	ma200Days = 200
)

type dailyClose struct {
	date      string // 시장 현지 날짜
	close     *big.Rat
	high, low string // 원문 그대로 — 지수 봉 가드(indexBarDefects)만 읽음(종가와 달리 해석 실패가 단계 오류가 아님)
}

// dailyCloses 는 일봉을 시장 현지 날짜 오름차순으로 해석함. ONEQ 일봉 시각은 ET 자정이라 ET 로 날짜를 읽음.
// 같은 날짜 두 봉은 고르지 않고 거절함.
func dailyCloses(m Market, bars []DailyBar) ([]dailyClose, error) {
	mi, ok := markets[m]
	if !ok {
		return nil, fmt.Errorf("a233: unknown market %q", m)
	}
	out := make([]dailyClose, 0, len(bars))
	for _, b := range bars {
		date, err := dailyDate(mi, b.Timestamp)
		if err != nil {
			return nil, err
		}
		c, err := parsePrice("daily close", b.Close)
		if err != nil {
			return nil, err
		}
		out = append(out, dailyClose{date: date, close: c, high: b.High, low: b.Low})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].date < out[j].date })
	for i := 1; i < len(out); i++ {
		if out[i].date == out[i-1].date {
			return nil, fmt.Errorf("a233: duplicate daily bar date %s", out[i].date)
		}
	}
	return out, nil
}

// dailyDate 는 일봉 시각을 시장 현지 날짜로 읽음.
func dailyDate(mi marketInfo, ts string) (string, error) {
	t, err := time.Parse(time.RFC3339Nano, ts)
	if err != nil {
		return "", fmt.Errorf("a233: bad daily timestamp %q: %w", ts, err)
	}
	return t.In(mi.loc).Format("2006-01-02"), nil
}

// DailyHistory 는 가장 오래된 일봉 날짜와 200일선을 처음 계산할 수 있는 날(200번째 봉 날짜)을 돌려줌.
// 200개 미만이면 첫 계산일은 비워 둠.
func DailyHistory(m Market, bars []DailyBar) (History, error) {
	dc, err := dailyCloses(m, bars)
	if err != nil {
		return History{}, err
	}
	if len(dc) == 0 {
		return History{}, fmt.Errorf("a233: no daily bars")
	}
	h := History{Bars: len(dc), OldestDate: dc[0].date}
	if len(dc) >= ma200Days {
		h.FirstMA200Date = dc[ma200Days-1].date
	}
	return h, nil
}

// mean 은 마지막 n 개 종가의 평균임. 봉이 모자라면 slice 범위 panic 대신 오류를 돌려줌(로트 0 리뷰 c).
func mean(dc []dailyClose, n int) (*big.Rat, error) {
	if n <= 0 || n > len(dc) {
		return nil, fmt.Errorf("a233: average of %d bars needs %d, have %d", n, n, len(dc))
	}
	sum := new(big.Rat)
	for _, d := range dc[len(dc)-n:] {
		sum.Add(sum, d.close)
	}
	return sum.Quo(sum, big.NewRat(int64(n), 1)), nil
}

// RegimeAt 은 asOf(시장 현지 날짜) 장 마감 기준 국면을 판정함. asOf 이하 봉만 씀(룩어헤드 방지).
// 공격 = 종가가 20·200일선 위, 중립 = 20일선 위·200일선 아래, 방어 = 둘 다 아래. 「위」는 종가 > 이평.
// 판정 불가(→ 방어 + 사유) 순서(design D10 138 (라)): 봉 < 200(ma200_unavailable) → 마지막 봉이 asOf 기준 2거래일 이상 낡음(regime_bar_stale) →
// 읽는 200봉에 고가 · 저가 결함 봉(index_bar_malformed) → 창 확인 미완료(index_window_unverified — checkedFrom > 창의 가장 오래된 봉) →
// 마지막 봉 바로 앞 영업일 구멍(index_bar_missing) → 구멍 수 k ≥ 10(index_gaps_over_limit) → 최근 20봉 구간 구멍 수 m ≥ 3(index_recent_gaps_over_limit).
// 구멍 = 영업일(거래일 목록 ∪ 창 확인이 찾은 구멍 windowGaps)인데 봉이 없는 날 — 누가 찾았는지 가르지 않음(사람 회신 2026-12-17 16:05 「같은 규칙」).
// k 3 ~ 9 는 판정됨(국면 이름 · 코드 그대로) — 하향은 체결 때 매수 상한 한 자리(placeBuy)에서만.
// tradingDays 는 그 시장의 거래일 목록(입력)이고 asOf 를 담아야 함. checkedFrom 이 빈 값이면 창 확인 검사와 windowGaps 읽기를 하지 않음.
func RegimeAt(m Market, bars []DailyBar, asOf string, tradingDays []string, checkedFrom string, windowGaps []string) (RegimeResult, error) {
	if _, err := time.Parse("2006-01-02", asOf); err != nil {
		return RegimeResult{}, fmt.Errorf("a233: bad as-of date %q: %w", asOf, err)
	}
	if !slices.Contains(tradingDays, asOf) {
		return RegimeResult{}, fmt.Errorf("a233: as-of %s is not in the trading-day list", asOf)
	}
	dc, err := dailyCloses(m, bars)
	if err != nil {
		return RegimeResult{}, err
	}
	n := sort.Search(len(dc), func(i int) bool { return dc[i].date > asOf })
	avail := dc[:n]
	r := RegimeResult{AsOf: asOf, Bars: n, CloseSource: dailyCloseSource[m]}
	if n > 0 {
		r.LastBarDate = avail[n-1].date
	}
	if n < ma200Days {
		r.Regime, r.Reason, r.Code = RegimeDefense, ReasonMA200Unavailable, ReasonMA200Unavailable
		return r, nil
	}
	stale := 0
	for _, d := range tradingDays {
		if d > r.LastBarDate && d <= asOf {
			stale++
		}
	}
	if stale >= regimeStaleTradingDays {
		r.Regime, r.Reason, r.Code = RegimeDefense, ReasonRegimeBarStale, ReasonRegimeBarStale
		return r, nil
	}
	// 지수 봉 가드(외부 리뷰 지적 1 · r1j) — 기존 두 판정 뒤. 영업일은 거래일 목록 ∪ 창 확인이 찾은 구멍(날짜로 합쳐 한 번만 — indexBarDefects 가 정렬 · 중복 제거).
	win := avail[n-ma200Days:]
	days := tradingDays
	if checkedFrom != "" {
		days = slices.Concat(tradingDays, windowGaps)
	}
	bad, gap := indexBarDefects(win, days)
	r.IndexBarMalformed, r.IndexBarMissing, r.IndexGapCount = strings.Join(bad, " "), strings.Join(gap, " "), len(gap)
	recent := avail[n-ma20Days].date // 최근 20봉 구간 = 이 봉 날짜 초과 ~ 마지막 봉 날짜 미만(구멍은 이미 마지막 봉 미만)
	for _, g := range gap {
		if g > recent {
			r.IndexRecentGapCount++
		}
	}
	// 마지막 봉 바로 앞 영업일 = 바로 앞 봉 날짜와 마지막 봉 사이의 가장 늦은 영업일 — 그런 날이 있으면 그날은 봉이 없는 구멍임.
	if len(gap) > 0 && gap[len(gap)-1] > win[len(win)-2].date {
		r.IndexBarMissingLast = gap[len(gap)-1]
	}
	w0 := win[0].date
	code := ""
	switch {
	case len(bad) > 0:
		code = ReasonIndexBarMalformed
	case windowUnverified(checkedFrom, w0):
		code = ReasonIndexWindowUnverified
		r.CalendarCheckedFrom, r.WindowOldest = checkedFrom, w0
	case r.IndexBarMissingLast != "":
		code = ReasonIndexBarMissing
	case r.IndexGapCount > indexGapDowngradeMax:
		code = ReasonIndexGapsOverLimit
	case r.IndexRecentGapCount >= indexRecentGapLimit:
		code = ReasonIndexRecentGapsOverLimit
	}
	if code != "" {
		r.Regime, r.Reason, r.Code = RegimeDefense, code, code
		return r, nil
	}
	last := avail[n-1].close
	m20, err := mean(avail, ma20Days)
	if err != nil {
		return RegimeResult{}, err
	}
	m200, err := mean(avail, ma200Days)
	if err != nil {
		return RegimeResult{}, err
	}
	above20, above200 := last.Cmp(m20) > 0, last.Cmp(m200) > 0
	switch {
	case above20 && above200:
		r.Regime = RegimeOffense
	case above20:
		r.Regime = RegimeNeutral
	case !above200:
		r.Regime = RegimeDefense
	default:
		r.Regime, r.Reason, r.Code = RegimeNeutral, ReasonBelow20Above200, CodeBelow20Above200
	}
	return r, nil
}
