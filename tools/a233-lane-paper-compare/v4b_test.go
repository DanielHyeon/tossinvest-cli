package main

// v4b_test.go 는 V4b 로트(tasks 3.33)의 시험임: 정정 매도 회차 = 그 계좌의 상한 값이 실제로 내려간 판정된 회차 · 체결 못 하고 넘어온 정정 매도의
// 다음 신호 단계 재판정.
// 기대값 출처 — 「사람」(D10 108): 2번 「② 상한이 실제로 내려간 회차에만 정정 매도」 · 「첫째 줄(중립 200일선 아래 → 방어, 상한 50% → 50%)은
// 팔지 않는다.」 · 「둘째 줄(중립 20일선 아래·200일선 위 → 중립 200일선 아래, 상한 70% → 50%)은 판다.」 · 「정정 매도에는 사유 코드 regime_reduce와 함께
// 바뀐 상한(70 → 50)을 남겨라.」 · 3번 「① 정정 매도만 다음 신호 단계에서 재판정」 · 「악화 회차가 아니면 지워라.」 · 「지울 때는 원래 회차를
// carried_over와 canceled_not_aggravated로 남겨라.」 · 「손절 · 이평 이탈 같은 사유 매도는 지금대로 넘긴다.」
// 「Manager」(D10 108 읽기 ① · ②): 술어는 accountCap 비교 · 넘어온 정정 주문은 항상 걷어내고 정정 회차면 그날 숫자로 새로 · 삼킨 사유 매도는 원래 주문으로
// 되살림 · 「상한은 내려간 채 그대로인데 하루 못 나간」 날도 문장 그대로 지움. 종목 기호 · 숫자는 전부 지어낸 값임.

import (
	"fmt"
	"math/big"
	"slices"
	"strings"
	"testing"
)

// v4bSells 는 계좌의 매도 주문 전부(칸 그대로)임 — 되살린 주문을 바이트로 비교하려고 v4Sells 처럼 칸을 고르지 않음.
func v4bSells(a Account) []Order {
	var out []Order
	for _, o := range a.Orders {
		if o.Side == SideSell {
			out = append(out, o)
		}
	}
	return out
}

// v4bFill 은 계좌 하나를 체결 단계(FillPhase) 한 번에 넣음. minutes 가 거짓이면 보유 종목 분봉을 안 줌(분봉 판정 불가 — 시가 매도가 넘어감).
// 분봉 기본 가격 1000 은 손절(평단 1000 의 12 · 15% 아래) · 레인 B 1단계(1000 + 50)에 안 닿음 — 체결은 시가 매도뿐.
func v4bFill(t *testing.T, a Account, minutes bool) (Account, DayLog) {
	t.Helper()
	b := newFillBench(t)
	for _, p := range a.Positions {
		if minutes {
			b.stock(p.Symbol, "1000", "1000", nil)
		} else {
			b.daily[p.Symbol] = dailyFor(t, MarketKR, b.days[:1], []dspec{flatSpec("1000", "1000")})
		}
	}
	i := slices.IndexFunc(b.l.Accounts, func(x Account) bool { return x.ID == a.ID })
	b.l.Accounts[i] = a
	l, log := b.run()
	return l.Accounts[i], log
}

// v4bDay1 은 악화 회차(공격 → 방어, v4Ctx 기본) 신호 단계 하나를 돌린 계좌임: 총자산 3,000,000 · 노출 2,000,000 → X 455주 정정(TestV4ReduceLargestFirstAllAccounts 첫 줄).
// carried 가 있으면 그 주문을 전날까지 못 채운 사유 매도로 둠.
func v4bDay1(t *testing.T, i int, carried []Order) (Account, string) {
	t.Helper()
	c := v4Ctx(t, MarketKR, map[string]string{"X": "1100", "Y": "900"})
	a := NewLedger().Accounts[i]
	a.Cash[MarketKR] = "1000000"
	a.Positions = []Position{v4Pos(a.ID, MarketKR, "X", "1000", "1000.0000"), v4Pos(a.ID, MarketKR, "Y", "1000", "1000.0000")}
	a.Orders = append([]Order{}, carried...)
	log := DayLog{Trades: map[string][]Trade{}}
	v4Signals(t, &a, c, &log)
	return a, c.in.Date
}

