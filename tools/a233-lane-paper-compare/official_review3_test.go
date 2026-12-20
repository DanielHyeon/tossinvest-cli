package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/official"
)

// 창의 시작은 요청 날짜인데 끝이 다음 날로 넘어가면 그 날의 정규장이 아님 — 끝 조건만 지워도 잡히게 시작은 맞춤.
func TestOfficialCalendarWindowEndingNextDayIsOffDate(t *testing.T) {
	f := newOfficialFixture(t)
	f.calendar["KR|2026-12-14"] = `{"today":{"date":"2026-12-14","integrated":{"regularMarket":{"startTime":"2026-12-14T09:00:00+09:00","endTime":"2026-12-15T15:30:00+09:00"}}}}`
	f.calendar["US|2026-12-14"] = `{"today":{"date":"2026-12-14","regularMarket":{"startTime":"2026-12-14T09:30:00-05:00","endTime":"2026-12-15T16:00:00-05:00"}}}`
	a, _ := officialTestAdapter(t, f, 10)
	for _, country := range []string{"KR", "US"} {
		got, err := a.Calendar(context.Background(), country, "2026-12-14")
		if err != nil {
			t.Fatal(err)
		}
		if got.Status != officialStatusUndecidable || got.Reason != officialReasonRegularOffDate || !got.Day.RegularStart.IsZero() {
			t.Errorf("%s 끝이 다음 날인 창 = %+v, want undecidable/%s", country, got, officialReasonRegularOffDate)
		}
	}
}

// AsOf 가 가장 새 봉보다 3 거래일 앞이어도 쪽은 늘 최대 크기라 1쪽에 끝남 — 쪽 크기가 남은 개수(1)면 버릴 봉이 쪽을 다 먹음.
func TestOfficialDailyFullPageReachesStaleAsOfInOnePage(t *testing.T) {
	first := time.Date(2025, 1, 1, 14, 0, 0, 0, officialTestKST)
	f := newOfficialFixture(t)
	s := officialDailySeries("USD", first, 300)
	f.series[officialStockKey("ONEQ", "1d")] = s
	asOf := s.bars[296].at.In(officialTestET).Format("2006-01-02")
	a, _ := officialTestAdapter(t, f, 10)
	got, err := a.Daily(context.Background(), officialDailyRequest{Market: "US", AsOf: asOf, Symbol: "ONEQ", Want: 1, MaxPages: 3})
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != officialStatusOK || got.Pages != 1 || f.hitCount() != 1 || len(got.Bars) != 1 ||
		got.Bars[0].Timestamp != s.bars[296].bar.Timestamp || got.LatestDate != asOf || got.HistoryEnd {
		t.Fatalf("결과 = %s/%s pages=%d 요청 %d bars=%d latest=%q end=%v, want ok 1쪽 1요청 그날 1봉(%s)",
			got.Status, got.Reason, got.Pages, f.hitCount(), len(got.Bars), got.LatestDate, got.HistoryEnd, asOf)
	}
	if c := f.hit(0).Query().Get("count"); c != "200" {
		t.Fatalf("쪽 크기 %s, want 200", c)
	}
}

// Want 를 넘겨 받은 봉은 가장 새 Want 개만 남김 — 가장 옛 쪽을 자름.
func TestOfficialDailyKeepsNewestWant(t *testing.T) {
	first := time.Date(2025, 1, 1, 14, 0, 0, 0, officialTestKST)
	f := newOfficialFixture(t)
	s := officialDailySeries("USD", first, 300)
	f.series[officialStockKey("ONEQ", "1d")] = s
	a, _ := officialTestAdapter(t, f, 10)
	got, err := a.Daily(context.Background(), officialDailyRequest{Market: "US", AsOf: officialTestAsOf, Symbol: "ONEQ", Want: 250, MaxPages: 3})
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != officialStatusOK || len(got.Bars) != 250 || got.HistoryEnd {
		t.Fatalf("결과 = %s/%s bars=%d end=%v, want ok 정확히 250봉 · 이력 끝 아님", got.Status, got.Reason, len(got.Bars), got.HistoryEnd)
	}
	if o, n := got.Bars[0].Timestamp, got.Bars[249].Timestamp; o != s.bars[50].bar.Timestamp || n != s.bars[299].bar.Timestamp {
		t.Fatalf("봉 범위 %s~%s, want %s~%s(가장 새 250)", o, n, s.bars[50].bar.Timestamp, s.bars[299].bar.Timestamp)
	}
}

