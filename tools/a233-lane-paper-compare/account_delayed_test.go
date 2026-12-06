package main

import (
	"encoding/json"
	"fmt"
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
	b.l.Accounts[0].Orders = []Order{{Market: MarketKR, Symbol: "P", Sector: "C26", Side: SideBuy, Kind: OrderEntry, Budget: "800000", New: true, Tranche: 1, High52: "1400", SignalDate: b.days[0]}}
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
	b.l.Accounts[0].Orders = []Order{{Market: MarketKR, Symbol: "P", Sector: "C26", Side: SideBuy, Kind: OrderEntry, Budget: "800000", New: true, Tranche: 1, High52: "1400", SignalDate: b.days[0]}}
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
	b.l.Accounts[0].Positions = []Position{{Market: MarketKR, Symbol: "X", Sector: "C27", Qty: "10", AvgPrice: "1000.0000", Invested: "10000", LastBuyPrice: "1000", LastBuyQty: "10", Target: "1200", Tranche: 1}}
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
		"kr_avg": krWorld(t, dspec{"1050", "1060", "990", "1000", "1000"}),
		"us":     usWorld(t),
	} {
		l, logs := w.run(t, 299, 301, false)
		out[name] = map[string]any{"ledger": l, "logs": logs}
	}
	return jsonOf(t, out)
}

// TestCleanInputByteIdenticalToBefore 는 (g) 결함 봉이 하나도 없는 입력에서 원장 · 기록이 변경 전 코드와 바이트 동일함을 고정함.
// 골든은 변경 전 코드(898d93159)에서 A233_WRITE_CLEAN_GOLDEN=1 로 한 번 썼음 — 이후 다시 쓰지 않음.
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
