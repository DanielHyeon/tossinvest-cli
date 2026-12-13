package main

// t2_pin_test.go 는 T2 로트(tasks 3.34 — 시험 전용 · 행동 0줄)의 시험임: V4b(넘어온 정정 매도 재판정)에서 Manager 독립 변이 w1~w5 가 살아남은
// 시험 공백 다섯을 지금 코드의 동작 그대로 고정함(사람 D10 109 「권장 대로 진행」 — 공백은 시험 전용 로트로 닫음).
// 기대값 출처 — 「사람」(D10 108 3번): 「① 정정 매도만 다음 신호 단계에서 재판정」 · 「악화 회차가 아니면 지워라.」 · 「지울 때는 원래 회차를
// carried_over와 canceled_not_aggravated로 남겨라.」 · 「손절 · 이평 이탈 같은 사유 매도는 지금대로 넘긴다.」
// 「Manager」(D10 108 읽기 ②): 넘어온 정정 주문은 늘 걷어내고 정정 회차면 그날 숫자로 새로 계산 · 삼킨 사유 매도는 원래 주문으로 되살림.
// 종목 기호 · 날짜 · 숫자는 전부 지어낸 값임.

import (
	"slices"
	"testing"
)

// t2Ctx 는 v4Ctx 와 같은 신호 단계 문맥(방어 · 판정됨 · 공세에서 악화)이되 종목별 봉을 받고 신호일 바로 앞 거래일도 돌려줌 —
// 정정 주문의 신호일(D1)과 그 주문을 재판정하는 신호 단계 날짜(D2)를 갈라 「원래 회차」 를 글자로 잴 수 있게 함(공백 w5).
func t2Ctx(t *testing.T, specs map[string][]dspec) (*dayCtx, string) {
	t.Helper()
	sc, d := laneAScenario(t, MarketKR, specs)
	c := ctxFor(t, sc.input(d, nil, nil))
	c.regime.Regime, c.regime.Code, c.prevRegime, c.worsened = RegimeDefense, "", RegimeOffense, true
	return c, sc.days[slices.Index(sc.days, d)-1]
}

// t2Recovered 는 정정 회차가 아닌 날(방어 → 중립 회복 — 상한 50% → 70%)로 문맥을 바꿈.
func t2Recovered(c *dayCtx) {
	c.prevRegime, c.regime.Regime, c.worsened = RegimeDefense, RegimeNeutral, false
}

// t2D1 · t2D2 는 v4bDay1(봉 260)의 신호일과 그 다음 거래일(봉 261)임 — 「원래 회차」 를 글자로 단언하려고 날짜를 적어 둠(공백 w5).
const t2D1, t2D2 = "2025-12-30", "2025-12-31"

