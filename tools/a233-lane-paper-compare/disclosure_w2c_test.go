package main

// disclosure_w2c_test.go 는 W2c(사람 결정 D10 72 · design 「D12 추가 3」)의 공시 세션 규칙을 고정함:
// 메우기 단계는 캐시만 읽음(HTTP 시도 0 · 대기 0) — 그 단계 날짜 이름의 원문만, 없으면 <문서>_backfill_no_original ·
// 기업개황은 수집일(시장 현지 날짜)이 단계 날짜 이하이고 30일 안인 것만 · 미래 fetched_at 은 없는 것으로 봄 ·
// Form 4 원문은 만료 없음(W2b 생존 변이 t2) · 본문 없는 schema 오류는 재시도하지 않음(생존 변이 n8).
// 실호출 0 — 요청은 discMem(메모리 가짜 전송)이 받음.

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// discBackfillErr 는 err 가 「메우기 · 원문 없음」 결정적 결측인지와 그 기록 사유를 돌려줌.
func discBackfillErr(t *testing.T, doc string, err error) bool {
	t.Helper()
	why, ok := discMissReason(doc, err)
	return ok && why == doc+"_"+disclosureGapBackfill
}

// TestDiscBackfillReadsOnlyStageDayOriginals 는 메우기 세션이 캐시만 읽음을 고정함:
//   - 그 단계 날짜 이름의 원문이 있으면 호출 0 으로 읽고 원래 해시 · 시각으로 출처에 실음(013 「없음」 기록도 그대로).
//   - 없으면 받지 않고(HTTP 시도 0 · 재시도 대기 0) fnltt_backfill_no_original — 다른 날짜(오늘 · 다음 날) 이름의 원문은 읽지 않음.
func TestDiscBackfillReadsOnlyStageDayOriginals(t *testing.T) {
	dir, ctx := t.TempDir(), context.Background()
	mem := &discMem{resp: samsungDocs(t).resp}
	fwd := testDiscSession(t, MarketKR, dir, 10, mem, discTestAt) // 앞으로 도는 단계(2026-11-16)가 원문을 받아 둠
	if _, _, err := fwd.dartFinancials(ctx, dartSamsungCorp, 2026, dartReprtQ3, "2026-11-16"); err != nil {
		t.Fatal(err)
	}
	if _, noData, err := fwd.dartFinancials(ctx, dartSamsungCorp, 2026, dartReprtFY, "2026-11-16"); err != nil || !noData {
		t.Fatalf("013 noData %v err %v", noData, err)
	}
	orig := fwd.take()
	calls := mem.total()
	// 메우기 세션(시계는 나중) — 같은 단계 날짜의 원문은 읽음.
	bf := testDiscSession(t, MarketKR, dir, 10, mem, discTestAt.Add(72*time.Hour))
	bf.backfill = true
	waits := recordWaits(bf)
	r, noData, err := bf.dartFinancials(ctx, dartSamsungCorp, 2026, dartReprtQ3, "2026-11-16")
	if err != nil || noData || r.Report.FilingID != "20261116001482" {
		t.Fatalf("backfill read of the stage-day original: %+v noData %v err %v", r.Report, noData, err)
	}
	if _, noData, err := bf.dartFinancials(ctx, dartSamsungCorp, 2026, dartReprtFY, "2026-11-16"); err != nil || !noData {
		t.Errorf("backfill read of the stage-day 013: noData %v err %v", noData, err)
	}
	if src := bf.take(); !slices.Equal(src, orig) {
		t.Errorf("backfill sources %+v, want the original records %+v", src, orig)
	}
	// 다른 날짜(앞 거래일 11-13)는 그날 원문이 없음 → 받지 않고 결측. 캐시에 있는 11-16(오늘 KST) 원문을 대신 읽지 않음.
	for _, reprt := range []string{dartReprtQ3, dartReprtH1} {
		_, _, err := bf.dartFinancials(ctx, dartSamsungCorp, 2026, reprt, "2026-11-13")
		if !discBackfillErr(t, discDocFnltt, err) || discTransient(err) {
			t.Errorf("backfill %s on 2026-11-13: err %v, want fnltt_backfill_no_original (deterministic)", reprt, err)
		}
	}
	if mem.total() != calls || len(*waits) != 0 {
		t.Errorf("backfill made %d HTTP attempts and %d waits, want 0 and 0", mem.total()-calls, len(*waits))
	}
	if src := bf.take(); len(src) != 0 {
		t.Errorf("missing originals recorded as sources %+v", src)
	}
	// 시장 전체 표도 같음: 그날 이름 원문이 없으면 받지 않음.
	if _, err := bf.dartCorpCodes(ctx, "2026-11-13"); !discBackfillErr(t, discDocCorpCode, err) || mem.total() != calls {
		t.Errorf("backfill corpCode: err %v calls %d", err, mem.total()-calls)
	}
}

