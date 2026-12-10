package main

// v4_test.go 는 V4 로트(tasks 3.26)의 시험임: 국면 악화 회차의 상한 초과 정정 매도(모든 계좌 · 큰 종목부터) · 상한 + 10%p 초과 알림 ·
// 국면 판정 불가 3회 연속 알림 · 정정 매도 체결의 올림 기록 · 레인 B 사다리 칸 불변 · 뒤 단계 잔여 부족.
// 기대값 출처 — 「사람」: D10 82 G2 「판정마다, 큰 종목부터, 모든 계좌.」 · 「논리 손절·손절 신호가 붙은 종목이 있으면 그 종목을 먼저 팔아 초과분을
// 줄인다. 초과분이 그 매도로 해소되면 추가 정정은 하지 않는다.」 · D10 105 (가) 「정정 매도는 「국면이 악화되어 상한이 내려간 회차」 하나뿐이다.」 ·
// 「상한을 10%p 넘게 넘으면 … 팔지 않고 그 사실만 보고한다」 · (나) 「판정 불가 회차에는 축소 0.」 · 「판정 불가가 3거래일 연속이면 알린다.」 ·
// (다) 「뒤 단계에서 팔 수량이 모자라면 남은 보유만 판다(0이면 그 단계는 건너뛴 것으로 기록)」 · 세부 「전일 종가 평가액 큰 순(같으면 종목코드 순) ·
// 넘는 만큼만 · 이미 매도 신호 붙은 종목 먼저 · 상한은 매수 때와 같은 값」 · 「A·B 원화는 1주 단위 올림, A 달러는 0.01주 단위 올림」 ·
// D10 106 「체결 기록에 「올림 축소 — 넘는 만큼보다 n주 더」를 남겨라」. 「Manager」: 알림은 판정된 날에만 · 3회 연속은 신호 단계 기준(D10 106 승인).
// 종목 기호 · 숫자는 전부 지어낸 값임.

import (
	"strings"
	"testing"
)

// v4Ctx 는 종목마다 평평한 260 봉(종가 = 평가 가격)의 신호 단계 문맥임. 국면은 방어 · 판정됨(공격에서 악화) — 시험이 악화 · 판정 불가를 고침.
func v4Ctx(t *testing.T, m Market, marks map[string]string) *dayCtx {
	t.Helper()
	specs := map[string][]dspec{}
	for sym, px := range marks {
		specs[sym] = flatSpecs(px, 260)
	}
	sc, d := laneAScenario(t, m, specs)
	c := ctxFor(t, sc.input(d, nil, nil))
	c.regime.Regime, c.regime.Code, c.prevRegime, c.worsened = RegimeDefense, "", RegimeOffense, true
	return c
}

// v4Pos 는 계좌 id 의 포지션 하나임(레인 A 는 차수 1, 레인 B 는 레그 1 — CheckRecords 모양).
func v4Pos(id string, m Market, sym, qty, avg string) Position {
	if id == AccountA {
		return withStopPct(Position{Market: m, Symbol: sym, Sector: sym, Qty: qty, AvgPrice: avg, Invested: "0", LastBuyPrice: avg, LastBuyQty: qty, Tranche: 1}, 12)
	}
	p := bPosition(sym, qty, avg)
	p.Sector = sym
	return p
}

// v4Signals 는 계좌 레인의 신호 단계 하나를 돌림.
func v4Signals(t *testing.T, a *Account, c *dayCtx, log *DayLog) {
	t.Helper()
	var err error
	if a.ID == AccountA {
		err = a.laneASignals(c, evalLaneA(c), log)
	} else {
		err = a.laneBSignals(c, evalLaneB(c), log)
	}
	if err != nil {
		t.Fatal(err)
	}
}

// v4Sells 는 계좌의 매도 주문(종목 · 수량 · 사유 · 올림 전 필요 수량)임.
func v4Sells(a Account) []Order {
	var out []Order
	for _, o := range a.Orders {
		if o.Side == SideSell {
			out = append(out, Order{Symbol: o.Symbol, Qty: o.Qty, Reason: o.Reason, ReduceNeed: o.ReduceNeed})
		}
	}
	return out
}

var v4Accounts = []int{0, 1, 2} // A · B · B-noavg