// TestT2SwallowedRestoredOnCapDropDay 는 삼킨 사유 매도가 든 정정 주문이 넘어왔는데 다음 신호 단계가 또 정정 회차여도 삼킨 사유 매도가 원래 주문
// 그대로 되살아나 그날 정정 계산에서 「이미 매도 신호 붙은 종목」 으로 먼저 세어지고, 지움 기록은 0 임을 고정함(공백 w1 — 사람 D10 108 3번
// 「사유 매도는 지금대로 넘긴다」 · Manager 읽기 ②) — 세 계좌. 첫날은 v4bDay1(X 455주 정정 주문이 이월된 X 100주 이평 이탈을 삼킴),
// 체결 단계에서 분봉 판정 불가로 넘어가고, 다음 신호 단계는 중립 → 방어(상한 70% → 50%).
//   - (가) 그날 정정이 X 에 닿지 않음: X 600 · Y 450 → 총자산 2,050,000 · 노출 1,050,000 · 상한액 1,025,000. 되살린 X 100주(60,000)를 먼저
//     세면 990,000 ≤ 상한액이라 추가 정정 0 — 사유 매도가 원래 수량 · 사유 · 신호일 그대로 남음(안 되살리면 X 42주 정정이 새로 생겨 갈림).
//   - (나) 그날 정정이 X 에 닿음: X 1000 · Y 900 → 총자산 2,900,000 · 노출 1,900,000 · 상한액 1,450,000. 되살린 100주를 먼저 세고 X 에서 350주 더
//     → 새 정정 주문 450주의 swallowed 가 그 사유 매도(안 되살리면 수량은 같은 450주지만 swallowed 가 비고 reason_sells=0 — 칸으로 갈림).
func TestT2SwallowedRestoredOnCapDropDay(t *testing.T) {
	reason := v4SellOrder("X", "100", "ma20_break", "")
	reason.SignalDate = "2025-12-29" // 첫날(D1)보다 앞선 날에 생긴 이월 사유 매도
	cases := []struct {
		name   string
		x, y   string
		want   func(d2 string) []Order
		detail string
	}{
		{"correction misses the symbol", "600", "450",
			func(string) []Order { return []Order{reason} },
			"cap_from=0.70 cap=0.50 exposure=1050000 reason_sells=60000 reduce=0"},
		{"correction reaches the symbol", "1000", "900",
			func(d2 string) []Order {
				r := reason
				return []Order{{Market: MarketKR, Symbol: "X", Side: SideSell, Kind: OrderOpen, Qty: "450", Reason: "regime_reduce", ReduceNeed: "450", SignalDate: d2, Swallowed: &r}}
			},
			"cap_from=0.70 cap=0.50 exposure=1900000 reason_sells=100000 reduce=350000"},
	}
	for _, cs := range cases {
		for _, i := range v4Accounts {
			a, d1 := v4bDay1(t, i, []Order{reason})
			if s := v4bSells(a); len(s) != 1 || s[0].Reason != "regime_reduce" || s[0].Swallowed == nil || jsonOf(t, *s[0].Swallowed) != jsonOf(t, reason) {
				t.Fatalf("%s %s: day 1 sells %+v, want one correction that swallowed the reason sell", cs.name, a.ID, s)
			}
			a, _ = v4bFill(t, a, false)
			c, prev := t2Ctx(t, map[string][]dspec{"X": flatSpecs(cs.x, 261), "Y": flatSpecs(cs.y, 261)})
			if prev != d1 || d1 != t2D1 || c.in.Date != t2D2 {
				t.Fatalf("fixture: day 1 %s, day 2 %s (previous %s), want %s then %s", d1, c.in.Date, prev, t2D1, t2D2)
			}
			c.prevRegime = RegimeNeutral // 중립(70%) → 방어(50%) — 다시 정정 회차
			log := DayLog{Trades: map[string][]Trade{}}
			v4Signals(t, &a, c, &log)
			if got, want := jsonOf(t, v4bSells(a)), jsonOf(t, cs.want(c.in.Date)); got != want {
				t.Errorf("%s %s: sells %s, want %s", cs.name, a.ID, got, want)
			}
			if e := eventsOf([]DayLog{log}, EventCanceledNotAggravated); len(e) != 0 {
				t.Errorf("%s %s: canceled_not_aggravated %+v on a cap-drop day, want none", cs.name, a.ID, e)
			}
			if e := eventsOf([]DayLog{log}, EventRegimeReduce); len(e) != 1 || e[0].Account != a.ID || e[0].Reason != "neutral→defense" || e[0].Detail != cs.detail {
				t.Errorf("%s %s: regime_reduce %+v, want one neutral→defense %q", cs.name, a.ID, e, cs.detail)
			}
		}
	}
}