// officialAuthServer 는 토큰 교환(POST)·읽기(GET) 응답 코드를 정해 둔 서버임. 받은 GET·POST 를 셈.
type officialAuthServer struct {
	mu          sync.Mutex
	gets, posts int
	getCode     int // 0 이면 정상 응답
	postCode    int // 0 이면 새 토큰 발급
}

func (s *officialAuthServer) counts() (int, int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.gets, s.posts
}

// officialAuthAdapter 는 officialAuthServer 에 붙은 실제 클라이언트로 어댑터를 만듦. cachedValid 가 거짓이면 캐시 토큰이 만료라
// 첫 읽기 전에 토큰 교환을 함.
func officialAuthAdapter(t *testing.T, s *officialAuthServer, cachedValid bool) *officialAdapter {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		if r.Method == http.MethodPost && r.URL.Path == "/oauth2/token" {
			s.posts++
			if s.postCode != 0 {
				http.Error(w, `{"error":"invalid_client"}`, s.postCode)
				return
			}
			_, _ = w.Write([]byte(`{"access_token":"` + officialTestToken + `-fresh","expires_in":3600,"token_type":"Bearer"}`))
			return
		}
		if r.Method != http.MethodGet {
			t.Errorf("GET·토큰 교환이 아닌 요청 %s %s", r.Method, r.URL.Path)
			return
		}
		s.gets++
		if s.getCode != 0 {
			http.Error(w, `{"error":"refused"}`, s.getCode)
			return
		}
		_, _ = w.Write([]byte(`{"result":` + officialCalendarKROpen + `}`))
	}))
	t.Cleanup(srv.Close)
	expires := time.Now().Add(24 * time.Hour)
	if !cachedValid {
		expires = time.Now().Add(-time.Hour)
	}
	tokenFile := filepath.Join(t.TempDir(), "openapi-token.json")
	cache, _ := json.Marshal(map[string]any{"access_token": officialTestToken, "expires_at": expires})
	if err := os.WriteFile(tokenFile, cache, 0o600); err != nil {
		t.Fatal(err)
	}
	client := official.New(official.Credentials{APIKey: officialTestKey, SecretKey: officialTestSecret}, tokenFile,
		official.WithBaseURL(srv.URL), official.WithHTTPClient(srv.Client()))
	trap := &officialTrapReader{c: client}
	t.Cleanup(func() {
		if got := trap.orderCalls(); len(got) != 0 {
			t.Errorf("주문 메서드가 불림: %v", got)
		}
	})
	return newOfficialAdapter(trap, 50)
}

// officialAuthLaterCalls 는 걸쇠가 걸린 뒤의 논리 호출 셋(일봉·분봉·달력)을 돌려 각 결과의 상태·사유를 돌려줌.
func officialAuthLaterCalls(t *testing.T, a *officialAdapter) [][2]string {
	t.Helper()
	ctx := context.Background()
	d, err := a.Daily(ctx, officialDailyRequest{Market: "US", AsOf: officialTestAsOf, Symbol: "ONEQ", Want: 5, MaxPages: 2})
	if err != nil {
		t.Fatal(err)
	}
	m, err := a.Minute(ctx, officialKRRequest("005930", 3))
	if err != nil {
		t.Fatal(err)
	}
	c, err := a.Calendar(ctx, "KR", "2026-12-04")
	if err != nil {
		t.Fatal(err)
	}
	return [][2]string{{d.Status, d.Reason}, {m.Status, m.Reason}, {c.Status, c.Reason}}
}

// 사람 지시 「401 즉시 멈춤. 토큰 재발급 반복 금지」: 인증 실패 뒤의 논리 호출은 서버 요청 0(GET·POST 모두)으로 auth_stopped.
func TestOfficialAuthFailureLatches(t *testing.T) {
	for _, tc := range []struct {
		name               string
		srv                *officialAuthServer
		cachedValid        bool
		firstGets, firstPo int
	}{
		// 캐시 토큰이 만료라 첫 읽기 전에 교환 → POST 401 → GET 없이 인증 실패.
		{"토큰 교환 실패", &officialAuthServer{postCode: http.StatusUnauthorized}, false, 0, 1},
		// GET 401 → 교환(성공) → GET 401 → 인증 실패.
		{"GET 401", &officialAuthServer{getCode: http.StatusUnauthorized}, true, 2, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := officialAuthAdapter(t, tc.srv, tc.cachedValid)
			got, err := a.Calendar(context.Background(), "KR", "2026-12-04")
			if err != nil {
				t.Fatal(err)
			}
			g, p := tc.srv.counts()
			if got.Status != officialStatusUnconfirmed || got.Reason != officialReasonAuth || g != tc.firstGets || p != tc.firstPo || !a.AuthStopped() {
				t.Fatalf("첫 호출 = %s/%s GET %d POST %d 걸쇠 %v, want unconfirmed/%s GET %d POST %d 걸쇠 참",
					got.Status, got.Reason, g, p, a.AuthStopped(), officialReasonAuth, tc.firstGets, tc.firstPo)
			}
			attempts := a.Attempts()
			for i, r := range officialAuthLaterCalls(t, a) {
				if r[0] != officialStatusUnconfirmed || r[1] != officialReasonAuthStopped {
					t.Errorf("걸쇠 뒤 호출 %d = %s/%s, want unconfirmed/%s", i, r[0], r[1], officialReasonAuthStopped)
				}
			}
			if g2, p2 := tc.srv.counts(); g2 != g || p2 != p || a.Attempts() != attempts {
				t.Fatalf("걸쇠 뒤 서버 요청 GET +%d POST +%d 시도 +%d, want 0·0·0", g2-g, p2-p, a.Attempts()-attempts)
			}
		})
	}
}

