package main

// report_test.go 는 리포트(tasks 3.9, design D9)의 시험임: 한계 머리말이 본문보다 먼저 · 미정의 국면 조합 30% 경계 ·
// 판정 일정(4주 예비 · 8주 고정 문구 · 청산 10건 가드 · 연장 최대 2회 · 12주 판정 불가) · 우열 단정 문구 0 ·
// 「없음」과 0 의 구분 · 재무 필터 적용 불가 목록과 항목별 기여 제외 · 지연 손절 · 결정적 출력(golden) · 백테스트 분리.
// 판정 · 경계 시험의 상태는 writeStage 로 직접 쓴 합성 단계이고(계산 경로를 거치지 않음 — 리포트는 상태만 읽음),
// golden 은 Run 으로 계산한 실제 상태임.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Report 는 시험 전용 그리기 진입점임 — 상태를 한 번 읽어(readState) 생산의 그리는 함수(drawReport)로 그림(검증 없음).
// 리포트 모양을 재는 시험(52곳)이 이 이름을 그대로 부름. 생산에서 drawReport 를 부르는 자리는 report 명령(reportCommand) 하나뿐이고,
// 이 진입점과 명령이 같은 함수를 부름을 r1i_report_gate_test.go 가 구조로 고정함(사람 조건 2 · 4).
func Report(root, asOf string) (string, error) {
	return drawReport(readState(root), asOf)
}

// synthStage 는 리포트 시험용 단계 하나를 상태 디렉터리에 씀(계산 없이 그대로).
type synthStage struct {
	in     StageInput
	sigs   []CandidateSignal
	trades map[string][]Trade
	events []Event
	regime *RegimeResult // signals 단계의 진행 국면(nil 이면 공격)
	ledger *Ledger
}

func writeSynth(t *testing.T, root string, m Market, day, stage string, s synthStage) {
	t.Helper()
	in := s.in
	in.Stage = stage
	in.Day.Market, in.Day.Date = m, day
	if in.Day.TradingDays == nil {
		in.Day.TradingDays = []string{day}
	}
	if stage == StageFills && in.Fills == nil {
		cal := StandardSession(m, day)
		in.Fills = &MinuteFills{Cal: &cal, Stocks: map[string][]Bar{}}
	}
	l := NewLedger()
	if s.ledger != nil {
		l = *s.ledger
	}
	if stage == stageSignals {
		r := RegimeResult{AsOf: day, Regime: RegimeOffense, CloseSource: dailyCloseSource[m]}
		if s.regime != nil {
			r = *s.regime
		}
		l.Progress[m] = MarketProgress{Date: day, Stage: StageDone, Regime: r, LastJudged: r}
	} else {
		l.Progress[m] = MarketProgress{Date: day, Stage: StageFills}
	}
	trades := s.trades
	if trades == nil {
		trades = map[string][]Trade{}
	}
	events := s.events
	if events == nil {
		events = []Event{}
	}
	sigs := s.sigs
	if sigs == nil {
		sigs = []CandidateSignal{}
	}
	enc := func(v any) []byte {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return append(b, '\n')
	}
	files := [3][]byte{enc(in), enc(sigs), enc(StageAccounts{Ledger: l, Trades: trades, Events: events})}
	if err := writeStage(root, m, day, stage, files); err != nil {
		t.Fatal(err)
	}
}

func addDays(t *testing.T, day string, n int) string {
	t.Helper()
	d, err := time.Parse("2006-01-02", day)
	if err != nil {
		t.Fatal(err)
	}
	return d.AddDate(0, 0, n).Format("2006-01-02")
}

// sellTrade 는 합성 매도 하나임. after 는 매도 뒤 보유 수량("0" 이면 청산 거래).
func sellTrade(m Market, sym, after string) Trade {
	return Trade{Market: m, Symbol: sym, Side: SideSell, Kind: TradeStop, Label: "10:00", Price: "100", Qty: "1", Amount: "100", Fee: "0",
		AvgPrice: "100.0000", PositionQty: after, Invested: "100"}
}

func buyTrade(m Market, sym, qty, after string) Trade {
	return Trade{Market: m, Symbol: sym, Side: SideBuy, Kind: TradeEntry, Label: "09:35", Price: "100", Qty: qty, Amount: "100", Fee: "0",
		AvgPrice: "100.0000", PositionQty: after, Invested: "100"}
}

// closesState 는 start 부터 날마다(달력 날짜) 한 KR 단계 쌍을 쓰고, closesOn(day) 가 준 계좌별 청산 수만큼 청산 거래를 그날 체결 단계에 넣음.
func closesState(t *testing.T, start string, days int, closesOn func(i int) [3]int) string {
	t.Helper()
	root := t.TempDir()
	ids := []string{AccountA, AccountB, AccountBNoAvg}
	for i := 0; i <= days; i++ {
		d := addDays(t, start, i)
		trades := map[string][]Trade{}
		c := closesOn(i)
		for k, id := range ids {
			for j := 0; j < c[k]; j++ {
				trades[id] = append(trades[id], sellTrade(MarketKR, fmt.Sprintf("S%d", j), "0"))
			}
		}
		writeSynth(t, root, MarketKR, d, StageFills, synthStage{trades: trades})
		writeSynth(t, root, MarketKR, d, stageSignals, synthStage{})
	}
	return root
}

func countOf(s, sub string) int { return strings.Count(s, sub) }

// TestIsCloseCountsOnlyFullExits 는 청산 거래 = 포지션이 0주가 된 매도 1건임을 고정함(분할 매도 중간 단계 · 매수는 아님, US 소수 0 포함).
func TestIsCloseCountsOnlyFullExits(t *testing.T) {
	for _, c := range []struct {
		tr   Trade
		want bool
	}{
		{sellTrade(MarketKR, "X", "0"), true},
		{sellTrade(MarketUS, "X", "0.0000"), true},
		{sellTrade(MarketKR, "X", "5"), false},
		{sellTrade(MarketUS, "X", "0.0001"), false},
		{buyTrade(MarketKR, "X", "1", "1"), false},
	} {
		got, err := isClose(c.tr)
		if err != nil || got != c.want {
			t.Errorf("isClose(%s after %s) = %v, %v; want %v", c.tr.Side, c.tr.PositionQty, got, err, c.want)
		}
	}
}

