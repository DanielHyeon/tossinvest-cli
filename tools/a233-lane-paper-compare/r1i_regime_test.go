package main

// r1i_regime_test.go 는 외부 리뷰 셋째 묶음 지적 1 의 국면 가드 시험임(사람 회신 2026-12-17 둘째 1 · 2):
// 국면이 읽는 200봉 안의 가운데 구멍 → index_bar_missing, 고가 < 저가 · 고저 결측 봉 → index_bar_malformed(글자 그대로 단언),
// 판정 순서(기존 두 판정 먼저) · 경계(창 밖 · 마지막 봉 뒤 · 고가 = 저가), 판정 불가 목록 한 곳, 「매수 금지」(새 매수 0 · 감축 0 · 손절은 그대로).

import (
	"strings"
	"testing"
)

// r1iIndex 는 days 전부에 봉이 있는 오르는 지수(고가 = 저가 = 종가 — 정상)와, 날짜로 봉을 고치거나 빼는 손잡이를 줌.
type r1iIndex struct {
	t    *testing.T
	m    Market
	bars []DailyBar
}

func newR1iIndex(t *testing.T, m Market, days []string) *r1iIndex {
	return &r1iIndex{t: t, m: m, bars: dailyFor(t, m, days, risingIndex(len(days)))}
}

func (x *r1iIndex) at(day string) int {
	x.t.Helper()
	for i, b := range x.bars {
		if d, err := dailyDate(markets[x.m], b.Timestamp); err == nil && d == day {
			return i
		}
	}
	x.t.Fatalf("no index bar on %s", day)
	return -1
}

func (x *r1iIndex) set(day, high, low string) *r1iIndex {
	i := x.at(day)
	x.bars[i].High, x.bars[i].Low = high, low
	return x
}

func (x *r1iIndex) drop(day string) *r1iIndex {
	i := x.at(day)
	x.bars = append(x.bars[:i:i], x.bars[i+1:]...)
	return x
}

