package main

// disclosure_cache_test.go 는 공시 세션 · 문서 캐시(design D12 추가 「문서 캐시」)를 고정함:
// 같은 키 재호출 0 · 013 은 단계 날짜 키 · 해시 불일치는 다시 받음 · 일시 실패와 상한은 캐시하지 않음 · 날마다 받는 문서는 날짜 키 ·
// 캐시 파일 이름 · 내용에 키 · 연락처 없음 · 결정적/일시 실패 구분(타입 · 사유). 실호출 0 — 요청은 discMem(메모리 가짜 전송)이 받음.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

// discNoDataSynth 는 OpenDART 013 본문임 — **합성**. 013 본문은 표본에 없음(실모양은 5.2 첫 실행에서 잼). status 필드만 판정에 씀(dartStatus).
const discNoDataSynth = `{"status":"013","message":"합성 — 조회된 데이타가 없습니다."}`

// discMem 은 메모리 가짜 공시 전송임(소켓을 열지 않음). resp 가 (호스트+경로, 키를 뗀 질의)로 답하고, 요청은 키를 뗀 꼴로 seen 에 남김.
type discMem struct {
	mu    sync.Mutex
	resp  func(hostPath string, q url.Values) (int, []byte)
	seen  []string
	keyed int // 가짜 키가 실린 OpenDART 요청 수(양성 대조)
	ua    int // 가짜 연락처가 User-Agent 로 실린 EDGAR 요청 수(양성 대조)
}

func (m *discMem) RoundTrip(r *http.Request) (*http.Response, error) {
	q := r.URL.Query()
	m.mu.Lock()
	if q.Get("crtfc_key") == fakeDartKey {
		m.keyed++
	}
	if r.Header.Get("User-Agent") == fakeEdgarContact {
		m.ua++
	}
	q.Del("crtfc_key")
	hp := r.URL.Host + r.URL.Path
	m.seen = append(m.seen, hp+"?"+q.Encode())
	resp := m.resp
	m.mu.Unlock()
	code, body := http.StatusNotFound, []byte(nil)
	if resp != nil {
		code, body = resp(hp, q)
	}
	return &http.Response{StatusCode: code, Body: io.NopCloser(bytes.NewReader(body)), Header: http.Header{}, Request: r}, nil
}

// calls 는 seen 중 sub 를 포함하는 요청 수임.
func (m *discMem) calls(sub string) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for _, s := range m.seen {
		if strings.Contains(s, sub) {
			n++
		}
	}
	return n
}

func (m *discMem) total() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.seen)
}

// dartDocs 는 OpenDART 가짜 응답표임: "corpcode" · "company <법인>" · "fnltt <법인> <연도> <코드>" · "alot <법인> <연도>". 없는 키는 013(합성).
// status 에 같은 키로 HTTP 상태를 두면 그 상태 · 빈 본문으로 답함.
type dartDocs struct {
	docs   map[string][]byte
	status map[string]int
}

func (d dartDocs) resp(hp string, q url.Values) (int, []byte) {
	var key string
	switch strings.TrimPrefix(hp, dartHost) {
	case "/api/corpCode.xml":
		key = "corpcode"
	case "/api/company.json":
		key = "company " + q.Get("corp_code")
	case "/api/fnlttSinglAcntAll.json":
		key = "fnltt " + q.Get("corp_code") + " " + q.Get("bsns_year") + " " + q.Get("reprt_code")
	case "/api/alotMatter.json":
		key = "alot " + q.Get("corp_code") + " " + q.Get("bsns_year")
	default:
		return http.StatusNotFound, nil
	}
	if c, ok := d.status[key]; ok {
		return c, nil
	}
	if b, ok := d.docs[key]; ok {
		return http.StatusOK, b
	}
	return http.StatusOK, []byte(discNoDataSynth)
}

