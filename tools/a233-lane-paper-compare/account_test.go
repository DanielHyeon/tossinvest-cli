package main

import (
	"math/big"
	"strings"
	"testing"

	"github.com/JungHoonGhae/tossinvest-cli/internal/costs"
)

// TestMoneyRounding 은 KR 정수 주·원, US 수량 4자리 내림·금액 센트 반올림(half-up)을 고정함(design D4, D10-1).
func TestMoneyRounding(t *testing.T) {
	cases := []struct {
		name string
		got  string
		want string
	}{
		{"US qty floor 3.33339", fmtQty(MarketUS, floorTo(ratio("3.33339"), qtyUnit[MarketUS])), "3.3333"},
		{"US qty floor 10/3", fmtQty(MarketUS, floorTo(quo(ratio("10"), ratio("3")), qtyUnit[MarketUS])), "3.3333"},
		{"KR qty floor 629.99", fmtQty(MarketKR, floorTo(ratio("629.99"), qtyUnit[MarketKR])), "629"},
		{"US cents half-up 0.005", fmtMoney(MarketUS, roundTo(ratio("0.005"), moneyUnit[MarketUS])), "0.01"},
		{"US cents 0.0049", fmtMoney(MarketUS, roundTo(ratio("0.0049"), moneyUnit[MarketUS])), "0.00"},
		{"US cents 12.345", fmtMoney(MarketUS, roundTo(ratio("12.345"), moneyUnit[MarketUS])), "12.35"},
		{"KR won half-up 798.5", fmtMoney(MarketKR, roundTo(ratio("798.5"), moneyUnit[MarketKR])), "799"},
		{"KR won 798.49", fmtMoney(MarketKR, roundTo(ratio("798.49"), moneyUnit[MarketKR])), "798"},
		{"ceil 302.82", fmtQty(MarketKR, ceilTo(ratio("302.82"), qtyUnit[MarketKR])), "303"},
		{"ceil exact 303", fmtQty(MarketKR, ceilTo(ratio("303"), qtyUnit[MarketKR])), "303"},
		{"US price ceil 880.001", fmtPrice(MarketUS, ceilTo(ratio("880.001"), priceUnit[MarketUS])), "880.01"},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("%s = %s, want %s", c.name, c.got, c.want)
		}
	}
}

// TestTradeFeeExcludesFX 는 각 레그 비용 = costs.DefaultModel 수수료 + 세금(환전 비용 제외)임을 고정함.
func TestTradeFeeExcludesFX(t *testing.T) {
	cases := []struct {
		m        Market
		side     costs.Side
		notional string
		want     string
	}{
		{MarketKR, costs.SideBuy, "1000000", "1000"},
		{MarketKR, costs.SideSell, "1000000", "4000"},
		{MarketKR, costs.SideBuy, "798830", "799"}, // 798.83 → 799
		{MarketUS, costs.SideBuy, "100.00", "0.50"},
		{MarketUS, costs.SideSell, "100.00", "0.60"},
	}
	for _, c := range cases {
		got, err := tradeFee(c.m, c.side, ratio(c.notional))
		if err != nil {
			t.Fatalf("tradeFee: %v", err)
		}
		if fmtMoney(c.m, got) != c.want {
			t.Errorf("tradeFee(%s %s %s) = %s, want %s", c.m, c.side, c.notional, fmtMoney(c.m, got), c.want)
		}
	}
}

// TestNewLedgerSeed 는 세 계좌가 같은 시드(원화 3,000,000 + 달러 100)로 시작함을 고정함.
func TestNewLedgerSeed(t *testing.T) {
	l := NewLedger()
	mustLen(t, "accounts", l.Accounts, 3)
	for i, id := range []string{AccountA, AccountB, AccountBNoAvg} {
		a := l.Accounts[i]
		if a.ID != id || a.Cash[MarketKR] != "3000000" || a.Cash[MarketUS] != "100.00" {
			t.Errorf("account %d = %s %v, want %s 3000000/100.00", i, a.ID, a.Cash, id)
		}
	}
	if err := CheckRecords(l, DayLog{}); err != nil {
		t.Errorf("seed ledger rejected: %v", err)
	}
}

