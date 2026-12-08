package main

// laneb_w3a_test.go 는 W3a(tasks 3.16 (c))를 고정함: laneBCheck 판정 순서(가격 먼저 — 사람 결정 D10 70) · 레인 B 가격 선판정 ·
// CandidateB 공시 결측 표지(D10 71 · 72) · 보유 종목 쪽 불변. 실호출 0 — 입력은 코드로 만든 일봉뿐.

import (
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// laneBPriceRows 는 가격만으로 정해지는 레인 B 사유마다 그 사유에 걸리는 laneBWorld 종목임(seriesAt 셋 + laneBChart 넷).
// 완전성은 TestLaneBPriceReasonsCensus 가 두 함수의 AST 에서 센 사유 집합과 대조함.
var laneBPriceRows = []struct{ sym, reason string }{
	{"BAD", "daily_invalid"}, {"GONE", "daily_missing"}, {"STALE", "daily_bar_missing"},
	{"SHORT", "history_short"}, {"RATIO", "chart_range_ratio"}, {"SIDE", "chart_not_sideways"}, {"ABOVE", "chart_above_mid"},
}

func laneBPriceReasonSet() []string {
	var out []string
	for _, r := range laneBPriceRows {
		out = append(out, r.reason)
	}
	return out
}

// laneBWorld 는 KR 신호 단계 입력임(300 거래일, 오르는 지수): 차트 통과 OK · OK2 와 가격 사유마다 하나씩 걸리는 종목들. 후보는 비어 있음.
func laneBWorld(t *testing.T) DayInput {
	t.Helper()
	days := tradingDays(t, "2025-01-01", 300)
	with := func(edit func(s []dspec)) []dspec {
		s := laneBBase(300)
		edit(s)
		return s
	}
	daily := map[string][]DailyBar{
		"OK":  dailyFor(t, MarketKR, days, laneBBase(300)),
		"OK2": dailyFor(t, MarketKR, days, laneBBase(300)),
		// 앞 100봉 1970 → 주봉 최고 ÷ 최저 1970 ÷ 990 ≈ 1.99 < 2
		"RATIO": dailyFor(t, MarketKR, days, with(func(s []dspec) {
			for i := 0; i < 100; i++ {
				s[i] = dspec{"1970", "1970", "1970", "1970", "1000"}
			}
		})),
		// 끝에서 50~46번째 봉(한 주) 종가 1313.6 → 26주 종가 범위 25.1%
		"SIDE": dailyFor(t, MarketKR, days, with(func(s []dspec) {
			for i := 250; i < 255; i++ {
				s[i] = dspec{"1313.6", "1313.6", "1313.6", "1313.6", "1000"}
			}
		})),
		// 마지막 종가 1051 > 26주 중앙 1050.5
		"ABOVE": dailyFor(t, MarketKR, days, with(func(s []dspec) { s[299] = dspec{"1051", "1060", "990", "1051", "1000"} })),
		"SHORT": dailyFor(t, MarketKR, days[100:], laneBBase(300)[100:]), // 200봉 = 40주 < 52주
		"STALE": dailyFor(t, MarketKR, days[:299], laneBBase(300)[:299]), // 마지막 봉이 D 전날
	}
	bad := dailyFor(t, MarketKR, days, laneBBase(300))
	bad[0].Close = "not-a-number" // 최신 봉 해석 실패(보유 · 대기 주문 없음 → c.invalid)
	daily["BAD"] = bad
	return DayInput{Market: MarketKR, Date: days[299], TradingDays: days, IndexDaily: dailyFor(t, MarketKR, days, risingIndex(300)), Daily: daily}
}

// TestLaneBPriceReasonsCensus 는 laneBPriceRows 가 가격 사유 전부를 덮음을 고정함 — 사유 집합을 손으로 고르지 않고
// laneBChart(laneb.go) · (*dayCtx).seriesAt(account_day.go)의 return 문자열 리터럴을 AST 로 세어 대조함(새 가격 사유가 생기면 이 시험이 깨짐).
func TestLaneBPriceReasonsCensus(t *testing.T) {
	got := map[string]bool{}
	for file, fn := range map[string]string{"laneb.go": "laneBChart", "account_day.go": "seriesAt"} {
		f, err := parser.ParseFile(token.NewFileSet(), file, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, d := range f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Name.Name != fn {
				continue
			}
			found = true
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				if r, ok := n.(*ast.ReturnStmt); ok {
					for _, e := range r.Results {
						if bl, ok := e.(*ast.BasicLit); ok && bl.Kind == token.STRING {
							if s, _ := strconv.Unquote(bl.Value); s != "" {
								got[s] = true
							}
						}
					}
				}
				return true
			})
		}
		if !found {
			t.Fatalf("%s not found in %s — census is vacuous", fn, file)
		}
	}
	want := laneBPriceReasonSet()
	var gotList []string
	for s := range got {
		gotList = append(gotList, s)
	}
	slices.Sort(gotList)
	slices.Sort(want)
	if !slices.Equal(gotList, want) {
		t.Fatalf("price reasons in code %v, test rows cover %v", gotList, want)
	}
}

