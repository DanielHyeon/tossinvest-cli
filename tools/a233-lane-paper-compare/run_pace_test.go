package main

// run_pace_test.go 는 run 의 공식 API 호출 간격(run_pace.go — design D10 155)을 고정함.
// 왜: US 첫 실호출 1단계(2026-12-21)가 여섯째 요청에서 429 로 멈춤 — run 에 간격이 없어 초당 1회 묶음의 요청 둘이 1초 안에 나감.
// 시험은 가짜 시계 · 가짜 쉼으로 「얼마를 쉬라고 했는가」 를 봄(실제로 쉬지 않음). 간격은 기록 전송(sourceRecorder)을 지나는 요청에 걸리므로 그 전송으로 부름.

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"
)

// paceClock 은 가짜 시계 · 가짜 쉼임. 쉼은 요청받은 시간을 적고 시계를 그만큼 옮김(fail 이 있으면 옮기지 않고 그 오류).
type paceClock struct {
	t     time.Time
	slept []time.Duration
	fail  error
}

func (c *paceClock) now() time.Time { return c.t }

func (c *paceClock) sleep(_ context.Context, d time.Duration) error {
	c.slept = append(c.slept, d)
	if c.fail != nil {
		return c.fail
	}
	c.t = c.t.Add(d)
	return nil
}

// paceStep 은 가짜 서버의 응답 하나임. code 0 은 전송 오류. lim 은 Limit · Remaining · Reset 헤더 글자("" 면 그 헤더 없음).
type paceStep struct {
	code int
	lim  [3]string
}

func paceOK(limit, remaining, reset string) paceStep {
	return paceStep{code: http.StatusOK, lim: [3]string{limit, remaining, reset}}
}

// paceBare 는 한도 헤더가 없는 200 응답임.
var paceBare = paceStep{code: http.StatusOK}

// paceWorld 는 간격기를 단 기록 전송과 가짜 서버임. took 은 요청 하나가 걸리는 시간(가짜 서버가 시계를 그만큼 옮김).
type paceWorld struct {
	t    *testing.T
	clk  *paceClock
	rec  *sourceRecorder
	next paceStep
	sent int
	took time.Duration
}

func newPaceWorld(t *testing.T, took time.Duration) *paceWorld {
	t.Helper()
	w := &paceWorld{t: t, clk: &paceClock{t: time.Date(2026, 12, 21, 9, 0, 0, 0, time.UTC)}, took: took}
	base := runRoundTrip(func(r *http.Request) (*http.Response, error) {
		w.sent++
		w.clk.t = w.clk.t.Add(w.took)
		if w.next.code == 0 {
			return nil, errors.New("made-up dial failure")
		}
		h := http.Header{}
		for i, name := range []string{"X-RateLimit-Limit", "X-RateLimit-Remaining", "X-RateLimit-Reset"} {
			if w.next.lim[i] != "" {
				h.Set(name, w.next.lim[i])
			}
		}
		return &http.Response{StatusCode: w.next.code, Body: io.NopCloser(strings.NewReader(`{}`)), Header: h, Request: r}, nil
	})
	origin, _ := url.Parse("https://pace.test")
	p := newRunPacer(w.clk.now)
	p.sleep = w.clk.sleep
	w.rec = &sourceRecorder{base: base, now: w.clk.now, origin: origin, pace: p}
	return w
}

// do 는 요청 하나를 기록 전송으로 보내고, 그 요청 앞에서 간격기가 쉬라고 한 시간들을 돌려줌.
func (w *paceWorld) do(method, path string, s paceStep) ([]time.Duration, error) {
	w.t.Helper()
	n := len(w.clk.slept)
	w.next = s
	req, _ := http.NewRequest(method, "https://pace.test"+path, nil)
	resp, err := w.rec.RoundTrip(req)
	if err == nil {
		resp.Body.Close()
	}
	return w.clk.slept[n:], err
}

func (w *paceWorld) get(path string, s paceStep) []time.Duration {
	w.t.Helper()
	slept, _ := w.do(http.MethodGet, path, s)
	return slept
}

// wantSlept 는 쉰 시간 목록이 기대와 같은지 봄(쉬지 않았으면 빈 목록).
func wantSlept(t *testing.T, what string, got []time.Duration, want ...time.Duration) {
	t.Helper()
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("%s: slept %v, want %v", what, got, want)
	}
}