// TestCheckRecordsBuyFields 는 매수 기록 관문을 고정함(spec 「한 매수가 두 필드를 가짐」, design D6).
func TestCheckRecordsBuyFields(t *testing.T) {
	cases := []struct {
		name    string
		id      string
		leg, tr int
		ok      bool
	}{
		{"B leg only", AccountB, 1, 0, true},
		{"B averaging only", AccountB, 0, 2, true},
		{"B both", AccountB, 1, 1, false},
		{"B neither", AccountB, 0, 0, false},
		{"B leg 4", AccountB, 4, 0, false},
		{"B averaging 4", AccountB, 0, 4, false},
		{"noavg leg", AccountBNoAvg, 2, 0, true},
		{"noavg averaging", AccountBNoAvg, 0, 1, false},
		{"A plain", AccountA, 0, 0, true},
		{"A with leg", AccountA, 1, 0, false},
	}
	for _, c := range cases {
		log := DayLog{Trades: map[string][]Trade{c.id: {{Market: MarketKR, Symbol: "X", Side: SideBuy, Leg: c.leg, AveragingTranche: c.tr}}}}
		err := CheckRecords(NewLedger(), log)
		if (err == nil) != c.ok {
			t.Errorf("%s: trade CheckRecords err = %v, want ok=%v", c.name, err, c.ok)
		}
		l := NewLedger()
		idx := map[string]int{AccountA: 0, AccountB: 1, AccountBNoAvg: 2}[c.id]
		// 주문 모양(종류별 필드)은 맞춰 두고 필드 분리만 바꿈 — 거절 사유가 필드 분리 관문이어야 함.
		o := Order{Market: MarketKR, Symbol: "X", Side: SideBuy, Kind: OrderLimit, Budget: "1", Limit: "1", Leg: c.leg, AveragingTranche: c.tr}
		switch {
		case c.tr > 0:
			o.Budget, o.Qty = "", "1"
		case c.id == AccountA:
			o.Kind, o.Limit = OrderEntry, ""
		}
		l.Accounts[idx].Orders = []Order{o}
		err = CheckRecords(l, DayLog{})
		if (err == nil) != c.ok {
			t.Errorf("%s: order CheckRecords err = %v, want ok=%v", c.name, err, c.ok)
		}
	}
	// 매도 기록에는 필드 분리를 적용하지 않음.
	if err := CheckRecords(NewLedger(), DayLog{Trades: map[string][]Trade{AccountB: {{Side: SideSell}}}}); err != nil {
		t.Errorf("sell trade rejected: %v", err)
	}
	if err := CheckRecords(NewLedger(), DayLog{Trades: map[string][]Trade{"C": {}}}); err == nil {
		t.Errorf("unknown account accepted")
	}
}