// TestV4bReduceOnlyWhenCapDrops 는 정정 회차가 「그 계좌의 상한 값이 실제로 내려간 판정된 회차」 임을 미국 레인 A 의 줄마다 고정함(사람 D10 108 2번).
// 포지션 P 0.11주 × 100.00 = 노출 11.00. 등급(worsened)은 각 줄의 실제 값으로 둠 — 판정이 등급이 아니라 상한 값에서 나옴을 보임.
func TestV4bReduceOnlyWhenCapDrops(t *testing.T) {
	cases := []struct {
		name           string
		prev, prevCode string
		regime, code   string
		worsened       bool
		cash           string
		want           []Order // 정정 주문
		reason, detail string  // regime_reduce 사건("" = 없음)
		excess         string  // cap_excess 사건 detail("" = 없음)
	}{
		// 첫째 줄: 중립(200일선 아래, 50%) → 방어(50%) — 상한 그대로 → 정정 0. 노출 11.00 ÷ 총자산 15.31 = 71.8% > 60% → 알림만.
		{"neutral below 200 to defense: no sale", RegimeNeutral, "", RegimeDefense, "", true, "4.31", nil, "", "", "cap=0.50 exposure=11.00 equity=15.31"},
		// 둘째 줄: 중립(20일선 아래 · 200일선 위, 70%) → 중립(200일선 아래, 50%) — 등급 같음 · 상한 내려감 → 50% 까지 정정.
		// 총자산 17.00 → 8.50 까지 2.50 초과 → 0.025주 → 0.01 올림 0.03.
		{"neutral 20-below/200-above to neutral below 200: sells", RegimeNeutral, CodeBelow20Above200, RegimeNeutral, "", false, "6.00",
			[]Order{{Symbol: "P", Qty: "0.0300", Reason: "regime_reduce", ReduceNeed: "1/40"}}, "neutral→neutral", "cap_from=0.70 cap=0.50 exposure=11.00 reason_sells=0.00 reduce=3.00", ""},
		// 공세 → 중립 둘: 지금과 같음(공세 90% 에서 70% · 50%).
		{"offense to neutral 20-below/200-above", RegimeOffense, "", RegimeNeutral, CodeBelow20Above200, true, "3.00",
			[]Order{{Symbol: "P", Qty: "0.0200", Reason: "regime_reduce", ReduceNeed: "3/250"}}, "offense→neutral", "cap_from=0.90 cap=0.70 exposure=11.00 reason_sells=0.00 reduce=2.00", ""},
		{"offense to neutral below 200", RegimeOffense, "", RegimeNeutral, "", true, "6.00",
			[]Order{{Symbol: "P", Qty: "0.0300", Reason: "regime_reduce", ReduceNeed: "1/40"}}, "offense→neutral", "cap_from=0.90 cap=0.50 exposure=11.00 reason_sells=0.00 reduce=3.00", ""},
		// 상한이 올라가는 날(방어 50% → 중립 20일선 아래 · 200일선 위 70%): 정정 0 · 71.8% < 80% 라 알림도 없음.
		{"cap rises", RegimeDefense, "", RegimeNeutral, CodeBelow20Above200, false, "4.31", nil, "", "", ""},
	}
	for _, cs := range cases {
		c := v4Ctx(t, MarketUS, map[string]string{"P": "100.00"})
		c.prevRegime, c.prevCode, c.regime.Regime, c.regime.Code, c.worsened = cs.prev, cs.prevCode, cs.regime, cs.code, cs.worsened
		a := NewLedger().Accounts[0]
		a.Cash[MarketUS] = cs.cash
		a.Positions = []Position{v4Pos(AccountA, MarketUS, "P", "0.1100", "100.0000")}
		log := DayLog{Trades: map[string][]Trade{}}
		v4Signals(t, &a, c, &log)
		if got := jsonOf(t, v4Sells(a)); got != jsonOf(t, cs.want) {
			t.Errorf("%s: sells %s, want %s", cs.name, got, jsonOf(t, cs.want))
		}
		e := eventsOf([]DayLog{log}, EventRegimeReduce)
		switch {
		case cs.detail == "" && len(e) != 0:
			t.Errorf("%s: regime_reduce %+v, want none", cs.name, e)
		case cs.detail != "" && (len(e) != 1 || e[0].Reason != cs.reason || e[0].Detail != cs.detail):
			t.Errorf("%s: regime_reduce %+v, want one %s %q", cs.name, e, cs.reason, cs.detail)
		}
		x := eventsOf([]DayLog{log}, EventCapExcess)
		switch {
		case cs.excess == "" && len(x) != 0:
			t.Errorf("%s: cap_excess %+v, want none", cs.name, x)
		case cs.excess != "" && (len(x) != 1 || x[0].Detail != cs.excess):
			t.Errorf("%s: cap_excess %+v, want one %q", cs.name, x, cs.excess)
		}
	}
}

// TestV4bNewDayCtxCarriesPrevCode 는 신호 단계 문맥이 마지막으로 판정된 국면의 이름과 코드를 둘 다 실음을 고정함 — US 레인 A 의 이전 상한은 코드로
// 갈리므로(중립 70% · 50%) 코드가 빠지면 둘째 줄이 안 팔림. 위 시험들은 문맥 칸을 직접 고치므로 newDayCtx 의 옮김은 여기서만 잼.
func TestV4bNewDayCtxCarriesPrevCode(t *testing.T) {
	sc, d := laneAScenario(t, MarketUS, map[string][]dspec{"P": flatSpecs("100.00", 260)})
	last := RegimeResult{Regime: RegimeNeutral, Code: CodeBelow20Above200}
	c, err := newDayCtx(sc.input(d, nil, nil), last)
	if err != nil {
		t.Fatal(err)
	}
	if got := c.prevJudged(); got != last {
		t.Errorf("prevJudged %+v, want %+v", got, last)
	}
}