// TestV4ReduceLargestFirstAllAccounts 는 악화 회차 정정이 세 계좌 모두에서 전일 종가 평가액 큰 순(같으면 종목코드 순)임을 고정함(사람 D10 82 G2 ·
// D10 105 세부). 픽스처는 손실 순서와 갈리게 둠: 가장 큰 종목은 수익 중, 작은 종목은 손실 중. 수량은 넘는 만큼을 1주 단위 올림(원화).
func TestV4ReduceLargestFirstAllAccounts(t *testing.T) {
	type pos struct{ sym, qty, avg string }
	cases := []struct {
		name   string
		cash   string
		marks  map[string]string
		pos    []pos
		want   []Order
		detail string
	}{
		// 총자산 3,000,000 · 노출 2,000,000 · 방어 50% → 500,000 초과. 큰 X(1,100,000, +10%) 부터 ceil(500,000 ÷ 1,100 = 454.54…) = 455주
		// (손실 큰 순이면 Y 556주). 올림 전 필요 수량 5000/11.
		{"largest first, not loss first", "1000000", map[string]string{"X": "1100", "Y": "900"},
			[]pos{{"X", "1000", "1000.0000"}, {"Y", "1000", "1000.0000"}},
			[]Order{{Symbol: "X", Qty: "455", Reason: "regime_reduce", ReduceNeed: "5000/11"}},
			"cap_from=0.90 cap=0.50 exposure=2000000 reason_sells=0 reduce=500500"},
		// 현금 0 · 노출 300,000 → 150,000 초과. X(110,000) 전량 100주(필요 136.36… 이 보유를 넘어 보유 전량) → Z(100,000) 40주.
		// 손실 큰 순이면 Y(−10%) 부터, 작은 순이면 Y(90,000) 부터.
		{"spills to the next largest", "0", map[string]string{"X": "1100", "Y": "900", "Z": "1000"},
			[]pos{{"X", "100", "1000.0000"}, {"Y", "100", "1000.0000"}, {"Z", "100", "1000.0000"}},
			[]Order{{Symbol: "X", Qty: "100", Reason: "regime_reduce", ReduceNeed: "1500/11"}, {Symbol: "Z", Qty: "40", Reason: "regime_reduce", ReduceNeed: "40"}},
			"cap_from=0.90 cap=0.50 exposure=300000 reason_sells=0 reduce=150000"},
		// 같은 평가액 1,000,000 두 종목 → 종목코드 순 X 먼저 500주(손실 큰 순이면 Y — 평단 1100 이라 −9%).
		{"tie by symbol", "1000000", map[string]string{"X": "1000", "Y": "1000"},
			[]pos{{"X", "1000", "900.0000"}, {"Y", "1000", "1100.0000"}},
			[]Order{{Symbol: "X", Qty: "500", Reason: "regime_reduce", ReduceNeed: "500"}},
			"cap_from=0.90 cap=0.50 exposure=2000000 reason_sells=0 reduce=500000"},
		// 가격 순과 평가액 순이 갈림: X 100주 × 2,000 = 200,000 · Y 1,000주 × 1,000 = 1,000,000, 현금 0 → 600,000 초과.
		// 평가액 큰 Y 가 혼자 600주로 덮음(가격 순이면 비싼 X 100주 전량 + Y 400주 — 수량 아닌 평가액이 순서임을 고정).
		{"value not price", "0", map[string]string{"X": "2000", "Y": "1000"},
			[]pos{{"X", "100", "1000.0000"}, {"Y", "1000", "1000.0000"}},
			[]Order{{Symbol: "Y", Qty: "600", Reason: "regime_reduce", ReduceNeed: "600"}},
			"cap_from=0.90 cap=0.50 exposure=1200000 reason_sells=0 reduce=600000"},
	}
	for _, cs := range cases {
		for _, i := range v4Accounts {
			c := v4Ctx(t, MarketKR, cs.marks)
			a := NewLedger().Accounts[i]
			a.Cash[MarketKR] = cs.cash
			for _, p := range cs.pos {
				a.Positions = append(a.Positions, v4Pos(a.ID, MarketKR, p.sym, p.qty, p.avg))
			}
			log := DayLog{Trades: map[string][]Trade{}}
			v4Signals(t, &a, c, &log)
			if got := jsonOf(t, v4Sells(a)); got != jsonOf(t, cs.want) {
				t.Errorf("%s %s: sells %s, want %s", cs.name, a.ID, got, jsonOf(t, cs.want))
			}
			e := eventsOf([]DayLog{log}, EventRegimeReduce)
			if len(e) != 1 || e[0].Account != a.ID || e[0].Reason != "offense→defense" || e[0].Detail != cs.detail {
				t.Errorf("%s %s: regime_reduce %+v, want one offense→defense %q", cs.name, a.ID, e, cs.detail)
			}
		}
	}
}

