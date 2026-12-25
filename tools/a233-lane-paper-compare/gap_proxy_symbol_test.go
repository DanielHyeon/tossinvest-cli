package main

import (
	"context"
	"encoding/json"
	"go/ast"
	"go/token"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// gap_proxy_symbol_test.go 는 US 갭 프록시를 ONEQ 에서 QQQ 로 바꾼 변경(design D10 180, 사람 승인 2026-12-25)의 시험임.
// 기대 종목 이름은 손으로 적음 — supplyIndex 에서 읽어 견주면 코드가 무엇이든 통과함.

const gapProxyTestDay = "2025-10-27"

// gapProxyUSRun 은 ONEQ 1분봉(200 평탄 — 갭 0%)과 QQQ 1분봉(첫 체결 100 → 97, −3%)을 서로 다른 값으로 둔 세계에서 US 한 회차를 run 으로 돌림.
func gapProxyUSRun(t *testing.T, edit func(w *runWorld)) *runWorld {
	t.Helper()
	w := newRunWorld(t, []string{gapProxyTestDay})
	w.f.series[officialStockKey("ONEQ", "1m")] = runSeries(t, "USD", minuteDay(t, MarketUS, gapProxyTestDay, "200", nil))
	w.f.series[officialStockKey("QQQ", "1m")] = runSeries(t, "USD", minuteDay(t, MarketUS, gapProxyTestDay, "97",
		map[string]Bar{"09:31": {Open: "100", High: "100", Low: "100", Close: "100", Volume: "100"}}))
	if edit != nil {
		edit(w)
	}
	if rc, out, errOut := w.run(t, atKST("2025-10-28", 7, 0), "--market", "US", "--date", gapProxyTestDay); rc != 0 {
		t.Fatalf("US rc %d out %q err %q", rc, out, errOut)
	}
	return w
}

// stockBarHits 는 종목 봉 요청 수(종목 · 간격)임.
func stockBarHits(w *runWorld, symbol, interval string) int {
	return w.hitCount(func(u *url.URL) bool {
		return u.Path == "/api/v1/candles" && u.Query().Get("symbol") == symbol && u.Query().Get("interval") == interval
	})
}

// TestGapProxyUSReadsQQQMinutes 는 (가) 체결 단계의 갭 입력이 QQQ 봉에서 나오고 종목 이름이 적힘, (나) 국면 일봉은 ONEQ 그대로이고
// QQQ 일봉 · ONEQ 1분봉은 부르지 않음을 고정함.
func TestGapProxyUSReadsQQQMinutes(t *testing.T) {
	w := gapProxyUSRun(t, nil)
	in := w.stageInput(t, MarketUS, gapProxyTestDay, StageFills)
	if in.Fills.IndexSymbol != "QQQ" {
		t.Errorf("IndexSymbol %q, want QQQ", in.Fills.IndexSymbol)
	}
	g, err := in.Fills.IndexGap()
	if err != nil {
		t.Fatal(err)
	}
	want := GapResult{Status: StatusOK, OpenLabel: "09:31", Open: "100", CurrentLabel: "10:00", Current: "97", AlphaMin: intp(1), BetaMin: intp(0)}
	if jsonOf(t, g) != jsonOf(t, want) {
		t.Errorf("갭 입력 %s, want QQQ 봉의 %s", jsonOf(t, g), jsonOf(t, want))
	}
	for _, c := range []struct {
		symbol, interval string
		called           bool
	}{{"ONEQ", "1d", true}, {"QQQ", "1m", true}, {"QQQ", "1d", false}, {"ONEQ", "1m", false}} {
		if n := stockBarHits(w, c.symbol, c.interval); (n > 0) != c.called {
			t.Errorf("%s %s 요청 %d 건, want 부름 %v", c.symbol, c.interval, n, c.called)
		}
	}
	// 국면 지수 일봉의 값도 ONEQ 이력 그대로임(이름만 ONEQ 이고 다른 봉을 싣는 일을 막음).
	oneq := w.f.series[officialStockKey("ONEQ", "1d")].bars
	i := slices.IndexFunc(oneq, func(b officialSeriesBar) bool { return strings.HasPrefix(b.bar.Timestamp, gapProxyTestDay) })
	if last := in.Day.IndexDaily[len(in.Day.IndexDaily)-1]; i < 0 || last.Close != oneq[i].bar.Close || last.Timestamp != oneq[i].bar.Timestamp {
		t.Errorf("국면 일봉 끝 %+v 이 ONEQ 이력의 D 봉이 아님", last)
	}
	verifyOK(t, w)
}

// TestGapProxyUSDoesNotFallBackToONEQ 는 (다) QQQ 1분봉이 없고 ONEQ 1분봉만 있는 날이 판정 불가(minute_unavailable)임을 고정함 —
// ONEQ 로 대신하면 날마다 프록시가 달라짐. 못 받은 날에도 요청한 종목 이름은 남음(리포트가 ONEQ 의 판정 불가로 읽지 않게).
func TestGapProxyUSDoesNotFallBackToONEQ(t *testing.T) {
	w := gapProxyUSRun(t, func(w *runWorld) { delete(w.f.series, officialStockKey("QQQ", "1m")) })
	in := w.stageInput(t, MarketUS, gapProxyTestDay, StageFills)
	g, err := in.Fills.IndexGap()
	if err != nil {
		t.Fatal(err)
	}
	if g != (GapResult{Status: StatusUnavailable, Reason: ReasonMinuteUnavailable}) {
		t.Errorf("갭 %s, want 판정 불가 minute_unavailable", jsonOf(t, g))
	}
	if in.Fills.Index != nil || in.Fills.IndexSymbol != "QQQ" {
		t.Errorf("지수 봉 %d 개 · IndexSymbol %q, want 봉 없음 · QQQ", len(in.Fills.Index), in.Fills.IndexSymbol)
	}
	if n := stockBarHits(w, "ONEQ", "1m"); n != 0 {
		t.Errorf("ONEQ 1분봉 요청 %d 건, want 0", n)
	}
	if rep := reportOf(t, w, gapProxyTestDay); !strings.Contains(rep, "| "+gapProxyTestDay+" | QQQ | — | — | 판정 불가 — minute_unavailable |\n") {
		t.Errorf("리포트에 QQQ 판정 불가 행이 없음")
	}
}

// TestGapProxyUSBackfilledDayReadsQQQ 는 빠진 정상 거래일을 뒤늦게 메우는 US 체결 단계도 갭 봉을 QQQ 로 받음을 run 으로 고정함 —
// 메우는 날만 ONEQ 로 받으면 IndexSymbol 은 QQQ 인데 봉은 ONEQ 인 거짓 기록이 됨(적대 리뷰 변이 a).
func TestGapProxyUSBackfilledDayReadsQQQ(t *testing.T) {
	const d0, missed, d2 = "2025-10-27", "2025-10-28", "2025-10-29"
	w := newRunWorld(t, []string{d0, missed, d2})
	var oneq, qqq []Bar
	for _, d := range []string{d0, missed, d2} {
		oneq = append(oneq, minuteDay(t, MarketUS, d, "200", nil)...)
		px := "50" // 메우는 날만 100 → 97 로 둠 — 다른 날의 봉이 섞여도 값이 달라짐
		var first map[string]Bar
		if d == missed {
			px, first = "97", map[string]Bar{"09:31": {Open: "100", High: "100", Low: "100", Close: "100", Volume: "100"}}
		}
		qqq = append(qqq, minuteDay(t, MarketUS, d, px, first)...)
	}
	w.f.series[officialStockKey("ONEQ", "1m")] = runSeries(t, "USD", oneq)
	w.f.series[officialStockKey("QQQ", "1m")] = runSeries(t, "USD", qqq)
	for _, d := range []string{d0, d2} {
		if _, err := os.Stat(stagePath(w.state, MarketUS, missed, StageFills, "inputs.json")); err == nil {
			t.Fatalf("%s 실행 전에 %s 단계가 이미 있음 — 메우기를 재지 못함", d, missed)
		}
		if rc, out, errOut := w.run(t, atKST(d, 7, 0).AddDate(0, 0, 1), "--market", "US", "--date", d); rc != 0 {
			t.Fatalf("US %s rc %d out %q err %q", d, rc, out, errOut)
		}
	}
	f := w.stageInput(t, MarketUS, missed, StageFills).Fills
	g, err := f.IndexGap()
	if err != nil {
		t.Fatal(err)
	}
	want := GapResult{Status: StatusOK, OpenLabel: "09:31", Open: "100", CurrentLabel: "10:00", Current: "97", AlphaMin: intp(1), BetaMin: intp(0)}
	if jsonOf(t, g) != jsonOf(t, want) {
		t.Errorf("메운 날 갭 입력 %s, want QQQ 봉의 %s", jsonOf(t, g), jsonOf(t, want))
	}
	if f.IndexSymbol != "QQQ" {
		t.Errorf("메운 날 IndexSymbol %q, want QQQ", f.IndexSymbol)
	}
	if n := stockBarHits(w, "ONEQ", "1m"); n != 0 {
		t.Errorf("ONEQ 1분봉 요청 %d 건, want 0", n)
	}
	verifyOK(t, w)
}

// TestGapProxyUSSparseQQQStaysUndecidable 은 QQQ 봉이 왔지만 드물어(α 또는 β 가 5분 초과) 판정 불가인 날을 ONEQ 로 다시 재지 않음을
// run 으로 고정함 — ONEQ 1분봉은 온전히 심어 두어 대신하면 판정 가능해짐(적대 리뷰 변이 b).
func TestGapProxyUSSparseQQQStaysUndecidable(t *testing.T) {
	all := regularLabels(MarketUS) // 09:31 부터 매분
	for _, c := range []struct {
		name        string
		labels      []string
		reason      string
		alpha, beta int
	}{
		{"첫 체결 09:37", all[6:], ReasonGapProxyFirstLate, 7, 0},
		{"마지막 체결 09:50", slices.Concat(all[:20], all[30:]), ReasonGapProxyLastEarly, 1, 10}, // 09:51 ~ 10:00 빔
	} {
		t.Run(c.name, func(t *testing.T) {
			// 장 전 봉(09:20)을 앞에 둠 — 받은 봉이 개장 분보다 앞까지 닿아야 어댑터가 다 받은 것으로 봄(없으면 minute_unavailable 로 다른 갈래가 됨).
			bars := dayBars(t, MarketUS, gapProxyTestDay, slices.Concat([]string{"09:20"}, c.labels), "97", "100", nil)
			w := gapProxyUSRun(t, func(w *runWorld) { w.f.series[officialStockKey("QQQ", "1m")] = runSeries(t, "USD", bars) })
			f := w.stageInput(t, MarketUS, gapProxyTestDay, StageFills).Fills
			g, err := f.IndexGap()
			if err != nil {
				t.Fatal(err)
			}
			want := GapResult{Status: StatusUnavailable, Reason: c.reason, AlphaMin: intp(c.alpha), BetaMin: intp(c.beta)}
			if jsonOf(t, g) != jsonOf(t, want) {
				t.Errorf("갭 %s, want %s", jsonOf(t, g), jsonOf(t, want))
			}
			if n := stockBarHits(w, "ONEQ", "1m"); n != 0 {
				t.Errorf("ONEQ 1분봉 요청 %d 건, want 0", n)
			}
			notQQQ := func(b Bar) bool { return b.Close != "97" } // ONEQ 봉은 200
			if f.IndexSymbol != "QQQ" || len(f.Index) == 0 || slices.ContainsFunc(f.Index, notQQQ) {
				t.Errorf("IndexSymbol %q · 지수 봉 %d 개, want QQQ 봉만", f.IndexSymbol, len(f.Index))
			}
		})
	}
}

// TestGapProxyUSUndecidableDayKeepsSymbol 은 분봉을 요청하지 않는 US 체결 단계(휴장 · 달력 없음)도 프록시 이름을 적음을 run 으로 고정함 —
// 빈 값은 「이 칸이 생기기 전 단계」 하나만 뜻해야 하고, 비면 리포트가 새 단계의 판정 불가를 ONEQ 의 것으로 셈.
// 만드는 법: 지수 일봉에는 봉이 있는데 D 달력의 직전 영업일 사슬은 건너뛰는 날 — Run 이 그 날을 메우면서 그날 달력을 따로 물음.
func TestGapProxyUSUndecidableDayKeepsSymbol(t *testing.T) {
	const d0, gapDay, d2 = "2025-10-27", "2025-10-28", "2025-10-29"
	for _, c := range []struct {
		name, reason string
		calendar     func(w *runWorld)
	}{
		{"휴장", ReasonMarketHoliday, func(w *runWorld) { w.f.calendar["US|"+gapDay] = runCalendarJSON(MarketUS, d0) }}, // today 가 다른 날
		{"달력 없음", ReasonCalendarMissing, func(w *runWorld) { delete(w.f.calendar, "US|"+gapDay) }},                    // 404
	} {
		t.Run(c.name, func(t *testing.T) {
			w := newRunWorld(t, []string{d0, gapDay, d2})
			w.f.calendar["US|"+d2] = calendarJSON(MarketUS, d2, d0, "2025-10-30")
			c.calendar(w)
			for _, d := range []string{d0, d2} {
				if rc, out, errOut := w.run(t, atKST(d, 7, 0).AddDate(0, 0, 1), "--market", "US", "--date", d); rc != 0 {
					t.Fatalf("US %s rc %d out %q err %q", d, rc, out, errOut)
				}
			}
			f := w.stageInput(t, MarketUS, gapDay, StageFills).Fills
			if g, err := f.IndexGap(); err != nil || g != (GapResult{Status: StatusUnavailable, Reason: c.reason}) {
				t.Fatalf("갭 %s %v, want 판정 불가 %s — 재려는 갈래에 닿지 않음", jsonOf(t, g), err, c.reason)
			}
			if f.IndexSymbol != "QQQ" || f.Index != nil {
				t.Errorf("IndexSymbol %q · 지수 봉 %d, want QQQ · 봉 없음", f.IndexSymbol, len(f.Index))
			}
			// 그날(ET)을 물은 1분봉 요청 수 — D 날은 양성 대조임.
			minutes := func(day string) int {
				return w.hitCount(func(u *url.URL) bool {
					at, err := time.Parse(time.RFC3339, u.Query().Get("before"))
					return u.Query().Get("interval") == "1m" && err == nil && at.In(officialTestET).Format(time.DateOnly) == day
				})
			}
			if minutes(gapDay) != 0 || minutes(d2) == 0 {
				t.Errorf("1분봉 요청 %s %d 건 · %s %d 건, want 0 · 1 이상", gapDay, minutes(gapDay), d2, minutes(d2))
			}
			rep := reportOf(t, w, d2)
			for _, want := range []string{
				"| " + gapDay + " | QQQ | — | — | 판정 불가 — " + c.reason + " |\n",
				"- QQQ 분포(최소 · 중앙 · 최대): α 1 · 1.0 · 1 / β 0 · 0.0 · 0 · 판정 불가 1일(잰 날 3일)\n",
			} {
				if !strings.Contains(rep, want) {
					t.Errorf("리포트에 %q 없음", want)
				}
			}
			if strings.Contains(rep, "- ONEQ 분포") {
				t.Error("새 단계뿐인데 ONEQ 분포 줄이 있음")
			}
			verifyOK(t, w)
		})
	}
}

// TestGapProxyKRStaysKOSPI 는 (라) KR 이 지수 봉 KOSPI 를 그대로 요청하고 그 이름을 적음과, 분봉을 요청하지 않은 날(달력 없음 · 휴장)에도
// 이름은 적음을 고정함.
func TestGapProxyKRStaysKOSPI(t *testing.T) {
	w := newRunWorld(t, []string{gapProxyTestDay})
	a, _ := officialTestAdapter(t, w.f, 1000)
	s, err := newOfficialSupplier(context.Background(), a, lateRec(gapProxyTestDay), MarketKR, w.state, gapProxyTestDay, verifiedMarket{})
	if err != nil {
		t.Fatal(err)
	}
	kospi := func() int {
		return w.hitCount(func(u *url.URL) bool {
			return u.Path == "/api/v1/market-indicators/KOSPI/candles" && u.Query().Get("interval") == "1m"
		})
	}
	in, err := s.supply(NewLedger(), gapProxyTestDay, StageFills)
	if err != nil {
		t.Fatal(err)
	}
	if in.Fills.IndexSymbol != "KOSPI" || len(in.Fills.Index) == 0 || kospi() == 0 {
		t.Errorf("KR IndexSymbol %q · 지수 봉 %d · KOSPI 1분봉 요청 %d", in.Fills.IndexSymbol, len(in.Fills.Index), kospi())
	}
	if n := w.hitCount(func(u *url.URL) bool { return u.Path == "/api/v1/candles" && u.Query().Get("interval") == "1m" }); n != 0 {
		t.Errorf("KR 지수를 종목 봉으로 %d 건 요청함", n)
	}
	before := kospi()
	for name, cal := range map[string]*SessionDay{"달력 없음": nil, "휴장": {Market: MarketKR, Day: gapProxyTestDay, Holiday: true}} {
		s.cals[gapProxyTestDay] = cal
		in, err := s.supply(NewLedger(), gapProxyTestDay, StageFills)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if in.Fills.IndexSymbol != "KOSPI" || in.Fills.Index != nil || kospi() != before {
			t.Errorf("%s: IndexSymbol %q · 요청 %d → %d, want KOSPI · 요청 없음", name, in.Fills.IndexSymbol, before, kospi())
		}
	}
}

// TestGapProxyOldStageBytesKept 는 (마) IndexSymbol 이 없는 옛 체결 입력을 읽어 다시 쓰면 바이트가 같음(omitempty)과, 값이 있으면 그 이름으로
// 적힘(칸 이름 · 태그)을 고정함. 옛 모양은 손으로 적은 글자임. verify 는 이 성질에 기대지 않음 — 저장된 inputs.json 바이트를 그대로
// 해시하고 다시 직렬화하지 않음(state.go computeStage · stageInputsHash).
func TestGapProxyOldStageBytesKept(t *testing.T) {
	const old = `{"Cal":{"market":"US","day":"2026-12-24","open":"09:30","close":"16:00"},` +
		`"Index":[{"timestamp":"2026-12-24T23:31:00.000+09:00","open":"1","high":"2","low":"1","close":"2","volume":"3"}],"Stocks":{"AAPL":[]}}`
	var f MinuteFills
	if err := json.Unmarshal([]byte(old), &f); err != nil {
		t.Fatal(err)
	}
	if got := jsonOf(t, f); got != old {
		t.Errorf("옛 체결 입력을 다시 쓴 바이트가 다름\n got %s\nwant %s", got, old)
	}
	f.IndexSymbol = "QQQ"
	if got, want := jsonOf(t, f), strings.TrimSuffix(old, "}")+`,"IndexSymbol":"QQQ"}`; got != want {
		t.Errorf("새 칸 직렬화\n got %s\nwant %s", got, want)
	}
}

// TestGapProxySymbolIsRecordOnly 는 IndexSymbol 을 쓰는 생산 파일이 공급자(적음)와 리포트(읽음)뿐임을 고정함 — 판정 계산이 이 기록을 읽지 않음.
func TestGapProxySymbolIsRecordOnly(t *testing.T) {
	fset := token.NewFileSet()
	got := map[string]int{}
	for _, f := range officialToolSources(t, fset) {
		ast.Inspect(f, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok && id.Name == "IndexSymbol" {
				got[filepath.Base(fset.Position(id.Pos()).Filename)]++
			}
			return true
		})
	}
	for name := range got {
		if !slices.Contains([]string{"fill.go", "supply_official.go", "report.go"}, name) {
			t.Errorf("%s 가 IndexSymbol 을 씀 — 기록 칸이 판정에 들어감", name)
		}
	}
	if got["fill.go"] != 1 || got["supply_official.go"] == 0 || got["report.go"] == 0 {
		t.Errorf("IndexSymbol 자리 %v, want fill.go 선언 1 · 공급자 · 리포트", got)
	}
}

