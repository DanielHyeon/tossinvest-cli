package main

// disclosure_w2b_test.go 는 W2b 의 문서 캐시 · 세션 변경을 고정함(사람 결정 D10 71 · D10 72):
// 200 비 JSON 본문의 문서 단위 재시도(1 · 2 · 4초, 최대 4 시도 — 실제로 자지 않고 요청한 간격만 셈) · 정기보고서 · 배당의 단계 날짜 이름 ·
// 기업개황 30일 만료. 실호출 0 — 요청은 discMem(메모리 가짜 전송)이 받음. 비 JSON 본문은 전부 **합성**.

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// discHTMLSynth 는 200 으로 온 비 JSON 본문임 — **합성**(점검 페이지 같은 HTML). 실응답 표본이 아님.
const discHTMLSynth = "<html><body>합성 — maintenance</body></html>"

// recordWaits 는 세션의 재시도 대기를 요청 간격 기록으로 바꿈(자지 않음).
func recordWaits(s *discSession) *[]time.Duration {
	var got []time.Duration
	s.wait = func(ctx context.Context, d time.Duration) error {
		got = append(got, d)
		return ctx.Err()
	}
	return &got
}

// flaky 는 같은 키의 n 번째 요청까지 비 JSON 을 돌려주고 그 뒤로는 base 를 따르는 응답표임.
func flaky(base func(string, url.Values) (int, []byte), match string, n int) func(string, url.Values) (int, []byte) {
	seen := 0
	return func(hp string, q url.Values) (int, []byte) {
		if strings.Contains(hp+"?"+q.Encode(), match) {
			seen++
			if seen <= n {
				return http.StatusOK, []byte(discHTMLSynth)
			}
		}
		return base(hp, q)
	}
}