// TestR1iRegimeIndexGuard 는 RegimeAt 의 새 판정 둘의 글자 · 날짜 칸 · 경계 · 순서를 고정함.
func TestR1iRegimeIndexGuard(t *testing.T) {
	days := tradingDays(t, "2025-01-01", 260)
	asOf := days[259]
	win0 := days[60] // asOf 이하 마지막 200봉의 가장 오래된 봉(봉이 다 있을 때)
	idx := func() *r1iIndex { return newR1iIndex(t, MarketKR, days) }
	for _, c := range []struct {
		name               string
		bars               *r1iIndex
		td                 []string
		code               string
		malformed, missing string
	}{
		{"clean", idx(), days, "", "", ""},
		{"high = low is not a defect", idx().set(days[200], "2140", "2140"), days, "", "", ""},
		{"high < low", idx().set(days[200], "2139", "2141"), days, "index_bar_malformed", days[200], ""},
		{"high empty", idx().set(days[201], "", "2141"), days, "index_bar_malformed", days[201], ""},
		{"low not a decimal", idx().set(days[202], "2142", "x"), days, "index_bar_malformed", days[202], ""},
		{"high zero", idx().set(days[203], "0", "0"), days, "index_bar_malformed", days[203], ""},
		{"malformed oldest bar in the window", idx().set(win0, "1", "2"), days, "index_bar_malformed", win0, ""},
		{"malformed bar just outside the window", idx().set(days[59], "1", "2"), days, "", "", ""},
		{"malformed last bar", idx().set(asOf, "1", "2"), days, "index_bar_malformed", asOf, ""},
		// r1j(D10 137 (다) · (바)): 가운데 구멍은 k 로 셈(k = 1 → 판정됨, 날짜는 기록에 남음) — index_bar_missing 은 마지막 봉 바로 앞 영업일 구멍만.
		{"hole in the middle", idx().drop(days[200]), days, "", "", days[200]},
		{"hole right after the oldest bar", idx().drop(days[60]), days, "", "", days[60]},
		{"hole right before the last bar", idx().drop(days[258]), days, "index_bar_missing", "", days[258]},
		{"no bar on the day before the oldest (outside the window)", idx().drop(days[58]), days, "", "", ""},
		{"day off (not a trading day) is not a hole", idx().drop(days[200]), append(append([]string{}, days[:200]...), days[201:]...), "", "", ""},
		{"one day after the last bar is the stale rule, not a hole", idx().drop(asOf), days, "", "", ""},
		{"two holes · two malformed — both dates, malformed wins", idx().drop(days[150]).drop(days[151]).set(days[100], "1", "2").set(days[220], "", ""), days,
			"index_bar_malformed", days[100] + " " + days[220], days[150] + " " + days[151]},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, err := RegimeAt(MarketKR, c.bars.bars, asOf, c.td, "", nil)
			if err != nil {
				t.Fatal(err)
			}
			if got.Code != c.code || got.Reason != c.code || got.IndexBarMalformed != c.malformed || got.IndexBarMissing != c.missing {
				t.Errorf("RegimeAt = code %q reason %q malformed %q missing %q, want %q · %q · %q", got.Code, got.Reason, got.IndexBarMalformed, got.IndexBarMissing, c.code, c.malformed, c.missing)
			}
			if c.code != "" && got.Regime != RegimeDefense {
				t.Errorf("unjudged regime %q, want defense", got.Regime)
			}
			if c.code == "" && got.Regime == RegimeDefense {
				t.Errorf("judged regime is defense — the rising index should judge offense")
			}
		})
	}
	// 순서: 기존 두 판정이 먼저(봉 < 200 · 낡음) — 결함 봉이 있어도 그 글자.
	short := tradingDays(t, "2025-01-01", 150)
	if got, err := RegimeAt(MarketKR, newR1iIndex(t, MarketKR, short).set(short[100], "1", "2").bars, short[149], short, "", nil); err != nil || got.Code != ReasonMA200Unavailable || got.IndexBarMalformed != "" {
		t.Errorf("199 bars + malformed = %+v, %v; want ma200_unavailable first", got, err)
	}
	stale := newR1iIndex(t, MarketKR, days).set(days[200], "1", "2").drop(days[259]).drop(days[258])
	if got, err := RegimeAt(MarketKR, stale.bars, asOf, days, "", nil); err != nil || got.Code != ReasonRegimeBarStale || got.IndexBarMalformed != "" {
		t.Errorf("stale + malformed = %+v, %v; want regime_bar_stale first", got, err)
	}
	r1i7FutureBarsIgnored(t)
}

// TestR1iUnjudgedCodesOneList 는 판정 불가 목록 한 곳(regimeUnjudged)의 원소를 고정하고, newDayCtx 가 새 코드를 판정 불가(악화 아님)로 봄을 고정함.
func TestR1iUnjudgedCodesOneList(t *testing.T) {
	for code, want := range map[string]bool{"ma200_unavailable": true, "regime_bar_stale": true, "index_bar_missing": true, "index_bar_malformed": true,
		"": false, CodeBelow20Above200: false, "regime_unavailable": false} {
		if regimeUnjudged(code) != want {
			t.Errorf("regimeUnjudged(%q) = %t, want %t", code, !want, want)
		}
	}
	days := tradingDays(t, "2025-01-01", 260)
	// 구멍은 마지막 봉 바로 앞 영업일(days[258]) — r1j 부터 가운데 구멍은 k 로 세어 판정됨(D10 137 (다)).
	for _, ix := range []*r1iIndex{newR1iIndex(t, MarketKR, days).drop(days[258]), newR1iIndex(t, MarketKR, days).set(days[200], "1", "2")} {
		c, err := newDayCtx(DayInput{Market: MarketKR, Date: days[259], TradingDays: days, IndexDaily: ix.bars, Daily: map[string][]DailyBar{}}, RegimeResult{Regime: RegimeOffense})
		if err != nil {
			t.Fatal(err)
		}
		if !c.unjudged || c.worsened {
			t.Errorf("%s: unjudged %t worsened %t, want unjudged and not worsened", c.regime.Code, c.unjudged, c.worsened)
		}
	}
}

