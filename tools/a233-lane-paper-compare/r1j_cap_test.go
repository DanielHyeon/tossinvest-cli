package main

// r1j_cap_test.go 는 k 3 ~ 9 의 하향과 「보유 초과 · 매도 안 함」 시험임(design D10 137 (라) · (마) · D10 138 (가) · (나) — 사람 회신 2026-12-17 16:38
// 「상한이 내려가도 새 매수 한도만 낮춘다. 보유분 초과는 그대로 둔다」 · 「초과 상태는 리포트에 「보유 초과 · 매도 안 함 · 사유: 자료 구멍 k」로 남겨」).
// 하향은 체결 때 매수 상한 한 자리(placeBuy)에서만 사다리 한 칸 아래 — 정정 매도 · 초과 알림 · 악화 비교 · 국면 이름은 하향 전 그대로.
// 종목 · 금액은 전부 지어낸 값.

import (
	"fmt"
	"math/big"
	"strings"
	"testing"
)

// r1jAvgBench 는 계좌 B 에 S · Z 를 들고 S 물타기 100주 @990(금액 99,000) 주문을 둔 체결 단계임(총자산 2,000,000).
// z 는 Z 보유 수량(평가 1000) — 600 이면 노출 1,000,000(50%), 950 이면 1,350,000(67.5%).
func r1jAvgBench(t *testing.T, regime RegimeResult, z string) (Ledger, DayLog) {
	t.Helper()
	b := newFillBench(t)
	b.l.Progress[MarketKR] = MarketProgress{Date: b.days[0], Stage: StageDone, Regime: regime, LastJudged: RegimeResult{Regime: regime.Regime}}
	b.stock("S", "1000", "1000", map[string]Bar{"10:00": {Open: "1000", High: "1000", Low: "985", Close: "990", Volume: "100"}})
	b.stock("Z", "1000", "1000", nil)
	acc := &b.l.Accounts[1]
	var zq int
	fmt.Sscan(z, &zq)
	acc.Cash[MarketKR] = fmt.Sprint(2000000 - 400000 - zq*1000)
	zp := bPosition("Z", z, "1000.0000")
	zp.Sector = "C27"
	acc.Positions = []Position{bPosition("S", "400", "1000.0000"), zp}
	acc.Orders = []Order{{Market: MarketKR, Symbol: "S", Sector: "C26", Side: SideBuy, Kind: OrderLimit, Qty: "100", Limit: "990", AveragingTranche: 1, SignalDate: b.days[0]}}
	return b.run()
}

