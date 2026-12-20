package main

// official_ratelimit_stop_test.go 는 「공식 API 가 429 를 한 번 주면 그 실행은 공식 API 호출을 더 보내지 않음」 을 고정함(design D10 153).
// 까닭: 429 를 받은 단계는 어차피 쓰지 않는데(일시 실패 걸쇠), 고치기 전에는 남은 논리 호출 수백 개를 계속 보냈음 —
// 한도에 걸린 서버를 더 두드리는 일이고, 첫 실호출 승인 조건(「429 가 보이면 끝까지 밀지 말고 즉시 중단」)을 지킬 수 없었음.
// 5xx · 전송 오류는 그대로임(다음 호출이 서버에 감). 창 확인의 429 는 창 확인이 스스로 멈추고 본 호출의 깃발로 남지 않음(D10 135 (바)).

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

// setGet 은 가짜 서버의 GET 응답 코드를 바꿈(0 = 정상 응답).
func (s *officialAuthServer) setGet(code int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.getCode = code
}

// TestOfficialRateLimitStopsFurtherCalls 는 429 한 번 뒤의 논리 호출(달력 · 일봉 · 분봉)이 서버 요청 없이 같은 사유로 끝남을 고정함.
// 서버가 바로 회복돼도(정상 응답) 이 실행은 더 보내지 않음 — 다음 실행이 이어 씀.
func TestOfficialRateLimitStopsFurtherCalls(t *testing.T) {
	srv := &officialAuthServer{getCode: http.StatusTooManyRequests}
	a := officialAuthAdapter(t, srv, true)
	ctx := context.Background()
	got, err := a.Calendar(ctx, "KR", "2026-12-04")
	if err != nil || got.Status != officialStatusUnconfirmed || got.Reason != officialReasonRateLimited {
		t.Fatalf("첫 호출 = %s/%s %v, want unconfirmed/%s", got.Status, got.Reason, err, officialReasonRateLimited)
	}
	if g, _ := srv.counts(); g != 1 {
		t.Fatalf("첫 호출 뒤 GET %d, want 1(양성 대조 — 429 를 실제로 받음)", g)
	}
	attempts := a.Attempts()
	srv.setGet(0)
	for i := 0; i < 3; i++ {
		got, err = a.Calendar(ctx, "KR", "2026-12-04")
		if err != nil || got.Status != officialStatusUnconfirmed || got.Reason != officialReasonRateLimited {
			t.Fatalf("429 뒤 달력 %d = %s/%s %v, want unconfirmed/%s", i, got.Status, got.Reason, err, officialReasonRateLimited)
		}
	}
	d, err := a.Daily(ctx, officialDailyRequest{Market: "US", AsOf: officialTestAsOf, Symbol: "ONEQ", Want: 5, MaxPages: 2})
	if err != nil {
		t.Fatal(err)
	}
	m, err := a.Minute(ctx, officialKRRequest("005930", 3))
	if err != nil {
		t.Fatal(err)
	}
	for name, r := range map[string][2]string{"daily": {d.Status, d.Reason}, "minute": {m.Status, m.Reason}} {
		if r[0] != officialStatusUnconfirmed || r[1] != officialReasonRateLimited {
			t.Errorf("429 뒤 %s = %s/%s, want unconfirmed/%s", name, r[0], r[1], officialReasonRateLimited)
		}
	}
	if g, p := srv.counts(); g != 1 || p != 0 || a.Attempts() != attempts {
		t.Errorf("429 뒤 서버 요청 GET %d POST %d 시도 %d, want 1 · 0 · %d(더 보내지 않음)", g, p, a.Attempts(), attempts)
	}
	if a.AuthStopped() || a.Transient() != officialReasonRateLimited {
		t.Errorf("인증 걸쇠 %v · 일시 실패 %q, want 거짓 · %s(단계 미기록은 그대로)", a.AuthStopped(), a.Transient(), officialReasonRateLimited)
	}
}

// TestOfficialServerErrorThenRateLimitStops 는 두 가지를 고정함: 5xx 는 멈추지 않고(다음 호출이 서버에 감),
// 5xx 가 먼저 일시 실패 걸쇠를 건 뒤에 온 429 도 멈춤(멈춤이 「첫 일시 실패 사유」 에 묶여 있으면 이 경우를 놓침).
func TestOfficialServerErrorThenRateLimitStops(t *testing.T) {
	srv := &officialAuthServer{getCode: http.StatusInternalServerError}
	a := officialAuthAdapter(t, srv, true)
	ctx := context.Background()
	call := func(wantReason string, wantGets int) {
		t.Helper()
		got, err := a.Calendar(ctx, "KR", "2026-12-04")
		if err != nil || got.Status != officialStatusUnconfirmed || got.Reason != wantReason {
			t.Fatalf("달력 = %s/%s %v, want unconfirmed/%s", got.Status, got.Reason, err, wantReason)
		}
		if g, _ := srv.counts(); g != wantGets {
			t.Fatalf("GET %d, want %d", g, wantGets)
		}
	}
	call("official_server", 1)
	call("official_server", 2) // 5xx 는 멈추지 않음
	srv.setGet(http.StatusTooManyRequests)
	call(officialReasonRateLimited, 3)
	if a.Transient() != "official_server" {
		t.Fatalf("일시 실패 %q, want official_server(첫 사유 그대로)", a.Transient())
	}
	call(officialReasonRateLimited, 3) // 429 뒤에는 보내지 않음
	call(officialReasonRateLimited, 3)
}