// TestJudgmentSchedule 는 spec 「판정은 고정 문구와 청산 가드로만 낸다」의 시나리오를 판정 함수로 고정함.
func TestJudgmentSchedule(t *testing.T) {
	start := "2027-01-04"
	at := func(w int) string { return addDays(t, start, 7*w) }
	// fixed 는 기준 시점과 무관한 청산 수, byWeek 는 기준 시점(주)별 청산 수.
	fixed := func(c [3]int) func(string) ([3]int, error) {
		return func(string) ([3]int, error) { return c, nil }
	}
	byWeek := func(m map[int][3]int) func(string) ([3]int, error) {
		return func(cutoff string) ([3]int, error) {
			for w, c := range m {
				if at(w) == cutoff {
					return c, nil
				}
			}
			return [3]int{}, fmt.Errorf("unexpected cutoff %s", cutoff)
		}
	}
	verdict := func(w, n int) string {
		return fmt.Sprintf("표본 %d주, 청산 거래 %d건, 방향성 판단이며 우열 단정 아님", w, n)
	}
	hold := func(n int) string { return fmt.Sprintf("판정 보류(청산 %d건 < 10) — 2주 연장", n) }
	cases := []struct {
		name    string
		week    int
		closes  func(string) ([3]int, error)
		prelim  bool
		want    []string
		absent  []string
		perLine map[string]int
	}{
		{"week 3 tables only", 3, fixed([3]int{20, 20, 20}), false, nil, []string{"표본", "판정 보류", "판정 불가"}, nil},
		{"week 4 preliminary boundary", 4, fixed([3]int{20, 20, 20}), true, nil, []string{"표본", "판정 보류", "판정 불가"}, nil},
		{"week 6 preliminary, no direction", 6, fixed([3]int{20, 20, 20}), true, nil, []string{"표본", "판정 보류", "판정 불가"}, nil},
		{"week 8 enough", 8, fixed([3]int{12, 11, 10}), false,
			[]string{"A: " + verdict(8, 12), "B: " + verdict(8, 11), "B-noavg: " + verdict(8, 10)}, []string{"판정 보류", "판정 불가"},
			map[string]int{verdict(8, 12): 1, verdict(8, 11): 1, verdict(8, 10): 1}},
		{"week 8 B short", 8, fixed([3]int{12, 9, 10}), false, []string{"B: " + hold(9)}, []string{"표본", "판정 불가", "A: 판정", "B-noavg: 판정"}, nil},
		{"week 9 still on hold", 9, byWeek(map[int][3]int{8: {12, 9, 10}}), false, []string{"B: " + hold(9)}, []string{"표본", "판정 불가"}, nil},
		{"week 10 passes", 10, byWeek(map[int][3]int{8: {12, 9, 10}, 10: {13, 10, 11}}), false,
			[]string{"A: " + verdict(10, 13), "B: " + verdict(10, 10), "B-noavg: " + verdict(10, 11)}, []string{"판정 보류", "판정 불가"}, nil},
		{"week 10 short again", 10, byWeek(map[int][3]int{8: {12, 9, 10}, 10: {13, 9, 11}}), false, []string{"B: " + hold(9)}, []string{"표본", "판정 불가"}, nil},
		{"week 12 still short", 12, byWeek(map[int][3]int{8: {12, 9, 10}, 10: {13, 9, 11}, 12: {14, 9, 12}}), false,
			[]string{"판정 불가(청산 거래 부족)", "A: 청산 거래 14건", "B: 청산 거래 9건", "B-noavg: 청산 거래 12건"}, []string{"표본", "판정 보류", "연장"}, nil},
		{"week 14 keeps the week-12 close", 14, byWeek(map[int][3]int{8: {12, 9, 10}, 10: {13, 9, 11}, 12: {14, 9, 12}}), false,
			[]string{"판정 불가(청산 거래 부족)", "B: 청산 거래 9건"}, []string{"표본", "판정 보류", "연장"}, nil},
		{"verdict at 8 is quoted later", 11, byWeek(map[int][3]int{8: {12, 11, 10}}), false,
			[]string{"A: " + verdict(8, 12), "B: " + verdict(8, 11), "B-noavg: " + verdict(8, 10)}, []string{"판정 보류", "판정 불가"}, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			prelim, lines, err := judgment(start, at(c.week), c.closes)
			if err != nil {
				t.Fatal(err)
			}
			out := strings.Join(lines, "\n")
			if prelim != c.prelim {
				t.Errorf("preliminary = %v, want %v", prelim, c.prelim)
			}
			for _, w := range c.want {
				if !strings.Contains(out, w) {
					t.Errorf("missing %q in\n%s", w, out)
				}
			}
			for _, a := range c.absent {
				if strings.Contains(out, a) {
					t.Errorf("unexpected %q in\n%s", a, out)
				}
			}
			for s, n := range c.perLine {
				if got := countOf(out, s); got != n {
					t.Errorf("%q appears %d times, want %d", s, got, n)
				}
			}
		})
	}
}

// TestReportJudgmentCountsCloses 는 리포트가 판정 시점까지의 청산 거래를 계좌별로(시장 합산) 세고, 분할 매도 중간 단계는 빼며,
// 판정 문구의 N 이 그 계좌의 값임을 고정함.
func TestReportJudgmentCountsCloses(t *testing.T) {
	start := "2027-01-04"
	root := closesState(t, start, 56, func(i int) [3]int {
		switch i {
		case 1:
			return [3]int{10, 11, 12}
		case 56: // 판정 시점(시작 + 56일) 당일 청산은 셈(포함)
			return [3]int{1, 0, 0}
		}
		return [3]int{}
	})
	// 분할 매도(남은 수량 5) 3건은 B 에 넣어도 세지 않음, US 청산 1건 · 56일째(판정 시점 당일) 청산 1건은 A 에 더해 셈. 판정 시점 뒤(57일째) 청산은 세지 않음.
	// US 도 판정 시점 뒤까지 상태가 있어야 판정이 남(뒤처진 시장은 판정을 막음 — TestReportVerdictWaitsForLaggingMarket).
	for i := 0; i <= 57; i++ {
		us := synthStage{}
		if i == 2 {
			us.trades = map[string][]Trade{
				AccountA: {sellTrade(MarketUS, "AAPL", "0.0000")},
				AccountB: {sellTrade(MarketUS, "Q", "5"), sellTrade(MarketUS, "Q", "4"), sellTrade(MarketUS, "Q", "3")},
			}
		}
		writeSynth(t, root, MarketUS, addDays(t, start, i), StageFills, us)
		writeSynth(t, root, MarketUS, addDays(t, start, i), stageSignals, synthStage{})
	}
	late := addDays(t, start, 57)
	writeSynth(t, root, MarketKR, late, StageFills, synthStage{trades: map[string][]Trade{AccountA: {sellTrade(MarketKR, "Z", "0")}}})
	writeSynth(t, root, MarketKR, late, stageSignals, synthStage{})
	out, err := Report(root, late)
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{
		"A: 표본 8주, 청산 거래 12건, 방향성 판단이며 우열 단정 아님",
		"B: 표본 8주, 청산 거래 11건, 방향성 판단이며 우열 단정 아님",
		"B-noavg: 표본 8주, 청산 거래 12건, 방향성 판단이며 우열 단정 아님",
	} {
		if countOf(out, w) != 1 {
			t.Errorf("want exactly one %q in report", w)
		}
	}
}

