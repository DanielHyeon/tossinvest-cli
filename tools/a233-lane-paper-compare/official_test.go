package main

// official_test.go 는 공식 읽기 어댑터(design D2·D3)를 httptest 서버 + 실제 *official.Client 로 시험함.
// 가짜 officialReader 만으로는 일봉·지수 봉의 원문 10진 문자열을 줄 수 없음 — 그 문자열은 공식 클라이언트의
// AttemptTrace.Body(관측자 키가 비공개)로만 나오므로, 실제 클라이언트를 로컬 서버에 붙여 그 경로를 그대로 돌림.
// 실호출 0: 서버는 127.0.0.1 의 httptest, 토큰은 임시 디렉터리에 미리 써 둔 가짜 캐시라 토큰 교환(POST)도 없음.
// 모든 어댑터는 officialTrapReader(주문 메서드에 계수기를 단 가짜, safety_official_test.go)를 거쳐 만들어지고,
// 시험이 끝날 때 주문 메서드 호출 0 · GET 이 아닌 요청 0 을 단언함(세 겹 중 셋째 — 모든 어댑터 시험이 그 표본).

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/official"
)

const (
	officialTestToken  = "officialTokenMarker-q7Zp"
	officialTestKey    = "officialKeyMarker-r8Yx"
	officialTestSecret = "officialSecretMarker-s9Wv"
	officialTestLeak   = "officialLeakMarker-t1Uu"
)

var (
	officialTestKST = time.FixedZone("KST", 9*3600)
	officialTestET  = func() *time.Location {
		loc, err := time.LoadLocation("America/New_York")
		if err != nil {
			panic(err)
		}
		return loc
	}()
)

// officialSeriesBar 는 fixture 서버가 내줄 봉 하나임(시각 오름차순으로 보관).
type officialSeriesBar struct {
	at  time.Time
	bar Bar
}

// officialSeries 는 경로·종목·간격 하나의 봉 이력임. 실제 API 처럼 before(포함 상한) 이하 최신 count 개를
// 최신→과거로 내주고, nextBefore 는 그 쪽의 가장 오래된 봉 바로 이전 봉의 이름표(없으면 null)임
// (측정 daily-depth-2026-12-07 「nextBefore 는 그 쪽 마지막 봉 바로 이전 … 봉의 timestamp」).
type officialSeries struct {
	bars     []officialSeriesBar
	currency string // 종목 봉 "KRW"/"USD", 지수 봉은 ""(currency 열쇠 없음 — 측정 kospi-1m-shape)
	// mode: "" 정상, "stuck" before 무시하고 늘 첫 쪽, "echo" nextBefore 를 요청 before 그대로,
	// "overlap" nextBefore 를 가장 오래된 봉 자신으로(쪽 경계 중복), "conflict" overlap + 둘째 쪽의 경계 봉 종가를 바꿈.
	mode string
}

func officialTS(t time.Time) string {
	return t.In(officialTestKST).Format("2006-01-02T15:04:05.000Z07:00")
}

// officialMinuteSeries 는 from~to(양끝 포함) 매분 봉을 만듦. 가격은 봉마다 다른 10진 문자열.
func officialMinuteSeries(currency string, from, to time.Time) *officialSeries {
	s := &officialSeries{currency: currency}
	for i, at := 0, from; !at.After(to); i, at = i+1, at.Add(time.Minute) {
		s.bars = append(s.bars, officialSeriesBar{at: at, bar: Bar{
			Timestamp: officialTS(at),
			Open:      fmt.Sprintf("%d.25", 1000+i), High: fmt.Sprintf("%d.75", 1000+i),
			Low: fmt.Sprintf("%d.05", 1000+i), Close: fmt.Sprintf("%d.5", 1000+i),
			Volume: strconv.Itoa(100 + i),
		}})
	}
	return s
}

// officialDailySeries 는 first 부터 하루 간격 n 개 일봉을 만듦(주말 무시 — 어댑터는 날짜 의미를 보지 않음).
func officialDailySeries(currency string, first time.Time, n int) *officialSeries {
	s := &officialSeries{currency: currency}
	for i := 0; i < n; i++ {
		at := first.AddDate(0, 0, i)
		s.bars = append(s.bars, officialSeriesBar{at: at, bar: Bar{
			Timestamp: officialTS(at),
			Open:      fmt.Sprintf("%d.1", 50+i), High: fmt.Sprintf("%d.9", 50+i),
			Low: fmt.Sprintf("%d.01", 49+i), Close: fmt.Sprintf("%d.5", 50+i), Volume: strconv.Itoa(7000 + i),
		}})
	}
	return s
}

