//go:build a235live

package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// 가짜 서버 시험 — 실호출 전에 상한 · 401/429 정지 · 헤더 · 토큰 · 자격 미기록을 못 박음(tasks 4.1).

const (
	fakeAPIKey    = "APIKEY-a235-DO-NOT-LOG"
	fakeSecretKey = "SECRET-a235-DO-NOT-LOG"
	fakeToken     = "TOKEN-a235-DO-NOT-LOG"
)

type fakeBroker struct {
	mu          sync.Mutex
	api, tokens int
	authSeen    int // Authorization 헤더가 토큰을 실어 도착한 /api/ 요청 수
	apiStatus   func(n int) int
	detailBody  string
}

func (f *fakeBroker) counts() (api, tokens, auth int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.api, f.tokens, f.authSeen
}

func listedBody(prefix string, n int) string {
	var rows []string
	for i := 0; i < n; i++ {
		rows = append(rows, fmt.Sprintf(`{"symbol":"%s%03d","name":"n","securityType":"STOCK","isCommonShare":true,"isinCode":"X"}`, prefix, i))
	}
	return `{"result":[` + strings.Join(rows, ",") + `]}`
}

const okDetailBody = `{"result":[{"symbol":"K000","name":"n","market":"KOSPI","currency":"KRW","status":"ACTIVE","securityType":"STOCK","isCommonShare":true,"sharesOutstanding":"0"}]}`

