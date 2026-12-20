package main

// backtest_fetch_gate.go 는 백테스트 일봉 받기의 문(전송 계층)임(design D11 받기 조건 · D10 148).
// 기록 전송(sourceRecorder) 아래에 끼움 — 허용 목록 · 기준 주소 검사를 통과한 요청만 여기 닿음.
// 하는 일: 멈춤 걸쇠(401 · 토큰 발급 실패 · 하루 상한 · 원장 쓰기 실패), 하루 호출 원장(보내기 전에 적음), 한도 헤더 읽기, 호출 간격.
// 안 하는 일: 재시도(backtest_fetch.go 의 쪽 고리), 응답 본문 읽기(본문은 기록 전송과 공식 클라이언트 몫).
// 쉬는 자리는 전송 안이 아니라 논리 호출 앞(fetchPaced)임 — HTTP 클라이언트의 시간 제한이 요청 전체에 걸려 있어 전송 안에서 오래 쉬면 요청이 죽음.

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/domain"
	"github.com/JungHoonGhae/tossinvest-cli/internal/official"
)

const (
	// fetchDailyCap 은 하루(KST 날짜) 총 호출 상한임(사람 결정 2026-12-07 — design D11). 토큰 발급 POST 도 셈.
	fetchDailyCap = 1500

	fetchStopDailyCap = "daily_cap_reached"
	fetchStop401      = "stopped_401"
	fetchStopToken    = "stopped_token"
	fetchStopLedger   = "stopped_ledger"
)

// fetchUnknownInterval 은 한도 미상 모드의 바탕 간격임(「초당 1회로 시작」). 첫 응답 전에도 이 간격임.
const fetchUnknownInterval = time.Second

// fetchCall 은 호출 원장(<root>/calls.jsonl)의 한 줄임 — 보낸(보내려 한) 요청 하나. 주소 · 질의 · 헤더는 싣지 않음.
type fetchCall struct {
	At       string `json:"at"`
	Market   string `json:"market"`
	RunID    string `json:"run_id"`
	Endpoint string `json:"endpoint"`
}

// fetchLimits 는 응답의 한도 헤더 셋임. ok 는 셋 다 있고 정수이고 범위 안일 때만 참.
type fetchLimits struct {
	ok                      bool
	limit, remaining, reset int
}

// fetchReadLimits 는 X-RateLimit-Limit(초당 허용) · -Remaining · -Reset(토큰 1개 재충전 예상 초)을 읽음.
// 하나라도 없거나 비었거나 정수가 아니거나 Limit < 1 · Remaining < 0 · Reset < 0 이면 ok=false(값도 싣지 않음 — 한도 미상).
func fetchReadLimits(h http.Header) fetchLimits {
	var v [3]int
	for i, name := range []string{"X-RateLimit-Limit", "X-RateLimit-Remaining", "X-RateLimit-Reset"} {
		n, err := strconv.Atoi(h.Get(name))
		if err != nil || n < 0 {
			return fetchLimits{}
		}
		v[i] = n
	}
	if v[0] < 1 {
		return fetchLimits{}
	}
	return fetchLimits{ok: true, limit: v[0], remaining: v[1], reset: v[2]}
}

// fetchSeen 은 가장 최근 GET 응답의 상태 코드와 한도 헤더임(전송 오류면 빈 값).
type fetchSeen struct {
	code int
	lim  fetchLimits
}

// fetchGate 는 받기의 문임. 도구는 단일 고루틴이라 잠금 없음.
type fetchGate struct {
	next   http.RoundTripper
	now    func() time.Time
	sleep  func(context.Context, time.Duration) error
	calls  *os.File // 호출 원장(덧붙이기 전용으로 연 것)
	market Market
	runID  string

	day  string // 세고 있는 KST 날짜
	used int    // 그 날짜의 호출 수(원장에 이미 있던 줄 포함)
	sent int    // 이 실행이 보낸 요청 수

	stop string // 멈춤 걸쇠 사유 — 비어 있지 않으면 어떤 요청도 보내지 않음

	mode     string // "" = 아직 응답 없음
	minLimit int    // 이 실행에서 본 가장 작은 Limit(한도 앎 모드에서만 씀)
	slow     int    // 느림 배수 — 백오프 뒤 성공할 때마다 두 배(1 에서 시작)

	last   fetchSeen
	lastAt time.Time // 가장 최근 요청이 끝난 시각
	hold   time.Time // 이 시각 전에는 다음 논리 호출을 하지 않음(Reset · 백오프)
}