// TestV4ReasonSellsCountFirstLaneB 는 레인 B 의 매도 신호(논리 손절 정리 — laneBSignals 가 sells 에 넣는 자리)가 먼저 세어짐을 고정함(사람 D10 82 G2
// 「그 종목을 먼저 팔아 초과분을 줄인다. 초과분이 그 매도로 해소되면 추가 정정은 하지 않는다」). 작은 Y 에 신호가 붙어도 Y 가 먼저.
func TestV4ReasonSellsCountFirstLaneB(t *testing.T) {
	stop := "audit_nonclean"
	cases := []struct {
		name   string
		cash   string
		yQty   string
		want   []Order
		detail string
	}{
		// 총자산 3,000,000 · 노출 2,000,000 → Y 900,000 정리 뒤 1,100,000 ≤ 1,500,000 — 추가 정정 0.
		{"reason sell clears the excess", "1000000", "1000", []Order{{Symbol: "Y", Qty: "1000", Reason: "logic_stop:" + stop}},
			"cap_from=0.90 cap=0.50 exposure=2000000 reason_sells=900000 reduce=0"},
		// 총자산 1,390,000 · 노출 1,190,000 · 상한 695,000 → Y 90,000 정리 뒤 1,100,000 → X 에서 405,000 ÷ 1,100 = 368.18… → 369주.
		{"reason sell is not enough", "200000", "100", []Order{{Symbol: "X", Qty: "369", Reason: "regime_reduce", ReduceNeed: "4050/11"}, {Symbol: "Y", Qty: "100", Reason: "logic_stop:" + stop}},
			"cap_from=0.90 cap=0.50 exposure=1190000 reason_sells=90000 reduce=405900"},
	}
	for _, cs := range cases {
		for _, i := range []int{1, 2} {
			c := v4Ctx(t, MarketKR, map[string]string{"X": "1100", "Y": "900"})
			c.in.CandidatesB = []CandidateB{{Symbol: "Y", LogicStop: &stop}}
			a := NewLedger().Accounts[i]
			a.Cash[MarketKR] = cs.cash
			a.Positions = []Position{v4Pos(a.ID, MarketKR, "X", "1000", "1000.0000"), v4Pos(a.ID, MarketKR, "Y", cs.yQty, "1000.0000")}
			log := DayLog{Trades: map[string][]Trade{}}
			v4Signals(t, &a, c, &log)
			if got := jsonOf(t, v4Sells(a)); got != jsonOf(t, cs.want) {
				t.Errorf("%s %s: sells %s, want %s", cs.name, a.ID, got, jsonOf(t, cs.want))
			}
			if e := eventsOf([]DayLog{log}, EventRegimeReduce); len(e) != 1 || e[0].Detail != cs.detail {
				t.Errorf("%s %s: regime_reduce %+v, want %q", cs.name, a.ID, e, cs.detail)
			}
		}
	}
}

// TestV4NoReduceUnlessWorsened 는 상한을 넘었어도 악화 회차가 아니면 정정 주문 0 임을 고정함(사람 D10 105 (가) 「그래서 90.8%는 90.8%로 둔다」 ·
// (나) 「판정 불가 회차에는 축소 0.」) — 세 계좌. 노출 66.7% 는 방어 50% 를 넘음. 판정 불가일은 상한을 모르므로 알림도 없음(Manager, D10 106 승인).
func TestV4NoReduceUnlessWorsened(t *testing.T) {
	for _, cs := range []struct {
		name     string
		worsened bool
		unjudged bool
	}{
		{"judged, not worsened", false, false},
		{"unjudged", false, true},
	} {
		for _, i := range v4Accounts {
			c := v4Ctx(t, MarketKR, map[string]string{"X": "1100", "Y": "900"})
			c.worsened, c.unjudged = cs.worsened, cs.unjudged
			if !cs.worsened {
				c.prevRegime = RegimeDefense // 방어 → 방어(상한 그대로) — 정정 회차는 이전 상한에서 나옴(V4b, D10 108 2번)
			}
			if cs.unjudged {
				c.regime.Code = ReasonRegimeBarStale
			}
			a := NewLedger().Accounts[i]
			a.Cash[MarketKR] = "1000000" // 총자산 3,000,000 · 노출 2,000,000(66.7%) — 방어 50% 초과
			a.Positions = []Position{v4Pos(a.ID, MarketKR, "X", "1000", "1000.0000"), v4Pos(a.ID, MarketKR, "Y", "1000", "1000.0000")}
			log := DayLog{Trades: map[string][]Trade{}}
			v4Signals(t, &a, c, &log)
			if b, _ := a.book(MarketKR, c.marks); b.exposure.Cmp(mul(ratio("0.5"), b.equity)) <= 0 {
				t.Fatalf("%s %s: fixture exposure not over the cap — the check would be vacuous", cs.name, a.ID)
			}
			if s := v4Sells(a); len(s) != 0 || len(eventsOf([]DayLog{log}, EventRegimeReduce)) != 0 {
				t.Errorf("%s %s: sells %+v events %+v, want no correction", cs.name, a.ID, s, log.Events)
			}
			if e := eventsOf([]DayLog{log}, EventCapExcess); cs.unjudged && len(e) != 0 {
				t.Errorf("%s %s: cap_excess %+v on an unjudged day", cs.name, a.ID, e)
			}
		}
	}
}

