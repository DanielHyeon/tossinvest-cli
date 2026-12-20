package main

// 리뷰 넷의 공식 API 쪽 수리 넷(사람 결정 2026-12-21 「모르면 멈춘다」, design D10 144 (다)(라)(마)(바)):
// A① 토큰 발급 실패도 시도 수에 넣고 실행 걸쇠 · A③ 3xx 는 일시 실패 · A④ 빈 종목 목록은 후보군 확인 불가 · A⑧ 빈 달력은 판정 불가.
// 서버는 로컬 httptest 만, 키 · 토큰은 지어낸 글자.

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/JungHoonGhae/tossinvest-cli/internal/official"
)

// TestReview4EmptyListingIsUnconfirmed 는 A④ 를 고정함: 종목 목록 하나가 빈 배열([] — 0행)이면 후보군 전체가 확인 불가(<목록>:empty_listing) —
// 남은 목록만으로 순위를 매기지 않음. 목록마다(첫 목록 · 둘째 목록) 따로 잼. 대조: 두 목록이 다 차면 OK.
// null 응답은 공식 클라이언트가 이미 거절함(listed_stocks_reads.go nullResultError → official_server, 일시 실패) — 여기는 그 뒤의 빈 배열 자리.
func TestReview4EmptyListingIsUnconfirmed(t *testing.T) {
	ctx := context.Background()
	w := newRunWorld(t, nil)
	a, _ := officialTestAdapter(t, w.f, 100)
	if u, _, err := a.buildUniverse(ctx, MarketUS, "2025-10-27"); err != nil || u.Status != universeStatusOK || u.Listed != 3 {
		t.Fatalf("control universe %+v %v, want ok with 3 listed — fixture changed", u, err)
	}
	full := w.f.routes["/api/v1/stocks/all"]
	for _, listing := range []string{"NYSE", "NASDAQ"} {
		for body, reason := range map[string]string{"[]": listing + ":empty_listing", "null": listing + ":official_server"} {
			w.f.routes["/api/v1/stocks/all"] = func(q url.Values) string {
				if q.Get("market") == listing {
					return body
				}
				return full(q)
			}
			u, missing, err := a.buildUniverse(ctx, MarketUS, "2025-10-27")
			if err != nil || u.Status != universeStatusUnconfirmed || u.Reason != reason || len(u.Members) != 0 || missing != nil {
				t.Errorf("%s %s: universe %+v missing %v err %v, want unconfirmed %s with no members", listing, body, u, missing, err, reason)
			}
		}
	}
}

// TestReview4CalendarEmptyTodayIsUndecidable 는 A⑧ 을 고정함: 달력 응답의 today.date 가 비면 「휴장」(today_date_mismatch)이 아니라
// 판정 불가(today_date_missing) — 빈 응답을 휴장으로 읽으면 지난 거래일을 휴장으로 건너뜀. 대조: 다른 날짜를 답하면 그대로 휴장.
func TestReview4CalendarEmptyTodayIsUndecidable(t *testing.T) {
	f := newOfficialFixture(t)
	f.calendar["KR|2026-12-04"] = `{}`
	f.calendar["KR|2026-12-07"] = `{"previousBusinessDay":{"date":"2026-12-03"},"today":{"date":"","integrated":{"regularMarket":{"startTime":"2026-12-07T09:00:00+09:00","endTime":"2026-12-07T15:30:00+09:00"}}},"nextBusinessDay":{"date":"2026-12-08"}}`
	f.calendar["US|2026-12-08"] = `{"today":{"regularMarket":{"startTime":"2026-12-08T09:30:00-05:00","endTime":"2026-12-08T16:00:00-05:00"}}}`
	f.calendar["KR|2026-12-05"] = officialCalendarKRShifted
	a, _ := officialTestAdapter(t, f, 20)
	for _, tc := range []struct{ country, date, status, reason string }{
		{"KR", "2026-12-04", officialStatusUndecidable, "today_date_missing"},
		{"KR", "2026-12-07", officialStatusUndecidable, "today_date_missing"},
		{"US", "2026-12-08", officialStatusUndecidable, "today_date_missing"},
		{"KR", "2026-12-05", officialStatusClosed, officialReasonDateMismatch},
	} {
		got, err := a.Calendar(context.Background(), tc.country, tc.date)
		if err != nil {
			t.Fatal(err)
		}
		if got.Status != tc.status || got.Reason != tc.reason || !got.Day.RegularStart.IsZero() {
			t.Errorf("%s %s = %+v, want %s/%s", tc.country, tc.date, got, tc.status, tc.reason)
		}
	}
	// run: 그날 달력이 비면 「거래일 아님」 이 아니라 판정 불가로 멈춤(아무것도 안 씀).
	day := "2025-10-27"
	w := newRunWorld(t, []string{day})
	w.f.calendar["KR|"+day] = `{}`
	rc, _, errOut := w.run(t, atKST(day, 15, 45), "--market", "KR", "--date", day, "--stage", StageFills)
	if rc != 1 || !strings.Contains(errOut, "calendar undecidable (today_date_missing)") || strings.Contains(errOut, "is not a trading day") {
		t.Errorf("run rc %d err %q, want the day undecidable (today_date_missing), not a holiday", rc, errOut)
	}
	if _, err := os.Stat(stagePath(w.state, MarketKR, day, StageFills, "inputs.json")); err == nil {
		t.Error("stage written on an empty calendar")
	}
}

