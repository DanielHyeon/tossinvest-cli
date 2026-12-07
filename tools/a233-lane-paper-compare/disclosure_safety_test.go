package main

// disclosure_safety_test.go 는 비밀 비노출을 고정함(design D2 — 키 · 연락처는 오류 · 기록 어디에도 남지 않음).
// 모든 오류 경로를 가짜 키 · 가짜 연락처로 돌려, 오류 문구 · 오류 구조체 · 기록 구조체(JSON)에 그 값과 URL 인코딩 꼴,
// 그리고 키 매개변수 이름이 0 번 나오는지 봄. 양성 대조: 같은 실행에서 키 · 연락처가 실제로 요청에 실렸음을 봄.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

func discForbidden() []string {
	return []string{
		fakeDartKey, url.QueryEscape(fakeDartKey), url.PathEscape(fakeDartKey),
		fakeEdgarContact, url.QueryEscape(fakeEdgarContact), url.PathEscape(fakeEdgarContact),
		"fake.tester", "crtfc_key", "Fake Tester",
	}
}

// discAssertClean 은 값 v(오류 또는 기록)의 모든 표현에 금지 문자열이 없는지 봄.
func discAssertClean(t *testing.T, name string, vs ...any) {
	t.Helper()
	for _, v := range vs {
		var forms []string
		if err, ok := v.(error); ok && err != nil {
			forms = append(forms, err.Error(), fmt.Sprintf("%+v", err))
			var de *discError
			if errors.As(err, &de) {
				b, _ := json.Marshal(de)
				forms = append(forms, string(b), fmt.Sprintf("%+v", *de))
			}
		} else {
			b, _ := json.Marshal(v)
			forms = append(forms, string(b), fmt.Sprintf("%+v", v))
		}
		for _, s := range forms {
			for _, bad := range discForbidden() {
				if strings.Contains(s, bad) {
					t.Errorf("%s: leaks %q in %s", name, bad, s)
				}
			}
		}
	}
}

// discLeakyTransport 는 원래 URL(키 포함)을 오류 문구에 담아 돌려주는 전송임 — 감싸서 내보내면 새는지 봄.
type discLeakyTransport struct{ timeout bool }

type discLeakyErr struct {
	msg     string
	timeout bool
}

func (e discLeakyErr) Error() string   { return e.msg }
func (e discLeakyErr) Timeout() bool   { return e.timeout }
func (e discLeakyErr) Temporary() bool { return false }

func (l discLeakyTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return nil, discLeakyErr{msg: "dial " + req.URL.String() + " ua=" + req.Header.Get("User-Agent"), timeout: l.timeout}
}

