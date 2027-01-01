package main

// run_meter_429_test.go 는 429 응답 기록(run_meter_429.go — design D10 188)을 고정함: 실패 문구에 싣는 글자 · 싣지 않는 것 · 본문을 그대로 돌려주는 것.

import (
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

// meter429Rec 은 정해 둔 응답 하나만 돌려주는 기록 전송임. 시각은 2026-12-30 06:45:07Z(= 15:45:07 KST)로 고정함.
func meter429Rec(t *testing.T, code int, h http.Header, body io.Reader) *sourceRecorder {
	origin, _ := url.Parse("https://meter.test")
	at := time.Date(2026, 12, 30, 6, 45, 7, 0, time.UTC)
	old := runDeps.now
	t.Cleanup(func() { runDeps.now = old })
	runDeps.now = func() time.Time { return at }
	return &sourceRecorder{origin: origin, now: runDeps.now, base: runRoundTrip(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: code, Body: io.NopCloser(body), Header: h, Request: r}, nil
	})}
}

// TestMeter429Line 은 429 응답의 오류 코드 · Retry-After · 한도 헤더 셋 · 받은 KST 초가 계측 줄 끝에 실림을 고정함.
// 한도 헤더는 하나씩 따로 읽음(셋 중 하나만 온 것도 단서임). 모르는 글자(본문 · 헤더 원문 · requestId)는 싣지 않음.
func TestMeter429Line(t *testing.T) {
	hdr := func(kv ...string) http.Header {
		h := http.Header{}
		for i := 0; i < len(kv); i += 2 {
			h.Add(kv[i], kv[i+1])
		}
		return h
	}
	const envelope = `{"error":{"requestId":"SECRETREQ","code":"edge-rate-limit-exceeded","message":"SECRETMSG"}}`
	cases := []struct {
		name string
		h    http.Header
		body string
		want string
	}{
		{"다 옴", hdr("Retry-After", "3", "X-RateLimit-Limit", "20", "X-RateLimit-Remaining", "2", "X-RateLimit-Reset", "1"), envelope,
			"code edge-rate-limit-exceeded · Retry-After 3 · limit 20 · remaining 2 · reset 1"},
		{"일부만 옴", hdr("X-RateLimit-Remaining", "0"), `{"error":{"code":"rate-limit-exceeded"}}`,
			"code rate-limit-exceeded · Retry-After 없음 · limit 없음 · remaining 0 · reset 없음"},
		{"숫자 아닌 헤더", hdr("Retry-After", "SECRETHDR", "X-RateLimit-Limit", "-1", "X-RateLimit-Reset", "1", "X-RateLimit-Reset", "2"), envelope,
			"code edge-rate-limit-exceeded · Retry-After 못 읽음 · limit 못 읽음 · remaining 없음 · reset 못 읽음"},
		{"JSON 아님", hdr(), "<html>SECRETBODY</html>", "code 못 읽음 · Retry-After 없음 · limit 없음 · remaining 없음 · reset 없음"},
		{"코드 없음", hdr(), `{"error":{}}`, "code 없음 · Retry-After 없음 · limit 없음 · remaining 없음 · reset 없음"},
		{"코드 이름 모양 아님", hdr(), `{"error":{"code":"SECRET code"}}`, "code 못 읽음 · Retry-After 없음 · limit 없음 · remaining 없음 · reset 없음"},
		{"코드 뒤에 딴 글자", hdr(), `{"error":{"code":"ok SECRET"}}`, "code 못 읽음 · Retry-After 없음 · limit 없음 · remaining 없음 · reset 없음"},
		{"코드 65자", hdr(), `{"error":{"code":"` + strings.Repeat("a", 65) + `"}}`, "code 못 읽음 · Retry-After 없음 · limit 없음 · remaining 없음 · reset 없음"},
		{"봉투 아닌 JSON", hdr(), `{"code":"x"}`, "code 못 읽음 · Retry-After 없음 · limit 없음 · remaining 없음 · reset 없음"},
		{"긴 본문", hdr(), `{"error":{"code":"a","message":"` + strings.Repeat("x", 3*meter429BodyMax) + `"}}`,
			"code 못 읽음 · Retry-After 없음 · limit 없음 · remaining 없음 · reset 없음"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := meter429Rec(t, http.StatusTooManyRequests, c.h, strings.NewReader(c.body))
			req, _ := http.NewRequest(http.MethodGet, "https://meter.test/api/v1/candles?symbols=SECRETQUERY", nil)
			resp, err := rec.RoundTrip(req)
			if err != nil {
				t.Fatal(err)
			}
			// 공식 클라이언트가 같은 본문을 이어서 읽음 — 엿본 만큼 잘려 나가면 안 됨.
			if got, err := io.ReadAll(resp.Body); err != nil || string(got) != c.body {
				t.Errorf("body after the meter: %d bytes (err %v), want the %d sent", len(got), err, len(c.body))
			}
			line := rec.meter.String()
			if want := " · 첫 429 응답(2026-12-30 15:45:07 KST · " + c.want + ")"; !strings.HasSuffix(line, want) {
				t.Errorf("meter %q, want suffix %q", line, want)
			}
			if strings.Contains(line, "SECRET") {
				t.Errorf("meter %q carries raw text from the request or the response", line)
			}
		})
	}
}