// TestT2ClosedSymbolCorrectionNotCarried 는 정정 주문이 걸린 종목이 그날 체결 단계에서 손절로 닫히면 그 주문은 넘어가지 않고 지워지며 carried_over 가
// 0 줄임을 고정함(공백 w2 — 넘어가지 않는 주문은 「넘어감」 기록이 없음). 같은 날 분봉이 없는 Y 의 정정 주문은 넘어가고 carried_over 한 줄(양성 대조)
// — 세 계좌. X 09:01 봉 시가 900 · 저가 800 → 손절(A 880 · B 850)이 같은 봉의 시가 매도보다 먼저(TestOpenSellAndStopFirstBarStopWins).
// 주문 신호일 2026-02-02 ≠ 체결 날짜 2026-02-03 이라 carried_over 의 signal_date 가 원래 회차임도 글자로 잼(공백 w5 의 넘어감 쪽).
func TestT2ClosedSymbolCorrectionNotCarried(t *testing.T) {
	for _, i := range v4Accounts {
		b := newFillBench(t)
		b.stock("X", "1000", "1000", map[string]Bar{"09:01": {Open: "900", High: "905", Low: "800", Close: "820", Volume: "100"}})
		b.daily["Y"] = dailyFor(t, MarketKR, b.days[:1], []dspec{flatSpec("1000", "1000")}) // 분봉 없음 — 시가 매도가 넘어감
		a := &b.l.Accounts[i]
		a.Cash[MarketKR] = "1000000"
		a.Positions = []Position{v4Pos(a.ID, MarketKR, "X", "1000", "1000.0000"), v4Pos(a.ID, MarketKR, "Y", "1000", "1000.0000")}
		x, y := v4SellOrder("X", "455", "regime_reduce", "455"), v4SellOrder("Y", "300", "regime_reduce", "300")
		a.Orders = []Order{x, y}
		if x.SignalDate != "2026-02-02" || b.days[1] != "2026-02-03" {
			t.Fatalf("fixture: signal date %s, fill date %s", x.SignalDate, b.days[1])
		}
		l, log := b.run()
		got := l.Accounts[i]
		if ts := log.Trades[got.ID]; len(ts) != 1 || ts[0].Symbol != "X" || ts[0].Kind != TradeStop || ts[0].Qty != "1000" {
			t.Errorf("%s: trades %+v, want one X stop of 1000 (no open sell)", got.ID, ts)
		}
		if _, held := got.position(MarketKR, "X"); held {
			t.Errorf("%s: X still held after the stop", got.ID)
		}
		e := eventsOf([]DayLog{log}, EventCarriedOver)
		if len(e) != 1 || e[0].Account != got.ID || e[0].Market != MarketKR || e[0].Symbol != "Y" || e[0].Reason != "regime_reduce" || e[0].Detail != "signal_date=2026-02-02 qty=300" {
			t.Errorf("%s: carried_over %+v, want one Y signal_date=2026-02-02 qty=300 (none for the closed X)", got.ID, e)
		}
		if s, want := jsonOf(t, v4bSells(got)), jsonOf(t, []Order{y}); s != want {
			t.Errorf("%s: orders left %s, want only Y %s", got.ID, s, want)
		}
	}
}

// TestT2NewReasonSellOnCarriedCorrection 는 넘어온 정정 주문이 있는 종목에 정정 회차가 아닌 날(회복) 새 사유 매도가 붙으면 정정 주문은
// canceled_not_aggravated 한 줄(원래 회차 D1 · 지운 수량)로 지워지고 새 사유 매도가 자기 수량 · 사유 · 오늘 신호일(D2)로 남음을 고정함
// (공백 w3 · w4 — 재판정이 그날 사유 매도를 합치기 전이라 두 주문이 섞이지 않음, 사람 D10 108 3번). 레인마다 사유 매도가 sells 로 들어오는 실제 자리:
// 레인 A 는 60일선 이탈 + 거래량(보유 1000주의 절반 500주 — v3MA60Ctx 모양), 레인 B 는 논리 손절 정리(보유 전량 1000주).
// 행: (가) 새 사유 매도 수량 < 정정 주문 수량 · (나) 같음 · (나) 큼. 레인 B 의 (가)(정정 1200주 > 보유 1000주)는 지금 흐름에서 생기지 않는
// 지어낸 모양임(논리 손절은 늘 보유 전량) — 재판정 순서만 잼.
func TestT2NewReasonSellOnCarriedCorrection(t *testing.T) {
	ma60 := make([]dspec, 260)
	for k := range ma60 {
		ma60[k] = flatSpec("1000", "1000")
	}
	ma60[259] = dspec{"1000", "1000", "900", "900", "2000"} // 종가 900 < 60일선 · 거래량 2배
	stop := "audit_nonclean"
	lanes := []struct {
		name     string
		accounts []int
		specs    map[string][]dspec
		reason   string
		qty      string
		corr     []string // 넘어온 정정 주문 수량 — (가) 작음 · (나) 같음 · (나) 큼 순
	}{
		{"lane A", []int{0}, map[string][]dspec{"X": ma60}, "ma60_break_volume", "500", []string{"600", "500", "455"}},
		{"lane B", []int{1, 2}, map[string][]dspec{"X": flatSpecs("1000", 260)}, "logic_stop:" + stop, "1000", []string{"1200", "1000", "455"}},
	}
	for _, ln := range lanes {
		for _, q := range ln.corr {
			for _, i := range ln.accounts {
				c, d1 := t2Ctx(t, ln.specs)
				t2Recovered(c)
				if ln.name == "lane B" {
					c.in.CandidatesB = []CandidateB{{Symbol: "X", LogicStop: &stop}}
				}
				a := NewLedger().Accounts[i]
				a.Cash[MarketKR] = "1000000"
				a.Positions = []Position{v4Pos(a.ID, MarketKR, "X", "1000", "1000.0000")}
				carried := v4SellOrder("X", q, "regime_reduce", q)
				carried.SignalDate = d1
				a.Orders = []Order{carried}
				if d1 == c.in.Date {
					t.Fatalf("fixture: D1 %s = D2", d1)
				}
				log := DayLog{Trades: map[string][]Trade{}}
				v4Signals(t, &a, c, &log)
				want := []Order{{Market: MarketKR, Symbol: "X", Side: SideSell, Kind: OrderOpen, Qty: ln.qty, Reason: ln.reason, SignalDate: c.in.Date}}
				if got := jsonOf(t, v4bSells(a)); got != jsonOf(t, want) {
					t.Errorf("%s %s carried %s: sells %s, want the new reason sell %s", ln.name, a.ID, q, got, jsonOf(t, want))
				}
				e := eventsOf([]DayLog{log}, EventCanceledNotAggravated)
				if len(e) != 1 || e[0].Account != a.ID || e[0].Market != MarketKR || e[0].Symbol != "X" || e[0].Reason != "regime_reduce" ||
					e[0].Detail != "signal_date="+d1+" qty="+q {
					t.Errorf("%s %s carried %s: canceled_not_aggravated %+v, want one X signal_date=%s qty=%s", ln.name, a.ID, q, e, d1, q)
				}
				if r := eventsOf([]DayLog{log}, EventRegimeReduce); len(r) != 0 {
					t.Errorf("%s %s carried %s: regime_reduce %+v on a recovery day", ln.name, a.ID, q, r)
				}
			}
		}
	}
}