// TestV4bCarriedOverRecorded 는 체결 못 하고 넘어가는 정정 매도마다 carried_over 한 줄이 남음을 고정함(사람 D10 108 3번 「원래 회차를 carried_over …로
// 남겨라」) — 세 계좌 · 넘어가는 원인 둘(분봉 판정 불가 · 체결 봉 0). 주문은 그대로 넘어감(넘어가는 순간에는 지우지 않음).
func TestV4bCarriedOverRecorded(t *testing.T) {
	for _, i := range v4Accounts {
		a, d1 := v4bDay1(t, i, nil)
		want := jsonOf(t, v4bSells(a))
		// (가) 분봉 판정 불가 — FillPhase.
		got, log := v4bFill(t, a, false)
		e := eventsOf([]DayLog{log}, EventCarriedOver)
		if len(e) != 1 || e[0].Account != a.ID || e[0].Market != MarketKR || e[0].Symbol != "X" || e[0].Reason != "regime_reduce" || e[0].Detail != "signal_date="+d1+" qty=455" {
			t.Errorf("%s minute unavailable: carried_over %+v, want one X regime_reduce signal_date=%s qty=455", a.ID, e, d1)
		}
		if s := jsonOf(t, v4bSells(got)); s != want {
			t.Errorf("%s minute unavailable: carried orders %s, want %s unchanged", a.ID, s, want)
		}
		// (나) 분봉은 받았으나 체결 봉 0 — 체결 seam 이 빈 봉 목록을 돌려줌.
		b := a
		b.Orders = append([]Order{}, a.Orders...)
		var log2 DayLog
		log2.Trades = map[string][]Trade{}
		if err := b.fillDay(&dayCtx{in: DayInput{Market: MarketKR, Date: "2026-02-03"}}, stubFills{}, map[string]*big.Rat{}, RegimeResult{}, GapResult{}, &log2); err != nil {
			t.Fatal(err)
		}
		if e := eventsOf([]DayLog{log2}, EventCarriedOver); len(e) != 1 || e[0].Symbol != "X" || e[0].Detail != "signal_date="+d1+" qty=455" {
			t.Errorf("%s no traded bar: carried_over %+v, want one X", a.ID, e)
		}
	}
}

// TestV4bCarriedCanceledWhenNotACapDropDay 는 넘어온 정정 매도가 정정 회차가 아닌 다음 신호 단계에서 지워지고 canceled_not_aggravated 한 줄이 남으며
// 그다음 체결 단계에 그 매도가 체결되지 않음을 고정함(사람 D10 108 3번 「악화 회차가 아니면 지워라」) — 세 계좌 · 회복 · 판정 불가 · 같은 국면.
func TestV4bCarriedCanceledWhenNotACapDropDay(t *testing.T) {
	cases := []struct {
		name string
		set  func(c *dayCtx)
	}{
		{"recovered", func(c *dayCtx) { c.prevRegime, c.regime.Regime, c.worsened = RegimeDefense, RegimeNeutral, false }},
		{"unjudged", func(c *dayCtx) {
			c.prevRegime, c.regime.Code, c.worsened, c.unjudged = RegimeDefense, ReasonRegimeBarStale, false, true
		}},
	}
	for _, cs := range cases {
		for _, i := range v4Accounts {
			a, d1 := v4bDay1(t, i, nil)
			a, _ = v4bFill(t, a, false)
			c := v4Ctx(t, MarketKR, map[string]string{"X": "1100", "Y": "900"})
			cs.set(c)
			log := DayLog{Trades: map[string][]Trade{}}
			v4Signals(t, &a, c, &log)
			if s := v4bSells(a); len(s) != 0 {
				t.Errorf("%s %s: sells %+v, want the carried correction removed", cs.name, a.ID, s)
			}
			e := eventsOf([]DayLog{log}, EventCanceledNotAggravated)
			if len(e) != 1 || e[0].Account != a.ID || e[0].Market != MarketKR || e[0].Symbol != "X" || e[0].Reason != "regime_reduce" || e[0].Detail != "signal_date="+d1+" qty=455" {
				t.Errorf("%s %s: canceled_not_aggravated %+v, want one X signal_date=%s qty=455", cs.name, a.ID, e, d1)
			}
			if r := eventsOf([]DayLog{log}, EventRegimeReduce); len(r) != 0 {
				t.Errorf("%s %s: regime_reduce %+v on a day that is not a cap drop", cs.name, a.ID, r)
			}
			if _, fl := v4bFill(t, a, true); len(fl.Trades[a.ID]) != 0 {
				t.Errorf("%s %s: next fill trades %+v, want none", cs.name, a.ID, fl.Trades[a.ID])
			}
		}
	}
}

// TestV4bCapStillDownSameRegimeNextDayCancelsAsWritten 는 「상한은 내려간 채 그대로인데 정정 매도만 하루 못 나간」 날(다음 날 국면 같음 — 회복 아님)도
// 사람 문장 그대로 「악화 회차가 아님」 이라 지움을 고정함(D10 108 3번 · Manager 읽기 ② 「사람에게 알릴 것」). 그 뒤로는 상한 + 10%p 초과 알림만 남음
// (노출 66.7% > 60%). 사람이 뒤집으면 술어 capDropped 한 곳을 바꿈 — 이 시험이 그때 바뀌는 줄.
func TestV4bCapStillDownSameRegimeNextDayCancelsAsWritten(t *testing.T) {
	for _, i := range v4Accounts {
		a, d1 := v4bDay1(t, i, nil)
		a, _ = v4bFill(t, a, false)
		c := v4Ctx(t, MarketKR, map[string]string{"X": "1100", "Y": "900"})
		c.prevRegime, c.worsened = RegimeDefense, false // 방어 → 방어
		log := DayLog{Trades: map[string][]Trade{}}
		v4Signals(t, &a, c, &log)
		if s := v4bSells(a); len(s) != 0 {
			t.Errorf("%s: sells %+v, want none", a.ID, s)
		}
		if e := eventsOf([]DayLog{log}, EventCanceledNotAggravated); len(e) != 1 || e[0].Detail != "signal_date="+d1+" qty=455" {
			t.Errorf("%s: canceled_not_aggravated %+v", a.ID, e)
		}
		if x := eventsOf([]DayLog{log}, EventCapExcess); len(x) != 1 || x[0].Detail != "cap=0.50 exposure=2000000 equity=3000000" {
			t.Errorf("%s: cap_excess %+v, want the alert only", a.ID, x)
		}
	}
}