func (s *officialSeries) page(t *testing.T, before string, count int) []byte {
	upper := len(s.bars)
	if before != "" && s.mode != "stuck" {
		b, err := time.Parse(time.RFC3339, before)
		if err != nil {
			t.Errorf("fixture: before %q 해석 실패: %v", before, err)
		}
		upper = sort.Search(len(s.bars), func(i int) bool { return s.bars[i].at.After(b) })
	}
	lo := max(0, upper-count)
	sel := s.bars[lo:upper]
	candles := make([]map[string]string, 0, len(sel))
	for i := len(sel) - 1; i >= 0; i-- {
		b := sel[i].bar
		if s.mode == "conflict" && before != "" && i == len(sel)-1 {
			b.Close = "999.99" // 둘째 쪽 이후의 경계 봉 — 첫 쪽에서 받은 같은 이름표와 값이 다름
		}
		m := map[string]string{"timestamp": b.Timestamp, "openPrice": b.Open, "highPrice": b.High,
			"lowPrice": b.Low, "closePrice": b.Close, "volume": b.Volume}
		if s.currency != "" {
			m["currency"] = s.currency
		}
		candles = append(candles, m)
	}
	var next any
	switch {
	case s.mode == "echo" && before != "":
		next = before
	case (s.mode == "overlap" || s.mode == "conflict") && lo > 0 && len(sel) > 0:
		next = sel[0].bar.Timestamp
	case lo > 0:
		next = s.bars[lo-1].bar.Timestamp
	}
	out, err := json.Marshal(map[string]any{"result": map[string]any{"candles": candles, "nextBefore": next}})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// officialFixture 는 공식 API 를 흉내 내는 로컬 서버임. 받은 요청을 전부 적고, GET 이 아닌 요청은 셈.
type officialFixture struct {
	t        *testing.T
	srv      *httptest.Server
	mu       sync.Mutex
	hits     []*url.URL
	nonGet   int
	series   map[string]*officialSeries           // officialStockKey / officialIndexKey
	calendar map[string]string                    // "KR|2026-12-04" → result JSON
	routes   map[string]func(q url.Values) string // 경로 → result JSON(종목 목록 · 상세 · 현재가), 없으면 404
	fail     func(w http.ResponseWriter, r *http.Request) bool
	// oldCalendar 는 시장("KR" · "US")마다 이 날짜보다 앞선 날의 달력을 calendar 표에 없어도 평일 달력으로 답함(r1j 창 확인 — 지수 봉 200개 창 끝까지
	// 거꾸로 걷는 직전 영업일 사슬이 시험 세계의 옛 날짜에 닿음). 없으면(빈 표) 지금처럼 404. 실 API 의 옛 날짜 응답을 재지 않은 시험용 가정임.
	oldCalendar map[string]string
	// oldCalendarJSON 은 옛 날짜 달력 응답을 만드는 함수임(nil = 평일 달력 weekdayCalendarJSON) — 평일과 다른 휴장 규칙의 시험 세계가 자기 거래일로 바꿈.
	oldCalendarJSON func(m Market, day string) string
}

func officialStockKey(symbol, interval string) string {
	return "/api/v1/candles|" + symbol + "|" + interval
}
func officialIndexKey(symbol, interval string) string {
	return "/api/v1/market-indicators/" + symbol + "/candles||" + interval
}

func newOfficialFixture(t *testing.T) *officialFixture {
	t.Helper()
	f := &officialFixture{t: t, series: map[string]*officialSeries{}, calendar: map[string]string{}, routes: map[string]func(url.Values) string{}}
	f.srv = httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *officialFixture) serve(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	u := *r.URL
	f.hits = append(f.hits, &u)
	if r.Method != http.MethodGet {
		f.nonGet++
	}
	f.mu.Unlock()
	if r.Method != http.MethodGet {
		http.Error(w, "fixture refuses non-GET", http.StatusMethodNotAllowed)
		return
	}
	if f.fail != nil && f.fail(w, r) {
		return
	}
	q := r.URL.Query()
	if route := f.routes[r.URL.Path]; route != nil {
		_, _ = w.Write([]byte(`{"result":` + route(q) + `}`))
		return
	}
	if rest, ok := strings.CutPrefix(r.URL.Path, "/api/v1/market-calendar/"); ok {
		body, found := f.calendar[rest+"|"+q.Get("date")]
		if cut, ok := f.oldCalendar[rest]; !found && ok && q.Get("date") < cut {
			gen := f.oldCalendarJSON
			if gen == nil {
				gen = weekdayCalendarJSON
			}
			body, found = gen(Market(rest), q.Get("date")), true
		}
		if !found {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`{"result":` + body + `}`))
		return
	}
	s := f.series[r.URL.Path+"|"+q.Get("symbol")+"|"+q.Get("interval")]
	if s == nil {
		http.NotFound(w, r)
		return
	}
	count, err := strconv.Atoi(q.Get("count"))
	if err != nil || count < 1 {
		f.t.Errorf("fixture: count %q", q.Get("count"))
		count = 200
	}
	_, _ = w.Write(s.page(f.t, q.Get("before"), count))
}

func (f *officialFixture) hitCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.hits)
}

func (f *officialFixture) hit(i int) *url.URL {
	f.mu.Lock()
	defer f.mu.Unlock()
	if i >= len(f.hits) {
		f.t.Fatalf("fixture: 요청 %d 번째가 없음(받은 수 %d)", i, len(f.hits))
	}
	return f.hits[i]
}

// officialTestAdapter 는 fixture 서버에 붙은 실제 클라이언트를 trap 으로 감싸 어댑터를 만듦.
// 끝날 때 주문 메서드 호출 0 · GET 이 아닌 요청 0 을 단언함.
func officialTestAdapter(t *testing.T, f *officialFixture, maxCalls int) (*officialAdapter, *officialTrapReader) {
	t.Helper()
	tokenFile := filepath.Join(t.TempDir(), "openapi-token.json")
	cache, _ := json.Marshal(map[string]any{"access_token": officialTestToken, "expires_at": time.Now().Add(24 * time.Hour)})
	if err := os.WriteFile(tokenFile, cache, 0o600); err != nil {
		t.Fatal(err)
	}
	client := official.New(official.Credentials{APIKey: officialTestKey, SecretKey: officialTestSecret}, tokenFile,
		official.WithBaseURL(f.srv.URL), official.WithHTTPClient(f.srv.Client()))
	trap := &officialTrapReader{c: client}
	t.Cleanup(func() {
		if got := trap.orderCalls(); len(got) != 0 {
			t.Errorf("주문 메서드가 불림: %v — 어댑터는 읽기만 해야 함", got)
		}
		f.mu.Lock()
		defer f.mu.Unlock()
		if f.nonGet != 0 {
			t.Errorf("GET 이 아닌 요청 %d 건 — 어댑터는 읽기만 해야 함", f.nonGet)
		}
	})
	return newOfficialAdapter(trap, maxCalls), trap
}

// officialTestAsOf 는 일봉 시험의 기준 날짜임 — 기본 fixture 일봉(2025-01-01 부터 300개)이 전부 이 날짜 이전이라 모두 남음.
const officialTestAsOf = "2026-12-04"