// TestR1iIndexDefectBlocksBuys 는 「판정 불가 = 매수 금지」 를 직접 단언함(사람 「모르면 안 산다」): 같은 시나리오에서 지수 봉만 깨끗하면
// 계좌 A(KR · US) 새 진입 주문이 나오고 계좌 B 도 새 레그 주문이 나오는데(대조 — 가드를 지우면 이 매수가 나옴), 구멍 · 결함 봉이면 새 매수 0 ·
// 감축 매도 0(악화로 세지 않음) · B 는 regime_unavailable 기록.
func TestR1iIndexDefectBlocksBuys(t *testing.T) {
	days := tradingDays(t, "2025-01-01", 300)
	d := days[299]
	for _, m := range []Market{MarketKR, MarketUS} {
		for _, c := range []struct {
			name string
			ix   func() *r1iIndex
			code string
		}{
			{"clean (control)", func() *r1iIndex { return newR1iIndex(t, m, days) }, ""},
			// 구멍은 마지막 봉 바로 앞 영업일(days[298]) — r1j 부터 가운데 구멍은 k 로 세어 판정됨(D10 137 (다)).
			{"hole", func() *r1iIndex { return newR1iIndex(t, m, days).drop(days[298]) }, ReasonIndexBarMissing},
			{"malformed", func() *r1iIndex { return newR1iIndex(t, m, days).set(days[250], "1", "2") }, ReasonIndexBarMalformed},
		} {
			t.Run(string(m)+" "+c.name, func(t *testing.T) {
				sc := scenario{m: m, days: days, index: c.ix().bars, daily: map[string][]DailyBar{
					"P": dailyFor(t, m, days, laneAPullback(300)),
					"N": dailyFor(t, m, days, laneBBase(300)),
				}}
				var cb []CandidateB
				if m == MarketKR {
					cb = []CandidateB{candB("N", "0.9")}
				}
				ctx, err := newDayCtx(sc.input(d, []CandidateA{candA("P")}, cb), RegimeResult{Regime: RegimeOffense})
				if err != nil {
					t.Fatal(err)
				}
				if ctx.regime.Code != c.code {
					t.Fatalf("regime %+v, want code %q", ctx.regime, c.code)
				}
				// 계좌 A — 빈 계좌의 새 진입, 그리고 방어 상한을 넘게 든 계좌(악화로 셌다면 감축 매도).
				a := NewLedger().Accounts[0]
				alog := DayLog{Trades: map[string][]Trade{}}
				if err := a.laneASignals(ctx, evalLaneA(ctx), &alog); err != nil {
					t.Fatal(err)
				}
				held := NewLedger().Accounts[0]
				held.Cash[m] = "100000"
				held.Positions = []Position{withStopPct(Position{Market: m, Symbol: "P", Sector: "C27", Qty: "1000", AvgPrice: "1270.0000", Invested: "0", LastBuyPrice: "1270", LastBuyQty: "1000", Tranche: 1}, 12)}
				hlog := DayLog{Trades: map[string][]Trade{}}
				if err := held.laneASignals(ctx, evalLaneA(ctx), &hlog); err != nil {
					t.Fatal(err)
				}
				if n := len(eventsOf([]DayLog{hlog}, EventRegimeReduce)); n != 0 {
					t.Errorf("regime_reduce %d, want 0 (offense → this day is not a worsening)", n)
				}
				if c.code == "" {
					if len(a.Orders) == 0 {
						t.Fatalf("control: no lane A entry on a judged day — the fixture does not buy, the guard test would be vacuous")
					}
				} else if len(a.Orders) != 0 || len(alog.Events) != 1 || alog.Events[0].Reason != "regime_unavailable" {
					t.Errorf("lane A on %s: orders %+v events %+v, want none + regime_unavailable", c.code, a.Orders, alog.Events)
				}
				if m != MarketKR {
					return
				}
				b := NewLedger().Accounts[1]
				blog := DayLog{Trades: map[string][]Trade{}}
				if err := b.laneBSignals(ctx, evalLaneB(ctx), &blog); err != nil {
					t.Fatal(err)
				}
				if c.code == "" {
					if len(b.Orders) == 0 {
						t.Fatalf("control: no lane B entry on a judged day")
					}
				} else if len(b.Orders) != 0 || len(blog.Events) != 1 || blog.Events[0].Reason != "regime_unavailable" {
					t.Errorf("lane B on %s: orders %+v events %+v, want none + regime_unavailable", c.code, b.Orders, blog.Events)
				}
			})
		}
	}
}

