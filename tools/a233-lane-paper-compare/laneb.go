package main

import (
	"fmt"
	"math/big"
	"sort"
	"time"
)

// laneb.go 는 레인 B(가치 공식)의 가격 규칙임(proposal 「레인 B 규칙」, design D6, tasks 3.5). KR 전용.
// 적정가·상승여력·재무 필터·논리 손절은 입력(CandidateB)이고, 여기서는 차트 조건·레그·물타기·재진입을 계산함.

var (
	laneBBuy        = ratio("0.5")  // 상승여력 50% 이상만 매수
	laneBReady      = ratio("0.3")  // 30~50% 는 「준비」 기록만
	legDiscount     = ratio("0.98") // 정규 레그 지정가 = 관측 종가 × 0.98
	legBudget       = ratio("0.1")  // 정규 레그 하나 = 총자산 10%(3레그 합 30%)
	legCapRatio     = ratio("0.3")  // 정규 레그 합계(종목 평가액) 30% 이하
	maxLegs         = 3
	avgATRMult      = ratio("1.5")  // 물타기 발동가 = 직전 매수 체결가 − 1.5 × ATR_eff(ATR14 하한 0.0266667 × D 종가, 1원 반올림), 종가 ≤ 발동가면 발동(D10 77 · 78 · 83)
	atrWindow       = 14            // ATR14 = TR(전일 종가 기준) 최근 14개 단순평균(D10 77 · 78 §5 — Wilder 아님)
	avgPrice        = ratio("0.99") // 물타기 지정가 = 종가 × 0.99
	avgPriceDefense = ratio("0.98") // 국면 방어면 × 0.98
	avgQtyRatio     = ratio("0.03") // 물타기 수량 = 직전 차수 수량 × 0.03 을 1주 단위 올림(양수의 올림이라 최소 1주, D10 77 · 78 §1)
	chartRatioLow   = ratio("2")    // 1~2년 주봉 최고 ÷ 최저 2~3배
	chartRatioHigh  = ratio("3")
	sidewaysMax     = ratio("0.25") // 26주 주봉 종가 범위 ≤ 25%
	chartMinWeeks   = 52            // 「1~2년」: 최소 52주, 최대 104주
	chartMaxWeeks   = 104
	sidewaysWeeks   = 26
	reentryDays     = 14 // 손절 2주 뒤(달력 일)
)

// laneBReentryBottomWeeks 는 재진입 주봉 바닥 확인에 드는 주봉 수임(앞 4주 + 최근 2주 — 사람 표 행 26, R1m 이 식 안 숫자를 이름으로 뽑음).
const laneBReentryBottomWeeks = 6

// laneBReentryBottomRecentWeeks 는 재진입 주봉 바닥 확인의 「최근 주」 수임(최근 2주 저가가 그 앞 주들의 최저 이상 — 사람 표 행 26, R1m2-B 가 뽑음 · D10 120).
// 한 값이 두 자리(앞 창의 끝 · 최근 창의 시작)를 받침. 앞 창의 시작(= 창 − 1)은 숫자가 아니라 식 bottomWeeksAfterOldest 로 냄 — 입력 검증의 위 경계와 같은 식(로트 C2).
const laneBReentryBottomRecentWeeks = 2

// laneBChart 는 차트 조건(모두 참이어야 매수)이고 실패 사유를 돌려줌. s 는 D 이하 봉.
func laneBChart(s []dayBar) string {
	w := weeks(s)
	if len(w) < chartMinWeeks {
		return "history_short"
	}
	span := w[max(0, len(w)-chartMaxWeeks):]
	hi, lo := span[0].high, span[0].low
	for _, p := range span[1:] {
		if p.high.Cmp(hi) > 0 {
			hi = p.high
		}
		if p.low.Cmp(lo) < 0 {
			lo = p.low
		}
	}
	if lo.Sign() == 0 {
		return "chart_range_ratio"
	}
	if r := quo(hi, lo); r.Cmp(chartRatioLow) < 0 || r.Cmp(chartRatioHigh) > 0 {
		return "chart_range_ratio"
	}
	recent := w[len(w)-sidewaysWeeks:]
	cmax, cmin := recent[0].close, recent[0].close
	for _, p := range recent[1:] {
		if p.close.Cmp(cmax) > 0 {
			cmax = p.close
		}
		if p.close.Cmp(cmin) < 0 {
			cmin = p.close
		}
	}
	if quo(sub(cmax, cmin), cmin).Cmp(sidewaysMax) > 0 {
		return "chart_not_sideways"
	}
	if s[len(s)-1].close.Cmp(quo(add(cmax, cmin), ratio("2"))) > 0 {
		return "chart_above_mid"
	}
	return ""
}

