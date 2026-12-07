//go:build a235live

package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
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
	fakeEcho      = "ECHOED-a235-DO-NOT-LOG" // 브로커가 오류 본문에 되울린 값
	envAPIKey     = "ENVKEY-a235-NOT-THE-FILE"
)

type fakeBroker struct {
	mu          sync.Mutex
	api, tokens int
	authSeen    int // Authorization 헤더가 토큰을 실어 도착한 /api/ 요청 수
	apiStatus   func(n int) int
	apiBody     string // 비어 있지 않으면 200 아닌 /api/ 응답 본문
	detailBody  string
	tokenStatus int    // 0 이면 200
	tokenBody   string // tokenStatus 응답 본문
	clientIDs   []string
	hangUpAPI   int // 이 번호의 /api/ 요청은 다 읽은 뒤 응답 없이 연결을 끊음(재사용 연결 재전송 재현, 외부 리뷰 2)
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
			_ = r.ParseForm()
			f.clientIDs = append(f.clientIDs, r.PostForm.Get("client_id"))
			if f.tokenStatus != 0 {
				w.WriteHeader(f.tokenStatus)
				_, _ = w.Write([]byte(f.tokenBody))
				return
			}
			_, _ = w.Write([]byte(`{"access_token":"` + fakeToken + `","expires_in":3600,"token_type":"Bearer"}`))
			return
		}
		f.api++
		if r.Header.Get("Authorization") == "Bearer "+fakeToken {
			f.authSeen++
		}
		if f.api == f.hangUpAPI {
			conn, _, err := w.(http.Hijacker).Hijack()
			if err == nil {
				_ = conn.Close()
			}
			return
		}
		if f.apiStatus != nil {
			if code := f.apiStatus(f.api); code != http.StatusOK {
				w.WriteHeader(code)
				body := f.apiBody
				if body == "" {
					body = `{"error":"fake"}`
				}
				_, _ = w.Write([]byte(body))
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

// assertNoSecrets 는 출력 디렉터리의 모든 파일(gz 는 푼 본문) · 로그 · 반환 오류에 자격 · 토큰 · 헤더 이름 · 되울린 값이 없음을 단언함.
func assertNoSecrets(t *testing.T, outDir string, log string, extra ...string) {
	t.Helper()
	forbidden := append([]string{fakeAPIKey, fakeSecretKey, fakeToken, fakeEcho, "Authorization", "authorization", "Bearer"}, extra...)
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
		if strings.HasSuffix(e.Name(), ".gz") {
			zr, err := gzip.NewReader(bytes.NewReader(data))
			if err != nil {
				t.Fatal(err)
			}
			if data, err = io.ReadAll(zr); err != nil {
				t.Fatal(err)
			}
		}
		check(e.Name(), string(data)) // gz 는 푼 본문을 봄(외부 리뷰 3)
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
	if err := realMain([]string{"--config-dir", configDir, "--out", outDir, "--gap", "0s"}, &log, a235InWindow(), srv.URL); err != nil {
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
		if err := realMain([]string{"--config-dir", configDir, "--dry-run"}, &dry, a235InWindow(), srv.URL); err != nil || !strings.Contains(dry.String(), "GET /api/v1/stocks/all?"+want) {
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
			err := realMain([]string{"--config-dir", configDir, "--out", outDir, "--gap", "0s"}, &log, a235InWindow(), srv.URL)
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
	if err := realMain([]string{"--config-dir", configDir, "--out", outDir, "--gap", "0s"}, &log, a235InWindow(), srv.URL); err == nil {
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
	err := realMain([]string{"--config-dir", configDir, "--out", outDir, "--gap", "0s"}, &log, a235InWindow(), srv.URL)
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
	rec := newRecorder(a235InWindow())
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
	if err := realMain([]string{"--config-dir", configDir, "--out", outDir, "--dry-run"}, &log, a235InWindow(), srv.URL); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(log.String(), "1 GET /api/v1/stocks/all?commonShare=true&market=KOSPI&securityType=STOCK") {
		t.Fatalf("dry-run output:\n%s", log.String())
	}
	if err := realMain([]string{"--out", outDir}, &log, a235InWindow(), srv.URL); err == nil || !strings.Contains(err.Error(), "--config-dir") {
		t.Fatalf("missing --config-dir: %v", err)
	}
	empty := t.TempDir()
	if err := realMain([]string{"--config-dir", empty, "--out", outDir, "--gap", "0s"}, &log, a235InWindow(), srv.URL); err == nil || !strings.Contains(err.Error(), "token file missing") {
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
	if err := realMain([]string{"--config-dir", configDir, "--out", outDir}, &log, func() time.Time { return before }, ""); err == nil || !strings.Contains(err.Error(), "approved start") {
		t.Fatalf("err = %v", err)
	}
}

// 외부 리뷰 2 — 재사용 연결이 응답 전에 끊기면 Go transport 가 GET 을 안에서 다시 보냄. 서버가 받은 /api/ 수 = recorder 시도 수여야 함.
func TestA235HarnessServerCountEqualsRecorderCountOnAHungUpConnection(t *testing.T) {
	f := &fakeBroker{hangUpAPI: 2}
	srv := startFake(t, f)
	configDir, outDir := setupDirs(t)
	var log bytes.Buffer
	_ = realMain([]string{"--config-dir", configDir, "--out", outDir, "--gap", "0s"}, &log, a235InWindow(), srv.URL)
	api, _, _ := f.counts()
	var recorded int
	for _, l := range strings.Split(log.String(), "\n") {
		if strings.HasPrefix(l, "total /api/ attempts: ") {
			_, _ = fmt.Sscanf(l, "total /api/ attempts: %d", &recorded)
		}
	}
	if recorded == 0 || api != recorded {
		t.Fatalf("server saw %d /api/ requests, recorder counted %d\n%s", api, recorded, log.String())
	}
}

// 외부 리뷰 3 — 토큰 교환 400 본문에 되울린 비밀이 출력 · 반환 오류 · meta 로 새지 않음.
func TestA235HarnessTokenExchangeErrorBodyIsNotPrinted(t *testing.T) {
	f := &fakeBroker{tokenStatus: http.StatusBadRequest, tokenBody: `{"client_secret":"` + fakeEcho + `"}`}
	srv := startFake(t, f)
	configDir, outDir := setupDirs(t)
	var log bytes.Buffer
	err := realMain([]string{"--config-dir", configDir, "--out", outDir, "--gap", "0s"}, &log, a235InWindow(), srv.URL)
	if err == nil {
		t.Fatal("run succeeded with a failing token exchange")
	}
	assertNoSecrets(t, outDir, log.String()+"\n"+err.Error())
}

// 외부 리뷰 3 — /api/ 400 본문에 되울린 Authorization 값이 출력 · 반환 오류 · meta · 저장 본문으로 새지 않음. 4xx 본문은 저장 안 하고 sha256 · 바이트만.
func TestA235HarnessEchoed4xxBodyIsNotKept(t *testing.T) {
	f := &fakeBroker{apiStatus: func(int) int { return http.StatusBadRequest }, apiBody: `{"echo":"Authorization: Bearer ` + fakeEcho + `"}`}
	srv := startFake(t, f)
	configDir, outDir := setupDirs(t)
	var log bytes.Buffer
	err := realMain([]string{"--config-dir", configDir, "--out", outDir, "--gap", "0s"}, &log, a235InWindow(), srv.URL)
	if err == nil {
		t.Fatal("run succeeded on 400")
	}
	meta := readMeta(t, outDir)
	if len(meta) != 1 || meta[0].Status != 400 || meta[0].BodyFile != "" || meta[0].SHA256 == "" || meta[0].BodyBytes == 0 {
		t.Fatalf("meta = %+v, want one 400 entry with sha256 and bytes but no body file", meta)
	}
	assertNoSecrets(t, outDir, log.String()+"\n"+err.Error())
}

// 외부 리뷰 4 — 승인은 2026-12-07(KST) 하루뿐.
func TestA235HarnessApprovalEndsWithTheDay(t *testing.T) {
	for at, ok := range map[string]bool{"2026-12-07T23:59:59+09:00": true, "2026-12-08T00:00:00+09:00": false, "2026-12-08T10:00:00+09:00": false} {
		now, _ := time.Parse(time.RFC3339, at)
		if err := approvedWindow(now); (err == nil) != ok {
			t.Fatalf("%s: err = %v, want ok=%v", at, err, ok)
		}
	}
}

// 외부 리뷰 5 — env 자격이 있어도 --config-dir 의 파일 자격으로 토큰을 교환함.
func TestA235HarnessIgnoresEnvironmentCredentials(t *testing.T) {
	t.Setenv("TOSSCTL_OPENAPI_KEY", envAPIKey)
	t.Setenv("TOSSCTL_OPENAPI_SECRET", "ENVSECRET-a235-NOT-THE-FILE")
	f := &fakeBroker{}
	srv := startFake(t, f)
	configDir, outDir := setupDirs(t)
	var log bytes.Buffer
	if err := realMain([]string{"--config-dir", configDir, "--out", outDir, "--gap", "0s"}, &log, a235InWindow(), srv.URL); err != nil {
		t.Fatal(err)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.clientIDs) != 1 || f.clientIDs[0] != fakeAPIKey {
		t.Fatalf("token exchange client_id = %q, want the file's %q", f.clientIDs, fakeAPIKey)
	}
}

// a235InWindow 는 승인 창 안 시각(2026-12-07 10:00 KST)을 돌려주는 시계임.
func a235InWindow() func() time.Time {
	return func() time.Time { return time.Date(2026, 12, 7, 10, 0, 0, 0, kst) }
}

// 외부 리뷰 4 — 창 검사는 /api/ 요청마다 직전에: 09:29:59 시작이 통과해도 둘째 호출이 09:30:01 이면 둘째부터 전송 0.
func TestA235HarnessWindowIsCheckedBeforeEveryAPIRequest(t *testing.T) {
	f := &fakeBroker{}
	srv := startFake(t, f)
	configDir, outDir := setupDirs(t)
	clock := func() time.Time {
		if api, _, _ := f.counts(); api >= 1 {
			return time.Date(2026, 12, 7, 9, 30, 1, 0, kst)
		}
		return time.Date(2026, 12, 7, 9, 29, 59, 0, kst)
	}
	var log bytes.Buffer
	err := realMain([]string{"--config-dir", configDir, "--out", outDir, "--gap", "0s"}, &log, clock, srv.URL)
	if err == nil {
		t.Fatal("run crossed into the excluded window")
	}
	if api, _, _ := f.counts(); api != 1 {
		t.Fatalf("server saw %d /api/ requests, want 1 (second refused at 09:30:01)", api)
	}
	if meta := readMeta(t, outDir); len(meta) != 1 {
		t.Fatalf("meta = %+v, want only the first call", meta)
	}
}

// 외부 리뷰 2 — 하네스가 만드는 transport 는 keep-alive 를 끔(재사용 연결이 없으면 transport 안쪽 GET 재전송 경로가 없음).
func TestA235HarnessTransportDisablesKeepAlives(t *testing.T) {
	rec := newRecorder(a235InWindow())
	tr, ok := rec.base.(*http.Transport)
	if !ok || !tr.DisableKeepAlives {
		t.Fatalf("recorder transport %T keep-alives disabled = %v, want true", rec.base, ok && tr.DisableKeepAlives)
	}
}
