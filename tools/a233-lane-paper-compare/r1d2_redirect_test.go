package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/official"
)

// r1d2_redirect_test.go 는 외부 리뷰 5번(사람 회신 2026-12-15 — 조건 셋)을 고정함:
// 「리다이렉트는 따라가지 않고 거부한다. 허용 목록은 scheme·host·port·path를 전부 비교한다. 토큰 발급 요청에 리다이렉트가 오면 그 요청은 실패로 끝내고 키를 다시 보내지 않는다.」
// 가드가 둘(클라이언트의 CheckRedirect · 기록 전송의 주소 검사)이라 서로 덮지 않게 층마다 따로 잼:
// ①②③ 은 openRecordedOfficial 이 연 클라이언트 전체(따라가지 않음 — 결과가 기존 「2xx 아님」 오류 *official.APIError 이고 거절 오류가 아님),
// ④ 는 기록 전송 RoundTrip 단독(주소 검사 — base 전송은 한 번도 안 불림). 서버는 httptest 로컬만, 키 · 비밀키 · 토큰은 지어낸 글자.

const (
	r1d2Key    = "r1d2-made-up-app-key"
	r1d2Secret = "r1d2-made-up-secret-key"
	r1d2Token  = "r1d2-made-up-token"
)

// r1d2Srv 는 받은 요청(메서드 · 경로)과 본문을 전부 적는 로컬 서버임.
type r1d2Srv struct {
	srv    *httptest.Server
	mu     sync.Mutex
	reqs   []string
	bodies []string
	h      func(w http.ResponseWriter, r *http.Request)
}

func newR1d2Srv(t *testing.T) *r1d2Srv {
	t.Helper()
	s := &r1d2Srv{}
	s.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		s.mu.Lock()
		s.reqs = append(s.reqs, r.Method+" "+r.URL.Path)
		s.bodies = append(s.bodies, string(b))
		h := s.h
		s.mu.Unlock()
		if h != nil {
			h(w, r)
		}
	}))
	t.Cleanup(s.srv.Close)
	return s
}

func (s *r1d2Srv) seen() ([]string, []string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.reqs...), append([]string(nil), s.bodies...)
}

