package main

// r1d3_survivor_test.go 는 로트 D 변이 검증에서 살아남은 다섯(X2 · X5 · B7 · B11 · B1)을 시험으로 닫음(사람 회신 2026-12-15 「8번 가 — 생존은
// 시험 전용 커밋으로」). 생산 코드는 바꾸지 않음 — 각 자리의 값 · 관계를 직접 단언함. 입력은 전부 지어낸 값, 기대값은 손 셈.

import (
	"encoding/json"
	"math/big"
	"strings"
	"testing"
)

// r1d3CrossBars 는 22봉 일봉임: 종가는 전부 100 이고 lowAt 자리만 80, 마지막 날(D) 종가 101 · 저가 100 · 거래량 200(그 밖 거래량 100).
// D 의 20일선 = (100 × 19 + 101) ÷ 20 = 100.05 → 종가 101 > 100.05 · 저가 100 ≤ 100.05 → 눌림 맞음. 직전 20봉 평균 거래량 100 × 1.5 = 150 ≤ 200 → 거래량 맞음.
// 돌파 여부는 lowAt 이 어느 이평 창에 드느냐로만 갈림(아래 두 장면).
func r1d3CrossBars(t *testing.T, lowAt int) []dayBar {
	t.Helper()
	cl := make([]int64, 22)
	for i := range cl {
		cl[i] = 100
	}
	cl[lowAt], cl[21] = 80, 101
	s := r1mBars(tradingDays(t, "2027-03-01", 22), cl)
	for i := range s {
		s[i].vol = big.NewRat(100, 1)
	}
	s[21].low, s[21].vol = big.NewRat(100, 1), big.NewRat(200, 1)
	return s
}

// TestR1d3EntryCrossDayBoundary 는 눌림 갈래 안 돌파 판정이 정확히 20일선으로 잼을 고정함(변이 X2 일수 −1 · X1 일수 +1 · X5 돌파 조건 삭제).
//
//	장면 「19일선으로만 돌파」(lowAt 1): 전일 20일선 = (80 + 100 × 19) ÷ 20 = 99 < 전일 종가 100 → 20일선 돌파 아님.
//	  전일 19일선 = 100 ≥ 100 · 당일 19일선 = (100 × 18 + 101) ÷ 19 ≈ 100.05 < 101 → 19일선으로는 돌파. → 눌림만(회복 아님, 표지 거짓).
//	장면 「20일선으로만 돌파」(lowAt 0): 전일 20일선 = 100 ≥ 100 · 당일 20일선 100.05 < 101 → 20일선 돌파.
//	  전일 21일선 = (80 + 100 × 20) ÷ 21 ≈ 99.05 < 100 → 21일선으로는 돌파 아님. → 회복 · 표지 참(겹친 날).
func TestR1d3EntryCrossDayBoundary(t *testing.T) {
	if laneAEntryMADays != 20 {
		t.Fatalf("laneAEntryMADays = %d — 이 시험의 손 셈은 20일선 기준", laneAEntryMADays)
	}
	only19 := r1d3CrossBars(t, 1)
	for _, c := range []struct {
		n    int
		want bool
	}{{19, true}, {20, false}} {
		if up, err := cross(only19, c.n, true); err != nil || up != c.want {
			t.Errorf("only-19 shape: cross(%d) = %v · %v, want %v", c.n, up, err, c.want)
		}
	}
	if surge, err := volumeSurge(only19); err != nil || !surge {
		t.Fatalf("only-19 shape: volumeSurge = %v · %v, want true (the case must have pullback + surge)", surge, err)
	}
	if k, both, err := laneAEntrySetup(only19); err != nil || k != EntryPullback || both {
		t.Errorf("only-19 shape: laneAEntrySetup = %q · %v · %v, want pullback only — 19-day cross must not make it a recovery", k, both, err)
	}

	only20 := r1d3CrossBars(t, 0)
	for _, c := range []struct {
		n    int
		want bool
	}{{20, true}, {21, false}} {
		if up, err := cross(only20, c.n, true); err != nil || up != c.want {
			t.Errorf("only-20 shape: cross(%d) = %v · %v, want %v", c.n, up, err, c.want)
		}
	}
	if k, both, err := laneAEntrySetup(only20); err != nil || k != EntryRecovery || !both {
		t.Errorf("only-20 shape: laneAEntrySetup = %q · %v · %v, want recovery · both", k, both, err)
	}
}

