package main

// disclosure_meter_test.go 는 공시 전송 계측(disclosure_meter.go — design D10 168 「확인 2」)을 고정함.
// 계측은 판정 입력이 아님: run 의 stdout 한 줄과 실패 문구에만 실림. 시험은 세는 자리(보낸 요청마다 정확히 한 번) · 줄 글자 · 「합 = 공시 HTTP 시도 수」 를 봄.
// 실호출 0 — 전송은 전부 가짜(runRoundTrip · discMem).

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"testing/iotest"
	"time"
)

// discMeterResp 는 가짜 응답임. body 가 nil 이면 빈 본문.
func discMeterResp(r *http.Request, code int, body io.Reader) *http.Response {
	if body == nil {
		body = strings.NewReader("")
	}
	return &http.Response{StatusCode: code, Body: io.NopCloser(body), Header: http.Header{}, Request: r}
}

// discMeterSum 은 코드별 합 + 전송 오류임(불변식의 왼쪽).
func discMeterSum(m *discMeter) int {
	n := m.errs
	for _, c := range m.codes {
		n += c
	}
	return n
}

// TestDiscMeterCountsAndLine 은 응답 코드별 수 · 전송 오류 수 · 줄 글자(코드 오름차순, 응답이 없으면 「응답 0」)를 고정함.
func TestDiscMeterCountsAndLine(t *testing.T) {
	var m discMeter
	if got, want := m.String(), "응답 0 · 전송 오류 0"; got != want {
		t.Errorf("empty meter %q, want %q", got, want)
	}
	m.note(nil, errors.New("made-up dial failure"))
	if got, want := m.String(), "응답 0 · 전송 오류 1"; got != want {
		t.Errorf("errors only %q, want %q", got, want)
	}
	for _, code := range []int{500, 200, 429, 404, 0, 200, 404, 200} { // 0 = 전송 오류
		if code == 0 {
			m.note(nil, errors.New("made-up dial failure"))
			continue
		}
		m.note(&http.Response{StatusCode: code}, nil)
	}
	const want = "응답 200×3 404×2 429×1 500×1 · 전송 오류 2"
	for range 30 { // 맵 순회 순서에 기대지 않음
		if got := m.String(); got != want {
			t.Fatalf("meter line %q, want %q", got, want)
		}
	}
}

// TestDiscTapMetersEverySentRequest 는 탭이 보낸 요청마다 정확히 한 번 셈을 고정함: 200 이 아닌 응답도 셈, 전송 오류는 오류 칸에만,
// 본문 읽기가 실패한 200 도 200 으로 셈. 본문 붙잡기 · 돌려주는 값은 계측을 넣기 전과 같음.
func TestDiscTapMetersEverySentRequest(t *testing.T) {
	dial, broken := errors.New("made-up dial failure"), errors.New("made-up body failure")
	tap := &discTap{} // 단계 사이에 이어 씀(누계)
	for _, c := range []struct {
		name    string
		code    int // 0 = 전송 오류
		body    io.Reader
		wantErr error
		held    string // 탭이 붙잡은 본문(이 단계 뒤)
		line    string // 이 단계까지의 누계
	}{
		{"200", 200, strings.NewReader("first"), nil, "first", "응답 200×1 · 전송 오류 0"},
		{"404", 404, strings.NewReader("missing"), nil, "first", "응답 200×1 404×1 · 전송 오류 0"},
		{"전송 오류", 0, nil, dial, "first", "응답 200×1 404×1 · 전송 오류 1"},
		{"본문 읽기가 실패한 200", 200, io.MultiReader(strings.NewReader("half"), iotest.ErrReader(broken)), broken, "first", "응답 200×2 404×1 · 전송 오류 1"},
		{"429", 429, nil, nil, "first", "응답 200×2 404×1 429×1 · 전송 오류 1"},
		{"200 다시", 200, strings.NewReader("second"), nil, "second", "응답 200×3 404×1 429×1 · 전송 오류 1"},
	} {
		tap.base = runRoundTrip(func(r *http.Request) (*http.Response, error) {
			if c.code == 0 {
				return nil, dial
			}
			return discMeterResp(r, c.code, c.body), nil
		})
		req, _ := http.NewRequest(http.MethodGet, "https://meter.test/x?crtfc_key=SECRETQUERY", nil)
		resp, err := tap.RoundTrip(req)
		if !errors.Is(err, c.wantErr) || (resp == nil) != (c.wantErr != nil) {
			t.Fatalf("%s: resp %v err %v, want err %v", c.name, resp != nil, err, c.wantErr)
		}
		if resp != nil {
			b, rerr := io.ReadAll(resp.Body)
			if resp.StatusCode != c.code || rerr != nil || c.code == 200 && string(b) != c.held || c.code == 404 && string(b) != "missing" {
				t.Errorf("%s: code %d body %q err %v", c.name, resp.StatusCode, b, rerr)
			}
		}
		if string(tap.body) != c.held {
			t.Errorf("%s: captured %q, want %q", c.name, tap.body, c.held)
		}
		if got := tap.meter.String(); got != c.line {
			t.Errorf("%s: meter %q, want %q", c.name, got, c.line)
		}
	}
}

