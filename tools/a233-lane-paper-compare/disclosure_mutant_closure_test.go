package main

// disclosure_mutant_closure_test.go 는 관리자 사본 변이(2026-12-07)에서 살아남은 넷(h12 · h14 · e4 · e7)을 닫는 시험임.
// 생산 코드는 그대로 두고 경계만 못 박음. 실호출 0 — 가짜 전송(discFake · discLeakyTransport)과 합성 본문만 씀.

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"sync"
	"testing"
	"time"
)

// discCountingRT 는 전송까지 실제로 나간 요청 수를 셈(상한 · 걸쇠에 막힌 호출은 여기 오지 않음).
type discCountingRT struct {
	mu   sync.Mutex
	n    int
	next http.RoundTripper
}

func (r *discCountingRT) RoundTrip(req *http.Request) (*http.Response, error) {
	r.mu.Lock()
	r.n++
	r.mu.Unlock()
	return r.next.RoundTrip(req)
}

func (r *discCountingRT) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.n
}

// h12: 실패한 요청도 상한을 씀 — 상한 N 에서 실패 N 번 뒤 N+1 번째는 call_cap 이고, 전송이 본 요청은 정확히 N.
// 실패 종류마다(전송 오류 · 타임아웃 · 4xx/5xx · 리다이렉트 · 본문 상한 초과) 두 그룹 모두에서 잼.
func TestDiscFailedCallsCountTowardCap(t *testing.T) {
	const capN = 2
	big := make([]byte, 64)
	cases := []struct {
		name   string
		reason string
		route  *discFakeRoute // nil 이면 가짜 서버 대신 discLeakyTransport(전송 단계 실패)
		leakTO bool
		tweak  func(c *discClient)
	}{
		{name: "transport", reason: discReasonTransport},
		{name: "transport_timeout_err", reason: discReasonTimeout, leakTO: true},
		{name: "client_timeout", reason: discReasonTimeout, route: &discFakeRoute{body: []byte(`{}`), delay: 2 * time.Second},
			tweak: func(c *discClient) { c.hc.Timeout = 30 * time.Millisecond }},
		{name: "http_500", reason: discReasonHTTP, route: &discFakeRoute{status: http.StatusInternalServerError}},
		{name: "http_404", reason: discReasonHTTP, route: &discFakeRoute{status: http.StatusNotFound}},
		{name: "redirect_302", reason: discReasonRedirect, route: &discFakeRoute{status: http.StatusFound, header: map[string]string{"Location": "/elsewhere"}}},
		{name: "body_too_large", reason: discReasonTooLarge, route: &discFakeRoute{body: big},
			tweak: func(c *discClient) { c.maxBody = 8 }},
	}
	groups := []struct {
		name, host, path string
		pick             func(c *discClient) *discGroup
	}{
		{"opendart", dartHost, "/api/company.json", func(c *discClient) *discGroup { return &c.dart }},
		{"edgar", edgarWWWHost, "/files/company_tickers.json", func(c *discClient) *discGroup { return &c.edgar }},
	}
	for _, tc := range cases {
		for _, g := range groups {
			t.Run(tc.name+"/"+g.name, func(t *testing.T) {
				var next http.RoundTripper = discLeakyTransport{timeout: tc.leakTO}
				if tc.route != nil {
					f := newDiscFake(t)
					f.route(g.host+g.path, *tc.route)
					next = f
				}
				rt := &discCountingRT{next: next}
				c, err := newDiscClient(fakeDartKey, fakeEdgarContact, capN, capN, rt)
				if err != nil {
					t.Fatal(err)
				}
				c.sleep = func(time.Duration) {}
				if tc.tweak != nil {
					tc.tweak(c)
				}
				ctx := context.Background()
				for i := 0; i < capN; i++ {
					if _, err := c.get(ctx, g.pick(c), g.host, g.path, nil); discReason(t, err) != tc.reason {
						t.Fatalf("call %d: reason %q, want %q", i+1, discReason(t, err), tc.reason)
					}
				}
				if _, err := c.get(ctx, g.pick(c), g.host, g.path, nil); discReason(t, err) != discReasonCallCap {
					t.Fatalf("call %d after %d failures: %v, want call_cap", capN+1, capN, err)
				}
				if n := rt.count(); n != capN {
					t.Fatalf("transport saw %d requests, want exactly %d", n, capN)
				}
			})
		}
	}
}