// r1d2Config 는 지어낸 자격 · 토큰 캐시를 담은 키 디렉터리임. 홈 · XDG 는 임시 디렉터리로 돌려 실제 설정을 읽지 않음.
// tokenValid 가 거짓이면 캐시 토큰이 만료라 첫 읽기가 토큰 발급 POST 부터 보냄.
func r1d2Config(t *testing.T, tokenValid bool) string {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	dir := t.TempDir()
	exp := time.Now().Add(24 * time.Hour)
	if !tokenValid {
		exp = time.Now().Add(-time.Hour)
	}
	cache, _ := json.Marshal(map[string]any{"access_token": r1d2Token, "expires_at": exp})
	creds, _ := json.Marshal(map[string]string{"apiKey": r1d2Key, "secretKey": r1d2Secret})
	for name, body := range map[string][]byte{"openapi-credentials.json": creds, "openapi-token.json": cache} {
		if err := os.WriteFile(filepath.Join(dir, name), body, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func redirectTo(code int, loc string) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", loc)
		w.WriteHeader(code)
	}
}

// r1d2Read 는 openRecordedOfficial 로 A 를 기준 주소로 연 클라이언트에서 달력 읽기(허용 경로 GET) 하나를 함.
func r1d2Read(t *testing.T, a *r1d2Srv, tokenValid bool) (error, *sourceRecorder) {
	t.Helper()
	rec := &sourceRecorder{now: func() time.Time { return time.Date(2027, 1, 4, 12, 0, 0, 0, time.UTC) }}
	c, err := openRecordedOfficial(r1d2Config(t, tokenValid), rec, a.srv.Client().Transport, official.WithBaseURL(a.srv.URL))
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.TypedMarketCalendar(t.Context(), "KR", "2027-01-04")
	return err, rec
}

// assertNotFollowed 는 결과가 3xx 를 그대로 받은 「2xx 아님」 오류(*official.APIError, 그 코드)이고 기록 전송의 거절 오류가 아님을 단언함 —
// 클라이언트가 리다이렉트를 따라갔다가 주소 검사에 걸리면 오류가 전송 오류(거절 문구)로 바뀌어 여기서 갈림.
func assertNotFollowed(t *testing.T, name string, err error, code int) {
	t.Helper()
	var apiErr *official.APIError
	if !errors.As(err, &apiErr) || apiErr.Code != code {
		t.Errorf("%s: err %v, want *official.APIError %d (the 3xx returned as is)", name, err, code)
	}
	if err != nil && strings.Contains(err.Error(), "refused") {
		t.Errorf("%s: err %v — the client followed the redirect into the recorder's refusal", name, err)
	}
	if _, reason := officialErrorOutcome(err); reason != "official_api_"+strconv.Itoa(code) {
		t.Errorf("%s: tool reason %q, want official_api_%d (existing non-2xx path)", name, reason, code)
	}
}

// TestR1d2RedirectSameHostNotFollowed 는 ① 허용 호스트 · 허용 경로로 가는 302 도 따라가지 않음을 고정함:
// A 가 받은 요청 1(따라갔으면 2), 결과는 기존 「2xx 아님」 오류, 기록된 응답 해시 0.
func TestR1d2RedirectSameHostNotFollowed(t *testing.T) {
	a := newR1d2Srv(t)
	a.h = redirectTo(http.StatusFound, "/api/v1/candles?symbol=X")
	err, rec := r1d2Read(t, a, true)
	assertNotFollowed(t, "same-host 302", err, http.StatusFound)
	if reqs, _ := a.seen(); len(reqs) != 1 || reqs[0] != "GET /api/v1/market-calendar/KR" {
		t.Errorf("A received %v, want exactly the one calendar GET", reqs)
	}
	if got := rec.take(); len(got) != 0 {
		t.Errorf("recorded %+v, want no hash for a 3xx", got)
	}
}

// TestR1d2RedirectOtherHostNotFollowed 는 ② 허용 목록 밖 호스트(B)로 가는 302(GET) · 307 · 308(토큰 POST)을 따라가지 않음을 고정함:
// B 가 받은 요청 0, A 가 받은 요청 1, 결과는 3xx 그대로의 「2xx 아님」 오류(따라가다 주소 검사에 걸린 거절이 아님).
func TestR1d2RedirectOtherHostNotFollowed(t *testing.T) {
	t.Run("GET 302", func(t *testing.T) {
		a, b := newR1d2Srv(t), newR1d2Srv(t)
		a.h = redirectTo(http.StatusFound, b.srv.URL+"/api/v1/market-calendar/KR?date=2027-01-04")
		err, _ := r1d2Read(t, a, true)
		assertNotFollowed(t, "GET 302 to B", err, http.StatusFound)
		ra, _ := a.seen()
		rb, _ := b.seen()
		if len(ra) != 1 || len(rb) != 0 {
			t.Errorf("A received %v · B received %v, want A 1 · B 0", ra, rb)
		}
	})
	for _, code := range []int{http.StatusTemporaryRedirect, http.StatusPermanentRedirect} {
		t.Run("token POST "+strconv.Itoa(code), func(t *testing.T) {
			a, b := newR1d2Srv(t), newR1d2Srv(t)
			a.h = redirectTo(code, b.srv.URL+officialTokenPath)
			err, _ := r1d2Read(t, a, false)
			assertNotFollowed(t, "token POST to B", err, code)
			ra, _ := a.seen()
			rb, _ := b.seen()
			if len(ra) != 1 || ra[0] != "POST "+officialTokenPath || len(rb) != 0 {
				t.Errorf("A received %v · B received %v, want A one token POST · B 0", ra, rb)
			}
		})
	}
}

// TestR1d2TokenRedirectSendsKeysOnce 는 ③ 토큰 POST 에 307 · 308 이 오면 그 요청은 실패로 끝나고 어느 서버도 키 · 비밀키가 든 둘째 요청을
// 받지 않음을 고정함 — A · B 가 받은 본문 전수에서 지어낸 키 · 비밀키 글자가 처음 한 번만 나옴. 401 재시도 고리(client.go send — 고치지 않음)를
// 지나는 꼴(유효 토큰 → GET 401 → 재발급 POST → 307/308)도 같이 셈: 3xx 뒤에 토큰 발급을 다시 보내지 않음.
func TestR1d2TokenRedirectSendsKeysOnce(t *testing.T) {
	for _, code := range []int{http.StatusTemporaryRedirect, http.StatusPermanentRedirect} {
		for _, via401 := range []bool{false, true} {
			name := "token " + strconv.Itoa(code)
			if via401 {
				name += " after 401"
			}
			t.Run(name, func(t *testing.T) {
				a, b := newR1d2Srv(t), newR1d2Srv(t)
				a.h = func(w http.ResponseWriter, r *http.Request) {
					if r.Method == http.MethodPost && r.URL.Path == officialTokenPath {
						redirectTo(code, b.srv.URL+officialTokenPath)(w, r)
						return
					}
					w.WriteHeader(http.StatusUnauthorized) // 401 → 재발급(토큰이 refuse 된 것과 같아 캐시 채택 없이 교환)
				}
				err, _ := r1d2Read(t, a, via401)
				assertNotFollowed(t, name, err, code)
				ra, ba := a.seen()
				rb, bb := b.seen()
				all := strings.Join(append(ba, bb...), "\n")
				if n, m := strings.Count(all, r1d2Key), strings.Count(all, r1d2Secret); n != 1 || m != 1 {
					t.Errorf("key appears %d · secret %d times across A %v · B %v bodies, want 1 · 1", n, m, ra, rb)
				}
				want := []string{"POST " + officialTokenPath}
				if via401 {
					want = append([]string{"GET /api/v1/market-calendar/KR"}, want...)
				}
				if strings.Join(ra, ",") != strings.Join(want, ",") || len(rb) != 0 {
					t.Errorf("A received %v · B received %v, want A %v · B 0", ra, rb, want)
				}
			})
		}
	}
}

// r1d2Body 는 닫혔는지 아는 요청 본문임(거절 때도 본문을 닫는지 — RoundTripper 계약).
type r1d2Body struct {
	io.Reader
	closed bool
}

func (b *r1d2Body) Close() error { b.closed = true; return nil }

// r1d2Count 는 부른 수를 세는 base 전송임(응답은 빈 200).
type r1d2Count struct{ n int }

func (c *r1d2Count) RoundTrip(r *http.Request) (*http.Response, error) {
	c.n++
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("")), Header: http.Header{}, Request: r}, nil
}