// RoundTrip 은 걸쇠 · 상한을 본 뒤 호출 줄을 적고 보냄. 응답의 상태와 헤더만 읽고 본문은 건드리지 않음.
func (g *fetchGate) RoundTrip(req *http.Request) (*http.Response, error) {
	refuse := func(why string) (*http.Response, error) {
		// RoundTripper 계약상 보내지 않을 때도 요청 본문을 닫음(토큰 발급 POST 본문이 닿는 자리).
		if req.Body != nil {
			req.Body.Close()
		}
		return nil, fmt.Errorf("a233: backtest fetch: %s — request not sent", why)
	}
	if g.stop != "" {
		return refuse(g.stop)
	}
	now := g.now()
	if day := now.In(kst).Format(time.DateOnly); day != g.day {
		g.day, g.used = day, 0 // KST 자정을 넘김 — 같은 root 에는 이 실행만 쓰므로(fetch.lock) 새 날짜의 줄은 아직 없음
	}
	if g.used >= fetchDailyCap {
		g.stop = fetchStopDailyCap
		return refuse(g.stop)
	}
	get := req.Method == http.MethodGet
	name := "official/token"
	if get {
		name = officialEndpointName(req.URL.Path)
	}
	// 보내기 전에 적음 — 보낸 뒤에 적으면 그 사이에 죽은 요청이 세어지지 않음(덜 세는 쪽). 적지 못하면 보내지 않음.
	line, err := json.Marshal(fetchCall{At: now.In(kst).Format(time.RFC3339), Market: string(g.market), RunID: g.runID, Endpoint: name})
	if err == nil {
		_, err = g.calls.Write(append(line, '\n'))
	}
	if err == nil {
		err = g.calls.Sync()
	}
	if err != nil {
		g.stop = fetchStopLedger
		return refuse(g.stop)
	}
	g.used++
	g.sent++
	g.last = fetchSeen{}
	resp, err := g.next.RoundTrip(req)
	g.lastAt = g.now()
	switch {
	case !get:
		// 토큰 발급 POST 가 실패하면 그 뒤 호출마다 키 · 비밀키를 실은 POST 가 되풀이됨 — 한 번 실패하면 끝(리뷰 A① 과 같은 뜻).
		if err != nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			g.stop = fetchStopToken
		}
	case err == nil:
		g.last = fetchSeen{code: resp.StatusCode, lim: fetchReadLimits(resp.Header)}
		if resp.StatusCode == http.StatusUnauthorized {
			// 401 즉시 멈춤 — 공식 클라이언트가 이어서 하려는 토큰 재발급 POST 와 재시도 GET 을 여기서 끊음(사람 지시: 토큰 재발급 반복 금지).
			g.stop = fetchStop401
		}
		if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 200 && resp.StatusCode < 300 {
			g.note(g.last.lim)
		}
	}
	return resp, err
}

// note 는 응답 하나의 한도 헤더로 모드를 정함. 미상은 한 번 되면 그 실행 끝까지 미상임(헤더가 오다 말다 하면 느린 쪽).
func (g *fetchGate) note(l fetchLimits) {
	if !l.ok {
		g.mode = fetchModeUnknown
	}
	if g.mode == fetchModeUnknown {
		return
	}
	g.mode = fetchModeKnown
	if g.minLimit == 0 || l.limit < g.minLimit {
		g.minLimit = l.limit // 종목 차트와 지수 차트는 한도 묶음이 다름 — 가장 작은 값으로 감
	}
	if l.remaining == 0 {
		g.holdFor(time.Duration(l.reset) * time.Second)
	}
}

// interval 은 지금의 평상 간격임: 한도 앎이면 2초 ÷ 가장 작은 Limit(실측 한도의 절반 이하), 아니면 1초 — 거기에 느림 배수.
func (g *fetchGate) interval() time.Duration {
	base := fetchUnknownInterval
	if g.mode == fetchModeKnown {
		base = 2 * time.Second / time.Duration(g.minLimit)
	}
	return base * time.Duration(g.slow)
}

// holdFor 는 지금부터 d 동안 다음 논리 호출을 막음(이미 더 긴 막음이 있으면 그대로).
func (g *fetchGate) holdFor(d time.Duration) {
	if until := g.now().Add(d); until.After(g.hold) {
		g.hold = until
	}
}

// wait 는 다음 논리 호출을 해도 되는 시각까지 쉼: 직전 요청 끝 + 평상 간격, 그리고 막음 시각 가운데 늦은 쪽. 첫 호출은 쉬지 않음.
func (g *fetchGate) wait(ctx context.Context) error {
	if g.lastAt.IsZero() {
		return nil
	}
	until := g.lastAt.Add(g.interval())
	if g.hold.After(until) {
		until = g.hold
	}
	if d := until.Sub(g.now()); d > 0 {
		return g.sleep(ctx, d)
	}
	return nil
}

// fetchPaced 는 읽기 메서드 앞에서 문의 간격을 지키는 감싸개임. 받기가 쓰는 다섯(일봉 둘 + 후보군 셋)만 감쌈.
type fetchPaced struct {
	officialReader
	g *fetchGate
}

func (p fetchPaced) Candles(ctx context.Context, symbol, interval string, count int, before string, adjusted bool) (domain.Chart, error) {
	if err := p.g.wait(ctx); err != nil {
		return domain.Chart{}, err
	}
	return p.officialReader.Candles(ctx, symbol, interval, count, before, adjusted)
}

func (p fetchPaced) MarketIndicatorCandles(ctx context.Context, symbol, interval string, count int, before string) (domain.MarketIndicatorCandles, error) {
	if err := p.g.wait(ctx); err != nil {
		return domain.MarketIndicatorCandles{}, err
	}
	return p.officialReader.MarketIndicatorCandles(ctx, symbol, interval, count, before)
}

func (p fetchPaced) ListedStocks(ctx context.Context, q official.ListedStocksQuery) ([]official.ListedStock, error) {
	if err := p.g.wait(ctx); err != nil {
		return nil, err
	}
	return p.officialReader.ListedStocks(ctx, q)
}

func (p fetchPaced) StockDetails(ctx context.Context, symbols []string) ([]official.StockDetail, error) {
	if err := p.g.wait(ctx); err != nil {
		return nil, err
	}
	return p.officialReader.StockDetails(ctx, symbols)
}

func (p fetchPaced) Prices(ctx context.Context, symbols []string) ([]domain.Quote, error) {
	if err := p.g.wait(ctx); err != nil {
		return nil, err
	}
	return p.officialReader.Prices(ctx, symbols)
}
