package main

import (
	"fmt"
	"math/big"
	"slices"
	"sort"
)

// account_day.go 는 계좌 하루 전진임(사람 결정 2a, 2026-12-07). 하루를 두 단계 순수 함수로 나눔:
//   - FillPhase(체결 단계): 그날 체결 전부 — 배당, 보유 종목의 손절·익절·시가 매도, 전날 신호의 매수(신규·레그·물타기·차수)와
//     매수 뒤 청산을 계좌별 정규장 분봉 한 타임라인으로 계산(사람 결정 2026-12-07 셋째, design D4). D 일봉은 쓰지 않음.
//   - SignalPhase(신호 단계): 닫힌 일봉으로 국면·후보·다음 날 주문만 정함 — 체결을 만들지 않음.
// 체결 단계 없이 신호 단계를 부르면 거부함(순서 강제). US 는 AdvanceDay 로 두 단계를 한 번에 이음.
// 두 함수 모두 (전날 상태, 그날 입력, 체결 seam) → (새 상태, 기록)이고 시각·파일·네트워크를 읽지 않음.

// dayCtx 는 신호 단계 한 번의 공통 계산(입력에서만 나옴)임.
type dayCtx struct {
	in         DayInput
	series     map[string][]dayBar // D 이하 봉
	closeD     map[string]*big.Rat // D 일 종가(D 봉이 있는 종목만)
	marks      map[string]*big.Rat // D 이하 마지막 종가 — 신호 단계 평가 가격(거래정지 등으로 D 봉이 없는 보유 종목도 평가해 다른 종목 매도를 막지 않음)
	regime     RegimeResult        // D 마감 국면
	worsened   bool                // 마지막으로 판정된 국면보다 한 단계 이상 악화
	unjudged   bool                // 데이터 결손(낡은 봉·200봉 미만·지수 봉 구멍 등)으로 판정 불가 — 악화로 세지 않고 새 포지션·보유 종목 추가 매수를 만들지 않음(매도는 그대로, D10 144 (사))
	prevRegime string              // 악화 비교의 기준(마지막으로 판정된 국면, 없으면 "")
	prevCode   string              // 마지막으로 판정된 국면의 코드 — 이전 상한(accountCap, US 레인 A 는 코드로 갈림)을 다시 내려고 실음(D10 108 2번)
	invalid    map[string]string   // 일봉 해석 실패 종목 → 오류 문구(비보유·대기 주문 없는 종목만 여기 남음, SignalPhase 가 확인)
}

var regimeRank = map[string]int{RegimeOffense: 0, RegimeNeutral: 1, RegimeDefense: 2}

// seriesAt 은 D 봉까지 있는 일봉 이력을 돌려주거나 판정 불가 사유를 돌려줌.
func (c *dayCtx) seriesAt(symbol string) ([]dayBar, string) {
	if _, bad := c.invalid[symbol]; bad {
		return nil, "daily_invalid"
	}
	s, ok := c.series[symbol]
	if !ok {
		return nil, "daily_missing"
	}
	if len(s) == 0 || s[len(s)-1].date != c.in.Date {
		return nil, "daily_bar_missing"
	}
	return s, ""
}

// tradingDaysSince 는 date 뒤로 D 까지 지난 거래일 수임.
func (c *dayCtx) tradingDaysSince(date string) int {
	n := 0
	for _, d := range c.in.TradingDays {
		if d > date && d <= c.in.Date {
			n++
		}
	}
	return n
}

func (c *dayCtx) candB(symbol string) CandidateB {
	for _, cand := range c.in.CandidatesB {
		if cand.Symbol == symbol {
			return cand
		}
	}
	return CandidateB{Symbol: symbol}
}

func (l *DayLog) event(a *Account, m Market, symbol, kind, reason, detail string) {
	id := ""
	if a != nil {
		id = a.ID
		if kind == EventHeld || kind == EventExitUnavailable {
			a.count(m, reason)
		}
	}
	l.Events = append(l.Events, Event{Account: id, Market: m, Symbol: symbol, Kind: kind, Reason: reason, Detail: detail})
}

func (l *DayLog) trade(a *Account, ts ...Trade) {
	if len(ts) > 0 {
		l.Trades[a.ID] = append(l.Trades[a.ID], ts...)
	}
}

// symbols 는 시장 m 에서 계좌가 보유하거나 대기 주문을 둔 종목임.
func (a Account) symbols(m Market) []string {
	var out []string
	for _, p := range a.Positions {
		if p.Market == m {
			out = append(out, p.Symbol)
		}
	}
	for _, o := range a.Orders {
		if o.Market == m {
			out = append(out, o.Symbol)
		}
	}
	return out
}

