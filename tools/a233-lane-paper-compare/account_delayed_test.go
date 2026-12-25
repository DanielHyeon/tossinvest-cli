package main

import (
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"strings"
	"testing"
)

// account_delayed_test.go 는 분봉이 깨진 날의 규칙(사용자 넷째 답 5번, 2026-12-07)을 고정함:
// 값 결함 봉은 그 봉만 버리고(체결 0 · 직전 값 채움 0) 종목·날마다 minute_invalid 한 줄, 보유 손절은 다음 유효 봉에서 즉시 재고
// 체결가 min(손절가, 그 봉 시가), 그 봉에서 체결된 손절만 delayed_stop. 매수는 기준 봉·지정가 구간에 결함이 있으면 그날 미체결.
// 입력은 전부 코드로 만듦(외부 호출 없음).

// badBar 는 값이 깨진 분봉임(시가 파싱 실패).
func badBar() Bar { return Bar{Open: "abc", High: "1000", Low: "1000", Close: "1000", Volume: "100"} }

func bTrades(ts []Trade) []string {
	var out []string
	for _, t := range ts {
		out = append(out, fmt.Sprintf("%s %s %s %s@%s %s", t.Label, t.Symbol, t.Kind, t.Qty, t.Price, t.Reason))
	}
	return out
}

// TestDelayedStopOnNextValidBar 는 (a) 보유 종목의 손절 봉이 결함이면 다음 유효 봉에서 손절하고 체결가 min(손절가, 그 봉 시가),
// 표시 delayed_stop 임을 고정함. B 평단 1000 → 손절가 850.
func TestDelayedStopOnNextValidBar(t *testing.T) {
	for _, cs := range []struct {
		name string
		next Bar
		want string
	}{
		{"open above stop fills at stop", Bar{Open: "900", High: "900", Low: "840", Close: "845", Volume: "100"}, "10:01 S stop 100@850 delayed_stop"},
		{"open below stop fills at open", Bar{Open: "800", High: "800", Low: "790", Close: "795", Volume: "100"}, "10:01 S stop 100@800 delayed_stop"},
	} {
		b := newFillBench(t)
		b.stock("S", "1000", "1000", map[string]Bar{"10:00": badBar(), "10:01": cs.next})
		b.l.Accounts[1].Positions = []Position{bPosition("S", "100", "1000.0000")}
		_, log, err := b.runErr()
		if err != nil {
			t.Fatalf("%s: %v", cs.name, err)
		}
		if got := strings.Join(bTrades(log.Trades[AccountB]), ","); got != cs.want {
			t.Errorf("%s: B trades %q, want %q", cs.name, got, cs.want)
		}
		if e := eventsOf([]DayLog{log}, EventMinuteInvalid); len(e) != 1 || e[0].Account != AccountB || e[0].Symbol != "S" || e[0].Detail != "dropped=1 first=10:00" {
			t.Errorf("%s: minute_invalid events %+v, want one for B's S dropped=1 first=10:00", cs.name, e)
		}
	}
}

// TestDelayedStopMarkClearsOnValidBar 는 (b) 다음 유효 봉에서 안 닿으면 표시가 풀리고 그 뒤 손절은 보통 손절임을 고정함.
func TestDelayedStopMarkClearsOnValidBar(t *testing.T) {
	b := newFillBench(t)
	b.stock("S", "1000", "1000", map[string]Bar{"10:00": badBar(), "11:00": {Open: "900", High: "900", Low: "840", Close: "845", Volume: "100"}})
	b.l.Accounts[1].Positions = []Position{bPosition("S", "100", "1000.0000")}
	_, log, err := b.runErr()
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(bTrades(log.Trades[AccountB]), ","); got != "11:00 S stop 100@850 " {
		t.Errorf("B trades %q, want a plain 11:00 stop", got)
	}
	// 같은 장면에서 손절이 안 나면 표시가 원장에 남지 않음(유효 봉 10:01 에서 이미 잼).
	b2 := newFillBench(t)
	b2.stock("S", "1000", "1000", map[string]Bar{"10:00": badBar()})
	b2.l.Accounts[1].Positions = []Position{bPosition("S", "100", "1000.0000")}
	l, _, err := b2.runErr()
	if err != nil {
		t.Fatal(err)
	}
	if p := l.Accounts[1].Positions[0]; p.StopUnjudged {
		t.Errorf("mark left after a valid bar was judged: %+v", p)
	}
}

