package main

import (
	"fmt"
	"math/big"
	"sort"
)

// lanea.go 는 레인 A(질·추세)의 가격 규칙임(proposal 「레인 A 규칙」, design D5).
// 공시 채점 항목 2·3·4·6 은 입력(CandidateA)이고, 여기서는 항목 7·진입 조건·추격 금지·수량 비율·목표가·이평 매도만 계산함.

var (
	laneAPass       = 8             // 만점 10 중 8 이상이면 매수 후보
	laneAFull       = 10            // 10점이면 목표 비중의 2/3
	volumeBreakout  = ratio("1.5")  // 거래량 20일 평균 1.5배 — rules 파일의 두 키 laneA.entry.volume_multiple_min · laneA.ma60_exit_volume_mult 를 함께 받침(원래 한 상수 — 한쪽만 바꾸려면 쪼개야 함, D10 110)
	chaseBand       = ratio("0.97") // 저항 3% 아래부터 추격 금지(「2~3%」의 넓은 쪽)
	nearHighBand    = ratio("0.9")  // 52주 고가 대비 -10% 이내
	oneThird        = big.NewRat(1, 3)
	twoThirds       = big.NewRat(2, 3)
	reentryWaitDays = 2 // 손절 뒤 2거래일 뒤 20일선 회복 시 재진입
)

// 레인 A 이평 창(사람 표 행 18 · 19 · 20 — R1m 이 식 안 숫자를 이름으로 뽑음, 값 · 식 모양 불변).
const (
	laneAItem7MA5Days          = 5   // 항목 7 역배열의 5일선
	laneAItem7MA20Days         = 20  // 항목 7 역배열 · 「모두 위」 의 20일선
	laneAItem7MA60Days         = 60  // 항목 7 역배열의 60일선
	laneAItem7MA120Days        = 120 // 항목 7 역배열의 120일선
	laneAItem7MA20Weeks        = 20  // 항목 7 「모두 위」 의 20주선(주봉 종가 평균)
	laneAItem7MA10Months       = 10  // 항목 7 「모두 위」 의 10개월선(월봉 종가 평균)
	laneATargetBreakMA20Days   = 20  // 목표 익절 뒤 종가가 이 이평 아래면 전량 매도(ma20_break)
	laneAInverseTranche2MADays = 20  // 역배열 진입 포지션의 2차 매수 = 이 이평 회복 돌파
	laneAInverseTranche3MADays = 60  // 역배열 진입 포지션의 3차 매수 = 이 이평 회복 돌파
)

// 레인 A 진입 · 추격 · 이탈 이평과 공시 항목 점수 범위(45행 밖 — 사람 표에 없던 식 안 숫자, R1m2-B 가 이름으로 뽑음 · D10 120, 값 · 식 모양 불변).
const (
	laneAEntryMADays    = 20 // 진입 조건(20일선 위 눌림 · 20일선 회복 돌파)의 이평 — 원래 한 상수를 두 자리가 받친다(눌림의 maClose · 돌파의 cross)
	laneAChaseMADays    = 60 // 추격 금지의 저항 둘(전고점 · 이 이평) 중 이평 쪽 — 60일선
	laneAMA60ExitMADays = 60 // 보유 포지션 「60일선 이탈 + 거래량」 절반 매도의 이평 — 추격의 60일선과 역할이 달라 합치지 않음
	laneAItemPointsMax  = 2  // 항목 하나의 최고 점수 — 범위 검사(laneACheck)와 채점 함수 넷(laneAItem7 · scoreProfitability · scoreLeverage · scoreYield)이 읽음(0 ~ 이 값 밖이면 input_missing)
)

const (
	EntryPullback = "pullback" // 20일선 위 눌림: 종가 > 20일선, 저가 ≤ 20일선
	EntryRecovery = "recovery" // 20일선 회복 돌파: 전일 종가 ≤ 전일 20일선, 종가 > 20일선, 거래량 ≥ 20일 평균 × 1.5
)