// TestLaneBPriceScreenEquivalence 는 선판정 탈락 ⟺ 공시 필드가 nil 인 그 후보를 laneBCheck 가 가격 사유로 거절(같은 사유),
// 선판정 통과 ⟹ 공시 nil 이면 input_missing 임을 고정함(design D12 추가 「가격 선판정의 사유」). 가격 사유 종류마다 한 후보 · 통과 쪽도 있음을 함께 봄.
// laneBPriceScreen 의 생산 호출자는 아직 0(W3b 공시 조립기가 부를 자리).
func TestLaneBPriceScreenEquivalence(t *testing.T) {
	in := laneBWorld(t)
	c := ctxFor(t, in)
	seen := map[string]bool{}
	for _, sym := range []string{"OK", "OK2", "BAD", "GONE", "STALE", "SHORT", "RATIO", "SIDE", "ABOVE"} {
		screen := laneBPriceScreen(c, sym)
		full := laneBCheck(c, CandidateB{Symbol: sym}, &CandidateSignal{})
		switch {
		case screen != "" && (screen != full || !slices.Contains(laneBPriceReasonSet(), full)):
			t.Errorf("%s: screened %q but laneBCheck(nil disclosure) = %q", sym, screen, full)
		case screen == "" && full != "input_missing":
			t.Errorf("%s: passed the screen but laneBCheck(nil disclosure) = %q, want input_missing", sym, full)
		}
		seen[full] = true
	}
	for _, r := range append(laneBPriceReasonSet(), "input_missing") {
		if !seen[r] {
			t.Errorf("no candidate exercised %q — the equivalence would be vacuous there", r)
		}
	}
}

// signalPhaseKR 는 체결 단계를 마친 빈 원장에서 in 의 신호 단계를 돌림.
func signalPhaseKR(t *testing.T, in DayInput) (Ledger, DayLog) {
	t.Helper()
	prev := NewLedger()
	prev.Progress[MarketKR] = MarketProgress{Date: in.Date, Stage: StageFills}
	l, log, err := SignalPhase(prev, in)
	if err != nil {
		t.Fatal(err)
	}
	return l, log
}

func ordersFor(l Ledger, sym string) (all, of int) {
	for _, a := range l.Accounts {
		for _, o := range a.Orders {
			all++
			if o.Symbol == sym {
				of++
			}
		}
	}
	return all, of
}