// TestReview4RedirectIsTransient 는 A③ 을 고정함: 공식 API 의 3xx(따라가지 않음 — r1d2)는 다시 돌리면 받을 수 있는 실패라 일시 실패 걸쇠를 걺 —
// 그 단계를 쓰지 않음(「확인 불가」 로 굳히지 않음). 사유 글자는 official_api_<code> 그대로. 경계 300 · 399 는 일시, 400 은 지금처럼 확정(단계를 씀).
func TestReview4RedirectIsTransient(t *testing.T) {
	day := "2025-10-27"
	for _, c := range []struct {
		code      int
		transient bool
	}{{300, true}, {302, true}, {399, true}, {400, false}} {
		w := newRunWorld(t, []string{day})
		if rc, _, errOut := w.run(t, atKST(day, 15, 45), "--market", "KR", "--date", day, "--stage", StageFills); rc != 0 {
			t.Fatalf("fills rc %d %s", rc, errOut)
		}
		w.f.fail = func(rw http.ResponseWriter, r *http.Request) bool {
			if r.URL.Path == "/api/v1/prices" {
				rw.Header().Set("Location", "/api/v1/prices")
				rw.WriteHeader(c.code)
				return true
			}
			return false
		}
		rc, _, errOut := w.run(t, atKST(day, 20, 30), "--market", "KR", "--date", day, "--stage", stageSignals)
		_, statErr := os.Stat(stagePath(w.state, MarketKR, day, stageSignals, "inputs.json"))
		if c.transient {
			if want := fmt.Sprintf("transient failure (official_api_%d)", c.code); rc != 1 || !strings.Contains(errOut, want) || statErr == nil {
				t.Errorf("%d: rc %d err %q stage written %t, want rc 1 with %q and no stage", c.code, rc, errOut, statErr == nil, want)
			}
		} else if rc != 0 || statErr != nil {
			t.Errorf("%d: rc %d err %q stat %v, want the stage written (a 4xx is a settled answer)", c.code, rc, errOut, statErr)
		}
	}
}

// TestReview4RedirectStopsTheWindowAsTransient 는 A③ 의 창 확인 쪽을 고정함: 창 걷기 달력 호출의 3xx 는 「달력 비정상」 이 아니라 「일시 실패」 로 멈춤
// (errorOutcome 과 같은 판정 도우미 — 두 자리가 갈리지 않게).
func TestReview4RedirectStopsTheWindowAsTransient(t *testing.T) {
	stopAt := "2025-09-01"
	w := r1jWorld(t)
	w.f.fail = func(rw http.ResponseWriter, r *http.Request) bool {
		if calendarAt(r, stopAt) {
			rw.Header().Set("Location", "/api/v1/market-calendar/KR")
			rw.WriteHeader(http.StatusFound)
			return true
		}
		return false
	}
	if out := r1jRun(t, w, r1jD, StageFills); !strings.Contains(out, "· 멈춘 이유 일시 실패\n") {
		t.Errorf("stdout %q, want the window stopped with 일시 실패", out)
	}
}

