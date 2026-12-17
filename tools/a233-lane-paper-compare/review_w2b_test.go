package main

// review_w2b_test.go 는 W2b gstack 리뷰 · 자기 변이에서 나온 빈 곳을 고정함: Form 4(XML) 원문은 비 JSON 재시도 대상이 아니고 해석 못 하면 캐시하지 않음,
// 실적 추정 짝짓기의 같은 거리 규칙(이른 추정 · 이른 접수), 재시도 대기 오류는 ctx 취소가 아니어도 그대로 멈춤.
// 입력은 기존 픽스처와 손으로 만든 합성 날짜(합성).

import (
	"context"
	"errors"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"
)

// TestAssembleLaneAUSForm4UnparsableNotRetriedNorCached 는 200 인데 해석 못 하는 Form 4 원문이 한 번만 불리고(비 JSON 재시도 없음 · 대기 0),
// 그 종목 Form 4 가 form4_schema 확인 불가이며, 그 접수번호 캐시 파일이 생기지 않음을 고정함.
// 양성 대조: 같은 세계를 정상 응답으로 돌리면 그 접수번호 캐시 파일이 생김(이름 맞춤이 눈멀지 않음).
func TestAssembleLaneAUSForm4UnparsableNotRetriedNorCached(t *testing.T) {
	p := "/Archives/edgar/data/320193/000114036126046868/form4.xml"
	cachedAccn := func(dir string) bool {
		return slices.ContainsFunc(discCacheNames(t, dir), func(n string) bool { return strings.Contains(n, "form4") && strings.Contains(n, "046868") })
	}
	ok := t.TempDir()
	in := usAAPLWorld(t, "2026-12-07")
	s, _ := usSession(t, ok, &discMem{resp: usAAPLDocs(t, nil)}, usFutureSynth, nil)
	if err := (laneADisc{}).Assemble(context.Background(), s, &in); err != nil || !cachedAccn(ok) {
		t.Fatalf("positive control: err %v cache %v", err, discCacheNames(t, ok))
	}
	base := usAAPLDocs(t, nil)
	mem := &discMem{resp: func(hp string, q url.Values) (int, []byte) {
		if hp == edgarWWWHost+p {
			return 200, []byte(discHTMLSynth)
		}
		return base(hp, q)
	}}
	dir := t.TempDir()
	in = usAAPLWorld(t, "2026-12-07")
	s, _ = usSession(t, dir, mem, usFutureSynth, nil)
	waits := recordWaits(s)
	if err := (laneADisc{}).Assemble(context.Background(), s, &in); err != nil {
		t.Fatal(err)
	}
	if f := form4Of(t, in, "AAPL"); f.Status != Form4StatusUnavailable || f.Reason != "form4_schema" {
		t.Errorf("unparsable form 4: %+v", f)
	}
	if n := mem.calls(p); n != 1 || len(*waits) != 0 {
		t.Errorf("unparsable form 4 calls %d waits %v, want 1 call and no retry", n, *waits)
	}
	if cachedAccn(dir) {
		t.Errorf("unparsable form 4 cached: %v", discCacheNames(t, dir))
	}
}

// TestUSEarnRecordTieBreaks 는 usEarnRecord 의 같은 거리 규칙을 고정함(합성 날짜):
//   - 실제 접수일 G 가 두 추정일에서 같은 거리면 이른 추정일에 짝지어짐(2025-12-03 은 추정 12-02 · 12-04 에서 1일).
//   - 한 추정일에 짝지어진 G 둘이 같은 거리면 이른 G 를 씀(추정 2025-12-10 에 12-09 · 12-11).
func TestUSEarnRecordTieBreaks(t *testing.T) {
	all := daysEnding(t, "2026-12-07", 400)
	filed := []string{"2024-12-02", "2024-12-04", "2025-12-03"}
	if r, err := usEarnRecord("X", usEst{from: "2024-12-02", date: "2025-12-02"}, filed, all); err != nil || r.ActualDate != "2025-12-03" {
		t.Errorf("earlier estimate: %+v %v, want actual 2025-12-03", r, err)
	}
	if r, err := usEarnRecord("X", usEst{from: "2024-12-04", date: "2025-12-04"}, filed, all); err != nil || r.ActualDate != "" {
		t.Errorf("later estimate: %+v %v, want no actual", r, err)
	}
	filed = []string{"2024-12-10", "2025-12-09", "2025-12-11"}
	if r, err := usEarnRecord("X", usEst{from: "2024-12-10", date: "2025-12-10"}, filed, all); err != nil || r.ActualDate != "2025-12-09" {
		t.Errorf("two actuals at one day: %+v %v, want the earlier 2025-12-09", r, err)
	}
}