// dartSynthPeriod 는 실표본 정기보고서 본문의 연도 · 접수번호만 바꾼 **합성** 본문임(값은 원 표본 그대로 — 배관 시험용, 실응답 계약을 주장하지 않음).
func dartSynthPeriod(t *testing.T, fixture, fromYear, toYear, fromRcept, toRcept string) []byte {
	t.Helper()
	b := discFixture(t, fixture)
	b = bytes.ReplaceAll(b, []byte(`"bsns_year":"`+fromYear+`"`), []byte(`"bsns_year":"`+toYear+`"`))
	return bytes.ReplaceAll(b, []byte(`"rcept_no":"`+fromRcept+`"`), []byte(`"rcept_no":"`+toRcept+`"`))
}

// samsungDocs 는 삼성(00126380) · KB(00688996) 응답표임. 실표본: corpCode 발췌 · 2025 사업 · 2026 1분기 · 반기 · 3분기 · 2025 배당 · KB 기업개황.
// 합성: 삼성 기업개황(KB 표본의 법인 · 종목 · 업종 코드만 바꿈), 삼성 2025 반기 · 3분기(2026 표본의 연도 · 접수번호만 바꿈).
// samsungQ3Rcept 는 samsungDocs 의 2026 3분기 보고서 접수번호임 — **합성**: 표본의 실제 번호(20261116001482)에서 날짜 8자리만 직전 거래일(2026-11-13)로 옮김.
// 까닭: 조립 시험 세계들의 단계 날짜(2026-11-16)가 그 보고서의 실제 접수번호 날짜와 같은데, 「접수번호 날짜 < 단계 날짜」(리뷰 C7 — 사람 결정
// 2026-12-21, design D10 151) 뒤에는 실제 번호로는 그날 3분기가 보이지 않음. 실제 번호의 하루 경계는 TestAssembleLaneAKRAsOfBoundary 가 표본 그대로 봄.
const (
	samsungQ3RceptReal = "20261116001482"
	samsungQ3Rcept     = "20261113001482"
)

func samsungDocs(t *testing.T) dartDocs {
	t.Helper()
	company := strings.NewReplacer(`"corp_code":"00688996"`, `"corp_code":"00126380"`, `"stock_code":"105560"`, `"stock_code":"005930"`, `"induty_code":"64992"`, `"induty_code":"26410"`).
		Replace(string(discFixture(t, "dart-02-company-kb.json")))
	return dartDocs{status: map[string]int{}, docs: map[string][]byte{
		"corpcode":                  discFixture(t, "dart-01-corpcode-excerpt.zip"),
		"company 00126380":          []byte(company),
		"company 00688996":          discFixture(t, "dart-02-company-kb.json"),
		"fnltt 00126380 2025 11011": discFixture(t, "dart-03-fnltt-samsung-2025-11011.json"),
		"fnltt 00126380 2026 11014": bytes.ReplaceAll(discFixture(t, "dart-04-fnltt-samsung-2026-11014.json"), []byte(samsungQ3RceptReal), []byte(samsungQ3Rcept)),
		"fnltt 00126380 2026 11013": discFixture(t, "dart-09-fnltt-samsung-2026-11013.json"),
		"fnltt 00126380 2026 11012": discFixture(t, "dart-10-fnltt-samsung-2026-11012.json"),
		"fnltt 00126380 2025 11012": dartSynthPeriod(t, "dart-10-fnltt-samsung-2026-11012.json", "2026", "2025", "20260814003699", "20250814000001"),
		"fnltt 00126380 2025 11014": dartSynthPeriod(t, "dart-04-fnltt-samsung-2026-11014.json", "2026", "2025", "20261116001482", "20251114000001"),
		"alot 00126380 2025":        discFixture(t, "dart-06-alot-samsung-2025.json"),
		"fnltt 00688996 2025 11011": discFixture(t, "dart-05-fnltt-kb-2025-11011.json"),
		"fnltt 00688996 2026 11013": discFixture(t, "dart-11-fnltt-kb-2026-11013.json"),
		"fnltt 00688996 2026 11012": discFixture(t, "dart-12-fnltt-kb-2026-11012.json"),
	}}
}

