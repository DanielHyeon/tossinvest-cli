package main

// backtest_test.go 는 백테스트 계산 묶음(tasks 3.13 앞 절반 · design D10 147)의 시험임. 입력은 전부 코드로 만든 합성 일봉이고 외부 호출 없음.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/token"
	"go/types"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// btDaily 는 days[i] 에 bars[i] 를 놓은 일봉임(공식 응답 모양). vols 는 날짜 → 거래량 덮어쓰기(없으면 selfDaily 의 1000).
func btDaily(t *testing.T, m Market, days []string, bars []selfBar, vols map[string]string) []DailyBar {
	t.Helper()
	out, err := selfDaily(m, days, bars)
	if err != nil {
		t.Fatal(err)
	}
	for i := range out {
		d, err := dailyDate(markets[m], out[i].Timestamp)
		if err != nil {
			t.Fatal(err)
		}
		if v, ok := vols[d]; ok {
			out[i].Volume = v
		}
	}
	return out
}

// btWorld 는 신호일 D0(= days[selfTestHistory]) 뒤에 tail 길이만큼 날이 이어지는 합성 입력임: 지수는 하루 1 씩 오르고(국면 공격),
// series 의 종목마다 「이력 selfTestHistory+1 봉 + tail 봉」 을 놓음. 돌려주는 days 의 [selfTestHistory] 가 D0.
func btWorld(t *testing.T, m Market, tail int, series map[string][]selfBar, vols map[string]map[string]string) (BacktestInputs, []string) {
	t.Helper()
	n := selfTestHistory + 1 + tail
	days := selfTestDays(n)
	idx := make([]selfBar, n)
	for i := range idx {
		p := fmt.Sprint(2000 + i)
		idx[i] = selfBar{p, p, p, p}
	}
	in := BacktestInputs{Market: m, IndexDaily: btDaily(t, m, days, idx, nil), Daily: map[string][]DailyBar{}}
	for sym, bars := range series {
		if len(bars) != n {
			t.Fatalf("%s has %d bars, want %d", sym, len(bars), n)
		}
		in.Daily[sym] = btDaily(t, m, days, bars, vols[sym])
	}
	return in, days
}

// btPull 은 D0 에 레인 A 눌림 신호가 나는 이력 뒤에 tail 을 붙인 봉임. btBase 는 D0 에 레인 B 차트 조건이 서는 이력 뒤에 tail.
func btPull(tail ...selfBar) []selfBar {
	return append(selfPullback(selfTestHistory+1, "1272"), tail...)
}
func btBase(tail ...selfBar) []selfBar { return append(selfBase(selfTestHistory+1), tail...) }

