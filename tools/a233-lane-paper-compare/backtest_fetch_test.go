package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/domain"
	"github.com/JungHoonGhae/tossinvest-cli/internal/official"
)

// 받기 묶음 시험(design D10 148). 실제 API 는 부르지 않음 — 가짜 전송(fetchWorld.RoundTrip)과 가짜 시계(쉬면 시계만 앞으로 감)로만 돎.

// fetchWorld 는 받기 한 실행의 바깥 세계임: 가짜 공식 서버(종목 · 지수 일봉 쪽, 후보군 경로), 가짜 시계, 쉰 시간 기록, 요청 기록.
type fetchWorld struct {
	t      *testing.T
	m      Market
	root   string
	cfg    string
	clock  time.Time
	sleeps []time.Duration
	series map[string]*officialSeries           // 종목 코드 또는 지수 이름 → 일봉 이력
	routes map[string]func(q url.Values) string // 후보군 경로 → result JSON
	hdr    http.Header                          // 정상 응답의 기본 헤더(nil = 한도 헤더 없음)
	// script 는 n 번째 요청(1부터)의 응답을 바꿈: code 0 이면 정상 응답, err 가 있으면 전송 오류.
	script func(n int, key string) (code int, hdr http.Header, err error)
	n      int
	log    []string // "키|before" — 키는 종목 코드 · 지수 이름 · 경로 · "token"
}

// fetchClock 은 시험의 「지금」 임(KST 2026-12-21 10:00 — 기준일 as_of 는 KR 2026-12-21, US 는 ET 2026-12-20).
var fetchClock = time.Date(2026, 12, 21, 10, 0, 0, 0, time.FixedZone("KST", 9*3600))

// fetchLimitHeader 는 한도 헤더 셋임.
func fetchLimitHeader(limit, remaining, reset string) http.Header {
	h := http.Header{}
	for k, v := range map[string]string{"X-RateLimit-Limit": limit, "X-RateLimit-Remaining": remaining, "X-RateLimit-Reset": reset} {
		if v != "-" {
			h.Set(k, v)
		}
	}
	return h
}

// fetchBars 는 마지막 봉이 last 인 n 개 일봉 이력임(하루 간격 — 주말을 가리지 않음).
func fetchBars(n int, last string) *officialSeries {
	end, err := time.ParseInLocation(time.DateOnly, last, officialTestKST)
	if err != nil {
		panic(err)
	}
	return officialDailySeries("KRW", end.AddDate(0, 0, -(n-1)), n)
}

// newFetchWorld 는 계획 파일(후보군 symbols, 기준일 = 시계의 그 시장 날짜)을 미리 써 둔 세계를 만듦 — 후보군 호출 없이 쪽 받기만 재는 시험용.
// symbols 가 nil 이면 계획을 쓰지 않음(후보군부터 짜는 시험). 지수와 종목은 기본으로 450봉(= 3쪽: 200 · 200 · 50, 마지막 쪽이 이력 끝)이고 마지막 봉은 기준일 다음 날임.
func newFetchWorld(t *testing.T, m Market, symbols ...string) *fetchWorld {
	t.Helper()
	w := &fetchWorld{t: t, m: m, root: t.TempDir(), cfg: r1d2Config(t, true), clock: fetchClock, series: map[string]*officialSeries{}, routes: map[string]func(url.Values) string{}}
	w.series[supplyIndex[m].symbol] = fetchBars(450, "2026-12-22")
	for _, s := range symbols {
		w.series[s] = fetchBars(450, "2026-12-22")
	}
	if symbols != nil {
		w.writePlan(symbols)
	}
	old := fetchDeps
	t.Cleanup(func() { fetchDeps = old })
	fetchDeps.now = func() time.Time { return w.clock }
	fetchDeps.sleep = func(_ context.Context, d time.Duration) error {
		w.sleeps = append(w.sleeps, d)
		w.clock = w.clock.Add(d)
		return nil
	}
	fetchDeps.base = func() http.RoundTripper { return w }
	fetchDeps.opts = []official.Option{official.WithBaseURL("http://fetch.test")}
	return w
}

func (w *fetchWorld) runDir() string { return filepath.Join(w.root, string(w.m), "r1") }

func (w *fetchWorld) writePlan(symbols []string) {
	w.t.Helper()
	dir := filepath.Join(w.runDir(), "fetch")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		w.t.Fatal(err)
	}
	plan := fetchPlan{Market: w.m, AsOf: w.clock.In(markets[w.m].loc).Format(time.DateOnly), Pages: fetchPages[w.m], Symbols: symbols}
	body, _ := json.Marshal(plan)
	if err := os.WriteFile(filepath.Join(dir, fetchPlanFile), body, 0o600); err != nil {
		w.t.Fatal(err)
	}
}

func (w *fetchWorld) RoundTrip(r *http.Request) (*http.Response, error) {
	w.n++
	q := r.URL.Query()
	key := "token"
	if r.Method == http.MethodGet {
		key = q.Get("symbol")
		if rest, ok := strings.CutPrefix(r.URL.Path, "/api/v1/market-indicators/"); ok {
			key = strings.TrimSuffix(rest, "/candles")
		}
		if _, ok := w.routes[r.URL.Path]; ok {
			key = r.URL.Path
		}
	}
	w.log = append(w.log, key+"|"+q.Get("before"))
	code, hdr := http.StatusOK, w.hdr
	if w.script != nil {
		c, h, err := w.script(w.n, key)
		if err != nil {
			return nil, err
		}
		if c != 0 {
			code = c
		}
		if h != nil {
			hdr = h
		}
	}
	if hdr == nil {
		hdr = http.Header{}
	}
	body := "{}"
	if code == http.StatusOK {
		switch s, route := w.series[key], w.routes[key]; {
		case route != nil:
			body = `{"result":` + route(q) + `}`
		case s != nil:
			count, _ := strconv.Atoi(q.Get("count"))
			body = string(s.page(w.t, q.Get("before"), count))
		default:
			code = http.StatusNotFound
		}
	}
	return &http.Response{StatusCode: code, Header: hdr.Clone(), Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
}

// run 은 받기 명령을 한 번 돌림(요청 기록 · 쉰 시간은 이어서 쌓임 — 실행별로 보려면 mark 로 자름).
func (w *fetchWorld) run() (int, string, string) {
	w.t.Helper()
	var out, errOut bytes.Buffer
	rc := cli([]string{"backtest-fetch", "--market", string(w.m), "--run-id", "r1", "--config-dir", w.cfg, "--root", w.root}, &out, &errOut)
	return rc, out.String(), errOut.String()
}

func (w *fetchWorld) lines() []fetchLine {
	w.t.Helper()
	ls, err := fetchReadLines(filepath.Join(w.runDir(), "fetch", fetchProgressFile))
	if err != nil {
		w.t.Fatal(err)
	}
	return ls
}

// kinds 는 원장에서 kind 줄만 고름.
func (w *fetchWorld) kinds(kind string) []fetchLine {
	var out []fetchLine
	for _, l := range w.lines() {
		if l.Kind == kind {
			out = append(out, l)
		}
	}
	return out
}

func (w *fetchWorld) stopReason() string {
	w.t.Helper()
	st := w.kinds("stop")
	if len(st) == 0 {
		w.t.Fatal("no stop line in the ledger")
	}
	return st[len(st)-1].Reason
}

func (w *fetchWorld) inputs() (BacktestInputs, bool) {
	w.t.Helper()
	raw, err := os.ReadFile(filepath.Join(w.runDir(), backtestInputsFile))
	if errors.Is(err, os.ErrNotExist) {
		return BacktestInputs{}, false
	}
	if err != nil {
		w.t.Fatal(err)
	}
	var in BacktestInputs
	if err := json.Unmarshal(raw, &in); err != nil {
		w.t.Fatal(err)
	}
	return in, true
}

func (w *fetchWorld) missing() []BacktestMissing {
	w.t.Helper()
	raw, err := os.ReadFile(filepath.Join(w.runDir(), "fetch", fetchMissingFile))
	if err != nil {
		w.t.Fatal(err)
	}
	var out []BacktestMissing
	if err := json.Unmarshal(raw, &out); err != nil {
		w.t.Fatal(err)
	}
	return out
}

func (w *fetchWorld) callLines() []fetchCall {
	w.t.Helper()
	raw, err := os.ReadFile(filepath.Join(w.root, fetchCallsFile))
	if err != nil {
		w.t.Fatal(err)
	}
	var out []fetchCall
	for _, l := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		var c fetchCall
		if err := json.Unmarshal([]byte(l), &c); err != nil {
			w.t.Fatalf("call line %q: %v", l, err)
		}
		out = append(out, c)
	}
	return out
}

func secs(ds []time.Duration) []int {
	out := make([]int, len(ds))
	for i, d := range ds {
		out[i] = int(d / time.Second)
	}
	return out
}