// TestDiscBackfillCompanyAsOf 는 메우기의 기업개황 읽기를 고정함: 수집 시각을 시장 현지 날짜(KST)로 바꾼 값이 단계 날짜 이하이고
// 단계 날짜 − 30일 이상인 것만 읽음(그날 몰랐던 값 · 너무 낡은 값은 결측). 수집 시각 2026-11-16 23:30 UTC = 11-17 08:30 KST —
// UTC 날짜(11-16)로 보면 11-16 단계에 읽혀 버리는 자리.
func TestDiscBackfillCompanyAsOf(t *testing.T) {
	dir, ctx := t.TempDir(), context.Background()
	mem := &discMem{resp: samsungDocs(t).resp}
	got := time.Date(2026, 11, 16, 23, 30, 0, 0, time.UTC)
	if _, _, err := testDiscSession(t, MarketKR, dir, 10, mem, got).dartCompany(ctx, dartSamsungCorp, "2026-11-17"); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		day string
		hit bool
	}{
		{"2026-11-16", false}, // 수집일(KST 11-17)보다 이른 단계 — 그날 몰랐던 값
		{"2026-11-17", true},  // 수집 당일
		{"2026-12-17", true},  // 단계 날짜 − 30일 = 11-17
		{"2026-12-18", false}, // 31일
	} {
		bf := testDiscSession(t, MarketKR, dir, 10, mem, time.Date(2027, 1, 10, 0, 0, 0, 0, time.UTC))
		bf.backfill = true
		_, _, err := bf.dartCompany(ctx, dartSamsungCorp, c.day)
		if c.hit && err != nil || !c.hit && !discBackfillErr(t, discDocCompany, err) {
			t.Errorf("backfill company on %s: err %v, want hit %v", c.day, err, c.hit)
		}
	}
	if mem.total() != 1 {
		t.Errorf("backfill company made %d HTTP attempts, want 0", mem.total()-1)
	}
}