func officialKR(day string, hh, mm int) time.Time {
	d, _ := time.ParseInLocation("2006-01-02", day, officialTestKST)
	return d.Add(time.Duration(hh)*time.Hour + time.Duration(mm)*time.Minute)
}

func officialUS(day string, hh, mm int) time.Time {
	d, _ := time.ParseInLocation("2006-01-02", day, officialTestET)
	return d.Add(time.Duration(hh)*time.Hour + time.Duration(mm)*time.Minute)
}

func officialKRRequest(symbol string, maxPages int) officialMinuteRequest {
	return officialMinuteRequest{Market: "KR", Symbol: symbol,
		FirstLabel: officialKR("2026-12-04", 9, 1), LastLabel: officialKR("2026-12-04", 15, 31), MaxPages: maxPages}
}

func officialAssertAscendingUnique(t *testing.T, ts []string) {
	t.Helper()
	for i := 1; i < len(ts); i++ {
		a, _ := time.Parse(time.RFC3339, ts[i-1])
		b, _ := time.Parse(time.RFC3339, ts[i])
		if !a.Before(b) {
			t.Fatalf("봉 순서가 엄격 오름차순이 아님: [%d]=%s [%d]=%s", i-1, ts[i-1], i, ts[i])
		}
	}
}

func officialBarTimes(bars []Bar) []string {
	out := make([]string, len(bars))
	for i, b := range bars {
		out[i] = b.Timestamp
	}
	return out
}

// 2쪽으로 개장 분(09:01)에 닿음 — before 는 마지막 정규장 이름표 다음 분(15:32), 둘째 쪽은 응답 nextBefore 그대로.
func TestOfficialMinuteReachesOpenInTwoPages(t *testing.T) {
	f := newOfficialFixture(t)
	s := officialMinuteSeries("KRW", officialKR("2026-12-04", 8, 0), officialKR("2026-12-04", 20, 0))
	f.series[officialStockKey("005930", "1m")] = s
	a, _ := officialTestAdapter(t, f, 10)
	got, err := a.Minute(context.Background(), officialKRRequest("005930", 3))
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != officialStatusOK || got.Reason != "" || got.Pages != 2 {
		t.Fatalf("결과 = %s/%s pages=%d, want ok pages=2", got.Status, got.Reason, got.Pages)
	}
	if n := f.hitCount(); n != 2 || a.Attempts() != 2 {
		t.Fatalf("호출 수 서버 %d · 어댑터 %d, want 2·2", n, a.Attempts())
	}
	if b := f.hit(0).Query().Get("before"); b != "2026-12-04T15:32:00+09:00" {
		t.Fatalf("첫 before = %q, want 마지막 정규장 이름표 다음 분 2026-12-04T15:32:00+09:00", b)
	}
	if b := f.hit(1).Query().Get("before"); b != "2026-12-04T12:12:00.000+09:00" {
		t.Fatalf("둘째 before = %q, want 첫 쪽 응답의 nextBefore 원문", b)
	}
	if len(got.Bars) != 400 || got.Bars[0].Timestamp != officialTS(officialKR("2026-12-04", 8, 53)) ||
		got.Bars[399].Timestamp != officialTS(officialKR("2026-12-04", 15, 32)) {
		t.Fatalf("봉 %d개 %s..%s, want 400개 08:53..15:32", len(got.Bars), got.Bars[0].Timestamp, got.Bars[len(got.Bars)-1].Timestamp)
	}
	officialAssertAscendingUnique(t, officialBarTimes(got.Bars))
	// 값은 응답 문자열 그대로(09:01 봉 = 시리즈 61번째).
	if want := s.bars[61].bar; got.Bars[8] != want {
		t.Fatalf("09:01 봉 = %+v, want 응답 원문 %+v", got.Bars[8], want)
	}
}

// 쪽 상한·빈 쪽·이력 끝·진행 없는 쪽·현재 before 를 되돌리는 커서는 봉이 아니라 판정 불가 — 받은 일부 봉도 돌려주지 않음.
func TestOfficialMinuteUnreachedIsUndecidable(t *testing.T) {
	full := func() *officialSeries {
		return officialMinuteSeries("KRW", officialKR("2026-12-04", 8, 0), officialKR("2026-12-04", 15, 32))
	}
	idx := func(s *officialSeries) *officialSeries { s.currency = ""; return s }
	withMode := func(s *officialSeries, mode string) *officialSeries { s.mode = mode; return s }
	cases := []struct {
		name     string
		index    bool
		series   *officialSeries
		maxPages int
		reason   string
		hits     int
	}{
		{"쪽 상한", false, full(), 1, officialReasonPageCap, 1},
		{"빈 쪽", false, &officialSeries{currency: "KRW"}, 3, officialReasonEmptyPage, 1},
		{"이력 끝(10:00 부터만)", false, officialMinuteSeries("KRW", officialKR("2026-12-04", 10, 0), officialKR("2026-12-04", 15, 32)), 5, officialReasonHistoryEnd, 2},
		{"개장 다음 분(09:02)부터만", false, officialMinuteSeries("KRW", officialKR("2026-12-04", 9, 2), officialKR("2026-12-04", 15, 32)), 5, officialReasonHistoryEnd, 2},
		{"종목 같은 쪽 반복(stuck)", false, withMode(full(), "stuck"), 5, "official_contract:CANDLE_ORDER_INVALID", 2},
		{"종목 커서가 before 그대로(echo)", false, withMode(full(), "echo"), 5, "official_contract:CURSOR_INVALID", 1},
		{"지수 같은 쪽 반복(stuck)", true, withMode(idx(full()), "stuck"), 5, officialReasonBadPage, 2},
		{"지수 커서가 before 그대로(echo)", true, withMode(idx(full()), "echo"), 5, officialReasonNoProgress, 1},
		{"지수 빈 쪽", true, &officialSeries{}, 3, officialReasonEmptyPage, 1},
		{"지수 쪽 상한", true, idx(full()), 1, officialReasonPageCap, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newOfficialFixture(t)
			req := officialKRRequest("005930", tc.maxPages)
			if tc.index {
				f.series[officialIndexKey("KOSPI", "1m")] = tc.series
				req.Index, req.Symbol = true, "KOSPI"
			} else {
				f.series[officialStockKey("005930", "1m")] = tc.series
			}
			a, _ := officialTestAdapter(t, f, 10)
			got, err := a.Minute(context.Background(), req)
			if err != nil {
				t.Fatal(err)
			}
			if got.Status != officialStatusUndecidable || got.Reason != tc.reason {
				t.Fatalf("결과 = %s/%s, want %s/%s", got.Status, got.Reason, officialStatusUndecidable, tc.reason)
			}
			if got.Bars != nil {
				t.Fatalf("판정 불가인데 봉 %d개를 돌려줌 — 일부 봉도 넘기지 않아야 함", len(got.Bars))
			}
			if n := f.hitCount(); n != tc.hits {
				t.Fatalf("서버 요청 %d, want %d(무한 반복 없음)", n, tc.hits)
			}
		})
	}
}