// TestLaneBPriceReasonWinsWithoutChangingTrades 는 사람 조건 ①(D10 70): 가격 조건과 공시 결측에 둘 다 걸리는 후보가 든 하루를 계좌까지 돌려,
// 그 후보가 있을 때와 없을 때 원장 · 체결 · 사건이 같고(그 후보 매수 0) 사유가 가격 사유임을 가격 사유 종류마다 고정함.
// 공시 결측 표지가 붙은 변형(D10 71 · 72 표지 셋)도 — 표지가 있어도 가격 사유가 앞섬. 통과 후보(OK)가 함께 있어 주문이 실제로 생김(같음 비교가 빈 원장끼리가 아니게).
func TestLaneBPriceReasonWinsWithoutChangingTrades(t *testing.T) {
	for _, row := range laneBPriceRows {
		for _, gap := range append([]string{""}, disclosureGapReasons...) {
			base := laneBWorld(t)
			base.CandidatesB = []CandidateB{candB("OK", "0.9")}
			with := base
			with.CandidatesB = []CandidateB{candB("OK", "0.9"), {Symbol: row.sym, MarketCap: sPtr("1000000000"), DisclosureGap: gap}} // 공시 필드 nil
			l0, log0 := signalPhaseKR(t, base)
			l1, log1 := signalPhaseKR(t, with)
			if jsonOf(t, l0) != jsonOf(t, l1) || jsonOf(t, log0.Trades) != jsonOf(t, log1.Trades) || jsonOf(t, log0.Events) != jsonOf(t, log1.Events) {
				t.Errorf("%s gap %q: ledger · trades · events differ with the doubly-failing candidate present", row.sym, gap)
			}
			if all, of := ordersFor(l1, row.sym); all == 0 || of != 0 {
				t.Errorf("%s gap %q: orders all %d, for the candidate %d — want >0 and 0", row.sym, gap, all, of)
			}
			if s := sigOf(t, log1.Signals, row.sym); s.Reason != row.reason || s.Pass {
				t.Errorf("%s gap %q: reason %q pass %v, want price reason %q", row.sym, gap, s.Reason, s.Pass, row.reason)
			}
		}
	}
}

// TestLaneBPriceReasonKeepsSideFields 는 공시 입력이 다 있는 후보가 가격에 걸릴 때 사유만 가격 사유로 바뀌고 신호 기록의 부가 필드
// (upside · ready · 시총 · 상승여력 · 업종)는 순서 변경 전과 같음을 고정함(D10 70 Manager 기본값). 순서 변경 전에는 공시 검사가 가격보다 먼저라
// 부가 필드가 가격과 무관했음 — 그래서 「가격 통과 종목(OK)에 같은 공시 입력」 의 부가 필드와 같아야 하고, OK 의 사유가 그때의 공시 사유임.
func TestLaneBPriceReasonKeepsSideFields(t *testing.T) {
	variants := []struct {
		name, discReason string
		ready            bool
		cand             func(sym string) CandidateB
	}{
		{"disclosure pass", "", false, func(s string) CandidateB { return candB(s, "0.9") }},
		{"upside 40% ready", "upside_below_50", true, func(s string) CandidateB { return candB(s, "0.4") }},
		{"upside 20%", "upside_below_50", false, func(s string) CandidateB { return candB(s, "0.2") }},
		{"logic stop", "logic_stop", false, func(s string) CandidateB { c := candB(s, "0.9"); c.LogicStop = sPtr("convertible_bond"); return c }},
		{"filter failed", "filter_failed", false, func(s string) CandidateB { c := candB(s, "0.4"); c.FilterPass = bPtr(false); return c }},
		{"input invalid", "input_invalid", false, func(s string) CandidateB { c := candB(s, "0.9"); c.Upside = sPtr("x"); return c }},
		{"input missing", "input_missing", false, func(s string) CandidateB { c := candB(s, "0.9"); c.FilterPass = nil; return c }},
	}
	in := laneBWorld(t)
	c := ctxFor(t, in)
	rat := func(sig CandidateSignal) string {
		r := func(x interface{ RatString() string }) string { return x.RatString() }
		out := "mcap=<nil>"
		if sig.mcap != nil {
			out = "mcap=" + r(sig.mcap)
		}
		if sig.upside != nil {
			out += " upside=" + r(sig.upside)
		}
		return out + " sector=" + sig.sector
	}
	for _, v := range variants {
		var ok CandidateSignal
		if why := laneBCheck(c, v.cand("OK"), &ok); why != v.discReason || ok.Ready != v.ready {
			t.Fatalf("%s control OK: reason %q ready %v, want %q %v", v.name, why, ok.Ready, v.discReason, v.ready)
		}
		for _, row := range laneBPriceRows {
			var sig CandidateSignal
			why := laneBCheck(c, v.cand(row.sym), &sig)
			if why != row.reason {
				t.Errorf("%s %s: reason %q, want price reason %q", v.name, row.sym, why, row.reason)
			}
			if sig.Upside != ok.Upside || sig.Ready != ok.Ready || rat(sig) != rat(ok) {
				t.Errorf("%s %s: side fields upside %q ready %v %s, want as before %q %v %s", v.name, row.sym, sig.Upside, sig.Ready, rat(sig), ok.Upside, ok.Ready, rat(ok))
			}
		}
	}
}