// TestDelayedStopCarriesAcrossDays 는 (c) 하루 통째 exit_unavailable 이면 표시가 원장(JSON)으로 날을 넘고, 다음 거래일 첫 봉에서 닿으면
// 지연 손절임을 고정함.
func TestDelayedStopCarriesAcrossDays(t *testing.T) {
	days := tradingDays(t, "2026-02-02", 3)
	l := NewLedger()
	l.Progress[MarketKR] = MarketProgress{Date: days[0], Stage: StageDone, Regime: RegimeResult{Regime: RegimeOffense}, LastJudged: RegimeResult{Regime: RegimeOffense}}
	l.Accounts[1].Positions = []Position{bPosition("S", "100", "1000.0000")}
	daily := map[string][]DailyBar{"S": dailyFor(t, MarketKR, days[:2], []dspec{flatSpec("1000", "1000"), flatSpec("1000", "1000")})}
	in1 := DayInput{Market: MarketKR, Date: days[1], TradingDays: days, Daily: daily}
	l1, log1, err := FillPhase(l, in1, fillsFor(MarketKR, days[1], minuteDay(t, MarketKR, days[1], "2500", nil), map[string][]Bar{}))
	if err != nil {
		t.Fatal(err)
	}
	if e := eventsOf([]DayLog{log1}, EventExitUnavailable); len(e) != 1 || e[0].Symbol != "S" {
		t.Fatalf("day 1 events %+v, want S exit_unavailable", log1.Events)
	}
	if raw, _ := json.Marshal(l1.Accounts[1].Positions[0]); !strings.Contains(string(raw), `"stop_unjudged":true`) {
		t.Errorf("mark not in the ledger JSON: %s", raw)
	}
	pg := l1.Progress[MarketKR]
	pg.Stage = StageDone
	l1.Progress[MarketKR] = pg
	in2 := DayInput{Market: MarketKR, Date: days[2], TradingDays: days, Daily: daily}
	stocks := map[string][]Bar{"S": minuteDay(t, MarketKR, days[2], "1000", map[string]Bar{"09:01": {Open: "1000", High: "1000", Low: "840", Close: "845", Volume: "100"}})}
	_, log2, err := FillPhase(l1, in2, fillsFor(MarketKR, days[2], minuteDay(t, MarketKR, days[2], "2500", nil), stocks))
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(bTrades(log2.Trades[AccountB]), ","); got != "09:01 S stop 100@850 delayed_stop" {
		t.Errorf("day 2 B trades %q, want the delayed stop at 09:01", got)
	}
}

// TestDroppedBarPriceNeverFills 는 버린 봉의 원문 가격이 판정에 안 쓰임을 고정함(design D10-39 「못 잰 구간에 손절가를 지나 되돌아온 경우는
// 안 닿음으로 남는다」): 버린 10:00 봉의 원문 저가 500 은 손절가 850 아래지만 뒤 유효 봉이 안 닿으면 체결 0 · 표시는 풀림.
func TestDroppedBarPriceNeverFills(t *testing.T) {
	b := newFillBench(t)
	b.stock("S", "1000", "1000", map[string]Bar{"10:00": {Open: "abc", High: "1000", Low: "500", Close: "990", Volume: "100"}})
	b.l.Accounts[1].Positions = []Position{bPosition("S", "100", "1000.0000")}
	l, log, err := b.runErr()
	if err != nil {
		t.Fatal(err)
	}
	if got := bTrades(log.Trades[AccountB]); len(got) != 0 {
		t.Errorf("B trades %v, want none — the dropped bar's low must not judge the stop", got)
	}
	if p := l.Accounts[1].Positions[0]; p.Qty != "100" || p.StopUnjudged {
		t.Errorf("position %+v, want qty 100 and the mark cleared by the next valid bar", p)
	}
}