// 지수 분봉의 쪽 경계 중복 이름표는 값이 같으면 하나로, 다르면 판정 불가.
func TestOfficialMinuteIndexPageBoundaryDuplicates(t *testing.T) {
	for _, tc := range []struct {
		mode, status, reason string
	}{{"overlap", officialStatusOK, ""}, {"conflict", officialStatusUndecidable, officialReasonDuplicateConflict}} {
		t.Run(tc.mode, func(t *testing.T) {
			f := newOfficialFixture(t)
			s := officialMinuteSeries("", officialKR("2026-12-04", 8, 0), officialKR("2026-12-04", 15, 32))
			s.mode = tc.mode
			f.series[officialIndexKey("KOSPI", "1m")] = s
			a, _ := officialTestAdapter(t, f, 10)
			req := officialKRRequest("KOSPI", 3)
			req.Index = true
			got, err := a.Minute(context.Background(), req)
			if err != nil {
				t.Fatal(err)
			}
			if got.Status != tc.status || got.Reason != tc.reason {
				t.Fatalf("결과 = %s/%s, want %s/%s", got.Status, got.Reason, tc.status, tc.reason)
			}
			if tc.status != officialStatusOK {
				return
			}
			if f.hitCount() != 2 {
				t.Fatalf("서버 요청 %d, want 2", f.hitCount())
			}
			// 첫 쪽 15:32..12:13, 둘째 쪽 12:13..08:54 — 경계 12:13 은 한 번만.
			if len(got.Bars) != 399 {
				t.Fatalf("봉 %d개, want 중복 제거 뒤 399개", len(got.Bars))
			}
			officialAssertAscendingUnique(t, officialBarTimes(got.Bars))
		})
	}
}

// US 프리·애프터 봉도 어댑터는 버리지 않고 그대로 넘김(정규장 필터는 다른 층). 도달 증명은 정규장 첫 이름표 09:31 ET 기준.
func TestOfficialMinuteUSPassesExtendedHoursThrough(t *testing.T) {
	f := newOfficialFixture(t)
	f.series[officialStockKey("AAPL", "1m")] = officialMinuteSeries("USD", officialUS("2026-12-04", 4, 0), officialUS("2026-12-04", 20, 0))
	a, _ := officialTestAdapter(t, f, 10)
	got, err := a.Minute(context.Background(), officialMinuteRequest{Market: "US", Symbol: "AAPL",
		FirstLabel: officialUS("2026-12-04", 9, 31), LastLabel: officialUS("2026-12-04", 16, 0), MaxPages: 3})
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != officialStatusOK || got.Pages != 2 {
		t.Fatalf("결과 = %s/%s pages=%d, want ok pages=2", got.Status, got.Reason, got.Pages)
	}
	if b := f.hit(0).Query().Get("before"); b != "2026-12-05T06:01:00+09:00" {
		t.Fatalf("첫 before = %q, want 16:01 ET 를 KST 로 적은 2026-12-05T06:01:00+09:00", b)
	}
	have := map[string]bool{}
	for _, b := range got.Bars {
		have[b.Timestamp] = true
	}
	for _, at := range []time.Time{officialUS("2026-12-04", 9, 25), officialUS("2026-12-04", 16, 1)} {
		if !have[officialTS(at)] {
			t.Fatalf("시간외 봉 %s 이 빠짐 — 어댑터는 시간외 봉을 버리지 않아야 함", officialTS(at))
		}
	}
}

// KR 개장 분에 0거래량 자리채움 봉만 있어도 「도달」 — 봉이 있으면 도달이고 체결 여부는 다른 층의 몫.
func TestOfficialMinuteZeroVolumeOpenBarCountsAsReached(t *testing.T) {
	f := newOfficialFixture(t)
	s := officialMinuteSeries("KRW", officialKR("2026-12-04", 9, 1), officialKR("2026-12-04", 15, 32))
	s.bars[0].bar.Volume = "0"
	f.series[officialStockKey("005930", "1m")] = s
	a, _ := officialTestAdapter(t, f, 10)
	got, err := a.Minute(context.Background(), officialKRRequest("005930", 3))
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != officialStatusOK || got.Bars[0].Volume != "0" || got.Bars[0].Timestamp != officialTS(officialKR("2026-12-04", 9, 1)) {
		t.Fatalf("결과 = %s/%s 첫 봉 %+v, want ok 와 09:01 0거래량 봉", got.Status, got.Reason, got.Bars)
	}
}