// takeSells 는 시장 m 의 대기 매도 주문을 계좌에서 꺼내 종목별로 돌려줌(신호 단계가 새 매도와 합친 뒤 다시 넣음).
func (a *Account) takeSells(m Market) map[string]*Order {
	out := map[string]*Order{}
	keep := a.Orders[:0]
	for _, o := range a.Orders {
		if o.Market == m && o.Side == SideSell {
			o := o
			out[o.Symbol] = &o
			continue
		}
		keep = append(keep, o)
	}
	a.Orders = keep
	return out
}

// mergeSell 은 종목 하나의 시가 매도를 합침 — 수량이 큰 쪽(전량 > 절반)을 남김.
func mergeSell(sells map[string]*Order, m Market, symbol string, qty *big.Rat, reason, date string) {
	if o, ok := sells[symbol]; ok && mustRat(o.Qty).Cmp(qty) >= 0 {
		return
	}
	sells[symbol] = &Order{Market: m, Symbol: symbol, Side: SideSell, Kind: OrderOpen, Qty: fmtQty(m, qty), Reason: reason, SignalDate: date}
}

func sortedSells(sells map[string]*Order) []Order {
	out := make([]Order, 0, len(sells))
	for _, o := range sells {
		out = append(out, *o)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Symbol < out[j].Symbol })
	return out
}

func (a *Account) stopRecord(m Market, symbol string) (StopRecord, bool) {
	for i := len(a.Stops) - 1; i >= 0; i-- {
		if a.Stops[i].Market == m && a.Stops[i].Symbol == symbol {
			return a.Stops[i], true
		}
	}
	return StopRecord{}, false
}

func (a *Account) dropStops(m Market, symbol string) {
	keep := a.Stops[:0]
	for _, s := range a.Stops {
		if s.Market != m || s.Symbol != symbol {
			keep = append(keep, s)
		}
	}
	a.Stops = keep
}

// checkDayInput 은 두 단계 공통 입력 확인임: 시장·날짜 형식, D 가 거래일 목록에 있음, 배당 중복 없음(현금을 두 번 더함).
// 체결 입력의 시장·날짜 대조는 체결 단계가 함. 후보 중복은 신호 단계만 봄(checkCandidates) — 체결 단계가 쓰지 않는 입력 때문에
// 그날 손절을 멈추지 않게 함.
func checkDayInput(in DayInput) error {
	if _, ok := markets[in.Market]; !ok {
		return fmt.Errorf("a233: unknown market %q", in.Market)
	}
	if err := checkDay(in.Date); err != nil {
		return err
	}
	if !slices.Contains(in.TradingDays, in.Date) {
		return fmt.Errorf("a233: %s %s is not in the trading-day list", in.Market, in.Date)
	}
	seen := map[string]bool{}
	dup := func(key string) error {
		if seen[key] {
			return fmt.Errorf("a233: duplicate day input %s", key)
		}
		seen[key] = true
		return nil
	}
	for _, d := range in.Dividends {
		if err := dup("dividend " + d.Symbol + " " + d.ExDate); err != nil {
			return err
		}
	}
	return nil
}

// checkCandidates 는 후보 중복을 거절함(같은 종목 두 줄이면 하루 신규 2건을 두 번 쓰고 진입일 청산을 두 번 잼).
func checkCandidates(in DayInput) error {
	var keys []string
	for _, c := range in.CandidatesA {
		keys = append(keys, "candidate A "+c.Symbol)
	}
	for _, c := range in.CandidatesB {
		keys = append(keys, "candidate B "+c.Symbol)
	}
	seen := map[string]bool{}
	for _, key := range keys {
		if seen[key] {
			return fmt.Errorf("a233: duplicate day input %s", key)
		}
		seen[key] = true
	}
	return nil
}

// prevTradingDay 는 거래일 목록에서 day 바로 앞 거래일임(없으면 "").
func prevTradingDay(days []string, day string) string {
	prev := ""
	for _, d := range days {
		if d < day && d > prev {
			prev = d
		}
	}
	return prev
}