const (
	paceCandles = "/api/v1/candles"
	paceStocks  = "/api/v1/stocks"
	pacePrices  = "/api/v1/prices"
)

// TestRunPacerFirstCallOnAnEndpointDoesNotWait 는 끝점의 첫 요청은 쉬지 않고 나감을 고정함(막음이 없을 때).
func TestRunPacerFirstCallOnAnEndpointDoesNotWait(t *testing.T) {
	w := newPaceWorld(t, 0)
	wantSlept(t, "first candles", w.get(paceCandles, paceOK("5", "4", "1")))
	wantSlept(t, "first stocks", w.get(paceStocks, paceBare))
	if w.sent != 2 {
		t.Errorf("sent %d, want 2", w.sent)
	}
}

// TestRunPacerUnknownLimitWaitsOneSecondFromRequestEnd 는 한도 헤더가 없으면 같은 끝점의 다음 요청을 「직전 요청이 끝난 시각 + 1초」 까지 미룸을 고정함.
// 요청이 0.3초 걸리고 그 뒤 0.25초가 지났으면 0.75초만 쉼(지난 시간을 뺌). 바로 이어 부르면 1초.
func TestRunPacerUnknownLimitWaitsOneSecondFromRequestEnd(t *testing.T) {
	w := newPaceWorld(t, 300*time.Millisecond)
	wantSlept(t, "1st", w.get(paceCandles, paceBare))
	w.clk.t = w.clk.t.Add(250 * time.Millisecond)
	wantSlept(t, "2nd after 0.25s idle", w.get(paceCandles, paceBare), 750*time.Millisecond)
	wantSlept(t, "3rd right away", w.get(paceCandles, paceBare), time.Second)
	w.clk.t = w.clk.t.Add(5 * time.Second)
	wantSlept(t, "4th after a long idle", w.get(paceCandles, paceBare))
}

// TestRunPacerKnownLimitWaitsTwoSecondsOverSmallestLimit 는 한도 헤더가 읽히면 간격이 2초 ÷ Limit 이고(실측 한도의 절반 속도),
// Limit 은 그 끝점에서 본 가장 작은 값임을 고정함(5 → 1 → 5 로 오면 끝까지 2초). remaining 이 0 이 아니면 막음은 없음.
func TestRunPacerKnownLimitWaitsTwoSecondsOverSmallestLimit(t *testing.T) {
	w := newPaceWorld(t, 0)
	wantSlept(t, "1st", w.get(paceCandles, paceOK("5", "4", "1")))
	wantSlept(t, "after limit 5", w.get(paceCandles, paceOK("1", "1", "1")), 400*time.Millisecond)
	wantSlept(t, "after limit 1", w.get(paceCandles, paceOK("5", "4", "1")), 2*time.Second)
	wantSlept(t, "limit 5 again — smallest stays", w.get(paceCandles, paceOK("5", "4", "1")), 2*time.Second)
}

// TestRunPacerRemainingZeroHoldsEveryEndpoint 는 remaining 0 응답 뒤 reset 초 동안 어느 끝점도 보내지 않음을 고정함 —
// 끝점 이름이 달라도 한도 묶음이 같을 수 있어서(처음 부르는 끝점도 기다림). 막음이 지나면 다시 그 끝점의 간격만 봄.
func TestRunPacerRemainingZeroHoldsEveryEndpoint(t *testing.T) {
	w := newPaceWorld(t, 0)
	wantSlept(t, "candles", w.get(paceCandles, paceOK("5", "0", "3")))
	wantSlept(t, "stocks — first call on it, held by candles", w.get(paceStocks, paceOK("5", "4", "1")), 3*time.Second)
	wantSlept(t, "candles after the hold passed", w.get(paceCandles, paceOK("5", "4", "1")))
	wantSlept(t, "candles interval only", w.get(paceCandles, paceOK("5", "4", "1")), 400*time.Millisecond)
}

