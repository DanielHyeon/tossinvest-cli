package main

import (
	"math/big"
	"slices"
	"strings"
	"testing"
)

// v3_appendix_c_test.go 는 v9 부록 C(`test_rules.py` 69건)의 숫자를 a233 규칙 함수로 옮긴 시험임(사람 완료 조건 「파이썬 통과는 Go 통과의 증거가 아니다」, D10 82 · 83).
// a233 은 `decide_position(last=…)` 꼴이 아님(일봉 신호 → 다음 날 분봉 체결) — 같은 숫자를 내는 규칙 함수 단위로 옮김. 손절 · 익절은 분봉
// 저가 · 고가로, 물타기 · 논리 손절은 신호일 종가로 잼. 종목명 · 종목코드는 넣지 않음(사용자 말 「종목은 예시임」 — 숫자만).
// 부록과 같은 숫자를 이미 단언하는 다른 시험은 대조표(analysis/measurements/v3-appendix-c-map.txt)에 그 이름을 적고 여기 되풀이하지 않음.
// 서브시험 이름의 Cnn 은 v9 부록 C 의 순번(1 부터)임.

// appxB 는 부록 base(평단 = 진입가 155,036 · 진입 ATR 8,093 → 손절선 130,757) 레인 B 포지션임.
func appxB(qty, avg string) *Account {
	return accountWith(AccountB, withEntry(Position{Qty: qty, AvgPrice: avg, Legs: 1, LastLegPrice: avg, LastLegDate: "2026-12-01"}, "8093"))
}

// appxBar 는 저가 · 시가 lo(손절선 위), 고가 hi 인 분봉 하나임.
func appxBar(label, lo, hi string) [6]string { return [6]string{label, lo, hi, lo, hi, "5"} }