// TestV4ReduceUnitsUS 는 달러 정정 매도의 올림 단위가 0.01주이고 상한이 레인 A 매수 상한(laneACap — US 50% 제한 포함)임을 고정함
// (사람 D10 105 「A 달러는 0.01주 단위 올림. 0.11주짜리 포지션에 「1주 올림」을 쓰면 없는 수량이 된다」 · 「상한은 매수 때와 같은 값」).
func TestV4ReduceUnitsUS(t *testing.T) {
	cases := []struct {
		name   string
		regime string
		cash   string
		want   []Order
	}{
		// 총자산 15.31 · 노출 11.00 · 방어 50% → 3.345 초과 → 0.03345주 → 0.01 올림 0.04(0.0001 이면 0.0335, 1주면 보유 전량 0.11).
		{"0.11 share, cent-share unit", RegimeDefense, "4.31", []Order{{Symbol: "P", Qty: "0.0400", Reason: "regime_reduce", ReduceNeed: "669/20000"}}},
		// 공격 → 중립(5b 아님): 레인 A 상한 50%(RegimeCap 이면 70% — 노출 64.7% 라 정정 없음). 총자산 17.00 → 2.50 초과 → 0.025 → 0.03.
		{"US lane A cap 50% on neutral", RegimeNeutral, "6.00", []Order{{Symbol: "P", Qty: "0.0300", Reason: "regime_reduce", ReduceNeed: "1/40"}}},
	}
	for _, cs := range cases {
		c := v4Ctx(t, MarketUS, map[string]string{"P": "100.00"})
		c.regime.Regime = cs.regime
		a := NewLedger().Accounts[0]
		a.Cash[MarketUS] = cs.cash
		a.Positions = []Position{v4Pos(AccountA, MarketUS, "P", "0.1100", "100.0000")}
		log := DayLog{Trades: map[string][]Trade{}}
		v4Signals(t, &a, c, &log)
		if got := jsonOf(t, v4Sells(a)); got != jsonOf(t, cs.want) {
			t.Errorf("%s: sells %s, want %s", cs.name, got, jsonOf(t, cs.want))
		}
	}
}

// TestV4CapExcessAlert 는 판정된 악화 아닌 날 노출이 상한 + 10%p 를 「넘으면」 사건 한 줄만 남기고 주문 0 임을 고정함(사람 D10 105 (가) 「상한을
// 10%p 넘게 넘으면 … 팔지 않고 그 사실만 보고한다」). 같으면 없음, 상한 초과지만 10%p 안이면 없음, 악화일 · 판정 불가일은 없음(Manager, D10 106 승인).
func TestV4CapExcessAlert(t *testing.T) {
	cases := []struct {
		name               string
		cash, mark         string
		worsened, unjudged bool
		detail             string // "" = 사건 없음
	}{
		{"exactly cap + 10%p", "1200000", "1800", false, false, ""},
		{"just over cap + 10%p", "1199999", "1800", false, false, "cap=0.50 exposure=1800000 equity=2999999"},
		{"over cap within 10%p", "900000", "1100", false, false, ""},
		{"worsened day", "1199999", "1800", true, false, ""},
		{"unjudged day", "1199999", "1800", false, true, ""},
	}
	for _, cs := range cases {
		for _, i := range v4Accounts {
			c := v4Ctx(t, MarketKR, map[string]string{"X": cs.mark})
			c.worsened, c.unjudged = cs.worsened, cs.unjudged
			if !cs.worsened {
				c.prevRegime = RegimeDefense // 방어 → 방어(상한 그대로) — 정정 회차는 이전 상한에서 나옴(V4b, D10 108 2번)
			}
			if cs.unjudged {
				c.regime.Code = ReasonMA200Unavailable
			}
			a := NewLedger().Accounts[i]
			a.Cash[MarketKR] = cs.cash
			a.Positions = []Position{v4Pos(a.ID, MarketKR, "X", "1000", cs.mark+".0000")}
			log := DayLog{Trades: map[string][]Trade{}}
			v4Signals(t, &a, c, &log)
			e := eventsOf([]DayLog{log}, EventCapExcess)
			switch {
			case cs.detail == "" && len(e) != 0:
				t.Errorf("%s %s: cap_excess %+v, want none", cs.name, a.ID, e)
			case cs.detail != "" && (len(e) != 1 || e[0].Account != a.ID || e[0].Market != MarketKR || e[0].Reason != RegimeDefense || e[0].Detail != cs.detail):
				t.Errorf("%s %s: cap_excess %+v, want one %q", cs.name, a.ID, e, cs.detail)
			}
			if !cs.worsened && len(v4Sells(a)) != 0 {
				t.Errorf("%s %s: sells %+v, want none (alert only)", cs.name, a.ID, v4Sells(a))
			}
		}
	}
}