// TestCheckRecordsShapes 는 상태 관문이 하루 전진이 읽는 필드를 요구함을 고정함: 빈 필드는 뒤에서 mustRat panic 이 되므로
// 여기서 오류로 거절(주문 종류별 필드, 같은 종목 두 줄, 레그 기록 없는 레인 B 포지션).
func TestCheckRecordsShapes(t *testing.T) {
	pos := func(sym string) Position {
		return withEntry(Position{Market: MarketKR, Symbol: sym, Qty: "1", AvgPrice: "1", Invested: "1", LastBuyPrice: "1", LastBuyQty: "1", Legs: 1, LastLegPrice: "1", LastLegDate: "2026-02-20"}, "1/10")
	}
	cases := []struct {
		name  string
		id    string
		pos   []Position
		order *Order
		want  string // 빈 값 = 통과
	}{
		{"sell ok", AccountA, nil, &Order{Market: MarketKR, Symbol: "X", Side: SideSell, Kind: OrderOpen, Qty: "1"}, ""},
		{"sell without qty", AccountA, nil, &Order{Market: MarketKR, Symbol: "X", Side: SideSell, Kind: OrderOpen}, "sell needs kind open and qty"},
		{"sell not at open", AccountA, nil, &Order{Market: MarketKR, Symbol: "X", Side: SideSell, Kind: OrderLimit, Qty: "1"}, "sell needs kind open and qty"},
		{"A buy without budget", AccountA, nil, &Order{Market: MarketKR, Symbol: "X", Side: SideBuy, Kind: OrderEntry}, "lane A buy needs kind entry and budget"},
		{"B leg without limit", AccountB, nil, &Order{Market: MarketKR, Symbol: "X", Side: SideBuy, Kind: OrderLimit, Budget: "1", Leg: 1}, "lane B leg needs kind limit, budget and limit"},
		{"averaging without qty", AccountB, nil, &Order{Market: MarketKR, Symbol: "X", Side: SideBuy, Kind: OrderLimit, Limit: "1", AveragingTranche: 1}, "averaging buy needs kind limit, qty and limit"},
		{"unknown side", AccountA, nil, &Order{Market: MarketKR, Symbol: "X", Side: "hold"}, "unknown side"},
		{"unknown market", AccountA, nil, &Order{Market: "JP", Symbol: "X", Side: SideSell, Kind: OrderOpen, Qty: "1"}, "unknown market"},
		{"B position ok", AccountB, []Position{pos("S")}, nil, ""},
		{"same symbol twice", AccountB, []Position{pos("S"), pos("S")}, nil, "holds KR:S twice"},
		{"zero average price", AccountB, []Position{func() Position { p := pos("S"); p.AvgPrice = "0"; return p }()}, nil, "price must be positive"},
		{"zero quantity", AccountB, []Position{func() Position { p := pos("S"); p.Qty = "0"; return p }()}, nil, "price must be positive"},
		{"B position without leg", AccountB, []Position{func() Position { p := pos("S"); p.LastLegPrice = ""; return p }()}, nil, "lane B position without leg record"},
	}
	for _, c := range cases {
		l := NewLedger()
		a := &l.Accounts[map[string]int{AccountA: 0, AccountB: 1, AccountBNoAvg: 2}[c.id]]
		if c.pos != nil {
			a.Positions = c.pos
		}
		if c.order != nil {
			a.Orders = []Order{*c.order}
		}
		err := CheckRecords(l, DayLog{})
		if c.want == "" && err != nil || c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
			t.Errorf("%s: err = %v, want %q", c.name, err, c.want)
		}
	}
}

// TestBuyRoomBoundaries 는 체결 시점 상한(현금 20%·종목 40%·국면·레그 30%)의 경계를 표로 고정함.
// 총자산 1,000,000 원. 같은 업종 평가액 39.99%/40%/40.01%, 현금 20% 경계.
func TestBuyRoomBoundaries(t *testing.T) {
	type pos struct{ sector, qty string }
	cases := []struct {
		name     string
		cash     string
		held     []pos // 평가 가격 1000
		sector   string
		capR     string
		legCap   bool
		wantRoom string
		wantBind string
	}{
		{"stock 39.99%", "600100", []pos{{"S", "399.9"}}, "S", "0.9", false, "100", "stock_cap"},
		{"stock 40%", "600000", []pos{{"S", "400"}}, "S", "0.9", false, "0", "stock_cap"},
		{"stock 40.01%", "599900", []pos{{"S", "400.1"}}, "S", "0.9", false, "0", "stock_cap"},
		{"other sector not grouped", "600000", []pos{{"S", "400"}}, "T", "0.9", false, "399600.3996003996003996", "cash_floor"},
		{"same sector two stocks", "601000", []pos{{"S", "200"}, {"S", "199"}}, "S", "0.9", false, "1000", "stock_cap"},
		{"cash exactly 20%", "200000", []pos{{"S", "400"}, {"T", "400"}}, "U", "0.9", false, "0", "cash_floor"},
		{"cash 20% + 1001", "201251", []pos{{"S", "400"}, {"T", "399.999"}}, "U", "0.9", false, "1000", "cash_floor"},
		{"regime neutral full", "300000", []pos{{"S", "350"}, {"T", "350"}}, "U", "0.7", false, "0", "regime_cap"},
		{"leg cap 30%", "701000", []pos{{"S", "299"}}, "S", "0.9", true, "1000", "leg_cap"},
	}
	for _, c := range cases {
		a := NewLedger().Accounts[1]
		a.Cash[MarketKR] = c.cash
		marks := map[string]*big.Rat{}
		for i, p := range c.held {
			sym := string(rune('a' + i))
			a.Positions = append(a.Positions, Position{Market: MarketKR, Symbol: sym, Sector: p.sector, Qty: p.qty, AvgPrice: "1000", Invested: "0", LastBuyPrice: "1000", LastBuyQty: p.qty})
			marks[sym] = ratio("1000")
		}
		b, ok := a.book(MarketKR, marks)
		if !ok {
			t.Fatalf("%s: book not ok", c.name)
		}
		var legCap *big.Rat
		if c.legCap {
			legCap = legCapRatio
		}
		room, bind, err := buyRoom(MarketKR, b, a.cash(MarketKR), c.sector, "a", ratio(c.capR), legCap)
		if err != nil {
			t.Fatal(err)
		}
		if got := room.FloatString(18); strings.TrimRight(strings.TrimRight(got, "0"), ".") != c.wantRoom || bind != c.wantBind {
			t.Errorf("%s: buyRoom = %s (%s), want %s (%s)", c.name, room.FloatString(18), bind, c.wantRoom, c.wantBind)
		}
	}
}