// r1d2Recorder 는 openRecordedOfficial 이 기준 주소 base 로 연 기록 전송과 그 아래 세는 base 전송임(허용 기준 주소는 생산과 같은 자리에서 정해짐).
func r1d2Recorder(t *testing.T, base string) (*sourceRecorder, *r1d2Count) {
	t.Helper()
	cnt := &r1d2Count{}
	rec := &sourceRecorder{now: time.Now}
	if _, err := openRecordedOfficial(r1d2Config(t, true), rec, cnt, official.WithBaseURL(base)); err != nil {
		t.Fatal(err)
	}
	return rec, cnt
}

// TestR1d2RecorderRefusesOtherOrigin 는 ④ 기록 전송 단독: scheme 만 · host 만 · port 만 다른 요청(허용 경로 GET · 토큰 POST)을 RoundTrip 에 바로 넘기면
// 거절하고, base 전송은 한 번도 안 불리며(셈), 요청 본문이 닫힘을 고정함. 호스트는 접두 · 접미가 같은 것까지(호스트 비교가 일치가 아닌 포함이면 걸림),
// 포트는 생략과 명시를 다르게 봄(기준 주소의 글자 그대로 — 느슨하게 같은 것으로 보지 않음). 거절 문구에는 주소를 싣지 않음.
func TestR1d2RecorderRefusesOtherOrigin(t *testing.T) {
	const base = "http://127.0.0.1:18080"
	rec, cnt := r1d2Recorder(t, base)
	for _, path := range []string{"/api/v1/candles?symbol=X", officialTokenPath} {
		method := http.MethodGet
		if path == officialTokenPath {
			method = http.MethodPost
		}
		for _, u := range []string{
			"https://127.0.0.1:18080",             // scheme 만
			"http://localhost:18080",              // host 만
			"http://127.0.0.1.evil.invalid:18080", // host — 기준 호스트로 시작함
			"http://evil127.0.0.1:18080",          // host — 기준 호스트로 끝남
			"http://127.0.0.1:18081",              // port 만
			"http://127.0.0.1",                    // port — 생략(기본 80)
		} {
			body := &r1d2Body{Reader: strings.NewReader("client_id=" + r1d2Key)}
			req, err := http.NewRequest(method, u+path, nil)
			if err != nil {
				t.Fatal(err)
			}
			req.Body = body
			resp, err := rec.RoundTrip(req)
			if err == nil {
				resp.Body.Close()
				t.Errorf("%s %s%s passed the recorder, want refused", method, u, path)
				continue
			}
			if !strings.Contains(err.Error(), "outside the allowed origin refused") {
				t.Errorf("%s %s%s: err %v, want the origin refusal", method, u, path, err)
			}
			if strings.Contains(err.Error(), "127.0.0.1") || strings.Contains(err.Error(), "localhost") || strings.Contains(err.Error(), "evil") || strings.Contains(err.Error(), "?") || strings.Contains(err.Error(), "/") {
				t.Errorf("%s %s%s: refusal %q carries the address", method, u, path, err)
			}
			if !body.closed {
				t.Errorf("%s %s%s: request body not closed on refusal", method, u, path)
			}
		}
	}
	if cnt.n != 0 {
		t.Errorf("base transport called %d times, want 0 — refusal must come before sending", cnt.n)
	}
	// 대조: 기준 주소 그대로면 보냄(세는 계측이 눈멀지 않았음).
	for _, method := range []string{http.MethodGet, http.MethodPost} {
		path := "/api/v1/candles?symbol=X"
		if method == http.MethodPost {
			path = officialTokenPath
		}
		req, _ := http.NewRequest(method, base+path, strings.NewReader(""))
		resp, err := rec.RoundTrip(req)
		if err != nil {
			t.Fatalf("%s same origin refused: %v", method, err)
		}
		resp.Body.Close()
	}
	if cnt.n != 2 {
		t.Errorf("base transport called %d times for two same-origin requests, want 2", cnt.n)
	}
	// 포트 생략 기준 주소에 명시 포트 요청도 다른 주소로 봄(같은 80 이어도).
	rec2, cnt2 := r1d2Recorder(t, "http://127.0.0.1")
	req, _ := http.NewRequest(http.MethodGet, "http://127.0.0.1:80/api/v1/candles", nil)
	if resp, err := rec2.RoundTrip(req); err == nil {
		resp.Body.Close()
		t.Errorf("explicit :80 passed a port-less origin, want refused")
	}
	if cnt2.n != 0 {
		t.Errorf("port-less origin: base called %d, want 0", cnt2.n)
	}
}

// TestR1d2RecorderWithoutOriginRefusesAll 는 기준 주소를 받지 않은 기록 전송(openRecordedOfficial 을 거치지 않음)이 모든 요청을 거절함을 고정함 —
// 시험만 검사를 끄는 길이 없음(빈 기준 주소 = 허용 0).
func TestR1d2RecorderWithoutOriginRefusesAll(t *testing.T) {
	cnt := &r1d2Count{}
	rec := &sourceRecorder{base: cnt, now: time.Now}
	for _, method := range []string{http.MethodGet, http.MethodPost} {
		path := "/api/v1/candles"
		if method == http.MethodPost {
			path = officialTokenPath
		}
		req, _ := http.NewRequest(method, "http://127.0.0.1:18080"+path, nil)
		if resp, err := rec.RoundTrip(req); err == nil {
			resp.Body.Close()
			t.Errorf("%s passed a recorder without an origin", method)
		}
	}
	if cnt.n != 0 {
		t.Errorf("base called %d, want 0", cnt.n)
	}
}
