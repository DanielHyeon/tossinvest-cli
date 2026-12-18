package console

// a241_pretrade_http.go — 「사기 전 확인」 화면의 route · 캐시 · 처리기(change a241 L1).
//
// GET 하나뿐임: 폼은 method="get" 이고 상태를 바꾸는 route · 버튼은 없음. 「매수」 처럼 보이는 버튼도 두지 않음
// (주문 버튼은 다음 로트 L3 — 사람이 L1 결과를 본 뒤 결정). 경로 이름의 「buy」 는 route 정적 검사의 계좌 동사 예외로
// byte 단위 등록(static_test.go consoleAccountReads) — readOnly 감싸개가 붙어 있을 때만 예외가 섬.

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"time"
)

// preTradeTTL 은 종목 하나의 읽기를 메모리에서 다시 쓰는 시간임 — 콘솔 브로커 캐시 하한 15초(operator-console spec)와 같음.
// 새로고침을 연타해도 종목당 TTL 마다 읽기 한 벌(시세 1 · 일봉 1 · 달력 1 · US 환율 1)만 씀. 서버 폴러 없음.
const preTradeTTL = 15 * time.Second

// preTradeStaleAfter 는 새 읽기를 못 했을 때 앞 읽기를 판정에 쓰는 한도임 — 넘으면 시세 칸은 계산 불가.
const preTradeStaleAfter = 2 * preTradeTTL

// preTradeTimeout 은 읽기 한 벌의 상한임(holdingsTimeout 과 같은 값) — 멈춘 브로커가 처리기를 붙잡지 않게 함.
const preTradeTimeout = 10 * time.Second

// preTradeCacheCap 은 기억하는 종목 수 상한임. 넘으면 통째로 비움 — 호출 수를 묶는 것은 TTL 이고 이 상한은 메모리만 묶음.
const preTradeCacheCap = 32

// preTradeCache 는 종목별 마지막 읽기임. 뮤텍스를 읽기 동안 잡음(holdingsCache 관례): 같은 순간의 두 요청이 한 번만 읽음.
type preTradeCache struct {
	mu      sync.Mutex
	entries map[string]*preTradeEntry
}

type preTradeEntry struct {
	reading PreTradeReading
	present bool
	at      time.Time
	// tried 는 마지막 읽기 시도 시각임 — TTL 은 성공이 아니라 시도를 묶음(실패를 연타로 다시 부르지 않음).
	tried   time.Time
	lastErr string
}

// preTradeFetch 는 처리기에 넘기는 읽기 결과임. Err 가 있고 Present 면 앞 읽기를 보이며 실패를 같이 적음.
type preTradeFetch struct {
	Reading PreTradeReading
	Present bool
	At      time.Time
	Err     string
}

// registerPreTrade 는 화면을 mux 에 올림 — session0 다음 readOnly(GET · HEAD 만, 그 밖은 405).
func (c *Console) registerPreTrade(mux *http.ServeMux) {
	mux.HandleFunc("/buy-check", c.session0(c.readOnly(c.handlePreTrade)))
}

type preTradePage struct {
	chrome
	Symbol, Price, Amount, Shares string
	SymbolErr                     string
	Result                        *preTradeResult
	// ReadAt 은 시세 읽기 시각(UTC), ReadNote 는 앞 읽기를 보이는 사유(새 읽기 실패 · 검증 중 보류)임.
	ReadAt, ReadNote string
	// Unwired 는 시세 seam 이 배선되지 않음.
	Unwired bool
}