// TestLaneBPricePassDisclosureMissingIsInputMissing 는 사람 조건 ②(D10 70): 가격을 통과하고 공시가 없는 후보(필드 하나씩 nil · 다 nil)의
// 사유가 input_missing 임을 고정함 — 순서를 바꾼 뒤에도 진짜 결측이 사라진 것처럼 보이지 않게.
func TestLaneBPricePassDisclosureMissingIsInputMissing(t *testing.T) {
	c := ctxFor(t, laneBWorld(t))
	for name, mut := range map[string]func(*CandidateB){
		"sector nil": func(b *CandidateB) { b.Sector = nil }, "market cap nil": func(b *CandidateB) { b.MarketCap = nil },
		"upside nil": func(b *CandidateB) { b.Upside = nil }, "filter nil": func(b *CandidateB) { b.FilterPass = nil },
		"logic stop nil": func(b *CandidateB) { b.LogicStop = nil }, "all nil": func(b *CandidateB) { *b = CandidateB{Symbol: b.Symbol} },
	} {
		cand := candB("OK", "0.9")
		mut(&cand)
		if why := laneBCheck(c, cand, &CandidateSignal{}); why != "input_missing" {
			t.Errorf("%s: reason %q, want input_missing", name, why)
		}
	}
	if why := laneBCheck(c, candB("OK", "0.9"), &CandidateSignal{}); why != "" {
		t.Fatalf("control: full candidate reason %q, want pass", why)
	}
}

// TestLaneBDisclosureGapReason 는 CandidateB 공시 결측 표지(D10 71 · 72)를 고정함: 가격을 통과하고 공시 필드(업종 · 상승여력 · 필터 · 논리 손절)가
// 하나라도 비면 사유는 표지, 시가총액 nil(공급 쪽 결측)이면 언제나 input_missing, 공시 필드가 다 있으면 표지는 무시(평소 판정).
func TestLaneBDisclosureGapReason(t *testing.T) {
	c := ctxFor(t, laneBWorld(t))
	for _, gap := range disclosureGapReasons {
		for name, mut := range map[string]func(*CandidateB){
			"sector nil": func(b *CandidateB) { b.Sector = nil }, "upside nil": func(b *CandidateB) { b.Upside = nil },
			"filter nil": func(b *CandidateB) { b.FilterPass = nil }, "logic stop nil": func(b *CandidateB) { b.LogicStop = nil },
			"all disclosure nil": func(b *CandidateB) { *b = CandidateB{Symbol: b.Symbol, MarketCap: b.MarketCap} },
		} {
			cand := candB("OK", "0.9")
			mut(&cand)
			cand.DisclosureGap = gap
			if why := laneBCheck(c, cand, &CandidateSignal{}); why != gap {
				t.Errorf("%s %s: reason %q, want the gap %q", gap, name, why, gap)
			}
		}
		for name, cand := range map[string]CandidateB{
			"market cap nil":           {Symbol: "OK", Sector: sPtr("C26"), Upside: sPtr("0.9"), FilterPass: bPtr(true), LogicStop: sPtr("")},
			"market cap and disc nil":  {Symbol: "OK"},
			"full candidate (pass)":    candB("OK", "0.9"),
			"full candidate (upside)":  candB("OK", "0.4"),
			"full candidate (invalid)": {Symbol: "OK", Sector: sPtr("C26"), MarketCap: sPtr("x"), Upside: sPtr("0.9"), FilterPass: bPtr(true), LogicStop: sPtr("")},
		} {
			want := map[string]string{"market cap nil": "input_missing", "market cap and disc nil": "input_missing",
				"full candidate (pass)": "", "full candidate (upside)": "upside_below_50", "full candidate (invalid)": "input_invalid"}[name]
			cand.DisclosureGap = gap
			if why := laneBCheck(c, cand, &CandidateSignal{}); why != want {
				t.Errorf("%s %s: reason %q, want %q", gap, name, why, want)
			}
		}
	}
}