// TestR1d3PullbackSurgeNoCrossNoReentry 는 「눌림 + 거래량 급증 · 돌파 없음」 이 눌림으로 남고(표지 거짓) 손절 2거래일 뒤에도 재진입을 거절함을
// 신호 → 주문 판정 길(evalLaneA → laneASignals)로 고정함(변이 X5 — 돌파 조건을 빼면 이 날이 회복이 되어 재진입 주문이 섬).
// 꼴: laneAPullback(260) 의 마지막 날 거래량만 1500(직전 봉 전부 1000 → 1000 × 1.5 = 1500 ≤ 1500 급증). 전일 종가 1258 > 전일 20일선 1248.5 → 돌파 아님.
func TestR1d3PullbackSurgeNoCrossNoReentry(t *testing.T) {
	ps := laneAPullback(260)
	ps[259].v = "1500"
	sc, d := laneAScenario(t, MarketKR, map[string][]dspec{"PS": ps})
	in := sc.input(d, []CandidateA{candA("PS")}, nil)
	sig := sigOf(t, evalLaneA(ctxFor(t, in)), "PS")
	if !sig.Pass || sig.Entry != EntryPullback || sig.EntryBoth {
		t.Fatalf("signal pass %v entry %q both %v, want a passing pullback without the overlap mark", sig.Pass, sig.Entry, sig.EntryBoth)
	}
	idx := len(sc.days) - 3 // laneAScenario 는 신호일 뒤로 2일을 더 만듦
	c := ctxFor(t, in)
	a := NewLedger().Accounts[0]
	a.Stops = []StopRecord{{Market: MarketKR, Symbol: "PS", Date: sc.days[idx-2]}}
	log := DayLog{Trades: map[string][]Trade{}}
	if err := a.laneASignals(c, evalLaneA(c), &log); err != nil {
		t.Fatal(err)
	}
	if len(a.Orders) != 0 || len(log.Events) != 1 || log.Events[0].Reason != "reentry_wait" {
		t.Errorf("orders %+v events %+v, want no order and one reentry_wait (pullback + surge without a cross is not a recovery)", a.Orders, log.Events)
	}
}

// r1d3NoValidLine 은 리포트에서 「결함 봉 뒤 그날 유효 봉 없이 끝난 보유」 칸(줄 끝)만 잘라 돌려줌.
func r1d3NoValidLine(t *testing.T, out string) string {
	t.Helper()
	const head = "결함 봉 뒤 그날 유효 봉 없이 끝난 보유(bar_malformed_no_valid_bar): "
	for _, ln := range strings.Split(out, "\n") {
		if strings.HasPrefix(ln, "- 지연 손절 ") {
			if i := strings.Index(ln, head); i >= 0 {
				return ln[i+len(head):]
			}
		}
	}
	t.Fatalf("report has no delayed-stop line with %q\n%s", head, out)
	return ""
}

// TestR1d3NoValidBarReasonLiteral 은 사유 코드 글자 「bar_malformed_no_valid_bar」 를 계약으로 고정함(변이 B7 — 상수 값이 바뀌면 실패).
// 상수 이름이 아니라 글자로 단언함: ① 체결 단계가 남긴 사건 · 보류 집계를 JSON 으로 직렬화한 글자 ② 그 글자로 적힌 옛 기록을 리포트가 셈.
func TestR1d3NoValidBarReasonLiteral(t *testing.T) {
	b := newFillBench(t)
	b.stock("S", "1000", "1000", map[string]Bar{"15:31": invBar()})
	b.l.Accounts[1].Positions = []Position{bPosition("S", "100", "1000.0000")}
	l, log := b.run()
	rawLog, err := json.Marshal(log)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(rawLog), `"kind":"exit_unavailable","reason":"bar_malformed_no_valid_bar"`) {
		t.Errorf("day log lacks the literal reason bar_malformed_no_valid_bar: %s", rawLog)
	}
	rawLedger, err := json.Marshal(l)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(rawLedger), `"KR:bar_malformed_no_valid_bar":1`) {
		t.Errorf("ledger hold counts lack the literal key KR:bar_malformed_no_valid_bar: %s", rawLedger)
	}

	// ② 글자로 적힌 기록(상수를 쓰지 않음)을 리포트가 셈.
	d0 := "2027-01-04"
	root := t.TempDir()
	writeSynth(t, root, MarketKR, d0, StageFills, synthStage{events: []Event{
		{Account: AccountB, Market: MarketKR, Symbol: "Q", Kind: EventExitUnavailable, Reason: "bar_malformed_no_valid_bar"},
	}})
	writeSynth(t, root, MarketKR, d0, stageSignals, synthStage{})
	out, err := Report(root, d0)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := r1d3NoValidLine(t, out), "KR 계좌·종목·날 1건 · US "+reportNoRecord; got != want {
		t.Errorf("no-valid-bar cell %q, want %q", got, want)
	}
}

