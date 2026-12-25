package main

// run_w2c_test.go 는 W2c(사람 결정 D10 72 · design 「D12 추가 3」)의 run 배선을 고정함:
//   - 메우기 판정은 단계마다(실행 단위가 아님), 주입 시계의 그 시장 현지 날짜로(UTC 날짜가 아님) — 메우기 단계는 공시 HTTP 0.
//   - KR 체결 회차는 --disclosure-cache 를 선택으로 받아 캐시 전용 세션(키 · HTTP 0)으로 지난 신호 단계를 메움 · --max-dart-calls 는 여전히 거절.
//   - 한도에 닿은 앞으로 도는 단계는 rc 0 으로 쓰이고 stdout 한 줄 · 리포트 줄에 갱신 못 한 종목이 남음(「올려 다시 실행」 문구 없음).
//   - US 미래 거래일(공식 달력) 일시 실패는 EDGAR 호출 0 으로 단계 미기록.
// 실호출 0 — 공식 API 는 로컬 fixture, 공시는 discMem.

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"testing"
)

func readSigs(t *testing.T, w *runWorld, m Market, day string) []CandidateSignal {
	t.Helper()
	var sigs []CandidateSignal
	raw, err := os.ReadFile(stagePath(w.state, m, day, stageSignals, "signals.json"))
	if err != nil || json.Unmarshal(raw, &sigs) != nil {
		t.Fatalf("signals %s %s: %v", m, day, err)
	}
	return sigs
}

func verifyOK(t *testing.T, w *runWorld) {
	t.Helper()
	var out, errb bytes.Buffer
	if rc := cli([]string{"verify", "--state", w.state}, &out, &errb); rc != 0 {
		t.Errorf("verify rc %d %s", rc, errb.String())
	}
}

func reportOf(t *testing.T, w *runWorld, asOf string) string {
	t.Helper()
	rep, err := Report(w.state, asOf)
	if err != nil {
		t.Fatal(err)
	}
	return rep
}

// TestRunKRLimitWritesDeferredStage 는 앞으로 도는 KR 신호 단계가 공시 상한에 닿아도 단계를 쓰고(rc 0) 갱신 못 한 종목을 stdout 한 줄 ·
// 기록(refresh_deferred) · 신호 사유 · 리포트 줄에 남김을 고정함. 「--max-dart-calls 를 올려 다시 실행」 문구는 없음(단계가 쓰였으므로).
func TestRunKRLimitWritesDeferredStage(t *testing.T) {
	w, day, _ := laneARunWorld(t)
	if rc, _, errOut := w.run(t, atKST(day, 15, 45), "--market", "KR", "--date", day, "--stage", "fills"); rc != 0 {
		t.Fatalf("fills rc %d %s", rc, errOut)
	}
	w.discCap = "4"
	rc, out, errOut := w.run(t, atKST(day, 20, 30), "--market", "KR", "--date", day, "--stage", "signals")
	if rc != 0 {
		t.Fatalf("limit rc %d err %q, want the stage written", rc, errOut)
	}
	if !strings.Contains(out, "run: 공시 갱신 못 함 1종목(KR 2026-11-16): 000010\n") || !strings.Contains(out, "run: 공시 HTTP 시도 4 / 상한 4\n") {
		t.Errorf("stdout %q, want the deferred line and the attempt line", out)
	}
	if strings.Contains(out, "공시 원문 없음") {
		t.Errorf("forward stage printed a backfill line: %q", out)
	}
	if strings.Contains(out+errOut, "--max-dart-calls 를 올려") {
		t.Errorf("rerun hint on a written stage: %q", out+errOut)
	}
	in := w.stageInput(t, MarketKR, day, stageSignals)
	assertDeferred(t, in, "000010")
	if s := sigOf(t, readSigs(t, w, MarketKR, day), "000010"); s.Reason != disclosureGapDeferred {
		t.Errorf("signal reason %q, want refresh_deferred", s.Reason)
	}
	verifyOK(t, w)
	rep := reportOf(t, w, day)
	for _, want := range []string{
		"- 공시 갱신 못 함(한도 — 종목·일 건수와 종목): KR 1(2026-11-16: 000010) · US " + reportNoRecord + "\n",
		"- 공시 원문 없음(메우기 — 종목·일 건수): KR 0 · US " + reportNoRecord + "\n",
	} {
		if !strings.Contains(rep, want) {
			t.Errorf("report lacks %q", want)
		}
	}
}