// 일봉 백필: 250봉에 닿을 때까지 200 + 200 두 쪽(늘 최대 크기)에서 가장 새 250봉, 평소(1봉)는 한 쪽. 종목은 /candles 1d(adjusted=true), 지수는 market-indicators.
func TestOfficialDailyBackfill(t *testing.T) {
	first := time.Date(2025, 1, 1, 14, 0, 0, 0, officialTestKST)
	for _, tc := range []struct {
		name  string
		index bool
		key   string
		sym   string
	}{{"ONEQ", false, officialStockKey("ONEQ", "1d"), "ONEQ"}, {"KOSPI", true, officialIndexKey("KOSPI", "1d"), "KOSPI"}} {
		t.Run(tc.name, func(t *testing.T) {
			f := newOfficialFixture(t)
			cur := "USD"
			if tc.index {
				cur = ""
			}
			s := officialDailySeries(cur, first, 300)
			f.series[tc.key] = s
			a, _ := officialTestAdapter(t, f, 10)
			mkt := "US"
			if tc.index {
				mkt = "KR"
			}
			got, err := a.Daily(context.Background(), officialDailyRequest{Index: tc.index, Market: mkt, AsOf: officialTestAsOf, Symbol: tc.sym, Want: 250, MaxPages: 3})
			if err != nil {
				t.Fatal(err)
			}
			if got.Status != officialStatusOK || got.Pages != 2 || len(got.Bars) != 250 || got.HistoryEnd {
				t.Fatalf("결과 = %s/%s pages=%d bars=%d end=%v, want ok 2쪽 250봉", got.Status, got.Reason, got.Pages, len(got.Bars), got.HistoryEnd)
			}
			if c0, c1 := f.hit(0).Query().Get("count"), f.hit(1).Query().Get("count"); c0 != "200" || c1 != "200" {
				t.Fatalf("쪽 크기 %s,%s want 200,200(늘 최대 크기)", c0, c1)
			}
			if !tc.index {
				if q := f.hit(0).Query(); q.Get("adjusted") != "true" || q.Get("interval") != "1d" {
					t.Fatalf("일봉 질의 %v, want interval=1d adjusted=true", q)
				}
			}
			want := s.bars[50].bar
			if g := got.Bars[0]; g.Timestamp != want.Timestamp || g.Open != want.Open || g.High != want.High ||
				g.Low != want.Low || g.Close != want.Close || g.Volume != want.Volume {
				t.Fatalf("가장 오래된 봉 = %+v, want 응답 원문 %+v", g, want)
			}
			ts := make([]string, len(got.Bars))
			for i, b := range got.Bars {
				ts[i] = b.Timestamp
			}
			officialAssertAscendingUnique(t, ts)
		})
	}
	t.Run("평소 1봉은 1쪽", func(t *testing.T) {
		f := newOfficialFixture(t)
		f.series[officialStockKey("ONEQ", "1d")] = officialDailySeries("USD", first, 300)
		a, _ := officialTestAdapter(t, f, 10)
		got, err := a.Daily(context.Background(), officialDailyRequest{Market: "US", AsOf: officialTestAsOf, Symbol: "ONEQ", Want: 1, MaxPages: 3})
		if err != nil || got.Status != officialStatusOK || len(got.Bars) != 1 || f.hitCount() != 1 {
			t.Fatalf("결과 = %+v err=%v 요청 %d, want ok 1봉 1요청", got, err, f.hitCount())
		}
	})
	t.Run("쪽 상한", func(t *testing.T) {
		f := newOfficialFixture(t)
		f.series[officialStockKey("ONEQ", "1d")] = officialDailySeries("USD", first, 300)
		a, _ := officialTestAdapter(t, f, 10)
		got, err := a.Daily(context.Background(), officialDailyRequest{Market: "US", AsOf: officialTestAsOf, Symbol: "ONEQ", Want: 250, MaxPages: 1})
		if err != nil || got.Status != officialStatusUndecidable || got.Reason != officialReasonPageCap || got.Bars != nil {
			t.Fatalf("결과 = %+v err=%v, want undecidable/page_cap 봉 없음", got, err)
		}
	})
	t.Run("이력 끝(120봉)", func(t *testing.T) {
		f := newOfficialFixture(t)
		f.series[officialStockKey("ONEQ", "1d")] = officialDailySeries("USD", first, 120)
		a, _ := officialTestAdapter(t, f, 10)
		got, err := a.Daily(context.Background(), officialDailyRequest{Market: "US", AsOf: officialTestAsOf, Symbol: "ONEQ", Want: 250, MaxPages: 3})
		if err != nil || got.Status != officialStatusOK || !got.HistoryEnd || len(got.Bars) != 120 || f.hitCount() != 1 {
			t.Fatalf("결과 = %s/%s end=%v bars=%d 요청 %d err=%v, want ok 이력끝 120봉 1요청", got.Status, got.Reason, got.HistoryEnd, len(got.Bars), f.hitCount(), err)
		}
	})
}

func TestOfficialDailyBarsKeepsAllFields(t *testing.T) {
	got := officialDailyBars([]officialDailyBar{{Timestamp: "2026-12-04T00:00:00.000+09:00", Open: "1", High: "2", Low: "0.5", Close: "1.5", Volume: "9"}})
	want := []DailyBar{{Timestamp: "2026-12-04T00:00:00.000+09:00", Open: "1", High: "2", Low: "0.5", Close: "1.5", Volume: "9"}}
	if len(got) != 1 || got[0] != want[0] {
		t.Fatalf("변환 = %+v, want %+v", got, want)
	}
}