// TestV4bCarriedRejudgedOnCapDropDay 는 다음 신호 단계가 또 정정 회차면 지움 기록 없이 그날 숫자로 새로 계산함을 고정함(D10 108 3번 「재판정」 · Manager 읽기 ②
// 「옛 수량을 그대로 쓰지 않음」). 중립 → 방어 · X 종가 1,000 · Y 900: 총자산 2,900,000 · 노출 1,900,000 → 450,000 초과 → X 450주
// (옛 455주를 이월 매도로 세면 1,445,000 ≤ 1,450,000 이라 455주 그대로 — 갈리는 픽스처).
func TestV4bCarriedRejudgedOnCapDropDay(t *testing.T) {
	for _, i := range v4Accounts {
		a, _ := v4bDay1(t, i, nil)
		a, _ = v4bFill(t, a, false)
		c := v4Ctx(t, MarketKR, map[string]string{"X": "1000", "Y": "900"})
		c.prevRegime = RegimeNeutral
		log := DayLog{Trades: map[string][]Trade{}}
		v4Signals(t, &a, c, &log)
		want := []Order{{Symbol: "X", Qty: "450", Reason: "regime_reduce", ReduceNeed: "450"}}
		if got := jsonOf(t, v4Sells(a)); got != jsonOf(t, want) {
			t.Errorf("%s: sells %s, want %s", a.ID, got, jsonOf(t, want))
		}
		if s := v4bSells(a); len(s) == 1 && s[0].SignalDate != c.in.Date {
			t.Errorf("%s: signal date %s, want today's %s", a.ID, s[0].SignalDate, c.in.Date)
		}
		if e := eventsOf([]DayLog{log}, EventCanceledNotAggravated); len(e) != 0 {
			t.Errorf("%s: canceled_not_aggravated %+v on a cap-drop day", a.ID, e)
		}
		if e := eventsOf([]DayLog{log}, EventRegimeReduce); len(e) != 1 || e[0].Detail != "cap_from=0.70 cap=0.50 exposure=1900000 reason_sells=0 reduce=450000" {
			t.Errorf("%s: regime_reduce %+v", a.ID, e)
		}
	}
}

// TestV4bSwallowedReasonSellRestored 는 사유 매도를 삼킨 정정 주문을 지우면 그 사유 매도가 원래 주문 그대로(수량 · 사유 · 신호일 · 종류) 남아 다음 날
// 체결됨을 고정함(D10 108 3번 「손절 · 이평 이탈 같은 사유 매도는 지금대로 넘긴다」) — 세 계좌. 정정이 없던 실행(첫날 상한 그대로)과 주문 · 체결 바이트 비교.
func TestV4bSwallowedReasonSellRestored(t *testing.T) {
	reason := v4SellOrder("X", "100", "ma20_break", "")
	for _, i := range v4Accounts {
		// 정정이 있던 실행: 첫날 정정 주문이 이월된 사유 매도 100주를 삼킴(100 + 355 = 455).
		a, d1 := v4bDay1(t, i, []Order{reason})
		if s := v4Sells(a); len(s) != 1 || s[0].Qty != "455" || s[0].Reason != "regime_reduce" {
			t.Fatalf("%s: day 1 sells %+v, want the 455 correction that swallowed the reason sell", a.ID, s)
		}
		a, _ = v4bFill(t, a, false)
		c := v4Ctx(t, MarketKR, map[string]string{"X": "1100", "Y": "900"})
		c.prevRegime, c.regime.Regime, c.worsened = RegimeDefense, RegimeNeutral, false
		log := DayLog{Trades: map[string][]Trade{}}
		v4Signals(t, &a, c, &log)
		if e := eventsOf([]DayLog{log}, EventCanceledNotAggravated); len(e) != 1 || e[0].Detail != "signal_date="+d1+" qty=455 kept=100" {
			t.Errorf("%s: canceled_not_aggravated %+v, want qty=455 kept=100", a.ID, e)
		}
		// 정정이 없던 실행: 첫날 방어 → 방어(상한 그대로) — 사유 매도가 그대로 넘어감.
		n := NewLedger().Accounts[i]
		n.Cash[MarketKR] = "1000000"
		n.Positions = []Position{v4Pos(n.ID, MarketKR, "X", "1000", "1000.0000"), v4Pos(n.ID, MarketKR, "Y", "1000", "1000.0000")}
		n.Orders = []Order{reason}
		c0 := v4Ctx(t, MarketKR, map[string]string{"X": "1100", "Y": "900"})
		c0.prevRegime, c0.worsened = RegimeDefense, false
		v4Signals(t, &n, c0, &DayLog{Trades: map[string][]Trade{}})
		n, _ = v4bFill(t, n, false)
		c2 := v4Ctx(t, MarketKR, map[string]string{"X": "1100", "Y": "900"})
		c2.prevRegime, c2.regime.Regime, c2.worsened = RegimeDefense, RegimeNeutral, false
		v4Signals(t, &n, c2, &DayLog{Trades: map[string][]Trade{}})
		got, want := jsonOf(t, v4bSells(a)), jsonOf(t, v4bSells(n))
		if got != want || want != jsonOf(t, []Order{reason}) {
			t.Errorf("%s: restored sells %s, want %s (the run without a correction)", a.ID, got, want)
		}
		_, fa := v4bFill(t, a, true)
		_, fn := v4bFill(t, n, true)
		if ta, tn := jsonOf(t, fa.Trades[a.ID]), jsonOf(t, fn.Trades[n.ID]); ta != tn || len(fa.Trades[a.ID]) != 1 || fa.Trades[a.ID][0].Reason != "ma20_break" || fa.Trades[a.ID][0].Qty != "100" {
			t.Errorf("%s: next fill %s, want %s (one ma20_break 100)", a.ID, ta, tn)
		}
	}
}