// FillPhase 는 체결 단계임(KR 15:45 회차, design D4 — 사람 결정 2026-12-07 둘째): 그날 일어나는 체결 전부를 냄 —
// 장 시작 보유 종목의 배당·대기 시가 매도·장중 손절/익절과, 전날 신호가 낸 매수. D 일 일봉은 쓰지 않음(15:45 에는 KR 일봉이 안 닫힘):
// 평가 가격은 D−1 종가. 분봉을 못 받은 보유 종목은 그날 청산 판정 불가로 기록하고 시가 매도는 다음 거래일로 넘김.
func FillPhase(prev Ledger, in DayInput, fills Fills) (Ledger, DayLog, error) {
	if err := CheckRecords(prev, DayLog{}); err != nil {
		return Ledger{}, DayLog{}, err
	}
	if err := checkDayInput(in); err != nil {
		return Ledger{}, DayLog{}, err
	}
	if err := fills.Matches(in.Market, in.Date); err != nil {
		return Ledger{}, DayLog{}, err
	}
	m := in.Market
	pr := prev.Progress[m]
	// 하루도 건너뛰지 않음: 직전 진행일이 D 바로 앞 거래일이어야 함(빠진 날의 손절·배당이 조용히 사라지지 않게, design D8 순서대로 메우기).
	if pr.Date != "" && (pr.Stage != StageDone || prevTradingDay(in.TradingDays, in.Date) != pr.Date) {
		return Ledger{}, DayLog{}, fmt.Errorf("a233: %s fill phase for %s needs the previous trading day done (progress %s %q)", m, in.Date, pr.Date, pr.Stage)
	}
	marks, err := fillMarks(prev, in)
	if err != nil {
		return Ledger{}, DayLog{}, err
	}
	next, err := cloneLedger(prev)
	if err != nil {
		return Ledger{}, DayLog{}, err
	}
	log := DayLog{Trades: map[string][]Trade{}, Events: []Event{}}
	idx, err := fills.IndexGap()
	if err != nil {
		return Ledger{}, DayLog{}, err
	}
	c := &dayCtx{in: in}
	for i := range next.Accounts {
		a := &next.Accounts[i]
		if err := a.applyDividends(in, &log); err != nil {
			return Ledger{}, DayLog{}, err
		}
		if err := a.fillDay(c, fills, marks, pr.Regime, idx, &log); err != nil {
			return Ledger{}, DayLog{}, err
		}
	}
	next.Progress[m] = MarketProgress{Date: in.Date, Stage: StageFills, Regime: pr.Regime, LastJudged: pr.LastJudged}
	if err := CheckRecords(next, log); err != nil {
		return Ledger{}, DayLog{}, err
	}
	return next, log, nil
}

// fillMarks 는 체결 단계의 평가 가격(D−1 이하 마지막 종가)임. 어느 계좌든 보유하거나 대기 주문을 둔 종목만 해석하고,
// D 일 이후 봉은 해석 전에 버림(체결 단계 결과가 D 봉 유무와 무관하게 함). 그 종목들의 일봉 결함은 하드 오류.
func fillMarks(l Ledger, in DayInput) (map[string]*big.Rat, error) {
	mi := markets[in.Market]
	marks := map[string]*big.Rat{}
	for _, a := range l.Accounts {
		for _, sym := range a.symbols(in.Market) {
			if _, done := marks[sym]; done {
				continue
			}
			var keep []DailyBar
			for _, b := range in.Daily[sym] {
				d, err := dailyDate(mi, b.Timestamp)
				if err != nil {
					return nil, fmt.Errorf("a233: daily %s: %w", sym, err)
				}
				if d < in.Date {
					keep = append(keep, b)
				}
			}
			s, err := parseSeries(in.Market, keep)
			if err != nil {
				return nil, fmt.Errorf("a233: daily %s: %w", sym, err)
			}
			// 보유·대기 종목의 평가 가격이 없으면 상한·현금 확인이 조용히 빠지므로 단계를 멈춤(일봉 없음도 결함).
			n := len(s)
			if n == 0 {
				return nil, fmt.Errorf("a233: %s fill phase for %s: daily %s has no bar before the day (held or pending)", in.Market, in.Date, sym)
			}
			marks[sym] = s[n-1].close
		}
	}
	return marks, nil
}