// TestRunPacerEndpointsDoNotShareTheInterval 는 간격이 끝점마다 따로임을 고정함(막음이 없으면 다른 끝점은 바로 나감).
func TestRunPacerEndpointsDoNotShareTheInterval(t *testing.T) {
	w := newPaceWorld(t, 0)
	wantSlept(t, "candles", w.get(paceCandles, paceOK("1", "1", "1")))
	wantSlept(t, "stocks right after candles", w.get(paceStocks, paceOK("5", "4", "1")))
	wantSlept(t, "candles again", w.get(paceCandles, paceOK("1", "1", "1")), 2*time.Second)
}

// TestRunPacerMissingHeadersNeverSpeedUp 은 헤더가 오다 말다 하면 느린 쪽으로 감을 고정함:
// Limit 5(0.4초)를 본 뒤 헤더 없는 응답이 오면 1초, Limit 1(2초)을 본 뒤면 2초 그대로. 한 번 미상이면 그 실행 끝까지 미상임.
func TestRunPacerMissingHeadersNeverSpeedUp(t *testing.T) {
	w := newPaceWorld(t, 0)
	w.get(paceCandles, paceOK("5", "4", "1"))
	wantSlept(t, "limit 5 seen", w.get(paceCandles, paceBare), 400*time.Millisecond)
	wantSlept(t, "bare after limit 5", w.get(paceCandles, paceOK("5", "4", "1")), time.Second)
	wantSlept(t, "limit 5 again — still unknown", w.get(paceCandles, paceBare), time.Second)

	w = newPaceWorld(t, 0)
	w.get(paceCandles, paceOK("1", "1", "1"))
	wantSlept(t, "limit 1 seen", w.get(paceCandles, paceBare), 2*time.Second)
	wantSlept(t, "bare after limit 1", w.get(paceCandles, paceBare), 2*time.Second)
}

// TestRunPacerSleepFailureSendsNothing 은 기다림이 실패하면(취소 · 요청 시간 상한) 그 요청을 보내지 않음을 고정함. 상태는 그대로라 다음 요청이 같은 만큼 다시 기다림.
func TestRunPacerSleepFailureSendsNothing(t *testing.T) {
	w := newPaceWorld(t, 0)
	w.get(paceCandles, paceBare)
	boom := errors.New("made-up cancel")
	w.clk.fail = boom
	slept, err := w.do(http.MethodGet, paceCandles, paceBare)
	if !errors.Is(err, boom) {
		t.Fatalf("err %v, want the sleep failure", err)
	}
	wantSlept(t, "failed wait", slept, time.Second)
	if w.sent != 1 {
		t.Errorf("sent %d, want 1 — the request after a failed wait must not go out", w.sent)
	}
	if got := w.rec.meter.String(); !strings.HasPrefix(got, "GET 응답 200×1 · 전송 오류 0 ·") {
		t.Errorf("meter %q, the unsent request must not be counted", got)
	}
	w.clk.fail = nil
	wantSlept(t, "next call waits the same again", w.get(paceCandles, paceBare), time.Second)
}

// TestRunPacerLeavesTokenPostAlone 은 토큰 발급 POST 는 간격 · 막음을 기다리지 않고 기록에도 안 들어감을 고정함(한도 묶음이 다르고 드묾).
func TestRunPacerLeavesTokenPostAlone(t *testing.T) {
	w := newPaceWorld(t, 0)
	w.get(paceCandles, paceOK("5", "0", "5"))
	slept, err := w.do(http.MethodPost, officialTokenPath, paceOK("1", "0", "9"))
	if err != nil {
		t.Fatalf("token POST: %v", err)
	}
	wantSlept(t, "token POST under a hold", slept)
	if got, want := w.rec.pace.String(), "official/candles 요청 1 · limit 5 · 429 0 · 쉼 0.0초"; got != want {
		t.Errorf("pace line %q, want %q", got, want)
	}
	wantSlept(t, "candles still held 5s — the token response's headers are not read", w.get(paceCandles, paceOK("5", "4", "1")), 5*time.Second)
}

// TestRunPacerTransportErrorStillSpacesTheNextCall 은 전송 오류(응답 없음) 뒤에도 같은 끝점의 다음 요청이 간격을 지킴을 고정함.
func TestRunPacerTransportErrorStillSpacesTheNextCall(t *testing.T) {
	w := newPaceWorld(t, 0)
	if _, err := w.do(http.MethodGet, paceCandles, paceStep{}); err == nil {
		t.Fatal("want the transport error back")
	}
	wantSlept(t, "after a transport error", w.get(paceCandles, paceBare), time.Second)
}