// TestV4bPureReasonSellUntouched 는 정정이 아닌 사유 매도(이평 이탈 · 논리 손절)가 넘어갈 때 새 사건 0 · 다음 신호 단계에서 그대로 · 다음 체결이 지금과 같음을
// 고정함(D10 108 3번 「사유 매도는 지금대로 넘긴다」) — 세 계좌, 다음 날이 회복 · 판정 불가 · 정정 회차여도.
func TestV4bPureReasonSellUntouched(t *testing.T) {
	for _, reason := range []string{"ma20_break", "logic_stop:audit_nonclean"} {
		for _, i := range v4Accounts {
			for _, next := range []string{"recovered", "unjudged", "cap drop"} {
				a := NewLedger().Accounts[i]
				a.Cash[MarketKR] = "1000000"
				a.Positions = []Position{v4Pos(a.ID, MarketKR, "X", "1000", "1000.0000"), v4Pos(a.ID, MarketKR, "Y", "1000", "1000.0000")}
				o := v4SellOrder("X", "1000", reason, "")
				a.Orders = []Order{o}
				a, fl := v4bFill(t, a, false)
				if e := eventsOf([]DayLog{fl}, EventCarriedOver); len(e) != 0 {
					t.Errorf("%s %s: carried_over %+v for a reason sell", reason, a.ID, e)
				}
				c := v4Ctx(t, MarketKR, map[string]string{"X": "1100", "Y": "900"})
				switch next {
				case "recovered":
					c.prevRegime, c.regime.Regime, c.worsened = RegimeDefense, RegimeNeutral, false
				case "unjudged":
					c.prevRegime, c.regime.Code, c.worsened, c.unjudged = RegimeDefense, ReasonRegimeBarStale, false, true
				}
				log := DayLog{Trades: map[string][]Trade{}}
				v4Signals(t, &a, c, &log)
				if e := eventsOf([]DayLog{log}, EventCanceledNotAggravated); len(e) != 0 {
					t.Errorf("%s %s %s: canceled_not_aggravated %+v", reason, a.ID, next, e)
				}
				if got := jsonOf(t, v4bSells(a)); got != jsonOf(t, []Order{o}) {
					t.Errorf("%s %s %s: sells %s, want the reason sell unchanged", reason, a.ID, next, got)
				}
				_, f2 := v4bFill(t, a, true)
				if ts := f2.Trades[a.ID]; len(ts) != 1 || ts[0].Kind != TradeOpenSell || ts[0].Qty != "1000" || ts[0].Reason != reason || ts[0].RoundUpExtra != "" {
					t.Errorf("%s %s %s: next fill %+v, want one open_sell 1000 %s", reason, a.ID, next, ts, reason)
				}
			}
		}
	}
}

// TestV4bSwallowedFieldOnlyOnCorrection 는 삼킨 주문 칸이 사유 매도를 삼킨 정정 주문에만 생기고 다른 주문 JSON 에는 칸이 없음을 고정함(바이트 불변).
func TestV4bSwallowedFieldOnlyOnCorrection(t *testing.T) {
	for _, i := range v4Accounts {
		a, _ := v4bDay1(t, i, nil) // 삼킨 것 없는 정정 주문
		if s := jsonOf(t, a.Orders); strings.Contains(s, "swallowed") {
			t.Errorf("%s: plain correction carries the field: %s", a.ID, s)
		}
		w, _ := v4bDay1(t, i, []Order{v4SellOrder("X", "100", "ma20_break", "")})
		if s := v4bSells(w); len(s) != 1 || s[0].Swallowed == nil || jsonOf(t, *s[0].Swallowed) != jsonOf(t, v4SellOrder("X", "100", "ma20_break", "")) {
			t.Errorf("%s: correction %+v, want the swallowed reason sell carried", w.ID, s)
		}
	}
}