// TestBookNeedsMarks 는 평가 가격이 없는 보유 종목이 있으면 총자산을 계산하지 않음(0 으로 채우지 않음)을 고정함.
func TestBookNeedsMarks(t *testing.T) {
	a := NewLedger().Accounts[0]
	a.Positions = []Position{{Market: MarketKR, Symbol: "x", Qty: "1", AvgPrice: "1", Invested: "1", LastBuyPrice: "1", LastBuyQty: "1"}}
	if _, ok := a.book(MarketKR, map[string]*big.Rat{}); ok {
		t.Errorf("book computed without a mark")
	}
}

func accountWith(id string, p Position) *Account {
	a := NewLedger().Accounts[map[string]int{AccountA: 0, AccountB: 1, AccountBNoAvg: 2}[id]]
	p.Market, p.Symbol = MarketKR, "S"
	p.Invested, p.LastBuyPrice, p.LastBuyQty = "0", p.AvgPrice, p.Qty
	a.Positions = []Position{p}
	return &a
}

type sold struct{ kind, label, price, qty string }

func soldOf(ts []Trade) []sold {
	var out []sold
	for _, t := range ts {
		out = append(out, sold{t.Kind, t.Label, t.Price, t.Qty})
	}
	return out
}

func eqSold(a, b []sold) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// exitOverBars 는 시험용으로 한 종목의 체결 분봉을 시간 순서로 돌며 손절 → 익절을 잼(fillDay 의 ①·② 순서와 같음, 시가 매도 없음).
// 손절이 나면 그 봉에서 멈춤.
func (a *Account) exitOverBars(m Market, symbol string, bars []minuteBar, date string) ([]Trade, error) {
	var out []Trade
	for _, bar := range bars {
		if bar.bad != nil {
			// fillDay 는 값 결함 봉을 stopAt 에 넘기지 않음 — 시험 도구도 넘기지 않고 그 결함을 오류로 돌려줌(가격 nil 로 panic 하지 않고 시험이 실패하게, r1d3).
			return out, bar.bad
		}
		t, hit, err := a.stopAt(m, symbol, bar, date)
		if err != nil {
			return out, err
		}
		if hit {
			return append(out, t), nil
		}
		ts, err := a.takeProfitAt(m, symbol, bar, &DayLog{Trades: map[string][]Trade{}})
		if err != nil {
			return out, err
		}
		out = append(out, ts...)
		if _, ok := a.position(m, symbol); !ok {
			return out, nil
		}
	}
	return out, nil
}