// TestDiscNotJSONRetriesPerDocument 는 D10 71 의 재시도 규칙을 고정함:
// 둘째 시도에 JSON 이면 결측 아님 · 캐시에는 그 JSON 본문만 · 대기 [1s];
// 네 시도 다 비 JSON 이면 not_json(결정적 — 그 문서만 결측) · 대기 [1s 2s 4s] · 요청 4 · 캐시 파일 없음;
// JSON 인데 모양만 다르면 재시도 없음(요청 1, schema); 재시도 도중 공시 상한이면 call_cap(일시 — 단계 미기록), 캐시 없음;
// 대기 중 ctx 취소면 ctx 오류(일시); corpCode(zip — JSON 아님)는 재시도 대상이 아님.
func TestDiscNotJSONRetriesPerDocument(t *testing.T) {
	ctx := context.Background()
	const company = "company.json?corp_code=00126380"
	t.Run("second attempt JSON", func(t *testing.T) {
		dir := t.TempDir()
		mem := &discMem{resp: flaky(samsungDocs(t).resp, company, 1)}
		s := testDiscSession(t, MarketKR, dir, 10, mem, discTestAt)
		waits := recordWaits(s)
		co, noData, err := s.dartCompany(ctx, dartSamsungCorp, "2026-11-16")
		if err != nil || noData || co.IndustryCode != "26410" {
			t.Fatalf("company %+v noData %v err %v", co, noData, err)
		}
		if mem.calls(company) != 2 || !slices.Equal(*waits, []time.Duration{time.Second}) {
			t.Errorf("calls %d waits %v, want 2 and [1s]", mem.calls(company), *waits)
		}
		raw, err := os.ReadFile(filepath.Join(dir, "opendart_company_00126380.json"))
		var e discCacheEntry
		if err != nil || json.Unmarshal(raw, &e) != nil || !json.Valid(e.Body) || strings.Contains(string(e.Body), "html") {
			t.Errorf("cache entry err %v body %q — only the valid JSON body may be cached", err, e.Body)
		}
	})
	t.Run("four attempts not JSON", func(t *testing.T) {
		dir := t.TempDir()
		mem := &discMem{resp: flaky(samsungDocs(t).resp, company, 4)}
		s := testDiscSession(t, MarketKR, dir, 10, mem, discTestAt)
		waits := recordWaits(s)
		_, _, err := s.dartCompany(ctx, dartSamsungCorp, "2026-11-16")
		var de *discError
		if !errors.As(err, &de) || de.Reason != discReasonNotJSON || discTransient(err) {
			t.Fatalf("err %v, want deterministic %s", err, discReasonNotJSON)
		}
		if why, ok := discMissReason(discDocCompany, err); !ok || why != "company_not_json" {
			t.Errorf("miss reason %q %v, want company_not_json", why, ok)
		}
		if mem.calls(company) != 4 || !slices.Equal(*waits, []time.Duration{time.Second, 2 * time.Second, 4 * time.Second}) {
			t.Errorf("calls %d waits %v, want 4 and [1s 2s 4s]", mem.calls(company), *waits)
		}
		if names := discCacheNames(t, dir); len(names) != 0 {
			t.Errorf("non-JSON body cached: %v", names)
		}
		discAssertClean(t, "not_json error", err)
		if src := s.take(); len(src) != 0 {
			t.Errorf("failed document recorded as a source: %+v", src)
		}
	})
	t.Run("JSON wrong shape not retried", func(t *testing.T) {
		docs := samsungDocs(t)
		docs.docs["company 00126380"] = []byte(`{"status":"000","corp_code":"00126380"}`) // 합성 — 모양 불일치(JSON)
		mem := &discMem{resp: docs.resp}
		s := testDiscSession(t, MarketKR, t.TempDir(), 10, mem, discTestAt)
		waits := recordWaits(s)
		_, _, err := s.dartCompany(ctx, dartSamsungCorp, "2026-11-16")
		var de *discError
		if !errors.As(err, &de) || de.Reason != discReasonSchema || mem.calls(company) != 1 || len(*waits) != 0 {
			t.Errorf("err %v calls %d waits %v, want schema with one call and no wait", err, mem.calls(company), *waits)
		}
	})
	t.Run("cap during retries", func(t *testing.T) {
		dir := t.TempDir()
		mem := &discMem{resp: flaky(samsungDocs(t).resp, company, 4)}
		s := testDiscSession(t, MarketKR, dir, 2, mem, discTestAt)
		recordWaits(s)
		_, _, err := s.dartCompany(ctx, dartSamsungCorp, "2026-11-16")
		var de *discError
		if !errors.As(err, &de) || de.Reason != discReasonCallCap || !discTransient(err) || mem.total() != 2 || s.c.dart.calls != 2 {
			t.Errorf("err %v calls %d counted %d, want call_cap after 2 counted attempts", err, mem.total(), s.c.dart.calls)
		}
		if names := discCacheNames(t, dir); len(names) != 0 {
			t.Errorf("cache files %v", names)
		}
	})
	t.Run("cancel during wait", func(t *testing.T) {
		mem := &discMem{resp: flaky(samsungDocs(t).resp, company, 4)}
		s := testDiscSession(t, MarketKR, t.TempDir(), 10, mem, discTestAt)
		cctx, cancel := context.WithCancel(ctx)
		s.wait = func(context.Context, time.Duration) error { cancel(); return context.Canceled }
		_, _, err := s.dartCompany(cctx, dartSamsungCorp, "2026-11-16")
		if !errors.Is(err, context.Canceled) || !discTransient(err) || mem.total() != 1 {
			t.Errorf("err %v calls %d, want context.Canceled after one call", err, mem.total())
		}
	})
	t.Run("default wait honours ctx", func(t *testing.T) {
		cctx, cancel := context.WithCancel(ctx)
		cancel()
		start := time.Now()
		if err := discWaitCtx(cctx, time.Hour); !errors.Is(err, context.Canceled) || time.Since(start) > time.Minute {
			t.Errorf("discWaitCtx on a cancelled ctx: err %v after %v", err, time.Since(start))
		}
		if err := discWaitCtx(ctx, time.Millisecond); err != nil {
			t.Errorf("discWaitCtx 1ms: %v", err)
		}
	})
	t.Run("corpCode zip not retried", func(t *testing.T) {
		docs := samsungDocs(t)
		docs.docs["corpcode"] = []byte(discHTMLSynth)
		mem := &discMem{resp: docs.resp}
		s := testDiscSession(t, MarketKR, t.TempDir(), 10, mem, discTestAt)
		waits := recordWaits(s)
		if _, err := s.dartCorpCodes(ctx, "2026-11-16"); err == nil || mem.total() != 1 || len(*waits) != 0 {
			t.Errorf("corpCode non-zip: err %v calls %d waits %v, want one call, no retry", err, mem.total(), *waits)
		}
	})
	t.Run("EDGAR JSON docs retried", func(t *testing.T) {
		mem := &discMem{resp: func(hp string, q url.Values) (int, []byte) { return http.StatusOK, []byte(discHTMLSynth) }}
		s := testDiscSession(t, MarketUS, t.TempDir(), 20, mem, discTestAt)
		waits := recordWaits(s)
		for _, call := range []func() error{
			func() error { _, err := s.edgarTickers(ctx, "2026-12-07"); return err },
			func() error { _, err := s.edgarSubmissions(ctx, aaplCIK, "2026-12-07"); return err },
			func() error { _, err := s.edgarCompanyFacts(ctx, aaplCIK, "2026-12-07"); return err },
		} {
			var de *discError
			if err := call(); !errors.As(err, &de) || de.Reason != discReasonNotJSON {
				t.Errorf("err %v, want not_json", err)
			}
		}
		if mem.total() != 12 || len(*waits) != 9 {
			t.Errorf("calls %d waits %d, want 12 and 9", mem.total(), len(*waits))
		}
	})
}