// testDiscSession 은 가짜 키 · 연락처 · 메모리 전송 · 고정 시계로 세션을 엶(EDGAR 간격 대기는 건너뜀).
func testDiscSession(t *testing.T, m Market, dir string, maxCalls int, mem *discMem, at time.Time) *discSession {
	t.Helper()
	s, err := openDiscSession(m, dir, maxCalls, fakeDartKey, fakeEdgarContact, mem, func() time.Time { return at })
	if err != nil {
		t.Fatal(err)
	}
	s.c.sleep = func(time.Duration) {}
	s.wait = func(ctx context.Context, _ time.Duration) error { return ctx.Err() } // 비 JSON 재시도 대기도 건너뜀(간격은 recordWaits 로 셈)
	return s
}

var discTestAt = time.Date(2026, 11, 16, 11, 30, 0, 0, time.UTC) // 20:30 KST

// TestDiscCacheHitMakesNoCall 은 같은 키 문서를 다른 세션(같은 단계 날짜의 재개 실행)이 다시 부르지 않고(호출 0), 캐시에서 읽은 문서도 원래 해시 · 조회 시각으로
// 출처 기록에 실림을 고정함. 정기보고서는 D10 72 부터 단계 날짜 이름이라 재개는 같은 단계 날짜로 봄(다음 날은 TestDiscFinancialsAreStageDayNamed).
func TestDiscCacheHitMakesNoCall(t *testing.T) {
	dir, ctx := t.TempDir(), context.Background()
	mem := &discMem{resp: samsungDocs(t).resp}
	s1 := testDiscSession(t, MarketKR, dir, 10, mem, discTestAt)
	r1, noData, err := s1.dartFinancials(ctx, dartSamsungCorp, 2026, dartReprtQ3, "2026-11-16")
	if err != nil || noData || r1.Report.FilingID != samsungQ3Rcept {
		t.Fatalf("first fetch %+v noData %v err %v", r1.Report, noData, err)
	}
	src1 := s1.take()
	if mem.total() != 1 || len(src1) != 1 || src1[0].Endpoint != "opendart_fnltt_00126380_2026_11014_d2026-11-16" {
		t.Fatalf("first fetch calls %d sources %+v", mem.total(), src1)
	}
	s2 := testDiscSession(t, MarketKR, dir, 10, mem, discTestAt.Add(24*time.Hour))
	r2, _, err := s2.dartFinancials(ctx, dartSamsungCorp, 2026, dartReprtQ3, "2026-11-16")
	if err != nil {
		t.Fatal(err)
	}
	if mem.total() != 1 {
		t.Errorf("cached document fetched again: calls %d", mem.total())
	}
	if src2 := s2.take(); !slices.Equal(src2, src1) {
		t.Errorf("cache-hit source %+v, want the original record %+v", src2, src1)
	}
	if jsonOf(t, r1) != jsonOf(t, r2) || r2.Report.ObservedAt != src1[0].FetchedAt {
		t.Errorf("cache-hit report differs or observed_at is not the original fetch time: %+v", r2.Report)
	}
}

// TestDiscCacheNoDataIsDayKeyed 는 013 을 그날(단계 날짜)만 기억함을 고정함: 같은 날 다시 부르지 않고, 다음 날은 다시 부름(접수됐을 수 있음).
// 다음 날 접수되면 그 날짜 이름으로 쓰고(D10 72 — 정기보고서는 단계 날짜 이름) 옛 날짜 이름은 지움.
func TestDiscCacheNoDataIsDayKeyed(t *testing.T) {
	dir, ctx := t.TempDir(), context.Background()
	docs := samsungDocs(t)
	mem := &discMem{resp: docs.resp}
	get := func(day string) (bool, error) {
		s := testDiscSession(t, MarketKR, dir, 10, mem, discTestAt)
		_, noData, err := s.dartFinancials(ctx, dartSamsungCorp, 2026, dartReprtFY, day)
		return noData, err
	}
	for i, day := range []string{"2026-11-16", "2026-11-16"} {
		if noData, err := get(day); err != nil || !noData {
			t.Fatalf("%s 013 noData %v err %v", day, noData, err)
		}
		if mem.total() != 1 {
			t.Fatalf("pass %d: same-day 013 fetched again (calls %d)", i, mem.total())
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "opendart_fnltt_00126380_2026_11011_d2026-11-16.json")); err != nil {
		t.Errorf("013 not stored under the day name: %v", err)
	}
	if noData, err := get("2026-11-17"); err != nil || !noData || mem.total() != 2 {
		t.Fatalf("next day 013: noData %v err %v calls %d (want a new call)", noData, err, mem.total())
	}
	docs.docs["fnltt 00126380 2026 11011"] = dartSynthPeriod(t, "dart-03-fnltt-samsung-2025-11011.json", "2025", "2026", "20260310002820", "20270310000001")
	if noData, err := get("2026-11-18"); err != nil || noData || mem.total() != 3 {
		t.Fatalf("filed later: noData %v err %v calls %d", noData, err, mem.total())
	}
	names := discCacheNames(t, dir)
	if !slices.Equal(names, []string{"opendart_fnltt_00126380_2026_11011_d2026-11-18.json"}) {
		t.Errorf("cache files %v, want only the latest stage-day name (older day names pruned)", names)
	}
}