// TestMeter429OnlyOnGET429 는 429 가 아닌 응답과 토큰 발급의 429 는 적지 않음을 고정함(토큰 응답은 세기만 한다는 기존 계약).
func TestMeter429OnlyOnGET429(t *testing.T) {
	for _, c := range []struct {
		method, path string
		code         int
	}{{http.MethodGet, "/api/v1/candles", 200}, {http.MethodGet, "/api/v1/candles", 503}, {http.MethodPost, officialTokenPath, 429}} {
		rec := meter429Rec(t, c.code, http.Header{}, strings.NewReader(`{"error":{"code":"x"}}`))
		req, _ := http.NewRequest(c.method, "https://meter.test"+c.path, nil)
		if _, err := rec.RoundTrip(req); err != nil {
			t.Fatal(err)
		}
		if line := rec.meter.String(); strings.Contains(line, "첫 429") {
			t.Errorf("%s %d: meter %q, want no 429 detail", c.method, c.code, line)
		}
	}
}

// TestMeter429KeepsFirst 는 429 가 두 번 오면 첫 응답을 남김을 고정함 — 실행을 멈추게 한 응답이 첫 번째임.
func TestMeter429KeepsFirst(t *testing.T) {
	rec := meter429Rec(t, http.StatusTooManyRequests, http.Header{"Retry-After": {"7"}}, strings.NewReader(`{"error":{"code":"first"}}`))
	for range 2 {
		req, _ := http.NewRequest(http.MethodGet, "https://meter.test/api/v1/candles", nil)
		if _, err := rec.RoundTrip(req); err != nil {
			t.Fatal(err)
		}
		rec.base = runRoundTrip(func(r *http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: 429, Body: io.NopCloser(strings.NewReader(`{"error":{"code":"second"}}`)), Header: http.Header{}, Request: r}, nil
		})
	}
	if line := rec.meter.String(); !strings.Contains(line, "code first · Retry-After 7") || strings.Contains(line, "second") {
		t.Errorf("meter %q, want only the first 429", line)
	}
}

// meter429BrokenBody 는 몇 바이트 뒤 끊기는 본문임. 끊긴 뒤 다시 읽으면 다른 오류를 냄 — 표준 HTTP/1 전송이 취소 오류를 첫 읽기에만 주는 것과 같은 모양.
type meter429BrokenBody struct{ reads, closes int }

var errMeter429Cut = errors.New("made-up cut")

func (b *meter429BrokenBody) Read(p []byte) (int, error) {
	switch b.reads++; b.reads {
	case 1:
		return copy(p, `{"err`), nil
	case 2:
		return 0, errMeter429Cut
	}
	return 0, errors.New("made-up later error")
}

func (b *meter429BrokenBody) Close() error { b.closes++; return nil }

// TestMeter429BrokenBodyStillFails 는 본문이 끊기면 적기만 「못 읽음」 이고 처음 난 읽기 오류와 닫기가 본문을 쓰는 쪽에서 원래 본문으로 그대로 이어짐을 고정함.
func TestMeter429BrokenBodyStillFails(t *testing.T) {
	cut := &meter429BrokenBody{}
	rec := meter429Rec(t, http.StatusTooManyRequests, http.Header{}, nil)
	rec.base = runRoundTrip(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 429, Body: cut, Header: http.Header{}, Request: r}, nil
	})
	req, _ := http.NewRequest(http.MethodGet, "https://meter.test/api/v1/candles", nil)
	resp, err := rec.RoundTrip(req)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := io.ReadAll(resp.Body); !errors.Is(err, errMeter429Cut) || string(got) != `{"err` {
		t.Errorf("body %q err %v, want the sent bytes and the first cut error", got, err)
	}
	if resp.Body.Close(); cut.closes != 1 {
		t.Errorf("closes %d, want the original body closed once", cut.closes)
	}
	if line := rec.meter.String(); !strings.Contains(line, "code 못 읽음") {
		t.Errorf("meter %q", line)
	}
}

// TestRunFailureCarries429Detail 은 run 명령의 실패 문구(사람이 실제로 보는 자리)에 429 응답 기록이 실림을 고정함.
func TestRunFailureCarries429Detail(t *testing.T) {
	day := "2025-10-27"
	w := newRunWorld(t, []string{day})
	if rc, _, errOut := w.run(t, atKST(day, 15, 45), "--market", "KR", "--date", day, "--stage", StageFills); rc != 0 {
		t.Fatalf("체결 단계 rc %d %s", rc, errOut)
	}
	w.f.fail = func(rw http.ResponseWriter, r *http.Request) bool {
		if r.URL.Path != "/api/v1/prices" {
			return false
		}
		rw.Header().Set("Retry-After", "5")
		rw.WriteHeader(http.StatusTooManyRequests)
		io.WriteString(rw, `{"error":{"code":"edge-rate-limit-exceeded"}}`)
		return true
	}
	rc, _, errOut := w.run(t, atKST(day, 20, 30), "--market", "KR", "--date", day, "--stage", stageSignals)
	if rc != 1 || !strings.Contains(errOut, "official_rate_limited") || !strings.Contains(errOut, " · 첫 429 응답("+day+" 20:30:00 KST · code edge-rate-limit-exceeded · Retry-After 5 · ") {
		t.Errorf("rc %d err %q, want the 429 detail next to the meter", rc, errOut)
	}
}