// TestBadBarDoesNotStopOtherStops 는 (d) 결함 봉이 있어도 체결 단계가 오류 없이 끝나고 다른 보유 종목의 손절은 정상 시각에 체결됨을 고정함.
func TestBadBarDoesNotStopOtherStops(t *testing.T) {
	b := newFillBench(t)
	b.stock("X", "1000", "1000", map[string]Bar{"10:00": badBar()})
	b.stock("Y", "1000", "1000", map[string]Bar{"10:00": {Open: "900", High: "900", Low: "840", Close: "845", Volume: "100"}})
	b.l.Accounts[1].Positions = []Position{bPosition("X", "100", "1000.0000"), bPosition("Y", "100", "1000.0000")}
	_, log, err := b.runErr()
	if err != nil {
		t.Fatalf("a bad bar stopped the fill phase: %v", err)
	}
	if got := strings.Join(bTrades(log.Trades[AccountB]), ","); got != "10:00 Y stop 100@850 " {
		t.Errorf("B trades %q, want Y's plain 10:00 stop", got)
	}
}

// TestBadBarBlocksBuys 는 (e) 매수 기준 봉(09:35)이 결함이면 진입 미체결 · 이월 없음, 지정가 판정 구간에 결함이 있으면 물타기 미체결임을 고정함
// (결함 봉을 건너뛰고 뒤의 유효 봉에서 체결하지 않음 — 지정가는 결함 봉에서 닿았을 수 있음).
func TestBadBarBlocksBuys(t *testing.T) {
	b := newFillBench(t)
	b.stock("P", "1270", "1270", map[string]Bar{"09:35": badBar()})
	b.l.Accounts[0].Orders = []Order{{Market: MarketKR, Symbol: "P", Sector: "C26", Side: SideBuy, Kind: OrderEntry, Budget: "800000", New: true, Tranche: 1, ATR: "50", High52: "1400", SignalDate: b.days[0]}}
	l, log, err := b.runErr()
	if err != nil {
		t.Fatal(err)
	}
	if len(log.Trades[AccountA]) != 0 || len(l.Accounts[0].Orders) != 0 {
		t.Errorf("entry on a bad 09:35 bar: trades %v orders %+v", bTrades(log.Trades[AccountA]), l.Accounts[0].Orders)
	}
	if e := eventsOf([]DayLog{log}, EventHeld); len(e) != 1 || e[0].Symbol != "P" || e[0].Reason != ReasonMinuteInvalid {
		t.Errorf("held events %+v, want P minute_invalid", e)
	}

	b2 := newFillBench(t)
	b2.stock("S", "1000", "1000", map[string]Bar{"10:00": badBar(), "10:30": {Open: "990", High: "990", Low: "985", Close: "988", Volume: "100"}})
	b2.l.Accounts[1].Positions = []Position{bPosition("S", "100", "1000.0000")}
	b2.l.Accounts[1].Orders = []Order{{Market: MarketKR, Symbol: "S", Sector: "C26", Side: SideBuy, Kind: OrderLimit, Qty: "10", Limit: "990", AveragingTranche: 1, SignalDate: b2.days[0]}}
	l2, log2, err := b2.runErr()
	if err != nil {
		t.Fatal(err)
	}
	if len(log2.Trades[AccountB]) != 0 || l2.Accounts[1].Positions[0].Qty != "100" || len(l2.Accounts[1].Orders) != 0 {
		t.Errorf("averaging filled across a bad bar: trades %v", bTrades(log2.Trades[AccountB]))
	}
	if e := eventsOf([]DayLog{log2}, EventHeld); len(e) != 1 || e[0].Reason != ReasonMinuteInvalid {
		t.Errorf("held events %+v, want S minute_invalid", e)
	}

	// 지정가 기준 봉(09:35) 자체가 결함이고 뒤 유효 봉 저가가 지정가에 닿아도 미체결(뒤 봉으로 넘어가 체결하지 않음).
	b3 := newFillBench(t)
	b3.stock("S", "1000", "1000", map[string]Bar{"09:35": badBar(), "10:30": {Open: "990", High: "990", Low: "985", Close: "988", Volume: "100"}})
	b3.l.Accounts[1].Positions = []Position{bPosition("S", "100", "1000.0000")}
	b3.l.Accounts[1].Orders = []Order{{Market: MarketKR, Symbol: "S", Sector: "C26", Side: SideBuy, Kind: OrderLimit, Qty: "10", Limit: "990", AveragingTranche: 1, SignalDate: b3.days[0]}}
	l3, log3, err := b3.runErr()
	if err != nil {
		t.Fatal(err)
	}
	if len(log3.Trades[AccountB]) != 0 || l3.Accounts[1].Positions[0].Qty != "100" || len(l3.Accounts[1].Orders) != 0 {
		t.Errorf("averaging filled after a bad 09:35 reference bar: trades %v", bTrades(log3.Trades[AccountB]))
	}
	if e := eventsOf([]DayLog{log3}, EventHeld); len(e) != 1 || e[0].Reason != ReasonMinuteInvalid {
		t.Errorf("held events %+v, want S minute_invalid", e)
	}
}