// TestDiscFinancialsAreStageDayNamed 는 D10 72 를 고정함: 정기보고서(fnltt) · 배당(alot)은 단계 날짜 이름이라 같은 단계 날짜의 재개 실행은 호출 0,
// 단계 날짜가 바뀌면 같은 법인 · 연도 · 보고서라도 다시 받고(호출 수) 새 해시 · 조회 시각이 출처에 실리며 옛 날짜 파일은 지워짐.
func TestDiscFinancialsAreStageDayNamed(t *testing.T) {
	dir, ctx := t.TempDir(), context.Background()
	docs := samsungDocs(t)
	mem := &discMem{resp: docs.resp}
	get := func(at time.Time, day string) []SourceRecord {
		t.Helper()
		s := testDiscSession(t, MarketKR, dir, 10, mem, at)
		if _, _, err := s.dartFinancials(ctx, dartSamsungCorp, 2026, dartReprtQ3, day); err != nil {
			t.Fatal(err)
		}
		if _, _, err := s.dartDPS(ctx, dartSamsungCorp, 2025, day); err != nil {
			t.Fatal(err)
		}
		return s.take()
	}
	src1 := get(discTestAt, "2026-11-16")
	if mem.total() != 2 || len(src1) != 2 || src1[0].Endpoint != "opendart_fnltt_00126380_2026_11014_d2026-11-16" || src1[1].Endpoint != "opendart_alot_00126380_2025_11011_d2026-11-16" {
		t.Fatalf("first stage day: calls %d sources %+v", mem.total(), src1)
	}
	if again := get(discTestAt.Add(time.Hour), "2026-11-16"); mem.total() != 2 || !slices.Equal(again, src1) {
		t.Errorf("same stage day resume: calls %d sources %+v, want 0 new calls and the original records", mem.total(), again)
	}
	// 다음 단계 날짜: 같은 보고서라도 다시 받음. 본문을 바꿔 새 해시가 실리는지 봄(합성 — 공백 하나 더함, 값은 그대로).
	docs.docs["fnltt 00126380 2026 11014"] = append(append([]byte(nil), docs.docs["fnltt 00126380 2026 11014"]...), ' ')
	docs.docs["alot 00126380 2025"] = append(append([]byte(nil), docs.docs["alot 00126380 2025"]...), ' ')
	at2 := discTestAt.Add(24 * time.Hour)
	src2 := get(at2, "2026-11-17")
	if mem.total() != 4 {
		t.Fatalf("next stage day: calls %d, want 4 (both documents refetched)", mem.total())
	}
	for i, r := range src2 {
		if r.SHA256 == src1[i].SHA256 || r.FetchedAt != at2.UTC().Format(time.RFC3339Nano) || !strings.HasSuffix(r.Endpoint, "_d2026-11-17") {
			t.Errorf("next-day source %+v, want a new hash, fetched_at %s and the new day name (old %+v)", r, at2.UTC().Format(time.RFC3339Nano), src1[i])
		}
	}
	want := []string{"opendart_alot_00126380_2025_11011_d2026-11-17.json", "opendart_fnltt_00126380_2026_11014_d2026-11-17.json"}
	if names := discCacheNames(t, dir); !slices.Equal(names, want) {
		t.Errorf("cache files %v, want %v (old day pruned)", names, want)
	}
}

// TestDiscCompanyTTL 는 기업개황 30일 만료(사람 결정 D10 71, fetched_at 기준)를 고정함: 「만료」 = 지금 − fetched_at 이 30일을 **넘음**.
// 정확히 30일은 적중(호출 0), 30일 + 1ns 는 다시 받아 덮어쓰고 새 해시 · 조회 시각이 출처에 실림. 단계 날짜와 무관함(같은 단계 날짜로 봄).
func TestDiscCompanyTTL(t *testing.T) {
	dir, ctx := t.TempDir(), context.Background()
	docs := samsungDocs(t)
	mem := &discMem{resp: docs.resp}
	get := func(at time.Time) []SourceRecord {
		t.Helper()
		s := testDiscSession(t, MarketKR, dir, 10, mem, at)
		if _, _, err := s.dartCompany(ctx, dartSamsungCorp, "2026-11-16"); err != nil {
			t.Fatal(err)
		}
		return s.take()
	}
	src1 := get(discTestAt)
	if hit := get(discTestAt.Add(discCompanyTTL)); mem.total() != 1 || !slices.Equal(hit, src1) {
		t.Errorf("exactly 30 days: calls %d sources %+v, want a cache hit", mem.total(), hit)
	}
	docs.docs["company 00126380"] = append(append([]byte(nil), docs.docs["company 00126380"]...), ' ') // 합성 — 공백 하나
	at := discTestAt.Add(discCompanyTTL + time.Nanosecond)
	src := get(at)
	if mem.total() != 2 || len(src) != 1 || src[0].SHA256 == src1[0].SHA256 || src[0].FetchedAt != at.UTC().Format(time.RFC3339Nano) || src[0].Endpoint != "opendart_company_00126380" {
		t.Errorf("30 days + 1ns: calls %d sources %+v, want a refetch with the new hash and time", mem.total(), src)
	}
	if again := get(at.Add(time.Hour)); mem.total() != 2 || !slices.Equal(again, src) {
		t.Errorf("after refetch: calls %d sources %+v, want the overwritten entry to hit", mem.total(), again)
	}
	if discCompanyTTL != 30*24*time.Hour {
		t.Errorf("company TTL %v, want 30 days (D10 71)", discCompanyTTL)
	}
}