// TestR1iStopStillFiresAfterIndexDefectDay 는 전날 국면이 index_bar_missing · index_bar_malformed 여도 보유 종목 손절이 그대로 나감을 고정함
// (판정 불가는 새 매수만 막음 — 손절 · 익절은 국면 코드를 보지 않음).
func TestR1iStopStillFiresAfterIndexDefectDay(t *testing.T) {
	for _, code := range []string{"", ReasonIndexBarMissing, ReasonIndexBarMalformed} {
		b := newFillBench(t)
		b.l.Progress[MarketKR] = MarketProgress{Date: b.days[0], Stage: StageDone, Regime: RegimeResult{Regime: RegimeDefense, Code: code}, LastJudged: RegimeResult{Regime: RegimeOffense}}
		b.stock("S", "1000", "1000", map[string]Bar{"10:00": {Open: "1000", High: "1000", Low: "700", Close: "720", Volume: "100"}})
		b.l.Accounts[1].Positions = []Position{bPosition("S", "100", "1000.0000")}
		_, log := b.run()
		got := kinds(log.Trades[AccountB])
		if len(got) != 1 || !strings.Contains(got[0], TradeStop) {
			t.Errorf("prev regime code %q: B trades %v, want one stop", code, got)
		}
	}
}

// TestR1iIndexDefectReportLine 은 지수 봉 결손 줄(0 이어도 냄)과, 새 두 코드가 머리의 국면 판정 불가 일수 · 연속 경고에도 들어감을 고정함(판정 불가 목록 한 곳).
func TestR1iIndexDefectReportLine(t *testing.T) {
	days := []string{"2027-01-04", "2027-01-05", "2027-01-06", "2027-01-07", "2027-01-08"}
	miss := &RegimeResult{Regime: RegimeDefense, Code: ReasonIndexBarMissing}
	bad := &RegimeResult{Regime: RegimeDefense, Code: ReasonIndexBarMalformed}
	judged := &RegimeResult{Regime: RegimeOffense}
	const pre = "- 지수 봉 결손으로 국면 판정 불가(매수 금지 — 신호 단계 일수): "
	const tail = " · US 이 기간 기록 없음 (휴장일은 거래일 목록에 없어 세지 않음 — 휴장과 다른 코드)\n"
	cases := []struct {
		name, line, streak, count string
		seq                       []*RegimeResult
	}{
		{"none", "KR index_bar_missing 0일 · index_bar_malformed 0일", "", "KR 0일 · ", []*RegimeResult{judged, judged, judged, judged, judged}},
		{"both codes", "KR index_bar_missing 2일(2027-01-04, 2027-01-06) · index_bar_malformed 1일(2027-01-05)",
			"\n  - KR 2027-01-04 · 2027-01-05 · 2027-01-06 · 사유 index_bar_missing, index_bar_malformed\n", "KR 3일 · ", []*RegimeResult{miss, bad, miss, judged, judged}},
	}
	for _, cs := range cases {
		root := t.TempDir()
		for i, d := range days {
			writeSynth(t, root, MarketKR, d, StageFills, synthStage{})
			writeSynth(t, root, MarketKR, d, stageSignals, synthStage{regime: cs.seq[i]})
		}
		head, _ := w3cbReport(t, root, days[len(days)-1])
		if !strings.Contains(head, pre+cs.line+tail) {
			t.Errorf("%s: head\n%s\nwant line %q", cs.name, head, pre+cs.line+tail)
		}
		// 머리 「국면 판정 불가(데이터 결손)」 일수도 같은 목록으로 셈(변이 R19 생존 — 이 단언 전에는 머리 셈이 옛 두 글자여도 통과했음).
		if want := "국면 판정 불가(데이터 결손) " + cs.count; !strings.Contains(head, want) {
			t.Errorf("%s: head\n%s\nwant %q", cs.name, head, want)
		}
		if has := strings.Contains(head, "국면 판정 불가 연속"); has != (cs.streak != "") || cs.streak != "" && !strings.Contains(head, cs.streak) {
			t.Errorf("%s: head\n%s\nwant streak %q", cs.name, head, cs.streak)
		}
	}
}