// CandidateSignal 은 레인 후보 하나의 그날 신호 판정임(계좌와 무관 — B 와 B-noavg 가 같은 값을 받음).
// Pass 는 레인 규칙 통과, Reason 은 통과 못 한 첫 사유(미보유 사유).
type CandidateSignal struct {
	Lane    string `json:"lane"`
	Symbol  string `json:"symbol"`
	Pass    bool   `json:"pass"`
	Reason  string `json:"reason,omitempty"`
	Item7   *int   `json:"item7,omitempty"`
	Total   *int   `json:"total,omitempty"`
	Entry   string `json:"entry,omitempty"`
	Inverse bool   `json:"inverse,omitempty"`
	Upside  string `json:"upside,omitempty"`
	Ready   bool   `json:"ready,omitempty"` // 레인 B 상승여력 30~50%: 「준비」 기록만
	// LogicUnjudgeable 은 레인 A 가격을 통과했고 논리 손절이 판정 불가인 후보 표지임(L1 — 사유와 따로: 뒤 검사에 가려진 후보도 리포트가 셈, D10 114 (나)).
	// 빈 값이면 signals.json 바이트가 이 필드 전과 같음(레인 B 는 쓰지 않음).
	LogicUnjudgeable bool   `json:"logic_unjudgeable,omitempty"`
	CloseSource      string `json:"close_source"`
	EntryBoth        bool   `json:"entry_both,omitempty"` // 눌림 · 회복이 같은 날 둘 다 맞아 회복으로 기록한 신호(외부 리뷰 2번 · 사람 회신 2026-12-15 「가」 — 리포트가 셈). 빈 값이면 signals.json 바이트가 전과 같음
	mcap             *big.Rat
	upside           *big.Rat
	high52           *big.Rat
	sector           string
}

// laneAItem7 은 채점 항목 7(수급·차트, 0~2점)임: 일(종가 > 20일선)·주(주봉 종가 > 20주선)·월(월봉 종가 > 10개월선)이 모두 참이고
// 52주 고가 대비 -10% 이내면 2, 역배열(5 < 20 < 60 < 120일선)이면 0, 그 밖 1. s 는 D 이하 봉.
func laneAItem7(s []dayBar) (score int, inverse bool, h52 *big.Rat, err error) {
	h52, err = high52(s)
	if err != nil {
		return 0, false, nil, err
	}
	ma := map[int]*big.Rat{}
	for _, n := range []int{laneAItem7MA5Days, laneAItem7MA20Days, laneAItem7MA60Days, laneAItem7MA120Days} {
		if ma[n], err = maClose(s, n); err != nil {
			return 0, false, nil, err
		}
	}
	wk, err := meanOf(periodCloses(weeks(s)), laneAItem7MA20Weeks)
	if err != nil {
		return 0, false, nil, err
	}
	mo, err := meanOf(periodCloses(months(s)), laneAItem7MA10Months)
	if err != nil {
		return 0, false, nil, err
	}
	last := s[len(s)-1]
	w, mth := weeks(s), months(s)
	allUp := last.close.Cmp(ma[laneAItem7MA20Days]) > 0 &&
		w[len(w)-1].close.Cmp(wk) > 0 &&
		mth[len(mth)-1].close.Cmp(mo) > 0 &&
		last.close.Cmp(mul(nearHighBand, h52)) >= 0
	inverse = ma[laneAItem7MA5Days].Cmp(ma[laneAItem7MA20Days]) < 0 && ma[laneAItem7MA20Days].Cmp(ma[laneAItem7MA60Days]) < 0 && ma[laneAItem7MA60Days].Cmp(ma[laneAItem7MA120Days]) < 0
	switch {
	case allUp:
		return laneAItemPointsMax, inverse, h52, nil
	case inverse:
		return 0, inverse, h52, nil
	}
	return 1, inverse, h52, nil // 만점의 절반이 아님 — 별개의 부분 점수
}

// cross 는 전일·당일 종가와 n 일선으로 위로(up) 또는 아래로 뚫었는지 봄.
func cross(s []dayBar, n int, up bool) (bool, error) {
	if len(s) < 2 {
		return false, fmt.Errorf("a233: cross needs 2 bars")
	}
	ma, err := maClose(s, n)
	if err != nil {
		return false, err
	}
	pma, err := maClose(s[:len(s)-1], n)
	if err != nil {
		return false, err
	}
	c, pc := s[len(s)-1].close, s[len(s)-2].close
	if up {
		return pc.Cmp(pma) <= 0 && c.Cmp(ma) > 0, nil
	}
	return pc.Cmp(pma) >= 0 && c.Cmp(ma) < 0, nil
}