// TestV4bSwallowedRejectedWhenBroken 는 삼킨 주문 칸이 규칙을 어기면 원장을 읽을 때 거절함을 고정함: 정정 주문에만 · 같은 시장 · 종목 · 매도 ·
// 수량이 양수이고 정정 주문 수량 이하 · 삼킨 것이 정정 주문이 아님(되살린 주문이 다시 정정으로 걷히는 고리 방지 — 구현자가 채움).
func TestV4bSwallowedRejectedWhenBroken(t *testing.T) {
	ok := v4SellOrder("X", "100", "ma20_break", "")
	mod := func(f func(o *Order)) *Order { o := ok; f(&o); return &o }
	cases := []struct {
		name  string
		outer Order
	}{
		{"on a reason sell", func() Order { o := v4SellOrder("X", "455", "ma20_break", ""); o.Swallowed = &ok; return o }()},
		{"other market", func() Order {
			o := v4SellOrder("X", "455", "regime_reduce", "455")
			o.Swallowed = mod(func(o *Order) { o.Market = MarketUS })
			return o
		}()},
		{"other symbol", func() Order {
			o := v4SellOrder("X", "455", "regime_reduce", "455")
			o.Swallowed = mod(func(o *Order) { o.Symbol = "Y" })
			return o
		}()},
		{"buy", func() Order {
			o := v4SellOrder("X", "455", "regime_reduce", "455")
			o.Swallowed = mod(func(o *Order) { o.Side = SideBuy })
			return o
		}()},
		{"zero qty", func() Order {
			o := v4SellOrder("X", "455", "regime_reduce", "455")
			o.Swallowed = mod(func(o *Order) { o.Qty = "0" })
			return o
		}()},
		{"broken qty", func() Order {
			o := v4SellOrder("X", "455", "regime_reduce", "455")
			o.Swallowed = mod(func(o *Order) { o.Qty = "abc" })
			return o
		}()},
		{"more than the correction", func() Order {
			o := v4SellOrder("X", "455", "regime_reduce", "455")
			o.Swallowed = mod(func(o *Order) { o.Qty = "456" })
			return o
		}()},
		{"nested correction", func() Order {
			o := v4SellOrder("X", "455", "regime_reduce", "455")
			o.Swallowed = mod(func(o *Order) { o.Reason = "regime_reduce" })
			return o
		}()},
	}
	for _, cs := range cases {
		b := newFillBench(t)
		b.stock("X", "1000", "1000", nil)
		a := &b.l.Accounts[1]
		a.Positions = []Position{v4Pos(a.ID, MarketKR, "X", "1000", "1000.0000")}
		a.Orders = []Order{cs.outer}
		if _, _, err := b.runErr(); err == nil || !strings.Contains(err.Error(), "swallowed") {
			t.Errorf("%s: err %v, want a swallowed rejection", cs.name, err)
		}
	}
	// 대조: 규칙을 지킨 칸(수량 = 정정 주문 수량 포함)은 받음.
	for _, q := range []string{"100", "455"} {
		b := newFillBench(t)
		b.stock("X", "1000", "1000", nil)
		a := &b.l.Accounts[1]
		a.Positions = []Position{v4Pos(a.ID, MarketKR, "X", "1000", "1000.0000")}
		o := v4SellOrder("X", "455", "regime_reduce", "455")
		o.Swallowed = mod(func(o *Order) { o.Qty = q })
		a.Orders = []Order{o}
		if _, _, err := b.runErr(); err != nil {
			t.Errorf("valid swallowed qty %s rejected: %v", q, err)
		}
	}
}

// TestV4bCarriedReportLine 는 넘어온 정정 매도와 그중 지운 것의 리포트 줄을 고정함(D10 108 3번 「세는 표에서 사라지면 「왜 안 팔았나」를 못 읽는다」 —
// 계좌 · 시장 · 날짜 · 종목). 팔라는 말 없음. 기록이 없으면 줄 없음(머리말 바이트 그대로 — capExcessLine 관례).
func TestV4bCarriedReportLine(t *testing.T) {
	d1, d2, d3 := "2027-01-04", "2027-01-05", "2027-01-06"
	ev := func(id, kind, sym string) Event {
		return Event{Account: id, Market: MarketKR, Symbol: sym, Kind: kind, Reason: "regime_reduce", Detail: "signal_date=2027-01-01 qty=1"}
	}
	root := t.TempDir()
	writeSynth(t, root, MarketKR, d1, StageFills, synthStage{events: []Event{ev(AccountA, EventCarriedOver, "X"), ev(AccountB, EventCarriedOver, "X")}})
	writeSynth(t, root, MarketKR, d1, stageSignals, synthStage{events: []Event{ev(AccountA, EventCanceledNotAggravated, "X")}})
	writeSynth(t, root, MarketKR, d2, StageFills, synthStage{events: []Event{ev(AccountB, EventCarriedOver, "Y")}})
	writeSynth(t, root, MarketKR, d2, stageSignals, synthStage{})
	writeSynth(t, root, MarketKR, d3, StageFills, synthStage{})
	writeSynth(t, root, MarketKR, d3, stageSignals, synthStage{})
	head, _ := w3cbReport(t, root, d3)
	w3cbWant(t, "head", head, "- 넘어온 정정 매도(regime_reduce — 체결 못 하고 다음 거래일로 넘어감 carried_over · 그중 악화 회차가 아니라 지움 canceled_not_aggravated — "+
		"계좌 · 시장 · 날짜 · 종목)\n"+
		"  - A KR 넘어옴 2027-01-04 X / 지움 2027-01-04 X\n"+
		"  - B KR 넘어옴 2027-01-04 X · 2027-01-05 Y / 지움 없음\n")
	for _, bad := range []string{"매도하", "팔아", "팔 것"} {
		if strings.Contains(head, bad) {
			t.Errorf("head advises selling (%q)", bad)
		}
	}
	empty := t.TempDir()
	writeSynth(t, empty, MarketKR, d1, StageFills, synthStage{})
	writeSynth(t, empty, MarketKR, d1, stageSignals, synthStage{})
	if head, _ := w3cbReport(t, empty, d1); strings.Contains(head, "넘어온 정정 매도") {
		t.Errorf("carried line without events:\n%s", head)
	}
}