// TestRunKRLateSignalsIsBackfill 는 KR 신호 단계를 다음 날 아침(07:00 KST)에 쓰면 메우기임을 고정함 — 단계 날짜(11-16)가 주입 시계의
// KST 오늘(11-17)이 아님. 공시 HTTP 0, 캐시가 비었으므로 가격 통과 후보는 corpcode_backfill_no_original · 신호 사유 backfill_no_original.
// 같은 순간의 UTC 날짜는 11-16(22:00 UTC)이라 UTC 로 판정하면 앞으로 도는 단계가 되어 공시를 부름.
func TestRunKRLateSignalsIsBackfill(t *testing.T) {
	w, day, _ := laneARunWorld(t)
	if rc, _, errOut := w.run(t, atKST(day, 15, 45), "--market", "KR", "--date", day, "--stage", "fills"); rc != 0 {
		t.Fatalf("fills rc %d %s", rc, errOut)
	}
	rc, out, errOut := w.run(t, atKST("2026-11-17", 7, 0), "--market", "KR", "--date", day, "--stage", "signals")
	if rc != 0 {
		t.Fatalf("late signals rc %d %s", rc, errOut)
	}
	if w.disc.total() != 0 || !strings.Contains(out, "run: 공시 HTTP 시도 0 / 상한 2000\n") {
		t.Errorf("backfill made %d disclosure calls (stdout %q)", w.disc.total(), out)
	}
	// 실행 날짜 자체가 메우기인 단계도 결측 종목을 stdout 한 줄로 냄(design D12 추가 4 — 「공시 HTTP 시도 0」 에 묻히지 않게).
	if !strings.Contains(out, "run: 공시 원문 없음(메우기) 1종목(KR 2026-11-16): 000010\n") {
		t.Errorf("stdout %q, want the backfill-missing line", out)
	}
	in := w.stageInput(t, MarketKR, day, stageSignals)
	want := discDocCorpCode + "_" + disclosureGapBackfill
	if s, c := scoreOf(t, in, "000010"), candOf(t, in, "000010"); !slices.Equal(s.Missing, []string{want}) || s.Score != nil || c.DisclosureGap != disclosureGapBackfill {
		t.Errorf("backfill record %+v candidate gap %q", s, c.DisclosureGap)
	}
	if s := sigOf(t, readSigs(t, w, MarketKR, day), "000010"); s.Reason != disclosureGapBackfill {
		t.Errorf("signal reason %q, want backfill_no_original", s.Reason)
	}
	verifyOK(t, w)
	if want := "- 공시 원문 없음(메우기 — 종목·일 건수): KR 1 · US " + reportNoRecord + "\n"; !strings.Contains(reportOf(t, w, day), want) {
		t.Errorf("report lacks %q", want)
	}
}

// krTwoDayWorld 는 laneARunWorld 를 하루 늘린 세계임(11-16 · 11-17): 000010 은 11-16 에 가격 통과(11-17 봉은 같은 봉 반복), 000030 은 탈락.
func krTwoDayWorld(t *testing.T) (*runWorld, string, string) {
	t.Helper()
	all := daysEnding(t, "2026-11-17", 261)
	d0, d1 := all[259], all[260]
	w := newRunWorld(t, []string{d0, d1})
	w.calendarsFrom(MarketKR, all) // 달력의 직전 · 다음 영업일은 이 시험의 평일 목록에서(r1i — 월요일 D 의 직전 영업일은 금요일)
	runDeps.disc = laneAOn{}
	noDip := laneAPullback(260)
	noDip[259] = dspec{"1262", "1272", "1251", "1270", "1000"}
	w.f.series[officialIndexKey("KOSPI", "1d")] = runSeries(t, "", dailyAsBars(dailyFor(t, MarketKR, all, risingIndex(261))))
	w.f.series[officialStockKey("000010", "1d")] = runSeries(t, "KRW", dailyAsBars(dailyFor(t, MarketKR, all, append(laneAPullback(260), laneAPullback(260)[259]))))
	w.f.series[officialStockKey("000030", "1d")] = runSeries(t, "KRW", dailyAsBars(dailyFor(t, MarketKR, all, append(noDip, noDip[259]))))
	docs := samsungDocs(t)
	docs.docs["corpcode"] = dartTestZip(t, "CORPCODE.xml", `<result><list><corp_code>00126380</corp_code><stock_code>000010</stock_code></list>`+
		`<list><corp_code>00688996</corp_code><stock_code>000030</stock_code></list></result>`)
	docs.docs["company 00126380"] = bytes.ReplaceAll(docs.docs["company 00126380"], []byte(`"stock_code":"005930"`), []byte(`"stock_code":"000010"`))
	w.disc.resp = docs.resp
	return w, d0, d1
}