// TestR1d3NoValidBarCountIgnoresOtherReasons 는 「유효 봉 없이 끝난 보유」 셈이 사유까지 봄을 고정함(변이 B11 — exit_unavailable 전부를 세면 실패):
// 다른 사유의 청산 판정 불가(분봉 미수신 · 그 밖)를 KR · US 에 섞어도 0, 그 사유 사건을 하나 더하면 그 시장만 정확히 1 늘어남.
func TestR1d3NoValidBarCountIgnoresOtherReasons(t *testing.T) {
	d0 := "2027-01-04"
	others := func(m Market) []Event {
		return []Event{
			{Account: AccountA, Market: m, Symbol: "P", Kind: EventExitUnavailable, Reason: ReasonMinuteUnavailable},
			{Account: AccountB, Market: m, Symbol: "Q", Kind: EventExitUnavailable, Reason: "open_minute_unreached"},
			{Account: AccountB, Market: m, Symbol: "Q", Kind: EventHeld, Reason: "bar_malformed_no_valid_bar"}, // 사건 종류가 다름 — 세지 않음
		}
	}
	noValid := func(m Market, sym string) Event {
		return Event{Account: AccountB, Market: m, Symbol: sym, Kind: EventExitUnavailable, Reason: "bar_malformed_no_valid_bar"}
	}
	for _, c := range []struct {
		name   string
		kr, us []Event
		want   string
	}{
		{"others only", others(MarketKR), others(MarketUS), "KR 계좌·종목·날 0건 · US 계좌·종목·날 0건"},
		{"one in KR", append(others(MarketKR), noValid(MarketKR, "R")), others(MarketUS), "KR 계좌·종목·날 1건 · US 계좌·종목·날 0건"},
		{"one in US", others(MarketKR), append(others(MarketUS), noValid(MarketUS, "R")), "KR 계좌·종목·날 0건 · US 계좌·종목·날 1건"},
	} {
		root := t.TempDir()
		for m, ev := range map[Market][]Event{MarketKR: c.kr, MarketUS: c.us} {
			writeSynth(t, root, m, d0, StageFills, synthStage{events: ev})
			writeSynth(t, root, m, d0, stageSignals, synthStage{})
		}
		out, err := Report(root, d0)
		if err != nil {
			t.Fatal(err)
		}
		if got := r1d3NoValidLine(t, out); got != c.want {
			t.Errorf("%s: no-valid-bar cell %q, want %q", c.name, got, c.want)
		}
	}
}

// TestR1d3EqualHighLowBarsAreNormal 은 「고가 = 저가 봉은 결함이 아니다」 를 직접 단언함(변이 B1 — < 를 <= 로 바꾸면 이 시험이 이름으로 잡음).
// 상하한가 꼴(시가 = 고가 = 저가 = 종가, 거래량 > 0)과 거래량 0 인 고가 = 저가 봉: regular 결과가 결함 아님 · 네 가격 그대로 · 거래 표시는 거래량대로,
// 체결 단계에서 minute_invalid 0. 상하한가 꼴 봉이 손절가 아래면 그 봉에서 그 값으로 손절이 섬(정상 봉과 같음).
func TestR1d3EqualHighLowBarsAreNormal(t *testing.T) {
	day := "2026-12-04"
	for _, c := range []struct {
		name   string
		bar    Bar
		traded bool
	}{
		{"limit-lock bar", Bar{Open: "1300", High: "1300", Low: "1300", Close: "1300", Volume: "500"}, true},
		{"zero-volume flat bar", Bar{Open: "1000", High: "1000", Low: "1000", Close: "1000", Volume: "0"}, false},
	} {
		bars := dayBars(t, MarketKR, day, []string{"09:01"}, "1000", "100", map[string]Bar{"09:01": c.bar})
		_, rb, err := regular(StandardSession(MarketKR, day), bars)
		if err != nil || len(rb) != 1 {
			t.Fatalf("%s: regular = %+v · %v", c.name, rb, err)
		}
		mb := rb[0]
		if mb.bad != nil {
			t.Errorf("%s: bad = %v, want no defect for high = low", c.name, mb.bad)
		}
		p := new(big.Rat)
		p.SetString(c.bar.Close)
		for i, v := range []*big.Rat{mb.open, mb.high, mb.low, mb.close} {
			if v == nil || v.Cmp(p) != 0 {
				t.Errorf("%s: price %d = %v, want %s kept", c.name, i, v, c.bar.Close)
			}
		}
		if mb.traded != c.traded {
			t.Errorf("%s: traded = %v, want %v", c.name, mb.traded, c.traded)
		}
		b := newFillBench(t)
		b.stock("S", "1000", "1000", map[string]Bar{"10:00": c.bar})
		b.l.Accounts[1].Positions = []Position{bPosition("S", "100", "1000.0000")}
		_, log := b.run()
		if e := eventsOf([]DayLog{log}, EventMinuteInvalid); len(e) != 0 {
			t.Errorf("%s: minute_invalid %+v, want none", c.name, e)
		}
	}
	// 하한가 꼴(손절가 850 아래 840 에 고정) — 그 봉에서 840 으로 손절.
	b := newFillBench(t)
	b.stock("S", "1000", "1000", map[string]Bar{"10:00": {Open: "840", High: "840", Low: "840", Close: "840", Volume: "500"}})
	b.l.Accounts[1].Positions = []Position{bPosition("S", "100", "1000.0000")}
	_, log := b.run()
	if got := strings.Join(bTrades(log.Trades[AccountB]), ","); got != "10:00 S stop 100@840 " {
		t.Errorf("limit-down bar: B trades %q, want a plain 10:00 stop at 840", got)
	}
}