// TestGapProxyReportSplitsBySymbol 은 (바) 리포트가 칸 빈 US 단계를 ONEQ 로, 칸 있는 단계를 그 값으로 적고 분포 · 판정 불가 일수를
// 프록시마다 처음 나온 순서로 따로 냄을 고정함. 두 프록시의 α · β 를 다르게 두어 섞이면 수가 달라짐.
func TestGapProxyReportSplitsBySymbol(t *testing.T) {
	stage := func(day, symbol string, labels []string) loaded {
		f := fillsFor(MarketUS, day, nil, nil)
		if labels != nil {
			f.Index = dayBars(t, MarketUS, day, labels, "100", "100", nil)
		}
		f.IndexSymbol = symbol
		return loaded{ref: stageRef{day: day, stage: StageFills}, in: StageInput{Fills: &f}}
	}
	r := &reporter{st: map[Market][]loaded{MarketUS: {
		stage("2026-12-21", "", []string{"09:33", "09:58"}),    // α 3 · β 2
		stage("2026-12-22", "", []string{"09:35", "09:50"}),    // α 5 · β 10 — 마지막 체결 이름
		stage("2026-12-23", "", []string{"09:34", "09:57"}),    // α 4 · β 3
		stage("2026-12-28", "QQQ", []string{"09:31", "10:00"}), // α 1 · β 0
		stage("2026-12-29", "QQQ", nil),                        // 못 받음
	}}, asOf: "2026-12-29"}
	var b strings.Builder
	r.usGap(&b)
	if r.err != nil {
		t.Fatal(r.err)
	}
	want := `
## US 갭 프록시(첫 체결 오프셋 α · 마지막 체결 오프셋 β, 분)

| 날짜 | 프록시 | α | β | 판정 |
|---|---|---|---|---|
| 2026-12-21 | ONEQ | 3 | 2 | ok |
| 2026-12-22 | ONEQ | 5 | 10 | 판정 불가 — gap_proxy_last_trade_early |
| 2026-12-23 | ONEQ | 4 | 3 | ok |
| 2026-12-28 | QQQ | 1 | 0 | ok |
| 2026-12-29 | QQQ | — | — | 판정 불가 — minute_unavailable |

- ONEQ 분포(최소 · 중앙 · 최대): α 3 · 4.0 · 5 / β 2 · 3.0 · 10 · 판정 불가 1일(잰 날 3일)
- QQQ 분포(최소 · 중앙 · 최대): α 1 · 1.0 · 1 / β 0 · 0.0 · 0 · 판정 불가 1일(잰 날 2일)
`
	if b.String() != want {
		t.Errorf("US 갭 표\n--- got\n%s\n--- want\n%s", b.String(), want)
	}
	// 줄 순서는 이름순이 아니라 처음 나온 순서임 — QQQ 단계가 먼저 오면 QQQ 줄이 먼저.
	slices.Reverse(r.st[MarketUS])
	b.Reset()
	r.usGap(&b)
	if q, o := strings.Index(b.String(), "- QQQ 분포"), strings.Index(b.String(), "- ONEQ 분포"); q < 0 || o < q {
		t.Errorf("분포 줄 순서 QQQ %d · ONEQ %d, want QQQ 먼저", q, o)
	}
}