func TestV3AppendixC(t *testing.T) {
	// C1 · C2: ATR14 — 평탄 봉(고가 102 · 저가 99 · 종가 101) 15개 → 3, 5개 → 결측.
	t.Run("C01 ATR14 flat 3", func(t *testing.T) {
		if v, ok := atr14(trBars(slices.Repeat([][3]string{{"102", "99", "101"}}, 15)...)); !ok || v.Cmp(ratio("3")) != 0 {
			t.Errorf("atr14 = %v %v, want 3", v, ok)
		}
	})
	t.Run("C02 ATR14 5 bars missing", func(t *testing.T) {
		if v, ok := atr14(trBars(slices.Repeat([][3]string{{"102", "99", "101"}}, 5)...)); ok {
			t.Errorf("atr14 = %v, want missing", v)
		}
	})
	// C7 · C8: 손절선 130,757 · 물타기 1차 발동가 142,896.
	t.Run("C07 stop 130757", func(t *testing.T) {
		if s, ok := stopLine(MarketKR, ratio("155036"), ratio("8093")); !ok || s.RatString() != "130757" {
			t.Errorf("stopLine = %v, want 130757", s)
		}
	})
	t.Run("C08 averaging trigger 142896", func(t *testing.T) {
		if g := roundHalfEven(sub(ratio("155036"), mul(avgATRMult, ratio("8093"))), priceUnit[MarketKR]); g.RatString() != "142896" {
			t.Errorf("trigger = %s, want 142896", g.RatString())
		}
	})
	// C11: 130,700 → 3 ATR 손절(부록은 종가, a233 은 분봉 저가 — 시가 131,000 > 손절선이라 손절선 130,757 에 체결).
	t.Run("C11 130700 stops", func(t *testing.T) {
		a := appxB("4", "155036")
		ts, err := a.exitOverBars(MarketKR, "S", mkBars(t, MarketKR, "2026-12-04", [][6]string{{"10:00", "131000", "131000", "130700", "130700", "5"}}), "2026-12-04")
		if err != nil || len(ts) != 1 || ts[0].Kind != TradeStop || ts[0].Qty != "4" || ts[0].Price != "130757" {
			t.Errorf("trades %+v %v, want stop 4 @130757", soldOf(ts), err)
		}
	})
	// C12 · C13 · C15: 직전 매수 155,036 · 4주 · ATR 8,093(하한 0.0266667 × 종가 ≈ 3,787 보다 큼). 종가 142,000 → 물타기 1주, 3차 소진이면 없음,
	// 직전 체결가 150,000 · 종가 141,000 → 미발동. C14: 평탄 15봉이라 ATR 이 정확히 0 → 결측 갈래(물타기 없음 · B 에 atr_unavailable — D10 85 V3 결정 3,
	// V5 전에는 하한 0.0266667 × 155,000 으로 발동가 148,836 을 만들어 종가 155,000 이 안 닿아 사건 없음이었음).
	t.Run("C12 142000 averages 1 share", func(t *testing.T) {
		a, ctx := v1Holding(t, AccountB, 300, atrTail("142000"), candB("S", "0.9"), nil)
		if got := v1Run(t, a, ctx, evalLaneB(ctx)); len(got.Orders) != 1 || got.Orders[0].AveragingTranche != 1 || got.Orders[0].Qty != "1" {
			t.Errorf("orders %s, want averaging tranche 1 qty 1", jsonOf(t, got.Orders))
		}
	})
	t.Run("C13 exhausted after the third", func(t *testing.T) {
		a, ctx := v1Holding(t, AccountB, 300, atrTail("142000"), candB("S", "0.9"), func(p *Position) { p.Tranches = 3 })
		if got := v1Run(t, a, ctx, evalLaneB(ctx)); len(got.Orders) != 0 || jsonOf(t, got.Events) != jsonOf(t, []Event{{Kind: EventAveragingExhausted}}) {
			t.Errorf("orders %s events %s, want none and averaging_exhausted", jsonOf(t, got.Orders), jsonOf(t, got.Events))
		}
	})
	t.Run("C14 ATR near 0 no trigger", func(t *testing.T) {
		a, ctx := v1Holding(t, AccountB, 300, slices.Repeat([]dspec{flatSpec("155000", "1000")}, 15), candB("S", "0.9"), nil)
		if got := v1Run(t, a, ctx, evalLaneB(ctx)); len(got.Orders) != 0 || jsonOf(t, got.Events) != jsonOf(t, []Event{{Kind: EventAveragingBlocked, Reason: ReasonATRUnavailable}}) {
			t.Errorf("orders %s events %s, want none and atr_unavailable (ATR exactly 0 is missing)", jsonOf(t, got.Orders), jsonOf(t, got.Events))
		}
	})
	t.Run("C15 last fill 150000 close 141000 no trigger", func(t *testing.T) {
		a, ctx := v1Holding(t, AccountB, 300, atrTail("141000"), candB("S", "0.9"), func(p *Position) { p.LastBuyPrice = "150000" })
		if got := v1Run(t, a, ctx, evalLaneB(ctx)); len(got.Orders) != 0 || len(got.Events) != 0 {
			t.Errorf("orders %s events %s, want none (trigger 137860 < 141000)", jsonOf(t, got.Orders), jsonOf(t, got.Events))
		}
	})
	// C20: 논리 손절이 가격보다 먼저 — 종가 200,000 이어도 전량 정리 주문 하나뿐(물타기 · 레그 없음).
	t.Run("C20 logic stop before price", func(t *testing.T) {
		cand := candB("S", "0.9")
		cand.LogicStop = sPtr("reason")
		a, ctx := v1Holding(t, AccountB, 300, atrTail("200000"), cand, nil)
		if got := v1Run(t, a, ctx, evalLaneB(ctx)); jsonOf(t, got.Orders) != jsonOf(t, []Order{{Kind: OrderOpen, Side: SideSell, Qty: "4", Reason: "logic_stop:reason"}}) {
			t.Errorf("orders %s, want one full sell", jsonOf(t, got.Orders))
		}
	})
	// C21 · C22: 종목 40% 상한(총자산 3,000,000, 가격 142,000). 체결 뒤 9주(1,278,000 = 42.6%)면 물타기 안 함, 5주(710,000)면 1주.
	// 부록은 신호 단계의 수량 0, a233 은 체결 단계에서 상한을 넘으면 그 물타기를 안 삼(held averaging_stock_cap).
	for _, c := range []struct {
		name, held, cash string
		bought           bool
	}{
		{"C21 over 40 percent blocks", "8", "1864000", false},
		{"C22 room buys 1", "4", "2432000", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			b := NewLedger().Accounts[1]
			b.Cash[MarketKR] = c.cash
			b.Positions = []Position{withEntry(Position{Market: MarketKR, Symbol: "S", Sector: "C26", Qty: c.held, AvgPrice: "155036", Invested: "0", LastBuyPrice: "155036", LastBuyQty: c.held,
				Legs: 1, LastLegPrice: "155036", LastLegDate: "2026-02-20"}, "8093")}
			o := Order{Market: MarketKR, Symbol: "S", Sector: "C26", Side: SideBuy, Kind: OrderLimit, Qty: "1", Limit: "142000", AveragingTranche: 1, SignalDate: "2026-02-24"}
			log := DayLog{Trades: map[string][]Trade{}}
			ok, err := b.placeBuy(&dayCtx{in: DayInput{Market: MarketKR, Date: "2026-02-25"}}, o, Outcome{Status: StatusFilled, Label: "10:00", Price: "142000"}, ratio("1"),
				map[string]*big.Rat{"S": ratio("142000")}, RegimeResult{Regime: RegimeOffense}, &log)
			if err != nil || ok != c.bought {
				t.Fatalf("bought %v err %v, want %v", ok, err, c.bought)
			}
			if !c.bought && jsonOf(t, log.Events) != jsonOf(t, []Event{{Account: AccountB, Market: MarketKR, Symbol: "S", Kind: EventHeld, Reason: "averaging_stock_cap"}}) {
				t.Errorf("events %s, want held averaging_stock_cap", jsonOf(t, log.Events))
			}
			if c.bought && (len(log.Trades[AccountB]) != 1 || log.Trades[AccountB][0].Qty != "1") {
				t.Errorf("trades %+v, want 1 share", log.Trades[AccountB])
			}
		})
	}
	// C23 · C24: 1단계에서 5주는 매도 없음(누적 5/7), 7주는 1주.
	t.Run("C23 5 shares no sale at step 1", func(t *testing.T) {
		a := appxB("5", "155036")
		if ts, _ := v3Take(t, a, MarketKR, appxBar("10:00", "160000", "163129")); len(ts) != 0 || a.Positions[0].StepAccumQty != "5/7" {
			t.Errorf("trades %+v accum %q, want none / 5/7", soldOf(ts), a.Positions[0].StepAccumQty)
		}
	})
	t.Run("C24 7 shares sell 1 at step 1", func(t *testing.T) {
		a := appxB("7", "155036")
		if ts, _ := v3Take(t, a, MarketKR, appxBar("10:00", "160000", "163129")); !eqSold(soldOf(ts), []sold{{TradeTakeProfit, "10:00", "163129", "1"}}) || a.Positions[0].StepAccumQty != "0" {
			t.Errorf("trades %+v accum %q, want 1 @163129 / 0", soldOf(ts), a.Positions[0].StepAccumQty)
		}
	})
	// C25 · C26: 레인 A 진입 221,000 · 진입 ATR 7,786 · 52주 고가 239,048 → 목표 236,572 · 손절선 197,642. 5주 · 고가 236,600 → 2주, 저가 197,600 → 손절.
	appxA := func() *Account {
		a := NewLedger().Accounts[0]
		o := Order{Market: MarketKR, Symbol: "S", Sector: "C26", Side: SideBuy, Kind: OrderEntry, Budget: "1", New: true, Tranche: 1, High52: "239048", ATR: "7786"}
		if _, err := a.buyFill(o, "2026-12-04", "221000", "09:35", ratio("5"), ratio("0")); err != nil {
			t.Fatal(err)
		}
		return &a
	}
	t.Run("C25 target 236572 sells 2 of 5", func(t *testing.T) {
		a := appxA()
		if a.Positions[0].Target != "236572" {
			t.Fatalf("target = %s, want 236572", a.Positions[0].Target)
		}
		if ts, _ := v3Take(t, a, MarketKR, appxBar("10:00", "230000", "236600")); !eqSold(soldOf(ts), []sold{{TradeTakeProfit, "10:00", "236572", "2"}}) {
			t.Errorf("trades %+v, want 2 @236572", soldOf(ts))
		}
	})
	t.Run("C26 197600 stops", func(t *testing.T) {
		a := appxA()
		ts, err := a.exitOverBars(MarketKR, "S", mkBars(t, MarketKR, "2026-12-04", [][6]string{{"10:00", "200000", "200000", "197600", "197600", "5"}}), "2026-12-04")
		if err != nil || !eqSold(soldOf(ts), []sold{{TradeStop, "10:00", "197642", "5"}}) {
			t.Errorf("trades %+v %v, want stop 5 @197642", soldOf(ts), err)
		}
	})
	// C27 · C28(불일치): 부록은 entry_atr 결측 포지션을 skip(판정 안 함), a233 은 그 원장을 읽을 때 거절(D10 81 (나) — 손절 없는 포지션을 조용히 두지 않음).
	for _, c := range []struct{ name, id string }{{"C27 lane B entry_atr missing is refused", AccountB}, {"C28 lane A entry_atr missing is refused", AccountA}} {
		t.Run(c.name, func(t *testing.T) {
			l := NewLedger()
			p := withEntry(Position{Market: MarketKR, Symbol: "S", Qty: "4", AvgPrice: "155036", Invested: "1", LastBuyPrice: "155036", LastBuyQty: "4",
				Legs: 1, LastLegPrice: "155036", LastLegDate: "2026-02-20"}, "8093")
			p.EntryATR = ""
			l.Accounts[map[string]int{AccountA: 0, AccountB: 1}[c.id]].Positions = []Position{p}
			if err := CheckRecords(l, DayLog{}); err == nil || !strings.Contains(err.Error(), "entry_atr") {
				t.Errorf("err = %v, want entry_atr refusal", err)
			}
		})
	}
	// C29 · C30 · C31: US 진입 437.20 · 진입 ATR 8.61 · 52주 고가 442.10 → 목표 442.10. 0.11주 · 고가 442.10 → 0.05주(소수 주 절반은 0.01주 단위 내림),
	// 442.09 → 없음. C32 · C33: 1주(US 정수 1.0000)면 절반을 못 만들어 전량 1주 — 사유 코드 target_full:half_unavailable.
	for _, c := range []struct {
		name, qty, hi string
		want          []sold
		reason        string
	}{
		{"C29-C30 US target 442.10 sells 0.05 of 0.11", "0.1100", "442.10", []sold{{TradeTakeProfit, "10:00", "442.10", "0.0500"}}, "target_half"},
		{"C31 US 442.09 holds", "0.1100", "442.09", nil, ""},
		{"C32-C33 one share sells all", "1.0000", "442.10", []sold{{TradeTakeProfit, "10:00", "442.10", "1.0000"}}, "target_full:" + TradeReasonHalfUnavailable},
	} {
		t.Run(c.name, func(t *testing.T) {
			p, _ := openWith(t, AccountA, MarketUS, "437.20", "8.61", "442.10")
			p.Qty, p.LastBuyQty = c.qty, c.qty
			a := NewLedger().Accounts[0]
			a.Positions = []Position{p}
			ts, _ := v3Take(t, &a, MarketUS, appxBar("10:00", "440.00", c.hi))
			if !eqSold(soldOf(ts), c.want) || len(ts) > 0 && ts[0].Reason != c.reason {
				t.Errorf("trades %+v, want %+v reason %q", ts, c.want, c.reason)
			}
		})
	}
	// C34: 5주 · 진입 ATR 7,785.71 · 52주 고가 없음 → 목표 221,000 + 15,571.42 = 236,571 · 고가 240,000 → 2주(내림).
	t.Run("C34 five shares sell 2 at the 2 ATR target", func(t *testing.T) {
		p, _ := openWith(t, AccountA, MarketKR, "221000", "7785.71", "")
		p.Qty, p.LastBuyQty = "5", "5"
		a := NewLedger().Accounts[0]
		a.Positions = []Position{p}
		if ts, _ := v3Take(t, &a, MarketKR, appxBar("10:00", "230000", "240000")); !eqSold(soldOf(ts), []sold{{TradeTakeProfit, "10:00", "236571", "2"}}) {
			t.Errorf("trades %+v, want 2 @236571", soldOf(ts))
		}
	})
	// C37 · C38 · C39: 1단계 163,129 에서 4주는 못 팖, 7주는 1주, 물타기로 평단 152,608 이면 단계도 내려감(1단계 160,701 — 고가 161,000 에서 매도).
	t.Run("C37 4 shares hold at step 1", func(t *testing.T) {
		a := appxB("4", "155036")
		if ts, _ := v3Take(t, a, MarketKR, appxBar("10:00", "160000", "163200")); len(ts) != 0 {
			t.Errorf("trades %+v, want none", soldOf(ts))
		}
	})
	t.Run("C38 7 shares sell 1 at step 1", func(t *testing.T) {
		a := appxB("7", "155036")
		if ts, _ := v3Take(t, a, MarketKR, appxBar("10:00", "160000", "163200")); !eqSold(soldOf(ts), []sold{{TradeTakeProfit, "10:00", "163129", "1"}}) {
			t.Errorf("trades %+v, want 1 @163129", soldOf(ts))
		}
	})
	t.Run("C39 lowered average lowers the step", func(t *testing.T) {
		a := appxB("7", "155036")
		a.Positions[0].AvgPrice = "152608.0000" // 물타기 뒤 평단(진입가 · 손절선은 그대로)
		if ts, _ := v3Take(t, a, MarketKR, appxBar("10:00", "155000", "161000")); !eqSold(soldOf(ts), []sold{{TradeTakeProfit, "10:00", "160701", "1"}}) {
			t.Errorf("trades %+v, want 1 @160701", soldOf(ts))
		}
	})
	// C51 ~ C56: 누적. 4주 1단계 → 누적 4/7(넷째 자리 0.5714) · 1단계 기록 · 같은 단계 재판정 그대로 · 2단계(171,222)에서 1주 · 나머지 1/7
	// (부록 0.1428 은 넷째 자리로 자른 0.5714 두 번의 산물 — 1/7 의 넷째 자리 반올림은 0.1429: 불일치로 대조표에 적음) · 7주는 2단계에서 2주.
	// C60: 사다리 시작값이 없으면 판정 시작 보유(4)를 저장함.
	t.Run("C51-C55 and C60 accumulate 4 shares", func(t *testing.T) {
		a := appxB("4", "155036")
		v3Take(t, a, MarketKR, appxBar("10:00", "160000", "163200"))
		p := a.Positions[0]
		if p.StepAccumQty != "4/7" || ratio(p.StepAccumQty).FloatString(4) != "0.5714" || p.SellSteps != 1 || p.LadderBase != "4" {
			t.Fatalf("C51/C52/C60: accum %q steps %d base %q, want 4/7 (0.5714) / 1 / 4", p.StepAccumQty, p.SellSteps, p.LadderBase)
		}
		if ts, _ := v3Take(t, a, MarketKR, appxBar("10:01", "160000", "163200")); len(ts) != 0 || a.Positions[0].StepAccumQty != "4/7" {
			t.Fatalf("C53: trades %+v accum %q, want none / 4/7", soldOf(ts), a.Positions[0].StepAccumQty)
		}
		ts, _ := v3Take(t, a, MarketKR, appxBar("10:02", "160000", "171500"))
		if !eqSold(soldOf(ts), []sold{{TradeTakeProfit, "10:02", "171222", "1"}}) {
			t.Fatalf("C54: trades %+v, want 1 @171222", soldOf(ts))
		}
		if got := a.Positions[0].StepAccumQty; got != "1/7" {
			t.Errorf("C55: accum %q, want 1/7 (appendix 0.1428)", got)
		}
	})
	t.Run("C56 7 shares two steps sell 2", func(t *testing.T) {
		a := appxB("7", "155036")
		ts, _ := v3Take(t, a, MarketKR, appxBar("10:00", "160000", "171500"))
		if !eqSold(soldOf(ts), []sold{{TradeTakeProfit, "10:00", "163129", "1"}, {TradeTakeProfit, "10:00", "171222", "1"}}) {
			t.Errorf("trades %+v, want 1 @163129 and 1 @171222 (2 in total)", soldOf(ts))
		}
	})
	// C57 · C58: 8.5 단계 가격(155,036 + 8.5 × 8,093 = 223,826.5 → 고가 223,827). 7단계까지 판 기록이 있으면 매도 없음(「사다리 소진」 한 줄),
	// 새 7주 포지션이면 1 ~ 7 단계 가격에 1주씩 7주.
	t.Run("C57 step 8.5 after step 7 sells nothing", func(t *testing.T) {
		a := appxB("7", "155036")
		a.Positions[0].LadderBase, a.Positions[0].SellSteps, a.Positions[0].StepAccumQty = "7", 7, "0"
		ts, ev := v3Take(t, a, MarketKR, appxBar("10:00", "160000", "223827"))
		if len(ts) != 0 || len(ev) != 1 || ev[0].Reason != ReasonLadderExhausted {
			t.Errorf("trades %+v events %+v, want none and one ladder_exhausted", soldOf(ts), ev)
		}
	})
	t.Run("C58 first reach at step 8.5 sells 7 up to step 7", func(t *testing.T) {
		a := appxB("7", "155036")
		ts, _ := v3Take(t, a, MarketKR, appxBar("10:00", "160000", "223827"))
		total := ratio("0")
		for _, tr := range ts {
			total = add(total, mustRat(tr.Qty))
		}
		if len(ts) != 7 || total.Cmp(ratio("7")) != 0 || ts[6].Level != "211687" {
			t.Errorf("trades %+v, want 7 fills of 1 up to step 7 (211687)", soldOf(ts))
		}
	})
	// C59: 사다리 시작 7주에서 1단계 매도 뒤 보유 6 · 2단계 → 분모는 7 이라 1주.
	t.Run("C59 base 7 holding 6 sells 1 at step 2", func(t *testing.T) {
		a := appxB("6", "155036")
		a.Positions[0].LadderBase, a.Positions[0].SellSteps, a.Positions[0].StepAccumQty = "7", 1, "0"
		if ts, _ := v3Take(t, a, MarketKR, appxBar("10:00", "160000", "171500")); !eqSold(soldOf(ts), []sold{{TradeTakeProfit, "10:00", "171222", "1"}}) {
			t.Errorf("trades %+v, want 1 @171222", soldOf(ts))
		}
	})
}