// v4SellOrder 는 시가 매도 주문 하나임.
func v4SellOrder(sym, qty, reason, need string) Order {
	return Order{Market: MarketKR, Symbol: sym, Side: SideSell, Kind: OrderOpen, Qty: qty, Reason: reason, ReduceNeed: need, SignalDate: "2026-02-02"}
}

// TestV4RoundUpExtraOnFill 는 정정 매도 체결의 「넘는 만큼보다 더 판 수량」 기록을 고정함(사람 D10 106 「올림이라 상한보다 조금 더 팔 수 있다 …
// 체결 기록에 「올림 축소 — 넘는 만큼보다 n주 더」를 남겨라」). 더 판 수량 = 실제 판 수량 − 올림 전 필요 수량, 0 이하면 칸 없음(정확히 나눠짐 ·
// 보유 전량으로 잘림). 다른 매도 체결의 JSON 에는 칸이 생기지 않음.
func TestV4RoundUpExtraOnFill(t *testing.T) {
	cases := []struct {
		name  string
		acct  int
		held  string
		order Order
		qty   string
		extra string
	}{
		{"rounded up 455 over 5000/11", 1, "1000", v4SellOrder("X", "455", "regime_reduce", "5000/11"), "455", "5/11"},
		{"lane A same path", 0, "1000", v4SellOrder("X", "455", "regime_reduce", "5000/11"), "455", "5/11"},
		{"exact need", 1, "1000", v4SellOrder("X", "455", "regime_reduce", "455"), "455", ""},
		{"clipped to holdings", 1, "400", v4SellOrder("X", "455", "regime_reduce", "5000/11"), "400", ""},
		{"other sell", 1, "1000", v4SellOrder("X", "1000", "logic_stop:audit_nonclean", ""), "1000", ""},
	}
	for _, cs := range cases {
		b := newFillBench(t)
		b.stock("X", "1000", "1000", nil)
		a := &b.l.Accounts[cs.acct]
		a.Positions = []Position{v4Pos(a.ID, MarketKR, "X", cs.held, "1000.0000")}
		a.Orders = []Order{cs.order}
		_, log := b.run()
		ts := log.Trades[a.ID]
		if len(ts) != 1 || ts[0].Kind != TradeOpenSell || ts[0].Qty != cs.qty || ts[0].RoundUpExtra != cs.extra {
			t.Errorf("%s: trades %+v, want one open_sell %s with round_up_extra %q", cs.name, ts, cs.qty, cs.extra)
			continue
		}
		if has := strings.Contains(jsonOf(t, ts[0]), "round_up_extra"); has != (cs.extra != "") {
			t.Errorf("%s: trade json %s — round_up_extra field present=%v", cs.name, jsonOf(t, ts[0]), has)
		}
	}
}