// TestRunKRFillsBackfillsSignalsCacheOnly 는 KR 체결 회차가 빠진 전날 신호 단계를 메울 때를 고정함:
//   - --disclosure-cache 없이: 공시 세션 열기(키) 0 · HTTP 0, 가격 통과 후보 corpcode_backfill_no_original.
//   - --disclosure-cache 로 그날 원문이 있는 캐시를 주면: 키 · HTTP 0 으로 앞으로 돈 단계와 같은 채점.
//   - --max-dart-calls 는 여전히 사용법 오류.
func TestRunKRFillsBackfillsSignalsCacheOnly(t *testing.T) {
	// 원문을 받아 둔 세계(앞으로 돈 11-16 신호 단계).
	src, d0, _ := krTwoDayWorld(t)
	if rc, _, errOut := src.run(t, atKST(d0, 15, 45), "--market", "KR", "--date", d0, "--stage", "fills"); rc != 0 {
		t.Fatalf("source fills rc %d %s", rc, errOut)
	}
	if rc, _, errOut := src.run(t, atKST(d0, 20, 30), "--market", "KR", "--date", d0, "--stage", "signals"); rc != 0 {
		t.Fatalf("source signals rc %d %s", rc, errOut)
	}
	fwd := src.stageInput(t, MarketKR, d0, stageSignals)
	if s := scoreOf(t, fwd, "000010"); s.Score == nil || len(s.Missing) != 0 {
		t.Fatalf("source score %+v", s)
	}
	for _, c := range []struct {
		name  string
		extra []string
		line  bool // stdout 메우기 결측 줄(design D12 추가 4)
		want  func(t *testing.T, in StageInput)
	}{
		{"no cache", nil, true, func(t *testing.T, in StageInput) {
			if s := scoreOf(t, in, "000010"); !slices.Equal(s.Missing, []string{discDocCorpCode + "_" + disclosureGapBackfill}) || candOf(t, in, "000010").DisclosureGap != disclosureGapBackfill {
				t.Errorf("record %+v", s)
			}
		}},
		{"cache", []string{"--disclosure-cache", src.discCache}, false, func(t *testing.T, in StageInput) {
			if jsonOf(t, scoreOf(t, in, "000010")) != jsonOf(t, scoreOf(t, fwd, "000010")) || jsonOf(t, candOf(t, in, "000010")) != jsonOf(t, candOf(t, fwd, "000010")) {
				t.Errorf("cache backfill %+v, want the forward score %+v", scoreOf(t, in, "000010"), scoreOf(t, fwd, "000010"))
			}
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			w, d0, d1 := krTwoDayWorld(t)
			if rc, _, errOut := w.run(t, atKST(d0, 15, 45), "--market", "KR", "--date", d0, "--stage", "fills"); rc != 0 {
				t.Fatalf("fills d0 rc %d %s", rc, errOut)
			}
			args := append([]string{"--market", "KR", "--date", d1, "--stage", "fills"}, c.extra...)
			if rc, _, errOut := w.run(t, atKST(d1, 15, 45), append(slices.Clone(args), "--max-dart-calls", "10")...); rc != 2 || !strings.Contains(errOut, "--max-dart-calls") {
				t.Errorf("fills with --max-dart-calls rc %d err %q, want usage error", rc, errOut)
			}
			rc, out, errOut := w.run(t, atKST(d1, 15, 45), args...)
			if rc != 0 {
				t.Fatalf("fills d1 rc %d out %q err %q", rc, out, errOut)
			}
			if w.disc.total() != 0 || w.discOpens != 0 || w.disc.keyed != 0 || strings.Contains(out, "공시 HTTP 시도") {
				t.Errorf("cache-only backfill: calls %d opens %d keyed %d stdout %q", w.disc.total(), w.discOpens, w.disc.keyed, out)
			}
			if line := "run: 공시 원문 없음(메우기) 1종목(KR " + d0 + "): 000010\n"; strings.Contains(out, line) != c.line || !c.line && strings.Contains(out, "공시 원문 없음") {
				t.Errorf("stdout %q, want the backfill-missing line %v", out, c.line)
			}
			c.want(t, w.stageInput(t, MarketKR, d0, stageSignals))
			verifyOK(t, w)
		})
	}
}