func discCacheNames(t *testing.T, dir string) []string {
	t.Helper()
	es, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range es {
		out = append(out, e.Name())
	}
	return out
}

// TestDiscCacheHashMismatchRefetches 는 캐시 파일의 해시가 내용과 다르면(또는 이름이 다르면) 없는 것으로 보고 다시 받아 덮어씀을 고정함.
func TestDiscCacheHashMismatchRefetches(t *testing.T) {
	dir, ctx := t.TempDir(), context.Background()
	mem := &discMem{resp: samsungDocs(t).resp}
	fetch := func() DiscReport {
		t.Helper()
		s := testDiscSession(t, MarketKR, dir, 10, mem, discTestAt)
		r, _, err := s.dartFinancials(ctx, dartSamsungCorp, 2026, dartReprtQ3, "2026-11-16")
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	want := fetch()
	p := filepath.Join(dir, "opendart_fnltt_00126380_2026_11014_d2026-11-16.json") // D10 72 — 단계 날짜 이름
	for i, corrupt := range []func(e *discCacheEntry){
		func(e *discCacheEntry) { e.Body = append(e.Body, ' ') },       // 본문만 바뀜
		func(e *discCacheEntry) { e.SHA256 = strings.Repeat("0", 64) }, // 해시만 바뀜
		func(e *discCacheEntry) { e.Name = "opendart_fnltt_x" },        // 다른 키의 파일
		func(e *discCacheEntry) { e.FetchedAt = "2026-11-16 11:30" },   // 조회 시각 모양이 RFC3339Nano 가 아님(W2a 생존 변이 c6) — 해시는 맞음
	} {
		var e discCacheEntry
		raw, err := os.ReadFile(p)
		if err != nil || json.Unmarshal(raw, &e) != nil {
			t.Fatal(err)
		}
		corrupt(&e)
		raw, _ = json.Marshal(e)
		if err := os.WriteFile(p, raw, 0o600); err != nil {
			t.Fatal(err)
		}
		if got := fetch(); mem.total() != 2+i || got.Report.FilingID != want.Report.FilingID {
			t.Errorf("corruption %d: calls %d (want refetch), report %+v", i, mem.total(), got.Report)
		}
	}
	// 고정 이름 문서(기업개황 — D10 72 뒤 날마다 받지 않는 KR 문서는 이것뿐)의 두 어긋남: 고정 이름에 「없음」 · 날짜 이름에 「없음」이 아닌 본문.
	// store 는 둘 다 이렇게 쓰지 않으므로 없는 것으로 보고 다시 받음.
	company := func() {
		t.Helper()
		s := testDiscSession(t, MarketKR, dir, 10, mem, discTestAt)
		if _, _, err := s.dartCompany(ctx, dartSamsungCorp, "2026-11-16"); err != nil {
			t.Fatal(err)
		}
	}
	company()
	cp := filepath.Join(dir, "opendart_company_00126380.json")
	for i, move := range []func(e *discCacheEntry) string{
		func(e *discCacheEntry) string { e.NoData = true; return cp },                                          // 고정 이름에 「없음」(해시는 맞음)
		func(e *discCacheEntry) string { e.Name += "_d2026-11-16"; return filepath.Join(dir, e.Name+".json") }, // 날짜 이름에 본문
	} {
		var e discCacheEntry
		raw, err := os.ReadFile(cp)
		if err != nil || json.Unmarshal(raw, &e) != nil {
			t.Fatal(err)
		}
		dst := move(&e)
		raw, _ = json.Marshal(e)
		if err := os.Remove(cp); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dst, raw, 0o600); err != nil {
			t.Fatal(err)
		}
		before := mem.total()
		company()
		if mem.total() != before+1 {
			t.Errorf("company mismatch %d: calls %d (want refetch)", i, mem.total()-before)
		}
	}
}