// forbiddenSuperiority 는 우열 단정 문구 목록임(spec 「어느 시점에도 레인 간 우열을 단정하는 문구를 내서는 안 된다」).
var forbiddenSuperiorityTest = []string{"낫다", "나은", "우월", "우세", "열등", "열세", "앞선다", "앞섰", "뒤처", "이겼", "이긴", "승리", "패배", "더 좋", "더 나쁘", "최고", "최악"}

// TestReportNoSuperiorityWordsAnyTime 는 관측 0~15주의 모든 주 리포트 전체에서 우열 단정 단어가 0 번임을 고정함(청산 수가 넉넉한 상태 ·
// 모자란 상태 둘 다), 그리고 리포트 자체 관문이 그런 단어가 섞인 출력을 거절함(관문을 지우면 이 시험이 실패).
func TestReportNoSuperiorityWordsAnyTime(t *testing.T) {
	start := "2027-01-04"
	for _, plenty := range []bool{true, false} {
		root := closesState(t, start, 105, func(i int) [3]int {
			if plenty && i%7 == 1 {
				return [3]int{3, 2, 1}
			}
			if !plenty && i == 1 {
				return [3]int{9, 30, 30}
			}
			return [3]int{}
		})
		for w := 0; w <= 15; w++ {
			out, err := Report(root, addDays(t, start, 7*w))
			if err != nil {
				t.Fatalf("week %d: %v", w, err)
			}
			for _, f := range forbiddenSuperiorityTest {
				if strings.Contains(out, f) {
					t.Errorf("plenty=%v week %d report has %q", plenty, w, f)
				}
			}
		}
	}
	root := closesState(t, start, 3, func(int) [3]int { return [3]int{} })
	writeSynth(t, root, MarketUS, start, StageFills, synthStage{trades: map[string][]Trade{AccountA: {buyTrade(MarketUS, "우월", "1", "1")}}})
	writeSynth(t, root, MarketUS, start, stageSignals, synthStage{})
	if _, err := Report(root, addDays(t, start, 3)); err == nil || !strings.Contains(err.Error(), "우열") {
		t.Errorf("report with a superiority word passed its own guard: %v", err)
	}
}

// TestReportBelow20Above200Boundary 는 미정의 국면 조합이 관측일의 30% 를 「넘을」 때만 굵은 경고가 나옴을 고정함(10일 중 3일 → 없음, 4일 → 있음).
func TestReportBelow20Above200Boundary(t *testing.T) {
	start := "2027-01-04"
	for _, c := range []struct {
		hits  int
		bold  bool
		count string
	}{{3, false, "3일 / 관측 10일"}, {4, true, "4일 / 관측 10일 (40.0%)"}} {
		root := t.TempDir()
		for i := 0; i < 10; i++ {
			d := addDays(t, start, i)
			r := RegimeResult{AsOf: d, Regime: RegimeOffense, CloseSource: dailyCloseSource[MarketKR]}
			switch {
			case i < c.hits:
				r = RegimeResult{AsOf: d, Regime: RegimeNeutral, Reason: ReasonBelow20Above200, Code: CodeBelow20Above200, CloseSource: dailyCloseSource[MarketKR]}
			case i < c.hits+2:
				// 다른 사유의 중립일(20일선 위 · 200일선 아래) — 30% 규칙의 분자는 그 코드의 날만 셈, 중립일 전부가 아님.
				r = RegimeResult{AsOf: d, Regime: RegimeNeutral, CloseSource: dailyCloseSource[MarketKR]}
			}
			writeSynth(t, root, MarketKR, d, StageFills, synthStage{})
			writeSynth(t, root, MarketKR, d, stageSignals, synthStage{regime: &r})
		}
		out, err := Report(root, addDays(t, start, 9))
		if err != nil {
			t.Fatal(err)
		}
		head := out[:strings.Index(out, reportBodyMarker)]
		if got := strings.Contains(head, "**"+reportDominated+"**"); got != c.bold {
			t.Errorf("%d/10: bold warning = %v, want %v\n%s", c.hits, got, c.bold, head)
		}
		if !c.bold && strings.Contains(out, reportDominated) {
			t.Errorf("%d/10: warning text appears without bold", c.hits)
		}
		if !strings.Contains(head, "KR "+c.count) {
			t.Errorf("%d/10: head lacks %q\n%s", c.hits, "KR "+c.count, head)
		}
	}
}

