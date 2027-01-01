package main

// run_meter_test.go 는 전송 계측(run_meter.go — tasks 5.2 의 「401 복구 횟수 · 한도 헤더 값 · 호출 수」 를 셀 자리)을 고정함.
// 계측은 판정 입력이 아님: stdout 한 줄과 실패 문구에만 실림. 시험은 세는 대상(서버로 보낸 요청만 · GET 과 토큰 발급을 따로)과 줄 글자를 봄.

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/official"
)

// TestCallMeterCountsTransport 는 기록 전송이 서버로 보낸 요청만 세고, 허용 목록 GET(상태 코드별 · 전송 오류)과 토큰 발급 POST(횟수 · 2xx 수)를 따로 셈을 고정함.
// 한도 헤더는 GET 응답에서 셋이 다 읽힐 때만 셈: limit 은 가장 최근 값, remaining 은 최솟값, reset 은 최댓값 — 응답 순서를 「최근 ≠ 최소 ≠ 최대」 가 되게 둠.
// 거절한 요청(허용 목록 밖)은 보낸 것이 아니라 세지 않음. 토큰 응답의 한도 헤더는 읽지 않음(remaining 0 을 실어 둠).
func TestCallMeterCountsTransport(t *testing.T) {
	lim := func(l, rem, reset string) http.Header {
		h := http.Header{}
		for k, v := range map[string]string{"X-RateLimit-Limit": l, "X-RateLimit-Remaining": rem, "X-RateLimit-Reset": reset} {
			if v != "" {
				h.Set(k, v)
			}
		}
		return h
	}
	type step struct {
		method, path string
		code         int // 0 = 전송 오류
		h            http.Header
	}
	steps := []step{
		{http.MethodGet, "/api/v1/candles", 200, lim("10", "7", "1")},
		{http.MethodGet, "/api/v1/candles", 200, lim("10", "3", "2")},
		{http.MethodGet, "/api/v1/prices", 200, lim("20", "5", "0")},
		{http.MethodGet, "/api/v1/stocks", 401, lim("", "", "")},
		{http.MethodPost, officialTokenPath, 200, lim("20", "0", "9")}, // 토큰 응답의 헤더는 한도 값에 섞이지 않음
		{http.MethodPost, officialTokenPath, 500, nil},
		{http.MethodPost, officialTokenPath, 0, nil},
		{http.MethodGet, "/api/v1/stocks", 0, nil},
		{http.MethodGet, "/api/v1/stocks", 429, lim("20", "", "")}, // 셋 중 하나만 옴 — 읽힌 응답으로 세지 않음
		{http.MethodGet, "/api/v1/candles", 200, lim("20", "9", "1")},
	}
	i := 0
	base := runRoundTrip(func(r *http.Request) (*http.Response, error) {
		s := steps[i]
		i++
		if s.method != r.Method || s.path != r.URL.Path {
			t.Fatalf("step %d: got %s %s, want %s %s", i, r.Method, r.URL.Path, s.method, s.path)
		}
		if s.code == 0 {
			return nil, errors.New("made-up dial failure")
		}
		h := s.h
		if h == nil {
			h = http.Header{}
		}
		return &http.Response{StatusCode: s.code, Body: io.NopCloser(strings.NewReader(`{}`)), Header: h, Request: r}, nil
	})
	old := runDeps.now
	t.Cleanup(func() { runDeps.now = old })
	runDeps.now = func() time.Time { return atKST("2025-10-27", 15, 45) }
	origin, _ := url.Parse("https://meter.test")
	rec := &sourceRecorder{base: base, now: time.Now, origin: origin}
	if got, want := rec.meter.String(), "GET 응답 0 · 전송 오류 0 · 토큰 발급 0(2xx 0) · 한도 헤더 읽힘 0 / 0"; got != want {
		t.Errorf("empty meter %q, want %q", got, want)
	}
	for _, s := range steps {
		req, _ := http.NewRequest(s.method, "https://meter.test"+s.path+"?symbols=SECRETQUERY", nil)
		if resp, err := rec.RoundTrip(req); err == nil {
			resp.Body.Close()
		}
	}
	// 허용 목록 밖 요청은 서버에 닿지 않음 — 세지 않음.
	req, _ := http.NewRequest(http.MethodGet, "https://meter.test/api/v1/accounts", nil)
	if _, err := rec.RoundTrip(req); err == nil || i != len(steps) {
		t.Fatalf("refused request reached the server (err %v, sent %d)", err, i)
	}
	// 429 응답의 기록(run_meter_429.go)은 줄 끝에 붙음 — 글자는 run_meter_429_test.go 가 고정함.
	const want = "GET 응답 200×4 401×1 429×1 · 전송 오류 1 · 토큰 발급 3(2xx 1) · 한도 헤더 읽힘 4 / 6 · limit 20 · remaining 최소 3 · reset 최대 2" +
		" · 첫 429 응답(2025-10-27 15:45:00 KST · code 못 읽음 · Retry-After 없음 · limit 20 · remaining 없음 · reset 없음)"
	for n := 0; n < 30; n++ { // 상태 코드는 늘 오름차순(맵 순회 순서에 기대지 않음)
		if got := rec.meter.String(); got != want {
			t.Fatalf("meter line\n got %q\nwant %q", got, want)
		}
	}
	if strings.Contains(rec.meter.String(), "SECRETQUERY") {
		t.Error("meter line carries the query string")
	}
}

