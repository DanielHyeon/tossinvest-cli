package main

// official_review2_test.go 는 Manager 후속 지시(2026-12-07, 리뷰 2) 의 시험임 — 개장 분 도달의 정규장 봉 요구,
// 일봉 as-of 컷오프, 엔진 기본 설정 디렉터리 거부, HTTP 시도 단위 호출 상한, 취소된 ctx 의 오류 반환.
// 실호출 0: 서버는 전부 127.0.0.1 httptest, 설정 디렉터리는 XDG 환경변수로 임시 디렉터리에 옮긴 뒤에만 파일을 씀.

import (
	"bytes"
	"context"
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

	paths "github.com/JungHoonGhae/tossinvest-cli/internal/app/paths"
	"github.com/JungHoonGhae/tossinvest-cli/internal/official"
)

// 전날 봉만 오면(오늘 봉 미게시·잘못된 날짜) 가장 이른 봉이 첫 이름표 이하여도 「도달」 이 아님 — 정규장 창 안 봉이 하나는 있어야 함.
func TestOfficialMinuteNeedsABarInsideTheSession(t *testing.T) {
	for _, index := range []bool{false, true} {
		t.Run(fmt.Sprint("index=", index), func(t *testing.T) {
			f := newOfficialFixture(t)
			cur, key, req := "KRW", officialStockKey("005930", "1m"), officialKRRequest("005930", 3)
			if index {
				cur, key = "", officialIndexKey("KOSPI", "1m")
				req.Index, req.Symbol = true, "KOSPI"
			}
			f.series[key] = officialMinuteSeries(cur, officialKR("2026-12-03", 8, 0), officialKR("2026-12-03", 20, 0))
			a, _ := officialTestAdapter(t, f, 10)
			got, err := a.Minute(context.Background(), req)
			if err != nil {
				t.Fatal(err)
			}
			if got.Status != officialStatusUndecidable || got.Reason != officialReasonNoSessionBars || got.Bars != nil {
				t.Fatalf("전날 봉만 = %s/%s bars=%d, want undecidable/%s 봉 없음", got.Status, got.Reason, len(got.Bars), officialReasonNoSessionBars)
			}
		})
	}
}

// 창 경계: 첫 이름표에 딱 붙은 봉 하나면 도달(ok), 마지막 이름표 다음 분 봉 하나는 창 밖(no_session_bars).
// 어댑터는 before(= 마지막 이름표 + 1분) 봉까지 받으므로 그 봉이 창 안으로 새면 전날 봉 + 그 봉으로 거짓 도달이 됨.
func TestOfficialMinuteSessionWindowBounds(t *testing.T) {
	for _, tc := range []struct {
		name           string
		extra          time.Time
		status, reason string
	}{
		{"첫 이름표 봉", officialKR("2026-12-04", 9, 1), officialStatusOK, ""},
		{"마지막 이름표 다음 분 봉", officialKR("2026-12-04", 15, 32), officialStatusUndecidable, officialReasonNoSessionBars},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newOfficialFixture(t)
			s := officialMinuteSeries("KRW", officialKR("2026-12-03", 14, 0), officialKR("2026-12-03", 15, 30))
			one := officialMinuteSeries("KRW", tc.extra, tc.extra)
			s.bars = append(s.bars, one.bars...)
			f.series[officialStockKey("005930", "1m")] = s
			a, _ := officialTestAdapter(t, f, 10)
			got, err := a.Minute(context.Background(), officialKRRequest("005930", 3))
			if err != nil {
				t.Fatal(err)
			}
			if got.Status != tc.status || got.Reason != tc.reason {
				t.Fatalf("결과 = %s/%s, want %s/%s", got.Status, got.Reason, tc.status, tc.reason)
			}
		})
	}
}