// TestLaneBDisclosureGapChangesOnlyTheReason 는 표지가 사유 문자열만 바꾸고 매수 여부를 바꾸지 않음을 계좌까지 돌려 고정함:
// 가격 통과 · 공시 nil 후보 N 에 표지를 붙인 하루와 안 붙인 하루의 원장 · 체결 · 사건이 같고(N 매수 0), 신호 기록은 N 의 사유만 다름.
// 통과 후보 OK 가 함께 있어 주문이 실제로 생김.
func TestLaneBDisclosureGapChangesOnlyTheReason(t *testing.T) {
	for _, gap := range disclosureGapReasons {
		plain := laneBWorld(t)
		plain.CandidatesB = []CandidateB{candB("OK", "0.9"), {Symbol: "OK2", MarketCap: sPtr("1000000000")}}
		marked := plain
		marked.CandidatesB = []CandidateB{candB("OK", "0.9"), {Symbol: "OK2", MarketCap: sPtr("1000000000"), DisclosureGap: gap}}
		l0, log0 := signalPhaseKR(t, plain)
		l1, log1 := signalPhaseKR(t, marked)
		if jsonOf(t, l0) != jsonOf(t, l1) || jsonOf(t, log0.Trades) != jsonOf(t, log1.Trades) || jsonOf(t, log0.Events) != jsonOf(t, log1.Events) {
			t.Errorf("%s: ledger · trades · events differ with the gap marker", gap)
		}
		if all, of := ordersFor(l1, "OK2"); all == 0 || of != 0 {
			t.Errorf("%s: orders all %d, for OK2 %d — want >0 and 0", gap, all, of)
		}
		s0, s1 := sigOf(t, log0.Signals, "OK2"), sigOf(t, log1.Signals, "OK2")
		if s0.Reason != "input_missing" || s1.Reason != gap || s1.Pass {
			t.Errorf("%s: reasons %q → %q pass %v, want input_missing → %q", gap, s0.Reason, s1.Reason, s1.Pass, gap)
		}
		s1.Reason = s0.Reason
		if jsonOf(t, s0) != jsonOf(t, s1) || jsonOf(t, sigOf(t, log0.Signals, "OK")) != jsonOf(t, sigOf(t, log1.Signals, "OK")) {
			t.Errorf("%s: signal records differ beyond OK2's reason", gap)
		}
	}
}

// TestLaneBDisclosureGapInputCheck 는 레인 B 표지도 단계 입력 검사가 허용 목록 값만 받음을 고정함(레인 A 와 같은 목록 — 손으로 고친
// inputs.json 의 임의 문자열이 신호 사유로 찍히지 않게). 빈 값이면 JSON 에 필드가 없음(inputs.json 바이트가 이 필드 전과 같음).
func TestLaneBDisclosureGapInputCheck(t *testing.T) {
	in := StageInput{Stage: stageSignals, Day: DayInput{Market: MarketKR, Date: "2026-11-16"}}
	for _, gap := range disclosureGapReasons {
		in.Day.CandidatesB = []CandidateB{{Symbol: "S", DisclosureGap: gap}}
		if err := checkStageInput(in, MarketKR, "2026-11-16", stageSignals); err != nil {
			t.Errorf("allowed gap %q rejected: %v", gap, err)
		}
	}
	for _, gap := range []string{"input_missing", "logic_stop", "x", disclosureGapBackfill + " "} {
		in.Day.CandidatesB = []CandidateB{{Symbol: "S", DisclosureGap: gap}}
		if err := checkStageInput(in, MarketKR, "2026-11-16", stageSignals); err == nil || !strings.Contains(err.Error(), "disclosure_gap") {
			t.Errorf("gap %q: err %v, want rejection", gap, err)
		}
	}
	if j := jsonOf(t, CandidateB{Symbol: "S"}); strings.Contains(j, "disclosure_gap") {
		t.Errorf("empty gap serialised: %s", j)
	}
}