// TestV4LadderFieldsUnchangedByCorrection 는 정정 매도 체결이 레인 B 사다리 칸(시작값 · 누적분 · 단계 번호 · 소진 · 늦은 레그 잔여)을 바꾸지 않음을
// 고정함(사람 D10 105 (다) 「사다리 칸(시작값 · 누적분 · 단계 번호)은 건드리지 않는다」 · 「2번(시작값을 줄인다)은 … 안 간다」). 체결 전후 바이트 비교.
func TestV4LadderFieldsUnchangedByCorrection(t *testing.T) {
	ladder := func(p Position) string {
		return jsonOf(t, Position{SellSteps: p.SellSteps, LadderBase: p.LadderBase, StepAccumQty: p.StepAccumQty, LadderExhausted: p.LadderExhausted, UnsoldFromLateLegs: p.UnsoldFromLateLegs})
	}
	for _, i := range []int{1, 2} {
		b := newFillBench(t)
		b.stock("X", "1000", "1000", nil) // 3단계 가격 1000 + 3 × 50 = 1150 에 안 닿음
		a := &b.l.Accounts[i]
		p := v4Pos(a.ID, MarketKR, "X", "1000", "1000.0000")
		p.SellSteps, p.LadderBase, p.StepAccumQty, p.UnsoldFromLateLegs = 2, "1400", "2/7", "3/7"
		a.Positions = []Position{p}
		a.Orders = []Order{v4SellOrder("X", "455", "regime_reduce", "5000/11")}
		before := ladder(p)
		l, log := b.run()
		if ts := log.Trades[a.ID]; len(ts) != 1 || ts[0].Qty != "455" {
			t.Fatalf("%s: trades %+v, want the 455 correction sell", a.ID, ts)
		}
		after := l.Accounts[i].Positions
		if len(after) != 1 || after[0].Qty != "545" || ladder(after[0]) != before {
			t.Errorf("%s: position %+v, want qty 545 with ladder fields %s unchanged", a.ID, after, before)
		}
	}
}

// TestV4LaterStepSellsOnlyRemaining 는 (다) 경로를 고정함(사람 D10 105 (다) 「정정으로 판 몫 때문에 뒤 단계에서 팔 수량이 모자라면 남은 보유만 판다」):
// 시작값 1400(단계 몫 200)인 포지션을 정정이 900주 팔아 100주가 남은 뒤 같은 날 7단계(1000 + 7 × 50 = 1350)에 닿으면 100주만 팔고 닫힘.
// 정정이 보유 전량을 팔면 포지션이 닫혀 뒤 단계 판정 자체가 없음(보유 0 인 포지션은 장부에 없음 — v4-path-check.txt 1-3).
func TestV4LaterStepSellsOnlyRemaining(t *testing.T) {
	for _, cs := range []struct {
		name string
		sell string
		want []string
	}{
		{"shortfall sells the rest", "900", []string{"09:01 open_sell 900@1000", "10:00 take_profit 100@1350"}},
		{"correction sold everything", "1000", []string{"09:01 open_sell 1000@1000"}},
	} {
		b := newFillBench(t)
		b.stock("X", "1000", "1000", map[string]Bar{"10:00": {Open: "1340", High: "1360", Low: "1340", Close: "1350", Volume: "100"}})
		a := &b.l.Accounts[1]
		p := v4Pos(a.ID, MarketKR, "X", "1000", "1000.0000")
		p.SellSteps, p.LadderBase = 6, "1400"
		a.Positions = []Position{p}
		a.Orders = []Order{v4SellOrder("X", cs.sell, "regime_reduce", cs.sell)}
		l, log := b.run()
		if got := kinds(log.Trades[AccountB]); strings.Join(got, ",") != strings.Join(cs.want, ",") {
			t.Errorf("%s: trades %v, want %v", cs.name, got, cs.want)
		}
		if n := len(l.Accounts[1].Positions); n != 0 {
			t.Errorf("%s: positions %+v, want closed", cs.name, l.Accounts[1].Positions)
		}
	}
}

