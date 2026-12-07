package main

// disclosure_http_test.go 는 공시 전송 계층(design D2 · D3)을 고정함 — 호스트 고정 · GET 만 · 리다이렉트 안 따라감 · 타임아웃 ·
// 그룹별 호출 상한(정확히) · 그룹별 걸쇠(OpenDART 인증 · 한도 오류가 EDGAR 를 막지 않음) · EDGAR 간격 · 본문 상한.
// 실호출 0: 요청은 discFake(RoundTripper)가 받아 httptest 서버로 돌림. 원래 URL(호스트 · 질의)은 discFake 가 기록함.

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"testing"
	"time"
)

const discOrigHostHeader = "X-A233-Orig-Host"

type discFakeRoute struct {
	status int
	body   []byte
	header map[string]string
	delay  time.Duration
}

type discSeen struct {
	Method, Host, Path, UA string
	Query                  url.Values
}

// discFake 는 고정된 호스트 URL 을 그대로 받아 기록하고 httptest 서버로 넘기는 가짜 전송임.
type discFake struct {
	srv    *httptest.Server
	mu     sync.Mutex
	routes map[string]discFakeRoute // "host/path"
	seen   []discSeen
	pages  [][]byte // 비어 있지 않으면 OpenDART list.json 을 질의 page_no 쪽 본문으로 답함(쪽 넘김 시험용)
}

func newDiscFake(t *testing.T) *discFake {
	t.Helper()
	f := &discFake{routes: map[string]discFakeRoute{}}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		rt, ok := f.routes[r.Header.Get(discOrigHostHeader)+r.URL.Path]
		if n, err := strconv.Atoi(r.URL.Query().Get("page_no")); err == nil && n >= 1 && n <= len(f.pages) && r.URL.Path == "/api/list.json" {
			rt, ok = discFakeRoute{body: f.pages[n-1]}, true
		}
		f.mu.Unlock()
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if rt.delay > 0 {
			select {
			case <-time.After(rt.delay):
			case <-r.Context().Done():
				return
			}
		}
		for k, v := range rt.header {
			w.Header().Set(k, v)
		}
		if rt.status == 0 {
			rt.status = http.StatusOK
		}
		w.WriteHeader(rt.status)
		w.Write(rt.body)
	}))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *discFake) route(hostPath string, r discFakeRoute) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.routes[hostPath] = r
}

func (f *discFake) requests() []discSeen {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]discSeen(nil), f.seen...)
}

func (f *discFake) RoundTrip(req *http.Request) (*http.Response, error) {
	f.mu.Lock()
	f.seen = append(f.seen, discSeen{Method: req.Method, Host: req.URL.Host, Path: req.URL.Path, UA: req.Header.Get("User-Agent"), Query: req.URL.Query()})
	f.mu.Unlock()
	out := req.Clone(req.Context())
	out.URL.Scheme, out.URL.Host, out.Host = "http", f.srv.Listener.Addr().String(), ""
	out.Header.Set(discOrigHostHeader, req.URL.Host)
	return http.DefaultTransport.RoundTrip(out)
}

// newTestDiscClient 는 가짜 키 · 연락처와 넉넉한 상한의 클라이언트임. EDGAR 간격 대기는 시험에서 건너뜀(간격 시험은 따로).
func newTestDiscClient(t *testing.T, f *discFake, dartCap, edgarCap int) *discClient {
	t.Helper()
	c, err := newDiscClient(fakeDartKey, fakeEdgarContact, dartCap, edgarCap, f)
	if err != nil {
		t.Fatal(err)
	}
	c.sleep = func(time.Duration) {}
	return c
}

func discFixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "disclosure", name))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// discReason 은 err 가 *discError 면 그 사유, 아니면 시험 실패.
func discReason(t *testing.T, err error) string {
	t.Helper()
	var de *discError
	if !errors.As(err, &de) {
		t.Fatalf("want *discError, got %T %v", err, err)
	}
	return de.Reason
}

const (
	pathDartCompany = dartHost + "/api/company.json"
	pathEdgarTicker = edgarWWWHost + "/files/company_tickers.json"
)