// weeklyBottom 은 재진입의 주봉 바닥 확인임: 최근 2주 주봉 저가가 그 앞 4주 최저가 이상(창 6 · 최근 2 상수로 weeklyBottomOf 를 부름).
func weeklyBottom(s []dayBar) bool {
	return weeklyBottomOf(s, laneBReentryBottomWeeks, laneBReentryBottomRecentWeeks)
}

// bottomWeeksAfterOldest 는 바닥 창 window 주에서 맨 앞 기준 주를 뺀 주 수(window − 1)임 — 같은 뜻이 두 곳에 따로 살지 않게 두 자리가 이 식 하나를 읽음:
// weeklyBottomOf 의 앞 창 시작(뒤에서 window − 1 번째 주)과 입력 검증 checkBottomRecentWeeks 의 「최근 주」 위 경계(넘으면 앞 창을 자르는 범위가 뒤집혀 panic).
func bottomWeeksAfterOldest(window int) int { return window - 1 }

// weeklyBottomOf 는 창 window 주 · 최근 recent 주로 본 주봉 바닥 확인임(창 · 최근 주를 인자로 받음 — 시험이 창 6 · 7 · 8 을 넣어 봄).
// 기준 = 창 안 맨 앞 주(뒤에서 window 번째)와 앞 창(뒤에서 window − 1 번째 ~ recent + 1 번째)의 최저 저가, 최근 recent 주 저가가 모두 기준 이상이면 참.
// recent 는 2 ~ window − 1 이어야 함 — 명령 시작의 rulesCheck 가 지금 상수를 확인함.
func weeklyBottomOf(s []dayBar, window, recent int) bool {
	w := weeks(s)
	if len(w) < window {
		return false
	}
	prior := w[len(w)-window]
	low := prior.low
	for _, p := range w[len(w)-bottomWeeksAfterOldest(window) : len(w)-recent] {
		if p.low.Cmp(low) < 0 {
			low = p.low
		}
	}
	for _, p := range w[len(w)-recent:] {
		if p.low.Cmp(low) < 0 {
			return false
		}
	}
	return true
}

// evalLaneB 는 레인 B 후보 전부의 그날 판정임(입력만 씀 — B 와 B-noavg 가 같은 값을 받음).
func evalLaneB(c *dayCtx) []CandidateSignal {
	out := make([]CandidateSignal, 0, len(c.in.CandidatesB))
	for _, cand := range c.in.CandidatesB {
		sig := CandidateSignal{Lane: "B", Symbol: cand.Symbol, CloseSource: dailyCloseSource[c.in.Market]}
		sig.Reason = laneBCheck(c, cand, &sig)
		sig.Pass = sig.Reason == ""
		out = append(out, sig)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Symbol < out[j].Symbol })
	return out
}

// laneBCheck 는 후보 하나의 레인 B 판정 사유임("" = 통과).
// 순서(사람 결정 D10 70): 가격만으로 정해지는 검사(일봉 이력 → 차트 조건) → 공시 입력 검사(결측 · 표지 · 논리 손절 · 재무 필터 · 상승여력).
// 가격 탈락 후보는 공시를 받지 않으므로(D10 50) 공시 검사가 앞이면 사유가 input_missing 으로 가려짐 — 사람이 읽는 사유가 실제 탈락 이유가 되게 가격을 앞에 둠.
// 공시 검사는 가격 탈락이어도 돌림 — 신호 기록의 부가 필드(upside · ready · 시총 · 업종)를 순서 변경 전과 같게 채우려고(D10 70 Manager 기본값, 측정 w3a-laneb-order-ab).
// 매수 여부는 순서와 무관함(어느 검사에 걸려도 통과 아님). 각 묶음 안의 순서 · 문턱 · 사유 문자열은 전과 같음.
func laneBCheck(c *dayCtx, cand CandidateB, sig *CandidateSignal) string {
	s, price := c.seriesAt(cand.Symbol)
	if price == "" {
		price = laneBChart(s)
	}
	disc := laneBDisclosure(cand, sig)
	if price != "" {
		return price
	}
	return disc
}