// TestR1jDowngradeOnlyTheBuyCap 는 체결 때 매수 상한이 k 3 ~ 9 에서만 한 칸 내려감(공격 0.9 → 0.7 · 중립 0.7 → 0.5 · 방어 0.5 그대로)과
// 하향 전 / 후 상한 · k 가 기록에 글자로 남음을 고정함(경계 2 / 3 · 9 / 10 은 숫자 그대로).
func TestR1jDowngradeOnlyTheBuyCap(t *testing.T) {
	for _, c := range []struct {
		name   string
		regime RegimeResult
		z      string
		bought bool
		reason string
		detail string
	}{
		{"neutral k=2 (control)", RegimeResult{Regime: RegimeNeutral, IndexGapCount: 2}, "600", true, "", ""},
		{"neutral k=3 → 0.50", RegimeResult{Regime: RegimeNeutral, IndexGapCount: 3}, "600", false, "averaging_gap_regime_cap", "cap=0.70→0.50 k=3"},
		{"neutral k=9 → 0.50", RegimeResult{Regime: RegimeNeutral, IndexGapCount: 9}, "600", false, "averaging_gap_regime_cap", "cap=0.70→0.50 k=9"},
		{"offense k=2 (control)", RegimeResult{Regime: RegimeOffense, IndexGapCount: 2}, "950", true, "", ""},
		{"offense k=3 → 0.70 (one step, not two)", RegimeResult{Regime: RegimeOffense, IndexGapCount: 3}, "950", false, "averaging_gap_regime_cap", "cap=0.90→0.70 k=3"},
		{"offense k=3 with room under 0.70", RegimeResult{Regime: RegimeOffense, IndexGapCount: 3}, "600", true, "", ""},
		{"defense k=3 — no lower step", RegimeResult{Regime: RegimeDefense, IndexGapCount: 3}, "600", false, "averaging_regime_cap", ""},
		// k ≥ 10 은 판정 불가(방어 상한) — 하향 등급이 아님(방어 0.5 그대로, gap 표지 없음).
		{"k=10 unjudged", RegimeResult{Regime: RegimeDefense, Code: "index_gaps_over_limit", IndexGapCount: 10}, "600", false, "averaging_regime_cap", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, log := r1jAvgBench(t, c.regime, c.z)
			bought := len(log.Trades[AccountB]) == 1
			if bought != c.bought {
				t.Fatalf("B trades %v, want bought %t", kinds(log.Trades[AccountB]), c.bought)
			}
			e := eventsOf([]DayLog{log}, EventHeld)
			if c.bought {
				if len(e) != 0 {
					t.Errorf("held events %+v on a fill", e)
				}
				return
			}
			if len(e) != 1 || e[0].Reason != c.reason || e[0].Detail != c.detail {
				t.Errorf("held events %+v, want one %q detail %q", e, c.reason, c.detail)
			}
		})
	}
	// US 레인 A 의 50% 제한(중립 · 200일선 아래)은 이미 사다리 바닥 — 한 칸 아래가 없어 그대로.
	if got := gapCapDown(accountCap(AccountA, MarketUS, RegimeResult{Regime: RegimeNeutral})); got.FloatString(2) != "0.50" {
		t.Errorf("US lane A neutral cap after a downgrade = %s, want 0.50", got.FloatString(2))
	}
}

// TestR1jDowngradeReducedBuyRecord 는 하향된 상한이 새 진입 수량을 줄이면 buy_reduced 사유가 gap_regime_cap, detail 에 하향 전 / 후 상한과 k 가
// 글자로 남고(셀 수 있게), 매수가 하향된 상한(0.5)까지만 참을 고정함. k = 2 대조는 하향 전 상한(0.7)으로 줄고 사유는 regime_cap.
// 장부: 계좌 A 현금 1,500,000 · X 1000주 @1000(다른 업종) → 총자산 2,500,000 · 노출 1,000,000. P 진입 예산 800,000.
func TestR1jDowngradeReducedBuyRecord(t *testing.T) {
	for _, c := range []struct {
		k              int
		reason, suffix string
		capRatio       string
	}{
		{2, "regime_cap", "", "0.7"},
		{3, "gap_regime_cap", " cap=0.70→0.50 k=3", "0.5"},
	} {
		b := newFillBench(t)
		b.l.Progress[MarketKR] = MarketProgress{Date: b.days[0], Stage: StageDone, Regime: RegimeResult{Regime: RegimeNeutral, IndexGapCount: c.k}, LastJudged: RegimeResult{Regime: RegimeNeutral}}
		b.stock("P", "1270", "1270", nil)
		b.stock("X", "1000", "1000", nil)
		a := &b.l.Accounts[0]
		a.Cash[MarketKR] = "1500000"
		a.Positions = []Position{withStopPct(Position{Market: MarketKR, Symbol: "X", Sector: "C27", Qty: "1000", AvgPrice: "1000.0000", Invested: "1000000", LastBuyPrice: "1000", LastBuyQty: "1000", Tranche: 1}, 12)}
		a.Orders = []Order{{Market: MarketKR, Symbol: "P", Sector: "C26", Side: SideBuy, Kind: OrderEntry, Budget: "800000", New: true, Tranche: 1, ATR: "50", High52: "1400", SignalDate: b.days[0]}}
		l, log := b.run()
		e := eventsOf([]DayLog{log}, EventBuyReduced)
		if len(e) != 1 || e[0].Reason != c.reason || !strings.HasSuffix(e[0].Detail, c.suffix) || strings.Count(e[0].Detail, "cap=") != strings.Count(c.suffix, "cap=") {
			t.Errorf("k=%d buy_reduced %+v, want one %q ending %q", c.k, e, c.reason, c.suffix)
			continue
		}
		bk, _ := l.Accounts[0].book(MarketKR, map[string]*big.Rat{"P": ratio("1270"), "X": ratio("1000")})
		limit := mul(ratio(c.capRatio), bk.equity)
		if bk.exposure.Cmp(limit) > 0 || add(bk.exposure, ratio("1270")).Cmp(limit) <= 0 {
			t.Errorf("k=%d exposure %s equity %s — want filled up to the %s cap (within one share)", c.k, bk.exposure.FloatString(0), bk.equity.FloatString(0), c.capRatio)
		}
	}
}