// SignalPhase 는 신호 단계임(KR 20:30 회차): 닫힌 일봉으로 국면·후보·다음 날 주문만 계산하고 체결은 만들지 않음.
// 체결 단계를 마친 같은 날에만 돌아감.
func SignalPhase(prev Ledger, in DayInput) (Ledger, DayLog, error) {
	if err := CheckRecords(prev, DayLog{}); err != nil {
		return Ledger{}, DayLog{}, err
	}
	if err := checkDayInput(in); err != nil {
		return Ledger{}, DayLog{}, err
	}
	m := in.Market
	pr := prev.Progress[m]
	if pr.Date != in.Date || pr.Stage != StageFills {
		return Ledger{}, DayLog{}, fmt.Errorf("a233: %s signal phase for %s needs its fill phase first (progress %s %q)", m, in.Date, pr.Date, pr.Stage)
	}
	if err := checkCandidates(in); err != nil {
		return Ledger{}, DayLog{}, err
	}
	if m == MarketUS && len(in.CandidatesB) > 0 {
		return Ledger{}, DayLog{}, fmt.Errorf("a233: lane B is KR only, got %d US candidates", len(in.CandidatesB))
	}
	c, err := newDayCtx(in, pr.LastJudged)
	if err != nil {
		return Ledger{}, DayLog{}, err
	}
	// 보유 종목·대기 주문 종목의 일봉 결함(해석 실패·봉 없음)은 평가·상한을 조용히 틀리게 하므로 단계 전체를 멈춤.
	for _, a := range prev.Accounts {
		for _, sym := range a.symbols(m) {
			if msg, bad := c.invalid[sym]; bad {
				return Ledger{}, DayLog{}, fmt.Errorf("a233: %s", msg)
			}
			if len(c.series[sym]) == 0 {
				return Ledger{}, DayLog{}, fmt.Errorf("a233: %s signal phase for %s: daily %s has no bar up to the day (held or pending)", m, in.Date, sym)
			}
		}
	}
	next, err := cloneLedger(prev)
	if err != nil {
		return Ledger{}, DayLog{}, err
	}
	log := DayLog{Trades: map[string][]Trade{}, Events: []Event{}}
	bad := make([]string, 0, len(c.invalid))
	for sym := range c.invalid {
		bad = append(bad, sym)
	}
	sort.Strings(bad)
	for _, sym := range bad {
		log.event(nil, m, sym, EventSignalUnavailable, "daily_invalid", c.invalid[sym])
	}
	sigsA := evalLaneA(c)
	sigsB := evalLaneB(c)
	for i := range next.Accounts {
		a := &next.Accounts[i]
		switch {
		case a.ID == AccountA:
			err = a.laneASignals(c, sigsA, &log)
		case m == MarketKR:
			err = a.laneBSignals(c, sigsB, &log)
		}
		if err != nil {
			return Ledger{}, DayLog{}, err
		}
	}
	log.Signals = append(sigsA, sigsB...)
	lastJudged := pr.LastJudged
	if !c.unjudged {
		lastJudged = c.regime
	}
	next.Progress[m] = MarketProgress{Date: in.Date, Stage: StageDone, Regime: c.regime, LastJudged: lastJudged}
	if err := CheckRecords(next, log); err != nil {
		return Ledger{}, DayLog{}, err
	}
	return next, log, nil
}

// AdvanceDay 는 체결 단계와 신호 단계를 차례로 적용함(US 하루, 또는 시험).
func AdvanceDay(prev Ledger, in DayInput, fills Fills) (Ledger, DayLog, error) {
	mid, l1, err := FillPhase(prev, in, fills)
	if err != nil {
		return Ledger{}, DayLog{}, err
	}
	out, l2, err := SignalPhase(mid, in)
	if err != nil {
		return Ledger{}, DayLog{}, err
	}
	l1.merge(l2)
	return out, l1, nil
}

// newDayCtx 는 일봉을 해석하고 D 마감 국면을 판정함. 악화는 마지막으로 판정된 국면(lastJudged)과 비교함 —
// 데이터 결손 판정 불가일은 악화로 세지 않고 기준도 바꾸지 않음(사람 결정 2026-12-07 셋째, design D7).
func newDayCtx(in DayInput, lastJudged RegimeResult) (*dayCtx, error) {
	c := &dayCtx{in: in, series: map[string][]dayBar{}, closeD: map[string]*big.Rat{}, marks: map[string]*big.Rat{}, invalid: map[string]string{}}
	for sym, bars := range in.Daily {
		s, err := parseSeries(in.Market, bars)
		if err != nil {
			// 종목 하나의 결함은 그 종목만 판정 불가 — 보유·대기 주문 종목이면 SignalPhase 가 하드 오류로 바꿈.
			c.invalid[sym] = fmt.Sprintf("daily %s: %v", sym, err)
			continue
		}
		s = upTo(s, in.Date)
		c.series[sym] = s
		if n := len(s); n > 0 {
			c.marks[sym] = s[n-1].close
			if s[n-1].date == in.Date {
				c.closeD[sym] = s[n-1].close
			}
		}
	}
	r, err := RegimeAt(in.Market, in.IndexDaily, in.Date, in.TradingDays, in.CalendarCheckedFrom, in.CalendarWindowGaps)
	if err != nil {
		return nil, err
	}
	c.regime, c.prevRegime, c.prevCode = r, lastJudged.Regime, lastJudged.Code
	c.unjudged = regimeUnjudged(r.Code)
	if !c.unjudged && lastJudged.Regime != "" {
		c.worsened = regimeRank[r.Regime] > regimeRank[lastJudged.Regime]
	}
	return c, nil
}