// 5xx 는 인증 실패가 아님 — 걸쇠 없이 다음 호출이 다시 서버에 감.
// 429 행은 여기서 뺌(design D10 153 — 429 뒤에는 더 보내지 않음, official_ratelimit_stop_test.go 가 고정). 429 도 인증 걸쇠는 걸지 않음(거기서 봄).
func TestOfficialServerErrorDoesNotLatch(t *testing.T) {
	for _, tc := range []struct {
		code   int
		reason string
	}{{http.StatusInternalServerError, "official_server"}, {http.StatusBadGateway, "official_server"}} {
		t.Run(http.StatusText(tc.code), func(t *testing.T) {
			srv := &officialAuthServer{getCode: tc.code}
			a := officialAuthAdapter(t, srv, true)
			for i := 0; i < 2; i++ {
				got, err := a.Calendar(context.Background(), "KR", "2026-12-04")
				if err != nil {
					t.Fatal(err)
				}
				if got.Status != officialStatusUnconfirmed || got.Reason != tc.reason || a.AuthStopped() {
					t.Fatalf("호출 %d = %s/%s 걸쇠 %v, want unconfirmed/%s 걸쇠 거짓", i, got.Status, got.Reason, a.AuthStopped(), tc.reason)
				}
				if g, _ := srv.counts(); g != i+1 {
					t.Fatalf("호출 %d 뒤 GET %d, want %d(걸쇠 없이 다시 서버에 감)", i, g, i+1)
				}
			}
		})
	}
}

// APIError 401 도 인증 실패로 분류함 — 걸쇠는 이 분류의 사유 코드만 봄.
func TestOfficialErrorOutcomeAPIError401IsAuth(t *testing.T) {
	if st, reason := officialErrorOutcome(&official.APIError{Code: 401, Body: "x"}); st != officialStatusUnconfirmed || reason != officialReasonAuth {
		t.Fatalf("APIError 401 = %s/%s, want unconfirmed/%s", st, reason, officialReasonAuth)
	}
	if _, reason := officialErrorOutcome(&official.APIError{Code: 404, Body: "x"}); reason != "official_api_404" {
		t.Fatalf("APIError 404 = %s, want official_api_404", reason)
	}
}

// 상한에 닿았고 걸쇠도 걸렸으면 사유는 auth_stopped — 실행을 멈추는 사유가 일시적 사유(call_cap)에 가려지면 안 됨.
func TestOfficialAuthStopOutranksCallCap(t *testing.T) {
	a := newOfficialAdapter(&officialTrapReader{}, 0) // 상한 0 = 이미 닿음, 서버 없음(호출되면 nil 클라이언트로 죽음)
	a.authStopped = true
	ctx := context.Background()
	d, err := a.Daily(ctx, officialDailyRequest{Market: "US", AsOf: officialTestAsOf, Symbol: "ONEQ", Want: 5, MaxPages: 2})
	if err != nil {
		t.Fatal(err)
	}
	m, err := a.Minute(ctx, officialKRRequest("005930", 3))
	if err != nil {
		t.Fatal(err)
	}
	c, err := a.Calendar(ctx, "KR", "2026-12-04")
	if err != nil {
		t.Fatal(err)
	}
	for name, r := range map[string][2]string{"daily": {d.Status, d.Reason}, "minute": {m.Status, m.Reason}, "calendar": {c.Status, c.Reason}} {
		if r[0] != officialStatusUnconfirmed || r[1] != officialReasonAuthStopped {
			t.Errorf("%s = %s/%s, want unconfirmed/%s(상한보다 걸쇠가 먼저)", name, r[0], r[1], officialReasonAuthStopped)
		}
	}
}