// TestDiscCompanyFutureFetchedAtIsAbsent 는 기업개황 fetched_at 이 지금보다 미래면(시계 되감김 · 손댄 캐시) 없는 것으로 봄을 고정함:
// 앞으로 도는 단계는 다시 받고(만료 계산이 음수라 영영 안 지워지는 것을 막음), 메우기는 읽지 않음. 대조: 같은 시각이면 적중.
func TestDiscCompanyFutureFetchedAtIsAbsent(t *testing.T) {
	dir, ctx := t.TempDir(), context.Background()
	mem := &discMem{resp: samsungDocs(t).resp}
	later := discTestAt.Add(48 * time.Hour)
	if _, _, err := testDiscSession(t, MarketKR, dir, 10, mem, later).dartCompany(ctx, dartSamsungCorp, "2026-11-18"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := testDiscSession(t, MarketKR, dir, 10, mem, later).dartCompany(ctx, dartSamsungCorp, "2026-11-18"); err != nil || mem.total() != 1 {
		t.Fatalf("control (same clock): err %v calls %d, want a hit", err, mem.total())
	}
	bf := testDiscSession(t, MarketKR, dir, 10, mem, discTestAt) // 시계가 48시간 되감김
	bf.backfill = true
	if _, _, err := bf.dartCompany(ctx, dartSamsungCorp, "2026-11-18"); !discBackfillErr(t, discDocCompany, err) || mem.total() != 1 {
		t.Errorf("backfill with a future fetched_at: err %v calls %d, want backfill miss and no call", err, mem.total())
	}
	if _, _, err := testDiscSession(t, MarketKR, dir, 10, mem, discTestAt).dartCompany(ctx, dartSamsungCorp, "2026-11-16"); err != nil || mem.total() != 2 {
		t.Errorf("forward with a future fetched_at: err %v calls %d, want one refetch", err, mem.total())
	}
}

// TestDiscForm4OriginalNeverExpires 는 W2b 생존 변이 t2: Form 4 원문(접수번호 고정 이름)은 기업개황의 30일 만료를 받지 않음을 고정함 —
// 받은 지 60일 뒤 같은 단계를 다시 조립해도 Form 4 호출 0(날짜 이름 문서도 같은 단계 날짜라 0).
func TestDiscForm4OriginalNeverExpires(t *testing.T) {
	dir, ctx := t.TempDir(), context.Background()
	mem := &discMem{resp: usAAPLDocs(t, nil)}
	in := usAAPLWorld(t, "2026-12-07")
	s, _ := usSession(t, dir, mem, usFutureSynth, nil)
	if err := (laneADisc{}).Assemble(ctx, s, &in); err != nil {
		t.Fatal(err)
	}
	if n := mem.calls("/Archives/"); n != 5 {
		t.Fatalf("first run form 4 calls %d, want 5", n)
	}
	again := usAAPLWorld(t, "2026-12-07")
	s2 := testDiscSession(t, MarketUS, dir, 50, mem, discTestAt.Add(60*24*time.Hour))
	s2.future = func(string) ([]string, error) { return usFutureSynth, nil }
	if err := (laneADisc{}).Assemble(ctx, s2, &again); err != nil {
		t.Fatal(err)
	}
	if n := mem.calls("/Archives/"); n != 5 || form4Of(t, again, "AAPL").Status != Form4StatusOK {
		t.Errorf("60 days later: form 4 calls %d (want 5 — no new call), record %+v", n, form4Of(t, again, "AAPL"))
	}
}

// TestDiscSchemaWithoutBodyIsNotRetried 는 W2b 생존 변이 n8: 붙잡은 200 본문이 없는 schema 오류는 비 JSON 재시도 대상이 아님을 고정함.
// 생산 읽기 함수는 200 본문을 거친 뒤에만 schema 를 내므로 이 모양은 읽기 함수를 대신한 call 로만 만들 수 있음(합성).
func TestDiscSchemaWithoutBodyIsNotRetried(t *testing.T) {
	s := testDiscSession(t, MarketUS, t.TempDir(), 10, &discMem{}, discTestAt)
	waits := recordWaits(s)
	n := 0
	_, _, _, err := s.fetch(context.Background(), discDoc{group: discGroupEDGAR, kind: discDocSubmissions, parts: []string{"0000320193"}, daily: true}, "2026-12-07",
		func(string) error {
			n++
			return discFail(&s.c.edgar, edgarDataHost+"/x", discReasonSchema, "synthetic")
		})
	var de *discError
	if !errors.As(err, &de) || de.Reason != discReasonSchema || n != 1 || len(*waits) != 0 {
		t.Errorf("err %v calls %d waits %v, want schema after one call and no retry", err, n, *waits)
	}
}

// TestDiscCacheOnlyDirMissing 는 캐시 디렉터리 없이 연 캐시 전용 세션(KR 체결 회차가 --disclosure-cache 없이 신호 단계를 메움)이
// 아무 파일도 읽지 않고(현재 디렉터리의 같은 이름 파일 포함) 결측을 돌려줌을 고정함.
func TestDiscCacheOnlyDirMissing(t *testing.T) {
	wd := t.TempDir()
	docs := samsungDocs(t) // 표본은 패키지 디렉터리 기준 상대 경로 — 디렉터리를 옮기기 전에 읽음
	t.Chdir(wd)
	// 현재 디렉터리에 같은 이름 파일을 둠 — 빈 디렉터리 경로가 상대 경로로 풀리면 이것을 읽음.
	src := testDiscSession(t, MarketKR, wd, 10, &discMem{resp: docs.resp}, discTestAt)
	if _, err := src.dartCorpCodes(context.Background(), "2026-11-16"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(wd, "opendart_corpcode_d2026-11-16.json")); err != nil {
		t.Fatal(err)
	}
	s, err := openCacheOnlySession(MarketKR, "", func() time.Time { return discTestAt })
	if err != nil {
		t.Fatal(err)
	}
	s.backfill = true
	if _, err := s.dartCorpCodes(context.Background(), "2026-11-16"); !discBackfillErr(t, discDocCorpCode, err) {
		t.Errorf("cache-only session without a directory: err %v, want corpcode_backfill_no_original", err)
	}
}

// TestDiscCacheOnlySessionShape 는 캐시 전용 세션(KR 체결 회차의 메우기)이 키 · 연락처 없이 열리고, 요청이 나갈 자리가 없음을 고정함:
// 전송은 discNoTransport, 두 출처 다 걸쇠 cache_only, 캐시에 쓰면 안 되는 값 0. 캐시 경로가 없거나 일반 디렉터리가 아니면 오류
// (오타 난 --disclosure-cache 가 조용히 전원 결측으로 단계를 굳히지 않게 — gstack 리뷰 testing 지적).
func TestDiscCacheOnlySessionShape(t *testing.T) {
	dir := t.TempDir()
	now := func() time.Time { return discTestAt }
	s, err := openCacheOnlySession(MarketKR, dir, now)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := s.tap.base.(discNoTransport); !ok || s.c.dart.stopped != "cache_only" || s.c.edgar.stopped != "cache_only" ||
		s.c.dartKey != "" || len(s.secrets) != 0 || s.dir != dir || s.market != MarketKR {
		t.Errorf("cache-only session %+v client %+v", s, s.c)
	}
	file := filepath.Join(dir, "f")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{filepath.Join(dir, "nope"), file} {
		if _, err := openCacheOnlySession(MarketKR, bad, now); err == nil {
			t.Errorf("cache-only session opened on %s, want an error", bad)
		}
	}
	if _, err := openCacheOnlySession(Market("JP"), dir, now); err == nil {
		t.Error("cache-only session opened for an unknown market")
	}
}

// TestDiscLimitAndAuthClauses 는 한도 · 인증 가름의 갈래를 하나씩 고정함(gstack 리뷰 testing — OR 갈래마다 못 박기):
// 직접 응답(429 · 020 · 401 · 403)과 그 걸쇠가 막은 뒤 요청(group_stopped http_429 · dart_020 · http_401 · http_403)을 따로 잼.
// 걸쇠 뒤 인증 갈래는 조립기 경로로는 닿지 않음(첫 401 · 403 이 이미 단계를 버림) — 방어용이라 함수로 잼.
func TestDiscLimitAndAuthClauses(t *testing.T) {
	for _, c := range []struct {
		reason, detail string
		limit, auth    bool
	}{
		{discReasonCallCap, "", true, false},
		{discReasonHTTP, "429", true, false},
		{discReasonDartStatus, dartStatusLimit, true, false},
		{discReasonStopped, "http_429", true, false},
		{discReasonStopped, "dart_" + dartStatusLimit, true, false},
		{discReasonHTTP, "401", false, true},
		{discReasonHTTP, "403", false, true},
		{discReasonStopped, "http_401", false, true},
		{discReasonStopped, "http_403", false, true},
		{discReasonHTTP, "503", false, false},
		{discReasonDartStatus, "800", false, false},
		{discReasonStopped, "dart_800", false, false},
		{discReasonStopped, "cache_only", false, false},
		{discReasonTransport, "", false, false},
	} {
		de := &discError{Group: discGroupEDGAR, Endpoint: "x", Reason: c.reason, Detail: c.detail}
		if got := discLimit(fmt.Errorf("wrapped: %w", de)); got != c.limit {
			t.Errorf("discLimit(%s %s) = %v, want %v", c.reason, c.detail, got, c.limit)
		}
		if got := discAuth(de); got != c.auth {
			t.Errorf("discAuth(%s %s) = %v, want %v", c.reason, c.detail, got, c.auth)
		}
	}
	if discLimit(errors.New("not a discError")) {
		t.Error("a non-discError counted as a limit")
	}
}