// TestExitOverBarsLaneA 는 레인 A 장중 청산을 분봉 시간 순서로 고정함(사람 결정 1a): 손절선 전량,
// 체결가 min(손절가, 그 분봉 시가), 목표가 1/2 익절, 같은 분봉에 둘 다 닿으면 손절 먼저, 0거래량 봉은 체결 없음.
// 진입가 = 평단 1000, 10주, 진입 ATR 40 → 손절선 880(1000 − 3 × 40, V2 — 옛 평단 × 0.88 과 같은 값이 되게 ATR 을 고름), 목표가 1200(저장 값).
func TestExitOverBarsLaneA(t *testing.T) {
	day := "2026-12-04"
	cases := []struct {
		name string
		rows [][6]string
		want []sold
	}{
		{"stop touched", [][6]string{{"09:10", "900", "900", "880", "890", "5"}}, []sold{{TradeStop, "09:10", "880", "10"}}},
		{"gap below stop fills at open", [][6]string{{"09:01", "850", "860", "840", "855", "5"}}, []sold{{TradeStop, "09:01", "850", "10"}}},
		{"stop not touched", [][6]string{{"09:10", "900", "900", "881", "890", "5"}}, nil},
		{"target then stop", [][6]string{{"09:10", "1100", "1200", "1100", "1150", "5"}, {"10:00", "900", "900", "880", "880", "5"}},
			[]sold{{TradeTakeProfit, "09:10", "1200", "5"}, {TradeStop, "10:00", "880", "5"}}},
		{"target half only once", [][6]string{{"09:10", "1100", "1200", "1100", "1150", "5"}, {"09:20", "1200", "1250", "1200", "1240", "5"}},
			[]sold{{TradeTakeProfit, "09:10", "1200", "5"}}},
		{"target 1199 not touched", [][6]string{{"09:10", "1100", "1199", "1100", "1150", "5"}}, nil},
		{"stop first in same bar", [][6]string{{"09:10", "1000", "1210", "870", "900", "5"}}, []sold{{TradeStop, "09:10", "880", "10"}}},
		{"stop then target order kept", [][6]string{{"09:10", "900", "900", "870", "900", "5"}, {"09:20", "1200", "1300", "1200", "1250", "5"}}, []sold{{TradeStop, "09:10", "880", "10"}}},
		{"zero volume bar has no trade", [][6]string{{"09:10", "100", "100", "100", "100", "0"}}, nil},
	}
	for _, c := range cases {
		a := accountWith(AccountA, withEntry(Position{Qty: "10", AvgPrice: "1000", Target: "1200"}, "40"))
		ts, err := a.exitOverBars(MarketKR, "S", mkBars(t, MarketKR, day, c.rows), day)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if got := soldOf(ts); !eqSold(got, c.want) {
			t.Errorf("%s: exits = %+v, want %+v", c.name, got, c.want)
		}
		stopped := len(c.want) > 0 && c.want[len(c.want)-1].kind == TradeStop
		if _, ok := a.stopRecord(MarketKR, "S"); ok != stopped {
			t.Errorf("%s: stop record = %v, want %v", c.name, ok, stopped)
		}
	}
}

// TestExitOverBarsLaneB 는 레인 B 장중 청산을 고정함: 손절선(진입가 − 3 × 진입 ATR), 평단 + k × 진입 ATR 7 단계 분할 매도
// (단계마다 사다리 시작 보유(ladder_base — 없으면 판정 시작 보유) ÷ 7 누적 · 내림, 단계 상한 7 — V3 D10 82 G4 · D10 83), 한 분봉에 여러 단계가 닿으면 단계마다 그 지정가에 체결, 같은 분봉에 손절·익절이 닿으면 손절 먼저.
// 진입가 = 평단 1000, 70주, 진입 ATR 50 → 손절선 850, 단계 1050·1100·…·1350(V2 — 옛 +3% 단계 1030·…·1210 에서 바뀜).
func TestExitOverBarsLaneB(t *testing.T) {
	day := "2026-12-04"
	all7 := []sold{}
	for i, lv := range []string{"1050", "1100", "1150", "1200", "1250", "1300", "1350"} {
		_ = i
		all7 = append(all7, sold{TradeTakeProfit, "09:10", lv, "10"})
	}
	cases := []struct {
		name  string
		steps int
		rows  [][6]string
		want  []sold
		left  int
	}{
		{"step 1", 0, [][6]string{{"09:10", "1000", "1050", "1000", "1020", "5"}}, []sold{{TradeTakeProfit, "09:10", "1050", "10"}}, 1},
		{"step 1 not reached 1049", 0, [][6]string{{"09:10", "1000", "1049", "1000", "1020", "5"}}, nil, 0},
		{"steps 1-2 one bar", 0, [][6]string{{"09:10", "1000", "1110", "1000", "1060", "5"}}, []sold{{TradeTakeProfit, "09:10", "1050", "10"}, {TradeTakeProfit, "09:10", "1100", "10"}}, 2},
		{"all 7 one bar", 0, [][6]string{{"09:10", "1000", "1400", "1000", "1250", "5"}}, all7, 7},
		{"step 3 after 2 done", 2, [][6]string{{"09:10", "1000", "1150", "1000", "1080", "5"}}, []sold{{TradeTakeProfit, "09:10", "1150", "7"}}, 3}, // ladder_base 없음 → 판정 시작 보유 50 ÷ 7 = 7.14 → 7
		{"stop first same bar", 0, [][6]string{{"09:10", "1000", "1050", "850", "900", "5"}}, []sold{{TradeStop, "09:10", "850", "70"}}, 0},
		{"step then stop", 0, [][6]string{{"09:10", "1000", "1050", "1000", "1020", "5"}, {"09:11", "900", "900", "849", "849", "5"}},
			[]sold{{TradeTakeProfit, "09:10", "1050", "10"}, {TradeStop, "09:11", "850", "60"}}, 1},
		{"gap down open 840", 0, [][6]string{{"09:01", "840", "845", "830", "840", "5"}}, []sold{{TradeStop, "09:01", "840", "70"}}, 0},
	}
	for _, c := range cases {
		a := accountWith(AccountB, withEntry(Position{Qty: "70", AvgPrice: "1000", SellSteps: c.steps}, "50"))
		if c.steps == 2 {
			a.Positions[0].Qty = "50"
		}
		ts, err := a.exitOverBars(MarketKR, "S", mkBars(t, MarketKR, day, c.rows), day)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if got := soldOf(ts); !eqSold(got, c.want) {
			t.Errorf("%s: exits = %+v, want %+v", c.name, got, c.want)
		}
		if i, ok := a.position(MarketKR, "S"); ok && a.Positions[i].SellSteps != c.left {
			t.Errorf("%s: sell steps = %d, want %d", c.name, a.Positions[i].SellSteps, c.left)
		}
	}
	// 한 분봉에 7단계가 다 닿으면 ladder_base 3 ÷ 7 × 7 = 3 이라 전부 팔려 닫힘(누적 3/7 → 6/7 → 9/7 에 1주 …, V3 D10 82 G4 · D10 83).
	a := accountWith(AccountB, withEntry(Position{Qty: "3", AvgPrice: "1000"}, "50"))
	ts, _ := a.exitOverBars(MarketKR, "S", mkBars(t, MarketKR, day, [][6]string{{"09:10", "1000", "1400", "1000", "1250", "5"}}), day)
	if _, held := a.position(MarketKR, "S"); held || len(ts) != 3 {
		t.Errorf("3 shares over 7 steps: trades %+v, still held %v — want 3 sells of 1 and closed", soldOf(ts), held)
	}
}