// TestReview4TokenExchangeFailureStopsRun 은 A① 을 고정함: 실행 도중 토큰이 거절되고(GET 401) 토큰 재발급 POST 가 실패하면 —
// 어떤 실패든(5xx · 4xx · 3xx · 200 인데 토큰 없음 · 전송 오류 · 401) — 그 실패를 시도 1로 세고 실행을 멈춤: 토큰 POST 는 정확히 1번(키를 다시 보내지 않음),
// 오류는 인증 실패 문구, 시도 수 = GET 4(성공 3 + 401 하나) + 토큰 실패 1 = 5, 단계 미기록.
// 수리 전에는 5xx · 4xx 등이 인증 걸쇠를 안 걸어 남은 논리 호출마다 GET 401 → 토큰 POST 를 되풀이했고(토큰 POST 는 시도 수에 없음) 호출 상한도 그것을 못 막았음.
func TestReview4TokenExchangeFailureStopsRun(t *testing.T) {
	day := "2025-10-27"
	const okGets = 3
	reply := func(code int, body string) func(*http.Request) (*http.Response, error) {
		return func(r *http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: code, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}, Request: r}, nil
		}
	}
	for _, c := range []struct {
		name  string
		token func(*http.Request) (*http.Response, error)
	}{
		{"token 500", reply(http.StatusInternalServerError, `{}`)},
		{"token 400", reply(http.StatusBadRequest, `{}`)},
		{"token 302", reply(http.StatusFound, `{}`)},
		{"token 429", reply(http.StatusTooManyRequests, `{}`)},
		{"token 200 without a token", reply(http.StatusOK, `{}`)},
		{"token transport error", func(*http.Request) (*http.Response, error) { return nil, errors.New("made-up dial failure") }},
		{"token 401", reply(http.StatusUnauthorized, `{}`)},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := newRunWorld(t, []string{day})
			gets, posts := 0, 0
			runDeps.open = func(configDir string, rec *sourceRecorder) (officialReader, error) {
				base := w.f.srv.Client().Transport
				tr := runRoundTrip(func(r *http.Request) (*http.Response, error) {
					if r.Method == http.MethodPost && r.URL.Path == officialTokenPath {
						posts++
						return c.token(r)
					}
					if gets++; gets > okGets {
						return reply(http.StatusUnauthorized, `{}`)(r)
					}
					return base.RoundTrip(r)
				})
				cl, err := openRecordedOfficial(configDir, rec, tr, official.WithBaseURL(w.f.srv.URL))
				if err != nil {
					return nil, err
				}
				w.trap = &officialTrapReader{c: cl}
				return w.trap, nil
			}
			rc, _, errOut := w.run(t, atKST(day, 15, 45), "--market", "KR", "--date", day, "--stage", StageFills)
			if rc != 1 || !strings.Contains(errOut, "official API auth failed") {
				t.Errorf("rc %d err %q, want the run stopped on the auth latch", rc, errOut)
			}
			if posts != 1 || gets != okGets+1 {
				t.Errorf("token POSTs %d GETs %d, want exactly 1 POST and %d GETs (no call after the failed exchange)", posts, gets, okGets+1)
			}
			if want := fmt.Sprintf("(HTTP attempts %d)", okGets+2); !strings.Contains(errOut, want) {
				t.Errorf("err %q, want %s — the failed exchange counts as one attempt", errOut, want)
			}
			if _, err := os.Stat(stagePath(w.state, MarketKR, day, StageFills, "inputs.json")); err == nil {
				t.Error("stage written after a failed token exchange")
			}
		})
	}
}

// TestReview4TokenExchangeFailureReason 은 토큰 발급에서 끝난 실패의 사유 글자를 고정함(변이 판의 생존 K06 — 사유를 안 바꿔도 실행 시험이 통과했음):
// 401 · 403 이면 official_auth 그대로, 그 밖은 official_token_failed 이고 일시 실패 걸쇠를 걸지 않음 — 원래 사유(official_server 등)로 남으면
// 「다시 돌리면 받을 수 있는 실패」 걸쇠가 같이 걸림. 발급에서 끝나지 않은 실패는 사유 · 걸쇠가 전과 같음(대조).
func TestReview4TokenExchangeFailureReason(t *testing.T) {
	server := fmt.Errorf("made-up: %w", official.ErrServer)
	for _, c := range []struct {
		name      string
		err       error
		ended     bool
		reason    string
		auth      bool
		transient string
		attempts  int
	}{
		{"exchange ends on a server error", server, true, officialReasonTokenFailed, true, "", 1},
		{"exchange ends on a redirect", &official.APIError{Code: 302, Body: "x"}, true, officialReasonTokenFailed, true, "", 1},
		{"exchange ends on 401", fmt.Errorf("made-up: %w", official.ErrAuth), true, officialReasonAuth, true, "", 1},
		{"a GET ends on a server error", server, false, "official_server", false, "official_server", 0},
		{"a GET ends on a redirect", &official.APIError{Code: 302, Body: "x"}, false, "official_api_302", false, "official_api_302", 0},
	} {
		a := &officialAdapter{tokenEnded: func() bool { return c.ended }}
		st, reason := a.errorOutcome(c.err)
		if st != officialStatusUnconfirmed || reason != c.reason || a.authStopped != c.auth || a.Transient() != c.transient || a.attempts != c.attempts {
			t.Errorf("%s: status %s reason %s auth latch %v transient %q attempts %d, want unconfirmed %s %v %q %d",
				c.name, st, reason, a.authStopped, a.Transient(), a.attempts, c.reason, c.auth, c.transient, c.attempts)
		}
	}
}