// TestV4bUnjudgedDayAfterNeutralCancels 는 판정 불가일이 정정 회차가 아님을 이전 상한이 그날 상한보다 높을 때도 고정함(변이 P08 — 술어의 판정 불가 항).
// 이전 판정 중립(70%) → 판정 불가(낡은 봉 — RegimeAt 이 방어 50% 로 둠): 상한 값은 내려간 것처럼 보이지만 판정되지 않은 날이라 넘어온 정정 매도를 지우고
// canceled_not_aggravated 한 줄을 남기며 새 정정 0(사람 D10 108 3번 「악화 회차가 아니면 지워라」 · 판정 불가일은 악화로 세지 않음 — design D7).
// 삼킨 사유 매도가 있는 변형은 그 주문이 원래대로 되살아나고 kept= 가 붙음. 세 계좌.
func TestV4bUnjudgedDayAfterNeutralCancels(t *testing.T) {
	reason := v4SellOrder("X", "100", "ma20_break", "")
	cases := []struct {
		name    string
		carried []Order // 첫날 전에 이월된 사유 매도
		kept    string  // 지움 detail 끝(삼킨 주문 수량)
		want    []Order // 지운 뒤 남는 매도
	}{
		{"plain", nil, "", nil},
		{"swallowed", []Order{reason}, " kept=100", []Order{reason}},
	}
	for _, cs := range cases {
		for _, i := range v4Accounts {
			a, d1 := v4bDay1(t, i, cs.carried)
			a, _ = v4bFill(t, a, false)
			c := v4Ctx(t, MarketKR, map[string]string{"X": "1100", "Y": "900"})
			c.prevRegime, c.prevCode = RegimeNeutral, ""
			c.regime.Regime, c.regime.Code, c.worsened, c.unjudged = RegimeDefense, ReasonRegimeBarStale, false, true
			log := DayLog{Trades: map[string][]Trade{}}
			v4Signals(t, &a, c, &log)
			if got, want := jsonOf(t, v4bSells(a)), jsonOf(t, cs.want); got != want {
				t.Errorf("%s %s: sells %s, want %s", cs.name, a.ID, got, want)
			}
			if n := len(a.Orders) - len(cs.want); n != 0 {
				t.Errorf("%s %s: %d new orders on an unjudged day, want 0: %+v", cs.name, a.ID, n, a.Orders)
			}
			e := eventsOf([]DayLog{log}, EventCanceledNotAggravated)
			if len(e) != 1 || e[0].Account != a.ID || e[0].Market != MarketKR || e[0].Symbol != "X" || e[0].Reason != "regime_reduce" ||
				e[0].Detail != "signal_date="+d1+" qty=455"+cs.kept {
				t.Errorf("%s %s: canceled_not_aggravated %+v, want one X signal_date=%s qty=455%s", cs.name, a.ID, e, d1, cs.kept)
			}
			if r := eventsOf([]DayLog{log}, EventRegimeReduce); len(r) != 0 {
				t.Errorf("%s %s: regime_reduce %+v on an unjudged day", cs.name, a.ID, r)
			}
		}
	}
}

// v4bRegimes 는 상한 표의 국면 이름 × 코드 전부임(공세 · 중립 둘 · 방어 · 판정 불가 방어 · 빈 값 — 마지막은 이전 판정 없음).
var v4bRegimes = []RegimeResult{
	{Regime: RegimeOffense}, {Regime: RegimeNeutral}, {Regime: RegimeNeutral, Code: CodeBelow20Above200},
	{Regime: RegimeDefense}, {Regime: RegimeDefense, Code: ReasonMA200Unavailable}, {},
}

// TestV4bKRCapSameForAllAccounts 는 변이 P04(레인 B 의 이전 상한을 레인 A 식으로)가 동등인 의존 둘 중 하나를 고정함: KR 에서는 레인 A 의 상한식과
// 국면 상한이 모든 국면 이름 × 코드에서 같음(US 50% 제한은 US 에만). 나머지 하나(레인 B 는 US 신호 단계에 안 닿음)는 TestV4bLaneBNeverReachesUSSignalStage.
func TestV4bKRCapSameForAllAccounts(t *testing.T) {
	for _, r := range v4bRegimes {
		a, b, n := accountCap(AccountA, MarketKR, r), accountCap(AccountB, MarketKR, r), accountCap(AccountBNoAvg, MarketKR, r)
		if a.Cmp(b) != 0 || b.Cmp(n) != 0 {
			t.Errorf("KR %+v: caps A %s B %s B-noavg %s, want equal", r, a.FloatString(2), b.FloatString(2), n.FloatString(2))
		}
	}
}