// 고정 호스트 · GET 만 · 키는 OpenDART 질의에만 · 연락처는 EDGAR User-Agent 에만(양성 대조 — 실제로 실어 보냈음을 봄).
func TestDiscRequestsArePinnedGETWithCredentialsWhereDue(t *testing.T) {
	f := newDiscFake(t)
	f.route(pathDartCompany, discFakeRoute{body: discFixture(t, "dart-02-company-kb.json")})
	f.route(pathEdgarTicker, discFakeRoute{body: discFixture(t, "edgar-01-tickers-excerpt.json")})
	c := newTestDiscClient(t, f, 5, 5)
	if _, err := c.dartCompany(context.Background(), "00688996"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.edgarTickers(context.Background()); err != nil {
		t.Fatal(err)
	}
	seen := f.requests()
	if len(seen) != 2 {
		t.Fatalf("requests = %d, want 2", len(seen))
	}
	d, e := seen[0], seen[1]
	if d.Method != http.MethodGet || d.Host != dartHost || d.Query.Get("crtfc_key") != fakeDartKey || d.Query.Get("corp_code") != "00688996" || d.UA == fakeEdgarContact {
		t.Errorf("opendart request = %+v", d)
	}
	if e.Method != http.MethodGet || e.Host != edgarWWWHost || e.UA != fakeEdgarContact || e.Query.Has("crtfc_key") {
		t.Errorf("edgar request = %+v", e)
	}
}

// 그룹 밖 호스트는 요청 없이 거절함(호스트 고정).
func TestDiscRejectsHostOutsideGroup(t *testing.T) {
	f := newDiscFake(t)
	c := newTestDiscClient(t, f, 5, 5)
	if _, err := c.get(context.Background(), &c.dart, edgarWWWHost, "/files/company_tickers.json", nil); err == nil {
		t.Fatal("opendart group accepted an EDGAR host")
	}
	if _, err := c.get(context.Background(), &c.edgar, "example.com", "/", nil); err == nil {
		t.Fatal("edgar group accepted a foreign host")
	}
	if n := len(f.requests()); n != 0 {
		t.Fatalf("requests = %d, want 0", n)
	}
}

// 3xx 는 따라가지 않고 그 요청만 확인 불가(리다이렉트 대상에 요청 0).
func TestDiscDoesNotFollowRedirects(t *testing.T) {
	f := newDiscFake(t)
	f.route(pathDartCompany, discFakeRoute{status: http.StatusFound, header: map[string]string{"Location": "/api/elsewhere.json"}})
	c := newTestDiscClient(t, f, 5, 5)
	_, err := c.dartCompany(context.Background(), "00688996")
	if r := discReason(t, err); r != discReasonRedirect {
		t.Fatalf("reason = %s, want %s", r, discReasonRedirect)
	}
	if n := len(f.requests()); n != 1 {
		t.Fatalf("requests = %d, want 1 (redirect not followed)", n)
	}
}

// 타임아웃은 확인 불가(timeout). 취소된 ctx 는 결과가 아니라 ctx 오류(호출자가 실행을 멈춤).
func TestDiscTimeoutAndCancel(t *testing.T) {
	f := newDiscFake(t)
	f.route(pathDartCompany, discFakeRoute{body: discFixture(t, "dart-02-company-kb.json"), delay: time.Second})
	c := newTestDiscClient(t, f, 5, 5)
	c.hc.Timeout = 50 * time.Millisecond
	_, err := c.dartCompany(context.Background(), "00688996")
	if r := discReason(t, err); r != discReasonTimeout {
		t.Fatalf("reason = %s, want %s", r, discReasonTimeout)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = c.dartCompany(ctx, "00688996")
	var de *discError
	if !errors.Is(err, context.Canceled) || errors.As(err, &de) {
		t.Fatalf("cancelled ctx err = %v, want context.Canceled (not a result)", err)
	}
}

// 상한은 그룹별로 정확함: 상한만큼 나가고 그다음은 요청 없이 call_cap. 다른 그룹은 영향 없음.
func TestDiscCallCapIsExactPerGroup(t *testing.T) {
	f := newDiscFake(t)
	f.route(pathDartCompany, discFakeRoute{body: discFixture(t, "dart-02-company-kb.json")})
	f.route(pathEdgarTicker, discFakeRoute{body: discFixture(t, "edgar-01-tickers-excerpt.json")})
	c := newTestDiscClient(t, f, 2, 1)
	for i := 0; i < 2; i++ {
		if _, err := c.dartCompany(context.Background(), "00688996"); err != nil {
			t.Fatalf("call %d: %v", i+1, err)
		}
	}
	_, err := c.dartCompany(context.Background(), "00688996")
	if r := discReason(t, err); r != discReasonCallCap {
		t.Fatalf("third call reason = %s, want %s", r, discReasonCallCap)
	}
	if _, err := c.edgarTickers(context.Background()); err != nil {
		t.Fatalf("edgar blocked by opendart cap: %v", err)
	}
	if n := len(f.requests()); n != 3 {
		t.Fatalf("requests = %d, want 3", n)
	}
	if c.dart.calls != 2 || c.edgar.calls != 1 {
		t.Fatalf("calls dart %d edgar %d", c.dart.calls, c.edgar.calls)
	}
}

// 401 · 403 · 429 는 그 그룹만 멈춤(다음 호출은 요청 없이 group_stopped). 500 은 그 요청만 실패하고 멈추지 않음.
func TestDiscHTTPAuthAndLimitLatchOnlyTheirGroup(t *testing.T) {
	for _, code := range []int{401, 403, 429} {
		f := newDiscFake(t)
		f.route(pathDartCompany, discFakeRoute{status: code})
		f.route(pathEdgarTicker, discFakeRoute{body: discFixture(t, "edgar-01-tickers-excerpt.json")})
		c := newTestDiscClient(t, f, 5, 5)
		_, err := c.dartCompany(context.Background(), "00688996")
		if r := discReason(t, err); r != discReasonHTTP {
			t.Fatalf("%d: reason = %s", code, r)
		}
		_, err = c.dartCompany(context.Background(), "00688996")
		if r := discReason(t, err); r != discReasonStopped {
			t.Fatalf("%d: second reason = %s, want %s", code, r, discReasonStopped)
		}
		if _, err := c.edgarTickers(context.Background()); err != nil {
			t.Fatalf("%d: edgar blocked by opendart latch: %v", code, err)
		}
		if n := len(f.requests()); n != 2 {
			t.Fatalf("%d: requests = %d, want 2", code, n)
		}
	}
	// EDGAR 걸쇠도 OpenDART 를 막지 않음.
	f := newDiscFake(t)
	f.route(pathDartCompany, discFakeRoute{body: discFixture(t, "dart-02-company-kb.json")})
	f.route(pathEdgarTicker, discFakeRoute{status: 429})
	c := newTestDiscClient(t, f, 5, 5)
	c.edgarTickers(context.Background())
	if _, err := c.edgarTickers(context.Background()); discReason(t, err) != discReasonStopped {
		t.Fatal("edgar 429 did not latch edgar")
	}
	if _, err := c.dartCompany(context.Background(), "00688996"); err != nil {
		t.Fatalf("opendart blocked by edgar latch: %v", err)
	}
	// 500 은 걸쇠 아님.
	f.route(pathDartCompany, discFakeRoute{status: 500})
	c.dartCompany(context.Background(), "00688996")
	f.route(pathDartCompany, discFakeRoute{body: discFixture(t, "dart-02-company-kb.json")})
	if _, err := c.dartCompany(context.Background(), "00688996"); err != nil {
		t.Fatalf("500 latched opendart: %v", err)
	}
}

// OpenDART 는 오류도 HTTP 200 — 본문 status 로 판정. 표본의 인증 오류(XML, status 100)는 그룹을 멈춤,
// 013(조회 없음 — 표본에 없음, 합성)은 그 요청만 확인 불가, 020(한도 — 표본에 없음, 합성)은 멈춤.
func TestDiscDartBodyStatusLatch(t *testing.T) {
	f := newDiscFake(t)
	f.route(dartHost+"/api/corpCode.xml", discFakeRoute{body: discFixture(t, "dart-00-invalid-key.xml")})
	f.route(pathDartCompany, discFakeRoute{body: discFixture(t, "dart-02-company-kb.json")})
	c := newTestDiscClient(t, f, 5, 5)
	_, err := c.dartCorpCodes(context.Background())
	var de *discError
	if !errors.As(err, &de) || de.Reason != discReasonDartStatus || de.Detail != "100" {
		t.Fatalf("corpCode error = %v, want dart_status 100", err)
	}
	if _, err := c.dartCompany(context.Background(), "00688996"); discReason(t, err) != discReasonStopped {
		t.Fatal("status 100 did not latch opendart")
	}
	f.route(pathEdgarTicker, discFakeRoute{body: discFixture(t, "edgar-01-tickers-excerpt.json")})
	if _, err := c.edgarTickers(context.Background()); err != nil { // 본문 status 걸쇠도 OpenDART 만 멈춤
		t.Fatalf("edgar blocked by opendart body-status latch: %v", err)
	}

	for _, tc := range []struct {
		status  string
		latched bool
	}{{"013", false}, {"020", true}, {"901", true}} {
		f := newDiscFake(t)
		f.route(pathDartCompany, discFakeRoute{body: []byte(`{"status":"` + tc.status + `","message":"합성"}`)})
		c := newTestDiscClient(t, f, 5, 5)
		_, err := c.dartCompany(context.Background(), "00688996")
		if !errors.As(err, &de) || de.Reason != discReasonDartStatus || de.Detail != tc.status {
			t.Fatalf("status %s: err = %v", tc.status, err)
		}
		if (c.dart.stopped != "") != tc.latched {
			t.Errorf("status %s: latched = %q, want %v", tc.status, c.dart.stopped, tc.latched)
		}
	}
}

// EDGAR 는 같은 그룹(두 호스트 합쳐) 요청 사이 최소 간격(D3 보수적 하한 초당 5회 = 200ms)을 지킴. OpenDART 는 간격 없음.
func TestDiscEdgarPacing(t *testing.T) {
	f := newDiscFake(t)
	f.route(pathEdgarTicker, discFakeRoute{body: discFixture(t, "edgar-01-tickers-excerpt.json")})
	f.route(pathDartCompany, discFakeRoute{body: discFixture(t, "dart-02-company-kb.json")})
	c := newTestDiscClient(t, f, 5, 5)
	clock := time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)
	var slept []time.Duration
	c.now = func() time.Time { return clock }
	c.sleep = func(d time.Duration) { slept = append(slept, d); clock = clock.Add(d) }
	for i := 0; i < 3; i++ {
		if _, err := c.edgarTickers(context.Background()); err != nil {
			t.Fatal(err)
		}
		clock = clock.Add(50 * time.Millisecond)
	}
	c.dartCompany(context.Background(), "00688996")
	c.dartCompany(context.Background(), "00688996")
	if len(slept) != 2 || slept[0] != 150*time.Millisecond || slept[1] != 150*time.Millisecond {
		t.Fatalf("slept = %v, want [150ms 150ms] (edgar only)", slept)
	}
}

// 상한 인자: OpenDART 는 1..2000(D3 보수적 하한 하루 2,000), EDGAR 는 1 이상.
func TestDiscClientCapBounds(t *testing.T) {
	for _, tc := range []struct{ dart, edgar int }{{0, 5}, {dartDailyLimit + 1, 5}, {5, 0}, {-1, 5}} {
		if _, err := newDiscClient(fakeDartKey, fakeEdgarContact, tc.dart, tc.edgar, nil); err == nil {
			t.Errorf("caps %d/%d accepted", tc.dart, tc.edgar)
		}
	}
	if _, err := newDiscClient(fakeDartKey, fakeEdgarContact, dartDailyLimit, 1, nil); err != nil {
		t.Errorf("cap %d rejected: %v", dartDailyLimit, err)
	}
}

// 본문 상한을 넘으면 확인 불가(body_too_large) — 상한은 시험에서 줄여 잼.
func TestDiscBodyLimit(t *testing.T) {
	f := newDiscFake(t)
	f.route(pathEdgarTicker, discFakeRoute{body: discFixture(t, "edgar-01-tickers-excerpt.json")})
	c := newTestDiscClient(t, f, 5, 5)
	c.maxBody = 100
	_, err := c.edgarTickers(context.Background())
	if r := discReason(t, err); r != discReasonTooLarge {
		t.Fatalf("reason = %s, want %s", r, discReasonTooLarge)
	}
	c.maxBody = 256 // fixture 가 정확히 256 B — 상한과 같으면 통과
	if _, err := c.edgarTickers(context.Background()); err != nil {
		t.Fatalf("body at limit rejected: %v", err)
	}
}