// TestSellAndBuyCash 는 매수·매도가 현금·평단·투입 금액에 비용까지 반영하는지 고정함.
func TestSellAndBuyCash(t *testing.T) {
	a := NewLedger().Accounts[0]
	o := Order{Market: MarketKR, Symbol: "S", Sector: "C26", Side: SideBuy, Kind: OrderEntry, New: true, Tranche: 1, High52: "1272", ATR: "50"}
	tr, err := a.buyFill(o, "2026-12-04", "1270", "09:35", ratio("629"), ratio("799"))
	if err != nil {
		t.Fatal(err)
	}
	if a.Cash[MarketKR] != "2200371" || tr.Amount != "798830" || tr.AvgPrice != "1270.0000" || tr.Invested != "798830" {
		t.Errorf("buy: cash %s trade %+v, want cash 2200371 amount 798830 avg 1270.0000", a.Cash[MarketKR], tr)
	}
	if a.Positions[0].Target != "1272" || a.Positions[0].StopPrice != "1120" {
		t.Errorf("target %s stop %s, want min(52w high 1272, 1270 + 2 × 50 = 1370) = 1272 and 1270 − 3 × 50 = 1120", a.Positions[0].Target, a.Positions[0].StopPrice)
	}
	st, err := a.sellFill(MarketKR, "S", ratio("629"), "1300", TradeOpenSell, "ma20_break", "09:01")
	if err != nil {
		t.Fatal(err)
	}
	// 817,700 − (수수료 817.7 + 세금 2,453.1 = 3,270.8 → 3,271)
	if st.Fee != "3271" || a.Cash[MarketKR] != "3014800" || len(a.Positions) != 0 {
		t.Errorf("sell: fee %s cash %s positions %d, want 3271 / 3014800 / 0", st.Fee, a.Cash[MarketKR], len(a.Positions))
	}
}