// volumeSurge 는 D 거래량 ≥ 직전 20봉 평균 × 1.5 인지 봄.
func volumeSurge(s []dayBar) (bool, error) {
	av, err := avgVolume(s, avgVolumeBars)
	if err != nil {
		return false, err
	}
	return s[len(s)-1].vol.Cmp(mul(volumeBreakout, av)) >= 0, nil
}

// laneAEntryKind 는 진입 조건임: 20일선 위 눌림, 또는 거래량 1.5배를 동반한 20일선 회복(돌파는 거래량이 있어야만). 둘 다 맞으면 회복(laneAEntrySetup).
func laneAEntryKind(s []dayBar) (string, error) {
	kind, _, err := laneAEntrySetup(s)
	return kind, err
}

// laneAEntrySetup 은 laneAEntryKind 의 판정에 「눌림 · 회복이 같은 날 둘 다 맞음」 표지를 더해 돌려줌.
// 둘 다 맞으면 회복으로 봄(사람 회신 2026-12-15 2번 「가」 — 제안서 「손절 뒤 재진입은 2거래일 뒤 20일선 회복 시」 를 눌림 분류가 막지 않게).
// 눌림만 · 회복만 · 둘 다 아님은 전과 같음.
func laneAEntrySetup(s []dayBar) (string, bool, error) {
	ma20, err := maClose(s, laneAEntryMADays)
	if err != nil {
		return "", false, err
	}
	last := s[len(s)-1]
	if last.close.Cmp(ma20) > 0 && last.low.Cmp(ma20) <= 0 {
		// 눌림이 맞는 날도 회복 돌파를 봄. 봉이 모자라 돌파 · 거래량을 못 재면 전처럼 눌림 · 오류 없음(전엔 눌림이면 둘을 부르지 않아 오류가 날 수 없었음).
		if up, err := cross(s, laneAEntryMADays, true); err == nil && up {
			if surge, err := volumeSurge(s); err == nil && surge {
				return EntryRecovery, true, nil
			}
		}
		return EntryPullback, false, nil
	}
	up, err := cross(s, laneAEntryMADays, true)
	if err != nil {
		return "", false, err
	}
	surge, err := volumeSurge(s)
	if err != nil {
		return "", false, err
	}
	if up && surge {
		return EntryRecovery, false, nil
	}
	return "", false, nil
}

// laneAChasing 은 저항(D 전 60봉 고가 최댓값 = 전고점, 60일선) 바로 아래(저항 × 0.97 ≤ 종가 < 저항)인지 봄 — 추격 금지.
func laneAChasing(s []dayBar) (bool, error) {
	if len(s) < priorHighBars+1 {
		return false, fmt.Errorf("a233: prior high needs %d bars, have %d", priorHighBars+1, len(s))
	}
	ma60, err := maClose(s, laneAChaseMADays)
	if err != nil {
		return false, err
	}
	c := s[len(s)-1].close
	for _, r := range []*big.Rat{maxHigh(s[len(s)-1-priorHighBars : len(s)-1]), ma60} {
		if r.Cmp(c) > 0 && c.Cmp(mul(chaseBand, r)) >= 0 {
			return true, nil
		}
	}
	return false, nil
}

// laneAFraction 은 1차 수량 비율(목표 비중 40% 대비)임: 역배열 1/3, US 2/3, 10점 2/3, 8~9점 1/3.
func laneAFraction(m Market, total int, inverse bool) *big.Rat {
	switch {
	case inverse:
		return oneThird
	case m == MarketUS || total >= laneAFull:
		return twoThirds
	}
	return oneThird
}

// laneATarget 은 목표가 = min(52주 고가, 첫 매입가 + 2 × 진입 ATR)(가격 단위 half-even)임(사람 결정 D10 78 · 79 · 81).
// 52주 고가 ≤ 첫 매입가이면(신저가권 반등) min 이 진입가 아래로 가 진입 즉시 1/2 익절이 서므로 2 ATR 쪽을 쓰고 표시(high52_below_entry)를 돌려줌.
// 52주 고가가 없으면(빈 값) 2 ATR 쪽, 표시 없음.
func laneATarget(m Market, high52 string, fill, atr *big.Rat) (string, string) {
	up := roundHalfEven(add(fill, mul(targetATRMult, atr)), priceUnit[m])
	if high52 == "" {
		return fmtPrice(m, up), ""
	}
	h := roundHalfEven(mustRat(high52), priceUnit[m])
	if h.Cmp(fill) <= 0 {
		return fmtPrice(m, up), TradeReasonHigh52BelowEntry
	}
	return fmtPrice(m, minRat(h, up)), ""
}