// TestDiscCacheSkipsTransientAndCap 은 일시 실패(5xx · 429 걸쇠)와 상한을 캐시하지 않음을 고정함 — 다음 실행이 다시 받음.
func TestDiscCacheSkipsTransientAndCap(t *testing.T) {
	dir, ctx := t.TempDir(), context.Background()
	docs := samsungDocs(t)
	mem := &discMem{resp: docs.resp}
	docs.status["fnltt 00126380 2026 11014"] = http.StatusInternalServerError
	s := testDiscSession(t, MarketKR, dir, 1, mem, discTestAt)
	if _, _, err := s.dartFinancials(ctx, dartSamsungCorp, 2026, dartReprtQ3, "2026-11-16"); !discTransient(err) {
		t.Fatalf("5xx err %v, want transient", err)
	}
	// 상한 1 을 다 씀 — 다음 문서는 요청 없이 call_cap.
	_, _, err := s.dartFinancials(ctx, dartSamsungCorp, 2026, dartReprtH1, "2026-11-16")
	if de := (*discError)(nil); !errors.As(err, &de) || de.Reason != discReasonCallCap || !discTransient(err) || mem.total() != 1 {
		t.Fatalf("cap err %v calls %d", err, mem.total())
	}
	if names := discCacheNames(t, dir); len(names) != 0 {
		t.Errorf("transient failure or cap left cache files %v", names)
	}
	if src := s.take(); len(src) != 0 {
		t.Errorf("failed fetches recorded as sources %+v", src)
	}
	delete(docs.status, "fnltt 00126380 2026 11014")
	s2 := testDiscSession(t, MarketKR, dir, 5, mem, discTestAt)
	if _, _, err := s2.dartFinancials(ctx, dartSamsungCorp, 2026, dartReprtQ3, "2026-11-16"); err != nil || mem.total() != 2 {
		t.Errorf("rerun after transient: err %v calls %d (want one new call)", err, mem.total())
	}
}

// TestDiscCacheDailyDocsAreDayKeyed 는 날마다 바뀌는 문서(corpCode · 티커 표 · submissions · companyfacts)가 단계 날짜 키라
// 같은 날은 다시 부르지 않고 다음 날은 다시 부르며, 옛 날짜 파일은 지워짐을 고정함.
func TestDiscCacheDailyDocsAreDayKeyed(t *testing.T) {
	dir, ctx := t.TempDir(), context.Background()
	mem := &discMem{resp: func(hp string, q url.Values) (int, []byte) {
		switch hp {
		case edgarWWWHost + "/files/company_tickers.json":
			return 200, discFixture(t, "edgar-01-tickers-excerpt.json")
		case edgarDataHost + "/submissions/CIK0000320193.json":
			return 200, discFixture(t, "edgar-02-submissions-aapl-excerpt.json")
		case edgarDataHost + "/api/xbrl/companyfacts/CIK0000320193.json":
			return 200, discFixture(t, "edgar-03-companyfacts-aapl-excerpt.json")
		}
		return 404, nil
	}}
	run := func(day string) {
		t.Helper()
		s := testDiscSession(t, MarketUS, dir, 10, mem, discTestAt)
		if _, err := s.edgarTickers(ctx, day); err != nil {
			t.Fatal(err)
		}
		if _, err := s.edgarSubmissions(ctx, aaplCIK, day); err != nil {
			t.Fatal(err)
		}
		if _, err := s.edgarCompanyFacts(ctx, aaplCIK, day); err != nil {
			t.Fatal(err)
		}
	}
	run("2026-12-07")
	run("2026-12-07")
	if mem.total() != 3 {
		t.Fatalf("same-day daily docs fetched again: calls %d", mem.total())
	}
	run("2026-12-08")
	if mem.total() != 6 {
		t.Fatalf("next-day daily docs not refetched: calls %d", mem.total())
	}
	want := []string{"edgar_companyfacts_0000320193_d2026-12-08.json", "edgar_submissions_0000320193_d2026-12-08.json", "edgar_tickers_d2026-12-08.json"}
	if names := discCacheNames(t, dir); !slices.Equal(names, want) {
		t.Errorf("cache files %v, want %v (old day pruned)", names, want)
	}
	if mem.ua != 6 {
		t.Errorf("contact sent as User-Agent on %d of 6 EDGAR requests", mem.ua)
	}
}