// usSkipWorld 는 US 수(12-02) · 목(12-03) · 금(12-04) 세계임: AAPL 은 12-03 에 가격 통과, NVDA 는 12-04 에 가격 통과(티커 표에 있고 문서는 404),
// 12-02 에는 통과 후보 없음. 달력은 12-16 까지 다음 영업일 사슬.
func usSkipWorld(t *testing.T) (*runWorld, []string) {
	t.Helper()
	all := daysEnding(t, "2026-12-04", 262)
	w := newRunWorld(t, nil)
	runDeps.disc = laneADisc{} // 레인 A 조립기(Lanes = A 만 — US 는 돎)
	f := w.f
	chain := append(slices.Clone(all[259:]), "2026-12-07", "2026-12-08", "2026-12-09", "2026-12-10", "2026-12-11", "2026-12-14", "2026-12-15", "2026-12-16")
	for i := 0; i+1 < len(chain); i++ {
		f.calendar["US|"+chain[i]] = usCalendarNextJSON(chain[i], chain[i+1])
	}
	f.oldCalendar = map[string]string{"US": chain[0]} // 옛 날짜는 평일 달력(r1j 창 확인 — 이 세계의 거래일은 평일)
	f.series[officialStockKey("ONEQ", "1d")] = runSeries(t, "USD", dailyAsBars(dailyFor(t, MarketUS, all, risingIndex(262))))
	var qqq []Bar // 갭 프록시 1분봉(D10 180)
	for _, d := range all[259:] {
		qqq = append(qqq, minuteDay(t, MarketUS, d, "100", nil)...)
	}
	f.series[officialStockKey("QQQ", "1m")] = runSeries(t, "USD", qqq)
	f.series[officialStockKey("AAPL", "1d")] = runSeries(t, "USD", dailyAsBars(dailyFor(t, MarketUS, all, append(laneAPullback(261), dspec{"1300", "1310", "1290", "1300", "1000"}))))
	f.series[officialStockKey("NVDA", "1d")] = runSeries(t, "USD", dailyAsBars(dailyFor(t, MarketUS, all, laneAPullback(262))))
	f.routes["/api/v1/stocks/all"] = func(q url.Values) string {
		if q.Get("market") != "NASDAQ" {
			// 목록은 비지 않게 둠(빈 목록은 후보군 확인 불가 — 리뷰 A④). NYSX 는 상세가 없어 후보군에 들지 않음.
			return `[{"symbol":"NYSX","name":"n","securityType":"STOCK","isCommonShare":true,"isinCode":"X0"}]`
		}
		return `[{"symbol":"AAPL","name":"n","securityType":"STOCK","isCommonShare":true,"isinCode":"X1"},{"symbol":"NVDA","name":"n","securityType":"STOCK","isCommonShare":true,"isinCode":"X2"}]`
	}
	f.routes["/api/v1/stocks"] = func(url.Values) string {
		return `[{"symbol":"AAPL","name":"n","market":"M","currency":"C","status":"ACTIVE","securityType":"STOCK","isCommonShare":true,"sharesOutstanding":"1000000"},` +
			`{"symbol":"NVDA","name":"n","market":"M","currency":"C","status":"ACTIVE","securityType":"STOCK","isCommonShare":true,"sharesOutstanding":"1000000"}]`
	}
	f.routes["/api/v1/prices"] = func(url.Values) string {
		return `[{"symbol":"AAPL","lastPrice":"10","currency":"C","timestamp":"2026-12-02T16:00:00-05:00"},{"symbol":"NVDA","lastPrice":"10","currency":"C","timestamp":"2026-12-02T16:00:00-05:00"}]`
	}
	w.disc.resp = usAAPLDocs(t, nil)
	return w, all[259:]
}