// evalLaneA 는 레인 A 후보 전부의 그날 판정임(입력만 씀 — 계좌 상태와 무관).
func evalLaneA(c *dayCtx) []CandidateSignal {
	out := make([]CandidateSignal, 0, len(c.in.CandidatesA))
	for _, cand := range c.in.CandidatesA {
		sig := CandidateSignal{Lane: "A", Symbol: cand.Symbol, CloseSource: dailyCloseSource[c.in.Market]}
		sig.Reason = laneACheck(c, cand, &sig)
		sig.Pass = sig.Reason == ""
		out = append(out, sig)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Symbol < out[j].Symbol })
	return out
}

// laneACheck 는 후보 하나의 레인 A 판정 사유임("" = 통과).
// 순서(사람 결정 2026-12-07, W2a): 가격만으로 정해지는 검사 → 공시 입력 검사 → 점수 합 → US 실적 구간.
// 가격 탈락 후보는 공시를 받지 않으므로(D10 50) 공시 검사가 앞이면 사유가 input_missing 으로 가려짐 — 사람이 읽는 사유가 실제 탈락 이유가 되게 가격을 앞에 둠.
// 매수 여부는 순서와 무관함(어느 검사에 걸려도 통과 아님). 각 묶음 안의 순서 · 문턱 · 사유 문자열은 전과 같음.
func laneACheck(c *dayCtx, cand CandidateA, sig *CandidateSignal) string {
	s, why := c.seriesAt(cand.Symbol)
	if why != "" {
		return why
	}
	item7, inverse, h52, err := laneAItem7(s)
	if err != nil {
		return "history_short"
	}
	kind, both, err := laneAEntrySetup(s)
	if err != nil {
		return "history_short"
	}
	sig.Entry, sig.EntryBoth = kind, both
	if kind == "" {
		return "no_entry_setup"
	}
	chasing, err := laneAChasing(s)
	if err != nil {
		return "history_short"
	}
	if chasing {
		return "near_resistance"
	}
	// 가격을 통과한 후보의 논리 손절 판정 불가 표지(L1 — 사유와 따로 남김: 뒤의 공시 · 점수 · 실적 구간 검사에 가려진 후보도 리포트가 셈, D10 114 (나)).
	// 표지가 꺼진 단계(L1 전 기록 · 조립기 없는 입력)는 늘 false — signals.json 바이트가 L1 전과 같음.
	sig.LogicUnjudgeable = c.in.LaneALogicStop && cand.LogicStop == nil
	// 공시 문서를 읽을 수 없어서 빈 항목이면 그 표지가 사유(사람 결정 D10 71 — 「공시 없음」과 「서버 이상」을 가름). 시가총액 nil 은 공급 쪽 결측이라 언제나 input_missing.
	if cand.DisclosureGap != "" && cand.MarketCap != nil && (cand.Item2 == nil || cand.Item3 == nil || cand.Item4 == nil || cand.Item6 == nil || cand.Sector == nil) {
		return cand.DisclosureGap
	}
	items := []*int{cand.Item2, cand.Item3, cand.Item4, cand.Item6}
	for _, it := range items {
		if it == nil || *it < 0 || *it > laneAItemPointsMax {
			return "input_missing"
		}
	}
	if cand.Sector == nil || cand.MarketCap == nil {
		return "input_missing"
	}
	mcap, err := parseDecimal("market cap", *cand.MarketCap)
	if err != nil {
		return "input_invalid"
	}
	sig.mcap, sig.sector = mcap, *cand.Sector
	total := *cand.Item2 + *cand.Item3 + *cand.Item4 + *cand.Item6 + item7
	sig.Item7, sig.Total, sig.Inverse, sig.high52 = &item7, &total, inverse, h52
	if total < laneAPass {
		return "total_below_8"
	}
	if c.in.Market == MarketUS {
		switch {
		case cand.USEarningsWindow == nil:
			return "earnings_window_unknown"
		case *cand.USEarningsWindow:
			return "earnings_window_estimate" // 미보유 사유: 실적 추정 구간(design D5)
		}
	}
	// 논리 손절(L1 — 사람 결정 D10 114 ① 「레인 A 신규 매수도 논리 손절을 봅니다」). 맨 끝에 둬 logical_unjudgeable 가 「다른 조건은 다 통과했고
	// 이것 하나 때문에 못 삼」 을 뜻하게 하고, 앞 검사(특히 가격 선판정이 기대는 input_missing)를 가리지 않게 함. 표지가 꺼진 단계는 검사 없음(옛 기록 재계산 불변).
	if c.in.LaneALogicStop {
		switch {
		case cand.LogicStop == nil:
			return ReasonLogicalUnjudgeable // 판정 불가 — 사지 않음(통과로 흘리지 않음)
		case *cand.LogicStop != "":
			return "logic_stop" // 사유 있음 — 사지 않음(레인 B 신규 후보와 같은 글자)
		}
	}
	return ""
}