// TestFetchResumeSkipsLedgerPages 는 spec 「받기가 중간에 죽음」 임: 일부 쪽을 저장한 뒤 멈추고 다시 실행하면 진행 원장에 있는 쪽은 요청하지 않고 나머지만 요청하며,
// 끝내 못 받은 종목은 사유와 함께 빠진 범위 기록에 남음. 다음 쪽의 커서는 앞 쪽 응답의 nextBefore 임.
func TestFetchResumeSkipsLedgerPages(t *testing.T) {
	w := newFetchWorld(t, MarketKR, "AAA", "BBB", "GONE")
	delete(w.series, "GONE") // 404 — 끝내 못 받는 종목
	w.script = func(n int, key string) (int, http.Header, error) {
		if n == 5 { // 지수 3쪽 + AAA 1쪽 뒤, AAA 2쪽에서 서버 오류
			return http.StatusInternalServerError, nil, nil
		}
		return 0, nil, nil
	}
	rc, _, errOut := w.run()
	if rc != 1 || !strings.Contains(errOut, fetchIncomplete) {
		t.Fatalf("first run rc %d stderr %q, want 1 and %s", rc, errOut, fetchIncomplete)
	}
	first := slices.Clone(w.log)
	wantFirst := []string{"KOSPI|", "KOSPI|", "KOSPI|", "AAA|", "AAA|", "BBB|", "BBB|", "BBB|", "GONE|"}
	if len(first) != len(wantFirst) {
		t.Fatalf("first run requests %v, want %d", first, len(wantFirst))
	}
	for i, l := range first {
		if !strings.HasPrefix(l, wantFirst[i]) {
			t.Fatalf("first run request %d = %q, want prefix %q (all %v)", i, l, wantFirst[i], first)
		}
	}
	// 커서: 둘째 쪽의 before = 첫 쪽 응답의 nextBefore(이력 450봉의 250번째 봉 — 0부터 249).
	if want := "KOSPI|" + w.series["KOSPI"].bars[249].bar.Timestamp; first[1] != want || first[0] != "KOSPI|" {
		t.Errorf("index paging %q then %q, want %q", first[0], first[1], want)
	}
	in, ok := w.inputs()
	if !ok || len(in.Daily) != 1 || len(in.Daily["BBB"]) == 0 {
		t.Fatalf("after first run inputs ok=%v daily keys %d, want BBB only (AAA is half fetched, GONE not at all)", ok, len(in.Daily))
	}
	miss := w.missing()
	if len(miss) != 2 || miss[0].Symbol != "AAA" || miss[0].Reason != "official_server" || miss[1].Symbol != "GONE" || miss[1].Reason != "official_api_404" {
		t.Fatalf("missing %+v, want AAA official_server and GONE official_api_404", miss)
	}
	// AAA 는 한 쪽(가장 새 200봉)만 받음 — 빠진 구간은 지수 첫날부터 받은 가장 옛 봉 전날까지.
	if want := (BacktestMissing{Symbol: "AAA", From: "2025-09-29", To: "2026-06-05", Reason: "official_server"}); miss[0] != want {
		t.Errorf("AAA missing %+v, want %+v", miss[0], want)
	}
	if want := (BacktestMissing{Symbol: "GONE", From: "2025-09-29", To: "2026-12-20", Reason: "official_api_404"}); miss[1] != want {
		t.Errorf("GONE missing %+v, want %+v", miss[1], want)
	}

	// 다시 실행: 서버는 정상. 원장에 있는 쪽(지수 3 · AAA 1 · BBB 3)은 요청하지 않고 AAA 의 2 · 3쪽과 GONE 만 요청함.
	w.script, w.log = nil, nil
	rc, _, _ = w.run()
	if rc != 1 { // GONE 은 여전히 404
		t.Fatalf("second run rc %d, want 1 (GONE still fails)", rc)
	}
	aaa := w.series["AAA"].bars
	want := []string{"AAA|" + aaa[249].bar.Timestamp, "AAA|" + aaa[49].bar.Timestamp, "GONE|"}
	if !slices.Equal(w.log, want) {
		t.Fatalf("second run requests %v, want only the pages the ledger lacks %v", w.log, want)
	}
	in, _ = w.inputs()
	if len(in.Daily) != 2 || len(in.Daily["AAA"]) != 448 || len(in.Daily["BBB"]) != 448 || len(in.IndexDaily) != 448 {
		t.Errorf("after resume: AAA %d BBB %d index %d bars, want 448 each (450 minus the two bars on or after the as-of day)", len(in.Daily["AAA"]), len(in.Daily["BBB"]), len(in.IndexDaily))
	}
	if miss := w.missing(); len(miss) != 1 || miss[0].Symbol != "GONE" {
		t.Errorf("missing after resume %+v, want GONE only", miss)
	}
	// 셋째 실행: GONE 이 생김 → 남은 것 없음, 종료 코드 0.
	w.series["GONE"] = fetchBars(10, "2026-12-22")
	w.log = nil
	if rc, out, errOut := w.run(); rc != 0 || !slices.Equal(w.log, []string{"GONE|"}) || !strings.Contains(out, "backtest --market KR") {
		t.Errorf("third run rc %d requests %v stdout %q stderr %q, want 0 · GONE only · the next command", rc, w.log, out, errOut)
	}
	if w.stopReason() != fetchDone {
		t.Errorf("stop reason %q, want %s", w.stopReason(), fetchDone)
	}
}

// TestFetchPageBounds 는 쪽 수의 두 끝을 고정함: 이력이 끝난 쪽(nextBefore 없음) 뒤에는 요청하지 않고, 이력이 길어도 시장별 쪽 수(KR 5 · US 4)를 넘지 않음.
func TestFetchPageBounds(t *testing.T) {
	for _, m := range []Market{MarketKR, MarketUS} {
		w := newFetchWorld(t, m, "SHORT", "LONG")
		w.series["SHORT"] = fetchBars(250, "2026-12-22") // 2쪽에서 이력 끝
		w.series["LONG"] = fetchBars(2000, "2026-12-22") // 10쪽 분량
		if rc, _, errOut := w.run(); rc != 0 {
			t.Fatalf("%s rc %d stderr %q", m, rc, errOut)
		}
		count := map[string]int{}
		for _, l := range w.log {
			count[strings.SplitN(l, "|", 2)[0]]++
		}
		if count["SHORT"] != 2 || count["LONG"] != fetchPages[m] {
			t.Errorf("%s requests SHORT %d LONG %d, want 2 and %d", m, count["SHORT"], count["LONG"], fetchPages[m])
		}
		in, _ := w.inputs()
		if got, want := len(in.Daily["LONG"]), fetchPages[m]*officialPageSize-2; got != want {
			t.Errorf("%s LONG bars %d, want %d", m, got, want)
		}
	}
	if fetchPages[MarketKR] != 5 || fetchPages[MarketUS] != 4 {
		t.Errorf("page counts %v, want KR 5 · US 4 (design D11)", fetchPages)
	}
}

// TestFetchCheckpointIntegrity 는 이어받기가 원장만 믿지 않음을 고정함: 쪽 파일이 없거나 바이트가 원장의 SHA-256 과 다르면 그 쪽부터 다시 받고(앞 쪽은 다시 받지 않음),
// 쪽 파일을 쓰지 못하면 원장에 그 쪽 줄을 남기지 않음(원장 줄은 파일 뒤에 씀).
func TestFetchCheckpointIntegrity(t *testing.T) {
	for _, damage := range []string{"corrupt", "delete"} {
		w := newFetchWorld(t, MarketKR, "AAA", "BBB")
		if rc, _, errOut := w.run(); rc != 0 {
			t.Fatalf("rc %d stderr %q", rc, errOut)
		}
		p := filepath.Join(w.runDir(), "fetch", "AAA", "2.json")
		raw, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		var page officialRawPage
		if err := json.Unmarshal(raw, &page); err != nil || page.Result == nil || len(*page.Result.Candles) != 200 {
			t.Fatalf("checkpoint is not the raw response page: %v", err)
		}
		if damage == "corrupt" {
			err = os.WriteFile(p, bytes.Replace(raw, []byte(`"closePrice":"`), []byte(`"closePrice":"9`), 1), 0o600)
		} else {
			err = os.Remove(p)
		}
		if err != nil {
			t.Fatal(err)
		}
		w.log = nil
		if rc, _, errOut := w.run(); rc != 0 {
			t.Fatalf("%s: resume rc %d stderr %q", damage, rc, errOut)
		}
		aaa := w.series["AAA"].bars
		if want := []string{"AAA|" + aaa[249].bar.Timestamp, "AAA|" + aaa[49].bar.Timestamp}; !slices.Equal(w.log, want) {
			t.Errorf("%s: resume requests %v, want AAA pages 2 and 3 only %v", damage, w.log, want)
		}
		if got, _ := os.ReadFile(p); !bytes.Equal(got, raw) {
			t.Errorf("%s: page 2 was not restored to the fetched bytes", damage)
		}
		in, _ := w.inputs()
		if len(in.Daily["AAA"]) != 448 {
			t.Errorf("%s: AAA bars %d, want 448", damage, len(in.Daily["AAA"]))
		}
		if len(in.Sources) != 9 {
			t.Errorf("%s: sources %d, want 9 (3 series × 3 pages, one line per page in use)", damage, len(in.Sources))
		}
	}
	// 쪽 파일 자리에 폴더가 있으면 저장이 실패함 → 오류로 끝나고 원장에 그 쪽 줄이 없음.
	w := newFetchWorld(t, MarketKR, "AAA")
	if err := os.MkdirAll(filepath.Join(w.runDir(), "fetch", fetchIndexDir, "1.json", "x"), 0o700); err != nil {
		t.Fatal(err)
	}
	if rc, _, errOut := w.run(); rc != 1 || errOut == "" {
		t.Fatalf("save failure rc %d stderr %q, want 1 with a message", rc, errOut)
	}
	if pages := w.kinds("page"); len(pages) != 0 || w.n != 1 {
		t.Errorf("save failure left %d page lines after %d requests, want 0 lines and 1 request", len(pages), w.n)
	}
}