// r1jSignalCtx 는 오르는 지수(공격)에서 drop 날짜 봉을 뺀 신호 단계 문맥임(마지막 판정 국면 = 공격). X 는 평평한 1000 의 300봉.
func r1jSignalCtx(t *testing.T, drop ...string) *dayCtx {
	t.Helper()
	days := tradingDays(t, "2025-01-01", 300)
	ix := newR1iIndex(t, MarketKR, days)
	for _, d := range drop {
		ix.drop(d)
	}
	sc := scenario{m: MarketKR, days: days, index: ix.bars, daily: map[string][]DailyBar{"X": dailyFor(t, MarketKR, days, flatSpecs("1000", 300))}}
	c, err := newDayCtx(sc.input(days[299], nil, []CandidateB{}), RegimeResult{Regime: RegimeOffense})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// TestR1jDowngradeIsNotAWorsening 는 k 가 0 → 3 이 되는 날(국면은 공격 그대로)에 정정 매도 0(regime_reduce 없음) · 악화 아님 · 국면 이름 · 코드 그대로 ·
// 초과 알림은 하향 전 상한(0.9 + 10%p) 기준 · 「보유 초과 · 매도 안 함」 한 줄(주문 0)을 고정함. 노출 80%(공격 0.9 안, 하향된 0.7 위).
func TestR1jDowngradeIsNotAWorsening(t *testing.T) {
	days := tradingDays(t, "2025-01-01", 300)
	c := r1jSignalCtx(t, days[200], days[201], days[202])
	if c.regime.Regime != RegimeOffense || c.regime.Code != "" || c.regime.IndexGapCount != 3 || c.worsened || c.unjudged {
		t.Fatalf("ctx regime %q code %q k %d worsened %t unjudged %t, want offense · judged · k 3 · not worsened", c.regime.Regime, c.regime.Code, c.regime.IndexGapCount, c.worsened, c.unjudged)
	}
	for _, i := range v4Accounts {
		a := NewLedger().Accounts[i]
		a.Cash[MarketKR] = "400000"
		a.Positions = []Position{v4Pos(a.ID, MarketKR, "X", "1600", "1000.0000")}
		log := DayLog{Trades: map[string][]Trade{}}
		v4Signals(t, &a, c, &log)
		if n := len(eventsOf([]DayLog{log}, EventRegimeReduce)); n != 0 || len(v4Sells(a)) != 0 {
			t.Errorf("%s: regime_reduce %d sells %+v, want none (k 3 lowers only the buy cap)", a.ID, n, v4Sells(a))
		}
		if n := len(eventsOf([]DayLog{log}, EventCapExcess)); n != 0 {
			t.Errorf("%s: cap_excess %d — 80%% is under the undowngraded 0.9 + 10%%p", a.ID, n)
		}
		e := eventsOf([]DayLog{log}, EventGapCapExcessHeld)
		if len(e) != 1 || e[0].Account != a.ID || e[0].Reason != RegimeOffense || e[0].Detail != "k=3 cap=0.90 gap_cap=0.70 exposure=1600000 equity=2000000" {
			t.Errorf("%s: gap_cap_excess_held %+v, want one k=3 cap=0.90 gap_cap=0.70 exposure=1600000 equity=2000000", a.ID, e)
		}
	}
}

// TestR1jGapCapExcessHeldBoundaries 는 「보유 초과 · 매도 안 함」 의 경계를 고정함: 하향된 상한 × 총자산을 「넘게」(같으면 없음) · k 0 ~ 2 · 판정 불가일은 없음 ·
// 실제 정정 매도 회차와 겹쳐도 정정 수량이 k 와 무관하게 같음(이 줄은 정정 판단에 닿지 않음) · 이벤트 글자 그대로 ·
// 상한이 이미 사다리 맨 아래(0.5)면 구멍이 내린 것이 없으므로 기록 없음(r1j2 — design D10 141 (가) 「하향된 상한이 하향 전 상한보다 낮을 때만」).
func TestR1jGapCapExcessHeldBoundaries(t *testing.T) {
	for _, c := range []struct {
		name     string
		cash     string
		k        int
		unjudged bool
		want     string
	}{
		{"over the downgraded cap", "1199999", 3, false, "k=3 cap=0.70 gap_cap=0.50 exposure=1200000 equity=2399999"},
		{"exactly the downgraded cap", "1200000", 3, false, ""},
		{"k=2 no downgrade", "1199999", 2, false, ""},
		{"k=9 still downgrade", "1199999", 9, false, "k=9 cap=0.70 gap_cap=0.50 exposure=1200000 equity=2399999"},
		{"unjudged day", "1199999", 3, true, ""},
	} {
		for _, i := range v4Accounts {
			cx := v4Ctx(t, MarketKR, map[string]string{"X": "1200"})
			cx.regime.Regime, cx.regime.IndexGapCount, cx.prevRegime, cx.worsened, cx.unjudged = RegimeNeutral, c.k, RegimeNeutral, false, c.unjudged
			if c.unjudged {
				cx.regime.Code = ReasonIndexWindowUnverified
			}
			a := NewLedger().Accounts[i]
			a.Cash[MarketKR] = c.cash
			a.Positions = []Position{v4Pos(a.ID, MarketKR, "X", "1000", "1200.0000")}
			log := DayLog{Trades: map[string][]Trade{}}
			v4Signals(t, &a, cx, &log)
			e := eventsOf([]DayLog{log}, "gap_cap_excess_held")
			switch {
			case c.want == "" && len(e) != 0:
				t.Errorf("%s %s: %+v, want none", c.name, a.ID, e)
			case c.want != "" && (len(e) != 1 || e[0].Detail != c.want || e[0].Kind != "gap_cap_excess_held"):
				t.Errorf("%s %s: %+v, want one %q", c.name, a.ID, e, c.want)
			}
			if len(v4Sells(a)) != 0 || len(eventsOf([]DayLog{log}, EventRegimeReduce)) != 0 {
				t.Errorf("%s %s: sells %+v — the record must not sell", c.name, a.ID, v4Sells(a))
			}
		}
	}
	// 상한이 이미 사다리 맨 아래(0.5)인 판정된 날(악화 아님): 구멍이 내린 상한이 없으므로 노출이 0.5 × 총자산을 넘어도 기록 없음(r1j2 — design D10 141 (가)).
	// KR 방어(세 계좌) · 레인 A 의 US 50% 제한(중립 · 200일선 아래 — laneACap). 바닥임은 accountCap 으로 먼저 단언함(표본이 바닥이 아니면 시험이 빈말이 됨).
	for _, c := range []struct {
		name   string
		m      Market
		regime string
		ids    []int
		px     string
		avg    string
		cash   string
	}{
		{"KR defense at the bottom", MarketKR, RegimeDefense, v4Accounts, "1200", "1200.0000", "1199999"},
		{"US lane A neutral under the 50% limit", MarketUS, RegimeNeutral, []int{0}, "120.00", "120.0000", "119999.99"},
	} {
		for _, i := range c.ids {
			cx := v4Ctx(t, c.m, map[string]string{"X": c.px})
			cx.regime.Regime, cx.regime.IndexGapCount, cx.prevRegime, cx.worsened = c.regime, 3, c.regime, false
			a := NewLedger().Accounts[i]
			if got := accountCap(a.ID, c.m, cx.regime).FloatString(2); got != "0.50" {
				t.Fatalf("%s %s: cap %s, want the ladder bottom 0.50", c.name, a.ID, got)
			}
			a.Cash[c.m] = c.cash
			a.Positions = []Position{v4Pos(a.ID, c.m, "X", "1000", c.avg)}
			log := DayLog{Trades: map[string][]Trade{}}
			v4Signals(t, &a, cx, &log)
			if e := eventsOf([]DayLog{log}, EventGapCapExcessHeld); len(e) != 0 {
				t.Errorf("%s %s: gap_cap_excess_held %+v, want none (the gap lowered nothing)", c.name, a.ID, e)
			}
			if len(v4Sells(a)) != 0 || len(eventsOf([]DayLog{log}, EventRegimeReduce)) != 0 {
				t.Errorf("%s %s: sells %+v — not a correction day", c.name, a.ID, v4Sells(a))
			}
		}
	}
	// 정정 매도 회차와 겹침: k 3 이어도 정정 수량이 k 0 과 같음(이 줄은 정정 판단에 닿지 않음).
	//   - 중립 → 방어(상한 0.7 → 0.5): 방어 0.5 는 바닥이라 구멍이 내린 것이 없음 → 「보유 초과」 기록 0(r1j2 — D10 141 (가), r1j 에서는 1 이었음).
	//   - 공격 → 중립(상한 0.9 → 0.7, 구멍으로 0.5): 실제 하락과 겹친 회차 — 「보유 초과」 한 줄이 따로 남고 detail 은 하향 전 / 후 상한 글자 그대로.
	// 장부: X 1000주 @1100 · Y 1000주 @900 → 노출 2,000,000. 중립 → 방어는 현금 1,000,000(총자산 3,000,000), 공격 → 중립은 현금 500,000(총자산 2,500,000 · 노출 80%).
	for _, c := range []struct {
		name, prev, now, cash, held string
	}{
		{"neutral→defense", RegimeNeutral, RegimeDefense, "1000000", ""},
		{"offense→neutral", RegimeOffense, RegimeNeutral, "500000", "k=3 cap=0.70 gap_cap=0.50 exposure=2000000 equity=2500000"},
	} {
		sells := map[int]string{}
		for _, k := range []int{0, 3} {
			cx := v4Ctx(t, MarketKR, map[string]string{"X": "1100", "Y": "900"})
			cx.regime.Regime, cx.regime.IndexGapCount, cx.prevRegime = c.now, k, c.prev
			a := NewLedger().Accounts[1]
			a.Cash[MarketKR] = c.cash
			a.Positions = []Position{v4Pos(a.ID, MarketKR, "X", "1000", "1000.0000"), v4Pos(a.ID, MarketKR, "Y", "1000", "1000.0000")}
			log := DayLog{Trades: map[string][]Trade{}}
			v4Signals(t, &a, cx, &log)
			sells[k] = jsonOf(t, v4Sells(a))
			if n := len(eventsOf([]DayLog{log}, EventRegimeReduce)); n != 1 {
				t.Errorf("%s k=%d regime_reduce %d, want 1 (a real cap drop)", c.name, k, n)
			}
			e := eventsOf([]DayLog{log}, EventGapCapExcessHeld)
			switch {
			case k == 0 || c.held == "":
				if len(e) != 0 {
					t.Errorf("%s k=%d gap_cap_excess_held %+v, want none", c.name, k, e)
				}
			case len(e) != 1 || e[0].Detail != c.held:
				t.Errorf("%s k=%d gap_cap_excess_held %+v, want one %q", c.name, k, e, c.held)
			}
		}
		if sells[0] != sells[3] || sells[0] == "null" {
			t.Errorf("%s: correction sells k=0 %s vs k=3 %s — must be equal and non-empty", c.name, sells[0], sells[3])
		}
	}
}

// TestR1jStopsIgnoreTheGrade 는 손절 체결이 등급과 무관하게 같음을 고정함(사람 「기존 손절·익절은 k와 무관하게 그대로」).
func TestR1jStopsIgnoreTheGrade(t *testing.T) {
	var want string
	for _, k := range []int{0, 3, 9, 10} {
		b := newFillBench(t)
		r := RegimeResult{Regime: RegimeOffense, IndexGapCount: k}
		if k >= 10 {
			r = RegimeResult{Regime: RegimeDefense, Code: ReasonIndexGapsOverLimit, IndexGapCount: k}
		}
		b.l.Progress[MarketKR] = MarketProgress{Date: b.days[0], Stage: StageDone, Regime: r, LastJudged: RegimeResult{Regime: RegimeOffense}}
		b.stock("S", "1000", "1000", map[string]Bar{"11:00": {Open: "900", High: "900", Low: "800", Close: "820", Volume: "100"}})
		b.l.Accounts[1].Cash[MarketKR] = "1000000"
		b.l.Accounts[1].Positions = []Position{bPosition("S", "100", "1000.0000")}
		_, log := b.run()
		got := strings.Join(kinds(log.Trades[AccountB]), ",")
		if !strings.Contains(got, "stop") {
			t.Fatalf("k=%d trades %q — the fixture does not stop out, the comparison would be vacuous", k, got)
		}
		if k == 0 {
			want = got
		} else if got != want {
			t.Errorf("k=%d trades %q, want %q (same as k=0)", k, got, want)
		}
	}
}

// TestR1jDowngradeOtherBindingKeepsReason 는 k 3 ~ 9 로 매수 상한이 한 칸 내려간 날이라도 매수를 실제로 묶은 제약이 국면 상한이 아니면
// 사유가 원래 binding 글자 그대로이고 detail 에 구멍 표기(cap=…→… k=…)가 붙지 않음을 고정함(design D10 137 (차) — 이 사유가 5.2 계측의
// 「하향된 매수 건수」 를 원장에서 세는 근거라, 다른 제약의 매수를 구멍 하향으로 세면 안 됨). 대조로 국면 상한이 묶는 경우는 gap_regime_cap · cap=0.70→0.50 k=3.
// 세 기록 자리 모두 잼: 줄어든 매수(buy_reduced) · 수량 0(held qty_zero:…) · 물타기 보류(held averaging_…). 묶는 제약은 업종 40%(stock_cap — buyRoom 의 글자).
// r1j2 — Manager 독립 변이 Q08(「gapNote != "" && binding == "regime_cap"」 → 「gapNote != ""」)이 생존한 자리.
func TestR1jDowngradeOtherBindingKeepsReason(t *testing.T) {
	// 진입: 계좌 A, X(업종 xs, qty 주 @1000) · 현금 cash 위에 P(업종 C26) 진입 예산 800,000 @1270. 국면 중립 · k=3(상한 0.70 → 0.50).
	entry := func(xs, qty, cash string) DayLog {
		b := newFillBench(t)
		b.l.Progress[MarketKR] = MarketProgress{Date: b.days[0], Stage: StageDone, Regime: RegimeResult{Regime: RegimeNeutral, IndexGapCount: 3}, LastJudged: RegimeResult{Regime: RegimeNeutral}}
		b.stock("P", "1270", "1270", nil)
		b.stock("X", "1000", "1000", nil)
		a := &b.l.Accounts[0]
		a.Cash[MarketKR] = cash
		a.Positions = []Position{withStopPct(Position{Market: MarketKR, Symbol: "X", Sector: xs, Qty: qty, AvgPrice: "1000.0000", Invested: qty + "000", LastBuyPrice: "1000", LastBuyQty: qty, Tranche: 1}, 12)}
		a.Orders = []Order{{Market: MarketKR, Symbol: "P", Sector: "C26", Side: SideBuy, Kind: OrderEntry, Budget: "800000", New: true, Tranche: 1, ATR: "50", High52: "1400", SignalDate: b.days[0]}}
		_, log := b.run()
		return log
	}
	gapMark := func(d string) bool { return strings.Contains(d, "cap=") || strings.Contains(d, "k=") }
	// 줄어든 매수 — 업종 묶음: X 900주가 같은 업종(C26) · 현금 1,600,000 → 총자산 2,500,000. 업종 여유 100,000 < 국면(0.50) 여유 350,000 < 현금 여유.
	if e := eventsOf([]DayLog{entry("C26", "900", "1600000")}, EventBuyReduced); len(e) != 1 || e[0].Reason != "stock_cap" || gapMark(e[0].Detail) {
		t.Errorf("stock_cap binds: buy_reduced %+v, want one stock_cap without a gap mark", e)
	}
	// 대조 — 국면 묶음: X 1000주가 다른 업종(C27) · 현금 1,500,000 → 국면(0.50) 여유 250,000 이 가장 작음.
	if e := eventsOf([]DayLog{entry("C27", "1000", "1500000")}, EventBuyReduced); len(e) != 1 || e[0].Reason != "gap_regime_cap" || !strings.HasSuffix(e[0].Detail, " cap=0.70→0.50 k=3") {
		t.Errorf("regime cap binds: buy_reduced %+v, want one gap_regime_cap ending cap=0.70→0.50 k=3", e)
	}
	// 수량 0 — 업종 묶음: X 1000주가 같은 업종 → 업종 여유 0(국면 여유 250,000).
	if e := eventsOf([]DayLog{entry("C26", "1000", "1500000")}, EventHeld); len(e) != 1 || e[0].Reason != "qty_zero:stock_cap" || e[0].Detail != "" {
		t.Errorf("stock_cap zero: held %+v, want one qty_zero:stock_cap with an empty detail", e)
	}
	// 물타기 보류 — 업종 묶음: 계좌 B 에 S 400주 · T 350주(둘 다 C26) → 업종 여유 50,000 < 물타기 99,000(국면 0.50 여유 250,000 · 현금 여유 850,000).
	b := newFillBench(t)
	b.l.Progress[MarketKR] = MarketProgress{Date: b.days[0], Stage: StageDone, Regime: RegimeResult{Regime: RegimeNeutral, IndexGapCount: 3}, LastJudged: RegimeResult{Regime: RegimeNeutral}}
	b.stock("S", "1000", "1000", map[string]Bar{"10:00": {Open: "1000", High: "1000", Low: "985", Close: "990", Volume: "100"}})
	b.stock("T", "1000", "1000", nil)
	acc := &b.l.Accounts[1]
	acc.Cash[MarketKR] = "1250000"
	tp := bPosition("T", "350", "1000.0000")
	tp.Sector = "C26"
	acc.Positions = []Position{bPosition("S", "400", "1000.0000"), tp}
	acc.Orders = []Order{{Market: MarketKR, Symbol: "S", Sector: "C26", Side: SideBuy, Kind: OrderLimit, Qty: "100", Limit: "990", AveragingTranche: 1, SignalDate: b.days[0]}}
	_, log := b.run()
	if e := eventsOf([]DayLog{log}, EventHeld); len(e) != 1 || e[0].Reason != "averaging_stock_cap" || e[0].Detail != "" {
		t.Errorf("averaging stock_cap: held %+v, want one averaging_stock_cap with an empty detail", e)
	}
	// 대조 — 물타기 국면 묶음(TestR1jDowngradeOnlyTheBuyCap 와 같은 장부): averaging_gap_regime_cap · cap=0.70→0.50 k=3.
	_, ctl := r1jAvgBench(t, RegimeResult{Regime: RegimeNeutral, IndexGapCount: 3}, "600")
	if e := eventsOf([]DayLog{ctl}, EventHeld); len(e) != 1 || e[0].Reason != "averaging_gap_regime_cap" || e[0].Detail != "cap=0.70→0.50 k=3" {
		t.Errorf("averaging regime cap: held %+v, want averaging_gap_regime_cap cap=0.70→0.50 k=3", e)
	}
}