// 일봉 as-of 컷오프: AsOf(그 시장 현지 날짜) 뒤 봉은 버림 — 뒤 봉 2개가 든 fixture 와 지운 fixture 의 결과가 바이트 동일.
func TestOfficialDailyAsOfCutoffIsByteIdentical(t *testing.T) {
	first := time.Date(2025, 1, 1, 14, 0, 0, 0, officialTestKST) // ET 자정(측정 모양 +09:00 14:00)
	asOf := first.AddDate(0, 0, 299).In(officialTestET).Format("2006-01-02")
	run := func(n int) []byte {
		f := newOfficialFixture(t)
		f.series[officialStockKey("ONEQ", "1d")] = officialDailySeries("USD", first, n)
		a, _ := officialTestAdapter(t, f, 10)
		got, err := a.Daily(context.Background(), officialDailyRequest{Market: "US", AsOf: asOf, Symbol: "ONEQ", Want: 250, MaxPages: 3})
		if err != nil || got.Status != officialStatusOK || len(got.Bars) != 250 || got.LatestDate != asOf {
			t.Fatalf("n=%d 결과 = %s/%s bars=%d latest=%q err=%v, want ok 250봉 latest %s", n, got.Status, got.Reason, len(got.Bars), got.LatestDate, err, asOf)
		}
		js, err := json.Marshal(got)
		if err != nil {
			t.Fatal(err)
		}
		return js
	}
	if with, without := run(302), run(300); !bytes.Equal(with, without) {
		t.Fatalf("AsOf 뒤 봉이 결과를 바꿈 — look-ahead\nwith    %.300s\nwithout %.300s", with, without)
	}
}

// 봉 날짜는 그 시장 시간대로 봄(로트 0 dailyCloses 와 같은 규칙) — US 는 ET, KR 은 KST.
func TestOfficialDailyDateIsMarketLocal(t *testing.T) {
	bar := func(ts string) officialSeriesBar {
		at, err := time.Parse(time.RFC3339, ts)
		if err != nil {
			t.Fatal(err)
		}
		return officialSeriesBar{at: at, bar: Bar{Timestamp: ts, Open: "1", High: "2", Low: "0.5", Close: "1.5", Volume: "9"}}
	}
	cases := []struct {
		name, market, sym, key string
		index                  bool
		bars                   []officialSeriesBar
		status, reason, latest string
		n                      int
	}{
		{"US +09:00 14:00 봉은 ET 그날", "US", "ONEQ", officialStockKey("ONEQ", "1d"), false,
			[]officialSeriesBar{bar("2026-12-04T14:00:00.000+09:00")}, officialStatusOK, "", "2026-12-04", 1},
		// KST 로는 12-05 지만 ET 로는 12-04 23:00 인 봉은 남고, ET 12-05 자정 봉은 버림.
		{"US 날짜는 ET 로 자름", "US", "ONEQ", officialStockKey("ONEQ", "1d"), false,
			[]officialSeriesBar{bar("2026-12-03T14:00:00.000+09:00"), bar("2026-12-05T13:00:00.000+09:00"), bar("2026-12-05T14:00:00.000+09:00")},
			officialStatusOK, "", "2026-12-04", 2},
		{"KR 지수는 KST 로 자름", "KR", "KOSPI", officialIndexKey("KOSPI", "1d"), true,
			[]officialSeriesBar{bar("2026-12-04T00:00:00.000+09:00"), bar("2026-12-05T00:00:00.000+09:00")},
			officialStatusOK, "", "2026-12-04", 1},
		{"AsOf 이전 봉이 없으면 판정 불가", "KR", "KOSPI", officialIndexKey("KOSPI", "1d"), true,
			[]officialSeriesBar{bar("2026-12-05T00:00:00.000+09:00")}, officialStatusUndecidable, officialReasonNoBarsAsOf, "", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newOfficialFixture(t)
			cur := "USD"
			if tc.index {
				cur = ""
			}
			f.series[tc.key] = &officialSeries{currency: cur, bars: tc.bars}
			a, _ := officialTestAdapter(t, f, 10)
			got, err := a.Daily(context.Background(), officialDailyRequest{Index: tc.index, Market: tc.market, AsOf: "2026-12-04", Symbol: tc.sym, Want: 5, MaxPages: 2})
			if err != nil {
				t.Fatal(err)
			}
			if got.Status != tc.status || got.Reason != tc.reason || got.LatestDate != tc.latest || len(got.Bars) != tc.n {
				t.Fatalf("결과 = %s/%s latest=%q bars=%d, want %s/%s latest=%q bars=%d", got.Status, got.Reason, got.LatestDate, len(got.Bars),
					tc.status, tc.reason, tc.latest, tc.n)
			}
		})
	}
}

// AsOf·Market 은 필수 — 빠지거나 틀리면 호출 없이 오류.
func TestOfficialDailyRejectsBadAsOfOrMarket(t *testing.T) {
	f := newOfficialFixture(t)
	a, _ := officialTestAdapter(t, f, 10)
	for _, req := range []officialDailyRequest{
		{Market: "US", Symbol: "ONEQ", Want: 1, MaxPages: 1},
		{Market: "US", AsOf: "2026-12-4", Symbol: "ONEQ", Want: 1, MaxPages: 1},
		{Market: "US", AsOf: "2026-02-30", Symbol: "ONEQ", Want: 1, MaxPages: 1},
		{Market: "JP", AsOf: officialTestAsOf, Symbol: "ONEQ", Want: 1, MaxPages: 1},
		{AsOf: officialTestAsOf, Symbol: "ONEQ", Want: 1, MaxPages: 1},
	} {
		if got, err := a.Daily(context.Background(), req); err == nil || got.Status != "" {
			t.Fatalf("요청 %+v 를 받아들임: %+v", req, got)
		}
	}
	if f.hitCount() != 0 {
		t.Fatalf("거절한 요청이 서버에 닿음 %d", f.hitCount())
	}
}