// TestV4bLaneBNeverReachesUSSignalStage 는 변이 P04 의 다른 의존을 고정함: US 의 상한이 내려간 날(공세 → 방어)에도 B · B-noavg 계좌는 US 신호 단계에서
// 주문 · 사건이 0 임(SignalPhase 가 US 에서 레인 B 를 안 부름). 같은 날 레인 A 는 regime_reduce 한 줄 — 상한이 내려간 날에 닿았음을 보이는 양성 대조.
func TestV4bLaneBNeverReachesUSSignalStage(t *testing.T) {
	days := tradingDays(t, "2025-01-01", 260)
	falling := make([]dspec, 260)
	for i := range falling {
		falling[i] = flatSpec(fmt.Sprint(2400-i), "1")
	}
	l := NewLedger()
	for _, st := range []struct {
		day   int
		index []DailyBar
	}{{258, dailyFor(t, MarketUS, days[:259], risingIndex(259))}, {259, dailyFor(t, MarketUS, days, falling)}} {
		d := days[st.day]
		in := DayInput{Market: MarketUS, Date: d, TradingDays: days, IndexDaily: st.index, Daily: map[string][]DailyBar{}}
		next, log, err := AdvanceDay(l, in, fillsFor(MarketUS, d, minuteDay(t, MarketUS, d, "2500", nil), map[string][]Bar{}))
		if err != nil {
			t.Fatalf("%s: %v", d, err)
		}
		for _, e := range log.Events {
			if e.Account == AccountB || e.Account == AccountBNoAvg {
				t.Errorf("%s: US event for lane B account %+v", d, e)
			}
		}
		if st.day == 259 {
			if r := eventsOf([]DayLog{log}, EventRegimeReduce); len(r) != 1 || r[0].Account != AccountA || r[0].Reason != "offense→defense" {
				t.Errorf("%s: regime_reduce %+v, want lane A offense→defense only (the cap-drop day was reached)", d, r)
			}
		}
		l = next
	}
	for _, a := range l.Accounts {
		if a.ID != AccountA && len(a.Orders) != 0 {
			t.Errorf("%s: orders %+v after US signal stages, want none", a.ID, a.Orders)
		}
	}
}

// TestV4bFirstJudgedDayNeverCorrects 는 변이 P09(술어의 「이전 판정 없음」 항)가 동등인 의존을 고정함: 이전 판정이 없으면 이전 상한이 accountCap(빈 국면)
// = 그 시장 · 계좌 상한 표의 최솟값이라 내려갈 수 없음 — 첫 판정일 × 국면 × 시장 둘 × 계좌 셋에서 capDropped 거짓 · 정정 주문 0 · regime_reduce 0.
// 이 등식이 깨지면(예: 모르는 국면의 기본값을 방어보다 높게) P09 는 살아 있는 결함이 됨.
func TestV4bFirstJudgedDayNeverCorrects(t *testing.T) {
	marks := map[Market]map[string]string{MarketKR: {"X": "1100", "Y": "900"}, MarketUS: {"P": "100.00"}}
	for _, m := range []Market{MarketKR, MarketUS} {
		for _, i := range v4Accounts {
			id := NewLedger().Accounts[i].ID
			low := accountCap(id, m, v4bRegimes[0])
			for _, r := range v4bRegimes[:len(v4bRegimes)-1] {
				low = minRat(low, accountCap(id, m, r))
			}
			if got := accountCap(id, m, RegimeResult{}); got.Cmp(low) != 0 {
				t.Errorf("%s %s: cap with no judged regime %s, want the table minimum %s", m, id, got.FloatString(2), low.FloatString(2))
			}
			for _, r := range v4bRegimes[:len(v4bRegimes)-1] {
				c := v4Ctx(t, m, marks[m])
				c.prevRegime, c.prevCode, c.regime, c.worsened = "", "", r, false
				a := NewLedger().Accounts[i]
				switch {
				case m == MarketKR:
					a.Cash[MarketKR] = "1000000"
					a.Positions = []Position{v4Pos(a.ID, MarketKR, "X", "1000", "1000.0000"), v4Pos(a.ID, MarketKR, "Y", "1000", "1000.0000")}
				case a.ID == AccountA:
					a.Cash[MarketUS] = "4.31"
					a.Positions = []Position{v4Pos(AccountA, MarketUS, "P", "0.1100", "100.0000")}
				}
				if a.capDropped(c) {
					t.Errorf("%s %s %+v: capDropped on the first judged day", m, a.ID, r)
				}
				log := DayLog{Trades: map[string][]Trade{}}
				v4Signals(t, &a, c, &log)
				if s := v4bSells(a); len(s) != 0 {
					t.Errorf("%s %s %+v: sells %+v on the first judged day", m, a.ID, r, s)
				}
				if e := eventsOf([]DayLog{log}, EventRegimeReduce); len(e) != 0 {
					t.Errorf("%s %s %+v: regime_reduce %+v on the first judged day", m, a.ID, r, e)
				}
			}
		}
	}
}
