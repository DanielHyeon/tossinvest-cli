package console

// a241 L1 · L1b — 「사기 전 확인」 화면의 route · 캐시 · 읽기 전용 · 시안(analysis/screens/v3) 시험.
// 시세는 지어낸 seam(stubPreTrade), 장부는 임시 폴더의 지어낸 장부로만 — 실 API · 운영 장부 0. 종목 · 이름 · 금액은 지어낸 것.

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/config"
	"github.com/JungHoonGhae/tossinvest-cli/internal/domain"
	"github.com/JungHoonGhae/tossinvest-cli/internal/journal"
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

// ptNames 는 지어낸 종목명 표임.
// 응답에 빠진 종목이 있으면 공유 이름 캐시가 1분 동안 다시 묻지 않음(instrument_names.go — 부분 응답 쉼) — 그래서 지어낸 세 종목을 다 둠.
var ptNames = []InstrumentName{{Market: "kr", Symbol: ptKRSymbol, Name: "예시전자"}, {Market: "kr", Symbol: "777777", Name: "테스트화학"},
	{Market: "kr", Symbol: "888888", Name: "가상바이오"}}

// ptHarness 는 지어낸 시세 seam · 편입 설정 · 종목명 · 움직일 수 있는 시계로 콘솔을 띄움.
func ptHarness(t *testing.T, stub PreTradeReader, now *time.Time, tweak ...func(*Options)) *harness {
	t.Helper()
	h := newHarness(t, append([]func(*Options){func(o *Options) {
		o.PreTrade = stub
		o.Settings = &fakeSettings{block: config.Adoption{Enabled: true, DefaultStopPct: 0.03}}
		o.InstrumentNames = &a061InstrumentNames{rows: ptNames}
		o.Now = func() time.Time { return *now }
	}}, tweak...)...)
	h.authenticate(t)
	return h
}

// ptDetails 는 페이지의 <details> 블록을 걷어 낸 본문임 — 본문에 보이면 안 되는 문구를 잴 때 씀.
var ptDetailsBlock = regexp.MustCompile(`(?s)<details>.*?</details>`)

func ptBodyOutsideFolds(page string) string { return ptDetailsBlock.ReplaceAllString(page, "") }