// TestBadIndexBarGapNotApplied 는 (f) 지수 분봉 결함이 갭 「판정 불가 — 갭 조건 미적용」(D10-6 (b) 처분)으로 기록되고 진입은 그대로 됨을 고정함.
func TestBadIndexBarGapNotApplied(t *testing.T) {
	b := newFillBench(t)
	b.indexOv = map[string]Bar{"09:10": badBar()}
	b.stock("P", "1270", "1270", nil)
	b.l.Accounts[0].Orders = []Order{{Market: MarketKR, Symbol: "P", Sector: "C26", Side: SideBuy, Kind: OrderEntry, Budget: "800000", New: true, Tranche: 1, ATR: "50", High52: "1400", SignalDate: b.days[0]}}
	_, log, err := b.runErr()
	if err != nil {
		t.Fatalf("a bad index bar stopped the fill phase: %v", err)
	}
	if e := eventsOf([]DayLog{log}, EventGapNotApplied); len(e) != 1 || e[0].Reason != "index:"+ReasonMinuteInvalid || e[0].Detail != DetailGapNotApplied {
		t.Errorf("gap events %+v, want index:minute_invalid", e)
	}
	if got := bTrades(log.Trades[AccountA]); len(got) != 1 || !strings.HasPrefix(got[0], "09:35 P entry 629@1270") {
		t.Errorf("A trades %v, want the full 09:35 entry", got)
	}
}

// TestTakeProfitAfterBadBarIsNotMarked 는 (h) 결함 봉 뒤 첫 유효 봉의 익절에는 지연 표시를 달지 않음을 고정함(사용자 결정은 손절뿐).
func TestTakeProfitAfterBadBarIsNotMarked(t *testing.T) {
	b := newFillBench(t)
	b.stock("X", "1000", "1000", map[string]Bar{"10:00": badBar(), "10:01": {Open: "1100", High: "1210", Low: "1100", Close: "1200", Volume: "100"}})
	b.l.Accounts[0].Positions = []Position{withStopPct(Position{Market: MarketKR, Symbol: "X", Sector: "C27", Qty: "10", AvgPrice: "1000.0000", Invested: "10000", LastBuyPrice: "1000", LastBuyQty: "10", Target: "1200", Tranche: 1}, 12)}
	_, log, err := b.runErr()
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(bTrades(log.Trades[AccountA]), ","); got != "10:01 X take_profit 5@1200 target_half" {
		t.Errorf("A trades %q, want an unmarked 10:01 target half", got)
	}
}

// cleanGoldenPath 는 결함 0 입력의 원장 · 기록을 이 변경(분봉 결함 처리) 직전 코드로 떠 둔 골든임.
const cleanGoldenPath = "testdata/a233-lot1a-clean-ledger-golden.json"

