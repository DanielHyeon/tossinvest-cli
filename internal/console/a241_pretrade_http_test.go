package console

// a241 L1 — 「사기 전 확인」 화면의 route · 캐시 · 읽기 전용 시험. 시세는 지어낸 seam(stubPreTrade)으로만 — 실 API 0.

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/config"
	"github.com/JungHoonGhae/tossinvest-cli/internal/runlock"
)

type stubPreTrade struct {
	mu      sync.Mutex
	reading PreTradeReading
	err     error
	calls   []string
}

func (s *stubPreTrade) Read(_ context.Context, market, symbol string) (PreTradeReading, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls = append(s.calls, market+"|"+symbol)
	return s.reading, s.err
}

func (s *stubPreTrade) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.calls)
}

// ptHarness 는 지어낸 시세 seam · 편입 설정 · 움직일 수 있는 시계로 콘솔을 띄움.
func ptHarness(t *testing.T, stub PreTradeReader, now *time.Time) *harness {
	t.Helper()
	h := newHarness(t, func(o *Options) {
		o.PreTrade = stub
		o.Settings = &fakeSettings{block: config.Adoption{Enabled: true, DefaultStopPct: 0.03}}
		o.Now = func() time.Time { return *now }
	})
	h.authenticate(t)
	return h
}

func TestA241PreTradeScreenRendersTheCheckAndReadsOncePerTTL(t *testing.T) {
	in := ptKRInput(10360) // 추격 한도 10,300원 위 → 주의 + 한도 권고
	stub := &stubPreTrade{reading: in.Reading}
	now := in.Now
	h := ptHarness(t, stub, &now)

	resp := h.get(t, "/buy-check?symbol="+ptKRSymbol+"&shares=10")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /buy-check = %d", resp.StatusCode)
	}
	page := body(t, resp)
	for _, want := range []string{
		"사기 전 확인", `data-verdict="caution"`, "추격 매수", "10,300원", "이하로 지정가 매수를 권함",
		"9,900원", "200.0원", "정규장 시간대", "10,049원 (−3%)", "추적 하한", "10주", "103,600원",
		"1회 상한 3,000,000원 이내", "하루 누적 상한 50,000,000원", "계산 불가 — 재무 자료 경로 없음",
		"72건 표본", "편입 대상",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("화면에 %q 가 없음", want)
		}
	}
	if got := stub.count(); got != 1 {
		t.Fatalf("첫 조회의 읽기 = %d, want 1", got)
	}

	h.get(t, "/buy-check?symbol="+ptKRSymbol)
	now = now.Add(preTradeTTL - time.Second)
	h.get(t, "/buy-check?symbol="+ptKRSymbol)
	if got := stub.count(); got != 1 {
		t.Fatalf("TTL 안 재조회의 읽기 = %d, want 1(캐시)", got)
	}
	now = now.Add(time.Second)
	h.get(t, "/buy-check?symbol="+ptKRSymbol)
	if got := stub.count(); got != 2 {
		t.Fatalf("TTL 이 지난 재조회의 읽기 = %d, want 2", got)
	}
}

func TestA241PreTradeScreenIsAReadOnlyGET(t *testing.T) {
	in := ptKRInput(10100)
	stub := &stubPreTrade{reading: in.Reading}
	now := in.Now
	h := ptHarness(t, stub, &now)

	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete} {
		req, err := http.NewRequest(method, h.srv.URL+"/buy-check?symbol="+ptKRSymbol, nil)
		if err != nil {
			t.Fatal(err)
		}
		resp, err := h.client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusMethodNotAllowed {
			t.Errorf("%s /buy-check = %d, want 405", method, resp.StatusCode)
		}
	}
	if form := h.post(t, "/buy-check", url.Values{"csrf": {h.csrf}, "symbol": {ptKRSymbol}}); form.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("CSRF 를 실은 POST = %d, want 405", form.StatusCode)
	}
	if got := stub.count(); got != 0 {
		t.Fatalf("거부된 요청이 시세를 읽음: %d", got)
	}

	page := strings.ToLower(body(t, h.get(t, "/buy-check?symbol="+ptKRSymbol)))
	if strings.Contains(page, `method="post"`) || strings.Contains(page, `name="csrf"`) {
		t.Error("조회 화면에 POST 폼 · CSRF 칸이 있음 — 상태를 바꾸는 폼은 이 로트에 없어야 함")
	}
	if !strings.Contains(page, `method="get" action="/buy-check#pt-verdict"`) {
		t.Error("조회 폼이 GET /buy-check 가 아님")
	}
	// 단추는 조회 「확인」 하나뿐 — 주문 · 매수 · 확정 단추와 /buy-check/… 하위 경로는 L3(사람 결정 뒤).
	if n := strings.Count(page, "<button"); n != 1 || !strings.Contains(page, `<button type="submit">확인</button>`) {
		t.Errorf("단추 %d 개 — 조회 「확인」 하나여야 함", n)
	}
	if strings.Contains(page, "/buy-check/") {
		t.Error("/buy-check 하위 경로(확인 · 확정)가 화면에 있음 — L3 전에는 없어야 함")
	}
	if !strings.Contains(page, `name="viewport"`) || !strings.Contains(page, "@media (max-width: 720px)") {
		t.Error("휴대폰 폭 규칙이 빠짐")
	}
}

func TestA241PreTradeScreenNeedsTheSessionGate(t *testing.T) {
	stub := &stubPreTrade{}
	h := newHarness(t, func(o *Options) { o.PreTrade = stub })
	if resp := h.get(t, "/buy-check?symbol="+ptKRSymbol); resp.StatusCode == http.StatusOK {
		t.Fatal("세션 없는 요청이 화면에 닿음")
	}
	if got := stub.count(); got != 0 {
		t.Fatalf("세션 없는 요청이 시세를 읽음: %d", got)
	}
}