// TestFetchGateDailyCap 는 하루(KST 날짜) 1,500 호출 상한을 고정함: 원장의 오늘 줄을 이어서 세고(다시 시작해도 0 으로 안 돌아감), 다른 날 줄은 세지 않으며,
// 날짜는 KST 로 읽고, 다른 시장 · 다른 실행의 줄도 같이 셈. 닿으면 보내지 않고 daily_cap_reached 로 멈춤.
func TestFetchGateDailyCap(t *testing.T) {
	if fetchDailyCap != 1500 {
		t.Fatalf("daily cap %d, want 1500 (design D11)", fetchDailyCap)
	}
	line := func(at, market string) string {
		b, _ := json.Marshal(fetchCall{At: at, Market: market, RunID: "old", Endpoint: "official/candles"})
		return string(b) + "\n"
	}
	w := newFetchWorld(t, MarketKR, "AAA")
	var pre strings.Builder
	for i := 0; i < 700; i++ {
		pre.WriteString(line("2026-12-21T09:00:00+09:00", "KR"))
		pre.WriteString(line("2026-12-20T16:30:00Z", "US")) // UTC 로는 20일이지만 KST 로 21일 01:30 — 오늘, 다른 시장
		pre.WriteString(line("2026-12-20T23:59:59+09:00", "KR"))
		pre.WriteString(line("2026-12-20T14:59:59Z", "KR")) // KST 20일 23:59:59 — 어제
	}
	for i := 0; i < 98; i++ {
		pre.WriteString(line("2026-12-21T00:00:00+09:00", "KR"))
	}
	if err := os.WriteFile(filepath.Join(w.root, fetchCallsFile), []byte(pre.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	rc, _, errOut := w.run()
	if rc != 1 || !strings.Contains(errOut, fetchStopDailyCap) || w.stopReason() != fetchStopDailyCap {
		t.Fatalf("rc %d stderr %q stop %q, want 1 and %s", rc, errOut, w.stopReason(), fetchStopDailyCap)
	}
	if w.n != 2 {
		t.Errorf("sent %d requests with 1,498 already used today, want exactly 2", w.n)
	}
	today := 0
	for _, c := range w.callLines() {
		at, err := time.Parse(time.RFC3339, c.At)
		if err != nil {
			t.Fatal(err)
		}
		if at.In(kst).Format(time.DateOnly) == "2026-12-21" {
			today++
		}
	}
	if today != 1500 {
		t.Errorf("today's call lines %d, want 1500", today)
	}
	if got := w.callLines(); got[len(got)-1].Market != "KR" || got[len(got)-1].RunID != "r1" || got[len(got)-1].Endpoint != "official/market-indicator-candles" {
		t.Errorf("last call line %+v, want this run's index request", got[len(got)-1])
	}
	// 다음 날: 어제 줄 1,500 은 세지 않음 — 끝까지 받음.
	w.clock, w.n = w.clock.AddDate(0, 0, 1), 0
	if rc, _, errOut := w.run(); rc != 0 || w.n != 4 {
		t.Errorf("next day rc %d requests %d stderr %q, want 0 and the 4 remaining pages", rc, w.n, errOut)
	}
	if st := w.kinds("stop"); st[0].Calls != 2 || st[1].Calls != 4 {
		t.Errorf("stop lines carry calls %d and %d, want 2 and 4", st[0].Calls, st[1].Calls)
	}
}

// TestFetchGateWritesCallBeforeSending 은 호출 줄을 보내기 전에 적음을 고정함: 전송이 실패해도 그 요청의 줄이 남고(덜 세지 않음), 줄을 적지 못하면 보내지 않고 멈춤.
func TestFetchGateWritesCallBeforeSending(t *testing.T) {
	w := newFetchWorld(t, MarketKR, "AAA")
	atSend := -1
	w.script = func(int, string) (int, http.Header, error) {
		atSend = len(w.callLines()) // 전송이 불린 순간의 원장 줄 수 — 이 요청의 줄이 이미 있어야 함
		return 0, nil, errors.New("dial failed")
	}
	if rc, _, _ := w.run(); rc != 1 || w.stopReason() != fetchStopIndex {
		t.Fatalf("rc %d stop %q, want 1 and %s", rc, w.stopReason(), fetchStopIndex)
	}
	if got := w.callLines(); len(got) != 1 || w.n != 1 {
		t.Errorf("call lines %d after %d failed sends, want 1 and 1", len(got), w.n)
	}
	if atSend != 1 {
		t.Errorf("call lines on disk when the request was sent: %d, want 1 (the line is written first)", atSend)
	}
	// 원장에 못 적는 문: 닫힌 파일.
	f, err := os.CreateTemp(t.TempDir(), "calls")
	if err != nil {
		t.Fatal(err)
	}
	f.Close()
	base := &r1d2Count{}
	g := &fetchGate{next: base, now: func() time.Time { return fetchClock }, calls: f, day: "2026-12-21", slow: 1}
	req, _ := http.NewRequest(http.MethodGet, "http://fetch.test/api/v1/candles", nil)
	if _, err := g.RoundTrip(req); err == nil || base.n != 0 || g.stop != fetchStopLedger {
		t.Errorf("unwritable ledger: err %v base requests %d stop %q, want refused · 0 · %s", err, base.n, g.stop, fetchStopLedger)
	}
	if _, err := g.RoundTrip(req); err == nil || base.n != 0 {
		t.Errorf("after the ledger stop: err %v base requests %d, want still refused", err, base.n)
	}
}

// TestFetchGate401StopsEverything 은 「401 즉시 멈춤 · 토큰 재발급 반복 금지」 를 고정함: GET 이 401 을 받으면 그 뒤로 서버에 닿는 요청이 0 임
// (공식 클라이언트가 401 뒤에 하려는 토큰 발급 POST 와 재시도 GET 을 문이 보내지 않음). 사유는 stopped_401.
func TestFetchGate401StopsEverything(t *testing.T) {
	w := newFetchWorld(t, MarketKR, "AAA", "BBB")
	w.script = func(n int, _ string) (int, http.Header, error) {
		if n == 2 {
			return http.StatusUnauthorized, nil, nil
		}
		return 0, nil, nil
	}
	rc, _, errOut := w.run()
	if rc != 1 || w.stopReason() != fetchStop401 || !strings.Contains(errOut, fetchStop401) {
		t.Fatalf("rc %d stop %q stderr %q, want 1 and %s", rc, w.stopReason(), errOut, fetchStop401)
	}
	if w.n != 2 || slices.Contains(w.log, "token|") {
		t.Errorf("requests after the 401: total %d log %v, want 2 and no token POST", w.n, w.log)
	}
	if len(w.kinds("backoff")) != 0 {
		t.Errorf("401 was retried with a backoff: %+v", w.kinds("backoff"))
	}
	for _, s := range []string{"token", officialTestToken, r1d2Token, r1d2Secret} {
		if s != "token" && strings.Contains(errOut, s) {
			t.Errorf("stderr carries a secret marker %q", s)
		}
	}
}

// TestFetchGateTokenFailureStops 는 토큰 발급 POST 가 실패하면(2xx 밖 · 전송 오류) 그 뒤 요청을 보내지 않음을 고정함(다음 호출마다 키 · 비밀키를 실은 POST 를 되풀이하지 않음).
func TestFetchGateTokenFailureStops(t *testing.T) {
	for _, c := range []struct {
		name string
		code int
		err  error
	}{{"500", http.StatusInternalServerError, nil}, {"302", http.StatusFound, nil}, {"transport", 0, errors.New("dial failed")}, {"200 without a token", 0, nil}} {
		// 계획이 있는 실행(첫 호출 = 지수 쪽)과 없는 실행(첫 호출 = 후보군 목록) 둘 다.
		for _, symbols := range [][]string{{"AAA"}, nil} {
			w := newFetchWorld(t, MarketKR, symbols...)
			w.cfg = r1d2Config(t, false) // 만료된 토큰 캐시 — 첫 호출이 발급 POST 부터 함
			w.script = func(int, string) (int, http.Header, error) { return c.code, nil, c.err }
			if c.code == 0 && c.err == nil {
				w.routes["token"] = func(url.Values) string { return "{}" } // 2xx 인데 access_token 이 없는 본문
			}
			rc, _, errOut := w.run()
			if rc != 1 || w.stopReason() != fetchStopToken || !strings.Contains(errOut, fetchStopToken) {
				t.Fatalf("%s (plan %v): rc %d stop %q stderr %q, want 1 and %s", c.name, symbols != nil, rc, w.stopReason(), errOut, fetchStopToken)
			}
			if !slices.Equal(w.log, []string{"token|"}) {
				t.Errorf("%s (plan %v): requests %v, want the one token POST only", c.name, symbols != nil, w.log)
			}
		}
	}
	// 문만 따로 잼: 위 실행들에서는 고리의 tokenFailed 가 같은 걸쇠를 걸어 문 쪽 판정을 지워도 결과가 같음(변이 F07 이 살아남은 자리).
	// 문은 고리가 불러 주지 않아도 닫혀야 하므로 — 새 호출 자리가 tokenFailed 를 빠뜨려도 — 전송 계층에서 직접 확인함.
	for name, answer := range map[string]runRoundTrip{
		"500": func(r *http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: http.StatusInternalServerError, Header: http.Header{}, Body: io.NopCloser(strings.NewReader("")), Request: r}, nil
		},
		"transport": func(*http.Request) (*http.Response, error) { return nil, errors.New("dial failed") },
	} {
		f, err := os.CreateTemp(t.TempDir(), "calls")
		if err != nil {
			t.Fatal(err)
		}
		sent := 0
		g := &fetchGate{next: runRoundTrip(func(r *http.Request) (*http.Response, error) { sent++; return answer(r) }),
			now: func() time.Time { return fetchClock }, calls: f, day: "2026-12-21", slow: 1}
		post, _ := http.NewRequest(http.MethodPost, "http://fetch.test/oauth2/token", nil)
		g.RoundTrip(post)
		if g.stop != fetchStopToken {
			t.Errorf("gate alone, token POST %s: stop %q, want %s", name, g.stop, fetchStopToken)
		}
		get, _ := http.NewRequest(http.MethodGet, "http://fetch.test/api/v1/candles", nil)
		if _, err := g.RoundTrip(get); err == nil || sent != 1 {
			t.Errorf("gate alone, after a failed token POST (%s): err %v requests sent %d, want refused and 1", name, err, sent)
		}
		f.Close()
	}
}

// TestFetchReadLimits 는 한도 헤더 셋의 판정을 고정함: 셋 다 있고 정수이고 Limit ≥ 1 · Remaining ≥ 0 · Reset ≥ 0 일 때만 「앎」.
func TestFetchReadLimits(t *testing.T) {
	for _, c := range []struct {
		limit, remaining, reset string
		want                    fetchLimits
	}{
		{"10", "9", "1", fetchLimits{ok: true, limit: 10, remaining: 9, reset: 1}},
		{"1", "0", "0", fetchLimits{ok: true, limit: 1, remaining: 0, reset: 0}},
		{"-", "9", "1", fetchLimits{}}, {"10", "-", "1", fetchLimits{}}, {"10", "9", "-", fetchLimits{}},
		{"", "9", "1", fetchLimits{}}, {"10", "", "1", fetchLimits{}}, {"10", "9", "", fetchLimits{}},
		{"1.5", "9", "1", fetchLimits{}}, {"10", "many", "1", fetchLimits{}}, {"10", "9", "0.5", fetchLimits{}},
		{"0", "9", "1", fetchLimits{}}, {"-1", "9", "1", fetchLimits{}}, {"10", "-1", "1", fetchLimits{}}, {"10", "9", "-1", fetchLimits{}},
	} {
		if got := fetchReadLimits(fetchLimitHeader(c.limit, c.remaining, c.reset)); got != c.want {
			t.Errorf("limits %q %q %q = %+v, want %+v", c.limit, c.remaining, c.reset, got, c.want)
		}
	}
}

// TestFetchPacingKnownLimit 는 한도를 아는 모드의 간격을 고정함: 간격 = 2초 ÷ (그 실행에서 본 가장 작은 Limit) — 실측 한도의 절반 이하.
// 더 큰 Limit 이 뒤에 와도 빨라지지 않고, Remaining 이 0 이면 Reset 초를 쉼.
func TestFetchPacingKnownLimit(t *testing.T) {
	w := newFetchWorld(t, MarketKR, "AAA")
	w.script = func(n int, _ string) (int, http.Header, error) {
		switch {
		case n == 1:
			return 0, fetchLimitHeader("4", "3", "1"), nil // 지수 묶음 — 간격 0.5초
		case n == 4:
			return 0, fetchLimitHeader("1", "0", "7"), nil // 종목 묶음의 Limit 1 · 남은 것 0 — Reset 7초
		case n == 5:
			return 0, fetchLimitHeader("8", "7", "1"), nil // 더 큰 Limit — 가장 작은 값(1)을 그대로 씀
		}
		return 0, fetchLimitHeader("4", "3", "1"), nil
	}
	if rc, _, errOut := w.run(); rc != 0 {
		t.Fatalf("rc %d stderr %q", rc, errOut)
	}
	want := []time.Duration{500 * time.Millisecond, 500 * time.Millisecond, 500 * time.Millisecond, 7 * time.Second, 2 * time.Second}
	if !slices.Equal(w.sleeps, want) {
		t.Errorf("sleeps %v, want %v", w.sleeps, want)
	}
	modes := w.kinds("mode")
	if len(modes) != 2 || modes[0].Mode != fetchModeKnown || modes[0].Limit != 4 || modes[1].Mode != fetchModeKnown || modes[1].Limit != 1 {
		t.Errorf("mode lines %+v, want known 4 then known 1", modes)
	}
	in, _ := w.inputs()
	if in.Fetch == nil || in.Fetch.Mode != fetchModeKnown || in.Fetch.Limit != 1 || in.Fetch.Backoffs != 0 || in.Fetch.Calls != 6 || in.Fetch.ElapsedSeconds != 10 || in.Fetch.AsOf != "2026-12-21" {
		t.Errorf("fetch summary %+v, want known · limit 1 · 0 backoffs · 6 calls · 10 s · as-of 2026-12-21", in.Fetch)
	}
}

// TestFetchPacingUnknownLimit 는 한도 미상 모드를 고정함: 헤더가 하나라도 빠지면 초당 1회로 가고, 한 번 미상이 되면 뒤에 헤더가 와도 그 실행은 미상 그대로임.
func TestFetchPacingUnknownLimit(t *testing.T) {
	w := newFetchWorld(t, MarketKR, "AAA")
	w.script = func(n int, _ string) (int, http.Header, error) {
		switch n {
		case 1:
			return 0, fetchLimitHeader("100", "99", "1"), nil // 앎 — 간격 0.02초
		case 2:
			return 0, fetchLimitHeader("100", "-", "1"), nil // Remaining 없음 — 미상
		}
		return 0, fetchLimitHeader("100", "99", "1"), nil // 다시 와도 미상 그대로
	}
	if rc, _, errOut := w.run(); rc != 0 {
		t.Fatalf("rc %d stderr %q", rc, errOut)
	}
	want := []time.Duration{20 * time.Millisecond, time.Second, time.Second, time.Second, time.Second}
	if !slices.Equal(w.sleeps, want) {
		t.Errorf("sleeps %v, want %v", w.sleeps, want)
	}
	if modes := w.kinds("mode"); len(modes) != 2 || modes[0].Mode != fetchModeKnown || modes[1].Mode != fetchModeUnknown {
		t.Errorf("mode lines %+v, want known then unknown and nothing after", modes)
	}
	in, _ := w.inputs()
	if in.Fetch == nil || in.Fetch.Mode != fetchModeUnknown {
		t.Errorf("fetch summary %+v, want unknown (one unknown response makes the run unknown)", in.Fetch)
	}
	// 헤더가 아예 없는 서버: 첫 호출 뒤부터 1초.
	w = newFetchWorld(t, MarketKR, "AAA")
	if rc, _, errOut := w.run(); rc != 0 {
		t.Fatalf("rc %d stderr %q", rc, errOut)
	}
	if want := []time.Duration{time.Second, time.Second, time.Second, time.Second, time.Second}; !slices.Equal(w.sleeps, want) {
		t.Errorf("no headers: sleeps %v, want %v", w.sleeps, want)
	}
}

// TestFetchRetry429KnownLimit 은 한도를 아는 모드의 429 를 고정함: Reset 초를 쉬고 같은 요청을 다시 하며, 연속 세 번째 429 에서 멈춤(stopped_429 — 쉼은 두 번).
// 회복하면 평상 간격이 두 배가 됨.
func TestFetchRetry429KnownLimit(t *testing.T) {
	ok := fetchLimitHeader("2", "1", "1") // 간격 1초
	w := newFetchWorld(t, MarketKR, "AAA")
	w.hdr = ok
	w.script = func(n int, _ string) (int, http.Header, error) {
		if n == 2 || n == 3 {
			return http.StatusTooManyRequests, fetchLimitHeader("2", "0", "9"), nil
		}
		return 0, nil, nil
	}
	if rc, _, errOut := w.run(); rc != 0 {
		t.Fatalf("rc %d stderr %q", rc, errOut)
	}
	if w.log[1] != w.log[2] || w.log[2] != w.log[3] || w.log[1] == w.log[0] {
		t.Errorf("requests %v, want the second page asked three times with the same cursor", w.log[:4])
	}
	if want := []int{1, 9, 9, 2, 2, 2, 2}; !slices.Equal(secs(w.sleeps), want) {
		t.Errorf("sleeps %v s, want %v (Reset twice, then the doubled interval)", secs(w.sleeps), want)
	}
	if b := w.kinds("backoff"); len(b) != 2 || b[0].Status != 429 || b[0].WaitSeconds != 9 || b[0].Symbol != fetchIndexDir || b[0].Page != 2 {
		t.Errorf("backoff lines %+v, want two 429 waits of 9 s on the index page 2", b)
	}
	in, _ := w.inputs()
	if in.Fetch.Backoffs != 2 {
		t.Errorf("fetch summary backoffs %d, want 2", in.Fetch.Backoffs)
	}

	w = newFetchWorld(t, MarketKR, "AAA")
	w.hdr = ok
	w.script = func(n int, _ string) (int, http.Header, error) {
		if n >= 2 {
			return http.StatusTooManyRequests, fetchLimitHeader("2", "0", "9"), nil
		}
		return 0, nil, nil
	}
	if rc, _, _ := w.run(); rc != 1 || w.stopReason() != fetchStop429 {
		t.Fatalf("rc %d stop %q, want 1 and %s", rc, w.stopReason(), fetchStop429)
	}
	if w.n != 4 || !slices.Equal(secs(w.sleeps), []int{1, 9, 9}) {
		t.Errorf("three 429s in a row: requests %d sleeps %v s, want 4 requests and 1 · 9 · 9", w.n, secs(w.sleeps))
	}
}

// TestFetchRetryLadder 는 사다리를 고정함: 403(어느 모드든)과 한도 미상의 429 는 1 → 2 → 4 → 8 → 16 → 32 → 60초를 쉬며 같은 요청을 다시 하고,
// 60초 뒤에도 실패하면 멈춤 — 403 은 stopped_403, 429 는 stopped_429. 회복하면 평상 간격이 두 배.
func TestFetchRetryLadder(t *testing.T) {
	ladder := []int{1, 2, 4, 8, 16, 32, 60}
	if got := fetchBackoff; !slices.Equal(got, ladder) {
		t.Fatalf("ladder %v, want %v (design D11)", got, ladder)
	}
	for _, c := range []struct {
		name   string
		hdr    http.Header
		code   int
		fails  int // 지수 1쪽이 이만큼 실패한 뒤 성공(8 이상이면 끝까지 실패)
		stop   string
		sleeps []int
	}{
		{"403 unknown recovers", nil, http.StatusForbidden, 7, "", []int{1, 2, 4, 8, 16, 32, 60, 2, 2, 2, 2, 2}},
		{"403 unknown stops", nil, http.StatusForbidden, 99, fetchStop403, ladder},
		{"429 unknown stops", nil, http.StatusTooManyRequests, 99, fetchStop429, ladder},
		{"429 unknown recovers early", nil, http.StatusTooManyRequests, 2, "", []int{1, 2, 2, 2, 2, 2, 2}},
		{"403 known stops", fetchLimitHeader("2", "1", "1"), http.StatusForbidden, 99, fetchStop403, ladder},
	} {
		w := newFetchWorld(t, MarketKR, "AAA")
		w.hdr = c.hdr
		w.script = func(n int, _ string) (int, http.Header, error) {
			if n <= c.fails {
				return c.code, http.Header{}, nil
			}
			return 0, nil, nil
		}
		rc, _, _ := w.run()
		if c.stop == "" && rc != 0 || c.stop != "" && (rc != 1 || w.stopReason() != c.stop) {
			t.Errorf("%s: rc %d stop %q, want %q", c.name, rc, w.stopReason(), c.stop)
		}
		if !slices.Equal(secs(w.sleeps), c.sleeps) {
			t.Errorf("%s: sleeps %v s, want %v", c.name, secs(w.sleeps), c.sleeps)
		}
		if c.stop != "" && w.n != len(ladder)+1 {
			t.Errorf("%s: requests %d, want %d (the first try and one per rung)", c.name, w.n, len(ladder)+1)
		}
		if b := w.kinds("backoff"); len(b) != min(c.fails, len(ladder)) || b[0].Status != c.code {
			t.Errorf("%s: backoff lines %d status %d, want %d lines of %d", c.name, len(b), b[0].Status, min(c.fails, len(ladder)), c.code)
		}
	}
	// 유효한 헤더가 없는 429 는 한도를 알던 실행도 미상으로 바꿈.
	w := newFetchWorld(t, MarketKR, "AAA")
	w.hdr = fetchLimitHeader("100", "99", "1")
	w.script = func(n int, _ string) (int, http.Header, error) {
		if n == 2 {
			return http.StatusTooManyRequests, http.Header{}, nil
		}
		return 0, nil, nil
	}
	if rc, _, _ := w.run(); rc != 0 {
		t.Fatalf("rc %d", rc)
	}
	if modes := w.kinds("mode"); len(modes) != 2 || modes[1].Mode != fetchModeUnknown {
		t.Errorf("mode lines %+v, want known then unknown", modes)
	}
	if got := secs(w.sleeps[1:]); !slices.Equal(got, []int{1, 2, 2, 2, 2}) {
		t.Errorf("sleeps after the bare 429 %v s, want the first rung then the doubled one-second interval", got)
	}
}

// TestFetchFailuresSkipAndStop 은 재시도하지 않는 실패를 고정함: 5xx · 4xx · 전송 오류는 그 종목을 건너뛰고(요청 한 번) 다음 종목으로 가며,
// 연속 세 종목이 실패하면 멈추고(stopped_errors — 남은 종목을 부르지 않음), 지수가 실패하면 바로 멈춤(stopped_index).
func TestFetchFailuresSkipAndStop(t *testing.T) {
	w := newFetchWorld(t, MarketKR, "A1", "B2", "C3", "D4", "E5", "F6", "G7")
	bad := map[string]int{"A1": http.StatusInternalServerError, "C3": http.StatusBadRequest, "D4": http.StatusBadGateway, "E5": http.StatusServiceUnavailable}
	w.script = func(_ int, key string) (int, http.Header, error) { return bad[key], nil, nil }
	rc, _, _ := w.run()
	if rc != 1 || w.stopReason() != fetchStopErrors {
		t.Fatalf("rc %d stop %q, want 1 and %s", rc, w.stopReason(), fetchStopErrors)
	}
	count := map[string]int{}
	for _, l := range w.log {
		count[strings.SplitN(l, "|", 2)[0]]++
	}
	for sym, want := range map[string]int{"A1": 1, "B2": 3, "C3": 1, "D4": 1, "E5": 1, "F6": 0, "G7": 0} {
		if count[sym] != want {
			t.Errorf("%s requested %d times, want %d (all %v)", sym, count[sym], want, count)
		}
	}
	fails := w.kinds("fail")
	if len(fails) != 4 || fails[0].Symbol != "A1" || fails[0].Reason != "official_server" || fails[1].Symbol != "C3" || fails[1].Reason != "official_api_400" {
		t.Errorf("fail lines %+v, want A1 official_server · C3 official_api_400 · D4 · E5", fails)
	}
	miss := map[string]string{}
	for _, m := range w.missing() {
		miss[m.Symbol] = m.Reason
	}
	if want := map[string]string{"A1": "official_server", "C3": "official_api_400", "D4": "official_server", "E5": "official_server", "F6": fetchStopErrors, "G7": fetchStopErrors}; fmt.Sprint(miss) != fmt.Sprint(want) {
		t.Errorf("missing reasons %v, want %v", miss, want)
	}
	// 실패가 띄엄띄엄이면 끝까지 가고 incomplete.
	w = newFetchWorld(t, MarketKR, "A1", "B2", "C3", "D4")
	w.script = func(_ int, key string) (int, http.Header, error) {
		return map[string]int{"A1": 500, "B2": 500, "D4": 500}[key], nil, nil
	}
	if rc, _, _ := w.run(); rc != 1 || w.stopReason() != fetchIncomplete || w.n != 3+1+1+3+1 {
		t.Errorf("scattered failures: rc %d stop %q requests %d, want 1 · %s · 9", rc, w.stopReason(), w.n, fetchIncomplete)
	}
	// 지수 실패: 종목을 하나도 부르지 않고 입력 파일도 쓰지 않음.
	w = newFetchWorld(t, MarketKR, "A1")
	w.script = func(n int, _ string) (int, http.Header, error) {
		if n == 2 {
			return http.StatusInternalServerError, nil, nil
		}
		return 0, nil, nil
	}
	rc, _, _ = w.run()
	if rc != 1 || w.stopReason() != fetchStopIndex || w.n != 2 {
		t.Errorf("index failure: rc %d stop %q requests %d, want 1 · %s · 2", rc, w.stopReason(), w.n, fetchStopIndex)
	}
	if _, ok := w.inputs(); ok {
		t.Errorf("inputs.json written without a complete index")
	}
	if miss := w.missing(); len(miss) != 1 || miss[0].Symbol != "A1" || miss[0].Reason != fetchStopIndex {
		t.Errorf("missing %+v, want A1 %s", miss, fetchStopIndex)
	}
}

// TestFetchBuildsInputsForBacktest 는 받은 것이 계산 묶음으로 이어짐을 고정함: 봉은 기준일 앞 날짜만 날짜 오름차순으로, 쪽 사이에 같은 날짜의 값이 다르면 그 종목을 빼고,
// 표 머리에 받기 모드 · 백오프 횟수 · 총 소요 시간 · 빠진 종목이 나옴(미상 모드면 D11 의 문구).
func TestFetchBuildsInputsForBacktest(t *testing.T) {
	w := newFetchWorld(t, MarketKR, "AAA", "CLASH")
	w.series["CLASH"].mode = "conflict" // 둘째 쪽이 첫 쪽의 경계 봉을 다른 값으로 다시 줌
	w.script = func(n int, _ string) (int, http.Header, error) {
		if n == 2 {
			return http.StatusForbidden, nil, nil
		}
		return 0, nil, nil
	}
	// 받기 자체는 끝남(남은 요청 없음 — 종료 코드 0). 쓸 수 없는 종목은 빠진 목록과 출력의 「종목 1/2」 로 알림.
	if rc, out, errOut := w.run(); rc != 0 || w.stopReason() != fetchDone || !strings.Contains(out, "종목 1/2") {
		t.Fatalf("rc %d stop %q stdout %q stderr %q, want 0 · %s · 종목 1/2 (CLASH is fetched but cannot be used)", rc, w.stopReason(), out, errOut, fetchDone)
	}
	in, ok := w.inputs()
	if !ok || in.Market != MarketKR || len(in.Daily) != 1 {
		t.Fatalf("inputs ok=%v market %q daily %d, want KR with AAA only", ok, in.Market, len(in.Daily))
	}
	for name, bars := range map[string][]DailyBar{"index": in.IndexDaily, "AAA": in.Daily["AAA"]} {
		prev := ""
		for _, b := range bars {
			d, err := dailyDate(markets[MarketKR], b.Timestamp)
			if err != nil || d >= "2026-12-21" || d <= prev {
				t.Fatalf("%s bar %s (after %s): want ascending dates before the as-of day", name, d, prev)
			}
			prev = d
		}
		if prev != "2026-12-20" || len(bars) != 448 {
			t.Errorf("%s: %d bars ending %s, want 448 ending 2026-12-20", name, len(bars), prev)
		}
	}
	if want := (BacktestMissing{Symbol: "CLASH", From: "2025-09-29", To: "2026-12-20", Reason: officialReasonDuplicateConflict}); len(in.Missing) != 1 || in.Missing[0] != want {
		t.Errorf("missing %+v, want %+v", in.Missing, want)
	}
	if in.Fetch == nil || in.Fetch.Mode != fetchModeUnknown || in.Fetch.Backoffs != 1 || in.Fetch.Unfinished != 0 {
		t.Errorf("fetch summary %+v, want unknown · 1 backoff · 0 unfinished", in.Fetch)
	}
	var out, errOut bytes.Buffer
	if rc := cli([]string{"backtest", "--market", "KR", "--months", "3", "--dir", w.runDir()}, &out, &errOut); rc != 0 {
		t.Fatalf("backtest on fetched inputs rc %d stderr %q", rc, errOut.String())
	}
	report, err := os.ReadFile(filepath.Join(w.runDir(), backtestReportFile))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"한도 헤더 없음 — 한도를 몰라서 느리게 감(초당 1회 시작)", "백오프 1회", "기준일 2026-12-21", "CLASH"} {
		if !strings.Contains(string(report), want) {
			t.Errorf("report lacks %q:\n%s", want, strings.SplitN(string(report), "\n\n", 2)[0])
		}
	}
	// 끝 줄 없이 끊긴 실행(start 만 있고 stop 이 없음)은 요약에 수로 남음.
	ledger := filepath.Join(w.runDir(), "fetch", fetchProgressFile)
	f, err := os.OpenFile(ledger, os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Fprintln(f, `{"kind":"start","at":"2026-12-21T11:00:00+09:00"}`)
	f.Close()
	w.run()
	if in, _ := w.inputs(); in.Fetch.Unfinished != 1 {
		t.Errorf("unfinished runs %d, want 1", in.Fetch.Unfinished)
	}
}

// TestFetchPlanFromUniverse 는 계획 파일을 고정함: 후보군은 첫 실행에서 한 번만 짜고(실시간과 같은 순위 규칙), 기준일은 그 시장의 현지 날짜이며,
// 이어받는 실행은 후보군 경로를 다시 부르지 않음. 후보군이 확인 불가면 계획을 쓰지 않음.
func TestFetchPlanFromUniverse(t *testing.T) {
	prices := func(small string) func(url.Values) string {
		return func(url.Values) string {
			return `[{"symbol":"SMALL","lastPrice":"` + small + `","currency":"C","timestamp":"2026-12-21T09:30:00+09:00"},{"symbol":"BIG","lastPrice":"10","currency":"C","timestamp":"2026-12-21T09:30:00+09:00"}]`
		}
	}
	routes := func(w *fetchWorld) {
		// 종목 목록은 시장 목록마다 한 번 부름(US 는 NYSE · NASDAQ) — 같은 종목이 두 목록에 나오면 후보군이 확인 불가라 목록마다 한 종목씩 줌.
		w.routes["/api/v1/stocks/all"] = func(q url.Values) string {
			sym := "BIG"
			if q.Get("market") == "NASDAQ" {
				sym = "SMALL"
			}
			if w.m == MarketKR {
				return `[{"symbol":"BIG","name":"n","securityType":"STOCK","isCommonShare":true,"isinCode":"X"},{"symbol":"SMALL","name":"n","securityType":"STOCK","isCommonShare":true,"isinCode":"Y"}]`
			}
			return `[{"symbol":"` + sym + `","name":"n","securityType":"STOCK","isCommonShare":true,"isinCode":"X"}]`
		}
		w.routes["/api/v1/stocks"] = func(url.Values) string {
			return `[{"symbol":"BIG","name":"n","market":"M","currency":"C","status":"ACTIVE","securityType":"STOCK","isCommonShare":true,"sharesOutstanding":"2000000"},{"symbol":"SMALL","name":"n","market":"M","currency":"C","status":"ACTIVE","securityType":"STOCK","isCommonShare":true,"sharesOutstanding":"1000"}]`
		}
		w.routes["/api/v1/prices"] = prices("10")
	}
	for _, c := range []struct {
		m    Market
		asOf string
	}{{MarketKR, "2026-12-21"}, {MarketUS, "2026-12-20"}} {
		w := newFetchWorld(t, c.m)
		routes(w)
		w.series["BIG"], w.series["SMALL"] = fetchBars(10, "2026-12-22"), fetchBars(10, "2026-12-22")
		if rc, _, errOut := w.run(); rc != 0 {
			t.Fatalf("%s rc %d stderr %q", c.m, rc, errOut)
		}
		raw, err := os.ReadFile(filepath.Join(w.runDir(), "fetch", fetchPlanFile))
		if err != nil {
			t.Fatal(err)
		}
		var plan fetchPlan
		if err := json.Unmarshal(raw, &plan); err != nil {
			t.Fatal(err)
		}
		if plan.Market != c.m || plan.AsOf != c.asOf || plan.Pages != fetchPages[c.m] || !slices.Equal(plan.Symbols, []string{"BIG", "SMALL"}) {
			t.Errorf("%s plan %+v, want as-of %s · BIG then SMALL (rank order)", c.m, plan, c.asOf)
		}
		universe := 0
		for _, l := range w.log {
			if strings.HasPrefix(l, "/api/v1/") {
				universe++
			}
		}
		if universe == 0 || len(w.sleeps) != w.n-1 {
			t.Errorf("%s: %d universe requests, %d sleeps for %d requests — every call after the first must be paced", c.m, universe, len(w.sleeps), w.n)
		}
		// 이어받기: 순위가 뒤집혀도 계획의 목록 그대로, 후보군 경로 0 요청.
		w.routes["/api/v1/prices"] = prices("99999999")
		w.log = nil
		if rc, _, _ := w.run(); rc != 0 || len(w.log) != 0 {
			t.Errorf("%s resume rc %d requests %v, want 0 and none", c.m, rc, w.log)
		}
		if again, _ := os.ReadFile(filepath.Join(w.runDir(), "fetch", fetchPlanFile)); !bytes.Equal(again, raw) {
			t.Errorf("%s: the plan was rewritten on resume", c.m)
		}
	}
	w := newFetchWorld(t, MarketKR)
	routes(w)
	w.script = func(n int, _ string) (int, http.Header, error) {
		if n == 2 {
			return http.StatusInternalServerError, nil, nil
		}
		return 0, nil, nil
	}
	rc, _, errOut := w.run()
	if rc != 1 || !strings.Contains(errOut, "universe") {
		t.Fatalf("unconfirmed universe rc %d stderr %q, want 1 naming the universe", rc, errOut)
	}
	if _, err := os.Stat(filepath.Join(w.runDir(), "fetch", fetchPlanFile)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("plan written from an unconfirmed universe: %v", err)
	}
	if slices.ContainsFunc(w.log, func(l string) bool { return strings.HasPrefix(l, "KOSPI|") }) {
		t.Errorf("candles requested without a plan: %v", w.log)
	}
	// 확인 불가의 까닭(어느 호출이 왜 실패했는지)이 fail 줄에 남음 — 계획 검사가 대신 막아 준 것이면 사유가 bad_plan 이 됨.
	if fails := w.kinds("fail"); len(fails) != 1 || fails[0].Reason != "stock_details:official_server" || fails[0].Symbol != "" || w.stopReason() != fetchStopUniverse {
		t.Errorf("unconfirmed universe: fail lines %+v stop %q, want one line carrying stock_details:official_server and %s", fails, w.stopReason(), fetchStopUniverse)
	}
	// 후보군은 확인됐지만 계획으로 쓸 수 없음: 종목 코드 ".." 는 후보군의 글자 검사를 통과하지만 폴더 이름이 될 수 없음.
	// 계획을 쓰면 그 종목의 쪽이 실행 폴더 밖(fetch/../)에 저장되고, 다음 실행은 계획 파일을 거절해 이 실행 id 가 막힘.
	w = newFetchWorld(t, MarketKR)
	routes(w)
	for path, orig := range w.routes {
		w.routes[path] = func(q url.Values) string { return strings.ReplaceAll(orig(q), "SMALL", "..") }
	}
	rc, _, errOut = w.run()
	if rc != 1 || w.stopReason() != fetchStopUniverse || !strings.Contains(errOut, "universe") {
		t.Fatalf("unusable plan rc %d stop %q stderr %q, want 1 and %s", rc, w.stopReason(), errOut, fetchStopUniverse)
	}
	if fails := w.kinds("fail"); len(fails) != 1 || fails[0].Reason != fetchReasonBadPlan {
		t.Errorf("unusable plan: fail lines %+v, want one line carrying %s", fails, fetchReasonBadPlan)
	}
	if _, err := os.Stat(filepath.Join(w.runDir(), "fetch", fetchPlanFile)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a plan that fails its own check was written: %v", err)
	}
	if slices.ContainsFunc(w.log, func(l string) bool { return strings.HasPrefix(l, "KOSPI|") }) || !slices.ContainsFunc(w.log, func(l string) bool { return strings.HasPrefix(l, "/api/v1/prices|") }) {
		t.Errorf("unusable plan: requests %v, want the whole universe build and no candles", w.log)
	}
}

// TestFetchCommandGuards 는 명령의 문지기를 고정함: 인자 오류는 사용법(2)이고 아무것도 보내지 않으며, 계획의 시장이 다르면 거절하고,
// 같은 root 에 받기가 돌고 있으면(잠금) 거절하며, --root 를 주면 홈을 읽지 않음.
func TestFetchCommandGuards(t *testing.T) {
	w := newFetchWorld(t, MarketKR, "AAA")
	call := func(args ...string) (int, string) {
		var out, errOut bytes.Buffer
		rc := cli(append([]string{"backtest-fetch"}, args...), &out, &errOut)
		return rc, errOut.String()
	}
	base := []string{"--market", "KR", "--run-id", "r1", "--config-dir", w.cfg, "--root", w.root}
	with := func(k, v string) []string {
		out := slices.Clone(base)
		out[slices.Index(out, k)+1] = v
		return out
	}
	for name, args := range map[string][]string{
		"market": with("--market", "JP"), "run id slash": with("--run-id", "a/b"), "run id dots": with("--run-id", ".."), "run id dot": with("--run-id", "."),
		"run id space": with("--run-id", "a b"), "no config dir": base[:4], "no run id": {"--market", "KR", "--config-dir", w.cfg, "--root", w.root},
		"months is not an argument": append(slices.Clone(base), "--months", "24"),
	} {
		if rc, _ := call(args...); rc != 2 || w.n != 0 {
			t.Errorf("%s: rc %d requests %d, want usage (2) and nothing sent", name, rc, w.n)
		}
	}
	if _, err := os.Stat(filepath.Join(w.root, fetchCallsFile)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a usage error touched the root: %v", err)
	}
	// 계획의 시장이 다름.
	if err := os.MkdirAll(filepath.Join(w.root, "US", "r1", "fetch"), 0o700); err != nil {
		t.Fatal(err)
	}
	planKR, _ := os.ReadFile(filepath.Join(w.runDir(), "fetch", fetchPlanFile))
	if err := os.WriteFile(filepath.Join(w.root, "US", "r1", "fetch", fetchPlanFile), planKR, 0o600); err != nil {
		t.Fatal(err)
	}
	if rc, errOut := call(with("--market", "US")...); rc != 1 || w.n != 0 || !strings.Contains(errOut, "market") {
		t.Errorf("plan of another market: rc %d requests %d stderr %q, want 1 · 0 · a market message", rc, w.n, errOut)
	}
	// 잠금: 다른 받기가 root 를 잡고 있음.
	lock, err := os.OpenFile(filepath.Join(w.root, fetchLockFile), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		t.Fatal(err)
	}
	if rc, errOut := call(base...); rc != 1 || w.n != 0 || !strings.Contains(errOut, "받기가 돌고 있음") {
		t.Errorf("locked root: rc %d requests %d stderr %q, want refused before any request", rc, w.n, errOut)
	}
	lock.Close()
	// --root 를 주면 홈이 없어도 돎. 안 주면 홈에서 기본 자리를 풀므로 홈이 없으면 실패함(양성 대조).
	t.Setenv("HOME", "")
	if rc, errOut := call(base...); rc != 0 {
		t.Errorf("with --root and no HOME: rc %d stderr %q, want 0", rc, errOut)
	}
	if rc, _ := call(base[:6]...); rc != 1 {
		t.Errorf("without --root and no HOME: rc %d, want 1 (the default root comes from the home directory)", rc)
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	if got, err := defaultBacktestRoot(); err != nil || got != filepath.Join(home, ".local", "share", "tossos-a233", "backtest") {
		t.Errorf("default root %q (%v), want ~/.local/share/tossos-a233/backtest", got, err)
	}
}

// TestFetchLedgerTornTail 은 쓰다가 죽은 원장을 고정함: 줄바꿈 없이 끊긴 끝줄 조각은 잘라내고 이어 쓰며(조각에 다음 줄이 붙어 두 줄을 잃지 않음),
// 온전한데 읽히지 않는 줄은 — 진행 원장이면 거절하고(어느 쪽을 받았는지 모름), 호출 원장이면 오늘 호출로 셈(덜 세지 않음).
func TestFetchLedgerTornTail(t *testing.T) {
	w := newFetchWorld(t, MarketKR, "AAA")
	w.script = func(n int, _ string) (int, http.Header, error) {
		if n == 2 {
			return http.StatusInternalServerError, nil, nil
		}
		return 0, nil, nil
	}
	if rc, _, _ := w.run(); rc != 1 || w.stopReason() != fetchStopIndex {
		t.Fatalf("first run rc %d stop %q, want 1 and %s", rc, w.stopReason(), fetchStopIndex)
	}
	progress, calls := filepath.Join(w.runDir(), "fetch", fetchProgressFile), filepath.Join(w.root, fetchCallsFile)
	tear := func(path, piece string) {
		f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o600)
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprint(f, piece)
		f.Close()
	}
	tear(progress, `{"kind":"page","symbol":"_index","pa`)
	tear(calls, `{"at":"2026-12-21T1`)
	w.script, w.n = nil, 0
	if rc, _, errOut := w.run(); rc != 0 || w.n != 5 {
		t.Fatalf("resume over torn tails rc %d requests %d stderr %q, want 0 and 5 (index pages 2 · 3 and AAA)", rc, w.n, errOut)
	}
	if pages := w.kinds("page"); len(pages) != 6 { // lines() 가 줄마다 해석함 — 조각이 남아 다음 줄에 붙었으면 여기서 실패
		t.Errorf("page lines %d, want 6", len(pages))
	}
	if got := w.callLines(); len(got) != 7 {
		t.Errorf("call lines %d, want 7 (2 + 5, every line whole)", len(got))
	}
	// 온전한데 읽히지 않는 진행 줄: 거절, 요청 0.
	tear(progress, "not json\n")
	w.n = 0
	if rc, _, errOut := w.run(); rc != 1 || w.n != 0 || !strings.Contains(errOut, fetchProgressFile) {
		t.Errorf("unreadable progress line: rc %d requests %d stderr %q, want 1 · 0 · the file name", rc, w.n, errOut)
	}
	// 읽히지 않는 호출 줄 1,499 개: 오늘 것으로 셈 — 한 번만 보내고 상한.
	w = newFetchWorld(t, MarketKR, "AAA")
	if err := os.WriteFile(filepath.Join(w.root, fetchCallsFile), []byte(strings.Repeat("not json\n", 1499)), 0o600); err != nil {
		t.Fatal(err)
	}
	if rc, _, _ := w.run(); rc != 1 || w.n != 1 || w.stopReason() != fetchStopDailyCap {
		t.Errorf("unreadable call lines: rc %d requests %d stop %q, want 1 · 1 · %s", rc, w.n, w.stopReason(), fetchStopDailyCap)
	}
}

// TestFetchPlanRejectsBadPlans 는 계획 파일의 검사를 고정함: 종목 이름은 폴더 이름이 되므로 경로 조각 · 지수 폴더 이름 · 같은 종목 둘은 거절하고,
// 기준일 · 쪽 수가 틀린 계획도 거절함(어느 것도 요청을 보내기 전에).
func TestFetchPlanRejectsBadPlans(t *testing.T) {
	for name, plan := range map[string]fetchPlan{
		"path piece":  {Market: MarketKR, AsOf: "2026-12-21", Pages: 5, Symbols: []string{"AAA", "../x"}},
		"slash":       {Market: MarketKR, AsOf: "2026-12-21", Pages: 5, Symbols: []string{"a/b"}},
		"dot dot":     {Market: MarketKR, AsOf: "2026-12-21", Pages: 5, Symbols: []string{".."}},
		"index name":  {Market: MarketKR, AsOf: "2026-12-21", Pages: 5, Symbols: []string{fetchIndexDir}},
		"twice":       {Market: MarketKR, AsOf: "2026-12-21", Pages: 5, Symbols: []string{"AAA", "AAA"}},
		"no symbols":  {Market: MarketKR, AsOf: "2026-12-21", Pages: 5},
		"bad as-of":   {Market: MarketKR, AsOf: "2026-13-01", Pages: 5, Symbols: []string{"AAA"}},
		"zero pages":  {Market: MarketKR, AsOf: "2026-12-21", Pages: 0, Symbols: []string{"AAA"}},
		"extra pages": {Market: MarketKR, AsOf: "2026-12-21", Pages: 6, Symbols: []string{"AAA"}},
	} {
		w := newFetchWorld(t, MarketKR, "AAA")
		body, _ := json.Marshal(plan)
		if err := os.WriteFile(filepath.Join(w.runDir(), "fetch", fetchPlanFile), body, 0o600); err != nil {
			t.Fatal(err)
		}
		if rc, _, errOut := w.run(); rc != 1 || w.n != 0 || !strings.Contains(errOut, fetchPlanFile) {
			t.Errorf("%s: rc %d requests %d stderr %q, want 1 · 0 · the plan file named", name, rc, w.n, errOut)
		}
	}
}

// TestFetchIndexConflictStops 는 받은 지수 쪽끼리 어긋나면(같은 날짜에 다른 값) 종목을 하나도 받지 않고 멈춤을 고정함 — 지수 없이는 아무것도 계산할 수 없는데
// 종목 수백 개를 받으며 하루 상한을 태우지 않게. fail 줄에는 쪽 번호가 없음(쪽 하나의 실패가 아니라 쪽 사이의 어긋남 — runbook 이 이 차이로 다음 행동을 가름).
func TestFetchIndexConflictStops(t *testing.T) {
	w := newFetchWorld(t, MarketKR, "AAA")
	w.series["KOSPI"].mode = "conflict"
	rc, _, _ := w.run()
	if rc != 1 || w.stopReason() != fetchStopIndex {
		t.Fatalf("rc %d stop %q, want 1 and %s", rc, w.stopReason(), fetchStopIndex)
	}
	if want := []string{"KOSPI", "KOSPI", "KOSPI"}; w.n != 3 || slices.ContainsFunc(w.log, func(l string) bool { return strings.HasPrefix(l, "AAA|") }) {
		t.Errorf("requests %v, want only the index pages %v", w.log, want)
	}
	fails := w.kinds("fail")
	if len(fails) != 1 || fails[0].Symbol != fetchIndexDir || fails[0].Page != 0 || fails[0].Reason != officialReasonDuplicateConflict {
		t.Errorf("fail lines %+v, want one %s line without a page carrying %s", fails, fetchIndexDir, officialReasonDuplicateConflict)
	}
	if _, ok := w.inputs(); ok {
		t.Errorf("inputs.json written from index pages that disagree")
	}
}

// TestFetchNoBarsBeforeAsOf 는 다 받았지만 기준일 앞의 봉이 없는 종목(갓 상장)을 입력에 싣지 않고 사유와 함께 빠진 목록에 둠을 고정함 —
// 빈 봉 목록으로 실으면 계산 묶음이 「일봉 없음」 을 종목 결함으로 읽음.
func TestFetchNoBarsBeforeAsOf(t *testing.T) {
	w := newFetchWorld(t, MarketKR, "AAA", "NEW")
	w.series["NEW"] = fetchBars(2, "2026-12-22") // 봉은 기준일(2026-12-21)과 그 다음 날뿐
	if rc, _, errOut := w.run(); rc != 0 {
		t.Fatalf("rc %d stderr %q", rc, errOut)
	}
	in, _ := w.inputs()
	if _, has := in.Daily["NEW"]; has || len(in.Daily) != 1 {
		t.Errorf("daily keys %d (NEW present %v), want AAA only", len(in.Daily), has)
	}
	if want := (BacktestMissing{Symbol: "NEW", From: "2025-09-29", To: "2026-12-20", Reason: officialReasonNoBarsAsOf}); len(in.Missing) != 1 || in.Missing[0] != want {
		t.Errorf("missing %+v, want %+v", in.Missing, want)
	}
}

// TestFetchMissingReasonIsThisRuns 는 빠진 목록의 사유가 이번 실행의 것임을 고정함: 앞 실행에서 서버 오류로 빠진 종목이 이번 실행에서는 멈춤 때문에 못 받았으면
// 사유는 이번 멈춤 사유임(앞 실행의 fail 줄을 다시 쓰지 않음 — 사람이 옛 사유를 보고 엉뚱한 조치를 하지 않게).
func TestFetchMissingReasonIsThisRuns(t *testing.T) {
	w := newFetchWorld(t, MarketKR, "AAA", "BBB")
	code := http.StatusInternalServerError
	w.script = func(_ int, key string) (int, http.Header, error) {
		if key == "AAA" {
			return code, nil, nil
		}
		return 0, nil, nil
	}
	if rc, _, _ := w.run(); rc != 1 || w.stopReason() != fetchIncomplete {
		t.Fatalf("first run rc %d stop %q, want 1 and %s", rc, w.stopReason(), fetchIncomplete)
	}
	if miss := w.missing(); len(miss) != 1 || miss[0].Symbol != "AAA" || miss[0].Reason != "official_server" {
		t.Fatalf("first run missing %+v, want AAA official_server", miss)
	}
	code = http.StatusUnauthorized
	if rc, _, _ := w.run(); rc != 1 || w.stopReason() != fetchStop401 {
		t.Fatalf("second run rc %d stop %q, want 1 and %s", rc, w.stopReason(), fetchStop401)
	}
	if miss := w.missing(); len(miss) != 1 || miss[0].Symbol != "AAA" || miss[0].Reason != fetchStop401 {
		t.Errorf("second run missing %+v, want AAA %s (this run's reason, not the earlier official_server)", miss, fetchStop401)
	}
}

// TestFetchDropsInputsWithoutIndex 는 지수 체크포인트가 망가진 뒤 다시 받지 못하면 앞 실행이 만든 입력 파일을 지움을 고정함 —
// 지금의 체크포인트로 만들 수 없는 입력이 남아 계산 묶음이 그것을 읽지 않게.
func TestFetchDropsInputsWithoutIndex(t *testing.T) {
	w := newFetchWorld(t, MarketKR, "AAA")
	if rc, _, errOut := w.run(); rc != 0 {
		t.Fatalf("rc %d stderr %q", rc, errOut)
	}
	if _, ok := w.inputs(); !ok {
		t.Fatal("the complete run left no inputs.json")
	}
	if err := os.Remove(filepath.Join(w.runDir(), "fetch", fetchIndexDir, "2.json")); err != nil {
		t.Fatal(err)
	}
	w.script = func(int, string) (int, http.Header, error) { return http.StatusInternalServerError, nil, nil }
	if rc, _, _ := w.run(); rc != 1 || w.stopReason() != fetchStopIndex {
		t.Fatalf("second run rc %d stop %q, want 1 and %s", rc, w.stopReason(), fetchStopIndex)
	}
	if _, ok := w.inputs(); ok {
		t.Errorf("inputs.json from the earlier run survives although the index can no longer be rebuilt")
	}
}

// TestFetchGateCountsPerDay 는 실행 도중 KST 자정을 넘기면 하루 호출 수를 0 부터 다시 셈을 고정함(상한은 하루 단위 — 전날 호출로 새 날을 막지 않음).
func TestFetchGateCountsPerDay(t *testing.T) {
	w := newFetchWorld(t, MarketKR, "AAA")
	b, _ := json.Marshal(fetchCall{At: "2026-12-21T09:00:00+09:00", Market: "KR", RunID: "old", Endpoint: "official/candles"})
	if err := os.WriteFile(filepath.Join(w.root, fetchCallsFile), []byte(strings.Repeat(string(b)+"\n", fetchDailyCap-1)), 0o600); err != nil {
		t.Fatal(err)
	}
	w.clock = time.Date(2026, 12, 21, 23, 59, 59, 0, kst) // 첫 요청이 오늘의 1,500번째, 1초 쉰 다음 요청은 22일 00:00:00
	if rc, _, errOut := w.run(); rc != 0 || w.n != 6 {
		t.Fatalf("rc %d requests %d stderr %q, want 0 and all 6 pages (the cap restarts at midnight)", rc, w.n, errOut)
	}
	days := map[string]int{}
	for _, c := range w.callLines()[fetchDailyCap-1:] {
		at, err := time.Parse(time.RFC3339, c.At)
		if err != nil {
			t.Fatal(err)
		}
		days[at.In(kst).Format(time.DateOnly)]++
	}
	if days["2026-12-21"] != 1 || days["2026-12-22"] != 5 {
		t.Errorf("this run's call lines by day %v, want 1 on the 21st and 5 on the 22nd", days)
	}
}

// TestFetchModeIgnoresErrorResponses 는 한도 모드를 성공 응답과 429 의 헤더로만 정함을 고정함: 헤더 없는 403 은 한도를 알던 실행을 미상으로 바꾸지 않음
// (오류 응답은 게이트웨이가 만들어 헤더가 빠질 수 있음 — 그것으로 「헤더 없음」 을 판정하지 않음. 헤더 없는 429 는 바꿈: TestFetchRetryLadder).
func TestFetchModeIgnoresErrorResponses(t *testing.T) {
	w := newFetchWorld(t, MarketKR, "AAA")
	w.hdr = fetchLimitHeader("100", "99", "1")
	w.script = func(n int, _ string) (int, http.Header, error) {
		if n == 2 {
			return http.StatusForbidden, http.Header{}, nil
		}
		return 0, nil, nil
	}
	if rc, _, errOut := w.run(); rc != 0 {
		t.Fatalf("rc %d stderr %q", rc, errOut)
	}
	if modes := w.kinds("mode"); len(modes) != 1 || modes[0].Mode != fetchModeKnown || modes[0].Limit != 100 {
		t.Errorf("mode lines %+v, want the one known line with limit 100", modes)
	}
	if in, _ := w.inputs(); in.Fetch == nil || in.Fetch.Mode != fetchModeKnown || in.Fetch.Backoffs != 1 {
		t.Errorf("fetch summary %+v, want known with 1 backoff", in.Fetch)
	}
}

// TestFetchSummary 는 진행 원장에서 요약을 세는 규칙을 직접 고정함: 한 번이라도 미상이면 끝까지 미상(뒤 실행이 앎이어도 — 표 머리가 느린 쪽을 말함),
// 앎이면 본 가장 작은 Limit, 끝 줄 없는 실행은 가운데 것도 마지막 것도 셈.
func TestFetchSummary(t *testing.T) {
	got := fetchSummary([]fetchLine{
		{Kind: "start"}, {Kind: "mode", Mode: fetchModeKnown, Limit: 10}, {Kind: "mode", Mode: fetchModeKnown, Limit: 5}, {Kind: "mode", Mode: fetchModeKnown, Limit: 8},
		{Kind: "stop", ElapsedSeconds: 3, Calls: 4},
	}, "2026-12-21")
	if want := (BacktestFetch{AsOf: "2026-12-21", Mode: fetchModeKnown, Limit: 5, ElapsedSeconds: 3, Calls: 4}); *got != want {
		t.Errorf("known run: %+v, want %+v", *got, want)
	}
	got = fetchSummary([]fetchLine{
		{Kind: "start"}, {Kind: "mode", Mode: fetchModeUnknown}, {Kind: "backoff"}, // 끝 줄 없이 끊김
		{Kind: "start"}, {Kind: "mode", Mode: fetchModeKnown, Limit: 5}, {Kind: "stop", ElapsedSeconds: 2, Calls: 1},
		{Kind: "start"}, // 마지막 실행도 끝 줄이 없음
	}, "2026-12-21")
	if want := (BacktestFetch{AsOf: "2026-12-21", Mode: fetchModeUnknown, Backoffs: 1, ElapsedSeconds: 2, Calls: 1, Unfinished: 2}); *got != want {
		t.Errorf("unknown then known: %+v, want %+v", *got, want)
	}
}

// TestFetchCursorMustAdvance 는 받기의 커서 검사를 고정함: 응답의 nextBefore 가 요청한 커서보다 이르지 않으면(같은 자리를 다시 가리킴) 그 쪽을 저장하지 않고
// 그 종목을 no_progress 로 건너뜀 — 받아들이면 남은 쪽 수만큼 같은 쪽을 다시 받음.
func TestFetchCursorMustAdvance(t *testing.T) {
	w := newFetchWorld(t, MarketKR, "AAA", "ECHO")
	w.series["ECHO"].mode = "echo"
	if rc, _, _ := w.run(); rc != 1 || w.stopReason() != fetchIncomplete {
		t.Fatalf("rc %d stop %q, want 1 and %s", rc, w.stopReason(), fetchIncomplete)
	}
	asked := 0
	for _, l := range w.log {
		if strings.HasPrefix(l, "ECHO|") {
			asked++
		}
	}
	if asked != 2 {
		t.Errorf("ECHO requested %d times, want 2 (the page whose cursor does not move ends the series)", asked)
	}
	if fails := w.kinds("fail"); len(fails) != 1 || fails[0].Symbol != "ECHO" || fails[0].Page != 2 || fails[0].Reason != officialReasonNoProgress {
		t.Errorf("fail lines %+v, want ECHO page 2 %s", fails, officialReasonNoProgress)
	}
	if _, err := os.Stat(filepath.Join(w.runDir(), "fetch", "ECHO", "2.json")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the page whose cursor does not move was stored: %v", err)
	}
}

// TestFetchRefetchedPageUsesLatestLine 은 같은 쪽을 다시 받았을 때 원장의 나중 줄을 씀을 고정함: 쪽 파일이 사라져 다시 받는 사이 서버 자료가 달라졌으면
// 새 바이트의 SHA-256 은 옛 줄과 다름 — 옛 줄로 대조하면 방금 받은 쪽이 실행마다 「받지 않음」 이 되어 끝없이 다시 받음.
func TestFetchRefetchedPageUsesLatestLine(t *testing.T) {
	w := newFetchWorld(t, MarketKR, "AAA")
	if rc, _, errOut := w.run(); rc != 0 {
		t.Fatalf("rc %d stderr %q", rc, errOut)
	}
	p := filepath.Join(w.runDir(), "fetch", "AAA", "2.json")
	if err := os.Remove(p); err != nil {
		t.Fatal(err)
	}
	w.series["AAA"].bars[100].bar.Close = "123.45" // 2쪽(봉 50 ~ 249) 안의 봉 하나가 달라짐
	w.log = nil
	if rc, _, errOut := w.run(); rc != 0 || len(w.log) != 2 {
		t.Fatalf("resume rc %d requests %v stderr %q, want 0 and AAA pages 2 · 3", rc, w.log, errOut)
	}
	raw, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	in, _ := w.inputs()
	if len(in.Daily["AAA"]) != 448 {
		t.Errorf("AAA bars %d after the refetch, want 448", len(in.Daily["AAA"]))
	}
	if !slices.ContainsFunc(in.Sources, func(s BacktestSource) bool { return s.Symbol == "AAA" && s.Page == 2 && s.SHA256 == fetchSum(raw) }) {
		t.Errorf("sources %+v, want AAA page 2 with the hash of the bytes on disk", in.Sources)
	}
	w.log = nil
	if rc, _, _ := w.run(); rc != 0 || len(w.log) != 0 {
		t.Errorf("third run rc %d requests %v, want 0 and none (the refetched page is complete)", rc, w.log)
	}
}

// fetchMuteReader 는 관측자를 부르지 않고 성공을 돌려주는 가짜 읽기임(본문을 보지 못한 성공).
type fetchMuteReader struct{ officialReader }

func (fetchMuteReader) Candles(context.Context, string, string, int, string, bool) (domain.Chart, error) {
	return domain.Chart{}, nil
}

// TestFetchPageNeedsObservedBody 는 읽기가 오류 없이 돌아와도 응답 원문을 보지 못했으면 쪽으로 받지 않음을 고정함 — 체크포인트는 원문 바이트라
// 원문이 없으면 저장할 것이 없음(빈 바이트를 저장하지 않음).
func TestFetchPageNeedsObservedBody(t *testing.T) {
	r := &fetchRun{ctx: context.Background(), g: &fetchGate{slow: 1}, r: fetchMuteReader{}}
	body, why, stop, err := r.page("AAA", "AAA", false, 1, "")
	if body != nil || why != officialReasonRawBodyMissing || stop != "" || err != nil {
		t.Errorf("page without an observed body: body %q why %q stop %q err %v, want nothing · %s", body, why, stop, err, officialReasonRawBodyMissing)
	}
}

// TestFetchReachIsSeparate 는 받기 코드가 다른 명령에서 쓰이지 않음을 두 겹으로 고정함.
// 겹 1(전수): 받기 파일(backtest_fetch*.go) 밖의 생산 소스가 받기 파일의 선언을 가리키는 자리는 cli.go 의 명령 분기 둘(backtestFetchCommand · errFetchUsage)뿐임 —
// 문(fetchGate)은 officialReader · RoundTripper 를 구현하므로, 「이름이 같은 메서드는 닿는다」 로 보는 도달 계산기로는 run 과 가를 수 없어 가리키는 자리를 직접 셈(backtestOutsideUses).
// 겹 2(도달): 외부 호출이 없는 뿌리(verify · report · self-test · backtest)에서 받기 파일에 닿는 길이 0 이고, 받기 뿌리는 네트워크에 닿음(양성 대조 — 계측기가 눈먼 것이 아님).
func TestFetchReachIsSeparate(t *testing.T) {
	fset, files, info, pkg := officialTypeCheck(t)
	r := offlineReachOf(fset, files, info, pkg)
	isFetch := func(file string) bool { return strings.HasPrefix(file, "backtest_fetch") }
	uses := backtestOutsideUses(fset, info, r, "backtest_fetch")
	if want := map[string]int{"cli.go:backtestFetchCommand": 1, "cli.go:errFetchUsage": 1}; fmt.Sprint(uses) != fmt.Sprint(want) {
		t.Errorf("references to the fetch files from outside %v, want only %v", uses, want)
	}
	for _, root := range []string{"Verify", "reportCommand", "selfTestCommand", "backtestCommand"} {
		reached, _ := r.walk(t, root)
		for obj := range reached {
			if isFetch(r.file[obj]) {
				t.Errorf("%s reaches %s in %s", root, obj.Name(), r.file[obj])
			}
		}
	}
	reached, _ := r.walk(t, "backtestFetchCommand")
	net, own := false, false
	for obj := range reached {
		net = net || r.netFiles[r.file[obj]]
		own = own || isFetch(r.file[obj])
	}
	if !net || !own {
		t.Errorf("fetch root reaches network=%v own files=%v, want both", net, own)
	}
}