// KR 정규장은 today.integrated.regularMarket, US 는 today.regularMarket 에 있음(OpenAPI KrMarketDay·UsMarketDay 스키마,
// internal/scheduler/calendar.go adaptCalendarDay 와 같은 갈래). 반대쪽 자리에 있는 창은 그 나라의 창이 아님.
const (
	officialCalendarKROpen = `{"previousBusinessDay":{"date":"2026-12-03"},
		"today":{"date":"2026-12-04","integrated":{"regularMarket":{"startTime":"2026-12-04T09:00:00+09:00","endTime":"2026-12-04T15:30:00+09:00"}}},
		"nextBusinessDay":{"date":"2026-12-07"}}`
	officialCalendarKRShifted = `{"previousBusinessDay":{"date":"2026-12-04"},
		"today":{"date":"2026-12-07","integrated":{"regularMarket":{"startTime":"2026-12-07T09:00:00+09:00","endTime":"2026-12-07T15:30:00+09:00"}}},
		"nextBusinessDay":{"date":"2026-12-08"}}`
	officialCalendarKRNull         = `{"previousBusinessDay":{"date":"2026-12-24"},"today":{"date":"2026-12-25","integrated":null},"nextBusinessDay":{"date":"2026-12-28"}}`
	officialCalendarKRTopLevelOnly = `{"today":{"date":"2026-12-03","regularMarket":{"startTime":"2026-12-03T09:00:00+09:00","endTime":"2026-12-03T15:30:00+09:00"}}}`
	officialCalendarUSOpen         = `{"previousBusinessDay":{"date":"2026-12-07"},
		"today":{"date":"2026-12-08","regularMarket":{"startTime":"2026-12-08T09:30:00-05:00","endTime":"2026-12-08T16:00:00-05:00"}},
		"nextBusinessDay":{"date":"2026-12-09"}}`
	officialCalendarUSIntegratedOnly = `{"today":{"date":"2026-12-09","integrated":{"regularMarket":{"startTime":"2026-12-09T09:30:00-05:00","endTime":"2026-12-09T16:00:00-05:00"}}}}`
	officialCalendarUSInverted       = `{"today":{"date":"2026-12-04","regularMarket":{"startTime":"2026-12-04T16:00:00-05:00","endTime":"2026-12-04T09:30:00-05:00"}}}`
	// 길이 0 창(끝 == 시작) — 뒤집힌 창과 같이 판정 불가.
	officialCalendarKRZero = `{"today":{"date":"2026-12-10","integrated":{"regularMarket":{"startTime":"2026-12-10T09:00:00+09:00","endTime":"2026-12-10T09:00:00+09:00"}}}}`
	officialCalendarUSZero = `{"today":{"date":"2026-12-10","regularMarket":{"startTime":"2026-12-10T09:30:00-05:00","endTime":"2026-12-10T09:30:00-05:00"}}}`
	// 창이 그 시장 현지 날짜 밖 — KR 은 다음 날 창, US 는 +09:00 표기로는 요청 날짜지만 ET 로는 전날 저녁에 시작함.
	officialCalendarKROffDate = `{"today":{"date":"2026-12-11","integrated":{"regularMarket":{"startTime":"2026-12-12T09:00:00+09:00","endTime":"2026-12-12T15:30:00+09:00"}}}}`
	officialCalendarUSOffDate = `{"today":{"date":"2026-12-11","regularMarket":{"startTime":"2026-12-11T09:30:00+09:00","endTime":"2026-12-11T16:00:00+09:00"}}}`
)

func TestOfficialCalendar(t *testing.T) {
	f := newOfficialFixture(t)
	f.calendar["KR|2026-12-04"] = officialCalendarKROpen
	f.calendar["KR|2026-12-05"] = officialCalendarKRShifted
	f.calendar["KR|2026-12-25"] = officialCalendarKRNull
	f.calendar["KR|2026-12-03"] = officialCalendarKRTopLevelOnly
	f.calendar["US|2026-12-08"] = officialCalendarUSOpen
	f.calendar["US|2026-12-09"] = officialCalendarUSIntegratedOnly
	f.calendar["US|2026-12-04"] = officialCalendarUSInverted
	f.calendar["KR|2026-12-10"] = officialCalendarKRZero
	f.calendar["US|2026-12-10"] = officialCalendarUSZero
	f.calendar["KR|2026-12-11"] = officialCalendarKROffDate
	f.calendar["US|2026-12-11"] = officialCalendarUSOffDate
	a, _ := officialTestAdapter(t, f, 20)
	ctx := context.Background()

	got, err := a.Calendar(ctx, "KR", "2026-12-04")
	if err != nil {
		t.Fatal(err)
	}
	want := officialSessionDay{Date: "2026-12-04", RegularStart: officialKR("2026-12-04", 9, 0), RegularEnd: officialKR("2026-12-04", 15, 30),
		PreviousBusinessDay: "2026-12-03", NextBusinessDay: "2026-12-07"}
	if got.Status != officialStatusOK || got.Day.Date != want.Date || !got.Day.RegularStart.Equal(want.RegularStart) ||
		!got.Day.RegularEnd.Equal(want.RegularEnd) || got.Day.PreviousBusinessDay != want.PreviousBusinessDay || got.Day.NextBusinessDay != want.NextBusinessDay {
		t.Fatalf("정상일 = %+v, want ok %+v", got, want)
	}
	us, err := a.Calendar(ctx, "US", "2026-12-08")
	if err != nil {
		t.Fatal(err)
	}
	et, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	if us.Status != officialStatusOK || !us.Day.RegularStart.Equal(time.Date(2026, 12, 8, 9, 30, 0, 0, et)) ||
		!us.Day.RegularEnd.Equal(time.Date(2026, 12, 8, 16, 0, 0, 0, et)) {
		t.Fatalf("US 정상일 = %+v, want ok 09:30~16:00 ET", us)
	}
	for _, tc := range []struct{ country, date, status, reason string }{
		{"KR", "2026-12-05", officialStatusClosed, officialReasonDateMismatch},
		{"KR", "2026-12-25", officialStatusUndecidable, officialReasonRegularMissing},
		{"KR", "2026-12-03", officialStatusUndecidable, officialReasonRegularMissing}, // KR 인데 US 자리에만 창 — 받아들이면 안 됨
		{"US", "2026-12-09", officialStatusUndecidable, officialReasonRegularMissing}, // US 인데 KR 자리에만 창
		{"US", "2026-12-04", officialStatusUndecidable, officialReasonRegularInvalid},
		{"KR", "2026-12-10", officialStatusUndecidable, officialReasonRegularInvalid}, // 길이 0 창
		{"US", "2026-12-10", officialStatusUndecidable, officialReasonRegularInvalid}, // 길이 0 창
		{"KR", "2026-12-11", officialStatusUndecidable, officialReasonRegularOffDate},
		{"US", "2026-12-11", officialStatusUndecidable, officialReasonRegularOffDate}, // KST 날짜로 보면 통과하는 창
	} {
		got, err := a.Calendar(ctx, tc.country, tc.date)
		if err != nil {
			t.Fatal(err)
		}
		if got.Status != tc.status || got.Reason != tc.reason || !got.Day.RegularStart.IsZero() {
			t.Fatalf("%s %s = %+v, want %s/%s 이고 기본 창으로 채우지 않음", tc.country, tc.date, got, tc.status, tc.reason)
		}
	}
	if _, err := a.Calendar(ctx, "JP", "2026-12-04"); err == nil {
		t.Fatal("모르는 나라를 받아들임")
	}
	if _, err := a.Calendar(ctx, "KR", "2026-12-4"); err == nil {
		t.Fatal("형식이 틀린 날짜를 받아들임")
	}
	if n := f.hitCount(); n != 11 || a.Attempts() != 11 {
		t.Fatalf("호출 서버 %d · 어댑터 %d, want 11·11(거절한 입력은 호출하지 않음)", n, a.Attempts())
	}
}