// TestOfficialRateLimitGuardOrder 는 문(blocked) 안의 순서를 고정함: 인증 걸쇠 → 호출 상한 → 429 멈춤.
// 새 가드를 맨 뒤에 둔 까닭: 앞의 두 가드의 사유(실행을 멈추는 사유 · 「상한을 올려 다시 실행」 안내)가 가려지지 않게.
func TestOfficialRateLimitGuardOrder(t *testing.T) {
	for _, tc := range []struct {
		name       string
		max        int
		auth, rate bool
		st, reason string
		transient  string
	}{
		{"auth outranks", 5, true, true, officialStatusUnconfirmed, officialReasonAuthStopped, ""},
		{"cap outranks", 0, false, true, officialStatusUnconfirmed, officialReasonCallCap, officialReasonCallCap},
		{"rate limited", 5, false, true, officialStatusUnconfirmed, officialReasonRateLimited, ""},
		{"open", 5, false, false, "", "", ""},
	} {
		a := newOfficialAdapter(&officialTrapReader{}, tc.max)
		a.authStopped, a.rateLimited = tc.auth, tc.rate
		if st, reason := a.blocked(); st != tc.st || reason != tc.reason || a.Transient() != tc.transient {
			t.Errorf("%s: blocked = %q/%q 일시 실패 %q, want %q/%q · %q", tc.name, st, reason, a.Transient(), tc.st, tc.reason, tc.transient)
		}
	}
}

// TestOfficialUnlatchedCalendarRestoresRateLimit 는 창 확인 전용 달력 호출이 429 깃발도 부르기 전 값으로 되돌림을 고정함(D10 135 (바) —
// 창 확인의 일시 실패는 본 호출에 걸쇠를 남기지 않음. 창 확인은 windowCall 이 스스로 멈춤).
func TestOfficialUnlatchedCalendarRestoresRateLimit(t *testing.T) {
	ctx := context.Background()
	srv := &officialAuthServer{getCode: http.StatusTooManyRequests}
	a := officialAuthAdapter(t, srv, true)
	res, err := a.calendarUnlatched(ctx, "KR", "2026-12-04")
	if err != nil || res.Reason != officialReasonRateLimited || a.rateLimited || a.Transient() != "" {
		t.Fatalf("창 확인 호출 = %s %v 깃발 %v 걸쇠 %q, want %s · 깃발 거짓 · 걸쇠 없음", res.Reason, err, a.rateLimited, a.Transient(), officialReasonRateLimited)
	}
	if _, err := a.Calendar(ctx, "KR", "2026-12-04"); err != nil {
		t.Fatal(err)
	}
	if g, _ := srv.counts(); g != 2 || !a.rateLimited {
		t.Errorf("본 호출 뒤 GET %d 깃발 %v, want 2 · 참(창 확인의 429 는 본 호출을 막지 않고, 본 호출의 429 는 깃발을 세움)", g, a.rateLimited)
	}
	// 본 호출이 이미 429 를 받은 어댑터: 창 확인 호출은 보내지 않고, 깃발은 그대로 참.
	srv2 := &officialAuthServer{}
	b := officialAuthAdapter(t, srv2, true)
	b.rateLimited = true
	res, err = b.calendarUnlatched(ctx, "KR", "2026-12-04")
	if g, _ := srv2.counts(); err != nil || res.Reason != officialReasonRateLimited || g != 0 || !b.rateLimited {
		t.Errorf("깃발 선 어댑터의 창 확인 호출 = %s %v GET %d 깃발 %v, want %s · 0 · 참", res.Reason, err, g, b.rateLimited, officialReasonRateLimited)
	}
}

// TestRunStopsAfterFirstRateLimit 는 실행 전체에서 같은 것을 고정함: 종목 봉이 429 면 그 단계는 쓰지 않고, 보낸 429 응답은 한 번뿐임
// (전송 계측의 `429×1`). 오류 문구에는 「상한을 올려 다시 실행」 안내가 붙지 않음(상한이 아니라 서버 한도).
func TestRunStopsAfterFirstRateLimit(t *testing.T) {
	day := "2025-10-27"
	w := newRunWorld(t, []string{day})
	if rc, _, errOut := w.run(t, atKST(day, 15, 45), "--market", "KR", "--date", day, "--stage", StageFills); rc != 0 {
		t.Fatalf("체결 단계 rc %d %s", rc, errOut)
	}
	w.f.fail = func(rw http.ResponseWriter, r *http.Request) bool {
		if r.URL.Path == "/api/v1/candles" {
			http.Error(rw, "slow", http.StatusTooManyRequests)
			return true
		}
		return false
	}
	rc, _, errOut := w.run(t, atKST(day, 20, 30), "--market", "KR", "--date", day, "--stage", stageSignals)
	if rc != 1 || !strings.Contains(errOut, "official API transient failure ("+officialReasonRateLimited+") — stage not written") {
		t.Fatalf("rc %d err %q, want a dropped stage with the rate-limit reason", rc, errOut)
	}
	if !strings.Contains(errOut, " 429×1 ·") {
		t.Errorf("err %q, want exactly one 429 response in the meter(429×1) — no request after the first 429", errOut)
	}
	if strings.Contains(errOut, "호출 상한 도달") {
		t.Errorf("err %q, the call-cap advice must not appear for a server rate limit", errOut)
	}
}