// TestRunPacerLine 은 간격 줄의 글자를 고정함: 끝점 이름 순 · 요청 수 · 가장 작은 Limit(미상 · 헤더 없는 응답 표시) · 429 수 · 쉰 시간 합.
// 쉰 시간은 그 요청을 기다리게 한 끝점에 더함(막음 때문에 쉰 것도 기다린 쪽에).
func TestRunPacerLine(t *testing.T) {
	w := newPaceWorld(t, 0)
	if got := w.rec.pace.String(); got != "요청 0" {
		t.Errorf("empty pace line %q, want %q", got, "요청 0")
	}
	w.get(paceCandles, paceOK("5", "4", "1"))
	w.get(paceCandles, paceOK("5", "4", "1"))
	w.get(paceStocks, paceBare)
	w.get(paceStocks, paceStep{code: http.StatusTooManyRequests, lim: [3]string{"1", "0", "2"}})
	w.get(pacePrices, paceBare)
	const want = "official/candles 요청 2 · limit 5 · 429 0 · 쉼 0.4초; official/prices 요청 1 · limit 미상 · 429 0 · 쉼 2.0초; " +
		"official/stocks 요청 2 · limit 1(헤더 없는 응답 있음) · 429 1 · 쉼 1.0초"
	for n := 0; n < 30; n++ { // 끝점은 늘 이름 순(맵 순회 순서에 기대지 않음)
		if got := w.rec.pace.String(); got != want {
			t.Fatalf("pace line\n got %q\nwant %q", got, want)
		}
	}
}

// TestPaceSleep 은 실제 쉼이 취소되면 바로 그 오류로 돌아오고, 취소가 없으면 시간만큼 쉼을 고정함.
func TestPaceSleep(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	start := time.Now()
	if err := paceSleep(ctx, 2*time.Second); !errors.Is(err, context.Canceled) {
		t.Errorf("cancelled sleep err %v, want context.Canceled", err)
	}
	if d := time.Since(start); d > time.Second {
		t.Errorf("cancelled sleep took %v, want an immediate return", d)
	}
	start = time.Now()
	if err := paceSleep(context.Background(), 30*time.Millisecond); err != nil {
		t.Errorf("sleep err %v", err)
	}
	if d := time.Since(start); d < 30*time.Millisecond {
		t.Errorf("slept %v, want at least 30ms", d)
	}
}

// TestRunDefaultOpenAttachesThePacer 는 실제 실행이 쓰는 기본 open 이 기록 전송에 간격기(실제 쉼 · 기록 전송의 시계)를 붙임을 고정함.
// 빈 키 폴더라 열기는 실패함(요청 0) — 간격기는 그 전에 붙음. 시험 세계들은 open 을 바꿔 끼우므로 간격 없이 돎.
func TestRunDefaultOpenAttachesThePacer(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	mark := time.Date(2031, 1, 2, 3, 4, 5, 0, time.UTC)
	rec := &sourceRecorder{now: func() time.Time { return mark }}
	if _, err := runDeps.open(t.TempDir(), rec); err == nil {
		t.Fatal("empty key directory opened — want a refusal before any request")
	}
	if rec.pace == nil {
		t.Fatal("default open left the recorder without a pacer")
	}
	if !rec.pace.now().Equal(mark) {
		t.Errorf("pacer clock %v, want the recorder's clock", rec.pace.now())
	}
	if reflect.ValueOf(rec.pace.sleep).Pointer() != reflect.ValueOf(paceSleep).Pointer() {
		t.Error("pacer sleep is not paceSleep — a real run would not wait")
	}
}

// runWithPacer 는 시험 세계의 open 에 간격기(가짜 쉼 — 적기만 함)를 붙임. 세계의 시계는 고정이라 같은 끝점의 둘째 요청부터 매번 1초를 쉬라고 함.
func runWithPacer(t *testing.T, slept *[]time.Duration) {
	t.Helper()
	orig := runDeps.open
	runDeps.open = func(configDir string, rec *sourceRecorder) (officialReader, error) {
		rec.pace = newRunPacer(rec.now)
		rec.pace.sleep = func(_ context.Context, d time.Duration) error {
			*slept = append(*slept, d)
			return nil
		}
		return orig(configDir, rec)
	}
}