// TestReportMissingIsNotZero 는 공급자가 아직 없는 값(발행주식수 결측 · 주식수 대체 · 배당 미반영)을 기록이 없으면 「이 기간 기록 없음」,
// 기록이 비어 있으면 0, 있으면 종목 수로 적음을 고정함(없음과 0 은 다름 — D10 35 · 43 · 44).
func TestReportMissingIsNotZero(t *testing.T) {
	start := "2027-01-04"
	build := func(missing, subst []string, divs []DividendInput, ev []Event) string {
		root := t.TempDir()
		for i := 0; i < 2; i++ {
			d := addDays(t, start, i)
			fin := StageInput{Day: DayInput{Dividends: divs}}
			writeSynth(t, root, MarketKR, d, StageFills, synthStage{in: fin, events: ev})
			writeSynth(t, root, MarketKR, d, stageSignals, synthStage{in: StageInput{SharesMissing: missing, SharesSubstituted: subst}})
		}
		out, err := Report(root, addDays(t, start, 1))
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	none := build(nil, nil, nil, nil)
	for _, w := range []string{"발행주식수 결측: " + reportNoRecord, "주식수 「대체」: " + reportNoRecord, "배당 미반영: " + reportNoRecord} {
		if !strings.Contains(none, w) {
			t.Errorf("no-record report lacks %q", w)
		}
	}
	zero := build([]string{}, []string{}, []DividendInput{}, nil)
	for _, w := range []string{"발행주식수 결측 0 종목", "주식수 「대체」 0 종목", "배당 미반영 0 종목"} {
		if !strings.Contains(zero, w) {
			t.Errorf("zero report lacks %q", w)
		}
	}
	if strings.Contains(zero, reportNoRecord+"\n") && strings.Contains(zero, "발행주식수 결측: "+reportNoRecord) {
		t.Errorf("zero report says no record for shares")
	}
	some := build([]string{"000020", "000030"}, []string{"000040"}, []DividendInput{{Symbol: "S", ExDate: start}},
		[]Event{{Account: AccountB, Market: MarketKR, Symbol: "S", Kind: EventDividendUnreflected, Detail: "배당 미반영"}})
	for _, w := range []string{"발행주식수 결측 2 종목", "주식수 「대체」 1 종목", "배당 미반영 1 종목", reportDividendBias} {
		if !strings.Contains(some, w) {
			t.Errorf("some report lacks %q", w)
		}
	}
}

// TestReportNotApplicableListAndContribution 는 재무 필터 「적용 불가」로 통과한 종목이 목록(종목 · 항목 · 업종)에 나오고,
// 항목별 기여에서 그 종목의 그 항목만 빠짐을 고정함(D6 · D9 · D10 21). 기록이 없으면 「이 기간 기록 없음」.
func TestReportNotApplicableListAndContribution(t *testing.T) {
	start := "2027-01-04"
	root := t.TempDir()
	fin := []FinResult{
		{Symbol: "105560", Status: FinStatusPass, Section: "K", NotApplicable: []string{FinCheckQuickRatio},
			Checks: []FinCheck{{Check: FinCheckDebtIndustry, Status: FinStatusPass}, {Check: FinCheckQuickRatio, Status: FinStatusNotApplicable}}},
		{Symbol: "000660", Status: FinStatusPass, Section: "C",
			Checks: []FinCheck{{Check: FinCheckDebtIndustry, Status: FinStatusPass}, {Check: FinCheckQuickRatio, Status: FinStatusPass}}},
	}
	d0, d1 := start, addDays(t, start, 1)
	writeSynth(t, root, MarketKR, d0, StageFills, synthStage{})
	writeSynth(t, root, MarketKR, d0, stageSignals, synthStage{in: StageInput{FinResults: fin}})
	buy := func(sym string) Trade {
		return Trade{Market: MarketKR, Symbol: sym, Side: SideBuy, Kind: TradeLimit, Label: "09:35", Price: "1000", Qty: "10", Amount: "10000", Fee: "0",
			Leg: 1, AvgPrice: "1000.0000", PositionQty: "10", Invested: "10000"}
	}
	sell := func(sym, price, amount string) Trade {
		return Trade{Market: MarketKR, Symbol: sym, Side: SideSell, Kind: TradeStop, Label: "14:00", Price: price, Qty: "10", Amount: amount, Fee: "0",
			AvgPrice: "1000.0000", PositionQty: "0", Invested: "10000"}
	}
	writeSynth(t, root, MarketKR, d1, StageFills, synthStage{trades: map[string][]Trade{AccountB: {buy("105560"), buy("000660"), sell("105560", "1500", "15000"), sell("000660", "900", "9000")}}})
	// 매수 뒤 신호 단계에서 000660 의 결과가 바뀌어도(quick_ratio 적용 불가) 기여는 매수 시점 결과(통과)로 셈.
	later := []FinResult{fin[0], {Symbol: "000660", Status: FinStatusPass, Section: "C", NotApplicable: []string{FinCheckQuickRatio},
		Checks: []FinCheck{{Check: FinCheckDebtIndustry, Status: FinStatusPass}, {Check: FinCheckQuickRatio, Status: FinStatusNotApplicable}}}}
	writeSynth(t, root, MarketKR, d1, stageSignals, synthStage{in: StageInput{FinResults: later}})
	out, err := Report(root, d1)
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{
		"재무 필터 「적용 불가」 통과: 000660 · quick_ratio · 업종 C, 105560 · quick_ratio · 업종 K",
		"quick_ratio: 통과 매매 1(종목 1) · B 기여 합 -1,000 · 적용 불가로 뺀 매매 1(종목 105560)",
		"debt_ratio_vs_industry: 통과 매매 2(종목 2) · B 기여 합 4,000",
	} {
		if !strings.Contains(out, w) {
			t.Errorf("report lacks %q\n%s", w, out)
		}
	}
	root2 := closesState(t, start, 1, func(int) [3]int { return [3]int{} })
	out2, err := Report(root2, d1)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out2, "재무 필터 「적용 불가」 통과: "+reportNoRecord) {
		t.Errorf("no-record report lacks the not-applicable no-record line")
	}
}

// TestReportDelayedStopsAndUnconfirmedDays 는 지연 손절 건수와 「분봉 결손 구간의 손절은 잡지 못한다」(D10 39), 확정 못 해 새로 사지 않은 날
// (데이터 결손 국면 판정 불가일 · 상태 없는 거래일, D10 38)을 원장 · 상태에서 셈을 고정함.
func TestReportDelayedStopsAndUnconfirmedDays(t *testing.T) {
	start := "2027-01-04"
	days := []string{start, addDays(t, start, 1), addDays(t, start, 2), addDays(t, start, 3), addDays(t, start, 4)}
	root := t.TempDir()
	delayed := sellTrade(MarketKR, "X", "0")
	delayed.Reason = TradeReasonDelayedStop
	stale := RegimeResult{Regime: RegimeDefense, Code: ReasonRegimeBarStale, Reason: ReasonRegimeBarStale}
	short := RegimeResult{Regime: RegimeDefense, Code: ReasonMA200Unavailable, Reason: ReasonMA200Unavailable}
	for i, d := range days[:3] {
		s := synthStage{in: StageInput{Day: DayInput{TradingDays: days}}}
		var r *RegimeResult
		switch i {
		case 0:
			s.trades = map[string][]Trade{AccountA: {delayed}, AccountB: {delayed}}
			s.events = []Event{{Account: AccountA, Market: MarketKR, Symbol: "X", Kind: EventMinuteInvalid, Detail: "dropped=1 first=10:12"}}
			r = &stale
		case 1:
			r = &short
		}
		writeSynth(t, root, MarketKR, d, StageFills, s)
		writeSynth(t, root, MarketKR, d, stageSignals, synthStage{in: StageInput{Day: DayInput{TradingDays: days}}, regime: r})
	}
	out, err := Report(root, days[4])
	if err != nil {
		t.Fatal(err)
	}
	head := out[:strings.Index(out, reportBodyMarker)]
	for _, w := range []string{"지연 손절 2건", reportDelayedStop, "국면 판정 불가(데이터 결손) KR 2일", "상태 없는 거래일 KR 2일"} {
		if !strings.Contains(head, w) {
			t.Errorf("head lacks %q\n%s", w, head)
		}
	}
}

