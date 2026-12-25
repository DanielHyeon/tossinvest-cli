package main

// run_cmd_test.go 는 W1 배선(design D12, tasks 3.10 · 3.10.1 · 3.11)의 시험임: 응답 기록 전송 · 후보군 · 공급자 · run 명령 끝까지.
// 실호출 0: 공식 API 는 httptest 서버(official_test.go 의 fixture)이고, 설정 · 캐시 · 홈은 전부 t.TempDir() 로 옮김.
// run 끝까지 시험은 실제 *official.Client 를 officialTrapReader(주문 메서드 계수기, safety_official_test.go)로 감싸 명령을 돌림.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/official"
)

// ---------- 응답 기록 전송 ----------

// TestSourceRecorderHashesReceivedBodyOnAllowListOnly 는 기록 전송의 계약을 고정함: 허용 목록 GET 2xx 만 기록하고 해시는 받은 본문 바이트의 것,
// 본문은 호출자에게 그대로, 토큰 발급은 보내되 기록 안 함, 그 밖 경로는 서버에 닿기 전에 거절, 실패 응답 · 전송 오류는 기록 없음.
func TestSourceRecorderHashesReceivedBodyOnAllowListOnly(t *testing.T) {
	var hits []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits = append(hits, r.Method+" "+r.URL.Path)
		if r.URL.Path == "/api/v1/prices" {
			http.Error(w, "boom", http.StatusInternalServerError)
			return
		}
		_, _ = io.WriteString(w, "body:"+r.URL.Path)
	}))
	defer srv.Close()
	at := time.Date(2026, 12, 4, 6, 45, 0, 0, time.UTC)
	origin, _ := url.Parse(srv.URL) // 허용 기준 주소 = 이 시험의 로컬 서버(외부 리뷰 5번 — 기준 주소 없는 기록 전송은 전부 거절하므로 직접 만든 기록 전송도 줌)
	rec := &sourceRecorder{base: srv.Client().Transport, now: func() time.Time { return at }, origin: origin}
	hc := &http.Client{Transport: rec}
	get := func(path string) (string, error) {
		resp, err := hc.Get(srv.URL + path)
		if err != nil {
			return "", err
		}
		defer resp.Body.Close()
		b, err := io.ReadAll(resp.Body)
		return string(b), err
	}
	sha := func(s string) string { x := sha256.Sum256([]byte(s)); return hex.EncodeToString(x[:]) }

	body, err := get("/api/v1/candles?symbol=SECRETQUERY&interval=1m")
	if err != nil || body != "body:/api/v1/candles" {
		t.Fatalf("candles body %q err %v — 기록 전송이 본문을 바꿈", body, err)
	}
	if _, err := get("/api/v1/market-indicators/KOSPI/candles?interval=1d"); err != nil {
		t.Fatal(err)
	}
	if _, err := get("/api/v1/market-calendar/US?date=2026-12-04"); err != nil {
		t.Fatal(err)
	}
	if _, err := get("/api/v1/prices?symbols=AAA"); err != nil { // 500 — 응답은 받지만 입력이 아니므로 기록 안 함
		t.Fatal(err)
	}
	resp, err := hc.Post(srv.URL+officialTokenPath, "application/json", strings.NewReader(`{}`))
	if err != nil {
		t.Fatalf("토큰 발급 경로를 막음: %v", err)
	}
	resp.Body.Close()
	before := len(hits)
	for _, p := range []string{"/api/v1/accounts", "/api/v1/orders", "/api/v1/market-calendar/JP", "/api/v1/market-indicators/KOSPI/x/candles"} {
		if _, err := get(p); err == nil {
			t.Errorf("허용 목록 밖 GET %s 를 보냄", p)
		}
	}
	if resp, err := hc.Post(srv.URL+"/api/v1/candles", "application/json", strings.NewReader(`{}`)); err == nil {
		resp.Body.Close()
		t.Error("허용 목록 경로라도 GET 이 아닌 요청(토큰 발급 밖)을 보냄")
	}
	if len(hits) != before {
		t.Errorf("거절한 요청이 서버에 닿음: %v", hits[before:])
	}
	got := rec.take()
	want := []SourceRecord{
		{Endpoint: "official/candles", FetchedAt: "2026-12-04T06:45:00Z", SHA256: sha("body:/api/v1/candles")},
		{Endpoint: "official/market-indicator-candles", FetchedAt: "2026-12-04T06:45:00Z", SHA256: sha("body:/api/v1/market-indicators/KOSPI/candles")},
		{Endpoint: "official/market-calendar", FetchedAt: "2026-12-04T06:45:00Z", SHA256: sha("body:/api/v1/market-calendar/US")},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("기록 = %+v\nwant %+v", got, want)
	}
	for _, r := range got {
		if err := checkStageInput(StageInput{Stage: stageSignals, Day: DayInput{Market: MarketKR, Date: "2026-12-04"}, Sources: []SourceRecord{r}}, MarketKR, "2026-12-04", stageSignals); err != nil {
			t.Errorf("기록 %q 이 상태 입력 검사를 못 넘음: %v", r.Endpoint, err)
		}
	}
	if len(rec.take()) != 0 {
		t.Error("take 뒤에 기록이 남음")
	}
	// 전송 오류(서버 닫힘)는 기록 없음.
	srv.Close()
	if _, err := get("/api/v1/candles"); err == nil {
		t.Fatal("닫힌 서버에서 성공")
	}
	if n := len(rec.take()); n != 0 {
		t.Errorf("전송 오류에 기록 %d 건 — 받지 못한 응답의 해시를 남김", n)
	}
}

// ---------- 시험 세계 ----------

const runTestContact = "contactMarker-v2Ww@example.invalid"

// runTestKR · runTestUS 는 후보군 fixture 임: 종목 → (발행주식수 원문, 현재가 원문). 값이 ""이면 그 행을 응답에서 뺌.
// KR: 000010 순위값 1000 · 000020 발행주식수 "0"(결측) · 000030 순위값 1500 · 000040 현재가 없음 → 후보군 [000030, 000010].
var (
	runTestKR = map[string][2]string{"000010": {"100", "10"}, "000020": {"0", "99"}, "000030": {"50", "30"}, "000040": {"70", ""}}
	runTestUS = map[string][2]string{"AAA": {"1000", "5.5"}, "BBB": {"10", "100"}, "BND": {"0", "100"}}
	// runTestListings 는 시장 목록별 종목임.
	runTestListings = map[string][]string{"KOSPI": {"000010", "000020", "000030", "000040"}, "NYSE": {"AAA"}, "NASDAQ": {"BBB", "BND"}}
)

// runCalendarJSON 은 그날 정규장 창을 담은 달력 응답(result)임 — KR 09:00~15:30 KST(integrated 아래), US 09:30~16:00 ET.
// 직전 · 다음 영업일은 이 시험 세계의 거래일 목록(달력의 모든 날 — runFirstDaily 주석의 「하루 간격(주말 포함)」)에서 냄:
// 공식 명세는 KR · US 둘 다 previousBusinessDay · nextBusinessDay 를 필수 칸으로 둠(docs/migration/openapi.latest.json, r1i).
// 지수 봉에서 내지 않음 — 지수 봉을 뺀 구멍 시험에서 달력(거래일)과 지수 봉이 갈려야 함.
func runCalendarJSON(m Market, day string) string {
	return calendarJSON(m, day, calendarDayShift(day, -1), calendarDayShift(day, 1))
}

// calendarDayShift 는 day 에서 n 일 옮긴 달력 날짜임(시험 세계의 거래일 목록 = 모든 날).
func calendarDayShift(day string, n int) string {
	d, err := time.Parse("2006-01-02", day)
	if err != nil {
		return ""
	}
	return d.AddDate(0, 0, n).Format("2006-01-02")
}

// calendarJSON 은 달력 응답(result)임 — 직전 · 다음 영업일이 "" 이면 그 칸을 뺌(명세와 다른 응답을 일부러 만드는 시험용).
func calendarJSON(m Market, day, prev, next string) string {
	var today string
	if m == MarketKR {
		today = fmt.Sprintf(`{"date":%q,"integrated":{"regularMarket":{"startTime":"%sT09:00:00+09:00","endTime":"%sT15:30:00+09:00"}}}`, day, day, day)
	} else {
		d, _ := time.ParseInLocation("2006-01-02", day, officialTestET)
		off := d.Add(12 * time.Hour).Format("-07:00")
		today = fmt.Sprintf(`{"date":%q,"regularMarket":{"startTime":"%sT09:30:00%s","endTime":"%sT16:00:00%s"}}`, day, day, off, day, off)
	}
	b := `{"today":` + today
	if prev != "" {
		b += fmt.Sprintf(`,"previousBusinessDay":{"date":%q}`, prev)
	}
	if next != "" {
		b += fmt.Sprintf(`,"nextBusinessDay":{"date":%q}`, next)
	}
	return b + "}"
}