// h14: dartJSONBody 를 직접 부름 — status 필드가 없거나 null 이면 schema("not json with status")이고 걸쇠를 걸지 않음.
// 양성 대조군: status "000" 이면 본문을 그대로 돌려줌(시험이 언제나 실패하는 꼴이 아님을 확인).
func TestDartJSONBodyRequiresStatusField(t *testing.T) {
	ctx := context.Background()
	for _, body := range []string{`{}`, `{"list":[]}`, `{"status":null}`} {
		f := newDiscFake(t)
		f.route(pathDartCompany, discFakeRoute{body: []byte(body)})
		c := newTestDiscClient(t, f, 5, 5)
		got, err := c.dartJSONBody(ctx, "/api/company.json", nil)
		var de *discError
		if got != nil || !errors.As(err, &de) || de.Reason != discReasonSchema || de.Detail != "not json with status" {
			t.Fatalf("%s: body %q err %v", body, got, err)
		}
		if c.dart.stopped != "" {
			t.Fatalf("%s: latch set to %q", body, c.dart.stopped)
		}
	}
	f := newDiscFake(t)
	f.route(pathDartCompany, discFakeRoute{body: []byte(`{"status":"000"}`)})
	c := newTestDiscClient(t, f, 5, 5)
	if got, err := c.dartJSONBody(ctx, "/api/company.json", nil); err != nil || string(got) != `{"status":"000"}` {
		t.Fatalf("control: body %q err %v", got, err)
	}
}

// e4: Form 4 창 경계 — 판정일 2026-12-07 에서 −29일(2026-11-08) 접수는 읽고 −30일(2026-11-07) 접수는 읽지 않음.
// 읽은 접수번호 집합을 요청 경로로 정확히 단언함.
func TestEdgarForm4WindowEdge(t *testing.T) {
	inside := EdgarFiling{Accession: "0000320193-26-000901", FilingDate: "2026-11-08", Form: "4", PrimaryDocument: "xslF345X06/form4.xml"}
	outside := EdgarFiling{Accession: "0000320193-26-000902", FilingDate: "2026-11-07", Form: "4", PrimaryDocument: "xslF345X06/form4.xml"}
	subs := EdgarSubmissions{Filings: []EdgarFiling{inside, outside}}
	f := newDiscFake(t)
	var insidePath string
	for _, fl := range subs.Filings {
		p, err := edgarForm4Path(aaplCIK, fl)
		if err != nil {
			t.Fatal(err)
		}
		if fl.Accession == inside.Accession {
			insidePath = p
		}
		f.route(edgarWWWHost+p, discFakeRoute{body: discFixture(t, "edgar-04-form4-aapl.xml")}) // 합성 재사용: 두 경로에 같은 원문
	}
	c := newTestDiscClient(t, f, 5, 50)
	in, err := c.edgarForm4Input(context.Background(), "AAPL", aaplCIK, subs, "2026-12-07")
	if err != nil || !in.Responded {
		t.Fatalf("input = %+v err %v", in, err)
	}
	var paths []string
	for _, r := range f.requests() {
		paths = append(paths, r.Path)
	}
	if !slices.Equal(paths, []string{insidePath}) {
		t.Fatalf("read paths = %v, want only %s (accession %s)", paths, insidePath, inside.Accession)
	}
}

// e7: 재무 항목의 흐름 기간 허용 폭은 분기 수 × 91일 ± 28일 — +28 · −28 은 통과, +29 · −29 는 duration_mismatch.
// 옛 폭은 ± 7일이었음(사람 승인 2026-12-23, design D10 164 — 12 · 16주 분기 달력). 옛 경계 ± 7 · ± 8 은 이제 둘 다 통과.
// 종류 넷(분기 수 1 ~ 4)을 다 잼. 주당 배당의 폭은 edgar_concepts_test.go 가 따로 고정함(± 7일 그대로).
func TestEdgarFlowDurationTolerance(t *testing.T) {
	start := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	kinds := []struct {
		fp, form string
		quarters int
	}{{"FY", "10-K", 4}, {"Q1", "10-Q", 1}, {"Q2", "10-Q", 2}, {"Q3", "10-Q", 3}}
	for _, it := range ecFlowItems { // 항목마다 따로 잼 — 한 항목만 옛 폭으로 돌아가도 잡힘
		mismatch := it.field + ": duration_mismatch"
		for _, k := range kinds {
			for _, off := range []int{-29, -28, -8, -7, 7, 8, 28, 29} {
				days := k.quarters*91 + off
				end := start.AddDate(0, 0, days).Format("2006-01-02")
				body := edgarSynthFacts(t, it.concept, "USD", edgarFact(start.Format("2006-01-02"), end, json.Number("5"), "0000000001-26-000001", 2025, k.fp, k.form, "2026-06-01"))
				ef, err := parseEdgarFacts(body, aaplCIK, "2026-12-07", testObservedAt)
				if err != nil || len(ef.Reports) != 1 {
					t.Fatalf("%s %s %+d: reports %+v err %v", it.field, k.fp, off, ef.Reports, err)
				}
				r := ef.Reports[0]
				got := it.get(r.Report)
				pass := off >= -28 && off <= 28
				if pass && (valStr(got) != "5" || slices.Contains(r.Missing, mismatch)) {
					t.Fatalf("%s %s %d days (%+d): want 5, got %s missing %v", it.field, k.fp, days, off, valStr(got), r.Missing)
				}
				if !pass && (got != nil || !slices.Contains(r.Missing, mismatch)) {
					t.Fatalf("%s %s %d days (%+d): want duration_mismatch, got %s missing %v", it.field, k.fp, days, off, valStr(got), r.Missing)
				}
			}
		}
	}
}