func cleanWorldsJSON(t *testing.T) string {
	t.Helper()
	out := map[string]any{}
	for name, w := range map[string]world{
		"kr":     krWorld(t, dspec{"1050", "1060", "990", "1050", "1000"}),
		"kr_avg": krWorld(t, krAvgDay300),
		"us":     usWorld(t),
	} {
		l, logs := w.run(t, 299, 301, false)
		out[name] = map[string]any{"ledger": l, "logs": logs}
	}
	return jsonOf(t, out)
}

// TestCleanInputByteIdenticalToBefore 는 (g) 결함 봉이 하나도 없는 입력에서 원장 · 기록이 변경 전 코드와 바이트 동일함을 고정함.
// 골든은 변경 전 코드(898d93159)에서 A233_WRITE_CLEAN_GOLDEN=1 로 한 번 썼음 — 이후 다시 쓰지 않음.
// 예외 한 번(W2a, 사람 결정 2026-12-07 laneACheck 순서 — 가격 검사를 공시 입력 검사 앞으로): 가격 탈락 후보 신호의 item7 · total 기록 12 필드만 빠져 다시 씀.
// 원장 · 체결 · 사건은 바이트 무변(analysis/measurements/w2a-laneacheck-order-ab.txt).
// 예외 두 번째(V1, 사람 결정 D10 77 · 78 물타기 ATR 전환): kr_avg 입력을 새 발동 조건에 닿는 krAvgDay300 으로 바꾸고 다시 씀 — 바뀐 것은 kr_avg 계좌 B 의
// 물타기 체결(300주 @990 → 9주 @891)과 그 뒤 평단 · 1단계 익절(10:31 1040 × 85 → 11:00 1056 × 43) · 현금 · 보유뿐, kr · us · kr_avg 의 A · B-noavg 는 바이트 무변
// (analysis/measurements/v1-averaging-atr-ab.txt).
// 예외 세 번째(V2, 사람 결정 D10 78 · 79 · 81 손절 · 목표 · 분할 매도를 진입 ATR 로): 원장 포지션에 entry_price · entry_atr · stop_price 가 붙고
// 청산 체결에 level(규칙 값)이 붙음. 1단계 값이 평단 + 진입 ATR 70 으로 올라(1060 → 1099, 물타기 뒤 1056 → 1095 · 사유 step_1:avg_lowered)
// krWorld 의 둘째 날 S 11:00 고가를 1061 → 1100 으로 옮겨 단계 체결을 유지하고 다시 씀 — 그 결과 B · B-noavg 단계 체결가 · 금액 · 수수료 · 현금만 바뀜.
// A 의 목표가(1272 · 1272.37) · 진입 · 익절 체결과 us 의 체결은 값 무변(analysis/measurements/v2-stops-atr-ab.txt).
// 예외 네 번째(V5 보강, 사람 회신 2026-12-10 1절 조건 2 「물타기 체결 때 그 시점의 단계 인덱스를 함께 기록」): kr_avg 계좌 B 의 물타기 체결 하나에
// "sell_steps_at_averaging":0 한 칸만 붙어 다시 씀 — 그 밖의 칸 · 체결 · 사건 · 원장은 바이트 무변(analysis/measurements/v5-expectation-changes.txt).
func TestCleanInputByteIdenticalToBefore(t *testing.T) {
	got := cleanWorldsJSON(t)
	if os.Getenv("A233_WRITE_CLEAN_GOLDEN") == "1" {
		if err := os.WriteFile(cleanGoldenPath, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(cleanGoldenPath)
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Errorf("clean-input ledger/logs differ from the pre-change golden")
	}
	if !strings.Contains(got, `"kind":"stop"`) && !strings.Contains(got, `"kind":"take_profit"`) {
		t.Errorf("golden has no exits — the comparison would be vacuous")
	}
}

// TestNewEntryExitUnavailableDelayedStopNextDay 는 그날 산 종목의 진입 뒤 분봉이 판정 불가(exit_unavailable)면 원장에 stop_unjudged 가
// 남고, 다음 거래일 첫 유효 봉에서 손절가에 닿으면 delayed_stop 임을 고정함(Manager 사본 변이 g5).
// MinuteFills 에서는 진입과 청산이 같은 분봉을 써서 이 조합이 안 생기므로 첫날은 stubFills 로 fillDay 를 직접 부름.
func TestNewEntryExitUnavailableDelayedStopNextDay(t *testing.T) {
	days := tradingDays(t, "2026-02-24", 3)
	l := NewLedger()
	a := &l.Accounts[0]
	a.Orders = []Order{{Market: MarketKR, Symbol: "S", Sector: "C26", Side: SideBuy, Kind: OrderEntry, Budget: "800000", New: true, Tranche: 1, ATR: "50", High52: "1272", SignalDate: days[0]}}
	log1 := DayLog{Trades: map[string][]Trade{}}
	c := &dayCtx{in: DayInput{Market: MarketKR, Date: days[1]}}
	fills := stubFills{entry: Outcome{Status: StatusFilled, Label: "09:35", Price: "1270"}, open: Outcome{Status: StatusOK, Price: "1270"}, why: ReasonMinuteUnavailable}
	if err := a.fillDay(c, fills, map[string]*big.Rat{}, RegimeResult{Regime: RegimeOffense}, GapResult{Status: StatusOK, Open: "2500", Current: "2500"}, &log1); err != nil {
		t.Fatal(err)
	}
	if len(a.Positions) != 1 || !a.Positions[0].StopUnjudged {
		t.Fatalf("day 1 positions %+v, want S marked stop_unjudged", a.Positions)
	}
	l.Progress[MarketKR] = MarketProgress{Date: days[1], Stage: StageDone, Regime: RegimeResult{Regime: RegimeOffense}, LastJudged: RegimeResult{Regime: RegimeOffense}}
	daily := map[string][]DailyBar{"S": dailyFor(t, MarketKR, days[:2], []dspec{flatSpec("1270", "1000"), flatSpec("1270", "1000")})}
	in2 := DayInput{Market: MarketKR, Date: days[2], TradingDays: days, Daily: daily}
	stocks := map[string][]Bar{"S": minuteDay(t, MarketKR, days[2], "1270", map[string]Bar{"09:01": {Open: "1000", High: "1000", Low: "990", Close: "995", Volume: "100"}})}
	_, log2, err := FillPhase(l, in2, fillsFor(MarketKR, days[2], minuteDay(t, MarketKR, days[2], "2500", nil), stocks))
	if err != nil {
		t.Fatal(err)
	}
	if ts := log2.Trades[AccountA]; len(ts) != 1 || ts[0].Label != "09:01" || ts[0].Kind != TradeStop || ts[0].Price != "1000" || ts[0].Reason != TradeReasonDelayedStop {
		t.Errorf("day 2 A trades %v, want a 09:01 delayed stop at the open 1000", bTrades(ts))
	}
}

// TestBadStockOpenBarGapNotApplied 는 종목 첫 체결 봉 자리(09:01)가 결함이면 종목 갭이 「판정 불가 — 갭 조건 미적용」(stock:minute_invalid)이고
// 뒤 봉(09:02 시가 1400)으로 갭을 계산하지 않음을 고정함 — 1400 이면 진입 1270 이 -9% 라 절반으로 줄었을 것(Manager 사본 변이 g10).
func TestBadStockOpenBarGapNotApplied(t *testing.T) {
	b := newFillBench(t)
	b.stock("P", "1270", "1270", map[string]Bar{"09:01": badBar(), "09:02": {Open: "1400", High: "1400", Low: "1270", Close: "1270", Volume: "100"}})
	b.l.Accounts[0].Orders = []Order{{Market: MarketKR, Symbol: "P", Sector: "C26", Side: SideBuy, Kind: OrderEntry, Budget: "800000", New: true, Tranche: 1, ATR: "50", High52: "1400", SignalDate: b.days[0]}}
	_, log, err := b.runErr()
	if err != nil {
		t.Fatal(err)
	}
	if e := eventsOf([]DayLog{log}, EventGapNotApplied); len(e) != 1 || e[0].Reason != "stock:"+ReasonMinuteInvalid || e[0].Detail != DetailGapNotApplied {
		t.Errorf("gap events %+v, want stock:minute_invalid", e)
	}
	if got := bTrades(log.Trades[AccountA]); len(got) != 1 || !strings.HasPrefix(got[0], "09:35 P entry 629@1270") {
		t.Errorf("A trades %v, want the full 09:35 entry (gap not applied)", got)
	}
}

// TestUSProxyGapBadBar 는 US 갭 프록시 판정 구간(10:00 ET 이하)에 결함 봉이 하나라도 있으면 판정 불가(minute_invalid)임을 고정함 —
// 유효 봉만으로 재면 09:31 100 → 10:00 95(-5%)라 갭이 걸리는 값(Manager 사본 변이 g12).
func TestUSProxyGapBadBar(t *testing.T) {
	day := "2026-12-04"
	bars := dayBars(t, MarketUS, day, []string{"09:31", "09:40", "10:00"}, "100", "100", map[string]Bar{
		"09:40": badBar(),
		"10:00": {Open: "95", High: "95", Low: "95", Close: "95", Volume: "100"},
	})
	got, err := USProxyGap(StandardSession(MarketUS, day), bars)
	if err != nil {
		t.Fatal(err)
	}
	if want := (GapResult{Status: StatusUnavailable, Reason: ReasonMinuteInvalid}); jsonOf(t, got) != jsonOf(t, want) {
		t.Errorf("USProxyGap = %s, want %s", jsonOf(t, got), jsonOf(t, want))
	}
}

// TestCheckRecordsDelayedStopOnlyOnStopSells 는 delayed_stop 사유가 손절 매도에만 허용됨을 고정함(Manager 사본 변이 g14).
func TestCheckRecordsDelayedStopOnlyOnStopSells(t *testing.T) {
	rec := func(id string, tr Trade) DayLog {
		tr.Market, tr.Symbol, tr.Reason = MarketKR, "X", TradeReasonDelayedStop
		return DayLog{Trades: map[string][]Trade{id: {tr}}}
	}
	if err := CheckRecords(NewLedger(), rec(AccountB, Trade{Side: SideSell, Kind: TradeStop})); err != nil {
		t.Errorf("delayed stop sell rejected: %v", err)
	}
	for name, log := range map[string]DayLog{
		"take profit": rec(AccountB, Trade{Side: SideSell, Kind: TradeTakeProfit}),
		"open sell":   rec(AccountB, Trade{Side: SideSell, Kind: TradeOpenSell}),
		"entry buy":   rec(AccountA, Trade{Side: SideBuy, Kind: TradeEntry}),
	} {
		if err := CheckRecords(NewLedger(), log); err == nil || !strings.Contains(err.Error(), "delayed_stop on a non-stop trade") {
			t.Errorf("%s: err %v, want the delayed_stop guard", name, err)
		}
	}
}

// TestRegularBadBarHasNoPrices 는 결함 봉의 네 가격이 전부 비어 있음을 고정함: 저가만 깨져도 먼저 읽힌 시가 · 고가를 남기지 않음 —
// 누가 결함 봉의 남은 값을 읽으면 nil 로 드러나게(오늘 읽는 곳 0, 우연이 지키는 안전을 못 박음 — Manager 사본 변이 g17).
func TestRegularBadBarHasNoPrices(t *testing.T) {
	day := "2026-12-04"
	bars := dayBars(t, MarketKR, day, []string{"09:01"}, "1000", "100", map[string]Bar{"09:01": {Open: "1000", High: "1000", Low: "x", Close: "1000", Volume: "100"}})
	_, rb, err := regular(StandardSession(MarketKR, day), bars)
	if err != nil {
		t.Fatal(err)
	}
	if len(rb) != 1 || rb[0].bad == nil || rb[0].open != nil || rb[0].high != nil || rb[0].low != nil || rb[0].close != nil || rb[0].traded {
		t.Errorf("bad bar %+v, want bad set and no prices", rb)
	}
}