// TestLaneBHeldPriceFailOrdersUnchanged 는 순서 변경이 보유 종목 쪽을 바꾸지 않음을 고정함: laneBSignals 는 정리를 사유 문자열이 아니라
// cand.LogicStop 값으로, 레그를 pass 로, 물타기를 종가 · cand.LogicStop 으로 정함. 「가격 탈락(chart_above_mid) + 공시 사유」 인 보유 종목의
// 주문이 순서 변경 전(그때 사유는 logic_stop · upside_below_50)과 같은 값임을 행마다 적음. 레그 대조군(가격 통과)은 pass 가 레그를 가름을 보임.
func TestLaneBHeldPriceFailOrdersUnchanged(t *testing.T) {
	week := "2025-02-21" // 신호일과 다른 ISO 주
	cases := []struct {
		name, id, closeD, reason string
		cand                     CandidateB
		pos                      func(*Position)
		want                     []Order
	}{
		{"logic stop sells", AccountB, "1051", "chart_above_mid",
			func() CandidateB { c := candB("S", "0.9"); c.LogicStop = sPtr("audit_opinion"); return c }(), nil,
			[]Order{{Kind: OrderOpen, Side: SideSell, Qty: "294", Reason: "logic_stop:audit_opinion"}}},
		{"logic stop sells (noavg)", AccountBNoAvg, "1051", "chart_above_mid",
			func() CandidateB { c := candB("S", "0.9"); c.LogicStop = sPtr("audit_opinion"); return c }(), nil,
			[]Order{{Kind: OrderOpen, Side: SideSell, Qty: "294", Reason: "logic_stop:audit_opinion"}}},
		// 직전 매수가 1156 − 1.5 × ATR14 70 = 1051 ≥ 종가 1051 → 물타기(V1 — D10 77): 수량 294 × 0.03 = 8.82 올림 9, 지정가 1051 × 0.99 = 1040.49 내림 1040.
		{"averaging", AccountB, "1051", "chart_above_mid", candB("S", "0.4"), func(p *Position) { p.LastBuyPrice = "1156" },
			[]Order{{Kind: OrderLimit, Side: SideBuy, Qty: "9", Limit: "1040", AveragingTranche: 1}}},
		{"averaging skipped (noavg)", AccountBNoAvg, "1051", "chart_above_mid", candB("S", "0.4"), func(p *Position) { p.LastBuyPrice = "1156" }, nil},
		{"no leg on price fail", AccountBNoAvg, "1051", "chart_above_mid", candB("S", "0.9"), nil, nil},
		{"leg control (price pass)", AccountBNoAvg, "1050", "", candB("S", "0.9"), nil, []Order{{Kind: OrderLimit, Side: SideBuy, Limit: "1029", Leg: 2}}},
	}
	for _, c := range cases {
		a, ctx := laneBHolding(t, c.id, c.closeD, week, c.cand, c.pos)
		sigs := evalLaneB(ctx)
		if s := sigOf(t, sigs, "S"); s.Reason != c.reason {
			t.Errorf("%s: held symbol reason %q, want %q", c.name, s.Reason, c.reason)
		}
		if err := a.laneBSignals(ctx, sigs, &DayLog{Trades: map[string][]Trade{}}); err != nil {
			t.Fatal(err)
		}
		var got []Order
		for _, o := range a.Orders {
			got = append(got, Order{Kind: o.Kind, Side: o.Side, Qty: o.Qty, Limit: o.Limit, AveragingTranche: o.AveragingTranche, Leg: o.Leg, Reason: o.Reason})
		}
		if jsonOf(t, got) != jsonOf(t, c.want) {
			t.Errorf("%s: orders %s, want %s", c.name, jsonOf(t, got), jsonOf(t, c.want))
		}
	}
}