// TestRunPrintsPaceLine 은 간격기가 붙은 run 이 성공하면 간격 줄을 전송 계측 줄 바로 앞에 한 번 냄을 고정함(「HTTP 시도」 줄이 마지막 · 전송 계측이 그 앞이라는 계약 유지).
// 간격기가 없는 실행(시험 세계의 기본)은 그 줄을 내지 않음.
func TestRunPrintsPaceLine(t *testing.T) {
	day := "2025-10-27"
	w := newRunWorld(t, []string{day})
	rc, out, errOut := w.run(t, atKST(day, 15, 45), "--market", "KR", "--date", day, "--stage", StageFills)
	if rc != 0 {
		t.Fatalf("체결 단계 rc %d %s", rc, errOut)
	}
	if strings.Contains(out, "호출 간격") {
		t.Errorf("stdout %q, a run without a pacer must not print the pace line", out)
	}
	var slept []time.Duration
	runWithPacer(t, &slept)
	rc, out, errOut = w.run(t, atKST(day, 20, 30), "--market", "KR", "--date", day, "--stage", stageSignals)
	if rc != 0 {
		t.Fatalf("신호 단계 rc %d %s", rc, errOut)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) < 3 {
		t.Fatalf("stdout %q, want at least three lines", out)
	}
	pace, meter, last := lines[len(lines)-3], lines[len(lines)-2], lines[len(lines)-1]
	if !strings.HasPrefix(pace, "run: 호출 간격 — official/candles 요청 ") || !strings.Contains(pace, " · limit 미상 · 429 0 · 쉼 ") {
		t.Errorf("pace line %q, want the per-endpoint pace line third from the end", pace)
	}
	if !strings.HasPrefix(meter, "run: 전송 계측 — ") || !strings.HasPrefix(last, "run: HTTP 시도 ") {
		t.Errorf("last two lines %q · %q, want the meter line then the attempts line", meter, last)
	}
	if strings.Count(out, "호출 간격") != 1 {
		t.Errorf("stdout %q, want the pace line once", out)
	}
	if len(slept) == 0 {
		t.Fatal("the pacer never asked to sleep — it is not on the run's transport")
	}
	for _, d := range slept {
		if d != time.Second {
			t.Fatalf("slept %v, want 1s every time(the fixture sends no limit headers and the clock is fixed)", slept)
		}
	}
}

// TestRunFailurePrintsPaceLine 은 멈춘 실행의 실패 문구에도 간격 줄이 전송 계측 뒤에 붙음을 고정함(429 를 준 끝점이 여기서 보임).
func TestRunFailurePrintsPaceLine(t *testing.T) {
	day := "2025-10-27"
	w := newRunWorld(t, []string{day})
	if rc, _, errOut := w.run(t, atKST(day, 15, 45), "--market", "KR", "--date", day, "--stage", StageFills); rc != 0 {
		t.Fatalf("체결 단계 rc %d %s", rc, errOut)
	}
	w.f.fail = func(rw http.ResponseWriter, r *http.Request) bool {
		if r.URL.Path == "/api/v1/candles" {
			http.Error(rw, "slow", http.StatusTooManyRequests)
			return true
		}
		return false
	}
	var slept []time.Duration
	runWithPacer(t, &slept)
	rc, _, errOut := w.run(t, atKST(day, 20, 30), "--market", "KR", "--date", day, "--stage", stageSignals)
	if rc != 1 {
		t.Fatalf("rc %d err %q, want a dropped stage", rc, errOut)
	}
	i, j := strings.Index(errOut, "(전송 계측 — "), strings.Index(errOut, "(호출 간격 — ")
	if i < 0 || j < i {
		t.Fatalf("err %q, want the pace line after the meter line", errOut)
	}
	if !strings.Contains(errOut[j:], "official/candles 요청 1 · limit 미상 · 429 1 · 쉼 ") {
		t.Errorf("err %q, want the endpoint that answered 429 in the pace line", errOut)
	}
}