func TestDiscSecretsNeverLeakOnAnyPath(t *testing.T) {
	ctx := context.Background()
	echoKey := []byte(`{"status":"000","corp_code":"` + fakeDartKey + `","stock_code":"` + fakeDartKey + `","induty_code":"x"}`)
	echoContact := []byte(`{"0":{"cik_str":1,"ticker":"` + fakeEdgarContact + `"},"1":{"cik_str":2,"ticker":"` + fakeEdgarContact + `"}}`)

	type step struct {
		name  string
		route map[string]discFakeRoute
		call  func(c *discClient) (any, error)
	}
	company := func(c *discClient) (any, error) { return c.dartCompany(ctx, "00688996") }
	tickers := func(c *discClient) (any, error) { return c.edgarTickers(ctx) }
	steps := []step{
		{"dart_redirect", map[string]discFakeRoute{pathDartCompany: {status: 302, header: map[string]string{"Location": "https://x.invalid/?crtfc_key=" + fakeDartKey}}}, company},
		{"dart_401", map[string]discFakeRoute{pathDartCompany: {status: 401, body: echoKey}}, company},
		{"dart_429", map[string]discFakeRoute{pathDartCompany: {status: 429}}, company},
		{"dart_500", map[string]discFakeRoute{pathDartCompany: {status: 500, body: echoKey}}, company},
		{"dart_status_xml", map[string]discFakeRoute{dartHost + "/api/corpCode.xml": {body: discFixture(t, "dart-00-invalid-key.xml")}}, func(c *discClient) (any, error) { return c.dartCorpCodes(ctx) }},
		{"dart_status_echo", map[string]discFakeRoute{pathDartCompany: {body: []byte(`{"status":"` + fakeDartKey + `"}`)}}, company},
		{"dart_echo_body", map[string]discFakeRoute{pathDartCompany: {body: echoKey}}, company},
		{"dart_not_json", map[string]discFakeRoute{pathDartCompany: {body: []byte(fakeDartKey)}}, company},
		{"dart_fnltt_echo", map[string]discFakeRoute{dartHost + "/api/fnlttSinglAcntAll.json": {body: dartSynthAcnt(t, map[string]string{"sj_div": "BS", "account_id": "ifrs-full_Liabilities", "thstrm_amount": fakeDartKey})}}, func(c *discClient) (any, error) {
			return c.dartFinancials(ctx, "00126380", 2025, dartReprtFY, testObservedAt)
		}},
		// 1분기 · 반기는 D10 41 로 요청 가능해짐 — 확인 불가 경로는 표본 밖 통화(USD)로 탐.
		{"dart_unmeasured", map[string]discFakeRoute{dartHost + "/api/fnlttSinglAcntAll.json": {body: dartSynthAcnt(t, map[string]string{"sj_div": "BS", "account_id": "ifrs-full_Liabilities", "thstrm_amount": "1", "currency": "USD"})}}, func(c *discClient) (any, error) {
			return c.dartFinancials(ctx, "00126380", 2025, dartReprtFY, testObservedAt)
		}},
		{"dart_dps_echo", map[string]discFakeRoute{dartHost + "/api/alotMatter.json": {body: []byte(`{"status":"000","list":[{"rcept_no":"20260310002820","corp_code":"00126380","se":"주당 현금배당금(원)","stock_knd":"보통주","thstrm":"` + fakeDartKey + `","stlm_dt":"2025-12-31"}]}`)}}, func(c *discClient) (any, error) {
			return c.dartDPS(ctx, "00126380", 2025, testObservedAt)
		}},
		{"dart_list_echo", map[string]discFakeRoute{dartHost + "/api/list.json": {body: echoKey}}, func(c *discClient) (any, error) { return c.dartConvertibleBonds(ctx, "20261123", "20261207") }},
		{"edgar_403", map[string]discFakeRoute{pathEdgarTicker: {status: 403, body: echoContact}}, tickers},
		{"edgar_echo_body", map[string]discFakeRoute{pathEdgarTicker: {body: echoContact}}, tickers},
		// 리뷰 지적(2026-12-07): 응답의 JSON 키가 오류 문구로 들어가던 경로 — 키 자리에 연락처를 둠(합성).
		{"edgar_ticker_key_echo", map[string]discFakeRoute{pathEdgarTicker: {body: []byte(`{"` + fakeEdgarContact + `":{"ticker":"A"}}`)}}, tickers},
		{"edgar_ticker_key_echo_dup", map[string]discFakeRoute{pathEdgarTicker: {body: []byte(`{"` + fakeEdgarContact + `":{"cik_str":1,"ticker":"A"},"1":{"cik_str":2,"ticker":"A"}}`)}}, tickers},
		{"edgar_too_large", map[string]discFakeRoute{pathEdgarTicker: {body: []byte(strings.Repeat(fakeEdgarContact, 10))}}, func(c *discClient) (any, error) {
			c.maxBody = 50
			return c.edgarTickers(ctx)
		}},
		{"edgar_submissions_echo", map[string]discFakeRoute{edgarDataHost + "/submissions/CIK0000320193.json": {body: []byte(`{"cik":"` + fakeEdgarContact + `"}`)}}, func(c *discClient) (any, error) { return c.edgarSubmissions(ctx, aaplCIK) }},
		{"edgar_facts_echo", map[string]discFakeRoute{edgarDataHost + "/api/xbrl/companyfacts/CIK0000320193.json": {body: edgarSynthFacts(t, "Liabilities", "USD", edgarFact("", "2025-12-31", fakeEdgarContact, "x", 2025, "FY", "10-K", "2026-01-01"))}}, func(c *discClient) (any, error) {
			return c.edgarCompanyFacts(ctx, aaplCIK, "2026-12-07", testObservedAt)
		}},
		{"edgar_form4_echo", map[string]discFakeRoute{edgarWWWHost + "/Archives/edgar/data/320193/000114036126046868/form4.xml": {body: []byte("<ownershipDocument><documentType>" + fakeEdgarContact + "</documentType></ownershipDocument>")}}, func(c *discClient) (any, error) {
			subs := EdgarSubmissions{Filings: []EdgarFiling{{Accession: "0001140361-26-046868", FilingDate: "2026-12-03", Form: "4", PrimaryDocument: "xslF345X06/form4.xml"}}}
			return c.edgarForm4Input(ctx, "AAPL", aaplCIK, subs, "2026-12-07")
		}},
		{"edgar_coverage", nil, func(c *discClient) (any, error) {
			return c.edgarForm4Input(ctx, "JPM", jpmCIK, EdgarSubmissions{CoveredFrom: "2026-12-01"}, "2026-12-07")
		}},
	}
	var errs int
	for _, st := range steps {
		g := newDiscFake(t)
		for k, v := range st.route {
			g.route(k, v)
		}
		c := newTestDiscClient(t, g, 5, 5)
		rec, err := st.call(c)
		if err == nil {
			t.Errorf("%s: no error", st.name)
			continue
		}
		errs++
		discAssertClean(t, st.name, err, rec)
		// 걸쇠 · 상한 뒤 호출의 오류도 봄.
		c.dart.calls, c.edgar.calls = c.dart.maxCalls, c.edgar.maxCalls
		_, err2 := c.dartCompany(ctx, "00688996")
		_, err3 := c.edgarTickers(ctx)
		discAssertClean(t, st.name+"/after", err2, err3)
		// 양성 대조: 요청이 나간 경로는 키(OpenDART) · 연락처(EDGAR)를 실제로 실었음.
		for _, q := range g.requests() {
			if q.Host == dartHost && q.Query.Get("crtfc_key") != fakeDartKey {
				t.Errorf("%s: opendart request without key", st.name)
			}
			if q.Host != dartHost && q.UA != fakeEdgarContact {
				t.Errorf("%s: edgar request without contact", st.name)
			}
		}
	}
	// 전송 오류 문구가 URL(키) · User-Agent(연락처)를 담아도 감싸지 않음 — 타임아웃 · 일반 둘 다.
	for _, timeout := range []bool{false, true} {
		c, err := newDiscClient(fakeDartKey, fakeEdgarContact, 5, 5, discLeakyTransport{timeout: timeout})
		if err != nil {
			t.Fatal(err)
		}
		c.sleep = func(time.Duration) {}
		_, e1 := c.dartCompany(ctx, "00688996")
		_, e2 := c.edgarTickers(ctx)
		if e1 == nil || e2 == nil {
			t.Fatal("leaky transport returned no error")
		}
		want := discReasonTransport
		if timeout {
			want = discReasonTimeout
		}
		if discReason(t, e1) != want || discReason(t, e2) != want {
			t.Fatalf("leaky transport reasons %v %v, want %s", e1, e2, want)
		}
		discAssertClean(t, fmt.Sprintf("leaky_timeout_%v", timeout), e1, e2)
		errs += 2
	}
	if errs < len(steps)+4 {
		t.Fatalf("error paths driven = %d", errs)
	}
}