// laneBDisclosure 는 레인 B 의 공시 입력 검사 사유임("" = 통과). 입력이 다 있으면 신호 기록의 부가 필드를 채움.
func laneBDisclosure(cand CandidateB, sig *CandidateSignal) string {
	// 공시 문서를 읽을 수 없어서 빈 필드면 그 표지가 사유(사람 결정 D10 71 · 72 — 「공시 없음」과 「서버 이상」을 가름). 시가총액 nil 은 공급 쪽 결측이라 언제나 input_missing.
	if cand.DisclosureGap != "" && cand.MarketCap != nil && (cand.Sector == nil || cand.Upside == nil || cand.FilterPass == nil || cand.LogicStop == nil) {
		return cand.DisclosureGap
	}
	if cand.Sector == nil || cand.MarketCap == nil || cand.Upside == nil || cand.FilterPass == nil || cand.LogicStop == nil {
		return "input_missing"
	}
	mcap, err := parseDecimal("market cap", *cand.MarketCap)
	if err != nil {
		return "input_invalid"
	}
	up, err := parseSigned("upside", *cand.Upside)
	if err != nil {
		return "input_invalid"
	}
	sig.mcap, sig.upside, sig.sector, sig.Upside = mcap, up, *cand.Sector, *cand.Upside
	switch {
	case *cand.LogicStop != "":
		return "logic_stop"
	case !*cand.FilterPass:
		return "filter_failed"
	case up.Cmp(laneBBuy) < 0:
		sig.Ready = up.Cmp(laneBReady) >= 0
		return "upside_below_50"
	}
	return ""
}

// laneBPriceScreen 은 공시를 받기 전 가격만으로 정해지는 레인 B 사유임("" = 가격 통과). 호출자는 W3b 공시 조립기(이 로트에서는 시험만 부름).
// 판정 함수를 공시 필드 nil 로 그대로 부름 — 같은 가격 함수 · 같은 순서이고, 가격을 통과하면 공시 검사가 input_missing 을 냄(laneAPriceScreen 과 같은 모양).
func laneBPriceScreen(c *dayCtx, sym string) string {
	if why := laneBCheck(c, CandidateB{Symbol: sym}, &CandidateSignal{}); why != "input_missing" {
		return why
	}
	return ""
}