// TestDiscCacheAcceptsAccessionKey 는 접수번호 키(Form 4 원문 — W2b)가 만료 없는 고정 이름으로 캐시됨을 고정함(지금은 키를 받는지만).
func TestDiscCacheAcceptsAccessionKey(t *testing.T) {
	dir := t.TempDir()
	s := testDiscSession(t, MarketUS, dir, 10, &discMem{}, discTestAt)
	d := discDoc{group: discGroupEDGAR, kind: discDocForm4, parts: []string{"0000320193-26-000010"}}
	calls := 0
	call := func(string) error { calls++; s.tap.body = []byte("<ownershipDocument/>"); return nil }
	for _, day := range []string{"2026-12-07", "2026-12-08"} {
		if b, _, _, err := s.fetch(context.Background(), d, day, call); err != nil || string(b) != "<ownershipDocument/>" {
			t.Fatalf("%s: body %q err %v", day, b, err)
		}
	}
	if calls != 1 || !slices.Equal(discCacheNames(t, dir), []string{"edgar_form4_0000320193-26-000010.json"}) {
		t.Errorf("accession key: calls %d files %v", calls, discCacheNames(t, dir))
	}
	for _, bad := range []string{"../x", "a_b", "a.b", ""} {
		if _, _, _, err := s.fetch(context.Background(), discDoc{group: discGroupEDGAR, kind: "form4", parts: []string{bad}}, "2026-12-07", call); err == nil {
			t.Errorf("key part %q accepted", bad)
		}
	}
}

// TestDiscCacheHoldsNoSecrets 는 캐시 파일 이름 · 내용 · 출처 기록 · 오류에 가짜 키 · 연락처 · crtfc_key 가 없음을 고정함(D2).
// 양성 대조: 같은 실행에서 키가 OpenDART 요청에 실제로 실렸음. 본문에 키가 섞인 응답(합성)은 캐시에 쓰지 않음.
func TestDiscCacheHoldsNoSecrets(t *testing.T) {
	dir, ctx := t.TempDir(), context.Background()
	docs := samsungDocs(t)
	echo := []byte(`{"status":"000","corp_code":"00688996","stock_code":"105560","induty_code":"` + fakeDartKey + `"}`) // 합성 — 키를 되돌려 싣는 응답
	docs.docs["company 00688996"] = echo
	mem := &discMem{resp: docs.resp}
	s := testDiscSession(t, MarketKR, dir, 50, mem, discTestAt)
	var errs []any
	if _, err := s.dartCorpCodes(ctx, "2026-11-16"); err != nil {
		t.Fatal(err)
	}
	for _, y := range []int{2025, 2026} {
		for _, r := range []string{dartReprtFY, dartReprtQ1, dartReprtH1, dartReprtQ3} {
			_, _, err := s.dartFinancials(ctx, dartSamsungCorp, y, r, "2026-11-16")
			errs = append(errs, err)
		}
	}
	_, _, err := s.dartCompany(ctx, "00688996", "2026-11-16")
	errs = append(errs, err)
	if mem.keyed == 0 {
		t.Fatal("positive control: the key never reached a request")
	}
	discAssertClean(t, "sources", s.take())
	discAssertClean(t, "errors", errs...)
	for _, name := range discCacheNames(t, dir) {
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		for _, bad := range discForbidden() {
			if strings.Contains(name, bad) || strings.Contains(string(raw), bad) {
				t.Errorf("cache file %s leaks %q", name, bad)
			}
		}
	}
	if slices.Contains(discCacheNames(t, dir), "opendart_company_00688996.json") {
		t.Error("a body carrying the key was cached")
	}
}