// TestRunUSSkippedDayIsBackfillPerStage 는 메우기 판정이 단계마다임을 고정함: 수요일 실행 뒤 목요일을 건너뛰고 금요일 20:00 ET(토 10:00 KST ·
// 토 01:00 UTC)에 돌리면 한 실행이 목요일 신호(메우기 — 티커 표 원문 없음, EDGAR 0)와 금요일 신호(앞으로 — EDGAR 호출)를 함께 씀.
// 실행 단위로 판정하면 목요일도 받고, UTC 날짜로 판정하면 금요일도 메우기가 됨.
func TestRunUSSkippedDayIsBackfillPerStage(t *testing.T) {
	w, d := usSkipWorld(t)
	wed, thu, fri := d[0], d[1], d[2]
	if rc, out, errOut := w.run(t, atKST(thu, 7, 0), "--market", "US", "--date", wed); rc != 0 {
		t.Fatalf("wed rc %d out %q err %q", rc, out, errOut)
	}
	if w.disc.total() != 0 {
		t.Fatalf("wed made %d EDGAR calls — no candidate should pass on %s", w.disc.total(), wed)
	}
	rc, out, errOut := w.run(t, atKST("2026-12-05", 10, 0), "--market", "US", "--date", fri)
	if rc != 0 {
		t.Fatalf("fri rc %d out %q err %q", rc, out, errOut)
	}
	// 메우기 결측 줄은 단계마다 — 목요일(메우기) 한 줄, 금요일(앞으로 돎)은 없음(design D12 추가 4).
	if strings.Count(out, "공시 원문 없음") != 1 || !strings.Contains(out, "run: 공시 원문 없음(메우기) 1종목(US "+thu+"): AAPL\n") {
		t.Errorf("stdout %q, want exactly the thursday backfill-missing line", out)
	}
	th := w.stageInput(t, MarketUS, thu, stageSignals)
	want := discDocTickers + "_" + disclosureGapBackfill
	if a, c := scoreOf(t, th, "AAPL"), candOf(t, th, "AAPL"); !slices.Equal(a.Missing, []string{want}) || a.USEarnings != want || c.DisclosureGap != disclosureGapBackfill || c.USEarningsWindow != nil {
		t.Errorf("thursday (backfill) AAPL %+v candidate %+v", a, c)
	}
	if f := form4Of(t, th, "AAPL"); f.Status != Form4StatusUnavailable || f.Reason != want {
		t.Errorf("thursday form 4 %+v", f)
	}
	fr := w.stageInput(t, MarketUS, fri, stageSignals)
	if n := scoreOf(t, fr, "NVDA"); !slices.Equal(n.Missing, []string{"companyfacts_http_status", "submissions_http_status"}) {
		t.Errorf("friday (forward) NVDA %+v, want its documents requested", n)
	}
	if w.disc.calls("company_tickers") != 1 || w.disc.calls("CIK0001045810") != 2 {
		t.Errorf("EDGAR requests %v", w.disc.seen)
	}
	verifyOK(t, w)
}

// TestRunUSFutureCalendarFailureMakesNoEDGARCall 는 US 미래 거래일(공식 달력) 일시 실패(5xx)와 인증 실패(401)면 EDGAR 호출 0 으로
// 신호 단계를 쓰지 않음을 고정함 — futureDays 의 두 갈래(Transient · AuthStopped)를 따로 잼(gstack 리뷰 testing).
func TestRunUSFutureCalendarFailureMakesNoEDGARCall(t *testing.T) {
	for _, code := range []int{http.StatusServiceUnavailable, http.StatusUnauthorized} {
		t.Run(http.StatusText(code), func(t *testing.T) {
			w, d := usSkipWorld(t)
			fri := d[2]
			w.f.fail = func(rw http.ResponseWriter, r *http.Request) bool {
				if strings.HasPrefix(r.URL.Path, "/api/v1/market-calendar/US") && r.URL.Query().Get("date") == "2026-12-07" {
					http.Error(rw, "fail", code)
					return true
				}
				return false
			}
			if code == http.StatusUnauthorized {
				w.tokenCode = code // 401 은 토큰 재발급 거절까지 가야 인증 걸쇠(run_cmd_test 의 인증 실패와 같은 손짓)
			}
			rc, _, errOut := w.run(t, atKST("2026-12-05", 10, 0), "--market", "US", "--date", fri)
			if rc != 1 || !strings.Contains(errOut, "future trading days") {
				t.Errorf("rc %d err %q, want the stage refused on the future calendar", rc, errOut)
			}
			if _, err := os.Stat(stagePath(w.state, MarketUS, fri, stageSignals, "inputs.json")); err == nil {
				t.Error("signals stage written")
			}
			if w.disc.total() != 0 {
				t.Errorf("EDGAR calls %d, want 0 (future days come first)", w.disc.total())
			}
		})
	}
}