// TestLaneATarget 은 목표가 = min(52주 고가, 첫 매입가 + 2 × 진입 ATR), 52주 고가가 매입가 이하이면 2 ATR 쪽 + 표시를 고정함(V2, D10 79 —
// 옛 「매입가 +20% 올림」 기대값 1200 · 1200 · 1202 · 120.60 은 새 규칙 값으로 바뀜).
func TestLaneATarget(t *testing.T) {
	cases := []struct {
		m                          Market
		h52, fill, atr, want, flag string
	}{
		{MarketKR, "1272", "1270", "50", "1272", ""},
		{MarketKR, "2000", "1000", "50", "1100", ""},
		{MarketKR, "1000", "1000", "50", "1100", TradeReasonHigh52BelowEntry},
		{MarketKR, "", "1001", "50", "1101", ""},
		{MarketKR, "", "1001", "1/5", "1001", ""},                                      // 1001.4 → 1001(가까운 값 — 옛 올림이면 1002)
		{MarketUS, "130.123", "100.50", "4.02", "108.54", ""},                          // 100.50 + 8.04
		{MarketUS, "100.504", "100.50", "4.02", "108.54", TradeReasonHigh52BelowEntry}, // 52주 고가 100.504 → 100.50 ≤ 매입가 → 진입가 + 2 ATR = 108.54
	}
	for _, c := range cases {
		if got, flag := laneATarget(c.m, c.h52, ratio(c.fill), mustATR(c.atr)); got != c.want || flag != c.flag {
			t.Errorf("laneATarget(%s, %s, %s, %s) = %s %q, want %s %q", c.m, c.h52, c.fill, c.atr, got, flag, c.want, c.flag)
		}
	}
}

// TestDividendCashNoReinvest 는 배당락일에 장 시작 보유 수량 × 주당 금액을 현금에 적립하고(재투자 0),
// 정보가 없으면 「배당 미반영」으로 표시하고 적립하지 않음을 고정함(tasks 3.6.3).
func TestDividendCashNoReinvest(t *testing.T) {
	a := accountWith(AccountB, Position{Qty: "10", AvgPrice: "1000"})
	a.Positions = append(a.Positions, Position{Market: MarketKR, Symbol: "U", Qty: "5", AvgPrice: "1", Invested: "0", LastBuyPrice: "1", LastBuyQty: "5"})
	in := DayInput{Market: MarketKR, Date: "2026-12-29", Dividends: []DividendInput{
		{Symbol: "S", ExDate: "2026-12-29", PerShare: sPtr("361")},
		{Symbol: "U", ExDate: "2026-12-29", Reason: "dart_no_decision"},
		{Symbol: "S", ExDate: "2026-12-30", PerShare: sPtr("1000")},
		{Symbol: "Z", ExDate: "2026-12-29", PerShare: sPtr("1000")},
	}}
	log := DayLog{Trades: map[string][]Trade{}}
	if err := a.applyDividends(in, &log); err != nil {
		t.Fatal(err)
	}
	if a.Cash[MarketKR] != "3003610" {
		t.Errorf("cash = %s, want 3003610 (3,000,000 + 10 × 361)", a.Cash[MarketKR])
	}
	if a.Positions[0].Qty != "10" || len(a.Positions) != 2 {
		t.Errorf("positions changed by dividend: %+v", a.Positions)
	}
	if !a.Positions[1].DividendUnreflected || a.Positions[0].DividendUnreflected {
		t.Errorf("unreflected flags = %v/%v, want S false, U true", a.Positions[0].DividendUnreflected, a.Positions[1].DividendUnreflected)
	}
	mustLen(t, "dividend events", log.Events, 2)
	if log.Events[0].Kind != EventDividend || log.Events[0].Detail != "3610" || log.Events[1].Kind != EventDividendUnreflected || log.Events[1].Reason != "dart_no_decision" {
		t.Errorf("events = %+v", log.Events)
	}
	// US 센트 반올림: 1.2345주 × 0.24 = 0.29628 → 0.30.
	u := NewLedger().Accounts[0]
	u.Positions = []Position{{Market: MarketUS, Symbol: "AAPL", Qty: "1.2345", AvgPrice: "1", Invested: "0", LastBuyPrice: "1", LastBuyQty: "1"}}
	if err := u.applyDividends(DayInput{Market: MarketUS, Date: "2026-11-10", Dividends: []DividendInput{{Symbol: "AAPL", ExDate: "2026-11-10", PerShare: sPtr("0.24")}}}, &log); err != nil {
		t.Fatal(err)
	}
	if u.Cash[MarketUS] != "100.30" {
		t.Errorf("US cash = %s, want 100.30", u.Cash[MarketUS])
	}
}