func (c *Console) handlePreTrade(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page := preTradePage{
		chrome:  c.chromeOnRequest("pretrade"),
		Symbol:  ptClip(q.Get("symbol")),
		Price:   ptClip(q.Get("price")),
		Amount:  ptClip(q.Get("amount")),
		Shares:  ptClip(q.Get("shares")),
		Unwired: c.opts.PreTrade == nil,
	}
	if strings.TrimSpace(page.Symbol) == "" {
		c.render(w, "pretrade", page)
		return
	}
	symbol, market, ok := preTradeSymbol(page.Symbol)
	page.Symbol = symbol
	// 상태 줄의 시장 세션 안내도 조회한 종목의 시장으로(기본은 KR).
	page.chrome = c.chromeFor("pretrade", market, onRequest())
	if !ok {
		page.SymbolErr = "종목 코드 형식이 아님 — KR 은 6자리 숫자, US 는 영문 티커(최대 10자)."
		c.render(w, "pretrade", page)
		return
	}

	now := c.now()
	fetch := c.preTradeRead(r.Context(), now, market, symbol)
	in := preTradeInput{
		Market: market, Symbol: symbol, Now: now,
		Reading: fetch.Reading,
		// 계산에는 자르지 않은 원문을 넘김 — 길이 검사(hypotheticalNumber 32자)가 긴 값을 거부하게 함. 자른 값은 화면에 되돌려 보일 때만 씀.
		Price: q.Get("price"), Amount: q.Get("amount"), Shares: q.Get("shares"),
	}
	switch {
	case !fetch.Present:
		in.ReadErr = fetch.Err
	case fetch.Err != "" && now.Sub(fetch.At) >= preTradeStaleAfter:
		// 오래된 시세로 「보통」 을 내지 않음 — 판정 칸은 계산 불가로 돌림.
		in.ReadErr = "마지막 시세가 " + now.Sub(fetch.At).Round(time.Second).String() + " 전 값이라 판정에 쓰지 않음 — " + fetch.Err
	case fetch.Err != "":
		page.ReadNote = "새 읽기를 못 해 " + preTradeStaleAfter.String() + " 안의 앞 읽기를 보임 — " + fetch.Err
	}
	if fetch.Present {
		page.ReadAt = fetch.At.UTC().Format("2006-01-02 15:04:05Z")
	}
	if c.opts.Settings != nil {
		in.AdoptionWired = true
		block, verdict, err := c.opts.Settings.Load()
		in.Adoption, in.AdoptionVerdict = block, verdict
		if err != nil {
			in.AdoptionErr = err.Error()
		}
	}
	result := computePreTrade(in)
	page.Result = &result
	c.render(w, "pretrade", page)
}

// preTradeRead 는 캐시를 거친 읽기임. 실계좌 검증이 도는 동안은 읽지 않고(verifyHold — 검증이 rate budget 의 우선),
// 앞 읽기가 있으면 그것을 보임.
func (c *Console) preTradeRead(ctx context.Context, now time.Time, market, symbol string) preTradeFetch {
	if c.opts.PreTrade == nil {
		return preTradeFetch{Err: "시세 읽기 seam 미배선"}
	}
	hold, holdReason := c.verifyHold(now)
	key := market + "|" + symbol

	cache := &c.preTrade
	cache.mu.Lock()
	defer cache.mu.Unlock()
	if cache.entries == nil {
		cache.entries = map[string]*preTradeEntry{}
	}
	entry := cache.entries[key]
	if !hold && (entry == nil || now.Sub(entry.tried) >= preTradeTTL) {
		if entry == nil {
			if len(cache.entries) >= preTradeCacheCap {
				cache.entries = map[string]*preTradeEntry{}
			}
			entry = &preTradeEntry{}
			cache.entries[key] = entry
		}
		entry.tried = now
		fetchCtx, cancel := context.WithTimeout(ctx, preTradeTimeout)
		reading, err := c.opts.PreTrade.Read(fetchCtx, market, symbol)
		cancel()
		if err != nil {
			entry.lastErr = err.Error()
		} else {
			entry.reading, entry.present, entry.at, entry.lastErr = reading, true, now, ""
		}
	}
	switch {
	case entry == nil:
		return preTradeFetch{Err: "검증 중 — 읽기 보류(" + holdReason + ")"}
	case hold && entry.present:
		return preTradeFetch{Reading: entry.reading, Present: true, At: entry.at, Err: "검증 중 — 읽기 보류(" + holdReason + ")"}
	case entry.present:
		return preTradeFetch{Reading: entry.reading, Present: true, At: entry.at, Err: entry.lastErr}
	case hold:
		return preTradeFetch{Err: "검증 중 — 읽기 보류(" + holdReason + ")"}
	default:
		return preTradeFetch{Err: "시세를 읽지 못함 — " + entry.lastErr}
	}
}

// ptClip 은 화면에 되돌려 보일 입력을 32자로 자름 — 계산에는 원문이 가므로 긴 값은 거기서 입력 오류가 됨.
func ptClip(s string) string {
	if r := []rune(s); len(r) > 32 {
		return string(r[:32])
	}
	return s
}