// btRun 은 D0 부터 끝까지 돌린 날 기록임.
func btRun(t *testing.T, in BacktestInputs, days []string) []BacktestDay {
	t.Helper()
	out, err := backtestRun(in, days[selfTestHistory])
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// btTrades 는 day 의 계좌 id 체결 가운데 종목 sym 것임.
func btTrades(d BacktestDay, id, sym string) []Trade {
	var out []Trade
	for _, tr := range d.Trades[id] {
		if tr.Symbol == sym {
			out = append(out, tr)
		}
	}
	return out
}

// TestBacktestFillsFromDailyBar 는 일봉 하나가 분봉 둘(진입 시각 봉 = 시가 넷, 다음 분 봉 = 시 · 고 · 저 · 종)로 옮겨져 실시간 체결 코드가
// D11 의 근사를 내는지를 체결 이음매에서 고정함: 시장가 진입 = 시가, 지정가 = 시가 ≤ 지정가면 시가 · 아니면 저가 ≤ 지정가면 지정가 · 아니면 소멸,
// 갭 입력은 등락 0, 거래량 0 인 날과 봉이 없는 종목은 체결 봉 0.
func TestBacktestFillsFromDailyBar(t *testing.T) {
	for _, c := range []struct {
		m            Market
		entry, after string
	}{{MarketKR, "09:35", "09:36"}, {MarketUS, "10:00", "10:01"}} {
		day := selfBar{"100", "110", "90", "105"}
		in, days := btWorld(t, c.m, 1, map[string][]selfBar{"X": btPull(day), "Z": btPull(day), "SHORT": btPull(day)}, nil)
		d1 := days[selfTestHistory+1]
		for i, b := range in.Daily["Z"] {
			if dd, _ := dailyDate(markets[c.m], b.Timestamp); dd == d1 {
				in.Daily["Z"][i].Volume = "0"
			}
		}
		in.Daily["SHORT"] = in.Daily["SHORT"][1:] // 최신 먼저 — D1 봉을 뺌(그날 봉 없는 종목)
		w, err := newBacktestWorld(in)
		if err != nil {
			t.Fatal(err)
		}
		f, err := w.fills(d1)
		if err != nil {
			t.Fatal(err)
		}
		if err := f.Matches(c.m, d1); err != nil {
			t.Fatal(err)
		}
		if out, err := f.Entry("X"); err != nil || out.Status != StatusFilled || out.Price != "100" || out.Label != c.entry {
			t.Errorf("%s entry = %+v (%v), want filled at the daily open 100 on %s", c.m, out, err, c.entry)
		}
		if out, err := f.StockOpen("X"); err != nil || out.Status != StatusOK || out.Price != "100" {
			t.Errorf("%s stock open = %+v (%v), want 100", c.m, out, err)
		}
		for _, l := range []struct{ limit, status, price, label string }{
			{"100", StatusFilled, "100", c.entry}, {"103", StatusFilled, "100", c.entry},
			{"95", StatusFilled, "95", c.after}, {"90", StatusFilled, "90", c.after}, {"89", StatusExpired, "", ""},
		} {
			if out, err := f.Limit("X", l.limit); err != nil || out.Status != l.status || out.Price != l.price || out.Label != l.label {
				t.Errorf("%s limit %s = %+v (%v), want %s %s %s", c.m, l.limit, out, err, l.status, l.price, l.label)
			}
		}
		bars, why, err := f.Bars("X", "")
		if err != nil || why != "" || len(bars) != 2 {
			t.Fatalf("%s bars = %d %q (%v), want two bars", c.m, len(bars), why, err)
		}
		if b := bars[0].raw; bars[0].label() != c.entry || b.Open != "100" || b.High != "100" || b.Low != "100" || b.Close != "100" {
			t.Errorf("%s first bar %s %+v, want the open four times on %s", c.m, bars[0].label(), b, c.entry)
		}
		if b := bars[1].raw; bars[1].label() != c.after || b.Open != "100" || b.High != "110" || b.Low != "90" || b.Close != "105" {
			t.Errorf("%s second bar %s %+v, want the daily bar on %s", c.m, bars[1].label(), b, c.after)
		}
		for _, sym := range []string{"Z", "SHORT"} {
			if bars, why, err := f.Bars(sym, ""); err != nil || why != "" || len(bars) != 0 {
				t.Errorf("%s %s bars = %d %q (%v), want none and no unavailable reason", c.m, sym, len(bars), why, err)
			}
			if out, err := f.Entry(sym); err != nil || out.Status == StatusFilled {
				t.Errorf("%s %s entry = %+v (%v), want not filled", c.m, sym, out, err)
			}
		}
		g, err := f.IndexGap()
		if err != nil || g.Status != StatusOK {
			t.Fatalf("%s index gap = %+v (%v), want ok", c.m, g, err)
		}
		if chg, err := gapChange(g.Open, g.Current); err != nil || chg.Sign() != 0 {
			t.Errorf("%s index gap change %v (%v), want 0 — the gap rule must never fire", c.m, chg, err)
		}
	}
}

// TestBacktestLaneAEntryAtNextOpen 은 D0 신호의 레인 A 진입이 D1 시가에 체결되고(진입 시각 이름표), 채점이 꺼져 총점이 늘 8 이며
// 1차 수량이 KR 1/3 · US 2/3 임을 고정함(수량 = 예산 ÷ 체결가 내림 — KR 400,000 ÷ 1280 = 312, US 26.66 ÷ 1280 = 0.0208).
func TestBacktestLaneAEntryAtNextOpen(t *testing.T) {
	for _, c := range []struct {
		m     Market
		label string
		qty   string
	}{{MarketKR, "09:35", "312"}, {MarketUS, "10:00", "0.0208"}} {
		in, days := btWorld(t, c.m, 1, map[string][]selfBar{"P": btPull(selfBar{"1280", "1290", "1275", "1285"})}, nil)
		run := btRun(t, in, days)
		if len(run) != 2 {
			t.Fatalf("%s ran %d days, want 2", c.m, len(run))
		}
		var total *int
		for _, s := range run[0].log.Signals {
			if s.Lane == "A" && s.Symbol == "P" {
				if !s.Pass {
					t.Fatalf("%s P did not pass lane A on D0: %q", c.m, s.Reason)
				}
				total = s.Total
			}
		}
		if total == nil || *total != 8 {
			t.Errorf("%s lane A total = %v, want 8 on every candidate (scoring is off)", c.m, total)
		}
		if n := len(run[0].Trades[AccountA]); n != 0 {
			t.Errorf("%s D0 has %d trades, want none (orders fill the next day)", c.m, n)
		}
		ts := btTrades(run[1], AccountA, "P")
		if len(ts) != 1 || ts[0].Kind != TradeEntry || ts[0].Price != "1280" || ts[0].Label != c.label || ts[0].Qty != c.qty {
			t.Fatalf("%s D1 trades = %+v, want one entry at the D1 open 1280 on %s for %s", c.m, ts, c.label, c.qty)
		}
		// 총자산 = 현금 + 수량 × D 이하 마지막 종가: D0 은 시드 그대로, D1 은 시드 − 매수 금액 − 수수료 + 수량 × D1 종가 1285.
		seed := mustRat(seedCash[c.m])
		want := add(sub(sub(seed, mustRat(ts[0].Amount)), mustRat(ts[0].Fee)), mul(mustRat(ts[0].Qty), ratio("1285")))
		if run[0].Equity[AccountA] != fmtMoney(c.m, seed) || run[1].Equity[AccountA] != fmtMoney(c.m, want) || want.Cmp(seed) == 0 {
			t.Errorf("%s equity D0 %s D1 %s, want %s and %s", c.m, run[0].Equity[AccountA], run[1].Equity[AccountA], fmtMoney(c.m, seed), fmtMoney(c.m, want))
		}
		if n := len(run[1].Equity); n != len(backtestAccounts(c.m)) {
			t.Errorf("%s equity is kept for %d accounts, want %d", c.m, n, len(backtestAccounts(c.m)))
		}
	}
}

// TestBacktestStopFillsAtMinOfStopAndOpen 은 손절 근사를 고정함: 시가가 손절선 아래로 열리면 시가(진입 시각 봉), 장중에 닿으면 손절선(다음 봉),
// 같은 날 익절 가격에도 닿았으면 손절이 먼저이고 익절 체결이 없음. 체결한 날의 저가도 잼(산 날 손절).
func TestBacktestStopFillsAtMinOfStopAndOpen(t *testing.T) {
	entry := selfBar{"1280", "1290", "1275", "1285"}
	for _, c := range []struct {
		name      string
		tail      []selfBar
		day       int // tail 안의 손절 날(0 = D1)
		open      string
		label     string
		atTheOpen bool
	}{
		{"gap down", []selfBar{entry, {"1000", "1005", "990", "1000"}}, 1, "1000", "09:35", true},
		{"intraday with the target also hit", []selfBar{entry, {"1285", "1500", "1100", "1300"}}, 1, "1285", "09:36", false},
		{"on the fill day", []selfBar{{"1280", "1290", "1100", "1150"}}, 0, "1280", "09:36", false},
	} {
		in, days := btWorld(t, MarketKR, len(c.tail), map[string][]selfBar{"P": btPull(c.tail...)}, nil)
		run := btRun(t, in, days)
		ts := btTrades(run[1+c.day], AccountA, "P")
		var stop *Trade
		for i := range ts {
			if ts[i].Kind == TradeTakeProfit {
				t.Errorf("%s: take-profit trade on the stop day: %+v", c.name, ts[i])
			}
			if ts[i].Kind == TradeStop {
				stop = &ts[i]
			}
		}
		if stop == nil {
			t.Fatalf("%s: no stop trade in %+v", c.name, ts)
		}
		level, open := mustRat(stop.Level), mustRat(c.open)
		want := stop.Level
		if c.atTheOpen {
			want = c.open
		}
		if (open.Cmp(level) < 0) != c.atTheOpen || stop.Price != want || stop.Label != c.label || stop.PositionQty != "0" {
			t.Errorf("%s: stop = %+v, want price %s (min of the stop line %s and the open %s) on %s", c.name, *stop, want, stop.Level, c.open, c.label)
		}
	}
}

// TestBacktestLaneBLimitFills 는 레인 B 지정가 근사를 고정함(지정가 = D0 종가 1050 × 0.98 = 1029): D1 시가가 지정가 이하면 시가, 아니면
// D1 저가가 지정가 이하일 때 지정가, 둘 다 아니면 그날 소멸. B 와 B-noavg 는 같은 체결을 받음.
func TestBacktestLaneBLimitFills(t *testing.T) {
	limit := fmtPrice(MarketKR, floorTo(mul(ratio("1050"), legDiscount), priceUnit[MarketKR]))
	for _, c := range []struct {
		name         string
		d1           selfBar
		price, label string
	}{
		{"open at or below the limit", selfBar{"1000", "1010", "990", "1000"}, "1000", "09:35"},
		{"low reaches the limit", selfBar{"1050", "1060", "1000", "1040"}, limit, "09:36"},
		{"limit not reached", selfBar{"1050", "1060", "1040", "1050"}, "", ""},
	} {
		in, days := btWorld(t, MarketKR, 1, map[string][]selfBar{"S": btBase(c.d1)}, nil)
		run := btRun(t, in, days)
		for _, id := range []string{AccountB, AccountBNoAvg} {
			ts := btTrades(run[1], id, "S")
			if c.price == "" {
				held := slices.ContainsFunc(run[1].Events, func(e Event) bool {
					return e.Account == id && e.Symbol == "S" && e.Kind == EventHeld && e.Reason == ReasonLimitNotReached
				})
				if len(ts) != 0 || !held {
					t.Errorf("%s %s: trades %+v held-event %v, want no trade and limit_not_reached", c.name, id, ts, held)
				}
				continue
			}
			if len(ts) != 1 || ts[0].Kind != TradeLimit || ts[0].Leg != 1 || ts[0].Price != c.price || ts[0].Label != c.label {
				t.Errorf("%s %s: trades %+v, want leg 1 at %s on %s (limit %s)", c.name, id, ts, c.price, c.label, limit)
			}
		}
		if n := len(run[1].Trades[AccountA]); n != 0 {
			t.Errorf("%s: account A traded %d times on a lane B symbol", c.name, n)
		}
		if !slices.Equal(run[0].RulePassed["B"], []string{"S"}) || len(run[0].RulePassed["A"]) != 0 {
			t.Errorf("%s: passed on D0 = %v, want S in lane B only (lane A rejects it — a rejected candidate is not listed)", c.name, run[0].RulePassed)
		}
	}
}

// TestBacktestAveragingSplitsBFromBNoAvg 는 물타기가 백테스트에서도 계좌 B 에만 섬을 고정함(공시 입력을 끈 값이 물타기를 막지 않음):
// D1 레그 1 체결 뒤 종가가 발동가 아래 → D2 지정가(900 × 0.99 = 891)에 저가가 닿아 물타기 1차.
func TestBacktestAveragingSplitsBFromBNoAvg(t *testing.T) {
	in, days := btWorld(t, MarketKR, 2, map[string][]selfBar{"S": btBase(selfBar{"1050", "1060", "890", "900"}, selfBar{"900", "1060", "880", "1050"})}, nil)
	run := btRun(t, in, days)
	avg := func(id string) int {
		n := 0
		for _, tr := range btTrades(run[2], id, "S") {
			if tr.AveragingTranche > 0 {
				n++
			}
		}
		return n
	}
	if len(btTrades(run[1], AccountB, "S")) == 0 || len(btTrades(run[1], AccountBNoAvg, "S")) == 0 {
		t.Fatalf("leg 1 did not fill on D1: B %+v / B-noavg %+v", run[1].Trades[AccountB], run[1].Trades[AccountBNoAvg])
	}
	if a, n := avg(AccountB), avg(AccountBNoAvg); a != 1 || n != 0 {
		t.Errorf("averaging fills on D2: B %d, B-noavg %d, want 1 and 0", a, n)
	}
}

// TestBacktestPriorityByTradedValue 는 하루 2건 우선순위가 D 일 거래대금(종가 × 거래량) 내림차순임을 고정함: 같은 봉의 세 후보 가운데
// 거래량이 큰 둘(P2 3000 · P3 2000)만 주문이 서고 P1(1000)은 daily_new_buy_limit.
func TestBacktestPriorityByTradedValue(t *testing.T) {
	d1 := selfBar{"1280", "1290", "1275", "1285"}
	days := selfTestDays(selfTestHistory + 2)
	d0 := days[selfTestHistory]
	in, _ := btWorld(t, MarketKR, 1, map[string][]selfBar{"P1": btPull(d1), "P2": btPull(d1), "P3": btPull(d1)},
		map[string]map[string]string{"P2": {d0: "3000"}, "P3": {d0: "2000"}})
	run := btRun(t, in, days)
	for sym, want := range map[string]int{"P1": 0, "P2": 1, "P3": 1} {
		if n := len(btTrades(run[1], AccountA, sym)); n != want {
			t.Errorf("%s D1 entries = %d, want %d", sym, n, want)
		}
	}
	if !slices.Equal(run[0].RulePassed["A"], []string{"P1", "P2", "P3"}) {
		t.Errorf("passed lane A on D0 = %v, want all three (the cap, not the rule, held P1 back)", run[0].RulePassed["A"])
	}
	limited := slices.ContainsFunc(run[0].Events, func(e Event) bool {
		return e.Account == AccountA && e.Symbol == "P1" && e.Kind == EventNotHeld && e.Reason == "daily_new_buy_limit"
	})
	if !limited {
		t.Errorf("P1 has no daily_new_buy_limit event on D0: %+v", run[0].Events)
	}
}

// btCut 은 day 뒤의 봉을 모두 지운 입력임(지수 · 종목).
func btCut(t *testing.T, in BacktestInputs, day string) BacktestInputs {
	t.Helper()
	keep := func(bars []DailyBar) []DailyBar {
		var out []DailyBar
		for _, b := range bars {
			d, err := dailyDate(markets[in.Market], b.Timestamp)
			if err != nil {
				t.Fatal(err)
			}
			if d <= day {
				out = append(out, b)
			}
		}
		return out
	}
	out := BacktestInputs{Market: in.Market, IndexDaily: keep(in.IndexDaily), Daily: map[string][]DailyBar{}}
	for sym, bars := range in.Daily {
		out.Daily[sym] = keep(bars)
	}
	return out
}

// TestBacktestDayInputHasNoFuture 는 룩어헤드 방지를 두 층으로 고정함(spec 「미래 봉을 지움」): D 뒤 봉을 지운 입력과 지우지 않은 입력에서
// (1) D 일 단계 입력 · 체결 입력이 바이트 동일하고 그 안의 봉 · 거래일이 모두 D 이하, (2) D 일까지의 신호 · 체결 · 사건 기록이 바이트 동일.
func TestBacktestDayInputHasNoFuture(t *testing.T) {
	tail := []selfBar{{"1280", "1290", "1275", "1285"}, {"1285", "1400", "1280", "1390"}, {"1390", "1395", "1100", "1150"}, {"1150", "1160", "1140", "1150"}}
	in, days := btWorld(t, MarketKR, len(tail), map[string][]selfBar{"P": btPull(tail...), "S": btBase(selfBar{"1050", "1060", "890", "900"},
		selfBar{"900", "1060", "880", "1050"}, selfBar{"1050", "1100", "1040", "1090"}, selfBar{"1090", "1095", "1080", "1090"})}, nil)
	cutAt := days[selfTestHistory+2]
	cut := btCut(t, in, cutAt)
	full, err := newBacktestWorld(in)
	if err != nil {
		t.Fatal(err)
	}
	short, err := newBacktestWorld(cut)
	if err != nil {
		t.Fatal(err)
	}
	enc := func(v any) []byte {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	a, err := full.dayInput(cutAt)
	if err != nil {
		t.Fatal(err)
	}
	b, err := short.dayInput(cutAt)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(enc(a), enc(b)) {
		t.Errorf("day input for %s differs between the full and the truncated inputs", cutAt)
	}
	if last := a.TradingDays[len(a.TradingDays)-1]; last != cutAt {
		t.Errorf("trading days end at %s, want %s", last, cutAt)
	}
	for sym, bars := range a.Daily {
		for _, bar := range bars {
			if d, _ := dailyDate(markets[MarketKR], bar.Timestamp); d > cutAt {
				t.Errorf("day input for %s carries a %s bar dated %s", cutAt, sym, d)
			}
		}
	}
	for _, bar := range a.IndexDaily {
		if d, _ := dailyDate(markets[MarketKR], bar.Timestamp); d > cutAt {
			t.Errorf("day input for %s carries an index bar dated %s", cutAt, d)
		}
	}
	fa, err := full.fills(cutAt)
	if err != nil {
		t.Fatal(err)
	}
	fb, err := short.fills(cutAt)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(enc(fa), enc(fb)) {
		t.Errorf("fills for %s differ between the full and the truncated inputs", cutAt)
	}
	runFull, runCut := btRun(t, in, days), btRun(t, cut, days)
	if len(runCut) != 3 || len(runFull) != 5 {
		t.Fatalf("ran %d and %d days, want 5 and 3", len(runFull), len(runCut))
	}
	traded := 0
	for i := range runCut {
		if !bytes.Equal(enc(runFull[i]), enc(runCut[i])) || !bytes.Equal(enc(runFull[i].log), enc(runCut[i].log)) {
			t.Errorf("day %s record differs between the full and the truncated inputs", runCut[i].Date)
		}
		for _, ts := range runCut[i].Trades {
			traded += len(ts)
		}
	}
	if traded == 0 {
		t.Fatal("no trade up to the cut — the comparison would be vacuous")
	}
}

// TestBacktestCandidatesTurnDisclosureRulesOff 는 공시 입력을 끄는 후보 값을 고정함: 레인 A 항목 2 · 3 · 4 · 6 의 합 = 8 − 항목 7(총점이 늘 8),
// 업종 = 종목 코드, 시가총액 칸 = D 일 거래대금, US 실적 구간 밖, 논리 손절 표지 · 배당 · 창 확인 칸 없음, 레인 B(KR 전용)는 늘 통과 값.
func TestBacktestCandidatesTurnDisclosureRulesOff(t *testing.T) {
	d1 := selfBar{"1280", "1290", "1275", "1285"}
	for _, m := range []Market{MarketKR, MarketUS} {
		// 세 모양: 오르는 추세(항목 7 = 2) · 횡보(그 밖) · 이력이 짧은 종목(항목 7 계산 불가).
		in, days := btWorld(t, m, 1, map[string][]selfBar{"P": btPull(d1), "S": btBase(d1), "NEW": btPull(d1)}, nil)
		in.Daily["NEW"] = in.Daily["NEW"][:30]
		in.Daily["LATE"] = in.Daily["P"][:1] // D1 봉 하나뿐 — D0 에는 아직 봉이 없는 종목(뒤에 상장)
		w, err := newBacktestWorld(in)
		if err != nil {
			t.Fatal(err)
		}
		d0 := days[selfTestHistory]
		got, err := w.dayInput(d0)
		if err != nil {
			t.Fatal(err)
		}
		if got.LaneALogicStop || len(got.Dividends) != 0 || got.CalendarCheckedFrom != "" || got.CalendarWindowGaps != nil || got.CalendarWindowEnd != "" {
			t.Errorf("%s: day input carries a disclosure or window field: %+v", m, got)
		}
		if _, listed := got.Daily["LATE"]; len(got.CandidatesA) != 3 || listed {
			t.Fatalf("%s: %d lane A candidates (LATE daily %v), want 3 — a symbol with no bar yet is not a candidate", m, len(got.CandidatesA), listed)
		}
		if next, err := w.dayInput(days[selfTestHistory+1]); err != nil || len(next.CandidatesA) != 4 || len(next.Daily["LATE"]) != 1 {
			t.Fatalf("%s: D1 has %d lane A candidates (%v), want 4 with LATE", m, len(next.CandidatesA), err)
		}
		seven := map[string]int{}
		for _, c := range got.CandidatesA {
			if c.Item2 == nil || c.Item3 == nil || c.Item4 == nil || c.Item6 == nil || c.Sector == nil || c.MarketCap == nil || c.USEarningsWindow == nil {
				t.Fatalf("%s %s: a lane A field is nil: %+v", m, c.Symbol, c)
			}
			if *c.Sector != c.Symbol || *c.USEarningsWindow || c.DisclosureGap != "" || c.LogicStop != nil {
				t.Errorf("%s %s: sector %q earnings window %v gap %q logic stop %v, want the symbol, false, none, nil", m, c.Symbol, *c.Sector, *c.USEarningsWindow, c.DisclosureGap, c.LogicStop)
			}
			sum := *c.Item2 + *c.Item3 + *c.Item4 + *c.Item6
			for _, it := range []int{*c.Item2, *c.Item3, *c.Item4, *c.Item6} {
				if it < 0 || it > laneAItemPointsMax {
					t.Errorf("%s %s: item %d out of range", m, c.Symbol, it)
				}
			}
			s, err := parseSeries(m, in.Daily[c.Symbol])
			if err != nil {
				t.Fatal(err)
			}
			item7, _, _, err := laneAItem7(upTo(s, d0))
			if c.Symbol == "NEW" {
				if err == nil || sum != 8 {
					t.Errorf("%s NEW: item 7 err %v sum %d, want a short-history error and the full sum 8", m, err, sum)
				}
				continue
			}
			if err != nil || sum != 8-item7 {
				t.Errorf("%s %s: items sum %d with item 7 = %d (%v), want 8 − item 7", m, c.Symbol, sum, item7, err)
			}
			seven[c.Symbol] = item7
		}
		if seven["P"] == seven["S"] {
			t.Errorf("%s: item 7 is %d for both shapes — the sum rule is not exercised", m, seven["P"])
		}
		for _, c := range got.CandidatesA {
			if c.Symbol == "P" && *c.MarketCap != "1270000.00" {
				t.Errorf("%s P market-cap field = %s, want the D0 traded value 1270 × 1000 = 1270000.00", m, *c.MarketCap)
			}
		}
		if m == MarketUS {
			if len(got.CandidatesB) != 0 {
				t.Errorf("US carries %d lane B candidates, want none", len(got.CandidatesB))
			}
			continue
		}
		if len(got.CandidatesB) != 3 {
			t.Fatalf("KR: %d lane B candidates, want 3", len(got.CandidatesB))
		}
		for _, c := range got.CandidatesB {
			if c.Sector == nil || c.MarketCap == nil || c.Upside == nil || c.FilterPass == nil || c.LogicStop == nil {
				t.Fatalf("KR %s: a lane B field is nil: %+v", c.Symbol, c)
			}
			if *c.Sector != c.Symbol || *c.Upside != "1" || !*c.FilterPass || *c.LogicStop != "" || c.DisclosureGap != "" {
				t.Errorf("KR %s lane B = sector %q upside %s filter %v logic stop %q", c.Symbol, *c.Sector, *c.Upside, *c.FilterPass, *c.LogicStop)
			}
			if c.Symbol == "S" && *c.MarketCap != "1050000.00" {
				t.Errorf("KR S market-cap field = %s, want 1050 × 1000 = 1050000.00", *c.MarketCap)
			}
		}
	}
}

// TestBacktestWindowStart 는 기간을 고정함: 마지막 지수 봉 날짜에서 N 개월 앞 날짜 이후의 첫 거래일부터 돎. N 이 이력보다 길면 첫 봉부터, 0 이하는 거절.
func TestBacktestWindowStart(t *testing.T) {
	days := []string{"2025-01-02", "2025-02-27", "2025-02-28", "2025-03-03", "2025-03-31"}
	for months, want := range map[int]string{1: "2025-02-28", 2: "2025-02-27", 3: "2025-01-02", 24: "2025-01-02"} {
		if got, err := backtestWindowStart(days, months); err != nil || got != want {
			t.Errorf("%d months: start %q (%v), want %s", months, got, err, want)
		}
	}
	for _, months := range []int{0, -1} {
		if _, err := backtestWindowStart(days, months); err == nil {
			t.Errorf("%d months accepted", months)
		}
	}
	if _, err := backtestWindowStart(nil, 1); err == nil {
		t.Error("no trading day accepted")
	}
}

// TestBacktestStats 는 지표의 정의와 분모를 손으로 만든 날 기록으로 고정함: 완전 청산 = 매도 뒤 보유 0(부분 매도는 아님), 보유 거래일 = 첫 매수일부터
// 완전 청산일까지의 거래일 수, 손절 청산 = 완전 청산을 만든 체결이 stop, 달 수 = 서로 다른 달, 최대 낙폭 = 지나온 고점 대비 가장 깊은 하락,
// 보유 못 한 종목 = 통과했지만 한 번도 열지 못한 종목 — 막은 상한은 그 계좌의 사건만 셈.
func TestBacktestStats(t *testing.T) {
	buy := func(sym, left string) Trade {
		return Trade{Market: MarketKR, Symbol: sym, Side: SideBuy, Kind: TradeEntry, PositionQty: left}
	}
	sell := func(sym, kind, left string) Trade {
		return Trade{Market: MarketKR, Symbol: sym, Side: SideSell, Kind: kind, PositionQty: left}
	}
	ev := func(id, sym, kind, reason string) Event {
		return Event{Account: id, Market: MarketKR, Symbol: sym, Kind: kind, Reason: reason}
	}
	passed := map[string][]string{"A": {"P", "Q", "R", "S", "T"}, "B": {"S"}}
	eq := func(a string) map[string]string {
		return map[string]string{AccountA: a, AccountB: "50", AccountBNoAvg: "50"}
	}
	days := []BacktestDay{
		{Date: "2025-01-30", Equity: eq("100"), RulePassed: passed,
			Events: []Event{ev(AccountA, "R", EventNotHeld, "daily_new_buy_limit"), ev(AccountB, "S", EventHeld, "qty_zero:stock_cap"),
				ev(AccountA, "S", EventHeld, ReasonLimitNotReached), ev(AccountA, "T", EventHeld, "qty_zero:gap_regime_cap"), ev(AccountA, "T", EventHeld, "qty_zero:cash_floor"),
				ev(AccountA, "P", EventNotHeld, "daily_new_buy_limit")}},
		{Date: "2025-01-31", Equity: eq("120"), Trades: map[string][]Trade{AccountA: {buy("P", "10")}}},
		{Date: "2025-02-03", Equity: eq("90"), Trades: map[string][]Trade{AccountA: {buy("Q", "4")}}},
		{Date: "2025-02-04", Equity: eq("95"),
			Trades: map[string][]Trade{AccountA: {sell("P", TradeTakeProfit, "5"), sell("Q", TradeOpenSell, "0")}}},
		{Date: "2025-02-05", Equity: eq("130"), Trades: map[string][]Trade{AccountA: {buy("P", "8")}}},
		{Date: "2025-03-03", Equity: eq("117"), Trades: map[string][]Trade{AccountA: {sell("P", TradeStop, "0.0000")}}},
	}
	stats, err := backtestStats(MarketKR, days)
	if err != nil {
		t.Fatal(err)
	}
	if len(stats) != 3 || stats[0].Account != AccountA || stats[1].Account != AccountB || stats[2].Account != AccountBNoAvg {
		t.Fatalf("stats accounts = %+v", stats)
	}
	a := stats[0]
	// P: 01-31 → 03-03 = 4 거래일(부분 매도 · 추가 매수는 열림 · 닫힘이 아님), Q: 02-03 → 02-04 = 1 거래일.
	if a.Opens != 2 || a.Closes != 2 || a.StopCloses != 1 || a.HoldDays != 5 || a.Months != 3 {
		t.Errorf("A opens %d closes %d stop closes %d hold days %d months %d, want 2 2 1 5 3", a.Opens, a.Closes, a.StopCloses, a.HoldDays, a.Months)
	}
	if a.MaxDrawdown != "0.2500" || a.PeakDay != "2025-01-31" || a.TroughDay != "2025-02-03" {
		t.Errorf("A max drawdown %s (%s → %s), want 0.2500 from 2025-01-31 to 2025-02-03", a.MaxDrawdown, a.PeakDay, a.TroughDay)
	}
	if a.RulePassed != 5 || a.NeverHeld != 3 || a.Other != 1 {
		t.Errorf("A passed %d never held %d other %d, want 5 3 1", a.RulePassed, a.NeverHeld, a.Other)
	}
	if want := map[string]int{"daily_new_buy_limit": 1, "stock_cap": 0, "cash_floor": 1, "regime_cap": 1}; !maps.Equal(a.Blocked, want) {
		t.Errorf("A blocked = %v, want %v (P was held — its event does not count; S's stock_cap event belongs to B)", a.Blocked, want)
	}
	b := stats[1]
	if b.Opens != 0 || b.Closes != 0 || b.MaxDrawdown != "0.0000" || b.PeakDay != "" || b.RulePassed != 1 || b.NeverHeld != 1 || b.Blocked["stock_cap"] != 1 || b.Other != 0 {
		t.Errorf("B stats = %+v, want no trades, no drawdown, one never-held symbol blocked by stock_cap", b)
	}
	us, err := backtestStats(MarketUS, []BacktestDay{{Date: "2025-01-30", Equity: map[string]string{AccountA: "100.00"}}})
	if err != nil || len(us) != 1 || us[0].Account != AccountA {
		t.Errorf("US stats = %+v (%v), want account A only", us, err)
	}
}

// btResult 는 KR 합성 세계(레인 A 후보 P · 레인 B 후보 S)를 months 로 돌린 결과임.
func btResult(t *testing.T, m Market, months int) BacktestResult {
	t.Helper()
	series := map[string][]selfBar{"P": btPull(selfBar{"1280", "1290", "1275", "1285"}, selfBar{"1285", "1500", "1100", "1300"}, selfBar{"1300", "1310", "1290", "1300"})}
	if m == MarketKR {
		series["S"] = btBase(selfBar{"1050", "1060", "890", "900"}, selfBar{"900", "1060", "880", "1050"}, selfBar{"1050", "1100", "1040", "1090"})
	}
	in, _ := btWorld(t, m, 3, series, nil)
	in.Missing = []BacktestMissing{{Symbol: "GONE", From: "2025-01-01", To: "2025-06-30", Reason: "stopped_403"}}
	res, err := Backtest(in, months)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

// TestBacktestResultRange 는 결과가 기간(--months)을 지키고 날짜 범위 · 종목 수 · 받지 못한 구간을 싣는지 고정함.
func TestBacktestResultRange(t *testing.T) {
	days := selfTestDays(selfTestHistory + 4)
	last := days[len(days)-1]
	res := btResult(t, MarketKR, 1)
	want, err := backtestWindowStart(days, 1)
	if err != nil {
		t.Fatal(err)
	}
	if res.FirstDay != want || res.LastDay != last || len(res.Days) != res.TradingDays || res.Days[0].Date != want || res.Days[len(res.Days)-1].Date != last {
		t.Errorf("range %s ~ %s (%d days, %d records), want %s ~ %s", res.FirstDay, res.LastDay, res.TradingDays, len(res.Days), want, last)
	}
	if n := slices.Index(days, want); res.TradingDays != len(days)-n || n == 0 {
		t.Errorf("trading days %d, want %d (the window must start after the first bar)", res.TradingDays, len(days)-n)
	}
	if res.Market != MarketKR || res.Months != 1 || res.Symbols != 2 || len(res.Missing) != 1 || len(res.Accounts) != 3 {
		t.Errorf("result head = market %s months %d symbols %d missing %d accounts %d", res.Market, res.Months, res.Symbols, len(res.Missing), len(res.Accounts))
	}
	for _, a := range res.Accounts {
		if a.Opens == 0 {
			t.Errorf("account %s opened nothing — the result would be vacuous", a.Account)
		}
	}
	// 기간이 이력보다 길면 첫 봉부터 돎. 국면은 200봉이 차기 전(앞 199일)에 판정 불가이고 그 일수를 결과가 셈(1개월 창에는 0일).
	long := btResult(t, MarketKR, 24)
	if long.FirstDay != days[0] || long.TradingDays != len(days) || long.Months != 24 {
		t.Errorf("24 months: first day %s, %d days, months %d, want %s, %d, 24", long.FirstDay, long.TradingDays, long.Months, days[0], len(days))
	}
	if long.UnjudgedDays != ma200Days-1 || res.UnjudgedDays != 0 {
		t.Errorf("regime-unjudged days: 24 months %d, 1 month %d, want %d and 0", long.UnjudgedDays, res.UnjudgedDays, ma200Days-1)
	}
}

// TestBacktestReportHead 는 표 머리와 표를 고정함(spec 「결과 표 머리」): 첫 줄, 뺀 규칙, 생존편향, 날짜 범위, 받지 못한 구간, 체결 근사,
// 갭 비교 안 함, 달력 없음, 순위 · 우열 문구 없음. US 는 계좌 A 만이고 B · B-noavg 는 「— (레인 B 는 KR 전용)」.
func TestBacktestReportHead(t *testing.T) {
	kr := backtestReport(btResult(t, MarketKR, 1))
	if first, _, _ := strings.Cut(kr, "\n"); first != "# 가격 규칙만의 백테스트 — 판정에 쓰지 않음" {
		t.Errorf("first line = %q", first)
	}
	res := btResult(t, MarketKR, 1)
	for _, want := range []string{
		"- 뺀 규칙: 공시 기반 적정가와 상승여력 · 재무 필터 · 레인 A 채점 1 ~ 6 · 논리 손절 · US 실적 추정 구간 · Form 4 · 업종 묶음 · 배당 적립 · 갭 조건(미적용)",
		"후보군은 현재 시점 상위 N 으로 고정 — 그 사이 상장폐지·편출된 종목이 빠진 생존편향, 미래 정보가 섞임",
		"- 사용한 날짜 범위: " + res.FirstDay + " ~ " + res.LastDay,
		"갭 조건이 미적용이므로 갭 동작은 실시간과 비교하지 않음",
		"KR 일봉은 NXT 를 포함",
		"달력을 받지 않음",
		"- 받지 못한 종목 · 구간: 1종목 — GONE 2025-01-01 ~ 2025-06-30(stopped_403)",
		"누적 수익률 순위 · 우열 문구는 내지 않음",
		"| 계좌 | 평균 보유 거래일 | 월평균 신규 진입 | 월평균 완전 청산 | 최대 낙폭 | 손절 발동률 |",
		"| 계좌 | 규칙 통과 종목 | 한 번도 보유 못 함 | 하루 2건 | 종목 40% | 현금 20% | 국면 상한 | 그 밖 |",
	} {
		if !strings.Contains(kr, want) {
			t.Errorf("KR report lacks %q", want)
		}
	}
	for _, id := range []string{AccountA, AccountB, AccountBNoAvg} {
		if strings.Count(kr, "\n| "+id+" |") != 2 {
			t.Errorf("KR report has %d rows for account %s, want one in each table", strings.Count(kr, "\n| "+id+" |"), id)
		}
	}
	for _, banned := range []string{"우세", "열세", "승리", "앞섬", "순위 1", "수익률 순"} {
		if strings.Contains(strings.ReplaceAll(kr, "누적 수익률 순위 · 우열 문구는 내지 않음", ""), banned) {
			t.Errorf("KR report carries a ranking word %q", banned)
		}
	}
	us := backtestReport(btResult(t, MarketUS, 1))
	if strings.Count(us, "| — (레인 B 는 KR 전용) |") != 4 || strings.Count(us, "\n| "+AccountA+" |") != 2 {
		t.Errorf("US report rows: %d lane B placeholders, %d account A rows, want 4 and 2\n%s", strings.Count(us, "| — (레인 B 는 KR 전용) |"), strings.Count(us, "\n| "+AccountA+" |"), us)
	}
	empty := backtestReport(BacktestResult{Market: MarketKR, Months: 1, FirstDay: "2025-01-02", LastDay: "2025-01-02", TradingDays: 1,
		Accounts: []BacktestAccountStats{{Account: AccountA, Months: 1, MaxDrawdown: "0.0000", Blocked: map[string]int{}}}})
	if !strings.Contains(empty, "- 받지 못한 종목 · 구간: 없음") || !strings.Contains(empty, "— (완전 청산 0건)") {
		t.Errorf("empty report lacks the no-missing line or the zero-denominator cell:\n%s", empty)
	}
}

// TestBacktestCommand 는 backtest 명령을 끝까지 고정함: --dir 의 inputs.json 을 읽어 results.json · backtest-report.md 를 쓰고(두 번 돌려도 같은 바이트),
// --dir 는 필수이며(기본 자리에 쓰지 않음), 시장 불일치 · 입력 없음 · 모르는 칸은 거절. 상태 루트를 풀지 않으므로 $HOME 없이 돎.
func TestBacktestCommand(t *testing.T) {
	t.Setenv("HOME", "")
	dir := t.TempDir()
	in, _ := btWorld(t, MarketKR, 2, map[string][]selfBar{"P": btPull(selfBar{"1280", "1290", "1275", "1285"}, selfBar{"1285", "1500", "1100", "1300"})}, nil)
	raw, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	write := func(b []byte) {
		if err := os.WriteFile(filepath.Join(dir, "inputs.json"), b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	run := func(args ...string) (int, string, string) {
		var out, errb bytes.Buffer
		rc := cli(args, &out, &errb)
		return rc, out.String(), errb.String()
	}
	if rc, _, _ := run("backtest", "--market", "KR", "--months", "1"); rc != 2 {
		t.Errorf("backtest without --dir: rc %d, want 2 (usage)", rc)
	}
	if rc, _, e := run("backtest", "--market", "KR", "--months", "1", "--dir", dir); rc != 1 || !strings.Contains(e, "inputs.json") {
		t.Errorf("backtest without inputs.json: rc %d err %q, want 1 and the file name", rc, e)
	}
	write(raw)
	for _, bad := range [][]string{
		{"backtest", "--market", "JP", "--months", "1", "--dir", dir}, {"backtest", "--market", "KR", "--months", "0", "--dir", dir},
		{"backtest", "--market", "KR", "--months", "x", "--dir", dir}, {"backtest", "--months", "1", "--dir", dir},
		{"backtest", "--market", "KR", "--dir", dir}, {"backtest", "--market", "KR", "--months", "1", "--dir", dir, "--state", dir},
	} {
		if rc, _, _ := run(bad...); rc != 2 {
			t.Errorf("%v: rc %d, want 2 (usage)", bad, rc)
		}
	}
	if rc, _, e := run("backtest", "--market", "US", "--months", "1", "--dir", dir); rc != 1 || !strings.Contains(e, "KR") {
		t.Errorf("market mismatch: rc %d err %q, want 1 naming the file's market", rc, e)
	}
	for _, name := range []string{"results.json", "backtest-report.md"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
			t.Fatalf("%s written by a refused run", name)
		}
	}
	rc, out, e := run("backtest", "--market", "KR", "--months", "1", "--dir", dir)
	if rc != 0 || e != "" || !strings.Contains(out, "backtest: KR") {
		t.Fatalf("backtest: rc %d out %q err %q", rc, out, e)
	}
	read := func(name string) []byte {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	res, rep := read("results.json"), read("backtest-report.md")
	var got BacktestResult
	if err := json.Unmarshal(res, &got); err != nil || got.Market != MarketKR || len(got.Days) == 0 {
		t.Errorf("results.json: %v market %s days %d", err, got.Market, len(got.Days))
	}
	if !bytes.HasPrefix(rep, []byte("# 가격 규칙만의 백테스트 — 판정에 쓰지 않음\n")) {
		t.Errorf("backtest-report.md starts with %q", rep[:min(len(rep), 60)])
	}
	if rc, _, _ := run("backtest", "--market", "KR", "--months", "1", "--dir", dir); rc != 0 || !bytes.Equal(read("results.json"), res) || !bytes.Equal(read("backtest-report.md"), rep) {
		t.Errorf("second run rc %d or different bytes", rc)
	}
	if rc, _, _ := run("backtest", "--market", "KR", "--months", "24", "--dir", dir); rc != 0 {
		t.Fatalf("24 months: rc %d", rc)
	}
	var long BacktestResult
	if err := json.Unmarshal(read("results.json"), &long); err != nil || long.Months != 24 || long.FirstDay >= got.FirstDay || len(long.Days) <= len(got.Days) {
		t.Errorf("24 months: %v months %d first day %s (%d days), want an earlier start than the 1-month run %s (%d days)", err, long.Months, long.FirstDay, len(long.Days), got.FirstDay, len(got.Days))
	}
	ents, err := os.ReadDir(dir)
	if err != nil || len(ents) != 3 {
		t.Errorf("run directory holds %d entries (%v), want inputs.json · results.json · backtest-report.md only", len(ents), err)
	}
	write(bytes.Replace(raw, []byte(`"market":"KR"`), []byte(`"market":"KR","extra":1`), 1))
	if rc, _, e := run("backtest", "--market", "KR", "--months", "1", "--dir", dir); rc != 1 || !strings.Contains(e, "extra") {
		t.Errorf("unknown field: rc %d err %q, want 1 naming the field", rc, e)
	}
}

// TestBacktestReachOffline 는 백테스트 계산 묶음의 분리를 도달 그래프로 고정함(offline_reach_test.go 의 계측기):
//   - backtest 명령에서 닿는 선언에 벽시계 사용 0 · 네트워크 · 프로세스 · 공식 클라이언트를 import 하는 파일의 함수 0(공시 어댑터를 부르지 않음 — spec 「공시 입력 0 으로도 돈다」).
//   - 실시간 쪽(Verify · report · run 명령 · self-test)에서 백테스트 선언에 닿지 않음(spec 「실시간 판정과 섞이지 않는다」 — 백테스트 입력이 상태 days/ 에 쓰일 길이 없음).
//     run 은 도달 계산기로 가를 수 없어(backtestOutsideUses 의 주석) 가리키는 자리를 전수로 셈: 백테스트 파일 밖에서 백테스트 선언을 가리키는 자리는 cli.go 의 명령 분기 넷뿐.
func TestBacktestReachOffline(t *testing.T) {
	fset, files, info, pkg := officialTypeCheck(t)
	r := offlineReachOf(fset, files, info, pkg)
	reached, clock := r.walk(t, "backtestCommand")
	for obj := range reached {
		if len(clock[obj]) > 0 {
			t.Errorf("backtest reaches the wall clock: %s %s %v", r.file[obj], obj.Name(), clock[obj])
		}
		if _, isFunc := obj.(*types.Func); isFunc && r.netFiles[r.file[obj]] {
			t.Errorf("backtest reaches a function in a network file: %s %s", r.file[obj], obj.Name())
		}
	}
	for _, name := range []string{"Backtest", "AdvanceDay", "FillPhase", "SignalPhase", "backtestReport"} {
		if !reached[r.pkg.Scope().Lookup(name)] {
			t.Errorf("도달 집합에 %s 가 없음 — 도달 계산이 짧게 끊김", name)
		}
	}
	live, _ := r.walk(t, "Verify", "reportCommand", "selfTestCommand")
	for obj := range live {
		if strings.HasPrefix(r.file[obj], "backtest") {
			t.Errorf("verify · report · self-test reach a backtest declaration: %s %s", r.file[obj], obj.Name())
		}
	}
	uses := backtestOutsideUses(fset, info, r, "backtest")
	want := map[string]int{"cli.go:backtestCommand": 1, "cli.go:errBacktestUsage": 1, "cli.go:backtestFetchCommand": 1, "cli.go:errFetchUsage": 1}
	if fmt.Sprint(uses) != fmt.Sprint(want) {
		t.Errorf("references to backtest declarations from other files %v, want only the command branches %v", uses, want)
	}
}

// backtestOutsideUses 는 이름이 prefix 로 시작하는 생산 파일의 선언(함수 · 메서드 · 타입 · 변수 · 상수)을 그 밖의 생산 파일이 가리키는 자리를 셈("파일:이름" → 횟수).
// 도달 계산기(offline_reach_test.go)는 인터페이스 메서드 호출을 「이 패키지의 그 이름 메서드 전부」 로 봄. 그래서 run 이 쓰는 인터페이스(officialReader · RoundTripper)를
// 구현한 타입(받기의 문)은 run 이 쓰지 않아도 닿은 것으로 나옴 — 두 구현을 가를 수 없음. 값을 만들거나 넘기려면 그 선언을 이름으로 가리켜야 하므로, 가리키는 자리를 직접 세면 가를 수 있음.
func backtestOutsideUses(fset *token.FileSet, info *types.Info, r *offlineReach, prefix string) map[string]int {
	uses := map[string]int{}
	for id, obj := range info.Uses {
		from := filepath.Base(fset.Position(id.Pos()).Filename)
		if strings.HasPrefix(r.file[obj], prefix) && !strings.HasPrefix(from, prefix) {
			uses[from+":"+obj.Name()]++
		}
	}
	return uses
}

// TestBacktestRejectsBadInputs 는 「모르면 멈춘다」 쪽을 고정함: 모르는 시장 · 지수 봉 없음 · 읽을 수 없는 봉 시각 · 거래일이 아닌 시작일은 오류이고,
// 보유 종목의 일봉이 결함이 되면 그날 오류로 멈춤(실시간 신호 단계와 같은 규칙 — 평가 · 상한을 조용히 틀리게 두지 않음).
// 같은 결함이 D 뒤에 있으면 D 일 입력은 결함 없는 입력과 바이트 동일함(뒤의 결함이 앞날의 후보 입력을 바꾸지 않음).
func TestBacktestRejectsBadInputs(t *testing.T) {
	d1 := selfBar{"1280", "1290", "1275", "1285"}
	in, days := btWorld(t, MarketKR, 2, map[string][]selfBar{"P": btPull(d1, d1)}, nil)
	for name, bad := range map[string]BacktestInputs{
		"unknown market":      {Market: "JP", IndexDaily: in.IndexDaily, Daily: in.Daily},
		"no index bar":        {Market: MarketKR, Daily: in.Daily},
		"bad index timestamp": {Market: MarketKR, IndexDaily: []DailyBar{{Timestamp: "x", Close: "1"}}},
		"bad stock timestamp": {Market: MarketKR, IndexDaily: in.IndexDaily, Daily: map[string][]DailyBar{"P": {{Timestamp: "x", Close: "1"}}}},
	} {
		if _, err := Backtest(bad, 1); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
	if _, err := backtestRun(in, "2024-12-31"); err == nil {
		t.Error("a start day with no index bar accepted")
	}
	d1Day, d2Day := days[selfTestHistory+1], days[selfTestHistory+2]
	broken := BacktestInputs{Market: in.Market, IndexDaily: in.IndexDaily, Daily: map[string][]DailyBar{"P": slices.Clone(in.Daily["P"])}}
	for i, b := range broken.Daily["P"] {
		if d, _ := dailyDate(markets[MarketKR], b.Timestamp); d == d2Day {
			broken.Daily["P"][i].Volume = "x"
		}
	}
	if run, err := backtestRun(in, days[selfTestHistory]); err != nil || len(btTrades(run[1], AccountA, "P")) != 1 || len(btTrades(run[2], AccountA, "P")) != 0 {
		t.Fatalf("clean input: %v — P must be bought on D1 and still held on D2 for the next check to mean anything", err)
	}
	if _, err := backtestRun(broken, days[selfTestHistory]); err == nil || !strings.Contains(err.Error(), d2Day) || !strings.Contains(err.Error(), "daily P") {
		t.Errorf("a held symbol's broken daily bar: err %v, want the run stopped on %s naming daily P", err, d2Day)
	}
	clean, err := newBacktestWorld(in)
	if err != nil {
		t.Fatal(err)
	}
	dirty, err := newBacktestWorld(broken)
	if err != nil {
		t.Fatal(err)
	}
	enc := func(w *backtestWorld, day string) string {
		got, err := w.dayInput(day)
		if err != nil {
			t.Fatal(err)
		}
		b, err := json.Marshal(got)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	if enc(clean, d1Day) != enc(dirty, d1Day) {
		t.Errorf("a broken bar on %s changes the %s day input", d2Day, d1Day)
	}
	if enc(clean, d2Day) == enc(dirty, d2Day) {
		t.Errorf("the broken bar on %s leaves that day's input unchanged — the comparison above would be vacuous", d2Day)
	}
}