// TestDiscTransientSplit 은 결정적/일시 실패 구분을 사유 · 타입으로 고정함(문구 비교 없음).
func TestDiscTransientSplit(t *testing.T) {
	de := func(reason, detail string) error {
		return &discError{Group: discGroupDART, Endpoint: "x", Reason: reason, Detail: detail}
	}
	for _, c := range []struct {
		err       error
		transient bool
	}{
		{de(discReasonSchema, ""), false}, {de(discReasonUnmeasured, ""), false}, {de(discReasonTooLarge, ""), false},
		{de(discReasonDartStatus, "013"), false}, {de(discReasonHTTP, "404"), false}, {de(discReasonHTTP, "400"), false},
		{de(discReasonHTTP, "401"), true}, {de(discReasonHTTP, "403"), true}, {de(discReasonHTTP, "429"), true},
		{de(discReasonHTTP, "500"), true}, {de(discReasonHTTP, "503"), true}, {de(discReasonDartStatus, "020"), true},
		{de(discReasonCallCap, ""), true}, {de(discReasonStopped, "http_429"), true}, {de(discReasonRedirect, "302"), true},
		{de(discReasonTimeout, ""), true}, {de(discReasonTransport, ""), true}, {de(discReasonCoverage, ""), false},
		{de(discReasonNotJSON, ""), false}, // D10 71 — 재시도 뒤에도 비 JSON 이면 그 문서만 결측
		{context.Canceled, true}, {errors.New("caller defect"), true},
		{errors.Join(errors.New("wrapped"), de(discReasonSchema, "")), false},
	} {
		if got := discTransient(c.err); got != c.transient {
			t.Errorf("discTransient(%v) = %v, want %v", c.err, got, c.transient)
		}
	}
}

// TestDiscCacheDirMustBePlain 은 캐시 경로가 심링크이거나 일반 파일이면 세션을 열지 않음을 고정함(리뷰 지적 — 가드 시험 없음).
// 대조: 없는 경로는 0700 으로 만들어 엶.
func TestDiscCacheDirMustBePlain(t *testing.T) {
	root := t.TempDir()
	link, file := filepath.Join(root, "link"), filepath.Join(root, "file")
	if err := os.Symlink(t.TempDir(), link); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{link, file} {
		if _, err := openDiscSession(MarketKR, p, 1, fakeDartKey, "", &discMem{}, time.Now); err == nil || !strings.Contains(err.Error(), "not a plain directory") && !strings.Contains(err.Error(), "not creatable") {
			t.Errorf("%s: err %v, want a refusal", filepath.Base(p), err)
		}
	}
	fresh := filepath.Join(root, "new")
	if _, err := openDiscSession(MarketKR, fresh, 1, fakeDartKey, "", &discMem{}, time.Now); err != nil {
		t.Fatalf("fresh dir: %v", err)
	}
	if fi, err := os.Lstat(fresh); err != nil || !fi.IsDir() || fi.Mode().Perm() != 0o700 {
		t.Errorf("fresh dir mode %v err %v, want 0700 dir", fi.Mode(), err)
	}
}