// fillDay 는 한 계좌의 그날 체결 전부를 정규장 분봉 이름표 시간 순서로 한 번에 계산함(design D4, 사람 결정 2026-12-07 둘째).
// 계좌의 관련 종목(보유 ∪ 대기 매수 ∪ 대기 매도) 체결 봉을 이름표 순으로 합쳐 돌고, 같은 이름표 안은 고정 순서:
// ① 손절(전 종목) → ② 매도(시가 매도 · A 목표 절반 · B 단계 익절) → ③ 매수(신규 · 레그 · 물타기 · 차수), 각 칸 안은 종목 코드 오름차순.
// 그래서 어떤 이름표의 매수 상한·현금 확인은 앞선 체결과 같은 이름표의 ①·② 까지만 반영하고(뒤의 매도 현금을 쓰지 않음),
// 매수한 봉에서는 그 매수분의 손절·익절을 재지 않음(다음 봉부터 잼 — 손절은 진입 때 저장한 손절선, B 분할 매도 단계만 새 평단 기준). 체결 없는 분에는 체결을 만들지 않음.
func (a *Account) fillDay(c *dayCtx, fills Fills, marks map[string]*big.Rat, capRegime RegimeResult, idx GapResult, log *DayLog) error {
	m := c.in.Market
	sells := a.takeSells(m)
	var buys []Order
	keep := a.Orders[:0]
	for _, o := range a.Orders {
		if o.Market == m && o.Side == SideBuy {
			buys = append(buys, o)
			continue
		}
		keep = append(keep, o)
	}
	a.Orders = keep
	held := map[string]bool{}
	for _, p := range a.Positions {
		if p.Market == m {
			held[p.Symbol] = true
		}
	}
	// 종목별 정규장 체결 봉(이름표 분 → 봉)과 첫 체결 봉(시가 매도 자리).
	symSet := map[string]bool{}
	for sym := range held {
		symSet[sym] = true
	}
	for sym := range sells {
		symSet[sym] = true
	}
	for _, o := range buys {
		symSet[o.Symbol] = true
	}
	syms := make([]string, 0, len(symSet))
	for sym := range symSet {
		syms = append(syms, sym)
	}
	sort.Strings(syms)
	at := map[string]map[int]minuteBar{}
	bad := map[string]map[int]bool{} // 값 결함 봉 자리(체결 0 — 보유 종목은 손절을 못 잰 구간)
	first := map[string]int{}
	unavailable := map[string]string{}
	minSet := map[int]bool{}
	for _, sym := range syms {
		bars, why, err := fills.Bars(sym, "")
		if err != nil {
			return err
		}
		if why != "" {
			unavailable[sym] = why
			if held[sym] {
				log.event(a, m, sym, EventExitUnavailable, why, "")
				a.markStopUnjudged(m, sym) // 그날 통째로 못 잼 → 다음 거래일 첫 유효 봉에서 지연 손절 판정
			}
			continue
		}
		at[sym], bad[sym] = map[int]minuteBar{}, map[int]bool{}
		nBad, firstBad := 0, ""
		for _, b := range bars {
			minSet[b.min] = true
			if b.bad != nil {
				if nBad == 0 {
					firstBad = b.label()
				}
				nBad++
				bad[sym][b.min] = true
				continue
			}
			at[sym][b.min] = b
			if _, ok := first[sym]; !ok {
				first[sym] = b.min // 시가 매도는 첫 「유효」 체결 봉에서
			}
		}
		if nBad > 0 {
			log.event(a, m, sym, EventMinuteInvalid, "", fmt.Sprintf("dropped=%d first=%s", nBad, firstBad))
		}
		if _, ok := first[sym]; !ok {
			if o, ok := sells[sym]; ok && held[sym] {
				log.event(a, m, sym, EventHeld, "open_sell_no_trade_bar", o.Reason)
			}
		}
	}
	// 매수 주문의 체결 후보(이름표·가격)는 체결 seam 으로 구함. 못 채우면 그날 소멸(이월 없음).
	type pendingBuy struct {
		o      Order
		out    Outcome
		factor *big.Rat
		min    int
	}
	var pend []pendingBuy
	for _, o := range buys {
		factor := ratio("1")
		var out Outcome
		var err error
		if o.Kind == OrderEntry {
			out, factor, err = a.entryWithGap(m, o.Symbol, fills, idx, log)
		} else {
			out, err = fills.Limit(o.Symbol, o.Limit)
		}
		if err != nil {
			return err
		}
		if out.Status != StatusFilled {
			if out.Reason == "" {
				out.Reason = out.Status
			}
			log.event(a, m, o.Symbol, EventHeld, out.Reason, "")
			continue
		}
		mn, err := clockMinute("fill label", out.Label)
		if err != nil {
			return err
		}
		pend = append(pend, pendingBuy{o: o, out: out, factor: factor, min: mn})
		minSet[mn] = true
	}
	sort.SliceStable(pend, func(i, j int) bool { return pend[i].o.Symbol < pend[j].o.Symbol })
	mins := make([]int, 0, len(minSet))
	for mn := range minSet {
		mins = append(mins, mn)
	}
	sort.Ints(mins)
	for _, mn := range mins {
		// ① 손절(전 종목). 결함 봉은 체결 0 이고 보유 중이면 「못 잰 구간」으로 표시함.
		for _, sym := range syms {
			if bad[sym][mn] {
				a.markStopUnjudged(m, sym)
				continue
			}
			bar, ok := at[sym][mn]
			if !ok {
				continue
			}
			if _, h := a.position(m, sym); !h {
				continue
			}
			t, hit, err := a.stopAt(m, sym, bar, c.in.Date)
			if err != nil {
				return err
			}
			if hit {
				log.trade(a, t)
			}
		}
		// ② 매도: 그 종목 첫 체결 봉의 시가 매도, 그다음 익절
		for _, sym := range syms {
			bar, ok := at[sym][mn]
			if !ok {
				continue
			}
			if _, h := a.position(m, sym); !h {
				continue
			}
			if o, ok := sells[sym]; ok && first[sym] == mn {
				t, err := a.sellFill(m, sym, mustRat(o.Qty), bar.raw.Open, TradeOpenSell, o.Reason, bar.label())
				if err != nil {
					return err
				}
				t.RoundUpExtra = roundUpExtra(*o, t) // 정정 매도가 올림으로 더 판 몫(V4, D10 106) — 다른 매도는 ""
				log.trade(a, t)
				delete(sells, sym)
				if _, h := a.position(m, sym); !h {
					continue
				}
			}
			ts, err := a.takeProfitAt(m, sym, bar, log)
			if err != nil {
				return err
			}
			log.trade(a, ts...)
		}
		// ③ 매수
		for _, pb := range pend {
			if pb.min != mn {
				continue
			}
			if _, h := a.position(m, pb.o.Symbol); !pb.o.New && !h {
				log.event(a, m, pb.o.Symbol, EventHeld, "position_closed", "")
				continue
			}
			bought, err := a.placeBuy(c, pb.o, pb.out, pb.factor, marks, capRegime, log)
			if err != nil {
				return err
			}
			if bought && pb.o.New {
				a.dropStops(m, pb.o.Symbol)
				if why := unavailable[pb.o.Symbol]; why != "" {
					log.event(a, m, pb.o.Symbol, EventExitUnavailable, why, "") // 신규 진입분의 진입 뒤 청산 판정 불가
					a.markStopUnjudged(m, pb.o.Symbol)
				}
			}
		}
	}
	// 그날 결함 봉이 있었던 보유 종목이 그 뒤 유효 봉 없이 장을 마치면(표시가 안 풀린 채 남음) 손절을 끝내 못 잰 것 — 사람이 보게 사건 하나를 남김
	// (외부 리뷰 1번 「가」, D10 125). 유효 봉이 뒤따랐으면 stopAt 이 표시를 풀었으므로 사건 없음. 그날 분봉이 통째로 없는 종목은 bad 가 비어
	// 위(why)의 exit_unavailable 로만 셈. 표시 자체는 그대로 원장에 남아 다음 거래일 첫 유효 봉에서 지연 손절.
	for _, sym := range syms {
		if i, h := a.position(m, sym); h && a.Positions[i].StopUnjudged && len(bad[sym]) > 0 {
			log.event(a, m, sym, EventExitUnavailable, ReasonBarMalformedNoValidBar, "")
		}
	}
	for sym := range sells {
		if _, h := a.position(m, sym); !h {
			delete(sells, sym) // 손절 등으로 이미 닫힌 종목의 시가 매도는 지움
		}
	}
	carried := sortedSells(sells)
	for _, o := range carried {
		// 체결 못 하고 다음 거래일로 넘어가는 정정 매도만 기록함(사람 D10 108 3번 「원래 회차를 carried_over …로 남겨라」) — 사유 매도는 기록 0 · 행동 그대로.
		if o.Reason == EventRegimeReduce {
			log.event(a, m, o.Symbol, EventCarriedOver, EventRegimeReduce, fmt.Sprintf("signal_date=%s qty=%s", o.SignalDate, o.Qty))
		}
	}
	a.Orders = append(a.Orders, carried...)
	return nil
}