// heldSpy 는 공급자가 조립기에 넘긴 세션 모드(보유 종목 · 메우기 여부)를 붙잡는 조립기임.
type heldSpy struct {
	held     []string
	backfill bool
	n        int
}

func (h *heldSpy) Assemble(_ context.Context, ds *discSession, _ *StageInput) error {
	h.held, h.backfill, h.n = slices.Clone(ds.held), ds.backfill, h.n+1
	return nil
}
func (*heldSpy) Lanes() (bool, bool) { return true, true }

// TestSupplierPassesHeldToDisclosureSession 은 공급자가 직전 원장의 그 시장 보유 · 대기 종목을 공시 세션에 넘김을 고정함(gstack 리뷰 testing —
// 보유 먼저 시험은 세션에 held 를 직접 넣어서 공급자 배관 한 줄이 빠져도 스위트가 통과했음, 변이 L19). 단계 날짜가 시계의 KST 오늘이면 메우기 아님.
func TestSupplierPassesHeldToDisclosureSession(t *testing.T) {
	day := "2025-10-27"
	w := newRunWorld(t, []string{day})
	a, _ := officialTestAdapter(t, w.f, 1000)
	s, err := newOfficialSupplier(context.Background(), a, lateRec(day), MarketKR, w.state, day, verifiedMarket{})
	if err != nil {
		t.Fatal(err)
	}
	spy := &heldSpy{}
	s.disc, s.ds = spy, &discSession{backfill: true}
	prev := NewLedger()
	prev.Accounts[0].Positions = []Position{{Market: MarketKR, Symbol: "000040"}, {Market: MarketUS, Symbol: "AAA"}}
	prev.Accounts[1].Orders = []Order{{Market: MarketKR, Symbol: "000020", Side: SideBuy}}
	if _, err := s.supply(prev, day, stageSignals); err != nil {
		t.Fatal(err)
	}
	if spy.n != 1 || !slices.Equal(spy.held, []string{"000020", "000040"}) || spy.backfill {
		t.Errorf("assembler saw held %v backfill %v (calls %d), want [000020 000040] and a forward stage", spy.held, spy.backfill, spy.n)
	}
}

// TestRunUSReportHeadHasEarningsReasonLine 은 W2b 생존 변이 p8: US 실적 구간 판정 까닭 줄이 리포트 머리에 실림을 고정함(줄 내용은 TestReportUSEarningsAndForm4Lines).
func TestRunUSReportHeadHasEarningsReasonLine(t *testing.T) {
	_, _, w := usLaneARun(t, false, false)
	if want := "- US 실적 구간 판정(가격 통과 후보, 종목 · 일 건수): outside_window 1\n"; !strings.Contains(reportOf(t, w, "2026-12-08"), want) {
		t.Errorf("report lacks %q", want)
	}
}

// TestSupplierFutureDaysStopsOnSameOrMalformedNext 는 W2b 생존 변이 s2 · s3: 다음 영업일이 같은 날이거나 날짜 모양이 깨졌으면 사슬이 거기서 멈춤
// (오류 아님 — 그 뒤는 미확인)을 고정함. 같은 날을 받으면 미래 거래일이 같은 날로 채워지고, 깨진 날짜는 달력 호출 오류가 됨.
func TestSupplierFutureDaysStopsOnSameOrMalformedNext(t *testing.T) {
	day := "2025-10-27"
	chain := []string{day, "2025-10-28", "2025-10-29", "2025-10-30", "2025-10-31", "2025-11-03", "2025-11-04", "2025-11-05", "2025-11-06"}
	for name, next := range map[string]string{"same day": "2025-10-29", "malformed": "2025-11-3"} {
		t.Run(name, func(t *testing.T) {
			w := newRunWorld(t, nil)
			for i := 0; i+1 < len(chain); i++ {
				w.f.calendar["US|"+chain[i]] = usCalendarNextJSON(chain[i], chain[i+1])
			}
			w.f.calendar["US|2025-10-29"] = usCalendarNextJSON("2025-10-29", next)
			a, _ := officialTestAdapter(t, w.f, 100)
			s, err := newOfficialSupplier(context.Background(), a, lateRec(day), MarketUS, w.state, day, verifiedMarket{})
			if err != nil {
				t.Fatal(err)
			}
			if got, err := s.futureDays(day); err != nil || !slices.Equal(got, chain[1:3]) {
				t.Errorf("chain %v err %v, want %v", got, err, chain[1:3])
			}
		})
	}
}