// laneACap 은 레인 A 의 총 노출 상한임: 국면 상한, US 는 ONEQ 가 200일선 위가 아니면(아래·판정 불가) 50% 이하.
// 「20일선 아래·200일선 위」 중립(사람 결정 5b)은 200일선 위라 50% 제한을 걸지 않음.
func laneACap(m Market, r RegimeResult) *big.Rat {
	cap := ratio(RegimeCap(r.Regime))
	if m == MarketUS && r.Regime != RegimeOffense && r.Code != CodeBelow20Above200 {
		cap = minRat(cap, usBelow200Cap)
	}
	return cap
}

// laneASignals 는 계좌 A 의 D 마감 신호 → D+1 주문임: 이평 매도, 국면 악화 축소, 역배열 2·3차, 신규 진입(하루 2건).
func (a *Account) laneASignals(c *dayCtx, sigs []CandidateSignal, log *DayLog) error {
	m := c.in.Market
	b, ok := a.book(m, c.marks)
	if !ok {
		// SignalPhase 가 보유·대기 종목의 일봉 없음을 먼저 거절하므로 닿지 않음 — 닿으면 축소·주문이 조용히 빠지지 않게 오류.
		return fmt.Errorf("a233: %s account %s: equity unavailable (a held symbol has no mark)", m, a.ID)
	}
	sells := a.takeSells(m)
	a.rejudgeCarried(c, sells, log) // 넘어온 정정 매도를 그날 새 매도와 합치기 전에 걷어냄(D10 108 3번 — 레인 B 와 같은 도우미)
	var buys []Order
	for _, p := range a.Positions {
		if p.Market != m {
			continue
		}
		// 논리 손절(L1 — 브리프 규칙 표 「보유 · 사유」): 사유가 있으면 D+1 시가 전량 정리, 그 종목의 나머지 판정은 건너뜀(laneBSignals 와 같은 모양 ·
		// 일봉 유무보다 앞). 판정 불가는 매도하지 않고 아래 역배열 추가 매수만 멈춤 — 20일선 · 60일선 매도 · 국면 축소는 그대로 돎.
		stop, unjudged := c.laneALogic(p.Symbol)
		if stop != "" {
			mergeSell(sells, m, p.Symbol, mustRat(p.Qty), "logic_stop:"+stop, c.in.Date)
			continue
		}
		s, why := c.seriesAt(p.Symbol)
		if why != "" {
			log.event(a, m, p.Symbol, EventSignalUnavailable, why, "")
			continue
		}
		qty := mustRat(p.Qty)
		last := s[len(s)-1]
		ma20, err20 := maClose(s, laneATargetBreakMA20Days)
		down60, err60 := cross(s, laneAMA60ExitMADays, false)
		surge, errV := volumeSurge(s)
		switch {
		case err20 == nil && p.TargetHit && last.close.Cmp(ma20) < 0:
			mergeSell(sells, m, p.Symbol, qty, "ma20_break", c.in.Date)
			continue
		case err60 == nil && errV == nil && down60 && surge:
			// 절반은 목표 1/2 와 같은 halfQty(D10 82 G3 · D10 83 「60일선 이탈 절반 축소도 같은 처리(1주면 전량)」) — 0 이면 전량, 사유로 구분.
			half, full := halfQty(qty)
			reason := "ma60_break_volume"
			if full {
				reason += ":" + TradeReasonHalfUnavailable
			}
			mergeSell(sells, m, p.Symbol, half, reason, c.in.Date)
			continue
		}
		if p.Inverse && (p.Tranche == 1 || p.Tranche == 2) {
			n := laneAInverseTranche2MADays
			if p.Tranche == 2 {
				n = laneAInverseTranche3MADays
			}
			switch up, err := cross(s, n, true); {
			case err != nil || !up:
			case unjudged:
				// 논리 손절 판정 불가(사람 원문 D10 114 ②): 차수 주문을 내지 않고 Tranche 도 그대로(단계 소비 없음) — 돌파가 맞은 회차에만 사유를 남김
				// (ATR 결측 때 레인 B 레그와 같은 규칙: EventLegBlocked). 다음 회차에 판정이 돌아오고 돌파가 다시 서면 같은 차수 주문.
				log.event(a, m, p.Symbol, EventLegBlocked, ReasonLogicalUnjudgeable, "")
			case c.unjudged:
				// 국면 판정 불가 날(사람 결정 2026-12-21 B1 「모르면 안 산다」 — 새 포지션만 막던 것을 역배열 2 · 3차로 넓힘): 위와 같은 규칙으로
				// 차수 주문 없음 · Tranche 그대로 · 돌파가 맞은 회차에만 사유. 논리 손절 판정 불가 가드 뒤에 둠(그 가드의 시험이 그 가드를 재게).
				log.event(a, m, p.Symbol, EventLegBlocked, ReasonRegimeUnavailable, "")
			default:
				buys = append(buys, Order{Market: m, Symbol: p.Symbol, Sector: p.Sector, Side: SideBuy, Kind: OrderEntry,
					Budget: fmtMoney(m, floorTo(mul(mul(stockMax, oneThird), b.equity), moneyUnit[m])), Tranche: p.Tranche + 1, SignalDate: c.in.Date})
			}
		}
	}
	// 국면 악화 회차의 정정 매도 · 상한 + 10%p 초과 알림(레인 B 와 같은 함수 — D10 105 (가)(나)). 사유 매도(이평 이탈 등)를 sells 에 넣은 뒤 부름.
	a.regimeCapCheck(c, b, sells, log)
	newCount := 0
	for _, sig := range sortedA(sigs) {
		if _, held := a.position(m, sig.Symbol); held || !sig.Pass {
			continue
		}
		if c.unjudged {
			log.event(a, m, sig.Symbol, EventNotHeld, ReasonRegimeUnavailable, "") // 데이터 결손 국면: 새 포지션 주문 없음
			continue
		}
		if st, ok := a.stopRecord(m, sig.Symbol); ok {
			if c.tradingDaysSince(st.Date) < reentryWaitDays || sig.Entry != EntryRecovery {
				log.event(a, m, sig.Symbol, EventNotHeld, "reentry_wait", "")
				continue
			}
		}
		// 진입 ATR = 신호일 D 의 ATR_eff = max(ATR14, 0.0266667 × D 종가)(D 종가까지 — 체결일 봉은 아직 없음, D10 83). 결측 · 3 × ATR_eff 가
		// D 종가의 25% 초과 · 손절선 0 이하면 주문 없음(D10 78 · 79 · 83).
		// 하루 2건 한도보다 앞에 둠 — 못 사는 후보가 한도를 차지하지 않게 함.
		s, why := c.seriesAt(sig.Symbol)
		var atr *big.Rat
		if why == "" { // 일봉이 없으면 그 사유(daily_missing 등)를 그대로 남김 — ATR 결측으로 잘못 세지 않게 함
			atr, why = entryATR(m, s)
		}
		if why != "" {
			log.event(a, m, sig.Symbol, EventNotHeld, why, "")
			continue
		}
		if newCount == newBuysPerDay {
			log.event(a, m, sig.Symbol, EventNotHeld, "daily_new_buy_limit", "")
			continue
		}
		newCount++
		frac := laneAFraction(m, *sig.Total, sig.Inverse)
		buys = append(buys, Order{Market: m, Symbol: sig.Symbol, Sector: sig.sector, Side: SideBuy, Kind: OrderEntry,
			Budget: fmtMoney(m, floorTo(mul(mul(stockMax, frac), b.equity), moneyUnit[m])), New: true, Tranche: 1,
			Inverse: sig.Inverse, High52: fmtPrice(m, roundHalfEven(sig.high52, priceUnit[m])), ATR: atr.RatString(), SignalDate: c.in.Date})
	}
	a.Orders = append(append(a.Orders, sortedSells(sells)...), buys...)
	return nil
}