// TestV4RegimeUnjudgedStreakLine 는 국면 판정 불가 3회 연속 알림을 고정함(사람 D10 105 (나) 「판정 불가가 3거래일 연속이면 알린다. 사유 코드는 기존 코드를
// 재사용하고 새 문구를 만들지 마라」). 세는 단위는 그 시장의 신호 단계(Manager, D10 106 승인) — 사이에 판정된 날이 끼면 끊김. 2회 연속은 줄 없음.
// 문구는 기존 「국면 판정 불가(데이터 결손)」 · 「연속 3회」 · 「사유」 · 「**경고**」 를 이어 씀(unjudgedStreakLine 의 꼴).
func TestV4RegimeUnjudgedStreakLine(t *testing.T) {
	days := []string{"2027-01-04", "2027-01-05", "2027-01-06", "2027-01-07", "2027-01-08"}
	stale := &RegimeResult{Regime: RegimeDefense, Code: ReasonRegimeBarStale}
	short := &RegimeResult{Regime: RegimeDefense, Code: ReasonMA200Unavailable}
	judged := &RegimeResult{Regime: RegimeDefense}
	const pre = "- 국면 판정 불가 연속 3회(데이터 결손 — 시장 · 날짜 · 사유 코드) — **경고**"
	cases := []struct {
		name string
		seq  []*RegimeResult
		want string // "" = 줄 없음
	}{
		{"two in a row", []*RegimeResult{judged, stale, stale, judged, judged}, ""},
		{"broken by a judged day", []*RegimeResult{stale, stale, judged, stale, stale}, ""},
		{"three in a row", []*RegimeResult{judged, stale, short, stale, judged}, pre + "\n  - KR 2027-01-05 · 2027-01-06 · 2027-01-07 · 사유 regime_bar_stale, ma200_unavailable\n"},
		{"four in a row keeps the last three", []*RegimeResult{judged, stale, stale, short, short}, pre + "\n  - KR 2027-01-06 · 2027-01-07 · 2027-01-08 · 사유 regime_bar_stale, ma200_unavailable (연속 4회)\n"},
	}
	for _, cs := range cases {
		root := t.TempDir()
		for i, d := range days {
			writeSynth(t, root, MarketKR, d, StageFills, synthStage{})
			writeSynth(t, root, MarketKR, d, stageSignals, synthStage{regime: cs.seq[i]})
		}
		head, _ := w3cbReport(t, root, days[len(days)-1])
		has := strings.Contains(head, "국면 판정 불가 연속")
		if cs.want == "" && has || cs.want != "" && !strings.Contains(head, cs.want) {
			t.Errorf("%s: head\n%s\nwant line %q", cs.name, head, cs.want)
		}
	}
}

// TestV4CapExcessReportLine 는 상한 + 10%p 초과 알림의 리포트 줄을 고정함(사람 D10 105 (가) 「팔지 않고 그 사실만 보고한다. 파는 결정은 그때 내가
// 판단해서 묻는다」 — 팔라는 말 없음): 계좌 · 시장마다 날짜 · 노출 비율 · 상한을 늘어놓음(Manager). 사건이 없으면 줄 없음.
func TestV4CapExcessReportLine(t *testing.T) {
	d1, d2 := "2027-01-04", "2027-01-05"
	ev := func(id, detail string) Event {
		return Event{Account: id, Market: MarketKR, Kind: EventCapExcess, Reason: RegimeDefense, Detail: detail}
	}
	root := t.TempDir()
	writeSynth(t, root, MarketKR, d1, StageFills, synthStage{})
	writeSynth(t, root, MarketKR, d1, stageSignals, synthStage{events: []Event{ev(AccountB, "cap=0.50 exposure=1800000 equity=2999999"), ev(AccountA, "cap=0.50 exposure=1836000 equity=3000000")}})
	writeSynth(t, root, MarketKR, d2, StageFills, synthStage{})
	writeSynth(t, root, MarketKR, d2, stageSignals, synthStage{events: []Event{ev(AccountA, "cap=0.50 exposure=1900000 equity=3000000")}})
	head, _ := w3cbReport(t, root, d2)
	w3cbWant(t, "head", head, "- 국면 상한 + 10%p 초과(cap_excess — 주문 없음 · 계좌 · 시장 · 날짜 · 노출 비율 / 상한) — **경고**\n"+
		"  - A KR 2027-01-04 61.2% / 50.0% · 2027-01-05 63.3% / 50.0%\n"+
		"  - B KR 2027-01-04 60.0% / 50.0%\n")
	for _, bad := range []string{"매도하", "팔아", "팔 것"} {
		if strings.Contains(head, bad) {
			t.Errorf("head advises selling (%q)", bad)
		}
	}
	empty := t.TempDir()
	writeSynth(t, empty, MarketKR, d1, StageFills, synthStage{})
	writeSynth(t, empty, MarketKR, d1, stageSignals, synthStage{})
	if head, _ := w3cbReport(t, empty, d1); strings.Contains(head, "국면 상한 + 10%p") {
		t.Errorf("cap excess line without events:\n%s", head)
	}
}