// TestDiscCacheIgnoresSpecialAndOversizeFiles 는 캐시 자리에 놓인 FIFO(읽기가 멎으면 안 됨) · 심링크 · 상한 넘는 파일을 없는 것으로 보고
// 다시 받아 덮어씀을 고정함(리뷰 지적 — 검사 뒤 경로를 다시 열던 자리).
func TestDiscCacheIgnoresSpecialAndOversizeFiles(t *testing.T) {
	ctx := context.Background()
	mem := &discMem{resp: samsungDocs(t).resp}
	const name = "opendart_fnltt_00126380_2026_11014_d2026-11-16.json" // W2b: 정기보고서는 단계 날짜 이름(D10 72)
	for _, c := range []struct {
		kind  string
		plant func(t *testing.T, p string)
	}{
		{"fifo", func(t *testing.T, p string) {
			if err := syscall.Mkfifo(p, 0o600); err != nil {
				t.Fatal(err)
			}
		}},
		{"fifo with a writer", func(t *testing.T, p string) {
			// 쓰는 쪽이 열려 있으면 비차단 열기 뒤 읽기가 데이터를 기다림 — 연 핸들의 일반 파일 검사가 읽기 전에 거절해야 함.
			if err := syscall.Mkfifo(p, 0o600); err != nil {
				t.Fatal(err)
			}
			w, err := os.OpenFile(p, os.O_RDWR, 0)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { w.Close() })
		}},
		{"symlink", func(t *testing.T, p string) {
			// 링크 대상은 정상 캐시 파일(이름 · 해시가 맞음) — 따라가면 적중으로 받게 됨.
			src := t.TempDir()
			if _, _, err := testDiscSession(t, MarketKR, src, 10, &discMem{resp: samsungDocs(t).resp}, discTestAt).dartFinancials(ctx, dartSamsungCorp, 2026, dartReprtQ3, "2026-11-16"); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(filepath.Join(src, name), p); err != nil {
				t.Fatal(err)
			}
		}},
		{"oversize", func(t *testing.T, p string) {
			f, err := os.Create(p)
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			if err := f.Truncate(discCacheMaxFile + 1); err != nil { // 성긴 파일 — 디스크를 쓰지 않음
				t.Fatal(err)
			}
		}},
	} {
		t.Run(c.kind, func(t *testing.T) {
			dir := t.TempDir()
			c.plant(t, filepath.Join(dir, name))
			before := mem.total()
			done := make(chan error, 1)
			go func() {
				_, _, err := testDiscSession(t, MarketKR, dir, 10, mem, discTestAt).dartFinancials(ctx, dartSamsungCorp, 2026, dartReprtQ3, "2026-11-16")
				done <- err
			}()
			select {
			case err := <-done:
				if err != nil {
					t.Fatal(err)
				}
			case <-time.After(10 * time.Second):
				t.Fatal("cache read blocked on a special file")
			}
			if mem.total() != before+1 {
				t.Errorf("calls %d, want a refetch", mem.total()-before)
			}
			if fi, err := os.Lstat(filepath.Join(dir, name)); err != nil || !fi.Mode().IsRegular() || fi.Size() > discCacheMaxFile {
				t.Errorf("planted %s not replaced by a regular cache file: %v %v", c.kind, fi, err)
			}
		})
	}
}

// TestDiscCachePruneIgnoresGlobCharsInPath 는 캐시 경로에 [ ] 가 있어도 지난 날짜 파일을 지우고, 패턴으로 읽으면 맞게 되는 형제 디렉터리
// (c[1] → c1)의 파일은 건드리지 않음을 고정함(리뷰 지적 — Glob 에 경로를 그대로 넣던 자리).
func TestDiscCachePruneIgnoresGlobCharsInPath(t *testing.T) {
	ctx, root := context.Background(), t.TempDir()
	dir, sibling := filepath.Join(root, "c[1]"), filepath.Join(root, "c1")
	if err := os.Mkdir(sibling, 0o700); err != nil {
		t.Fatal(err)
	}
	keep := filepath.Join(sibling, "opendart_corpcode_d2026-11-13.json")
	if err := os.WriteFile(keep, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	// 같은 접두어지만 날짜 꼴이 아닌 이름(다른 키의 파일일 수 있음)은 지우지 않음.
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(dir, "opendart_corpcode_dother.json")
	if err := os.WriteFile(other, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	mem := &discMem{resp: samsungDocs(t).resp}
	for _, day := range []string{"2026-11-13", "2026-11-16"} {
		if _, err := testDiscSession(t, MarketKR, dir, 10, mem, discTestAt).dartCorpCodes(ctx, day); err != nil {
			t.Fatalf("%s: %v", day, err)
		}
	}
	if names := discCacheNames(t, dir); !slices.Equal(names, []string{"opendart_corpcode_d2026-11-16.json", "opendart_corpcode_dother.json"}) {
		t.Errorf("cache files %v, want only the latest day plus the non-date name", names)
	}
	if _, err := os.Stat(keep); err != nil {
		t.Errorf("sibling directory file removed: %v", err)
	}
}