func TestA241PreTradeScreenReadsNothingWithoutAValidSymbol(t *testing.T) {
	in := ptKRInput(10100)
	stub := &stubPreTrade{reading: in.Reading}
	now := in.Now
	h := ptHarness(t, stub, &now)

	if page := body(t, h.get(t, "/buy-check")); !strings.Contains(page, `id="pt-symbol"`) {
		t.Fatal("빈 조회가 입력 폼을 보이지 않음")
	}
	page := body(t, h.get(t, "/buy-check?symbol="+url.QueryEscape("12345<b>")))
	if !strings.Contains(page, "종목 코드 형식이 아님") || strings.Contains(page, "12345<b>") {
		t.Fatal("잘못된 종목 코드를 거르지 않거나 이스케이프하지 않음")
	}
	if got := stub.count(); got != 0 {
		t.Fatalf("종목 코드 없이 · 잘못된 코드로 시세를 읽음: %d", got)
	}
}

func TestA241PreTradeReadFailureIsASentenceOnThePage(t *testing.T) {
	in := ptKRInput(10100)
	stub := &stubPreTrade{err: errors.New("fabricated broker outage")}
	now := in.Now
	h := ptHarness(t, stub, &now)
	resp := h.get(t, "/buy-check?symbol="+ptKRSymbol+"&price=10000&shares=10")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("읽기 실패 = %d, want 200(실패는 화면의 문장)", resp.StatusCode)
	}
	page := body(t, resp)
	for _, want := range []string{"계산 불가 — 시세를 읽지 못함 — fabricated broker outage", "100,000원", "9,700원 (−3%)", `data-verdict="normal"`} {
		if !strings.Contains(page, want) {
			t.Errorf("화면에 %q 가 없음", want)
		}
	}
}

func TestA241PreTradeYieldsToALiveVerification(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "verify.lock")
	if _, err := runlock.Acquire(marker, time.Now()); err != nil {
		t.Fatal(err)
	}
	stub := &stubPreTrade{reading: ptKRInput(10100).Reading}
	h := newHarness(t, func(o *Options) {
		o.PreTrade = stub
		o.RunLockPath = marker
	})
	h.authenticate(t)
	page := body(t, h.get(t, "/buy-check?symbol="+ptKRSymbol))
	if got := stub.count(); got != 0 {
		t.Fatalf("실계좌 검증 중에 시세를 읽음: %d", got)
	}
	if !strings.Contains(page, "검증 중 — 읽기 보류") {
		t.Fatal("검증 중 보류 사유가 화면에 없음")
	}
}

// flakyPreTrade 는 성공 뒤 실패로 바뀌는 지어낸 seam 임.
type flakyPreTrade struct {
	stubPreTrade
	failAfter int
}

func (f *flakyPreTrade) Read(ctx context.Context, market, symbol string) (PreTradeReading, error) {
	reading, _ := f.stubPreTrade.Read(ctx, market, symbol)
	if f.count() > f.failAfter {
		return PreTradeReading{}, errors.New("fabricated later outage")
	}
	return reading, nil
}

func TestA241PreTradeCacheBoundsFailuresAndStaleness(t *testing.T) {
	in := ptKRInput(10100)
	failing := &stubPreTrade{err: errors.New("fabricated outage")}
	now := in.Now
	h := ptHarness(t, failing, &now)
	h.get(t, "/buy-check?symbol="+ptKRSymbol)
	h.get(t, "/buy-check?symbol="+ptKRSymbol)
	if got := failing.count(); got != 1 {
		t.Fatalf("TTL 안에서 실패를 다시 읽음: %d", got)
	}

	flaky := &flakyPreTrade{stubPreTrade: stubPreTrade{reading: in.Reading}, failAfter: 1}
	now = in.Now
	h = ptHarness(t, flaky, &now)
	h.get(t, "/buy-check?symbol="+ptKRSymbol) // 성공
	now = now.Add(preTradeTTL)
	page := body(t, h.get(t, "/buy-check?symbol="+ptKRSymbol)) // 실패 — 15초 전 읽기는 쓸 수 있음
	if !strings.Contains(page, "앞 읽기를 보임") || !strings.Contains(page, "10,100원") {
		t.Fatal("한도 안의 앞 읽기를 보이지 않음")
	}
	now = now.Add(preTradeTTL)
	page = body(t, h.get(t, "/buy-check?symbol="+ptKRSymbol)) // 실패 — 30초 전 읽기는 판정에 쓰지 않음
	if !strings.Contains(page, "전 값이라 판정에 쓰지 않음") || strings.Contains(page, `data-verdict="caution"`) {
		t.Fatal("오래된 시세로 판정함")
	}
	if strings.Contains(page, "<dd>10,100원") {
		t.Fatal("오래된 지금가를 칸에 보임")
	}
}

func TestA241OverLongInputIsRejectedNotClipped(t *testing.T) {
	in := ptKRInput(10100)
	stub := &stubPreTrade{reading: in.Reading}
	now := in.Now
	h := ptHarness(t, stub, &now)
	page := body(t, h.get(t, "/buy-check?symbol="+ptKRSymbol+"&price=1"+strings.Repeat("0", 33)))
	if !strings.Contains(page, `id="pt-price-err"`) {
		t.Fatal("33자 넘는 가격을 잘라서 계산함 — 입력 오류여야 함")
	}
}