// TestV4CarriedSellCountsFirst 는 이월된 시가 매도(takeSells — 전날 못 채운 사유 매도)도 먼저 세어지고, 같은 종목을 더 줄이면 정정 주문 하나로 합쳐지며
// 올림 전 필요 수량에 이월분이 들어감을 고정함(세 계좌). X 100주 이월(110,000) 뒤 390,000 초과 → X 에서 354.54… 더 → 100 + 355 = 455주, 필요 5000/11.
func TestV4CarriedSellCountsFirst(t *testing.T) {
	for _, i := range v4Accounts {
		c := v4Ctx(t, MarketKR, map[string]string{"X": "1100", "Y": "900"})
		a := NewLedger().Accounts[i]
		a.Cash[MarketKR] = "1000000"
		a.Positions = []Position{v4Pos(a.ID, MarketKR, "X", "1000", "1000.0000"), v4Pos(a.ID, MarketKR, "Y", "1000", "1000.0000")}
		a.Orders = []Order{v4SellOrder("X", "100", "ma20_break", "")}
		log := DayLog{Trades: map[string][]Trade{}}
		v4Signals(t, &a, c, &log)
		want := []Order{{Symbol: "X", Qty: "455", Reason: "regime_reduce", ReduceNeed: "5000/11"}}
		if got := jsonOf(t, v4Sells(a)); got != jsonOf(t, want) {
			t.Errorf("%s: sells %s, want %s", a.ID, got, jsonOf(t, want))
		}
		if e := eventsOf([]DayLog{log}, EventRegimeReduce); len(e) != 1 || e[0].Detail != "cap_from=0.90 cap=0.50 exposure=2000000 reason_sells=110000 reduce=390500" {
			t.Errorf("%s: regime_reduce %+v", a.ID, e)
		}
	}
}

// TestV4FullySignalledLargestIsSkipped 는 이미 전량 매도 신호가 붙은 가장 큰 종목을 건너뛰고(정정 주문으로 바꾸지 않음 · 필요 수량을 싣지 않음)
// 다음 큰 종목을 줄임을 고정함(레인 B). 현금 0 · Y 800,000(논리 손절) · X 700,000 · Z 600,000 → Y 정리 뒤 1,300,000 > 1,050,000 → X 250주.
func TestV4FullySignalledLargestIsSkipped(t *testing.T) {
	stop := "audit_nonclean"
	for _, i := range []int{1, 2} {
		c := v4Ctx(t, MarketKR, map[string]string{"X": "1000", "Y": "1000", "Z": "1000"})
		c.in.CandidatesB = []CandidateB{{Symbol: "Y", LogicStop: &stop}}
		a := NewLedger().Accounts[i]
		a.Cash[MarketKR] = "0"
		a.Positions = []Position{v4Pos(a.ID, MarketKR, "X", "700", "1000.0000"), v4Pos(a.ID, MarketKR, "Y", "800", "1000.0000"), v4Pos(a.ID, MarketKR, "Z", "600", "1000.0000")}
		log := DayLog{Trades: map[string][]Trade{}}
		v4Signals(t, &a, c, &log)
		want := []Order{{Symbol: "X", Qty: "250", Reason: "regime_reduce", ReduceNeed: "250"}, {Symbol: "Y", Qty: "800", Reason: "logic_stop:" + stop}}
		if got := jsonOf(t, v4Sells(a)); got != jsonOf(t, want) {
			t.Errorf("%s: sells %s, want %s", a.ID, got, jsonOf(t, want))
		}
		if e := eventsOf([]DayLog{log}, EventRegimeReduce); len(e) != 1 || e[0].Detail != "cap_from=0.90 cap=0.50 exposure=2100000 reason_sells=800000 reduce=250000" {
			t.Errorf("%s: regime_reduce %+v", a.ID, e)
		}
	}
}

// TestV4ReduceNeedRejectedWhenBroken 는 주문의 올림 전 필요 수량이 깨진 값이면 원장을 읽을 때 거절함을 고정함(체결 때 mustATR panic 대신 오류).
func TestV4ReduceNeedRejectedWhenBroken(t *testing.T) {
	for _, bad := range []string{"abc", "0", "-1", "1/0x"} {
		b := newFillBench(t)
		b.stock("X", "1000", "1000", nil)
		a := &b.l.Accounts[1]
		a.Positions = []Position{v4Pos(a.ID, MarketKR, "X", "1000", "1000.0000")}
		a.Orders = []Order{v4SellOrder("X", "455", "regime_reduce", bad)}
		if _, _, err := b.runErr(); err == nil || !strings.Contains(err.Error(), "reduce_need") {
			t.Errorf("reduce_need %q: err %v, want a reduce_need rejection", bad, err)
		}
	}
}