// TestDiscMeterSumEqualsAttempts 는 불변식 「코드별 합 + 전송 오류 = 그 세션의 공시 HTTP 시도 수(group.calls)」 를 세션 흐름 끝까지 고정함.
// 시도로 세는 자리(get 의 calls++)와 계측 자리(탭)가 다르므로 어긋날 만한 흐름을 다 넣음: 5xx 뒤 성공 · 404 · 비 JSON 재시도 · 전송 오류 ·
// 본문 읽기 실패 · 받은 3xx 를 http.Client 가 오류로 바꾸는 경우(깨진 Location) · 429 걸쇠. 보내지 않은 요청(캐시 적중 · 취소 · 걸쇠 · 상한)은 양쪽 다 안 셈.
func TestDiscMeterSumEqualsAttempts(t *testing.T) {
	ctx, day := context.Background(), "2026-11-16"
	docs := samsungDocs(t)
	mem := &discMem{resp: docs.resp}
	s := testDiscSession(t, MarketKR, t.TempDir(), 12, mem, discTestAt)
	g, sent := s.group(MarketKR), 0
	var override func(r *http.Request) (*http.Response, error) // nil 이면 표본 응답
	s.tap.base = runRoundTrip(func(r *http.Request) (*http.Response, error) {
		sent++
		if override != nil {
			return override(r)
		}
		return mem.RoundTrip(r)
	})
	fin := func(c context.Context, reprt string) error {
		_, _, err := s.dartFinancials(c, dartSamsungCorp, 2026, reprt, day)
		return err
	}
	check := func(name string, wantSent int, line string) {
		t.Helper()
		if n := discMeterSum(&s.tap.meter); n != g.calls || g.calls != sent || sent != wantSent || s.tap.meter.String() != line {
			t.Errorf("%s: meter %q (sum %d) calls %d sent %d, want %q · %d", name, s.tap.meter.String(), n, g.calls, sent, line, wantSent)
		}
	}
	const q3 = "fnltt 00126380 2026 11014"
	check("시작", 0, "응답 0 · 전송 오류 0")
	docs.status[q3] = 500
	if err := fin(ctx, dartReprtQ3); err == nil {
		t.Fatal("500 returned no error")
	}
	delete(docs.status, q3)
	if err := fin(ctx, dartReprtQ3); err != nil {
		t.Fatalf("after 500: %v", err)
	}
	check("5xx 뒤 성공", 2, "응답 200×1 500×1 · 전송 오류 0")
	if err := fin(ctx, dartReprtQ3); err != nil {
		t.Fatalf("cache hit: %v", err)
	}
	done, cancel := context.WithCancel(ctx)
	cancel()
	if err := fin(done, dartReprtH1); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled ctx err %v", err)
	}
	check("캐시 적중 · 취소", 2, "응답 200×1 500×1 · 전송 오류 0")
	// 아래는 답을 갈아 끼움 — 반기 보고서는 끝까지 못 받으므로 캐시에 남지 않음.
	for _, c := range []struct {
		name string
		sent int
		line string
		base func(r *http.Request) (*http.Response, error)
	}{
		{"404", 3, "응답 200×1 404×1 500×1 · 전송 오류 0", func(r *http.Request) (*http.Response, error) { return discMeterResp(r, 404, nil), nil }},
		{"비 JSON 재시도(4 시도)", 7, "응답 200×5 404×1 500×1 · 전송 오류 0", func(r *http.Request) (*http.Response, error) {
			return discMeterResp(r, 200, strings.NewReader("<html>")), nil
		}},
		{"전송 오류", 8, "응답 200×5 404×1 500×1 · 전송 오류 1", func(*http.Request) (*http.Response, error) { return nil, errors.New("made-up dial failure") }},
		{"본문 읽기 실패", 9, "응답 200×6 404×1 500×1 · 전송 오류 1", func(r *http.Request) (*http.Response, error) {
			return discMeterResp(r, 200, iotest.ErrReader(errors.New("made-up body failure"))), nil
		}},
		{"깨진 Location 의 302", 10, "응답 200×6 302×1 404×1 500×1 · 전송 오류 1", func(r *http.Request) (*http.Response, error) {
			resp := discMeterResp(r, 302, nil)
			resp.Header.Set("Location", "http://[broken")
			return resp, nil
		}},
		{"429", 11, "응답 200×6 302×1 404×1 429×1 500×1 · 전송 오류 1", func(r *http.Request) (*http.Response, error) { return discMeterResp(r, 429, nil), nil }},
		{"429 걸쇠 뒤", 11, "응답 200×6 302×1 404×1 429×1 500×1 · 전송 오류 1", nil},
	} {
		override = c.base
		if err := fin(ctx, dartReprtH1); err == nil {
			t.Fatalf("%s: no error", c.name)
		}
		check(c.name, c.sent, c.line)
	}
	// 상한: 걸쇠를 풀어 마지막 한 번(12)을 쓰면 그 다음 요청은 상한이 막음.
	g.stopped = ""
	override = func(r *http.Request) (*http.Response, error) { return discMeterResp(r, 404, nil), nil }
	for range 2 {
		if err := fin(ctx, dartReprtH1); err == nil {
			t.Fatal("cap step: no error")
		}
	}
	check("상한", 12, "응답 200×6 302×1 404×2 429×1 500×1 · 전송 오류 1")
}