// 호출 상한: 상한에 닿은 뒤의 요청은 호출 없이 확인 불가(call_cap) — 0 이나 일부 봉으로 채우지 않음.
func TestOfficialCallCapIsExact(t *testing.T) {
	t.Run("실행 전체 상한", func(t *testing.T) {
		f := newOfficialFixture(t)
		f.calendar["KR|2026-12-04"] = officialCalendarKROpen
		f.series[officialStockKey("005930", "1m")] = officialMinuteSeries("KRW", officialKR("2026-12-04", 8, 0), officialKR("2026-12-04", 15, 32))
		f.series[officialStockKey("ONEQ", "1d")] = officialDailySeries("USD", time.Date(2025, 1, 1, 14, 0, 0, 0, officialTestKST), 300)
		a, _ := officialTestAdapter(t, f, 3)
		ctx := context.Background()
		cal, _ := a.Calendar(ctx, "KR", "2026-12-04")
		min1, _ := a.Minute(ctx, officialKRRequest("005930", 3))
		day, _ := a.Daily(ctx, officialDailyRequest{Market: "US", AsOf: officialTestAsOf, Symbol: "ONEQ", Want: 1, MaxPages: 1})
		cal2, _ := a.Calendar(ctx, "KR", "2026-12-04")
		if cal.Status != officialStatusOK || min1.Status != officialStatusOK {
			t.Fatalf("상한 안 호출 = %s, %s/%s, want ok", cal.Status, min1.Status, min1.Reason)
		}
		for name, st := range map[string][2]string{"daily": {day.Status, day.Reason}, "calendar": {cal2.Status, cal2.Reason}} {
			if st != [2]string{officialStatusUnconfirmed, officialReasonCallCap} {
				t.Fatalf("%s 상한 뒤 = %v, want unconfirmed/call_cap", name, st)
			}
		}
		if day.Bars != nil || !cal2.Day.RegularStart.IsZero() {
			t.Fatal("상한 뒤 결과에 값이 채워짐")
		}
		if n := f.hitCount(); n != 3 || a.Attempts() != 3 {
			t.Fatalf("호출 서버 %d · 어댑터 %d, want 정확히 3·3", n, a.Attempts())
		}
	})
	t.Run("쪽 사이에서 상한", func(t *testing.T) {
		f := newOfficialFixture(t)
		f.series[officialStockKey("005930", "1m")] = officialMinuteSeries("KRW", officialKR("2026-12-04", 8, 0), officialKR("2026-12-04", 15, 32))
		a, _ := officialTestAdapter(t, f, 1)
		got, _ := a.Minute(context.Background(), officialKRRequest("005930", 3))
		if got.Status != officialStatusUnconfirmed || got.Reason != officialReasonCallCap || got.Bars != nil || f.hitCount() != 1 {
			t.Fatalf("결과 = %s/%s bars=%d 요청 %d, want unconfirmed/call_cap 봉 없음 요청 1", got.Status, got.Reason, len(got.Bars), f.hitCount())
		}
	})
}