// 엔진 기본 설정 디렉터리(엔진 키·토큰 캐시 자리)는 거부 — 같은 곳을 가리키는 끝 슬래시·심링크·상대 경로도 거부.
// 기본 디렉터리는 XDG_CONFIG_HOME 으로 임시 디렉터리에 옮긴 뒤 paths.Resolve 로 계산함(문자열을 새로 적지 않음).
func TestOfficialOpenRefusesEngineDefaultConfigDir(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", root)
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	def, err := paths.Resolve("", "")
	if err != nil {
		t.Fatal(err)
	}
	engineDir := def.ConfigDir
	if !strings.HasPrefix(engineDir, root+string(filepath.Separator)) {
		t.Fatalf("기본 디렉터리 %s 가 임시 디렉터리 밖 — 실제 홈을 건드릴 수 있어 멈춤", engineDir)
	}
	write := func(dir string) {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		for name, body := range map[string]string{"openapi-credentials.json": `{"apiKey":"k","secretKey":"s"}`, "openapi-token.json": `{}`} {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	write(engineDir)
	other := t.TempDir()
	write(other)
	// 대조: 다른 디렉터리는 열림(가드가 모든 것을 거부하는 것이 아님). 클라이언트 생성만 — 호출 없음.
	if c, err := officialOpen(other); err != nil || c == nil {
		t.Fatalf("별도 디렉터리를 거부함: %v", err)
	}
	link := filepath.Join(t.TempDir(), "engine-link")
	if err := os.Symlink(engineDir, link); err != nil {
		t.Fatal(err)
	}
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	rel, err := filepath.Rel(cwd, engineDir)
	if err != nil {
		t.Fatal(err)
	}
	for name, dir := range map[string]string{"그대로": engineDir, "끝 슬래시": engineDir + "/", "점 경로": engineDir + "/./",
		"심링크": link, "상대 경로": rel} {
		if c, err := officialOpen(dir); err == nil || c != nil {
			t.Errorf("%s(%s): 엔진 기본 디렉터리를 받아들임", name, dir)
		}
	}
}

// 엔진 기본 디렉터리를 계산하지 못하면(HOME·XDG 없음) 같은지 모르므로 거부(fail-closed) — 정상 자격·토큰이 있어도.
func TestOfficialOpenRefusesWhenDefaultDirUnknown(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{"openapi-credentials.json": `{"apiKey":"k","secretKey":"s"}`, "openapi-token.json": `{}`} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("XDG_CACHE_HOME", "")
	t.Setenv("HOME", "")
	if _, err := paths.Resolve("", ""); err == nil {
		t.Fatal("HOME·XDG 를 비워도 기본 디렉터리가 계산됨 — 이 시험의 전제가 깨짐")
	}
	if c, err := officialOpen(dir); err == nil || c != nil {
		t.Fatal("기본 디렉터리를 모르는데 열림")
	}
}

// 호출 상한은 HTTP 시도 단위: 401 → 토큰 교환 → 재시도면 논리 호출 1 에 시도 2. 상한 2 면 다음 논리 호출은 호출 없이 call_cap.
// 토큰 교환 POST 는 관측자를 거치지 않아 시도로 세지 않음(official/token.go 는 hc.Do 직접).
func TestOfficialCallCapCountsHTTPAttempts(t *testing.T) {
	var mu sync.Mutex
	gets, posts := 0, 0
	fresh := officialTestToken + "-fresh"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if r.Method == http.MethodPost && r.URL.Path == "/oauth2/token" {
			posts++
			_, _ = w.Write([]byte(`{"access_token":"` + fresh + `","expires_in":3600,"token_type":"Bearer"}`))
			return
		}
		gets++
		if r.Header.Get("Authorization") != "Bearer "+fresh {
			http.Error(w, `{"error":"expired"}`, http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(`{"result":` + officialCalendarKROpen + `}`))
	}))
	t.Cleanup(srv.Close)
	tokenFile := filepath.Join(t.TempDir(), "openapi-token.json")
	cache, _ := json.Marshal(map[string]any{"access_token": officialTestToken, "expires_at": time.Now().Add(24 * time.Hour)})
	if err := os.WriteFile(tokenFile, cache, 0o600); err != nil {
		t.Fatal(err)
	}
	client := official.New(official.Credentials{APIKey: officialTestKey, SecretKey: officialTestSecret}, tokenFile,
		official.WithBaseURL(srv.URL), official.WithHTTPClient(srv.Client()))
	trap := &officialTrapReader{c: client}
	a := newOfficialAdapter(trap, 2)
	ctx := context.Background()
	got, err := a.Calendar(ctx, "KR", "2026-12-04")
	if err != nil || got.Status != officialStatusOK {
		t.Fatalf("첫 호출 = %+v err=%v, want ok(401 뒤 재시도 성공)", got, err)
	}
	mu.Lock()
	g, p := gets, posts
	mu.Unlock()
	if a.Attempts() != 2 || g != 2 || p != 1 {
		t.Fatalf("시도 어댑터 %d · GET %d · POST %d, want 2·2·1", a.Attempts(), g, p)
	}
	got2, err := a.Calendar(ctx, "KR", "2026-12-04")
	if err != nil || got2.Status != officialStatusUnconfirmed || got2.Reason != officialReasonCallCap {
		t.Fatalf("상한 뒤 = %+v err=%v, want unconfirmed/call_cap", got2, err)
	}
	mu.Lock()
	defer mu.Unlock()
	if gets != 2 {
		t.Fatalf("상한 뒤에도 GET %d — 논리 호출로 센 것", gets)
	}
	if got := trap.orderCalls(); len(got) != 0 {
		t.Fatalf("주문 메서드가 불림: %v", got)
	}
}