// TestDiscNotJSONWaitErrorStops 는 재시도 대기가 오류를 돌려주면(ctx 는 살아 있음) 다시 부르지 않고 그 오류를 그대로 돌려줌을 고정함 —
// get 의 ctx 검사(disclosure_http.go)에 기대지 않는 fetch 자신의 가드.
func TestDiscNotJSONWaitErrorStops(t *testing.T) {
	mem := &discMem{resp: flaky(samsungDocs(t).resp, "company.json?corp_code=00126380", 4)}
	s := testDiscSession(t, MarketKR, t.TempDir(), 10, mem, discTestAt)
	broke := errors.New("wait broke")
	s.wait = func(context.Context, time.Duration) error { return broke }
	if _, _, err := s.dartCompany(context.Background(), dartSamsungCorp, "2026-11-16"); !errors.Is(err, broke) || mem.total() != 1 {
		t.Errorf("err %v calls %d, want the wait error after one call", err, mem.total())
	}
}

// TestUSFutureFetchedOncePerStage 는 미래 거래일을 단계마다 한 번만 받음을 고정함(달력 호출 +6 이 후보 수만큼 늘지 않게) —
// AAPL 표본 세계는 CIK 있는 가격 통과 후보가 하나라 조립 시험으로는 두 번째 호출이 생기지 않음.
func TestUSFutureFetchedOncePerStage(t *testing.T) {
	s, fc := usSession(t, t.TempDir(), &discMem{resp: usAAPLDocs(t, nil)}, usFutureSynth, nil)
	fut := &usFuture{ds: s, day: "2026-12-07"}
	for range 2 {
		if d, err := fut.get(); err != nil || len(d) != len(usFutureSynth) {
			t.Fatalf("future %v %v", d, err)
		}
	}
	if *fc != 1 {
		t.Errorf("future supplier called %d times, want 1 per stage", *fc)
	}
}

// TestUSEarningsFilingDayBoundary 는 판정일 당일 접수 8-K 는 들고(그 추정 1년 뒤는 구간 밖 → false) 다음 날 접수는 뺌(→ 직전 연도 8-K 없음 보류)을 고정함(합성 날짜).
func TestUSEarningsFilingDayBoundary(t *testing.T) {
	days := daysEnding(t, "2026-12-07", 260)
	if got, _, why := usEarnings("X", subs8K("2026-12-07"), "2026-12-07", days, usFutureSynth); got == nil || *got || why != usEarnOutside {
		t.Errorf("8-K on the stage day: %s %q, want false %s", fmtBoolp(got), why, usEarnOutside)
	}
	if got, _, why := usEarnings("X", subs8K("2026-12-08"), "2026-12-07", days, usFutureSynth); got == nil || !*got || why != EarnReasonPriorYearMissing {
		t.Errorf("8-K after the stage day: %s %q, want true %s", fmtBoolp(got), why, EarnReasonPriorYearMissing)
	}
}

// TestSupplierFutureDaysCancelledIsError 는 미래 거래일 달력 호출이 오류(ctx 취소)면 「미확인」 목록이 아니라 오류를 돌려줌을 고정함 —
// 오류는 단계 미기록(usFuture.get → 조립 오류), 미확인은 실적 구간 nil 로 서로 다름.
func TestSupplierFutureDaysCancelledIsError(t *testing.T) {
	day := "2025-10-27"
	w := newRunWorld(t, nil)
	w.f.calendar["US|"+day] = usCalendarNextJSON(day, "2025-10-28")
	w.f.calendar["US|2025-10-28"] = usCalendarNextJSON("2025-10-28", "2025-10-29")
	a, _ := officialTestAdapter(t, w.f, 100)
	s, err := newOfficialSupplier(context.Background(), a, lateRec(day), MarketUS, w.state, day, verifiedMarket{})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s.ctx = ctx
	if got, err := s.futureDays(day); err == nil {
		t.Errorf("cancelled calendar gave %v and no error", got)
	}
}