// TestRunPrintsMeterLine 은 run 이 성공하면 전송 계측 줄을 「HTTP 시도」 줄 바로 앞에 한 번 냄을 고정함(「HTTP 시도」 줄이 마지막이라는 기존 계약을 지킴).
// 실행 도중 GET 하나가 401 이고 토큰 재발급이 성공하는 경우를 넣어, 그 줄에서 「401 뒤 토큰 발급」 횟수를 읽을 수 있음을 봄.
func TestRunPrintsMeterLine(t *testing.T) {
	day := "2025-10-27"
	w := newRunWorld(t, []string{day})
	gets, ok, posts := 0, 0, 0
	runDeps.open = func(configDir string, rec *sourceRecorder) (officialReader, error) {
		base := w.f.srv.Client().Transport
		tr := runRoundTrip(func(r *http.Request) (*http.Response, error) {
			if r.Method == http.MethodPost && r.URL.Path == officialTokenPath {
				posts++
				body := `{"access_token":"meter-test-token","expires_in":3600,"token_type":"Bearer"}`
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{"Content-Type": {"application/json"}}, Request: r}, nil
			}
			if gets++; gets == 2 {
				return &http.Response{StatusCode: http.StatusUnauthorized, Body: io.NopCloser(strings.NewReader(`{}`)), Header: http.Header{}, Request: r}, nil
			}
			ok++
			return base.RoundTrip(r)
		})
		cl, err := openRecordedOfficial(configDir, rec, tr, official.WithBaseURL(w.f.srv.URL))
		if err != nil {
			return nil, err
		}
		w.trap = &officialTrapReader{c: cl}
		return w.trap, nil
	}
	rc, out, errOut := w.run(t, atKST(day, 15, 45), "--market", "KR", "--date", day, "--stage", StageFills)
	if rc != 0 || posts != 1 {
		t.Fatalf("rc %d token POSTs %d err %q, want a clean run with one token refresh", rc, posts, errOut)
	}
	line := fmt.Sprintf("run: 전송 계측 — GET 응답 200×%d 401×1 · 전송 오류 0 · 토큰 발급 1(2xx 1) · 한도 헤더 읽힘 0 / %d\n", ok, ok+1)
	at := strings.Index(out, line)
	if at < 0 || strings.Count(out, "run: 전송 계측") != 1 {
		t.Fatalf("stdout %q, want exactly one %q", out, line)
	}
	if rest := out[at+len(line):]; !strings.HasPrefix(rest, "run: HTTP 시도 ") || strings.Count(rest, "\n") != 1 {
		t.Errorf("after the meter line: %q, want only the HTTP 시도 line", rest)
	}
}

// TestRunFailureCarriesMeter 는 실패한 실행의 오류 문구에도 전송 계측이 붙음을 고정함 — 멈춘 실행(5xx · 429 · 401)이 가장 알아야 할 값이라 성공 줄에만 두지 않음.
func TestRunFailureCarriesMeter(t *testing.T) {
	day := "2025-10-27"
	w := newRunWorld(t, []string{day})
	if rc, _, errOut := w.run(t, atKST(day, 15, 45), "--market", "KR", "--date", day, "--stage", StageFills); rc != 0 {
		t.Fatalf("체결 단계 rc %d %s", rc, errOut)
	}
	w.f.fail = func(rw http.ResponseWriter, r *http.Request) bool {
		if r.URL.Path == "/api/v1/prices" {
			http.Error(rw, "busy", http.StatusServiceUnavailable)
			return true
		}
		return false
	}
	rc, out, errOut := w.run(t, atKST(day, 20, 30), "--market", "KR", "--date", day, "--stage", stageSignals)
	if rc != 1 || strings.Contains(out, "전송 계측") {
		t.Fatalf("rc %d stdout %q, want a failed run without the success line", rc, out)
	}
	if !strings.Contains(errOut, "(전송 계측 — GET 응답 200×") || !strings.Contains(errOut, " 503×1 · 전송 오류 0 · 토큰 발급 0(2xx 0) · 한도 헤더 읽힘 0 / ") {
		t.Errorf("err %q, want the meter with the 503 in it", errOut)
	}
}