// reportHeadItems 는 spec 「리포트 머리」가 요구하는 한계 항목의 표지 문자열임.
var reportHeadItems = []string{
	reportLimitSource, "표본 기간", "국면 쏠림", reportLimitONEQ, reportLimitGapProxy, reportLimitSP500, reportLimitNotEval,
	"1분봉 결측 일수", "진입 보류(entry_minute_missing)", "배당 미반영", reportDividendBias, reportDividendBasis,
	"지수 일봉 시작일", "200일선 첫 계산일", reportLimitNXT, "종가 출처 미확정", "청산 판정 불가", "달력 미수신",
	"20일선 아래·200일선 위", "적용 불가", "지연 손절", reportDelayedStop, "발행주식수 결측", "주식수 「대체」",
	"확정 못 해 새로 사지 않은 날", "묵은 평가 가격", "추정 오류", "미보유 사유: 실적 추정 구간",
}

// TestReportHeadComesFirst 는 spec 「리포트 머리」를 고정함: 한계 항목이 모두 첫머리에 있고, 표(| 로 시작하는 줄)는 그 뒤에만 나옴.
func TestReportHeadComesFirst(t *testing.T) {
	root := realState(t)
	asOf := krWorld(t, dspec{"1050", "1060", "990", "1050", "1000"}).sc.days[301]
	out, err := Report(root, asOf)
	if err != nil {
		t.Fatal(err)
	}
	cut := strings.Index(out, reportBodyMarker)
	if cut < 0 {
		t.Fatalf("no body marker %q", reportBodyMarker)
	}
	head := out[:cut]
	for _, w := range reportHeadItems {
		if !strings.Contains(head, w) {
			t.Errorf("head lacks %q", w)
		}
	}
	for _, line := range strings.Split(head, "\n") {
		if strings.HasPrefix(line, "|") {
			t.Errorf("table line before the body: %q", line)
		}
	}
	if !strings.Contains(out[cut:], "|") {
		t.Errorf("body has no table")
	}
}

const reportGoldenPath = "testdata/a233-lot1b-report-golden.txt"