// 오류 문구: 공식 클라이언트 오류(본문을 싣는 APIError, URL 질의를 싣는 전송 오류)를 그대로 흘리지 않고 분류 코드만 남김.
func TestOfficialErrorsCarryNoBodyURLOrSecret(t *testing.T) {
	leakBody := `{"error":"` + officialTestLeak + ` symbol=005930&before=x"}`
	fails := map[string]func(w http.ResponseWriter, r *http.Request) bool{
		"400": func(w http.ResponseWriter, r *http.Request) bool { http.Error(w, leakBody, 400); return true },
		"429": func(w http.ResponseWriter, r *http.Request) bool { http.Error(w, leakBody, 429); return true },
		"500": func(w http.ResponseWriter, r *http.Request) bool { http.Error(w, leakBody, 500); return true },
		"transport": func(w http.ResponseWriter, r *http.Request) bool {
			conn, _, err := w.(http.Hijacker).Hijack()
			if err == nil {
				_ = conn.Close()
			}
			return true
		},
	}
	wantReason := map[string]string{"400": "official_api_400", "429": "official_rate_limited", "500": "official_server", "transport": "official_transport"}
	ctx := context.Background()
	entries := map[string]func(a *officialAdapter) (any, string, string){
		"minute-stock": func(a *officialAdapter) (any, string, string) {
			r, _ := a.Minute(ctx, officialKRRequest("005930", 3))
			return r, r.Status, r.Reason
		},
		"minute-index": func(a *officialAdapter) (any, string, string) {
			req := officialKRRequest("KOSPI", 3)
			req.Index = true
			r, _ := a.Minute(ctx, req)
			return r, r.Status, r.Reason
		},
		"daily-stock": func(a *officialAdapter) (any, string, string) {
			r, _ := a.Daily(ctx, officialDailyRequest{Market: "US", AsOf: officialTestAsOf, Symbol: "ONEQ", Want: 5, MaxPages: 2})
			return r, r.Status, r.Reason
		},
		"daily-index": func(a *officialAdapter) (any, string, string) {
			r, _ := a.Daily(ctx, officialDailyRequest{Index: true, Market: "KR", AsOf: officialTestAsOf, Symbol: "KOSPI", Want: 5, MaxPages: 2})
			return r, r.Status, r.Reason
		},
		"calendar": func(a *officialAdapter) (any, string, string) {
			r, _ := a.Calendar(ctx, "KR", "2026-12-04")
			return r, r.Status, r.Reason
		},
	}
	for fname, fail := range fails {
		for ename, entry := range entries {
			t.Run(fname+"/"+ename, func(t *testing.T) {
				f := newOfficialFixture(t)
				f.fail = fail
				a, _ := officialTestAdapter(t, f, 10)
				res, status, reason := entry(a)
				if status != officialStatusUnconfirmed || reason != wantReason[fname] {
					t.Fatalf("결과 = %s/%s, want %s/%s", status, reason, officialStatusUnconfirmed, wantReason[fname])
				}
				js, _ := json.Marshal(res)
				for _, text := range []string{fmt.Sprintf("%+v", res), string(js)} {
					for _, secret := range []string{officialTestLeak, officialTestToken, officialTestKey, officialTestSecret, "before=", "symbol=", "/api/", "127.0.0.1"} {
						if strings.Contains(text, secret) {
							t.Fatalf("어댑터 결과에 %q 가 실림: %s", secret, text)
						}
					}
				}
				if f.hitCount() != 1 {
					t.Fatalf("서버 요청 %d, want 1(재시도 없음)", f.hitCount())
				}
			})
		}
	}
}

// 원문 해석: 일봉·지수 봉은 AttemptTrace 본문을 다시 읽음 — 열쇠가 없거나 null 이 아닌 빈 커서면 판정 불가.
// 가격이 숫자이거나 result 가 없으면 공식 클라이언트의 해석이 먼저 실패함(official_server) — 어느 쪽이든 봉은 넘기지 않음
// (float 로 받아 문자열로 포맷한 값을 「원문」 이라 부르지 않음).
func TestOfficialRawPageRejectsNonStringValues(t *testing.T) {
	const ts = `"timestamp":"2026-12-04T00:00:00.000+09:00"`
	cases := []struct{ name, body, status, reason string }{
		{"숫자 가격", `{"result":{"candles":[{` + ts + `,"openPrice":1,"highPrice":"2","lowPrice":"1","closePrice":"1.5","volume":"9"}],"nextBefore":null}}`,
			officialStatusUnconfirmed, "official_server"},
		{"거래량 없음", `{"result":{"candles":[{` + ts + `,"openPrice":"1","highPrice":"2","lowPrice":"1","closePrice":"1.5"}],"nextBefore":null}}`,
			officialStatusUndecidable, officialReasonBadPage},
		{"빈 거래량", `{"result":{"candles":[{` + ts + `,"openPrice":"1","highPrice":"2","lowPrice":"1","closePrice":"1.5","volume":""}],"nextBefore":null}}`,
			officialStatusUndecidable, officialReasonBadPage},
		{"빈 커서", `{"result":{"candles":[{` + ts + `,"openPrice":"1","highPrice":"2","lowPrice":"1","closePrice":"1.5","volume":"9"}],"nextBefore":""}}`,
			officialStatusUndecidable, officialReasonBadPage},
		{"result 없음", `{"candles":[]}`, officialStatusUnconfirmed, "official_server"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newOfficialFixture(t)
			f.fail = func(w http.ResponseWriter, r *http.Request) bool { _, _ = w.Write([]byte(tc.body)); return true }
			a, _ := officialTestAdapter(t, f, 10)
			got, err := a.Daily(context.Background(), officialDailyRequest{Index: true, Market: "KR", AsOf: officialTestAsOf, Symbol: "KOSPI", Want: 5, MaxPages: 2})
			if err != nil {
				t.Fatal(err)
			}
			if got.Status != tc.status || got.Reason != tc.reason || got.Bars != nil {
				t.Fatalf("결과 = %+v, want %s/%s 봉 없음", got, tc.status, tc.reason)
			}
		})
	}
}

// 생성 경계: --config-dir 없음 · 토큰 캐시 없음 · 자격 없음은 거부(실호출 0 — 거부는 클라이언트 생성 전).
func TestOfficialOpenRefuses(t *testing.T) {
	if c, err := officialOpen(""); err == nil || c != nil {
		t.Fatalf("빈 --config-dir 를 받아들임: %v", err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "openapi-credentials.json"), []byte(`{"apiKey":"k","secretKey":"s"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if c, err := officialOpen(dir); err == nil || c != nil {
		t.Fatalf("토큰 캐시 없는 디렉터리를 받아들임: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "openapi-token.json")); !os.IsNotExist(err) {
		t.Fatalf("거부 경로가 토큰 캐시를 만듦: %v", err)
	}
	noCreds := t.TempDir()
	if err := os.WriteFile(filepath.Join(noCreds, "openapi-token.json"), []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if c, err := officialOpen(noCreds); err == nil || c != nil {
		t.Fatalf("자격 파일 없는 디렉터리를 받아들임: %v", err)
	}
	// 환경변수 키는 무시함 — 엔진 키가 환경에 있어도 이 도구의 캐시에 섞이지 않아야 함(LoadCredentials 는 환경을 먼저 봄).
	t.Setenv("TOSSCTL_OPENAPI_KEY", "env-k")
	t.Setenv("TOSSCTL_OPENAPI_SECRET", "env-s")
	if c, err := officialOpen(noCreds); err == nil || c != nil {
		t.Fatalf("자격 파일이 없는데 환경변수 키로 열림: %v", err)
	}
}