// markStopUnjudged 는 보유 중인 종목에 「손절을 못 잰 구간」 표시를 남김(보유가 아니면 아무것도 안 함).
func (a *Account) markStopUnjudged(m Market, symbol string) {
	if i, ok := a.position(m, symbol); ok {
		a.Positions[i].StopUnjudged = true
	}
}

// 레인 A 진입 갭 문턱(v4 — 경계 포함 ≤). rules 파일 laneA.entry 의 index_gap_block_at · index_gap_halve_at · stock_gap_halve_at 을 받침
// (R1 이 함수 안 리터럴을 이름 있는 선언으로 뽑음 — 값 · 비교 방향 불변, 덤프가 이 선언을 읽음).
var (
	indexGapBlockAt = ratio("-0.04") // 지수 시가 대비 등락이 이 값 이하면 매수 없음(gap_index_down_4pct)
	indexGapHalveAt = ratio("-0.03") // 지수 등락이 이 값 이하면 예산 절반
	stockGapHalveAt = ratio("-0.02") // 종목 시가 대비 진입가 등락이 이 값 이하면 예산 절반(두 절반이 겹치면 1/4)
	// laneAEntryGapHalveFactor 는 갭 「절반」 조건 하나가 예산에 곱하는 배율임(둘이 겹치면 두 번 곱해 1/4 — 사람 표 행 45, R1m 이 식 안 숫자를 이름으로 뽑음).
	laneAEntryGapHalveFactor = ratio("0.5")
)

