package main

import (
	"fmt"
	"math/big"
	"slices"
	"sort"
)

// account_day.go 는 계좌 하루 전진임(사람 결정 2a, 2026-12-07). 하루를 두 단계 순수 함수로 나눔:
//   - ExitPhase(KR 15:45 회차): 장 시작 보유 종목의 배당·시가 매도·장중 손절/익절(정규장 분봉 시간 순서).
//   - EntryPhase(KR 20:30 회차): 전날 신호의 진입 체결(그날 09:35 분봉), 신규 진입분의 진입일 청산, 닫힌 일봉으로 국면·후보·다음 날 주문.
// 청산 단계 없이 진입·신호 단계를 부르면 거부함(순서 강제). US 는 AdvanceDay 로 두 단계를 한 번에 이음.
// 두 함수 모두 (전날 상태, 그날 입력, 체결 seam) → (새 상태, 기록)이고 시각·파일·네트워크를 읽지 않음.

// dayCtx 는 진입·신호 단계 한 번의 공통 계산(입력에서만 나옴)임.
type dayCtx struct {
	in       DayInput
	series   map[string][]dayBar // D 이하 봉
	closeD   map[string]*big.Rat // D 일 종가(D 봉이 있는 종목만)
	marks    map[string]*big.Rat // D 이하 마지막 종가 — 신호 단계 평가 가격(거래정지 등으로 D 봉이 없는 보유 종목도 평가해 다른 종목 매도를 막지 않음)
	regime   RegimeResult        // D 마감 국면
	worsened bool                // 직전 신호일 국면보다 한 단계 이상 악화
	invalid  map[string]string   // 일봉 해석 실패 종목 → 오류 문구(비보유·대기 주문 없는 종목만 여기 남음, EntryPhase 가 확인)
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

// checkDayInput 은 두 단계 공통 입력 확인임: 시장·날짜 형식, D 가 거래일 목록에 있음, 체결 입력이 같은 시장·날짜임,
// 배당 중복 없음(현금을 두 번 더함). 후보 중복은 진입·신호 단계만 봄(checkCandidates) — 청산 단계가 쓰지 않는 입력 때문에
// 그날 손절을 멈추지 않게 함.
func checkDayInput(in DayInput, fills Fills) error {
	if _, ok := markets[in.Market]; !ok {
		return fmt.Errorf("a233: unknown market %q", in.Market)
	}
	if err := checkDay(in.Date); err != nil {
		return err
	}
	if !slices.Contains(in.TradingDays, in.Date) {
		return fmt.Errorf("a233: %s %s is not in the trading-day list", in.Market, in.Date)
	}
	if err := fills.Matches(in.Market, in.Date); err != nil {
		return err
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

// ExitPhase 는 청산 단계임: 그날 장 시작 보유 종목의 배당, 대기 시가 매도(정규장 첫 체결 분봉 시가), 장중 손절·익절.
// 분봉을 못 받은 종목은 그날 청산 판정 불가로 기록하고 시가 매도는 다음 거래일로 넘김(청산 의무라 소멸시키지 않음).
func ExitPhase(prev Ledger, in DayInput, fills Fills) (Ledger, DayLog, error) {
	if err := CheckRecords(prev, DayLog{}); err != nil {
		return Ledger{}, DayLog{}, err
	}
	if err := checkDayInput(in, fills); err != nil {
		return Ledger{}, DayLog{}, err
	}
	m := in.Market
	pr := prev.Progress[m]
	// 하루도 건너뛰지 않음: 직전 진행일이 D 바로 앞 거래일이어야 함(빠진 날의 손절·배당이 조용히 사라지지 않게, design D8 순서대로 메우기).
	if pr.Date != "" && (pr.Stage != StageDone || prevTradingDay(in.TradingDays, in.Date) != pr.Date) {
		return Ledger{}, DayLog{}, fmt.Errorf("a233: %s exit phase for %s needs the previous trading day done (progress %s %q)", m, in.Date, pr.Date, pr.Stage)
	}
	next, err := cloneLedger(prev)
	if err != nil {
		return Ledger{}, DayLog{}, err
	}
	log := DayLog{Trades: map[string][]Trade{}, Events: []Event{}}
	for i := range next.Accounts {
		a := &next.Accounts[i]
		if err := a.applyDividends(in, &log); err != nil {
			return Ledger{}, DayLog{}, err
		}
		sells := a.takeSells(m)
		var symbols []string
		for _, p := range a.Positions {
			if p.Market == m {
				symbols = append(symbols, p.Symbol)
			}
		}
		for _, sym := range symbols {
			bars, why, err := fills.Bars(sym, "")
			if err != nil {
				return Ledger{}, DayLog{}, err
			}
			if why != "" {
				log.event(a, m, sym, EventExitUnavailable, why, "")
				continue
			}
			if o, ok := sells[sym]; ok {
				if len(bars) == 0 {
					log.event(a, m, sym, EventHeld, "open_sell_no_trade_bar", o.Reason)
					continue
				}
				t, err := a.sellFill(m, sym, mustRat(o.Qty), bars[0].raw.Open, TradeOpenSell, o.Reason, bars[0].label())
				if err != nil {
					return Ledger{}, DayLog{}, err
				}
				log.trade(a, t)
				delete(sells, sym)
			}
			ts, err := a.exitOverBars(m, sym, bars, in.Date)
			if err != nil {
				return Ledger{}, DayLog{}, err
			}
			log.trade(a, ts...)
		}
		for sym := range sells {
			if _, held := a.position(m, sym); !held {
				delete(sells, sym) // 손절 등으로 이미 닫힌 종목의 시가 매도는 지움
			}
		}
		a.Orders = append(a.Orders, sortedSells(sells)...)
	}
	next.Progress[m] = MarketProgress{Date: in.Date, Stage: StageExits, Regime: pr.Regime}
	if err := CheckRecords(next, log); err != nil {
		return Ledger{}, DayLog{}, err
	}
	return next, log, nil
}

// EntryPhase 는 진입·신호 단계임. 청산 단계를 마친 같은 날에만 돌아감.
func EntryPhase(prev Ledger, in DayInput, fills Fills) (Ledger, DayLog, error) {
	if err := CheckRecords(prev, DayLog{}); err != nil {
		return Ledger{}, DayLog{}, err
	}
	if err := checkDayInput(in, fills); err != nil {
		return Ledger{}, DayLog{}, err
	}
	m := in.Market
	pr := prev.Progress[m]
	if pr.Date != in.Date || pr.Stage != StageExits {
		return Ledger{}, DayLog{}, fmt.Errorf("a233: %s entry phase for %s needs its exit phase first (progress %s %q)", m, in.Date, pr.Date, pr.Stage)
	}
	if err := checkCandidates(in); err != nil {
		return Ledger{}, DayLog{}, err
	}
	if m == MarketUS && len(in.CandidatesB) > 0 {
		return Ledger{}, DayLog{}, fmt.Errorf("a233: lane B is KR only, got %d US candidates", len(in.CandidatesB))
	}
	c, marks, err := newDayCtx(in, pr.Regime)
	if err != nil {
		return Ledger{}, DayLog{}, err
	}
	// 보유 종목·대기 주문 종목의 일봉 결함은 평가·체결 상한을 조용히 틀리게 하므로 단계 전체를 멈춤.
	for _, a := range prev.Accounts {
		for _, sym := range a.symbols(m) {
			if msg, bad := c.invalid[sym]; bad {
				return Ledger{}, DayLog{}, fmt.Errorf("a233: %s", msg)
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
	idx, err := fills.IndexGap()
	if err != nil {
		return Ledger{}, DayLog{}, err
	}
	for i := range next.Accounts {
		if err := next.Accounts[i].fillBuys(c, fills, marks, pr.Regime, idx, &log); err != nil {
			return Ledger{}, DayLog{}, err
		}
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
	next.Progress[m] = MarketProgress{Date: in.Date, Stage: StageDone, Regime: c.regime}
	if err := CheckRecords(next, log); err != nil {
		return Ledger{}, DayLog{}, err
	}
	return next, log, nil
}

// AdvanceDay 는 청산 단계와 진입·신호 단계를 차례로 적용함(US 하루, 또는 시험).
func AdvanceDay(prev Ledger, in DayInput, fills Fills) (Ledger, DayLog, error) {
	mid, l1, err := ExitPhase(prev, in, fills)
	if err != nil {
		return Ledger{}, DayLog{}, err
	}
	out, l2, err := EntryPhase(mid, in, fills)
	if err != nil {
		return Ledger{}, DayLog{}, err
	}
	l1.merge(l2)
	return out, l1, nil
}

// newDayCtx 는 일봉을 해석하고 D 마감 국면을 판정함. marks 는 D 전 마지막 종가(D 장중 체결 시점의 평가 가격).
func newDayCtx(in DayInput, prevRegime RegimeResult) (*dayCtx, map[string]*big.Rat, error) {
	c := &dayCtx{in: in, series: map[string][]dayBar{}, closeD: map[string]*big.Rat{}, marks: map[string]*big.Rat{}, invalid: map[string]string{}}
	marks := map[string]*big.Rat{}
	for sym, bars := range in.Daily {
		s, err := parseSeries(in.Market, bars)
		if err != nil {
			// 종목 하나의 결함은 그 종목만 판정 불가 — 보유·대기 주문 종목이면 EntryPhase 가 하드 오류로 바꿈.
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
		if b := before(s, in.Date); len(b) > 0 {
			marks[sym] = b[len(b)-1].close
		}
	}
	r, err := RegimeAt(in.Market, in.IndexDaily, in.Date, in.TradingDays)
	if err != nil {
		return nil, nil, err
	}
	c.regime = r
	if prevRegime.Regime != "" {
		c.worsened = regimeRank[r.Regime] > regimeRank[prevRegime.Regime]
	}
	return c, marks, nil
}

// fillBuys 는 전날 신호의 매수 주문을 그날 체결함(이월 없음 — 못 채우면 소멸하고 다음 날 신호를 다시 계산).
// 수량 = 예산 ÷ 체결가 내림. 체결 시점에 현금 20%·국면·종목·레그 상한을 다시 확인해 넘치면 줄이고 사유를 남김.
// 물타기는 고정 수량이라 상한을 넘으면 하지 않음(spec 「넘기게 하는 물타기는 하지 않아야 한다」).
func (a *Account) fillBuys(c *dayCtx, fills Fills, marks map[string]*big.Rat, sigRegime RegimeResult, idx GapResult, log *DayLog) error {
	m := c.in.Market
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
	for _, o := range buys {
		if _, held := a.position(m, o.Symbol); !o.New && !held {
			log.event(a, m, o.Symbol, EventHeld, "position_closed", "")
			continue
		}
		factor := ratio("1")
		var out Outcome
		var err error
		if o.Kind == OrderEntry {
			if out, factor, err = a.entryWithGap(m, o.Symbol, fills, idx, log); err != nil {
				return err
			}
		} else if out, err = fills.Limit(o.Symbol, o.Limit); err != nil {
			return err
		}
		if out.Status != StatusFilled {
			if out.Reason == "" {
				out.Reason = out.Status
			}
			log.event(a, m, o.Symbol, EventHeld, out.Reason, "")
			continue
		}
		if err := a.placeBuy(c, o, out, factor, marks, sigRegime, fills, log); err != nil {
			return err
		}
	}
	return nil
}

// entryWithGap 은 레인 A 진입가와 갭 조건(지수 -3% 절반·-4% 매수 없음, 종목 -2% 절반)을 적용한 예산 배율임.
// 갭을 판정할 수 없으면 조건을 적용하지 않고 「판정 불가 — 갭 조건 미적용」을 기록함. 두 절반 조건은 각각 적용(겹치면 1/4).
func (a *Account) entryWithGap(m Market, symbol string, fills Fills, idx GapResult, log *DayLog) (Outcome, *big.Rat, error) {
	factor := ratio("1")
	half := ratio("0.5")
	if idx.Status == StatusOK {
		chg, err := gapChange(idx.Open, idx.Current)
		if err != nil {
			return Outcome{}, nil, err
		}
		switch {
		case chg.Cmp(ratio("-0.04")) <= 0:
			return Outcome{Status: StatusHeld, Reason: "gap_index_down_4pct"}, factor, nil
		case chg.Cmp(ratio("-0.03")) <= 0:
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
	if chg.Cmp(ratio("-0.02")) <= 0 {
		factor = mul(factor, half)
	}
	return out, factor, nil
}

// placeBuy 는 체결가가 정해진 매수의 수량을 상한 안에서 정하고 장부에 넣은 뒤, 체결 분봉 뒤로 진입일 손절·익절을 잼.
func (a *Account) placeBuy(c *dayCtx, o Order, out Outcome, factor *big.Rat, marks map[string]*big.Rat, sigRegime RegimeResult, fills Fills, log *DayLog) error {
	m := c.in.Market
	b, ok := a.book(m, marks)
	if !ok {
		log.event(a, m, o.Symbol, EventHeld, "equity_unavailable", "")
		return nil
	}
	capRatio := ratio(RegimeCap(sigRegime.Regime))
	if a.ID == AccountA {
		capRatio = laneACap(m, sigRegime)
	}
	var legCap *big.Rat
	if o.Leg > 0 {
		legCap = legCapRatio
	}
	cash := a.cash(m)
	room, binding, err := buyRoom(m, b, cash, o.Sector, o.Symbol, capRatio, legCap)
	if err != nil {
		return err
	}
	price := mustRat(out.Price)
	unit := qtyUnit[m]
	var qty, want *big.Rat
	if o.AveragingTranche > 0 {
		qty = mustRat(o.Qty)
		if roundTo(mul(price, qty), moneyUnit[m]).Cmp(room) > 0 {
			log.event(a, m, o.Symbol, EventHeld, "averaging_"+binding, "")
			return nil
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
			return err
		}
		if fits {
			fee = f
			break
		}
		if o.AveragingTranche > 0 {
			log.event(a, m, o.Symbol, EventHeld, "averaging_cash_floor", "")
			return nil
		}
		qty = sub(qty, unit)
	}
	if qty.Sign() <= 0 {
		log.event(a, m, o.Symbol, EventHeld, "qty_zero:"+binding, "")
		return nil
	}
	// 줄인 기록은 현금 바닥 재확인 뒤 최종 수량으로 남김(재확인이 더 줄일 수 있음).
	if want != nil && qty.Cmp(want) < 0 {
		log.event(a, m, o.Symbol, EventBuyReduced, binding, fmt.Sprintf("%s→%s", fmtQty(m, want), fmtQty(m, qty)))
	}
	log.trade(a, a.buyFill(o, c.in.Date, out.Price, out.Label, qty, fee))
	if !o.New {
		// 기존 보유분 추가(레그·물타기·A 차수)는 그날 청산을 청산 단계가 이미 잼 — 다시 재면 한 분봉을 두 번 판정함.
		return nil
	}
	a.dropStops(m, o.Symbol)
	// 신규 진입분의 진입일 청산: 체결 분봉 뒤 정규장 분봉만(사람 결정 2a).
	bars, why, err := fills.Bars(o.Symbol, out.Label)
	if err != nil {
		return err
	}
	if why != "" {
		log.event(a, m, o.Symbol, EventExitUnavailable, why, "")
		return nil
	}
	ts, err := a.exitOverBars(m, o.Symbol, bars, c.in.Date)
	if err != nil {
		return err
	}
	log.trade(a, ts...)
	return nil
}