// laneBSignals 는 계좌 B·B-noavg 의 D 마감 신호 → D+1 주문임: 논리 손절 정리, 물타기(B 만), 정규 레그 2·3, 신규 레그 1(하루 2건).
// 두 계좌는 같은 sigs·입력을 받고 물타기 단계에서만 갈림.
func (a *Account) laneBSignals(c *dayCtx, sigs []CandidateSignal, log *DayLog) error {
	m := c.in.Market
	b, ok := a.book(m, c.marks)
	if !ok {
		// SignalPhase 가 보유·대기 종목의 일봉 없음을 먼저 거절하므로 닿지 않음 — 닿으면 축소·주문이 조용히 빠지지 않게 오류.
		return fmt.Errorf("a233: %s account %s: equity unavailable (a held symbol has no mark)", m, a.ID)
	}
	pass := map[string]bool{}
	for _, sig := range sigs {
		pass[sig.Symbol] = sig.Pass
	}
	inputs := map[string]CandidateB{}
	for _, cand := range c.in.CandidatesB {
		inputs[cand.Symbol] = cand
	}
	sells := a.takeSells(m)
	a.rejudgeCarried(c, sells, log) // 넘어온 정정 매도를 그날 새 매도와 합치기 전에 걷어냄(D10 108 3번 — 레인 A 와 같은 도우미)
	var buys []Order
	for _, p := range a.Positions {
		if p.Market != m {
			continue
		}
		cand := inputs[p.Symbol]
		if cand.LogicStop != nil && *cand.LogicStop != "" {
			mergeSell(sells, m, p.Symbol, mustRat(p.Qty), "logic_stop:"+*cand.LogicStop, c.in.Date)
			continue
		}
		s, why := c.seriesAt(p.Symbol)
		if why != "" {
			log.event(a, m, p.Symbol, EventSignalUnavailable, why, "")
			continue
		}
		closeD := s[len(s)-1].close
		legDue := p.Legs < maxLegs && isoWeek(c.in.Date) > isoWeek(p.LastLegDate) && closeD.Cmp(mustRat(p.LastLegPrice)) >= 0 && pass[p.Symbol]
		if atr, why := usableATR14(s); why != "" {
			// ATR 결측: 물타기 조건을 잴 수 없어 주문 없음(0 으로 채우지 않음, D10 77). 사유는 B 만 남김 — B-noavg 는 물타기 단계 자체가 없음.
			// ATR 정확히 0(창 안 봉이 전부 평탄 — 거래정지 · 데이터 결함)도 결측과 같은 길임: 하한으로 채우면 데이터 오류가 주문이 됨(D10 85 V3 결정 3,
			// entryATR 과 같은 판정 usableATR14). 0 도 결측 — 사유는 atr_zero 로 구분(봉 부족은 atr_unavailable, 회신 2026-12-10 16:40 1절).
			if a.ID == AccountB {
				log.event(a, m, p.Symbol, EventAveragingBlocked, why, "")
			}
			// 결측이면 레그 2 · 3 주문도 안 냄(사람 회신 2026-12-10 2절 「새 주문을 하나도 만들지 않는다 — 레그 2·3 포함」, 옛 D10 78 Manager 기본값을 바꿈).
			// 그 회차만 건너뜀 — Legs · 직전 레그가 · 일을 안 바꾸므로 ATR 이 돌아온 회차에 같은 레그가 같은 조건으로 다시 섬(단계 소비 없음).
			// 건너뜀은 레그 조건이 맞았을 때만 두 계좌 같게 남김(안 나간 레그 주문 수를 세게).
			if legDue {
				log.event(a, m, p.Symbol, EventLegBlocked, why, "")
			}
			continue
		} else if trig := roundHalfEven(sub(mustRat(p.LastBuyPrice), mul(avgATRMult, effATR(atr, closeD))), priceUnit[m]); trig.Cmp(mustRat(p.LastBuyPrice)) >= 0 {
			// 발동가의 ATR 은 ATR_eff = max(ATR14, 0.0266667 × D 종가)(D10 83 — 진입 ATR 과 같은 하한, 0 < ATR < 하한 만 하한으로 채움 · 0 은 위 결측 갈래).
			// 발동가가 직전 매수 체결가보다 낮지 않음(하한 뒤에는 1.5 × ATR_eff 가 맞춤으로 0 인 아주 싼 종목) — 하락 없이 물타기가 나므로
			// 조건을 보지 않음(D10 82 (아) G7). 사유는 B 만 남기고 레그 판정은 이어서 봄(결측이 아님 — 두 계좌 같게).
			if a.ID == AccountB {
				log.event(a, m, p.Symbol, EventAveragingBlocked, ReasonAvgTriggerNotBelow, "")
			}
		} else if closeD.Cmp(trig) <= 0 && c.unjudged {
			// 국면 판정 불가 날: 물타기 주문 없음(사람 결정 2026-12-21 B1 — 새 포지션만 막던 것을 추가 매수 전부로 넓힘). 단계 소비 없음(Tranches 그대로).
			// 사유는 B 만(B-noavg 는 물타기 단계 자체가 없음), 조건이 닿은 회차에만. 레그 판정으로 내려가지 않음 — 판정된 날의 물타기 갈래와 같음.
			if a.ID == AccountB {
				log.event(a, m, p.Symbol, EventAveragingBlocked, ReasonRegimeUnavailable, "")
			}
			continue
		} else if closeD.Cmp(trig) <= 0 {
			// 발동가 = 직전 매수 체결가 − 1.5 × 당일 ATR_eff 를 가격 단위로 반올림(0.5 는 짝수 쪽 — 사람 시험값 142,896), 경계 포함(D10 77 · 78 · 83).
			// 1.5 × ATR 이 직전 매수가보다 크면 발동가가 음수라 반올림이 틀릴 수 있으나 종가는 언제나 양수(parsePrice)라 발동하지 않음 — 결과는 같음.
			if o, ok := a.averaging(c, p, closeD, log); ok {
				buys = append(buys, o)
			}
			continue
		}
		if legDue && c.unjudged {
			// 국면 판정 불가 날: 레그 2 · 3 주문 없음(사람 결정 2026-12-21 B1). Legs · 직전 레그가 · 일을 안 바꿈 — 판정이 돌아온 회차에 같은 레그가 다시 섬.
			log.event(a, m, p.Symbol, EventLegBlocked, ReasonRegimeUnavailable, "")
		} else if legDue {
			buys = append(buys, Order{Market: m, Symbol: p.Symbol, Sector: p.Sector, Side: SideBuy, Kind: OrderLimit,
				Budget: fmtMoney(m, floorTo(mul(legBudget, b.equity), moneyUnit[m])), Limit: fmtPrice(m, floorTo(mul(closeD, legDiscount), priceUnit[m])),
				Leg: p.Legs + 1, SignalDate: c.in.Date})
		}
	}
	// 국면 악화 회차의 정정 매도 · 상한 + 10%p 초과 알림 — 레인 A 와 같은 함수(사람 D10 82 G2 「모든 계좌」 · D10 105 (가)(나)).
	// 논리 손절 정리(위 mergeSell)와 이월된 시가 매도를 sells 에 넣은 뒤 부름 — 그 매도가 먼저 세어짐.
	a.regimeCapCheck(c, b, sells, log)
	newCount := 0
	for _, sig := range sortedB(sigs) {
		if _, held := a.position(m, sig.Symbol); held || !sig.Pass {
			continue
		}
		if c.unjudged {
			log.event(a, m, sig.Symbol, EventNotHeld, ReasonRegimeUnavailable, "") // 데이터 결손 국면: 새 포지션 주문 없음
			continue
		}
		if c.worsened {
			log.event(a, m, sig.Symbol, EventNotHeld, "regime_worsened", "")
			continue
		}
		if st, ok := a.stopRecord(m, sig.Symbol); ok {
			s, _ := c.seriesAt(sig.Symbol)
			if !daysAfter(st.Date, c.in.Date, reentryDays) || !weeklyBottom(s) {
				log.event(a, m, sig.Symbol, EventNotHeld, "reentry_wait", "")
				continue
			}
		}
		// 진입 ATR = 신호일 D 의 ATR_eff(하한 0.0266667 × D 종가, D10 83) — 결측 · 25% 상한 초과 · 손절선 0 이하면 레그 1 주문 없음
		// (D10 78 · 79 · 83, B · B-noavg 같게). 하루 2건 한도보다 앞.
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
		closeD := c.closeD[sig.Symbol]
		buys = append(buys, Order{Market: m, Symbol: sig.Symbol, Sector: sig.sector, Side: SideBuy, Kind: OrderLimit,
			Budget: fmtMoney(m, floorTo(mul(legBudget, b.equity), moneyUnit[m])), Limit: fmtPrice(m, floorTo(mul(closeD, legDiscount), priceUnit[m])),
			New: true, Leg: 1, ATR: atr.RatString(), SignalDate: c.in.Date})
	}
	a.Orders = append(append(a.Orders, sortedSells(sells)...), buys...)
	return nil
}