// entryWithGap 은 레인 A 진입가와 갭 조건(지수 -3% 절반·-4% 매수 없음, 종목 -2% 절반)을 적용한 예산 배율임.
// 갭을 판정할 수 없으면 조건을 적용하지 않고 「판정 불가 — 갭 조건 미적용」을 기록함. 두 절반 조건은 각각 적용(겹치면 1/4).
func (a *Account) entryWithGap(m Market, symbol string, fills Fills, idx GapResult, log *DayLog) (Outcome, *big.Rat, error) {
	factor := ratio("1")
	half := laneAEntryGapHalveFactor
	if idx.Status == StatusOK {
		chg, err := gapChange(idx.Open, idx.Current)
		if err != nil {
			return Outcome{}, nil, err
		}
		switch {
		case chg.Cmp(indexGapBlockAt) <= 0:
			return Outcome{Status: StatusHeld, Reason: "gap_index_down_4pct"}, factor, nil
		case chg.Cmp(indexGapHalveAt) <= 0:
			factor = mul(factor, half)
		}
	} else {
		log.event(a, m, symbol, EventGapNotApplied, "index:"+idx.Reason, DetailGapNotApplied)
	}
	out, err := fills.Entry(symbol)
	if err != nil || out.Status != StatusFilled {
		return out, factor, err
	}
	open, err := fills.StockOpen(symbol)
	if err != nil {
		return Outcome{}, nil, err
	}
	if open.Status != StatusOK {
		log.event(a, m, symbol, EventGapNotApplied, "stock:"+open.Reason, DetailGapNotApplied)
		return out, factor, nil
	}
	chg, err := gapChange(open.Price, out.Price)
	if err != nil {
		return Outcome{}, nil, err
	}
	if chg.Cmp(stockGapHalveAt) <= 0 {
		factor = mul(factor, half)
	}
	return out, factor, nil
}