// sortedA 는 하루 2건 우선순위: 점수 내림차순 → 시가총액 내림차순 → 종목 코드(결정적).
func sortedA(sigs []CandidateSignal) []CandidateSignal {
	out := append([]CandidateSignal(nil), sigs...)
	sort.SliceStable(out, func(i, j int) bool {
		if !out[i].Pass || !out[j].Pass {
			return out[i].Pass && !out[j].Pass
		}
		if *out[i].Total != *out[j].Total {
			return *out[i].Total > *out[j].Total
		}
		if c := out[i].mcap.Cmp(out[j].mcap); c != 0 {
			return c > 0
		}
		return out[i].Symbol < out[j].Symbol
	})
	return out
}

// reduceTo 는 국면이 악화된 날 총 노출을 새 상한까지 줄이는 D+1 시가 매도를 정함(세 계좌 공통 — regimeCapCheck 가 부름).
// 이미 잡힌 사유 매도 수량을 먼저 줄인 몫으로 세고(사람 D10 82 G2 「그 종목을 먼저 팔아 초과분을 줄인다. 초과분이 그 매도로 해소되면 추가 정정은
// 하지 않는다」), 남으면 전일 종가 평가액(평가 가격 × 보유 수량) 큰 종목부터, 같으면 종목코드 순(사람 D10 105 세부 — 옛 「손실 큰 순」 을 바꿈).
// 수량은 넘는 만큼을 정정 전용 단위(reduceQtyUnit)로 올림하되 남은 보유를 넘지 않음. 올림 전 필요 수량을 주문에 실어 체결 기록이 더 판 몫을 남김.
// 사유 매도액과 추가 축소액(전날 종가 평가)을 돌려줌.
func (a *Account) reduceTo(c *dayCtx, b book, cap *big.Rat, sells map[string]*Order) (*big.Rat, *big.Rat) {
	m := c.in.Market
	type item struct {
		p   Position
		val *big.Rat // 전일 종가 평가액
		px  *big.Rat
	}
	var items []item
	after := new(big.Rat).Set(b.exposure)
	reasonSells, reduce := new(big.Rat), new(big.Rat)
	for _, p := range a.Positions {
		if p.Market != m {
			continue
		}
		px := c.marks[p.Symbol]
		if o, ok := sells[p.Symbol]; ok {
			v := mul(minRat(mustRat(o.Qty), mustRat(p.Qty)), px)
			after.Sub(after, v)
			reasonSells.Add(reasonSells, v)
		}
		items = append(items, item{p: p, val: mul(mustRat(p.Qty), px), px: px})
	}
	sort.SliceStable(items, func(i, j int) bool {
		if c := items[i].val.Cmp(items[j].val); c != 0 {
			return c > 0
		}
		return items[i].p.Symbol < items[j].p.Symbol
	})
	target := mul(cap, b.equity)
	for _, it := range items {
		if after.Cmp(target) <= 0 {
			break
		}
		held := mustRat(it.p.Qty)
		already := new(big.Rat)
		if o, ok := sells[it.p.Symbol]; ok {
			already = minRat(mustRat(o.Qty), held)
		}
		left := sub(held, already)
		if left.Sign() == 0 {
			continue
		}
		raw := quo(sub(after, target), it.px) // 올림 전 필요 수량
		need := minRat(left, ceilTo(raw, reduceQtyUnit[m]))
		swallowed := sells[it.p.Symbol] // 있으면 정정 주문이 삼키는 사유 매도(nil 이면 칸 없음)
		mergeSell(sells, m, it.p.Symbol, add(already, need), "regime_reduce", c.in.Date)
		// already + need > already 라 mergeSell 이 이 종목 주문을 새 정정 주문으로 바꿨음 — 거기에 올림 전 필요 수량(사유 매도분 포함)을 실음.
		// 삼킨 사유 매도 원래 주문도 실음 — 넘어온 정정 주문을 지울 때 그대로 되살림(D10 108 3번 「사유 매도는 지금대로 넘긴다」).
		sells[it.p.Symbol].ReduceNeed, sells[it.p.Symbol].Swallowed = add(already, raw).RatString(), swallowed
		after.Sub(after, mul(need, it.px))
		reduce.Add(reduce, mul(need, it.px))
	}
	return reasonSells, reduce
}