// TestT2OriginalSignalDateInRecords 는 넘어감 · 지움 기록의 signal_date 가 주문의 원래 회차(D1)이고 기록을 남기는 단계의 날짜가 아님을 글자로
// 고정함(공백 w5 — 사람 D10 108 3번 「지울 때는 원래 회차를 … 남겨라」) — 세 계좌. D1 2025-12-30 신호 → 2026-02-03 체결 단계에서 넘어감 →
// 2025-12-31(D2) 회복 신호 단계에서 지움. 앞선 지움 시험들은 D1 = D2 로 지어 이 자리가 고정돼 있지 않았음.
func TestT2OriginalSignalDateInRecords(t *testing.T) {
	for _, i := range v4Accounts {
		a, d1 := v4bDay1(t, i, nil)
		a, fl := v4bFill(t, a, false)
		if e := eventsOf([]DayLog{fl}, EventCarriedOver); len(e) != 1 || e[0].Symbol != "X" || e[0].Detail != "signal_date=2025-12-30 qty=455" {
			t.Errorf("%s: carried_over %+v, want one X \"signal_date=2025-12-30 qty=455\" (fill date 2026-02-03)", a.ID, e)
		}
		c, _ := t2Ctx(t, map[string][]dspec{"X": flatSpecs("1100", 261), "Y": flatSpecs("900", 261)})
		if d1 != t2D1 || c.in.Date != t2D2 {
			t.Fatalf("fixture: D1 %s · D2 %s, want %s · %s", d1, c.in.Date, t2D1, t2D2)
		}
		t2Recovered(c)
		log := DayLog{Trades: map[string][]Trade{}}
		v4Signals(t, &a, c, &log)
		if e := eventsOf([]DayLog{log}, EventCanceledNotAggravated); len(e) != 1 || e[0].Symbol != "X" || e[0].Detail != "signal_date=2025-12-30 qty=455" {
			t.Errorf("%s: canceled_not_aggravated %+v, want one X \"signal_date=2025-12-30 qty=455\" (canceled on 2025-12-31)", a.ID, e)
		}
		if s := v4bSells(a); len(s) != 0 {
			t.Errorf("%s: sells %+v, want the carried correction removed", a.ID, s)
		}
	}
}