// placeBuy 는 체결가가 정해진 매수의 수량을 지금 장부(그 이름표까지의 체결 반영) 기준 상한 안에서 정하고 장부에 넣음.
// 수량 = 예산 ÷ 체결가 내림, 넘치면 줄이고 사유를 남김. 물타기는 고정 수량이라 상한을 넘으면 하지 않음. 산 여부를 돌려줌.
func (a *Account) placeBuy(c *dayCtx, o Order, out Outcome, factor *big.Rat, marks map[string]*big.Rat, sigRegime RegimeResult, log *DayLog) (bool, error) {
	m := c.in.Market
	// 새 포지션을 여는 매수의 체결가 기준 손절선이 0 이하면 그 주문만 안 삼(장부 그대로 · 주문은 소비) — 단계를 오류로 멈추면 같은 입력 ·
	// 같은 주문이 다음 실행도 멈춰 그 시장을 영구히 세우기 때문(Manager V2 검토). ATR 해석 실패는 openPosition 의 방어선 오류로 남김.
	if _, held := a.position(m, o.Symbol); o.New && !held {
		if atr, err := parseATR("order atr", o.ATR); err == nil {
			if _, ok := stopLine(m, mustRat(out.Price), atr); !ok {
				log.event(a, m, o.Symbol, EventNotHeld, ReasonStopNotPositive, "")
				return false, nil
			}
		}
	}
	b, ok := a.book(m, marks)
	if !ok {
		log.event(a, m, o.Symbol, EventHeld, "equity_unavailable", "")
		return false, nil
	}
	capRatio := accountCap(a.ID, m, sigRegime) // 정정 매도 · 알림과 같은 상한(V4 — 한 곳에서 나옴)
	// 구멍 하향(r1j — D10 137 (라) · D10 138 (가)): 신호 날 국면의 k 가 3 ~ 9 면 체결 때 매수 상한만 사다리 한 칸 아래(정정 매도 · 알림 · 악화 비교는 하향 전 그대로).
	// 하향된 상한이 매수를 줄이거나 막았으면 binding 을 gap_regime_cap 으로, 하향 전 / 후 상한과 k 를 detail 에 남김(셀 수 있게).
	gapNote := ""
	if k := sigRegime.IndexGapCount; gapDowngrade(k) {
		if low := gapCapDown(capRatio); low.Cmp(capRatio) != 0 {
			gapNote = fmt.Sprintf("cap=%s→%s k=%d", capRatio.FloatString(2), low.FloatString(2), k)
			capRatio = low
		}
	}
	var legCap *big.Rat
	if o.Leg > 0 {
		legCap = legCapRatio
	}
	cash := a.cash(m)
	room, binding, err := buyRoom(m, b, cash, o.Sector, o.Symbol, capRatio, legCap)
	if err != nil {
		return false, err
	}
	if gapNote != "" && binding == "regime_cap" {
		binding = "gap_regime_cap"
	} else {
		gapNote = ""
	}
	price := mustRat(out.Price)
	unit := qtyUnit[m]
	var qty, want *big.Rat
	if o.AveragingTranche > 0 {
		qty = mustRat(o.Qty)
		if roundTo(mul(price, qty), moneyUnit[m]).Cmp(room) > 0 {
			log.event(a, m, o.Symbol, EventHeld, "averaging_"+binding, gapNote)
			return false, nil
		}
	} else {
		budget := mul(mustRat(o.Budget), factor)
		want = floorTo(quo(budget, price), unit)
		qty = floorTo(quo(minRat(budget, room), price), unit)
	}
	// 반올림한 실제 금액·수수료로 현금 20% 바닥을 다시 확인함(수량 단위씩 줄임).
	var fee *big.Rat
	for qty.Sign() > 0 {
		fits, f, err := fitsCash(m, b, cash, roundTo(mul(price, qty), moneyUnit[m]))
		if err != nil {
			return false, err
		}
		if fits {
			fee = f
			break
		}
		if o.AveragingTranche > 0 {
			log.event(a, m, o.Symbol, EventHeld, "averaging_cash_floor", "")
			return false, nil
		}
		qty = sub(qty, unit)
	}
	if qty.Sign() <= 0 {
		log.event(a, m, o.Symbol, EventHeld, "qty_zero:"+binding, gapNote)
		return false, nil
	}
	// 줄인 기록은 현금 바닥 재확인 뒤 최종 수량으로 남김(재확인이 더 줄일 수 있음).
	if want != nil && qty.Cmp(want) < 0 {
		detail := fmt.Sprintf("%s→%s", fmtQty(m, want), fmtQty(m, qty))
		if gapNote != "" {
			detail += " " + gapNote
		}
		log.event(a, m, o.Symbol, EventBuyReduced, binding, detail)
	}
	t, err := a.buyFill(o, c.in.Date, out.Price, out.Label, qty, fee)
	if err != nil {
		return false, err
	}
	log.trade(a, t)
	return true, nil
}