// 취소된 ctx: 결과(확인 불가)가 아니라 오류를 돌려줌 — 취소된 실행이 「확인 불가」 를 한 번만 쓰는 날짜 디렉터리에 굳히지 않게 함.
func TestOfficialCanceledContextReturnsError(t *testing.T) {
	f := newOfficialFixture(t)
	f.calendar["KR|2026-12-04"] = officialCalendarKROpen
	f.series[officialStockKey("005930", "1m")] = officialMinuteSeries("KRW", officialKR("2026-12-04", 8, 0), officialKR("2026-12-04", 15, 32))
	f.series[officialIndexKey("KOSPI", "1m")] = officialMinuteSeries("", officialKR("2026-12-04", 8, 0), officialKR("2026-12-04", 15, 32))
	first := time.Date(2025, 1, 1, 14, 0, 0, 0, officialTestKST)
	f.series[officialStockKey("ONEQ", "1d")] = officialDailySeries("USD", first, 10)
	f.series[officialIndexKey("KOSPI", "1d")] = officialDailySeries("", first, 10)
	a, _ := officialTestAdapter(t, f, 50)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	idx := officialKRRequest("KOSPI", 3)
	idx.Index = true
	for name, run := range map[string]func() (string, error){
		"minute-stock": func() (string, error) { r, err := a.Minute(ctx, officialKRRequest("005930", 3)); return r.Status, err },
		"minute-index": func() (string, error) { r, err := a.Minute(ctx, idx); return r.Status, err },
		"daily-stock": func() (string, error) {
			r, err := a.Daily(ctx, officialDailyRequest{Market: "US", AsOf: officialTestAsOf, Symbol: "ONEQ", Want: 5, MaxPages: 2})
			return r.Status, err
		},
		"daily-index": func() (string, error) {
			r, err := a.Daily(ctx, officialDailyRequest{Index: true, Market: "KR", AsOf: officialTestAsOf, Symbol: "KOSPI", Want: 5, MaxPages: 2})
			return r.Status, err
		},
		"calendar": func() (string, error) { r, err := a.Calendar(ctx, "KR", "2026-12-04"); return r.Status, err },
	} {
		if status, err := run(); !errors.Is(err, context.Canceled) || status != "" {
			t.Errorf("%s: status=%q err=%v, want 오류 context.Canceled · 빈 결과", name, status, err)
		}
	}
	// 상한에 닿은 뒤에도 취소면 call_cap 결과가 아니라 오류.
	capped := newOfficialAdapter(&officialTrapReader{}, 0)
	if r, err := capped.Calendar(ctx, "KR", "2026-12-04"); !errors.Is(err, context.Canceled) || r.Status != "" {
		t.Errorf("상한+취소 calendar: %+v err=%v, want 오류 context.Canceled", r, err)
	}
}