// TestDiscMeterCacheOnlySession 은 캐시만 읽는 세션의 계측을 고정함: 걸쇠가 요청을 막아 시도 · 계측이 둘 다 0. 걸쇠를 억지로 풀면(생산에 없는 길)
// 서버로 가지 않은 요청이 시도 1 · 전송 오류 1 로 양쪽에 같이 세어짐 — 「전송 오류」 는 「응답 없음」 이지 「서버에 닿음」 이 아님.
func TestDiscMeterCacheOnlySession(t *testing.T) {
	s, err := openCacheOnlySession(MarketKR, t.TempDir(), func() time.Time { return discTestAt })
	if err != nil {
		t.Fatal(err)
	}
	get := func() error {
		_, err := s.c.get(context.Background(), &s.c.dart, dartHost, "/api/company.json", url.Values{})
		return err
	}
	if err := get(); err == nil || s.c.dart.calls != 0 || s.tap.meter.String() != "응답 0 · 전송 오류 0" {
		t.Errorf("latched: err %v calls %d meter %q", err, s.c.dart.calls, s.tap.meter.String())
	}
	s.c.dart.stopped = ""
	if err := get(); err == nil || s.c.dart.calls != 1 || s.tap.meter.String() != "응답 0 · 전송 오류 1" {
		t.Errorf("unlatched: err %v calls %d meter %q", err, s.c.dart.calls, s.tap.meter.String())
	}
}

// TestRunPrintsDiscMeterLine 은 성공한 run 이 공시 전송 계측 줄을 「공시 HTTP 시도」 줄 바로 뒤에 한 번 냄, 「HTTP 시도」 줄이 여전히 마지막임,
// 공시를 부르지 않는 KR 체결 회차에는 줄이 없음을 고정함. 문서 하나를 404 로 두어 200 아닌 코드가 줄에 보이게 함(그 문서만 결측 — 단계는 씀).
func TestRunPrintsDiscMeterLine(t *testing.T) {
	w, day, docs := laneARunWorld(t)
	rc, out, errOut := w.run(t, atKST(day, 15, 45), "--market", "KR", "--date", day, "--stage", StageFills)
	if rc != 0 || strings.Contains(out, "공시 전송 계측") {
		t.Fatalf("fills rc %d err %q out %q, want no disclosure meter line", rc, errOut, out)
	}
	docs.status["alot 00126380 2025"] = 404
	rc, out, errOut = w.run(t, atKST(day, 20, 30), "--market", "KR", "--date", day, "--stage", stageSignals)
	n := w.disc.total()
	if rc != 0 || n < 2 {
		t.Fatalf("signals rc %d err %q disclosure calls %d", rc, errOut, n)
	}
	want := fmt.Sprintf("run: 공시 HTTP 시도 %d / 상한 2000\nrun: 공시 전송 계측 — 응답 200×%d 404×1 · 전송 오류 0\n", n, n-1)
	if !strings.Contains(out, want) || strings.Count(out, "공시 전송 계측") != 1 {
		t.Errorf("stdout %q, want exactly one %q", out, want)
	}
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	if last := lines[len(lines)-1]; !strings.HasPrefix(last, "run: HTTP 시도 ") {
		t.Errorf("last line %q, want the HTTP 시도 line", last)
	}
}