// TestGapProxyReportLimitText 는 한계 머리말의 글자를 고정함(갭 크기 차이 미실측은 사람이 남기라고 한 줄). 국면 문구는 그대로임.
func TestGapProxyReportLimitText(t *testing.T) {
	if want := "미국 갭 조건은 지수가 아니라 ETF 체결 봉으로 근사한 것이라 KOSPI 지수 분봉을 쓰는 한국보다 느슨한 프록시다 — 프록시 종목은 날짜별로 아래 「US 갭 프록시」 표에 적음(ONEQ 에서 QQQ 로 바꿈) · QQQ 와 ONEQ 의 갭 크기 차이 미실측 · ONEQ 빈 분의 원인 미확인"; reportLimitGapProxy != want {
		t.Errorf("한계 머리말 %q", reportLimitGapProxy)
	}
	if reportLimitONEQ != "나스닥 종합 대신 ONEQ 일봉 사용" {
		t.Errorf("국면 문구 %q", reportLimitONEQ)
	}
}

// TestGapProxyRulesMirror 는 (사) · (아) 판 2026-12-25b 거울이 갭 프록시(QQQ)와 국면 지수(ONEQ)를 따로 적음을 고정함.
// 지금 판이 아니라 그 판의 파일을 이름으로 읽음 — 판을 더 올려도 이 시험은 그대로임. 값이 supplyIndex 에서 나옴은 r1_pin_test.go 가,
// 지난 판 바이트(앞 판 sha256)는 r1f_editions_test.go 가 고정함.
func TestGapProxyRulesMirror(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(officialToolDir(t), "rules", "rules-2026-12-25b.json"))
	if err != nil {
		t.Fatal(err)
	}
	leaves, err := rulesLeaves(b)
	if err != nil {
		t.Fatal(err)
	}
	for k, want := range map[string]string{
		"판":                                    `"2026-12-25b"`,
		"rule.minute.gap_index_by_account.KRW": `"KOSPI"`,
		"rule.minute.gap_index_by_account.USD": `"QQQ"`,
		"regime.index_by_account.KRW":          `"KOSPI"`,
		"regime.index_by_account.USD":          `"ONEQ"`,
	} {
		if leaves[k] != want {
			t.Errorf("%s = %s, want %s", k, leaves[k], want)
		}
	}
}