// averaging 은 물타기 조건(종가 ≤ 발동가)이 닿은 보유 종목의 물타기 주문을 만듦(B 만). 3차를 마쳤으면 averaging_exhausted, 논리 손절 판정 불가면 금지.
// 수량 = 직전 차수 수량 × 0.03 올림(D10 77 · 78 — 옛 「× 1.03」 보다 약 30배 작음), 지정가 = 종가 × 0.99(방어 × 0.98) 내림.
// B-noavg 는 이 단계를 건너뜀(기록도 남기지 않음 — 두 계좌의 차이가 물타기 규칙의 효과만 되게 함).
func (a *Account) averaging(c *dayCtx, p Position, closeD *big.Rat, log *DayLog) (Order, bool) {
	if a.ID != AccountB {
		return Order{}, false
	}
	m := c.in.Market
	switch cand := c.candB(p.Symbol); {
	case p.Tranches >= maxAveraging:
		log.event(a, m, p.Symbol, EventAveragingExhausted, "", "")
		return Order{}, false
	case cand.LogicStop == nil:
		log.event(a, m, p.Symbol, EventAveragingBlocked, "logic_stop_unknown", "")
		return Order{}, false
	}
	disc := avgPrice
	if c.regime.Regime == RegimeDefense {
		disc = avgPriceDefense
	}
	return Order{Market: m, Symbol: p.Symbol, Sector: p.Sector, Side: SideBuy, Kind: OrderLimit,
		Qty:   fmtQty(m, ceilTo(mul(mustRat(p.LastBuyQty), avgQtyRatio), qtyUnit[m])),
		Limit: fmtPrice(m, floorTo(mul(closeD, disc), priceUnit[m])), AveragingTranche: p.Tranches + 1, SignalDate: c.in.Date}, true
}

// sortedB 는 하루 2건 우선순위: 상승여력 내림차순 → 시가총액 내림차순 → 종목 코드(결정적).
func sortedB(sigs []CandidateSignal) []CandidateSignal {
	out := append([]CandidateSignal(nil), sigs...)
	sort.SliceStable(out, func(i, j int) bool {
		if !out[i].Pass || !out[j].Pass {
			return out[i].Pass && !out[j].Pass
		}
		if c := out[i].upside.Cmp(out[j].upside); c != 0 {
			return c > 0
		}
		if c := out[i].mcap.Cmp(out[j].mcap); c != 0 {
			return c > 0
		}
		return out[i].Symbol < out[j].Symbol
	})
	return out
}

// daysAfter 는 to 가 from 보다 n 달력 일 이상 뒤인지 봄.
func daysAfter(from, to string, n int) bool {
	f, err1 := time.Parse("2006-01-02", from)
	t, err2 := time.Parse("2006-01-02", to)
	return err1 == nil && err2 == nil && !t.Before(f.AddDate(0, 0, n))
}