// weekdayCalendarJSON 은 평일만 영업일인 달력 응답임(직전 · 다음 영업일 = 앞 · 뒤 평일) — 시험 세계의 옛 날짜(oldCalendar)용(r1j 창 확인).
// 시험 지수 봉은 모든 날(주말 포함) 또는 평일에 있으므로 평일 사슬은 봉 없는 영업일(구멍)을 만들지 않음.
func weekdayCalendarJSON(m Market, day string) string {
	step := func(d string, n int) string {
		for d = calendarDayShift(d, n); ; d = calendarDayShift(d, n) {
			if t, _ := time.Parse("2006-01-02", d); t.Weekday() != time.Saturday && t.Weekday() != time.Sunday {
				return d
			}
		}
	}
	return calendarJSON(m, day, step(day, -1), step(day, 1))
}

// calendarFromList 는 거래일 목록 all(오름차순)로 답하는 달력 응답 생성기임(옛 날짜용 oldCalendarJSON — 평일과 다른 휴장 규칙의 세계).
// 직전 영업일 = all 에서 그날보다 앞선 가장 늦은 날, 다음 영업일 = 그날이 all 에 있으면 다음 날(없으면 칸 없음).
func calendarFromList(all []string) func(Market, string) string {
	return func(m Market, day string) string {
		i, found := slices.BinarySearch(all, day)
		prev, next := "", ""
		if i > 0 {
			prev = all[i-1]
		}
		if found && i+1 < len(all) {
			next = all[i+1]
		}
		return calendarJSON(m, day, prev, next)
	}
}

// calendarsFrom 은 평일 거래일 목록 all(오름차순)을 쓰는 시험 세계에서, newRunWorld 가 넣은 m 달력(달력 날짜 하루 전 · 뒤)을
// 그 목록의 이웃으로 다시 냄 — 직전 영업일 = all 의 앞 날, 다음 영업일 = all 의 뒤 날(끝 날이면 다음 평일). 달력이 없는 날 · all 의 첫 날은 건드리지 않음.
func (w *runWorld) calendarsFrom(m Market, all []string) {
	for i := 1; i < len(all); i++ {
		d := all[i]
		if _, ok := w.f.calendar[string(m)+"|"+d]; !ok {
			continue
		}
		next := calendarDayShift(d, 1)
		if i+1 < len(all) {
			next = all[i+1]
		} else {
			for wd, _ := time.Parse("2006-01-02", next); wd.Weekday() == time.Saturday || wd.Weekday() == time.Sunday; wd, _ = time.Parse("2006-01-02", next) {
				next = calendarDayShift(next, 1)
			}
		}
		w.f.calendar[string(m)+"|"+d] = calendarJSON(m, d, all[i-1], next)
	}
}

// runMinutes 는 여러 날의 정규장 1분봉을 한 이력으로 이음(KR 08:59~15:32 KST, US 09:29~16:00 ET).
func runMinutes(m Market, currency string, days []string) *officialSeries {
	s := &officialSeries{currency: currency}
	for _, d := range days {
		if m == MarketKR {
			s.bars = append(s.bars, officialMinuteSeries(currency, officialKR(d, 8, 59), officialKR(d, 15, 32)).bars...)
		} else {
			s.bars = append(s.bars, officialMinuteSeries(currency, officialUS(d, 9, 29), officialUS(d, 16, 0)).bars...)
		}
	}
	return s
}

type runWorld struct {
	f         *officialFixture
	configDir string
	state     string
	trap      *officialTrapReader
	opened    int
	at        time.Time // 주입 시계
	tokenCode int       // 0 이 아니면 토큰 교환 POST 에 이 상태로 답함(fixture 는 GET 아닌 요청을 405 로 거절하므로 여기서 가로챔)
	disc      *discMem  // 공시 가짜 전송(실호출 0) — 기본은 모든 요청 404
	discCache string    // --disclosure-cache(상태 디렉터리 밖)
	discCap   string    // --max-dart-calls · --max-edgar-calls 값
	discOpens int       // 공시 세션을 연 횟수
}

// runRoundTrip 은 함수를 전송으로 씀(시험 전용).
type runRoundTrip func(*http.Request) (*http.Response, error)