func TestA241PreTradeChaseScreenMatchesTheApprovedDraft(t *testing.T) {
	in := ptKRInput(10360) // 추격 한도 10,300원 위
	stub := &stubPreTrade{reading: in.Reading}
	now := in.Now
	h := ptHarness(t, stub, &now)

	resp := h.get(t, "/buy-check?symbol="+ptKRSymbol+"&by=shares&qty=10")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /buy-check = %d", resp.StatusCode)
	}
	if got := resp.Header.Get("Content-Security-Policy"); got != consoleHTMLCSP {
		t.Fatalf("CSP = %q — 공통 보안 머리를 거치지 않음", got)
	}
	if got := resp.Header.Get("Referrer-Policy"); got != "same-origin" {
		t.Fatalf("Referrer-Policy = %q", got)
	}
	page := body(t, resp)
	for _, want := range []string{
		`<body data-screen="buy-check">`, `<a class="back" href="/">‹ 콘솔</a>`, "<h1>사기 전 확인</h1>",
		"<b>예시전자</b>", "999999 · 한국 · 정규장",
		`<span class="state chase">추격 자리</span>`,
		`지금가 <b class="num">10,360원</b>이 추격 한도보다 <b class="num">60원</b> 위예요. 오늘 이미 하루 평균 움직임의 <b class="num">2.3배</b>를 올랐습니다.`,
		`<p class="buy num">10,300원 <small>이하 지정가</small></p>`, "추격 한도 가격이에요. 지금가로 사면 추격입니다.",
		"9,991원", `<span class="tag stop">−3%</span>`, "하루 평균 움직임의 1.5배 — 평범한 날에도 닿을 수 있어요",
		"10주 · 103,000원", `<span class="tag ok">300만 원 안</span>`, "오늘 콘솔 주문 0원 / 5,000만 원",
		"&#43;1.2% 넘으면 손절선이 본전으로", "그 뒤 고점에서 2% 밀리면 팔아요", // html/template 이 「+」 를 &#43; 로 씀
		"10:00:00 시세 기준 (한국 시간)",
		"가격 · 수량 바꾸기", `<input type="radio" name="by" value="shares" checked>`, `placeholder="10,300"`,
		"가격을 비우면 추격 한도로 계산해요.", "다시 계산",
		"<summary>숫자의 근거</summary>", "오늘 저점 + 평균 움직임 × 2", "2배 · 오전 9시 전은 72건 표본 값", "엔진과 같은 비용 계산",
		"<summary>기업가치 적정가</summary>", "아직 연결하지 않았어요. 재무 자료를 붙이면 여기에 보여 드려요.",
		"<summary>이 화면의 경계</summary>", "이 화면은 조회만 해요. 주문은 토스 앱에서 합니다.",
		"최근 확인한 종목은 콘솔을 다시 켜면 비워져요.",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("화면에 %q 가 없음", want)
		}
	}
	// 개발 용어 · 옛 판정 낱말 · 「막지 않습니다」 반복 · Go 시간 표기가 사용자 화면에 없어야 함.
	for _, bad := range []string{"seam", "exit_trailing_floor", "편입 대상", "엔진 비용 모형", "보통", "주의", "막지 않습니다", "30s", "15s", "UTC", ":00Z"} {
		if strings.Contains(page, bad) {
			t.Errorf("화면에 %q 가 있음", bad)
		}
	}
	// 공통 nav · 상태 줄 · 공통 스타일 토큰은 이 화면에 싣지 않음(이 화면만 토스 참고 모양 — 사람 결정 ①).
	for _, common := range []string{`aria-label="주요 화면"`, `class="console-status"`, "--surface-0"} {
		if strings.Contains(page, common) {
			t.Errorf("공통 화면 조각 %q 가 이 화면에 들어옴", common)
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

func TestA241PreTradeNoChaseScreenIsGreyWithItsBoundary(t *testing.T) {
	in := ptKRInput(10040)
	now := in.Now
	h := ptHarness(t, &stubPreTrade{reading: in.Reading}, &now)
	page := body(t, h.get(t, "/buy-check?symbol="+ptKRSymbol))
	for _, want := range []string{
		`<span class="state none">추격 신호 없음</span>`,
		`<b class="num">10,300원</b>을 넘기면 추격이에요. 지금가 <b class="num">10,040원</b>은 그 아래입니다.`,
		`<p class="buy num">10,040원 <small>지정가</small></p>`, "지금가예요. 이 가격에 산다고 보고 계산했습니다.",
		"가격을 비우면 지금가로 계산해요.", "주 수나 금액을 넣어 주세요",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("화면에 %q 가 없음", want)
		}
	}
	if states := regexp.MustCompile(`class="state ([a-z]+)"`).FindAllStringSubmatch(page, -1); len(states) != 1 || states[0][1] != "none" {
		t.Errorf("상태 알약 = %v, want state none 하나", states)
	}
}

func TestA241PreTradeUnknownHidesTheOrderSheet(t *testing.T) {
	in := ptKRInput(10100)
	stub := &stubPreTrade{err: errors.New("fabricated broker outage")}
	now := in.Now
	h := ptHarness(t, stub, &now)
	resp := h.get(t, "/buy-check?symbol="+ptKRSymbol+"&price=10000&qty=10")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("읽기 실패 = %d, want 200(실패는 화면의 문장)", resp.StatusCode)
	}
	page := body(t, resp)
	for _, want := range []string{
		`<span class="state unknown">판정 못 함</span>`,
		"오늘 시세를 읽지 못했어요. 추격인지 알 수 없어서 살 가격과 손절선을 보여 주지 않습니다.",
		"잠시 뒤 다시 조회해 보세요.", ">다시 조회</button>", "시도한 시각 10:00:00 (한국 시간)",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("화면에 %q 가 없음", want)
		}
	}
	outside := ptBodyOutsideFolds(page)
	for _, hidden := range []string{`<p class="lab">살 가격</p>`, "손절선</dt>", "가격 · 수량 바꾸기", "다시 계산", "fabricated broker outage", "100,000원"} {
		if strings.Contains(outside, hidden) {
			t.Errorf("판정 못 함 화면 본문에 %q 가 보임", hidden)
		}
	}
	if !strings.Contains(page, "fabricated broker outage") {
		t.Error("오류 원문이 근거 접기의 기술 정보에도 없음")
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
	if n := strings.Count(page, "<form"); n != strings.Count(page, `method="get" action="/buy-check"`) {
		t.Errorf("폼 %d 개 중 GET /buy-check 가 아닌 것이 있음", n)
	}
	// 단추는 조회 · 다시 계산 둘 — 주문 · 매수 · 확정 단추와 /buy-check/… 하위 경로는 L3(사람 결정 뒤).
	if n := strings.Count(page, "<button"); n != 2 || !strings.Contains(page, `<button type="submit">조회</button>`) || !strings.Contains(page, `<button class="btn" type="submit">다시 계산</button>`) {
		t.Errorf("단추 %d 개 — 조회 · 다시 계산 둘이어야 함", n)
	}
	for _, word := range []string{"매수</button>", "확정", "/buy-check/"} {
		if strings.Contains(page, word) {
			t.Errorf("화면에 %q 가 있음 — L3 전에는 없어야 함", word)
		}
	}
	if !strings.Contains(page, `name="viewport"`) {
		t.Error("휴대폰 폭 viewport 가 빠짐")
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

func TestA241PreTradeSymbolErrorIsSummarisedAndFocused(t *testing.T) {
	in := ptKRInput(10100)
	stub := &stubPreTrade{reading: in.Reading}
	now := in.Now
	h := ptHarness(t, stub, &now)

	if page := body(t, h.get(t, "/buy-check")); !strings.Contains(page, `id="symbol"`) || strings.Contains(page, "autofocus") {
		t.Fatal("빈 조회가 입력 폼을 보이지 않거나 오류 없이 autofocus 를 둠")
	}
	page := body(t, h.get(t, "/buy-check?symbol="+url.QueryEscape("12345<b>")))
	if strings.Contains(page, "12345<b>") {
		t.Fatal("잘못된 종목 코드를 이스케이프하지 않음")
	}
	for _, want := range []string{`<div class="errors" role="alert"`, `<a href="#symbol">종목 코드: 종목 코드를 확인해 주세요`, `aria-invalid="true"`} {
		if !strings.Contains(page, want) {
			t.Errorf("오류 화면에 %q 가 없음", want)
		}
	}
	if n := strings.Count(page, "autofocus"); n != 1 || !regexp.MustCompile(`<input id="symbol"[^>]*autofocus`).MatchString(page) {
		t.Errorf("autofocus %d 개 — 종목 코드 칸 하나여야 함", n)
	}
	if got := stub.count(); got != 0 {
		t.Fatalf("종목 코드 없이 · 잘못된 코드로 시세를 읽음: %d", got)
	}
}

func TestA241PreTradeInputErrorFocusesTheFirstBadField(t *testing.T) {
	in := ptKRInput(10100)
	now := in.Now
	h := ptHarness(t, &stubPreTrade{reading: in.Reading}, &now)
	page := body(t, h.get(t, "/buy-check?symbol="+ptKRSymbol+"&price=1"+strings.Repeat("0", 33)+"&qty=1.5"))
	for _, want := range []string{`<a href="#p">가격:`, `<a href="#q">주 수 또는 금액:`, `id="p-err"`, `<p id="q-err" class="field-err">`} {
		if !strings.Contains(page, want) {
			t.Errorf("입력 오류 화면에 %q 가 없음 — 33자 넘는 가격은 잘라 쓰지 않고 오류여야 함", want)
		}
	}
	if n := strings.Count(page, "autofocus"); n != 1 || !regexp.MustCompile(`id="p"[^>]*autofocus`).MatchString(page) {
		t.Errorf("autofocus %d 개 — 첫 오류 칸(가격) 하나여야 함", n)
	}
	page = body(t, h.get(t, "/buy-check?symbol="+ptKRSymbol+"&qty=1.5"))
	if !regexp.MustCompile(`id="q"[^>]*autofocus`).MatchString(page) {
		t.Error("수량만 틀렸을 때 수량 칸에 autofocus 가 없음")
	}
}

func TestA241PreTradeFarPriceWarnsUnderTheField(t *testing.T) {
	in := ptKRInput(10000)
	now := in.Now
	h := ptHarness(t, &stubPreTrade{reading: in.Reading}, &now)
	page := body(t, h.get(t, "/buy-check?symbol="+ptKRSymbol+"&price=8000&qty=1"))
	if !strings.Contains(page, `<p id="p-warn" class="pwarn">지금가보다 20.0% 낮아요 — 오타인지 확인하세요</p>`) {
		t.Fatal("±10% 경고가 가격 칸 아래에 없음")
	}
	if !strings.Contains(page, `<p class="buy num">8,000원 <small>지정가</small></p>`) {
		t.Fatal("경고가 계산을 막음")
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
	if !strings.Contains(page, "실계좌 검증이 도는 중이라 시세를 읽지 않았어요.") {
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
	if !strings.Contains(page, "새로 읽지 못해 10:00:00(한국 시간)에 읽은 값을 보여 줘요.") || !strings.Contains(page, "<dd>10,100원</dd>") {
		t.Fatal("한도 안의 앞 읽기를 보이지 않음")
	}
	now = now.Add(preTradeTTL)
	page = body(t, h.get(t, "/buy-check?symbol="+ptKRSymbol)) // 실패 — 30초 전 읽기는 판정에 쓰지 않음
	if !strings.Contains(page, "마지막으로 읽은 시세가 오래돼 판정에 쓰지 않았어요.") || !strings.Contains(page, `class="state unknown"`) {
		t.Fatal("오래된 시세로 판정함")
	}
	if strings.Contains(page, "<dd>10,100원</dd>") {
		t.Fatal("오래된 지금가를 칸에 보임")
	}
	if strings.Contains(page, "30s") {
		t.Fatal("Go 시간 표기(30s)가 화면에 보임")
	}
}

func TestA241PreTradeNameAndItsMissingSentence(t *testing.T) {
	in := ptKRInput(10100)
	now := in.Now
	h := ptHarness(t, &stubPreTrade{reading: in.Reading}, &now, func(o *Options) {
		o.InstrumentNames = &a061InstrumentNames{rows: nil}
	})
	page := body(t, h.get(t, "/buy-check?symbol="+ptKRSymbol))
	if !strings.Contains(page, "<b>999999</b>") || !strings.Contains(page, "종목 이름을 읽지 못했어요 — 코드를 다시 확인하세요") {
		t.Fatal("이름을 못 읽었을 때 코드를 크게 보이고 확인 문장을 두지 않음")
	}
}

func TestA241PreTradeChipsCarryTheSymbolOnly(t *testing.T) {
	in := ptKRInput(10100)
	now := in.Now
	holdings := &countingHoldings{rows: []domain.Position{{Symbol: "888888", Name: "가상바이오", MarketType: "KR", Quantity: 1}}}
	h := ptHarness(t, &stubPreTrade{reading: in.Reading}, &now, func(o *Options) { o.Holdings = holdings })

	// 보유 칩은 이미 있는 보유 스냅숏만 씀 — 이 화면은 보유 조회를 새로 부르지 않음.
	page := body(t, h.get(t, "/buy-check"))
	if holdings.count() != 0 || strings.Contains(page, "가상바이오") {
		t.Fatalf("이 화면이 보유를 새로 읽음(호출 %d)", holdings.count())
	}
	h.get(t, "/positions") // 포지션 화면이 스냅숏을 채움
	calls := holdings.count()

	h.get(t, "/buy-check?symbol=888888") // 보유 종목도 조회해 둠 — 최근 칩에는 다시 나오지 않아야 함
	h.get(t, "/buy-check?symbol=777777&price=5000&qty=3")
	page = body(t, h.get(t, "/buy-check?symbol="+ptKRSymbol+"&price=10000&by=amount&qty=100000"))
	if holdings.count() != calls {
		t.Fatalf("이 화면이 보유를 새로 읽음: %d → %d", calls, holdings.count())
	}
	for _, want := range []string{
		`<li class="h">보유</li><li><a href="/buy-check?symbol=888888">가상바이오 <small>888888</small></a></li>`,
		// 최근 칩은 지금 보는 종목 · 보유 종목을 빼고 메모리의 최근 조회만.
		`<li class="h">최근</li><li><a href="/buy-check?symbol=777777">테스트화학 <small>777777</small></a></li></ul>`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("칩 줄에 %q 가 없음 — %s", want, regexp.MustCompile(`(?s)<ul class="chips".*?</ul>`).FindString(page))
		}
	}
	if n := strings.Count(page, `href="/buy-check?symbol=888888"`); n != 1 {
		t.Errorf("보유 종목 칩이 %d 번 — 보유 줄에 한 번만이어야 함", n)
	}
	for _, href := range regexp.MustCompile(`href="(/buy-check[^"]*)"`).FindAllStringSubmatch(page, -1) {
		if strings.Contains(href[1], "price") || strings.Contains(href[1], "qty") {
			t.Errorf("링크 %q 가 가격 · 수량을 실음 — 종목을 바꾸면 가격이 비워져야 함", href[1])
		}
	}
	// 검색 폼은 종목만 싣고, 가격 · 수량 폼만 종목을 hidden 으로 실음.
	search := regexp.MustCompile(`(?s)<form class="search".*?</form>`).FindString(page)
	if strings.Contains(search, `name="price"`) || strings.Contains(search, `name="qty"`) {
		t.Error("새 종목 검색 폼이 앞 종목 가격을 실음")
	}
}

func TestA241PreTradeRecentSellFromTheJournal(t *testing.T) {
	in := ptKRInput(10360) // 살 가격 10,300
	now := in.Now          // 2026-03-18 10:00 KST
	dir := t.TempDir()
	path := filepath.Join(dir, journal.DBFileName)
	seedEngineJournal(t, path, `INSERT INTO fill_events
		(order_id, account_ref, symbol, market, trading_day, side, delta_quantity, cumulative_quantity, average_price, broker_visible_at, committed_at)
		VALUES ('o-1','acct','999999','kr','2026-03-14','SELL','5','5','10100','','2026-03-14T05:00:00Z'),
		       ('o-0','acct','999999','kr','2026-02-15','SELL','5','5','9000','','2026-02-15T05:00:00Z');`)
	h := ptHarness(t, &stubPreTrade{reading: in.Reading}, &now, func(o *Options) { o.JournalPath = path })
	page := body(t, h.get(t, "/buy-check?symbol="+ptKRSymbol))
	if !strings.Contains(page, `<p class="resold num">이 종목을 <b>03-14</b>에 <b>10,100원</b>에 팔았어요. 지금 사면 판 값보다 비싸게 다시 사는 거예요.</p>`) {
		t.Fatal("판 값보다 비싸게 다시 사는 경고 상자가 없음")
	}
	page = body(t, h.get(t, "/buy-check?symbol="+ptKRSymbol+"&price=10000"))
	if !strings.Contains(page, `<p class="sold num">최근 매도: 03-14 10,100원</p>`) || strings.Contains(page, `class="resold`) {
		t.Fatal("싸게 사는 경우 중립 한 줄이 아님")
	}
	// 30일 밖(2월 15일)만 있으면 줄 생략.
	other := filepath.Join(t.TempDir(), journal.DBFileName)
	seedEngineJournal(t, other, `INSERT INTO fill_events
		(order_id, account_ref, symbol, market, trading_day, side, delta_quantity, cumulative_quantity, average_price, broker_visible_at, committed_at)
		VALUES ('o-0','acct','999999','kr','2026-02-15','SELL','5','5','9000','','2026-02-15T05:00:00Z');`)
	h = ptHarness(t, &stubPreTrade{reading: in.Reading}, &now, func(o *Options) { o.JournalPath = other })
	page = body(t, h.get(t, "/buy-check?symbol="+ptKRSymbol))
	if strings.Contains(page, "최근 매도") || strings.Contains(page, "팔았어요") || strings.Contains(page, "최근 매도 기록을 읽지 못함") {
		t.Fatal("30일 밖 매도를 보이거나 읽기 실패로 적음")
	}
	// 장부를 못 읽으면 줄 생략 + 근거 접기에 한 줄.
	broken := filepath.Join(t.TempDir(), journal.DBFileName)
	seedEngineJournal(t, broken, "")
	bumpSchemaVersion(t, broken, journal.SchemaVersion+1)
	h = ptHarness(t, &stubPreTrade{reading: in.Reading}, &now, func(o *Options) { o.JournalPath = broken })
	page = body(t, h.get(t, "/buy-check?symbol="+ptKRSymbol))
	if strings.Contains(ptBodyOutsideFolds(page), "최근 매도") || !strings.Contains(page, "<p>최근 매도 기록을 읽지 못함</p>") {
		t.Fatal("장부 읽기 실패가 근거 접기 한 줄이 아님")
	}
}

func TestA241OtherScreensLinkToThePreTradeCheck(t *testing.T) {
	h := newDashboardHarness(t)
	h.holdings.rows = []domain.Position{{Symbol: "999999", Name: "예시전자", MarketType: "KR", Quantity: 1, AveragePrice: 1000, CurrentPrice: 1000}}
	h.authenticate(t)
	if page := h.page(t, "/positions"); !strings.Contains(page, `<a class="buy-check-link" href="/buy-check?symbol=999999">사기 전 확인</a>`) {
		t.Error("포지션 화면의 보유 행에 「사기 전 확인」 링크가 없음")
	}
	signals := renderSignals(t, newSignalsHarness(t, &stubSignals{reading: oneMarket(neverChecked("999999"))}))
	if !strings.Contains(signals, `<a class="buy-check-link" href="/buy-check?symbol=999999">사기 전 확인</a>`) {
		t.Error("신호 화면의 후보 행에 「사기 전 확인」 링크가 없음")
	}
}

func TestA241PreTradeAdoptionWarningIsRendered(t *testing.T) {
	in := ptKRInput(10040)
	now := in.Now
	h := ptHarness(t, &stubPreTrade{reading: in.Reading}, &now, func(o *Options) {
		o.Settings = &fakeSettings{block: config.Adoption{Enabled: false, DefaultStopPct: 0.03}}
	})
	page := body(t, h.get(t, "/buy-check?symbol="+ptKRSymbol))
	if !strings.Contains(page, `<small class="warn">자동관리가 꺼져 있어 사도 엔진이 손절을 걸지 않아요.</small>`) {
		t.Fatal("엔진이 손절을 걸지 않는다는 경고가 손절선 줄에 없음")
	}
}

func TestA241PreTradeAmountRadioDrivesTheQuantityField(t *testing.T) {
	in := ptKRInput(10040)
	now := in.Now
	h := ptHarness(t, &stubPreTrade{reading: in.Reading}, &now)
	page := body(t, h.get(t, "/buy-check?symbol="+ptKRSymbol+"&price=10000&by=amount&qty=100000"))
	for _, want := range []string{"10주 · 100,000원", `<input type="radio" name="by" value="amount" checked>`} {
		if !strings.Contains(page, want) {
			t.Errorf("금액 입력 화면에 %q 가 없음", want)
		}
	}
	if strings.Contains(page, `value="shares" checked`) {
		t.Error("금액을 골랐는데 주 수 라디오가 선택됨")
	}
	page = body(t, h.get(t, "/buy-check?symbol="+ptKRSymbol+"&by=amount&qty=abc"))
	if !strings.Contains(page, `<a href="#q">주 수 또는 금액:`) || !regexp.MustCompile(`id="q"[^>]*autofocus`).MatchString(page) {
		t.Error("금액 오류가 수량 칸 요약 · autofocus 로 가지 않음")
	}
}

func TestA241PreTradeUnknownDropsErrorsForHiddenFields(t *testing.T) {
	now := ptKRInput(10040).Now
	h := ptHarness(t, &stubPreTrade{err: errors.New("fabricated outage")}, &now)
	page := body(t, h.get(t, "/buy-check?symbol="+ptKRSymbol+"&price=abc&qty=1.5"))
	if strings.Contains(page, `class="errors"`) || strings.Contains(page, "autofocus") {
		t.Fatal("판정 못 함 화면이 보이지 않는 칸의 오류 요약 · autofocus 를 둠")
	}
}

func TestA241PreTradeUnwiredIsNotATransientFailure(t *testing.T) {
	now := ptKRInput(10040).Now
	h := ptHarness(t, nil, &now, func(o *Options) { o.PreTrade = nil })
	page := body(t, h.get(t, "/buy-check?symbol="+ptKRSymbol))
	if n := strings.Count(page, "이 콘솔은 시세를 읽도록 연결되어 있지 않아요."); n != 1 {
		t.Errorf("미배선 문장 %d 번 — 한 번이어야 함", n)
	}
	if strings.Contains(page, "잠시 뒤 다시 조회해 보세요.") {
		t.Error("다시 조회로 풀리지 않는 미배선에 「잠시 뒤 다시」 권고를 붙임")
	}
}

func TestA241PreTradeRecentChipsAreDedupedAndCapped(t *testing.T) {
	in := ptKRInput(10040)
	now := in.Now
	h := ptHarness(t, &stubPreTrade{reading: in.Reading}, &now)
	recent := func(h *harness) string {
		chips := regexp.MustCompile(`href="/buy-check\?symbol=(\d+)"`).FindAllStringSubmatch(body(t, h.get(t, "/buy-check")), -1)
		var got []string
		for _, c := range chips {
			got = append(got, c[1])
		}
		return strings.Join(got, ",")
	}
	for _, symbol := range []string{"100001", "100002", "100003", "100004", "100005", "100006"} {
		h.get(t, "/buy-check?symbol="+symbol)
	}
	if got := recent(h); got != "100006,100005,100004,100003,100002" {
		t.Fatalf("최근 칩 = %s, want 최신순 5개", got)
	}
	// 같은 종목을 다시 보면 앞으로 옮겨 한 번만(상한이 가리지 않게 상한보다 적은 수로 잼).
	h = ptHarness(t, &stubPreTrade{reading: in.Reading}, &now)
	for _, symbol := range []string{"100001", "100002", "100001"} {
		h.get(t, "/buy-check?symbol="+symbol)
	}
	if got := recent(h); got != "100001,100002" {
		t.Fatalf("최근 칩 = %s, want 100001,100002(중복 없음)", got)
	}
}