// TestReportGoldenAndDeterministic 는 Run 으로 계산한 상태의 리포트가 golden 과 바이트 동일하고, 두 번 만들어도 같으며, 백테스트 결과
// 디렉터리가 있어도 같음을 고정함(spec 「실시간 리포트와 분리」, D9 마지막 줄). golden 은 A233_WRITE_REPORT_GOLDEN=1 로 한 번 씀.
func TestReportGoldenAndDeterministic(t *testing.T) {
	root := realState(t)
	asOf := krWorld(t, dspec{"1050", "1060", "990", "1050", "1000"}).sc.days[301]
	out, err := Report(root, asOf)
	if err != nil {
		t.Fatal(err)
	}
	if os.Getenv("A233_WRITE_REPORT_GOLDEN") == "1" {
		if err := os.WriteFile(reportGoldenPath, []byte(out), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(reportGoldenPath)
	if err != nil {
		t.Fatal(err)
	}
	if out != string(want) {
		t.Errorf("report differs from golden %s", reportGoldenPath)
	}
	again, err := Report(root, asOf)
	if err != nil || again != out {
		t.Errorf("second report differs (%v)", err)
	}
	bt := filepath.Join(root, "backtest")
	if err := os.MkdirAll(bt, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bt, "result.json"), []byte(`{"lane":"A","return":"99%"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	with, err := Report(root, asOf)
	if err != nil || with != out {
		t.Errorf("report changed when a backtest directory exists (%v)", err)
	}
	if !strings.Contains(out, "take_profit") && !strings.Contains(out, "익절") {
		t.Errorf("golden report shows no exits — the golden would be vacuous")
	}
}

// TestReportAsOfPastLastStateNoVerdict 는 기준일이 마지막 상태보다 늦어도 판정 주수를 마지막 상태 날까지만 셈을 고정함 — 실행이 멎은 동안
// 「표본 8주」 판정이나 12주 「판정 불가」가 나지 않고, 상태 없는 꼬리는 0 이 아니라 「셀 수 없음」과 달력 공백으로 적힘.
func TestReportAsOfPastLastStateNoVerdict(t *testing.T) {
	start := "2027-01-04"
	root := closesState(t, start, 21, func(i int) [3]int {
		if i == 1 {
			return [3]int{20, 20, 20}
		}
		return [3]int{}
	})
	asOf := addDays(t, start, 91)
	out, err := Report(root, asOf)
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{"마지막 상태 " + addDays(t, start, 21) + " — 두 시장 중 이른 쪽, 3주)", "관측 3주 — 판정 시점(8주) 전이라 표만 냄",
		"상태 없는 거래일 KR 셀 수 없음(입력 거래일 목록이 기준일까지 안 닿음 — 마지막 신호 " + addDays(t, start, 21) + " 뒤 달력 70일)"} {
		if !strings.Contains(out, w) {
			t.Errorf("report lacks %q\n%s", w, out)
		}
	}
	for _, a := range []string{"방향성 판단", "판정 불가(청산 거래 부족)", "판정 보류"} {
		if strings.Contains(out, a) {
			t.Errorf("report past the last state has %q\n%s", a, out)
		}
	}
}

// TestReportPreliminaryLabel 는 4주 이상 8주 미만이면 리포트 첫머리(한계 앞)에 「예비」가 붙고, 3주 · 8주에는 없음을 리포트 출력으로 고정함.
func TestReportPreliminaryLabel(t *testing.T) {
	start := "2027-01-04"
	root := closesState(t, start, 56, func(int) [3]int { return [3]int{} })
	for _, c := range []struct {
		week int
		want bool
	}{{3, false}, {4, true}, {7, true}, {8, false}} {
		out, err := Report(root, addDays(t, start, 7*c.week))
		if err != nil {
			t.Fatal(err)
		}
		i, limits := strings.Index(out, "**예비**"), strings.Index(out, "## 한계")
		if got := i >= 0 && i < limits; got != c.want {
			t.Errorf("week %d: preliminary label before limits = %v, want %v", c.week, got, c.want)
		}
	}
}

// TestReportAsOfCutsLaterStages 는 기준일 뒤에 쓴 단계를 리포트가 읽지 않음을 고정함(표본 기간 · 기여 표).
func TestReportAsOfCutsLaterStages(t *testing.T) {
	start := "2027-01-04"
	root := closesState(t, start, 20, func(i int) [3]int {
		if i == 10 {
			return [3]int{1, 0, 0}
		}
		return [3]int{}
	})
	early, err := Report(root, addDays(t, start, 5))
	if err != nil {
		t.Fatal(err)
	}
	late, err := Report(root, addDays(t, start, 10))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(early, "표본 기간: KR "+start+" ~ "+addDays(t, start, 5)+" ") {
		t.Errorf("as-of day 5 report sample period does not end at day 5\n%s", early)
	}
	if row := "| A | KR | S0 |"; strings.Contains(early, row) || !strings.Contains(late, row) {
		t.Errorf("day-10 trade row %q: in day-5 report %v (want false), in day-10 report %v (want true)", row, strings.Contains(early, row), strings.Contains(late, row))
	}
}

// TestReportHeadCountsAndNoStateMarket 는 머리의 결측 · 판정 불가 수가 원장 기록에서 세어지고(0 고정이 아님), 상태가 없는 시장은
// 0 이 아니라 「기록 없음」으로 적힘을 고정함.
func TestReportHeadCountsAndNoStateMarket(t *testing.T) {
	start := "2027-01-04"
	d0, d1 := start, addDays(t, start, 1)
	root := t.TempDir()
	writeSynth(t, root, MarketKR, d0, StageFills, synthStage{events: []Event{
		{Account: AccountA, Market: MarketKR, Symbol: "X", Kind: EventExitUnavailable},
		{Account: AccountA, Market: MarketKR, Symbol: "X", Kind: EventHeld, Reason: ReasonMinuteUnavailable},
	}})
	writeSynth(t, root, MarketKR, d0, stageSignals, synthStage{})
	writeSynth(t, root, MarketKR, d1, StageFills, synthStage{in: StageInput{Fills: &MinuteFills{Stocks: map[string][]Bar{}}}, events: []Event{
		{Account: AccountA, Market: MarketKR, Symbol: "Y", Kind: EventExitUnavailable},
		{Account: AccountB, Market: MarketKR, Symbol: "Z", Kind: EventHeld, Reason: ReasonEntryMinuteMissing},
	}})
	writeSynth(t, root, MarketKR, d1, stageSignals, synthStage{})
	out, err := Report(root, d1)
	if err != nil {
		t.Fatal(err)
	}
	nr := "US " + reportNoRecord
	for _, w := range []string{
		"청산 판정 불가(exit_unavailable — 분봉 미수신 · 개장 분 미도달 등): KR 2일 · 종목 X, Y · " + nr,
		"1분봉 결측 일수(분봉 조회 실패 사유가 하나라도 있는 날): KR 1일 · " + nr,
		"진입 보류(entry_minute_missing): KR A 0 · B 1 · B-noavg 0 · " + nr,
		"달력 미수신으로 가격 판정 불가: KR 1일 · " + nr,
		"국면 쏠림(신호 단계 국면 일수): KR 공격 2일 · 중립 0일 · 방어 0일 · 판정 불가 0일 · " + nr,
		ReasonBelow20Above200 + " 판정일: US " + reportNoRecord,
		"지연 손절 0건 (KR 0 · " + nr + ")",
	} {
		if !strings.Contains(out, w) {
			t.Errorf("report lacks %q\n%s", w, out)
		}
	}
	if strings.Contains(out, "US 0") {
		t.Errorf("market without state printed as 0\n%s", out)
	}
}

// TestReportForwardReturnNeedsCurrentBar 는 신호 4주 수익이 목표일 이후 단계의 목표일 이하 마지막 거래일 봉으로만 계산됨을 고정함 —
// 종목이 입력에서 빠져 봉이 끊기면 예전 종가를 수익으로 적지 않고 「봉 없음」.
func TestReportForwardReturnNeedsCurrentBar(t *testing.T) {
	start := "2027-01-04"
	n := 36
	days := make([]string, n)
	for i := range days {
		days[i] = addDays(t, start, i)
	}
	specs := func(k int) []dspec {
		out := make([]dspec, k)
		for i := range out {
			out[i] = dspec{"110", "110", "110", "110", "1"}
		}
		return out
	}
	build := func(keep func(i int) int) string {
		root := t.TempDir()
		for i, d := range days {
			fills := synthStage{in: StageInput{Day: DayInput{TradingDays: days[:i+1]}}}
			if i == 1 {
				fills.trades = map[string][]Trade{AccountA: {buyTrade(MarketKR, "X", "1", "1")}}
			}
			writeSynth(t, root, MarketKR, d, StageFills, fills)
			k := keep(i)
			writeSynth(t, root, MarketKR, d, stageSignals, synthStage{in: StageInput{Day: DayInput{TradingDays: days[:i+1],
				Daily: map[string][]DailyBar{"X": dailyFor(t, MarketKR, days[:k], specs(k))}}}})
		}
		out, err := Report(root, days[n-1])
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	row := "| A | KR | X | " + days[1] + " (" + reportFillNoDisc + ") | 100 | " // W2b: 체결 단계 매매 표시(D10 71)
	if out := build(func(i int) int { return i + 1 }); !strings.Contains(out, row+"10.00% | 미도달 |") {
		t.Errorf("symbol kept in inputs: want 10.00%% at 4 weeks\n%s", out)
	}
	if out := build(func(i int) int { return min(i, 3) + 1 }); !strings.Contains(out, row+"봉 없음 | 미도달 |") {
		t.Errorf("symbol's bars stop after day 3: want 봉 없음, not a stale close\n%s", out)
	}
	// 종목이 뒤 단계 입력에서 아예 빠지면 목표일 전 단계(그 단계 거래일 목록으로는 「마지막 거래일 봉」)로 내려가지 않음.
	if out := build(func(i int) int {
		if i > 3 {
			return 0
		}
		return i + 1
	}); !strings.Contains(out, row+"봉 없음 | 미도달 |") {
		t.Errorf("symbol absent from inputs after day 3: want 봉 없음, not the day-3 close\n%s", out)
	}
}

// TestReportSeriesDefectsDoNotBreakReport 는 단계 계산이 견디는 봉 결함이 리포트를 깨지 않음을 고정함:
// 체결 단계의 덜 닫힌 D 봉은 해석 전에 버리고(신호 단계에서는 같은 봉이 오류), 보유가 끝난 종목의 결함 봉은 칸에 「봉 결함」.
func TestReportSeriesDefectsDoNotBreakReport(t *testing.T) {
	start := "2027-01-04"
	days := []string{start, addDays(t, start, 1)}
	bars := dailyFor(t, MarketKR, days, []dspec{{"100", "100", "100", "100", "1"}, {"100", "100", "100", "100", "1"}})
	for i := range bars {
		if strings.HasPrefix(bars[i].Timestamp, days[1]) {
			bars[i].Close = "깨짐"
		}
	}
	in := StageInput{Day: DayInput{Daily: map[string][]DailyBar{"X": bars}}}
	if s, err := seriesAt(MarketKR, loaded{ref: stageRef{day: days[1], stage: StageFills}, in: in}, "X"); err != nil || len(s) != 1 {
		t.Errorf("fills stage with a broken D bar = %d bars, %v; want the D-1 bar only, no error", len(s), err)
	}
	if _, err := seriesAt(MarketKR, loaded{ref: stageRef{day: days[1], stage: stageSignals}, in: in}, "X"); err == nil {
		t.Errorf("signals stage with a broken D bar parsed without error (control)")
	}
	n := 36
	all := make([]string, n)
	for i := range all {
		all[i] = addDays(t, start, i)
	}
	root := t.TempDir()
	for i, d := range all {
		fills := synthStage{in: StageInput{Day: DayInput{TradingDays: all[:i+1]}}}
		if i == 1 {
			fills.trades = map[string][]Trade{AccountA: {buyTrade(MarketKR, "X", "1", "1")}}
		}
		writeSynth(t, root, MarketKR, d, StageFills, fills)
		specs := make([]dspec, i+1)
		for k := range specs {
			specs[k] = dspec{"110", "110", "110", "110", "1"}
		}
		b := dailyFor(t, MarketKR, all[:i+1], specs)
		for k := range b {
			if strings.HasPrefix(b[k].Timestamp, all[29]) {
				b[k].Close = "깨짐"
			}
		}
		writeSynth(t, root, MarketKR, d, stageSignals, synthStage{in: StageInput{Day: DayInput{TradingDays: all[:i+1], Daily: map[string][]DailyBar{"X": b}}}})
	}
	out, err := Report(root, all[n-1])
	if err != nil {
		t.Fatalf("report failed on a defective bar of a no-longer-held symbol: %v", err)
	}
	if row := "| A | KR | X | " + all[1] + " (" + reportFillNoDisc + ") | 100 | 봉 결함 | 미도달 |"; !strings.Contains(out, row) { // W2b 표시
		t.Errorf("report lacks %q\n%s", row, out)
	}
}

// TestReportDivergenceUsesReasonAtBuy 는 「한 레인만 산 종목」의 상대 레인 신호 사유가 그 매수 주문을 낸 신호 단계의 것임을 고정함
// (뒤의 신호가 통과로 바뀌어도 갈린 시점의 사유를 적음).
func TestReportDivergenceUsesReasonAtBuy(t *testing.T) {
	start := "2027-01-04"
	d0, d1, d2 := start, addDays(t, start, 1), addDays(t, start, 2)
	root := t.TempDir()
	writeSynth(t, root, MarketKR, d0, StageFills, synthStage{})
	writeSynth(t, root, MarketKR, d0, stageSignals, synthStage{sigs: []CandidateSignal{{Lane: "A", Symbol: "X", Pass: true}, {Lane: "B", Symbol: "X", Reason: "debt_ratio_vs_industry"}}})
	// W 는 두 레인이 다 삼 — 어느 「만 산 종목」 줄에도 안 나와야 함.
	writeSynth(t, root, MarketKR, d1, StageFills, synthStage{trades: map[string][]Trade{
		AccountA: {buyTrade(MarketKR, "X", "1", "1"), buyTrade(MarketKR, "W", "1", "1")},
		AccountB: {buyTrade(MarketKR, "W", "1", "1")},
	}})
	writeSynth(t, root, MarketKR, d1, stageSignals, synthStage{sigs: []CandidateSignal{{Lane: "B", Symbol: "X", Pass: true}}})
	writeSynth(t, root, MarketKR, d2, StageFills, synthStage{})
	writeSynth(t, root, MarketKR, d2, stageSignals, synthStage{})
	out, err := Report(root, d2)
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{"- A 만 산 종목: X(B 신호: debt_ratio_vs_industry · " + reportFillNoDisc + ")\n", "- B 만 산 종목: 없음\n"} { // W2b 표시
		if !strings.Contains(out, w) {
			t.Errorf("report lacks %q\n%s", w, out)
		}
	}
}

// TestReportVerdictWaitsForLaggingMarket 는 한 시장이 뒤처지면 판정 주수를 그 시장의 마지막 날까지만 셈을 고정함 — 나중에 그 시장의
// 빈 날이 메워져 판정 시점의 청산 수가 바뀌는 판정을 미리 내지 않음(D9 「판정 시점과 그때의 N 을 그대로 인용」).
func TestReportVerdictWaitsForLaggingMarket(t *testing.T) {
	start := "2027-01-04"
	root := closesState(t, start, 60, func(i int) [3]int {
		if i == 1 {
			return [3]int{20, 20, 20}
		}
		return [3]int{}
	})
	for i := 0; i <= 30; i++ {
		d := addDays(t, start, i)
		writeSynth(t, root, MarketUS, d, StageFills, synthStage{})
		writeSynth(t, root, MarketUS, d, stageSignals, synthStage{})
	}
	out, err := Report(root, addDays(t, start, 60))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "마지막 상태 "+addDays(t, start, 30)+" — 두 시장 중 이른 쪽, 4주)") || strings.Contains(out, "방향성 판단") {
		t.Errorf("verdict issued while US lags at day 30\n%s", out)
	}
}

// TestReportPerMarketCountsAndFlags 는 머리 · 본문의 수가 시장 · 날 · 플래그 값 그대로 세어짐을 고정함: 지연 손절의 시장 귀속,
// 한 날 두 종목의 청산 판정 불가는 1일, US 갭 판정 불가 일수, Form 4 는 클러스터 참만, 실적 추정 오류는 참만.
func TestReportPerMarketCountsAndFlags(t *testing.T) {
	start := "2027-01-04"
	d0, d1 := start, addDays(t, start, 1)
	root := t.TempDir()
	delayed := func(m Market, sym string) Trade {
		tr := sellTrade(m, sym, "0")
		tr.Reason = TradeReasonDelayedStop
		return tr
	}
	yes, no := true, false
	writeSynth(t, root, MarketKR, d0, StageFills, synthStage{trades: map[string][]Trade{AccountA: {delayed(MarketKR, "K")}}, events: []Event{
		{Account: AccountA, Market: MarketKR, Symbol: "X", Kind: EventExitUnavailable},
		{Account: AccountB, Market: MarketKR, Symbol: "Y", Kind: EventExitUnavailable},
		{Account: AccountA, Market: MarketKR, Symbol: "X", Kind: EventMinuteInvalid},
	}})
	writeSynth(t, root, MarketKR, d0, stageSignals, synthStage{})
	writeSynth(t, root, MarketKR, d1, StageFills, synthStage{})
	// 보유 X 는 d0 봉만(d1 신호 단계에서 묵은 가격), 보유 Z 는 d1 봉까지 — 묵은 평가는 X 하나.
	held := NewLedger()
	for k := range held.Accounts {
		if held.Accounts[k].ID == AccountA {
			held.Accounts[k].Positions = []Position{
				{Market: MarketKR, Symbol: "X", Qty: "1", AvgPrice: "100", Invested: "100", EntryDate: d0},
				{Market: MarketKR, Symbol: "Z", Qty: "1", AvgPrice: "100", Invested: "100", EntryDate: d0},
			}
		}
	}
	bar := dspec{"100", "100", "100", "100", "1"}
	writeSynth(t, root, MarketKR, d1, stageSignals, synthStage{ledger: &held, in: StageInput{Day: DayInput{TradingDays: []string{d0, d1}, Daily: map[string][]DailyBar{
		"X": dailyFor(t, MarketKR, []string{d0}, []dspec{bar}),
		"Z": dailyFor(t, MarketKR, []string{d0, d1}, []dspec{bar, bar}),
	}}}})
	us := StageInput{
		Form4: []Form4Result{
			{Symbol: "AAA", Status: "ok", Cluster: &yes, Reporters: []string{"r1", "r2"}, WindowStart: d0, WindowEnd: d1},
			{Symbol: "BBB", Status: "ok", Cluster: &no, Reporters: []string{"r3"}, WindowStart: d0, WindowEnd: d1},
		},
		Earnings: []EarnRecord{{Symbol: "AAA", Quarter: "2026Q4", EstimateError: &yes}, {Symbol: "BBB", Quarter: "2026Q4", EstimateError: &no}},
	}
	// US 체결 단계는 지수 분봉 없이 씀(writeSynth 기본) — 갭 프록시는 날마다 판정 불가.
	writeSynth(t, root, MarketUS, d0, StageFills, synthStage{in: us, trades: map[string][]Trade{AccountA: {delayed(MarketUS, "U1"), delayed(MarketUS, "U2")}}})
	// 실적 추정 구간 미보유 사유는 레인 A 신호만 셈 — 같은 사유를 단 레인 B 신호는 빼야 함.
	writeSynth(t, root, MarketUS, d0, stageSignals, synthStage{sigs: []CandidateSignal{
		{Lane: "A", Symbol: "AAA", Reason: EarnNotHeldWindow},
		{Lane: "B", Symbol: "BBB", Reason: EarnNotHeldWindow},
	}})
	writeSynth(t, root, MarketUS, d1, StageFills, synthStage{})
	writeSynth(t, root, MarketUS, d1, stageSignals, synthStage{})
	out, err := Report(root, d1)
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{
		"지연 손절 3건 (KR 1 · US 2)",
		"결함 봉(bar_malformed — 기록 코드 minute_invalid, 시장 · 날 · 종목마다 한 번): KR 봉 0 · 종목 X · 셈 불가 1건 · US 봉 0 · 종목 없음 · ",
		"묵은 평가 가격(그날 일봉 없이 이전 종가로 평가한 보유 종목): KR 종목 1 · 계좌·종목·날 1건",
		"청산 판정 불가(exit_unavailable — 분봉 미수신 · 개장 분 미도달 등): KR 1일 · 종목 X, Y",
		"· 판정 불가 2일",
		"- AAA (창 " + d0 + " ~ " + d1 + ", 보고자 2명)",
		"US 실적 구간: 추정 오류 1건 · 미보유 사유: 실적 추정 구간 1건",
	} {
		if !strings.Contains(out, w) {
			t.Errorf("report lacks %q\n%s", w, out)
		}
	}
	if strings.Contains(out, "- BBB (창") {
		t.Errorf("Form 4 row for a non-cluster result\n%s", out)
	}
}

// TestReportAccountArithmetic 는 계좌 표의 수익률 분모가 시드이고, B − B-noavg 차이의 부호가 B 기준(양 · 음 둘 다)이며,
// 종목 기여에 배당 현금이 들어감을 고정함.
func TestReportAccountArithmetic(t *testing.T) {
	start := "2027-01-04"
	for _, c := range []struct {
		name  string
		cash  map[string]string
		wants []string
	}{
		{"B ahead of B-noavg", map[string]string{AccountA: "3600000", AccountB: "3300000", AccountBNoAvg: "3000000"}, []string{
			"| A | 3,600,000 | 20.00% |",
			"| B | 3,300,000 | 10.00% |",
			"- 총자산 차이 300,000원 · 수익률 차이 10.00%p",
			"| B | KR | D | 500 |",
		}},
		{"B behind B-noavg", map[string]string{AccountA: "3000000", AccountB: "2700000", AccountBNoAvg: "3000000"}, []string{
			"| B | 2,700,000 | -10.00% |",
			"- 총자산 차이 -300,000원 · 수익률 차이 -10.00%p",
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			l := NewLedger()
			for k := range l.Accounts {
				l.Accounts[k].Cash[MarketKR] = c.cash[l.Accounts[k].ID]
			}
			writeSynth(t, root, MarketKR, start, StageFills, synthStage{events: []Event{{Account: AccountB, Market: MarketKR, Symbol: "D", Kind: EventDividend, Detail: "500"}}})
			writeSynth(t, root, MarketKR, start, stageSignals, synthStage{ledger: &l})
			out, err := Report(root, start)
			if err != nil {
				t.Fatal(err)
			}
			for _, w := range c.wants {
				if !strings.Contains(out, w) {
					t.Errorf("report lacks %q\n%s", w, out)
				}
			}
		})
	}
}