func (f runRoundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// runFirstDaily 는 일봉 fixture 의 첫 봉(2025-01-01 14:00 KST — ET 로도 같은 날짜)임. 하루 간격(주말 포함 — 달력 스텁의 직전 · 다음 영업일도 하루 간격, runCalendarJSON).
var runFirstDaily = time.Date(2025, 1, 1, 14, 0, 0, 0, officialTestKST)

// newRunWorld 는 로컬 공식 API · 키 디렉터리 · 상태 루트 · 주입 의존(runDeps)을 만듦. days 는 달력 · 1분봉을 줄 날짜.
func newRunWorld(t *testing.T, days []string) *runWorld {
	t.Helper()
	// 엔진 기본 디렉터리 계산(officialOpen)과 홈을 임시 디렉터리로 — 실제 ~/.config · ~/.cache 를 읽거나 쓰지 않음.
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	w := &runWorld{f: newOfficialFixture(t), configDir: t.TempDir(), state: filepath.Join(t.TempDir(), "state"),
		disc: &discMem{}, discCache: filepath.Join(t.TempDir(), "disc-cache"), discCap: "2000"}
	f := w.f
	f.series[officialIndexKey("KOSPI", "1d")] = officialDailySeries("", runFirstDaily, 320)
	f.series[officialStockKey("ONEQ", "1d")] = officialDailySeries("USD", runFirstDaily, 320)
	for sym := range runTestKR {
		f.series[officialStockKey(sym, "1d")] = officialDailySeries("KRW", runFirstDaily, 320)
		f.series[officialStockKey(sym, "1m")] = runMinutes(MarketKR, "KRW", days)
	}
	for sym := range runTestUS {
		f.series[officialStockKey(sym, "1d")] = officialDailySeries("USD", runFirstDaily, 320)
	}
	f.series[officialIndexKey("KOSPI", "1m")] = runMinutes(MarketKR, "", days)
	f.series[officialStockKey("QQQ", "1m")] = runMinutes(MarketUS, "USD", days) // US 갭 프록시(D10 180) — ONEQ 는 일봉만
	for _, d := range days {
		f.calendar["KR|"+d] = runCalendarJSON(MarketKR, d)
		f.calendar["US|"+d] = runCalendarJSON(MarketUS, d)
	}
	if len(days) > 0 { // 첫 날보다 앞선 날은 평일 달력(r1j 창 확인이 창 끝까지 걸음) — 첫 날 이후의 표에 없는 날은 지금처럼 404
		f.oldCalendar = map[string]string{"KR": days[0], "US": days[0]}
	}
	table := func(sym string) ([2]string, bool) {
		if v, ok := runTestKR[sym]; ok {
			return v, true
		}
		v, ok := runTestUS[sym]
		return v, ok
	}
	f.routes["/api/v1/stocks/all"] = func(q url.Values) string {
		if q.Get("securityType") != "STOCK" || q.Get("commonShare") != "true" {
			t.Errorf("종목 목록 질의 %v — securityType=STOCK · commonShare=true 가 아님", q)
		}
		var rows []map[string]any
		for _, s := range runTestListings[q.Get("market")] {
			rows = append(rows, map[string]any{"symbol": s, "name": "n" + s, "securityType": "STOCK", "isCommonShare": true, "isinCode": "X" + s})
		}
		b, _ := json.Marshal(rows)
		return string(b)
	}
	// 상세 · 현재가는 요청 순서를 뒤집어 돌려줌 — 위치로 맞추면 다른 종목 값이 붙음.
	f.routes["/api/v1/stocks"] = func(q url.Values) string {
		syms := strings.Split(q.Get("symbols"), ",")
		rows := []map[string]any{}
		for i := len(syms) - 1; i >= 0; i-- {
			if v, ok := table(syms[i]); ok {
				rows = append(rows, map[string]any{"symbol": syms[i], "name": "n", "market": "M", "currency": "C", "status": "ACTIVE",
					"securityType": "STOCK", "isCommonShare": true, "sharesOutstanding": v[0]})
			}
		}
		b, _ := json.Marshal(rows)
		return string(b)
	}
	f.routes["/api/v1/prices"] = func(q url.Values) string {
		syms := strings.Split(q.Get("symbols"), ",")
		rows := []map[string]any{}
		for i := len(syms) - 1; i >= 0; i-- {
			if v, ok := table(syms[i]); ok && v[1] != "" {
				rows = append(rows, map[string]any{"symbol": syms[i], "lastPrice": v[1], "currency": "C", "timestamp": "2025-10-27T15:30:00+09:00"})
			}
		}
		b, _ := json.Marshal(rows)
		return string(b)
	}
	cache, _ := json.Marshal(map[string]any{"access_token": officialTestToken, "expires_at": time.Now().Add(24 * time.Hour)})
	for name, body := range map[string]string{
		"openapi-credentials.json": fmt.Sprintf(`{"apiKey":%q,"secretKey":%q}`, officialTestKey, officialTestSecret),
		"openapi-token.json":       string(cache),
		"edgar-contact":            runTestContact, // run 이 읽지 않아야 하는 연락처 — 새면 아래 비밀 검사가 잡음
	} {
		if err := os.WriteFile(filepath.Join(w.configDir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	saved := runDeps
	t.Cleanup(func() { runDeps = saved })
	runDeps.now = func() time.Time { return w.at }
	runDeps.discOpen = func(m Market, cacheDir string, maxCalls int, now func() time.Time) (*discSession, error) {
		w.discOpens++
		s, err := openDiscSession(m, cacheDir, maxCalls, fakeDartKey, fakeEdgarContact, w.disc, now)
		if err == nil {
			s.c.sleep = func(time.Duration) {}
		}
		return s, err
	}
	runDeps.disc = discLanes{a: true, b: true} // 공시 조립을 끼운 것으로 둠(채우지 않음 — 후보는 input_missing 보류) — 미배선 거부는 TestRunRefusesWithoutDisclosureAssembler
	runDeps.open = func(configDir string, rec *sourceRecorder) (officialReader, error) {
		w.opened++
		base := f.srv.Client().Transport
		tr := runRoundTrip(func(r *http.Request) (*http.Response, error) {
			if w.tokenCode != 0 && r.Method == http.MethodPost && r.URL.Path == officialTokenPath {
				return &http.Response{StatusCode: w.tokenCode, Body: io.NopCloser(strings.NewReader(`{}`)), Header: http.Header{}, Request: r}, nil
			}
			return base.RoundTrip(r)
		})
		c, err := openRecordedOfficial(configDir, rec, tr, official.WithBaseURL(f.srv.URL))
		if err != nil {
			return nil, err
		}
		w.trap = &officialTrapReader{c: c}
		return w.trap, nil
	}
	return w
}

// run 은 주입 시계 at 으로 run 명령을 돌림.
func (w *runWorld) run(t *testing.T, at time.Time, args ...string) (int, string, string) {
	t.Helper()
	w.at = at
	var out, errb bytes.Buffer
	full := append([]string{"run", "--config-dir", w.configDir, "--state", w.state, "--max-calls", "5000"}, w.discArgs(args)...)
	rc := cli(full, &out, &errb)
	return rc, out.String(), errb.String()
}

// discArgs 는 공시 인자(캐시 디렉터리 · 그 시장의 공시 상한)를 더함 — 시험이 이미 준 인자는 그대로 둠.
// KR 체결 회차에는 더하지 않음(공시를 부르지 않아 공시 인자를 받지 않음 — D10 71).
func (w *runWorld) discArgs(args []string) []string {
	out := slices.Clone(args)
	if i, j := slices.Index(args, "--market"), slices.Index(args, "--stage"); i >= 0 && j >= 0 && i+1 < len(args) && j+1 < len(args) && args[i+1] == "KR" && args[j+1] == StageFills {
		return out
	}
	if !slices.Contains(args, "--disclosure-cache") {
		out = append(out, "--disclosure-cache", w.discCache)
	}
	if i := slices.Index(args, "--market"); i >= 0 && i+1 < len(args) {
		if a, ok := discCapArg[Market(args[i+1])]; ok && !slices.Contains(args, a) {
			out = append(out, a, w.discCap)
		}
	}
	return out
}

func (w *runWorld) stageInput(t *testing.T, m Market, day, stage string) StageInput {
	t.Helper()
	b, err := os.ReadFile(stagePath(w.state, m, day, stage, "inputs.json"))
	if err != nil {
		t.Fatal(err)
	}
	var in StageInput
	if err := json.Unmarshal(b, &in); err != nil {
		t.Fatal(err)
	}
	return in
}

// hitCount 는 경로 · 질의 조건에 맞는 서버 요청 수임.
func (w *runWorld) hitCount(match func(u *url.URL) bool) int {
	w.f.mu.Lock()
	defer w.f.mu.Unlock()
	n := 0
	for _, u := range w.f.hits {
		if match(u) {
			n++
		}
	}
	return n
}

func atKST(day string, hh, mm int) time.Time { return officialKR(day, hh, mm) }

// lateRec 은 day 의 두 시각 하한(체결 · KR 신호)이 다 지난 시계(day 23:00 KST)를 단 응답 기록기임 — 공급자를 직접 부르는 시험용.
func lateRec(day string) *sourceRecorder {
	return &sourceRecorder{now: func() time.Time { return atKST(day, 23, 0) }}
}

// ---------- 후보군 ----------

func TestUniverseKeysRowsBySymbolAndExcludesMissing(t *testing.T) {
	w := newRunWorld(t, nil)
	a, _ := officialTestAdapter(t, w.f, 100)
	u, missing, err := a.buildUniverse(context.Background(), MarketKR, "2025-10-27")
	if err != nil {
		t.Fatal(err)
	}
	wantMembers := []UniverseMember{{"000030", "50"}, {"000010", "100"}}
	if u.Status != universeStatusOK || !reflect.DeepEqual(u.Members, wantMembers) {
		t.Fatalf("후보군 %+v, want %+v — 응답 행을 Symbol 이 아니라 위치로 맞췄거나 순위가 틀림", u.Members, wantMembers)
	}
	if !reflect.DeepEqual(missing, []string{"000020"}) {
		t.Errorf("발행주식수 결측 %v, want [000020] (0 은 결측, 후보군에서 뺌)", missing)
	}
	if !reflect.DeepEqual(u.PriceUnconfirmed, []string{"000040"}) || len(u.DetailsUnconfirmed) != 0 {
		t.Errorf("현재가 확인 불가 %v · 상세 확인 불가 %v, want [000040] · []", u.PriceUnconfirmed, u.DetailsUnconfirmed)
	}
	if u.Listed != 4 || u.Basis != universeBasis || u.Built != "2025-10-27" {
		t.Errorf("기록 머리 %+v", u)
	}
	// US 는 NYSE · NASDAQ 두 목록을 합침.
	us, usMissing, err := a.buildUniverse(context.Background(), MarketUS, "2025-10-27")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(us.Members, []UniverseMember{{"AAA", "1000"}, {"BBB", "10"}}) || !reflect.DeepEqual(usMissing, []string{"BND"}) || us.Listed != 3 {
		t.Errorf("US 후보군 %+v 결측 %v", us, usMissing)
	}
}

// TestUniverseTopNBatchesAndDuplicates 는 상위 N 자르기 · 200 종목 묶음 · 같은 종목 두 행 · 목록 실패를 고정함.
func TestUniverseTopNBatchesAndDuplicates(t *testing.T) {
	w := newRunWorld(t, nil)
	var listing []string
	for i := 0; i < 201; i++ {
		listing = append(listing, fmt.Sprintf("1%05d", i))
	}
	runTestListings["KOSPI"] = listing
	t.Cleanup(func() { runTestListings["KOSPI"] = []string{"000010", "000020", "000030", "000040"} })
	var sizes []int
	w.f.routes["/api/v1/stocks"] = func(q url.Values) string {
		syms := strings.Split(q.Get("symbols"), ",")
		sizes = append(sizes, len(syms))
		rows := []map[string]any{}
		for _, s := range syms {
			row := map[string]any{"symbol": s, "name": "n", "market": "M", "currency": "C", "status": "ACTIVE", "securityType": "STOCK", "isCommonShare": true, "sharesOutstanding": "1"}
			rows = append(rows, row)
			if s == "100005" { // 같은 종목 두 행 — 고르지 않고 확인 불가
				rows = append(rows, row)
			}
		}
		b, _ := json.Marshal(rows)
		return string(b)
	}
	w.f.routes["/api/v1/prices"] = func(q url.Values) string {
		syms := strings.Split(q.Get("symbols"), ",")
		sizes = append(sizes, len(syms))
		rows := []map[string]any{}
		for _, s := range syms {
			var n int
			fmt.Sscanf(s, "1%05d", &n)
			rows = append(rows, map[string]any{"symbol": s, "lastPrice": fmt.Sprint(n + 1), "currency": "C", "timestamp": ""})
		}
		b, _ := json.Marshal(rows)
		return string(b)
	}
	a, _ := officialTestAdapter(t, w.f, 100)
	u, _, err := a.buildUniverse(context.Background(), MarketKR, "2025-10-27")
	if err != nil {
		t.Fatal(err)
	}
	// 201 중 100005 는 상세 두 행 → 확인 불가, 남은 200 이 전부 상위 200 안. 순위 1위는 가장 큰 값(100200).
	if len(u.Members) != 200 || u.Members[0].Symbol != "100200" || !reflect.DeepEqual(u.DetailsUnconfirmed, []string{"100005"}) {
		t.Fatalf("상위 200 %d 첫 %v 상세 확인 불가 %v", len(u.Members), u.Members[0], u.DetailsUnconfirmed)
	}
	if !reflect.DeepEqual(sizes, []int{200, 1, 200}) {
		t.Errorf("묶음 크기 %v, want 상세 200·1 · 현재가 200(확인 불가 1 제외)", sizes)
	}
	// 하나 더 늘려 202 개 → 상위 200 자르기가 가장 작은 값을 뺌.
	runTestListings["KOSPI"] = append(listing, "100201")
	sizes = nil
	u, _, err = a.buildUniverse(context.Background(), MarketKR, "2025-10-27")
	if err != nil {
		t.Fatal(err)
	}
	if len(u.Members) != 200 || slices.ContainsFunc(u.Members, func(m UniverseMember) bool { return m.Symbol == "100000" }) {
		t.Errorf("상위 200 자르기: %d 개, 가장 작은 100000 포함 여부 확인 필요", len(u.Members))
	}
	// 목록 하나 실패 → 후보군 전체 확인 불가(후보 0).
	w.f.fail = func(rw http.ResponseWriter, r *http.Request) bool {
		if r.URL.Path == "/api/v1/stocks/all" && r.URL.Query().Get("market") == "NASDAQ" {
			http.Error(rw, "x", http.StatusInternalServerError)
			return true
		}
		return false
	}
	us, _, err := a.buildUniverse(context.Background(), MarketUS, "2025-10-27")
	if err != nil || us.Status != universeStatusUnconfirmed || len(us.Members) != 0 || !strings.HasPrefix(us.Reason, "NASDAQ:") {
		t.Errorf("목록 실패 후보군 %+v err %v, want unconfirmed · 후보 0", us, err)
	}
}

// TestUniverseMarketCapIsExactDecimal 은 market_cap 재계산이 float 를 거치지 않음을 고정함(0.1 × 3 = 0.3 정확히).
func TestUniverseMarketCapIsExactDecimal(t *testing.T) {
	for _, c := range []struct{ close, shares, want string }{
		{"0.1", "3", "0.3"},
		{"70123.45", "5969782550", "418621748155797.50"},
		{"1050", "100", "105000"},
		{"10.25", "0.5", "5.125"},
	} {
		got, err := universeMarketCap(c.close, c.shares)
		if err != nil || got != c.want {
			t.Errorf("universeMarketCap(%s, %s) = %q, %v; want %q", c.close, c.shares, got, err, c.want)
		}
	}
	for _, bad := range [][2]string{{"0", "3"}, {"1e3", "3"}, {"1", "-3"}} {
		if _, err := universeMarketCap(bad[0], bad[1]); err == nil {
			t.Errorf("universeMarketCap(%v) 를 받음", bad)
		}
	}
}

// ---------- 공급자 ----------

// TestSupplierTradingDaysAndCalendar 는 거래일 목록(지수 봉 날짜 < D + 달력이 확인한 D)과 실패 처리를 고정함.
func TestSupplierTradingDaysAndCalendar(t *testing.T) {
	day := "2025-10-27"
	w := newRunWorld(t, []string{day})
	w.f.oldCalendar = nil // 이 시험은 표에 없는 옛 날짜(2025-10-26)가 404 여야 함(r1j 옛 날짜 달력을 끔)
	a, _ := officialTestAdapter(t, w.f, 100)
	ctx := context.Background()
	s, err := newOfficialSupplier(ctx, a, lateRec(day), MarketKR, w.state, day, verifiedMarket{})
	if err != nil {
		t.Fatal(err)
	}
	// 지수 일봉은 2025-01-01 부터 매일 — D 이하 250봉이면 첫 날은 D − 249 일.
	if n := len(s.days); n != 250 || s.days[n-1] != day || s.days[0] != "2025-02-20" {
		t.Fatalf("거래일 %d 개 [%s .. %s]", n, s.days[0], s.days[len(s.days)-1])
	}
	if c := s.cals[day]; c == nil || *c != (SessionDay{Market: MarketKR, Day: day, Open: "09:00", Close: "15:30"}) {
		t.Errorf("KR 달력 입력 %+v", c)
	}
	if got := s.lastLabel(day); !got.Equal(officialKR(day, 15, 31)) {
		t.Errorf("KR 마지막 이름표 %s, want 15:31(종가 동시호가 봉)", got)
	}
	// 지난 날 입력에는 그날 뒤 거래일 · 지수 봉이 없음.
	in, err := s.supply(NewLedger(), "2025-10-20", stageSignals)
	if err != nil {
		t.Fatal(err)
	}
	if last := in.Day.TradingDays[len(in.Day.TradingDays)-1]; last != "2025-10-20" {
		t.Errorf("지난 날 거래일 목록 끝 %s", last)
	}
	if last := in.Day.IndexDaily[len(in.Day.IndexDaily)-1].Timestamp; !strings.HasPrefix(last, "2025-10-20") {
		t.Errorf("지난 날 지수 봉 끝 %s — 미래 봉이 섞임", last)
	}
	// US 달력은 ET 로 옮김.
	us, err := newOfficialSupplier(ctx, a, lateRec(day), MarketUS, w.state, day, verifiedMarket{})
	if err != nil {
		t.Fatal(err)
	}
	if c := us.cals[day]; c == nil || c.Open != "09:30" || c.Close != "16:00" {
		t.Errorf("US 달력 입력 %+v", c)
	}
	// 실패: 달력 없음(404) · 휴장(today 가 다른 날) · 지수 일봉 없음 — 셋 다 오류(아무것도 안 씀).
	w.f.calendar["KR|2025-10-28"] = runCalendarJSON(MarketKR, "2025-10-29")
	delete(w.f.series, officialStockKey("ONEQ", "1d"))
	for _, c := range []struct {
		m        Market
		day, msg string
	}{{MarketKR, "2025-10-26", "undecidable"}, {MarketKR, "2025-10-28", "not a trading day"}, {MarketUS, day, "index daily"}} {
		if _, err := newOfficialSupplier(ctx, a, lateRec(c.day), c.m, w.state, c.day, verifiedMarket{}); err == nil || !strings.Contains(err.Error(), c.msg) {
			t.Errorf("%s %s: err %v, want %q", c.m, c.day, err, c.msg)
		}
	}
}

// TestSupplierFetchesHeldAndPendingSymbols 는 직전 원장의 보유 · 대기 종목(그 시장만)이 1분봉 · 일봉 대상이 되고,
// 1분봉은 그 종목과 지수만 받음을 고정함(design D3 — 후보 전체 1분봉을 받지 않음).
func TestSupplierFetchesHeldAndPendingSymbols(t *testing.T) {
	day := "2025-10-27"
	w := newRunWorld(t, []string{day})
	a, _ := officialTestAdapter(t, w.f, 1000)
	s, err := newOfficialSupplier(context.Background(), a, lateRec(day), MarketKR, w.state, day, verifiedMarket{})
	if err != nil {
		t.Fatal(err)
	}
	prev := NewLedger()
	prev.Accounts[0].Positions = []Position{{Market: MarketKR, Symbol: "000040"}, {Market: MarketUS, Symbol: "AAA"}}
	prev.Accounts[1].Orders = []Order{{Market: MarketKR, Symbol: "000020", Side: SideBuy}}
	prev.Accounts[2].Positions = []Position{{Market: MarketKR, Symbol: "000040"}}
	in, err := s.supply(prev, day, StageFills)
	if err != nil {
		t.Fatal(err)
	}
	keys := func(m map[string][]Bar) []string {
		var out []string
		for k := range m {
			out = append(out, k)
		}
		slices.Sort(out)
		return out
	}
	if got := keys(in.Fills.Stocks); !reflect.DeepEqual(got, []string{"000020", "000040"}) || in.Fills.Index == nil || in.Fills.Cal == nil {
		t.Fatalf("체결 단계 1분봉 %v 지수 %v 달력 %v", got, in.Fills.Index != nil, in.Fills.Cal)
	}
	if len(in.Day.Daily) != 2 || in.Day.Daily["000020"] == nil || in.Day.Daily["000040"] == nil {
		t.Errorf("체결 단계 일봉 종목 %d", len(in.Day.Daily))
	}
	minuteSyms := map[string]int{}
	for _, u := range w.f.hits {
		if u.Query().Get("interval") == "1m" {
			minuteSyms[u.Path+"|"+u.Query().Get("symbol")]++
		}
	}
	for k := range minuteSyms {
		if k != "/api/v1/candles|000020" && k != "/api/v1/candles|000040" && k != "/api/v1/market-indicators/KOSPI/candles|" {
			t.Errorf("보유 · 대기 · 지수 밖 1분봉 요청 %s", k)
		}
	}
	if len(minuteSyms) != 3 {
		t.Errorf("1분봉 대상 %v, want 보유 · 대기 2 + 지수", minuteSyms)
	}
	// 신호 단계: 일봉 = 후보군 ∪ 보유 · 대기, 후보 = 후보군(market_cap = D 종가 × 발행주식수, 공시 필드 nil).
	sig, err := s.supply(prev, day, stageSignals)
	if err != nil {
		t.Fatal(err)
	}
	for _, sym := range []string{"000010", "000020", "000030", "000040"} {
		if sig.Day.Daily[sym] == nil {
			t.Errorf("신호 단계 일봉에 %s 없음", sym)
		}
	}
	dClose := sig.Day.Daily["000030"][len(sig.Day.Daily["000030"])-1]
	wantCap, _ := universeMarketCap(dClose.Close, "50")
	// L1: 후보군 밖 계좌 A 보유 종목(000040)은 레인 A 후보 뒤에 붙고 시가총액 nil(D10 113 (a) — 논리 손절 문서를 받게). US 보유(AAA)는 KR 단계에 안 붙음.
	if len(sig.Day.CandidatesA) != 3 || sig.Day.CandidatesA[0].Symbol != "000030" || *sig.Day.CandidatesA[0].MarketCap != wantCap ||
		sig.Day.CandidatesA[0].Item2 != nil || sig.Day.CandidatesA[0].Sector != nil || sig.Day.CandidatesA[2].Symbol != "000040" || sig.Day.CandidatesA[2].MarketCap != nil {
		t.Errorf("레인 A 후보 %+v", sig.Day.CandidatesA)
	}
	b10 := sig.Day.Daily["000010"]
	wantB, _ := universeMarketCap(b10[len(b10)-1].Close, "100")
	// W3b: 후보군 밖 레인 B 보유 종목(B-noavg 의 000040)은 뒤에 붙고 시가총액 nil(D10 75 — 논리 손절을 판정받게). 계좌 A 보유분은 붙이지 않음(같은 종목이라 한 번).
	if len(sig.Day.CandidatesB) != 3 || sig.Day.CandidatesB[1].Symbol != "000010" || *sig.Day.CandidatesB[1].MarketCap != wantB || sig.Day.CandidatesB[1].Upside != nil ||
		sig.Day.CandidatesB[2].Symbol != "000040" || sig.Day.CandidatesB[2].MarketCap != nil {
		t.Errorf("레인 B 후보 %+v", sig.Day.CandidatesB)
	}
	if !strings.HasPrefix(dClose.Timestamp, day) {
		t.Errorf("D 봉이 아님 %s", dClose.Timestamp)
	}
	// D 봉이 없는 후보는 market_cap nil(결측) — 0 으로 채우지 않음.
	if got := s.marketCap(sig.Day.Daily["000030"][:len(sig.Day.Daily["000030"])-1], day, "50"); got != nil {
		t.Errorf("D 봉 없는 market_cap = %q, want nil", *got)
	}
}

// TestRunHandsSupplierTheLedgerItJustComputed 는 Run 이 공급자에게 넘기는 prev 가 바로 앞 단계가 계산해 쓴 원장(빠진 날을 메울 때도
// 단계마다)임을 고정함 — 공급자가 보유 · 대기 종목을 디스크와 다른 원장에서 읽지 않게.
func TestRunHandsSupplierTheLedgerItJustComputed(t *testing.T) {
	w := krWorld(t, dspec{"1050", "1060", "990", "1050", "1000"})
	root := t.TempDir()
	var seen []string
	check := func(prev Ledger, day, stage string) (StageInput, error) {
		want := NewLedger()
		if refs, err := marketStages(root, MarketKR); err != nil {
			t.Fatal(err)
		} else if len(refs) > 0 {
			if want, err = readLedger(refs[len(refs)-1]); err != nil {
				t.Fatal(err)
			}
		}
		got, _ := encodeJSON(prev)
		exp, _ := encodeJSON(want)
		if !bytes.Equal(got, exp) {
			t.Errorf("%s %s: 공급자가 받은 prev 가 직전 단계 원장과 다름", day, stage)
		}
		seen = append(seen, day+" "+stage)
		return w.supplier(t)(prev, day, stage)
	}
	d := w.sc.days
	if err := Run(root, MarketKR, d[299], StageFills, d, check); err != nil {
		t.Fatal(err)
	}
	if err := Run(root, MarketKR, d[301], StageFills, d, check); err != nil { // 299 신호 · 300 체결 · 300 신호 · 301 체결을 메움
		t.Fatal(err)
	}
	if len(seen) != 5 {
		t.Fatalf("공급자 호출 %v", seen)
	}
	b, err := os.ReadFile(stagePath(root, MarketKR, d[301], StageFills, "accounts.json"))
	if err != nil || !bytes.Contains(b, []byte(`"positions":[{`)) {
		t.Errorf("메운 뒤에도 보유가 없음 — prev 가 빈 원장이어도 이 시험이 통과할 수 있음 (%v)", err)
	}
}

// ---------- run 명령 끝까지 ----------

// TestRunCommandEndToEnd 는 tasks 3.11 의 끝까지 시험임: KR 두 회차 × 여러 날(빠진 날 메우기 · 주 단위 후보군 재사용 · 새 주 재구성)과
// US 한 회차를 가짜 공식 API 로 돌린 뒤 (a) 주문 메서드 · GET 아닌 요청 · 허용 목록 밖 경로 0, (b) 상태 디렉터리 전체 · stdout · stderr 에 가짜 비밀 0,
// (d) verify rc 0 · report rc 0 을 단언함. (c) 차단 창 거부는 TestRunCommandRefusals.
func TestRunCommandEndToEnd(t *testing.T) {
	days := []string{"2025-10-27", "2025-10-28", "2025-10-29", "2025-10-30", "2025-10-31", "2025-11-01", "2025-11-02", "2025-11-03"}
	w := newRunWorld(t, days)
	var outs, errs strings.Builder
	step := func(at time.Time, args ...string) {
		t.Helper()
		rc, out, errOut := w.run(t, at, args...)
		outs.WriteString(out)
		errs.WriteString(errOut)
		if rc != 0 {
			t.Fatalf("run %v rc %d\nstdout %s\nstderr %s", args, rc, out, errOut)
		}
	}
	step(atKST("2025-10-27", 15, 45), "--market", "KR", "--date", "2025-10-27", "--stage", "fills")
	step(atKST("2025-10-27", 20, 30), "--market", "KR", "--date", "2025-10-27", "--stage", "signals")
	step(atKST("2025-10-28", 15, 45), "--market", "KR", "--date", "2025-10-28", "--stage", "fills")
	step(atKST("2025-10-28", 20, 30), "--market", "KR", "--date", "2025-10-28", "--stage", "signals")
	step(atKST("2025-11-03", 15, 45), "--market", "KR", "--date", "2025-11-03", "--stage", "fills") // 10-29 ~ 11-02 를 메움
	step(atKST("2025-11-03", 20, 30), "--market", "KR", "--date", "2025-11-03", "--stage", "signals")
	step(atKST("2025-10-28", 7, 0), "--market", "US", "--date", "2025-10-27") // US 한 회차 = 체결 → 신호

	// (a) 주문 · 비 GET · 허용 목록 밖 0.
	if got := w.trap.orderCalls(); len(got) != 0 {
		t.Errorf("주문 메서드 호출 %v", got)
	}
	if w.f.nonGet != 0 {
		t.Errorf("GET 이 아닌 요청 %d", w.f.nonGet)
	}
	for _, u := range w.f.hits {
		if officialEndpointName(u.Path) == "" {
			t.Errorf("허용 목록 밖 경로에 닿음 %s", u.Path)
		}
	}
	// 후보군: KR 은 10-27 에 짜고 같은 주(~11-02)는 다시 쓰고 11-03(새 주)에 다시 짬, US 는 두 목록 한 번.
	listCalls := func(market string) int {
		return w.hitCount(func(u *url.URL) bool { return u.Path == "/api/v1/stocks/all" && u.Query().Get("market") == market })
	}
	if listCalls("KOSPI") != 2 || listCalls("NYSE") != 1 || listCalls("NASDAQ") != 1 {
		t.Errorf("종목 목록 호출 KOSPI %d NYSE %d NASDAQ %d, want 2 · 1 · 1", listCalls("KOSPI"), listCalls("NYSE"), listCalls("NASDAQ"))
	}
	built := map[string]string{}
	for _, d := range days {
		in := w.stageInput(t, MarketKR, d, stageSignals)
		if in.Universe == nil || len(in.Universe.Members) != 2 {
			t.Fatalf("%s 후보군 %+v", d, in.Universe)
		}
		built[d] = in.Universe.Built
		if (in.Universe.Built == d) != (in.SharesMissing != nil) {
			t.Errorf("%s shares_missing %v — 새로 짠 날만 기록", d, in.SharesMissing)
		}
		if fl := w.stageInput(t, MarketKR, d, StageFills); fl.Universe != nil || fl.Fills == nil || fl.Fills.Cal == nil || fl.Fills.Index == nil {
			t.Errorf("%s 체결 단계 입력 %+v", d, fl.Fills)
		}
	}
	if built["2025-10-28"] != "2025-10-27" || built["2025-11-02"] != "2025-10-27" || built["2025-11-03"] != "2025-11-03" {
		t.Errorf("후보군 만든 날 %v", built)
	}
	first := w.stageInput(t, MarketKR, "2025-10-27", stageSignals)
	if !reflect.DeepEqual(first.SharesMissing, []string{"000020"}) || !reflect.DeepEqual(first.Universe.PriceUnconfirmed, []string{"000040"}) {
		t.Errorf("결측 기록 %v · %v", first.SharesMissing, first.Universe.PriceUnconfirmed)
	}
	// 출처 기록: 시계 = 주입 시각, 해시 = fixture 가 보낸 본문 바이트의 해시(달력 응답은 본문을 알 수 있음).
	fl := w.stageInput(t, MarketKR, "2025-10-27", StageFills)
	calBody := `{"result":` + runCalendarJSON(MarketKR, "2025-10-27") + `}`
	sum := sha256.Sum256([]byte(calBody))
	found := false
	for _, s := range fl.Sources {
		if s.FetchedAt != atKST("2025-10-27", 15, 45).UTC().Format(time.RFC3339Nano) || len(s.SHA256) != 64 {
			t.Errorf("출처 기록 %+v", s)
		}
		found = found || (s.Endpoint == "official/market-calendar" && s.SHA256 == hex.EncodeToString(sum[:]))
	}
	if !found || len(fl.Sources) < 3 {
		t.Errorf("체결 단계 출처 %+v — 달력 응답 본문 해시가 없음", fl.Sources)
	}
	us := w.stageInput(t, MarketUS, "2025-10-27", stageSignals)
	if us.Universe == nil || !reflect.DeepEqual(us.SharesMissing, []string{"BND"}) || us.Day.CandidatesB != nil || len(us.Day.CandidatesA) != 2 {
		t.Errorf("US 신호 입력 후보군 %+v 결측 %v 레인 B %v", us.Universe, us.SharesMissing, us.Day.CandidatesB)
	}

	// (d) verify · report.
	var out, errb bytes.Buffer
	if rc := cli([]string{"verify", "--state", w.state}, &out, &errb); rc != 0 || !strings.Contains(out.String(), "verify: 18 단계") {
		t.Fatalf("verify rc %d out %q err %q", rc, out.String(), errb.String())
	}
	outs.WriteString(out.String())
	errs.WriteString(errb.String())
	out.Reset()
	errb.Reset()
	if rc := cli([]string{"report", "--state", w.state, "--as-of", "2025-11-03"}, &out, &errb); rc != 0 || out.Len() == 0 {
		t.Fatalf("report rc %d err %q", rc, errb.String())
	}
	outs.WriteString(out.String())
	errs.WriteString(errb.String())

	// (b) 비밀 0 — 상태 디렉터리 전 파일(경로 이름 포함) · stdout · stderr.
	secrets := []string{officialTestKey, officialTestSecret, officialTestToken, runTestContact}
	leaked := func(s string) []string {
		var out []string
		for _, sec := range secrets {
			if strings.Contains(s, sec) {
				out = append(out, sec)
			}
		}
		return out
	}
	// walk 는 dir 아래 경로 이름 · 파일 내용에서 찾은 비밀을 위치별로 모음.
	walk := func(dir string) (map[string][]string, int) {
		found, files := map[string][]string{}, 0
		err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if l := leaked(p); l != nil {
				found["경로 "+p] = l
			}
			if !d.IsDir() {
				b, err := os.ReadFile(p)
				if err != nil {
					return err
				}
				if l := leaked(string(b)); l != nil {
					found[p] = l
				}
				files++
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		return found, files
	}
	stateFound, files := walk(w.state)
	if files != 18*3 {
		t.Fatalf("상태 파일 %d 개, want 18 단계 × 3", files)
	}
	for where, l := range stateFound {
		t.Errorf("%s 에 비밀 %q 가 있음", where, l)
	}
	for where, s := range map[string]string{"stdout": outs.String(), "stderr": errs.String()} {
		if l := leaked(s); l != nil {
			t.Errorf("%s 에 비밀 %q 가 있음", where, l)
		}
	}
	// 양성 대조: 같은 검사가 키 디렉터리에서는 네 비밀(키 · 시크릿 · 토큰 · 연락처)을 다 찾아야 함 — 검사가 눈먼 경우를 가름.
	all := map[string]bool{}
	cfgFound, _ := walk(w.configDir)
	for _, l := range cfgFound {
		for _, sec := range l {
			all[sec] = true
		}
	}
	if len(all) != len(secrets) {
		t.Errorf("양성 대조: 키 디렉터리에서 찾은 비밀 %d 종, want %d", len(all), len(secrets))
	}
	if w.opened != 7 {
		t.Errorf("클라이언트 열기 %d, want run 7 회", w.opened)
	}
}

// TestRunCommandRefusals 는 (c) 차단 창 거부와 그 밖 거부(장 끝나기 전 체결 단계 · 인증 실패 · 사용법)를 고정함:
// 거부하면 상태 디렉터리에 아무것도 생기지 않음.
func TestRunCommandRefusals(t *testing.T) {
	day := "2025-10-27"
	w := newRunWorld(t, []string{day})
	noState := func(name string) {
		t.Helper()
		if _, err := os.Stat(filepath.Join(w.state, "days")); err == nil {
			t.Errorf("%s: 거부했는데 상태가 생김", name)
		}
	}
	// (c) 차단 창: 평일 KST 10:00(KR 창) · ET 10:00(US 창) — 클라이언트를 열지도, 서버에 닿지도 않음.
	for _, at := range []time.Time{atKST(day, 10, 0), officialUS(day, 10, 0)} {
		rc, _, errOut := w.run(t, at, "--market", "KR", "--date", day, "--stage", "fills")
		if rc != 1 || !strings.Contains(errOut, "block window") || w.opened != 0 || w.f.hitCount() != 0 {
			t.Errorf("차단 창 %s: rc %d err %q opened %d hits %d", at, rc, errOut, w.opened, w.f.hitCount())
		}
	}
	noState("차단 창")
	// 대조: 같은 날 창 밖(15:45)은 돎 — 위 거부가 모든 시각을 막아서 생긴 것이 아님은 끝까지 시험이 보임. 여기서는 장 전(08:00)을 봄:
	// 차단 창 밖이지만 D 정규장이 안 끝났으므로 체결 단계를 쓰지 않음.
	rc, _, errOut := w.run(t, atKST(day, 8, 0), "--market", "KR", "--date", day, "--stage", "fills")
	if rc != 1 || !strings.Contains(errOut, "has not ended") {
		t.Errorf("장 전 체결 단계 rc %d err %q", rc, errOut)
	}
	noState("장 전")
	// 인증 실패: 종목 목록이 401 → 토큰 재발급 거절 → 걸쇠 → 신호 단계를 쓰지 않음.
	if rc, _, errOut := w.run(t, atKST(day, 15, 45), "--market", "KR", "--date", day, "--stage", "fills"); rc != 0 {
		t.Fatalf("체결 단계 rc %d %s", rc, errOut)
	}
	w.f.fail = func(rw http.ResponseWriter, r *http.Request) bool {
		if r.URL.Path == "/api/v1/stocks/all" {
			http.Error(rw, "no", http.StatusUnauthorized)
			return true
		}
		return false
	}
	w.tokenCode = http.StatusUnauthorized
	rc, _, errOut = w.run(t, atKST(day, 20, 30), "--market", "KR", "--date", day, "--stage", "signals")
	if rc != 1 || !strings.Contains(errOut, "auth") {
		t.Errorf("인증 실패 rc %d err %q", rc, errOut)
	}
	if _, err := os.Stat(filepath.Join(w.state, "days", "KR", day, stageSignals)); err == nil {
		t.Error("인증 실패인데 신호 단계를 씀")
	}
	// 사용법(rc 2): KR 단계 없음 · US 단계 있음 · 호출 상한 없음 · 날짜 형식.
	for _, args := range [][]string{
		{"--market", "KR", "--date", day},
		{"--market", "US", "--date", day, "--stage", "fills"},
		{"--market", "KR", "--date", "2025-13-01", "--stage", "fills"},
	} {
		if rc, _, errOut := w.run(t, atKST(day, 15, 45), args...); rc != 2 {
			t.Errorf("%v rc %d err %q, want 2", args, rc, errOut)
		}
	}
	for _, cap := range []string{"", "0", "-1", "x"} {
		var out, errb bytes.Buffer
		args := []string{"run", "--config-dir", w.configDir, "--state", w.state, "--market", "KR", "--date", day, "--stage", "fills"}
		if cap != "" {
			args = append(args, "--max-calls", cap)
		}
		if rc := cli(args, &out, &errb); rc != 2 || !strings.Contains(errb.String(), "--max-calls") {
			t.Errorf("호출 상한 %q rc %d err %q", cap, rc, errb.String())
		}
	}
}

// runCap 은 호출 상한을 정해 run 을 돌림(w.run 은 상한 5000 고정).
func (w *runWorld) runCap(t *testing.T, at time.Time, maxCalls string, args ...string) (int, string, string) {
	t.Helper()
	w.at = at
	var out, errb bytes.Buffer
	rc := cli(append([]string{"run", "--config-dir", w.configDir, "--state", w.state, "--max-calls", maxCalls}, w.discArgs(args)...), &out, &errb)
	return rc, out.String(), errb.String()
}

// TestRunRefusesStageOnTransientFailure 는 일시 실패(호출 상한 · 5xx)가 한 번이라도 있으면 그 단계를 쓰지 않음을 고정함 — 한 번만 쓰는
// 단계에 다시 받을 수 있던 입력이 「확인 불가」로 굳지 않게. 같은 실패 사유를 다른 가드가 내지 않도록 사유 문자열까지 단언함.
func TestRunRefusesStageOnTransientFailure(t *testing.T) {
	day := "2025-10-27"
	w := newRunWorld(t, []string{day})
	if rc, _, errOut := w.run(t, atKST(day, 15, 45), "--market", "KR", "--date", day, "--stage", "fills"); rc != 0 {
		t.Fatalf("체결 단계 rc %d %s", rc, errOut)
	}
	sig := filepath.Join(w.state, "days", "KR", day, stageSignals)
	// 호출 상한: 지수 일봉 2 쪽 + 달력 1 = 3 시도 뒤 종목 목록부터 상한.
	rc, _, errOut := w.runCap(t, atKST(day, 20, 30), "3", "--market", "KR", "--date", day, "--stage", "signals")
	if rc != 1 || !strings.Contains(errOut, "transient failure (call_cap)") {
		t.Errorf("호출 상한 rc %d err %q", rc, errOut)
	}
	if _, err := os.Stat(sig); err == nil {
		t.Fatal("호출 상한에 닿았는데 신호 단계를 씀")
	}
	// 5xx: 현재가 묶음이 503.
	w.f.fail = func(rw http.ResponseWriter, r *http.Request) bool {
		if r.URL.Path == "/api/v1/prices" {
			http.Error(rw, "busy", http.StatusServiceUnavailable)
			return true
		}
		return false
	}
	rc, _, errOut = w.run(t, atKST(day, 20, 30), "--market", "KR", "--date", day, "--stage", "signals")
	if rc != 1 || !strings.Contains(errOut, "transient failure (official_server)") {
		t.Errorf("5xx rc %d err %q", rc, errOut)
	}
	if _, err := os.Stat(sig); err == nil {
		t.Fatal("5xx 인데 신호 단계를 씀")
	}
	// 대조: 실패가 걷히면 같은 단계를 씀(거절이 영구가 아님).
	w.f.fail = nil
	if rc, _, errOut := w.run(t, atKST(day, 20, 30), "--market", "KR", "--date", day, "--stage", "signals"); rc != 0 {
		t.Fatalf("실패가 걷힌 뒤 rc %d %s", rc, errOut)
	}
}

// TestRunUSResumesSignalsAfterFillsOnly 는 US 한 회차가 체결 단계만 쓰고 멈춘 뒤 다시 돌리면 신호 단계만 이어 씀을 고정함
// (run_cmd.go 의 「앞선 실행이 체결 단계만 쓰고 멈췄으면」 갈래 — 없으면 체결 단계 재쓰기 거절로 그날 신호를 영영 못 씀).
func TestRunUSResumesSignalsAfterFillsOnly(t *testing.T) {
	day := "2025-10-27"
	w := newRunWorld(t, []string{day})
	w.f.fail = func(rw http.ResponseWriter, r *http.Request) bool {
		if r.URL.Path == "/api/v1/stocks/all" {
			http.Error(rw, "busy", http.StatusBadGateway)
			return true
		}
		return false
	}
	at := atKST("2025-10-28", 7, 0)
	if rc, out, errOut := w.run(t, at, "--market", "US", "--date", day); rc != 1 || !strings.Contains(out, "US 2025-10-27 fills 씀") {
		t.Fatalf("첫 실행 rc %d out %q err %q, want 체결만 쓰고 rc 1", rc, out, errOut)
	}
	fillsIn := stagePath(w.state, MarketUS, day, StageFills, "inputs.json")
	before, err := os.ReadFile(fillsIn)
	if err != nil {
		t.Fatal(err)
	}
	w.f.fail = nil
	rc, out, errOut := w.run(t, at, "--market", "US", "--date", day)
	if rc != 0 || strings.Contains(out, "fills 씀") || !strings.Contains(out, "US 2025-10-27 signals 씀") {
		t.Fatalf("이어 쓰기 rc %d out %q err %q", rc, out, errOut)
	}
	if after, _ := os.ReadFile(fillsIn); !bytes.Equal(before, after) {
		t.Error("이어 쓰기가 체결 단계 inputs.json 을 바꿈")
	}
}

// TestUnconfirmedUniverseIsRecordedNotReused 는 다시 돌려도 같은 답인 실패(4xx)로 짠 확인 불가 후보군은 기록되되(결측 목록은 nil =
// 「기록 없음」) 같은 주 다음 날이 그것을 다시 쓰지 않고 새로 짬을 고정함.
func TestUnconfirmedUniverseIsRecordedNotReused(t *testing.T) {
	d1, d2 := "2025-10-27", "2025-10-28"
	w := newRunWorld(t, []string{d1, d2})
	for _, d := range []string{d1, d2} {
		if d == d1 {
			w.f.fail = func(rw http.ResponseWriter, r *http.Request) bool {
				if r.URL.Path == "/api/v1/stocks/all" {
					http.Error(rw, "bad", http.StatusBadRequest)
					return true
				}
				return false
			}
		} else {
			w.f.fail = nil
		}
		for _, st := range []struct {
			stage  string
			hh, mm int
		}{{StageFills, 15, 45}, {stageSignals, 20, 30}} {
			if rc, _, errOut := w.run(t, atKST(d, st.hh, st.mm), "--market", "KR", "--date", d, "--stage", st.stage); rc != 0 {
				t.Fatalf("%s %s rc %d %s", d, st.stage, rc, errOut)
			}
		}
	}
	in1 := w.stageInput(t, MarketKR, d1, stageSignals)
	if in1.Universe == nil || in1.Universe.Status != universeStatusUnconfirmed || in1.Universe.Reason != "KOSPI:official_api_400" ||
		len(in1.Day.CandidatesA) != 0 || in1.SharesMissing != nil {
		t.Errorf("첫날 후보군 %+v 후보 %d 결측 %v", in1.Universe, len(in1.Day.CandidatesA), in1.SharesMissing)
	}
	in2 := w.stageInput(t, MarketKR, d2, stageSignals)
	if in2.Universe == nil || in2.Universe.Status != universeStatusOK || in2.Universe.Built != d2 || len(in2.Day.CandidatesA) != 2 {
		t.Errorf("둘째 날 후보군 %+v — 확인 불가 후보군을 다시 씀", in2.Universe)
	}
}

// TestUniverseGuardsEachExcludeTheirOwnRow 는 후보군 가드를 하나씩 그 가드만 걸리는 행으로 고정함:
// 두 목록에 같은 종목 · 글자 밖 종목 · 상세 묶음 4xx/5xx · 현재가 0 · 현재가 두 행 · 같은 순위 값의 종목 코드 순.
func TestUniverseGuardsEachExcludeTheirOwnRow(t *testing.T) {
	ctx := context.Background()
	w := newRunWorld(t, nil)
	saved := map[string][]string{}
	for k, v := range runTestListings {
		saved[k] = v
	}
	t.Cleanup(func() {
		for k, v := range saved {
			runTestListings[k] = v
		}
	})
	// 두 목록에 같은 종목 → 전체 확인 불가.
	runTestListings["NASDAQ"] = []string{"BBB", "BND", "AAA"}
	a, _ := officialTestAdapter(t, w.f, 100)
	if u, _, err := a.buildUniverse(ctx, MarketUS, "2025-10-27"); err != nil || u.Status != universeStatusUnconfirmed || u.Reason != "NASDAQ:duplicate_symbol" {
		t.Errorf("중복 종목 %+v %v", u, err)
	}
	runTestListings["NASDAQ"] = saved["NASDAQ"]
	// 글자 밖 종목은 요청에 넣지 않고 상세 확인 불가.
	runTestListings["NYSE"] = []string{"AAA", "BRK/B"}
	var asked []string
	w.f.routes["/api/v1/stocks"] = wrapRoute(w.f.routes["/api/v1/stocks"], func(q url.Values) { asked = append(asked, q.Get("symbols")) })
	u, _, err := a.buildUniverse(ctx, MarketUS, "2025-10-27")
	if err != nil || u.Status != universeStatusOK || !reflect.DeepEqual(u.DetailsUnconfirmed, []string{"BRK/B"}) || strings.Contains(strings.Join(asked, ","), "BRK/B") {
		t.Errorf("글자 밖 종목 %+v asked %v", u, asked)
	}
	runTestListings["NYSE"] = saved["NYSE"]
	// 상세 · 현재가 묶음 4xx → 전체 확인 불가, 일시 걸쇠 없음 / 5xx → 전체 확인 불가 + 일시 걸쇠.
	for _, c := range []struct {
		path              string
		code              int
		reason, transient string
	}{
		{"/api/v1/stocks", http.StatusBadRequest, "stock_details:official_api_400", ""},
		{"/api/v1/stocks", http.StatusInternalServerError, "stock_details:official_server", "official_server"},
		{"/api/v1/prices", http.StatusBadRequest, "prices:official_api_400", ""},
	} {
		w.f.fail = func(rw http.ResponseWriter, r *http.Request) bool {
			if r.URL.Path == c.path {
				http.Error(rw, "x", c.code)
				return true
			}
			return false
		}
		a, _ := officialTestAdapter(t, w.f, 100)
		u, _, err := a.buildUniverse(ctx, MarketKR, "2025-10-27")
		if err != nil || u.Status != universeStatusUnconfirmed || u.Reason != c.reason || len(u.Members) != 0 || a.Transient() != c.transient {
			t.Errorf("%s %d: %+v 걸쇠 %q", c.path, c.code, u, a.Transient())
		}
	}
	w.f.fail = nil
	// 현재가 0 · 현재가 두 행 → 그 종목만 확인 불가. 같은 순위 값(000010 · 000050 = 1000)은 종목 코드 순.
	runTestListings["KOSPI"] = []string{"000010", "000050", "000060", "000070"}
	runTestKR["000050"] = [2]string{"200", "5"}
	runTestKR["000060"] = [2]string{"10", "0"}
	runTestKR["000070"] = [2]string{"10", "7"}
	t.Cleanup(func() { delete(runTestKR, "000050"); delete(runTestKR, "000060"); delete(runTestKR, "000070") })
	base := w.f.routes["/api/v1/prices"]
	w.f.routes["/api/v1/prices"] = func(q url.Values) string {
		var rows []map[string]any
		_ = json.Unmarshal([]byte(base(q)), &rows)
		for _, r := range rows {
			if r["symbol"] == "000070" {
				rows = append(rows, r) // 두 행
				break
			}
		}
		b, _ := json.Marshal(rows)
		return string(b)
	}
	savedTop := universeTop[MarketKR]
	universeTop[MarketKR] = 1
	t.Cleanup(func() { universeTop[MarketKR] = savedTop })
	a, _ = officialTestAdapter(t, w.f, 100)
	u, _, err = a.buildUniverse(ctx, MarketKR, "2025-10-27")
	if err != nil || !reflect.DeepEqual(u.Members, []UniverseMember{{"000010", "100"}}) || !reflect.DeepEqual(u.PriceUnconfirmed, []string{"000060", "000070"}) {
		t.Errorf("현재가 가드 · 순위 동률 %+v", u)
	}
}

// wrapRoute 는 fixture 경로 함수 앞에 관측을 끼움(시험 전용).
func wrapRoute(route func(url.Values) string, see func(url.Values)) func(url.Values) string {
	return func(q url.Values) string {
		if see != nil {
			see(q)
		}
		return route(q)
	}
}

// TestSupplierFillsUndecidableBranches 는 체결 단계의 판정 불가 갈래를 고정함: 달력이 휴장이라 하면 Holiday · 달력이 없으면(4xx) nil,
// 둘 다 1분봉을 받지 않음. 보유 종목 1분봉이 4xx 면 그 키만 없고 단계는 씀, 5xx 면 일시 걸쇠로 단계를 쓰지 않음.
func TestSupplierFillsUndecidableBranches(t *testing.T) {
	day := "2025-10-27"
	w := newRunWorld(t, []string{day})
	w.f.oldCalendar = nil                                                   // 이 시험은 표에 없는 옛 날짜가 404 여야 함(r1j 옛 날짜 달력을 끔)
	w.f.calendar["KR|2025-10-24"] = runCalendarJSON(MarketKR, "2025-10-23") // 휴장(today 가 다른 날)
	// 2025-10-23 은 달력 없음 → 404
	a, _ := officialTestAdapter(t, w.f, 1000)
	s, err := newOfficialSupplier(context.Background(), a, lateRec(day), MarketKR, w.state, day, verifiedMarket{})
	if err != nil {
		t.Fatal(err)
	}
	prev := NewLedger()
	prev.Accounts[0].Positions = []Position{{Market: MarketKR, Symbol: "000010"}, {Market: MarketKR, Symbol: "000030"}}
	minuteHits := func() int {
		return w.hitCount(func(u *url.URL) bool { return u.Query().Get("interval") == "1m" })
	}
	for _, c := range []struct {
		day     string
		holiday bool
	}{{"2025-10-24", true}, {"2025-10-23", false}} {
		before := minuteHits()
		in, err := s.supply(prev, c.day, StageFills)
		if err != nil {
			t.Fatalf("%s: %v", c.day, err)
		}
		if c.holiday && (in.Fills.Cal == nil || !in.Fills.Cal.Holiday) || !c.holiday && in.Fills.Cal != nil {
			t.Errorf("%s 달력 %+v", c.day, in.Fills.Cal)
		}
		if n := minuteHits() - before; n != 0 || len(in.Fills.Stocks) != 0 || in.Fills.Index != nil {
			t.Errorf("%s: 1분봉 요청 %d 종목 %d 지수 %v — 판정 불가 날에 1분봉을 받음", c.day, n, len(in.Fills.Stocks), in.Fills.Index != nil)
		}
	}
	// 보유 종목 하나의 1분봉 4xx → 그 키만 없음.
	delete(w.f.series, officialStockKey("000030", "1m"))
	in, err := s.supply(prev, day, StageFills)
	if err != nil || a.Transient() != "" {
		t.Fatalf("4xx 1분봉: %v 걸쇠 %q", err, a.Transient())
	}
	if _, ok := in.Fills.Stocks["000030"]; ok || in.Fills.Stocks["000010"] == nil {
		t.Errorf("4xx 1분봉 키 %v", in.Fills.Stocks)
	}
	// 5xx → 일시 걸쇠, 단계 거절.
	w.f.fail = func(rw http.ResponseWriter, r *http.Request) bool {
		if r.URL.Query().Get("symbol") == "000010" && r.URL.Query().Get("interval") == "1m" {
			http.Error(rw, "x", http.StatusInternalServerError)
			return true
		}
		return false
	}
	if _, err := s.supply(prev, day, StageFills); err == nil || !strings.Contains(err.Error(), "transient failure (official_server)") {
		t.Errorf("5xx 1분봉: %v", err)
	}
}