// TestRunFailureCarriesDiscMeter 는 멈춘 실행의 오류 문구에도 공시 전송 계측이 「disclosure HTTP attempts」 바로 뒤에 붙음을 고정함 —
// 공시 5xx 로 단계를 쓰지 못한 실행은 성공 줄을 내지 않으므로 여기 말고는 503 이 보이는 자리가 없음. 공시를 부르지 않는 KR 체결 회차의 실패에는 붙지 않음.
func TestRunFailureCarriesDiscMeter(t *testing.T) {
	w, day, docs := laneARunWorld(t)
	w.f.fail = func(rw http.ResponseWriter, _ *http.Request) bool {
		http.Error(rw, "busy", http.StatusServiceUnavailable)
		return true
	}
	if rc, _, errOut := w.run(t, atKST(day, 15, 45), "--market", "KR", "--date", day, "--stage", StageFills); rc != 1 || strings.Contains(errOut, "공시 전송 계측") {
		t.Fatalf("failing fills rc %d err %q, want no disclosure meter", rc, errOut)
	}
	w.f.fail = nil
	if rc, _, errOut := w.run(t, atKST(day, 15, 45), "--market", "KR", "--date", day, "--stage", StageFills); rc != 0 {
		t.Fatalf("fills rc %d %s", rc, errOut)
	}
	docs.status["fnltt 00126380 2025 11014"] = 503
	rc, out, errOut := w.run(t, atKST(day, 20, 30), "--market", "KR", "--date", day, "--stage", stageSignals)
	n := w.disc.total()
	if rc != 1 || n < 2 || strings.Contains(out, "공시 전송 계측") {
		t.Fatalf("5xx rc %d disclosure calls %d stdout %q, want a failed run without the success line", rc, n, out)
	}
	if want := fmt.Sprintf("(disclosure HTTP attempts %d) (공시 전송 계측 — 응답 200×%d 503×1 · 전송 오류 0)", n, n-1); !strings.Contains(errOut, want) {
		t.Errorf("err %q, want %q", errOut, want)
	}
}

// TestRunUSPrintsDiscMeterLine 은 US 실행도 성공하면 공시 전송 계측 줄을 「공시 HTTP 시도」 줄 바로 뒤에 한 번 냄을 고정함 — 매일 도는 것은 US 임.
// 위의 성공 시험은 KR 만 보아 이 줄을 KR 에서만 내는 변이가 살아남았음(적대 리뷰). 금요일 실행의 요청은 티커 표 200 · NVDA 문서 둘 404.
func TestRunUSPrintsDiscMeterLine(t *testing.T) {
	w, d := usSkipWorld(t)
	rc, out, errOut := w.run(t, atKST("2026-12-05", 10, 0), "--market", "US", "--date", d[2])
	if n := w.disc.total(); rc != 0 || n != 3 {
		t.Fatalf("rc %d err %q EDGAR calls %d, want 0 · 3", rc, errOut, n)
	}
	const want = "run: 공시 HTTP 시도 3 / 상한 2000\nrun: 공시 전송 계측 — 응답 200×1 404×2 · 전송 오류 0\n"
	if !strings.Contains(out, want) || strings.Count(out, "공시 전송 계측") != 1 {
		t.Errorf("stdout %q, want exactly one %q", out, want)
	}
}

// TestRunUSFailureCarriesDiscMeter 는 멈춘 US 실행의 오류 문구에도 공시 전송 계측이 「disclosure HTTP attempts」 바로 뒤에 붙음을 고정함 —
// 위의 실패 시험은 KR 만 보아 KR 에서만 붙이는 변이가 살아남았음(적대 리뷰). NVDA 재무 문서만 503 이라 단계를 쓰지 못함.
func TestRunUSFailureCarriesDiscMeter(t *testing.T) {
	w, d := usSkipWorld(t)
	docs := w.disc.resp
	w.disc.resp = func(hp string, q url.Values) (int, []byte) {
		if strings.Contains(hp, "companyfacts/CIK0001045810") {
			return http.StatusServiceUnavailable, nil
		}
		return docs(hp, q)
	}
	rc, out, errOut := w.run(t, atKST("2026-12-05", 10, 0), "--market", "US", "--date", d[2])
	if n := w.disc.total(); rc != 1 || n != 3 || strings.Contains(out, "공시 전송 계측") {
		t.Fatalf("rc %d EDGAR calls %d stdout %q, want a failed run (1 · 3) without the success line", rc, n, out)
	}
	if want := "(disclosure HTTP attempts 3) (공시 전송 계측 — 응답 200×1 404×1 503×1 · 전송 오류 0)"; !strings.Contains(errOut, want) {
		t.Errorf("err %q, want %q", errOut, want)
	}
}