func startFake(t *testing.T, f *fakeBroker) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		if r.URL.Path == "/oauth2/token" {
			f.tokens++
			_, _ = w.Write([]byte(`{"access_token":"` + fakeToken + `","expires_in":3600,"token_type":"Bearer"}`))
			return
		}
		f.api++
		if r.Header.Get("Authorization") == "Bearer "+fakeToken {
			f.authSeen++
		}
		if f.apiStatus != nil {
			if code := f.apiStatus(f.api); code != http.StatusOK {
				w.WriteHeader(code)
				_, _ = w.Write([]byte(`{"error":"fake"}`))
				return
			}
		}
		switch {
		case r.URL.Path == "/api/v1/stocks/all" && r.URL.Query().Get("market") == "KOSPI":
			_, _ = w.Write([]byte(listedBody("K", 250)))
		case r.URL.Path == "/api/v1/stocks/all":
			_, _ = w.Write([]byte(listedBody("U", 3)))
		case r.URL.Path == "/api/v1/stocks":
			body := f.detailBody
			if body == "" {
				body = okDetailBody
			}
			_, _ = w.Write([]byte(body))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

// setupDirs 는 자격 파일 + 만료된 토큰 캐시를 둔 config 디렉터리와 빈 출력 디렉터리를 만듦(만료 → 토큰 교환이 recorder 를 지나감).
func setupDirs(t *testing.T) (configDir, outDir string) {
	t.Helper()
	configDir, outDir = t.TempDir(), filepath.Join(t.TempDir(), "out")
	creds, _ := json.Marshal(map[string]string{"apiKey": fakeAPIKey, "secretKey": fakeSecretKey})
	if err := os.WriteFile(filepath.Join(configDir, "openapi-credentials.json"), creds, 0o600); err != nil {
		t.Fatal(err)
	}
	expired := `{"access_token":"EXPIRED","expires_at":"2000-01-01T00:00:00Z"}`
	if err := os.WriteFile(filepath.Join(configDir, "openapi-token.json"), []byte(expired), 0o600); err != nil {
		t.Fatal(err)
	}
	return configDir, outDir
}

// assertNoSecrets 는 출력 디렉터리의 모든 파일(gzip 은 푼 뒤가 아니라 원 바이트 — 본문은 가짜 서버 것) · 로그에 자격 · 토큰 · 헤더 이름이 없음을 단언함.
func assertNoSecrets(t *testing.T, outDir string, log string) {
	t.Helper()
	forbidden := []string{fakeAPIKey, fakeSecretKey, fakeToken, "Authorization", "authorization", "Bearer"}
	check := func(where, text string) {
		for _, f := range forbidden {
			if strings.Contains(text, f) {
				t.Fatalf("%s contains %q", where, f)
			}
		}
	}
	check("log", log)
	entries, _ := os.ReadDir(outDir)
	for _, e := range entries {
		data, err := os.ReadFile(filepath.Join(outDir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		check(e.Name(), string(data))
	}
}

func readMeta(t *testing.T, outDir string) []attemptRecord {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(outDir, "meta.json"))
	if err != nil {
		t.Fatal(err)
	}
	var m []attemptRecord
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestA235HarnessHappyPathSavesFourBodiesAndNoSecrets(t *testing.T) {
	f := &fakeBroker{}
	srv := startFake(t, f)
	configDir, outDir := setupDirs(t)
	var log bytes.Buffer
	if err := realMain([]string{"--config-dir", configDir, "--out", outDir, "--gap", "0s"}, &log, time.Now(), srv.URL); err != nil {
		t.Fatalf("run: %v\n%s", err, log.String())
	}
	api, tokens, auth := f.counts()
	if api != 4 || tokens != 1 || auth != 4 {
		t.Fatalf("api=%d tokens=%d auth=%d, want 4 1 4", api, tokens, auth)
	}
	for _, name := range []string{"01-kospi-listed.body.gz", "02-kospi-details.body.gz", "03-nasdaq-listed.body.gz", "04-nasdaq-details.body.gz"} {
		if _, err := os.Stat(filepath.Join(outDir, name)); err != nil {
			t.Fatal(err)
		}
	}
	kr, _ := os.ReadFile(filepath.Join(outDir, "kr-symbols.txt"))
	if n := strings.Count(string(kr), "\n"); n != 200 {
		t.Fatalf("kr-symbols lines = %d, want 200 (first 200 of 250)", n)
	}
	us, _ := os.ReadFile(filepath.Join(outDir, "us-symbols.txt"))
	if string(us) != "U000\nU001\nU002\n" {
		t.Fatalf("us-symbols = %q", us)
	}
	meta := readMeta(t, outDir)
	if len(meta) != 4 {
		t.Fatalf("meta entries = %d", len(meta))
	}
	for i, m := range meta {
		if m.Call != i+1 || m.Attempt != i+1 || m.CallAttempt != 1 || m.Method != "GET" || m.Status != 200 || m.SHA256 == "" || m.TimeKST == "" {
			t.Fatalf("meta[%d] = %+v", i, m)
		}
	}
	// dry-run 이 출력하는 질의(고정 글)와 실제 클라이언트가 보낸 질의가 같음.
	for i, market := range map[int]string{0: "KOSPI", 2: "NASDAQ"} {
		want := "commonShare=true&market=" + market + "&securityType=STOCK"
		if meta[i].Path != "/api/v1/stocks/all" || meta[i].Query != want {
			t.Fatalf("meta[%d] %s?%s, want /api/v1/stocks/all?%s", i, meta[i].Path, meta[i].Query, want)
		}
		var dry bytes.Buffer
		if err := realMain([]string{"--config-dir", configDir, "--dry-run"}, &dry, time.Now(), srv.URL); err != nil || !strings.Contains(dry.String(), "GET /api/v1/stocks/all?"+want) {
			t.Fatalf("dry-run does not print %s: %v\n%s", want, err, dry.String())
		}
	}
	if meta[1].Query != "symbols="+strings.Join(strings.Split(strings.TrimSpace(string(kr)), "\n"), "%2C") {
		t.Fatalf("detail query does not match kr-symbols.txt")
	}
	assertNoSecrets(t, outDir, log.String())
}

func TestA235HarnessStopsAtTheFirst401Or429(t *testing.T) {
	for _, code := range []int{http.StatusUnauthorized, http.StatusTooManyRequests} {
		t.Run(fmt.Sprint(code), func(t *testing.T) {
			f := &fakeBroker{apiStatus: func(int) int { return code }}
			srv := startFake(t, f)
			configDir, outDir := setupDirs(t)
			var log bytes.Buffer
			err := realMain([]string{"--config-dir", configDir, "--out", outDir, "--gap", "0s"}, &log, time.Now(), srv.URL)
			if err == nil || !strings.Contains(err.Error(), "stopped") {
				t.Fatalf("err = %v, want stopped", err)
			}
			// 401 뒤 클라이언트의 토큰 재발급 · 재시도까지 recorder 가 막음 — /api/ 1 회, 토큰 1 회(처음 교환)뿐.
			api, tokens, _ := f.counts()
			if api != 1 || tokens != 1 {
				t.Fatalf("api=%d tokens=%d, want 1 1", api, tokens)
			}
			if meta := readMeta(t, outDir); len(meta) != 1 || meta[0].Status != code {
				t.Fatalf("meta = %+v", meta)
			}
			assertNoSecrets(t, outDir, log.String())
		})
	}
}

func TestA235HarnessRetriesA5xxOnceThenStops(t *testing.T) {
	f := &fakeBroker{apiStatus: func(int) int { return http.StatusBadGateway }}
	srv := startFake(t, f)
	configDir, outDir := setupDirs(t)
	var log bytes.Buffer
	if err := realMain([]string{"--config-dir", configDir, "--out", outDir, "--gap", "0s"}, &log, time.Now(), srv.URL); err == nil {
		t.Fatal("run succeeded on 502")
	}
	if api, _, _ := f.counts(); api != 2 {
		t.Fatalf("api = %d, want 2 (one retry)", api)
	}
	meta := readMeta(t, outDir)
	if len(meta) != 2 || meta[0].BodyFile != "01-kospi-listed.try1.body.gz" || meta[1].BodyFile != "01-kospi-listed.try2.body.gz" {
		t.Fatalf("meta = %+v", meta)
	}
}

func TestA235HarnessSameDecodeFailureOnTheSameBodyIsAResult(t *testing.T) {
	// market 이 빠진 상세 — 같은 본문 두 번이면 그것이 결과로 멈춤.
	f := &fakeBroker{detailBody: `{"result":[{"symbol":"K000","name":"n","currency":"KRW","status":"ACTIVE","securityType":"STOCK","isCommonShare":true,"sharesOutstanding":"1"}]}`}
	srv := startFake(t, f)
	configDir, outDir := setupDirs(t)
	var log bytes.Buffer
	err := realMain([]string{"--config-dir", configDir, "--out", outDir, "--gap", "0s"}, &log, time.Now(), srv.URL)
	if err == nil || !strings.Contains(err.Error(), "same body") {
		t.Fatalf("err = %v, want same-body stop", err)
	}
	if api, _, _ := f.counts(); api != 3 {
		t.Fatalf("api = %d, want 3 (listed, details, details retry)", api)
	}
}

func TestA235HarnessRecorderRefusesTheSeventhAPIAttempt(t *testing.T) {
	f := &fakeBroker{}
	srv := startFake(t, f)
	rec := &recorder{base: http.DefaultTransport, max: maxAPIAttempts}
	hc := &http.Client{Transport: rec}
	for i := 1; i <= 7; i++ {
		resp, err := hc.Get(srv.URL + "/api/v1/stocks?symbols=K000")
		if i <= 6 {
			if err != nil {
				t.Fatalf("attempt %d: %v", i, err)
			}
			_ = resp.Body.Close()
			continue
		}
		if !errors.Is(err, errRefused) {
			t.Fatalf("attempt 7 err = %v, want errRefused", err)
		}
	}
	if api, _, _ := f.counts(); api != 6 {
		t.Fatalf("server saw %d /api/ requests, want 6", api)
	}
}

func TestA235HarnessDryRunAndMissingInputsSendNothing(t *testing.T) {
	f := &fakeBroker{}
	srv := startFake(t, f)
	configDir, outDir := setupDirs(t)
	var log bytes.Buffer
	if err := realMain([]string{"--config-dir", configDir, "--out", outDir, "--dry-run"}, &log, time.Now(), srv.URL); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(log.String(), "1 GET /api/v1/stocks/all?commonShare=true&market=KOSPI&securityType=STOCK") {
		t.Fatalf("dry-run output:\n%s", log.String())
	}
	if err := realMain([]string{"--out", outDir}, &log, time.Now(), srv.URL); err == nil || !strings.Contains(err.Error(), "--config-dir") {
		t.Fatalf("missing --config-dir: %v", err)
	}
	empty := t.TempDir()
	if err := realMain([]string{"--config-dir", empty, "--out", outDir, "--gap", "0s"}, &log, time.Now(), srv.URL); err == nil || !strings.Contains(err.Error(), "token file missing") {
		t.Fatalf("missing token file: %v", err)
	}
	if api, tokens, _ := f.counts(); api != 0 || tokens != 0 {
		t.Fatalf("api=%d tokens=%d, want 0 0", api, tokens)
	}
}

func TestA235HarnessApprovedWindow(t *testing.T) {
	cases := map[string]bool{
		"2026-12-07T08:59:00+09:00": false, "2026-12-07T09:00:00+09:00": true, "2026-12-07T09:30:00+09:00": false,
		"2026-12-07T09:49:59+09:00": false, "2026-12-07T09:50:00+09:00": true, "2026-12-07T16:20:00+09:00": false,
		"2026-12-07T16:40:00+09:00": true,
	}
	for at, ok := range cases {
		now, _ := time.Parse(time.RFC3339, at)
		if err := approvedWindow(now); (err == nil) != ok {
			t.Fatalf("%s: err = %v, want ok=%v", at, err, ok)
		}
	}
	// 승인 창 밖이면 공식 URL 실행은 요청 전 거절.
	configDir, outDir := setupDirs(t)
	before, _ := time.Parse(time.RFC3339, "2026-12-07T08:00:00+09:00")
	var log bytes.Buffer
	if err := realMain([]string{"--config-dir", configDir, "--out", outDir}, &log, before, ""); err == nil || !strings.Contains(err.Error(), "approved start") {
		t.Fatalf("err = %v", err)
	}
}
