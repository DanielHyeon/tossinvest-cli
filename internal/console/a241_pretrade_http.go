package console

// a241_pretrade_http.go — 「사기 전 확인」 화면의 route · 캐시 · 처리기(change a241 L1).
//
// GET 하나뿐임: 폼은 모두 method="get" 이고 상태를 바꾸는 route · 버튼은 없음. 「매수」 처럼 보이는 버튼도 두지 않음
// (주문 버튼은 다음 로트 L3 — 사람이 L1b 결과를 본 뒤 결정). 장부는 읽기 전용 열기(openJournal)로만 읽음. 경로 이름의 「buy」 는 route 정적 검사의 계좌 동사 예외로
// byte 단위 등록(static_test.go consoleAccountReads) — readOnly 감싸개가 붙어 있을 때만 예외가 섬.

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/domain"
	"github.com/JungHoonGhae/tossinvest-cli/internal/journal"
	"github.com/JungHoonGhae/tossinvest-cli/internal/verifylive"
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

// preTradeRecentCap 은 「최근」 칩으로 기억하는 종목 수임 — 콘솔 프로세스 메모리에만 있고 재시작하면 비워짐(D1-7 Manager 결정).
const preTradeRecentCap = 5

// preTradeHeldCap 은 「보유」 칩 상한임 — 좁은 화면에서 칩 줄이 본문을 밀어내지 않게 함.
const preTradeHeldCap = 8

// preTradeCache 는 종목별 마지막 읽기와 최근 조회 종목임. 뮤텍스를 읽기 동안 잡음(holdingsCache 관례): 같은 순간의 두 요청이 한 번만 읽음.
type preTradeCache struct {
	mu      sync.Mutex
	entries map[string]*preTradeEntry
	// recent 는 최근 조회한 종목(최신이 앞)임 — 디스크에 쓰지 않음. 시세 읽기 동안 잡히는 mu 와 따로 둬서
	// 느린 브로커가 종목 없는 첫 화면 · 칩 줄까지 붙잡지 않게 함.
	recentMu sync.Mutex
	recent   []ptChip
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
// Say 는 읽기가 없을 때 사람에게 보일 문장(비면 기본 문장), Err 는 기술 정보임.
type preTradeFetch struct {
	Reading PreTradeReading
	Present bool
	At      time.Time
	Err     string
	Say     string
}

// ptChip 은 빠른 조회 칩 하나임 — 링크는 종목 코드만 실음(가격 · 수량을 싣지 않아 종목을 바꾸면 가격이 비워짐).
type ptChip struct {
	Symbol, Name string
}

// ptFieldError 는 맨 위 오류 요약의 한 줄임 — ID 는 그 칸의 id(링크 · autofocus 대상).
type ptFieldError struct {
	ID, Label, Text string
}

// registerPreTrade 는 화면을 mux 에 올림 — session0 다음 readOnly(GET · HEAD 만, 그 밖은 405).
func (c *Console) registerPreTrade(mux *http.ServeMux) {
	mux.HandleFunc("/buy-check", c.session0(c.readOnly(c.handlePreTrade)))
	// 콘솔 지정가 매수(a241 L3)의 확인 · 확정 POST 둘 — 상태 변경 route 와 같은 게이트(a241_buy_order.go).
	c.registerBuyLimit(mux)
}

// preTradePage 는 화면 전체임. 이 화면은 공통 머리(nav · 상태 줄 · 공통 스타일)를 싣지 않음 — 사람 결정 ①(D1-7):
// 이 화면만 토스 참고 모양. 보안 머리(CSP · referrer · no-store)와 세션 게이트는 공통 경로(c.render · session0) 그대로임.
type preTradePage struct {
	Symbol, Price, By, Qty string
	SymbolErr              string
	// Name 은 종목명(못 읽으면 빈 값), MarketLabel 은 「한국」 · 「미국」.
	Name, MarketLabel string
	Result            *preTradeResult
	// QuoteAt · Tried 는 시세 읽은 시각 · 시도한 시각(한국 시간 HH:MM:SS), ReadNote 는 앞 읽기를 보이는 사유임.
	QuoteAt, Tried, ReadNote string
	// Unwired 는 시세 읽기가 이 콘솔에 연결되지 않음.
	Unwired      bool
	Held, Recent []ptChip
	// Errors 는 맨 위 오류 요약, Focus 는 autofocus 를 줄 첫 오류 칸 id 임.
	Errors           []ptFieldError
	Focus            string
	PriceErr, QtyErr string
	// BuyOn 은 운영 설정에서 콘솔 매수가 켜짐(a241 L3) — 거짓이면 화면은 L1b 와 바이트 단위로 같음.
	// BuyPeerOK 는 이 접속이 주문 peer 허용 목록 안, BuyNote 는 아닐 때의 문장, CSRF 는 「매수」 폼의 토큰,
	// MaxShares 는 1회 상한 초과 때의 「300만 원 안에서는 최대 N주」 임.
	BuyOn, BuyPeerOK         bool
	BuyNote, CSRF, MaxShares string
}

func (c *Console) handlePreTrade(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	now := c.now()
	page := preTradePage{
		Symbol:  ptClip(q.Get("symbol")),
		Price:   ptClip(q.Get("price")),
		Qty:     ptClip(q.Get("qty")),
		By:      "shares",
		Unwired: c.opts.PreTrade == nil,
	}
	if q.Get("by") == "amount" {
		page.By = "amount"
	}
	// 보유 칩은 콘솔이 이미 가진 보유 스냅숏만 씀(peek — 브로커 호출 0).
	page.Held = ptHeldChips(c.holdings.peek(now).Rows)
	if strings.TrimSpace(page.Symbol) == "" {
		page.Recent = c.preTrade.recentChips(page.Held, "")
		c.render(w, "pretrade", page)
		return
	}
	symbol, market, ok := preTradeSymbol(page.Symbol)
	page.Symbol = symbol
	page.Recent = c.preTrade.recentChips(page.Held, symbol)
	if !ok {
		page.SymbolErr = "종목 코드를 확인해 주세요 — 한국은 숫자 6자리, 미국은 영문 티커예요."
		page.Errors = []ptFieldError{{ID: "symbol", Label: "종목 코드", Text: page.SymbolErr}}
		page.Focus = "symbol"
		c.render(w, "pretrade", page)
		return
	}
	page.MarketLabel = "미국"
	if market == verifylive.MarketKR {
		page.MarketLabel = "한국"
	}

	amount, shares := "", q.Get("qty")
	// 「주 수 / 금액」 라디오 하나가 수량 칸 하나의 뜻을 정함(자바스크립트 없음).
	if page.By == "amount" {
		amount, shares = shares, ""
	}
	// 계산에는 자르지 않은 원문을 넘김 — 길이 검사(hypotheticalNumber 32자)가 긴 값을 거부하게 함. 자른 값은 화면에 되돌려 보일 때만 씀.
	run := c.preTradeCompute(r.Context(), now, market, symbol, q.Get("price"), amount, shares)
	page.Tried, page.QuoteAt, page.ReadNote, page.Name = run.tried, run.quoteAt, run.readNote, run.name
	result := run.result
	page.Result = &result
	c.preTradeBuyLine(r, now, &page)
	// 오류 요약은 화면에 있는 칸만 — 판정 못 함이면 가격 · 수량 폼이 없으므로 그 칸 오류는 싣지 않음.
	if result.State != ptStateUnknown {
		if msg := result.Errors["price"]; msg != "" {
			page.PriceErr = msg
			page.Errors = append(page.Errors, ptFieldError{ID: "p", Label: "가격", Text: msg})
		}
		for _, key := range []string{"shares", "amount"} {
			if msg := result.Errors[key]; msg != "" {
				page.QtyErr = msg
				page.Errors = append(page.Errors, ptFieldError{ID: "q", Label: "주 수 또는 금액", Text: msg})
				break
			}
		}
	}
	if len(page.Errors) > 0 {
		page.Focus = page.Errors[0].ID
	}
	c.preTrade.remember(ptChip{Symbol: symbol, Name: page.Name})
	c.render(w, "pretrade", page)
}

// preTradeBuyLine 은 콘솔 매수가 켜졌을 때만 「매수」 단추 · 오늘 누적 줄을 채움(꺼짐이면 아무것도 바꾸지 않음 — 바이트 동일).
func (c *Console) preTradeBuyLine(r *http.Request, now time.Time, page *preTradePage) {
	_, on, peerOK, _, why := c.buySettings(r)
	if !on {
		return
	}
	page.BuyOn, page.BuyPeerOK, page.CSRF = true, peerOK, c.csrf
	if !peerOK {
		page.BuyNote = why
	}
	res := page.Result
	day, _ := buyDay(now)
	spentLine := "오늘 콘솔 주문 금액을 읽지 못했어요(확정하지 않아요) / " + ptManWon(preTradeDailyCapKRW)
	if lines, err := c.opts.BuyLimit.Ledger(); err == nil {
		if spent, err := buySpentOn(lines, day); err == nil {
			spentLine = "오늘 콘솔 주문 " + ptGroup(strconv.FormatInt(spent, 10)) + "원 / " + ptManWon(preTradeDailyCapKRW)
		}
	}
	res.CapNote = strings.Replace(res.CapNote, preTradeDailyLine, spentLine, 1)
	if res.Ticket.CapOver {
		page.MaxShares = buyMaxShares(res.Ticket.TotalKRW, res.Ticket.Shares)
	}
}

// preTradeRun 은 조회 한 번의 결과임 — GET 화면 · 확인(preview) · 확정(confirm)이 같은 읽기 · 계산을 씀(a241 L3).
type preTradeRun struct {
	in     preTradeInput
	result preTradeResult
	// name 은 종목명(못 읽으면 빈 값), tried · quoteAt 은 시도 · 시세 시각(한국 시간 HH:MM:SS), readNote 는 앞 읽기를 보이는 사유임.
	name, tried, quoteAt, readNote string
}

// preTradeCompute 는 캐시를 거친 읽기 · 편입 설정 · 최근 매도 · 종목명을 모아 계산 한 번을 함.
func (c *Console) preTradeCompute(ctx context.Context, now time.Time, market, symbol, price, amount, shares string) preTradeRun {
	fetch := c.preTradeRead(ctx, now, market, symbol)
	in := preTradeInput{
		Market: market, Symbol: symbol, Now: now, QuoteAt: fetch.At,
		Reading: fetch.Reading,
		Price:   price, Amount: amount, Shares: shares,
	}
	run := preTradeRun{tried: now.In(ptKST).Format("15:04:05")}
	switch {
	case !fetch.Present:
		in.ReadErr, in.ReadSay, in.ReadPermanent = fetch.Err, fetch.Say, c.opts.PreTrade == nil
	case fetch.Err != "" && now.Sub(fetch.At) >= preTradeStaleAfter:
		// 오래된 시세로 판정하지 않음 — 판정 칸은 판정 못 함으로 돌림.
		in.ReadErr = fmt.Sprintf("마지막 시세가 %d초 전 값이라 판정에 쓰지 않음 — %s", int(now.Sub(fetch.At)/time.Second), fetch.Err)
		in.ReadSay = "마지막으로 읽은 시세가 오래돼 판정에 쓰지 않았어요."
	case fetch.Err != "":
		run.readNote = "새로 읽지 못해 " + fetch.At.In(ptKST).Format("15:04:05") + "(한국 시간)에 읽은 값을 보여 줘요."
	}
	if fetch.Present {
		run.quoteAt = fetch.At.In(ptKST).Format("15:04:05")
	}
	if c.opts.Settings != nil {
		in.AdoptionWired = true
		block, verdict, err := c.opts.Settings.Load()
		in.Adoption, in.AdoptionVerdict = block, verdict
		if err != nil {
			in.AdoptionErr = err.Error()
		}
	}
	in.LastSell, in.LastSellErr = c.preTradeLastSell(ctx, now, market, symbol)

	// 종목명은 이력 화면과 같은 공유 캐시 · 같은 읽기 seam(InstrumentNames)으로 — 새 API 경로 없음.
	hold, holdReason := c.verifyHold(now)
	names, nameNotice := c.instrumentNames.get(ctx, c.opts.InstrumentNames,
		[]InstrumentRef{{Market: market, Symbol: symbol}}, now, hold, holdReason)
	run.name = names[symbolKey(market, symbol)]

	result := computePreTrade(in)
	if run.name == "" && nameNotice != "" {
		result.Tech = append(result.Tech, "종목명 — "+nameNotice)
	}
	if fetch.Err != "" && in.ReadErr == "" {
		result.Tech = append(result.Tech, "새 읽기 실패 — "+fetch.Err)
	}
	run.in, run.result = in, result
	return run
}

// preTradeLastSell 은 운영 장부를 읽기 전용으로 열어(openJournal — 요청마다 mode=ro) 30일 안 마지막 매도를 읽음.
// 장부를 못 열거나 못 읽으면 사유(기술 정보)만 돌려줌 — 화면은 줄을 생략하고 근거 접기에 한 줄을 둠.
func (c *Console) preTradeLastSell(ctx context.Context, now time.Time, market, symbol string) (*PreTradeSell, string) {
	ro, view := c.openJournal(ctx)
	if ro == nil {
		return nil, "장부를 열지 못함(" + string(view.State) + ") " + view.Detail
	}
	defer ro.Close()
	sell, found, err := journal.LastSellSince(ctx, ro, market, symbol, now.Add(-preTradeResoldWindow))
	switch {
	case err != nil:
		return nil, err.Error()
	case !found:
		return nil, ""
	}
	return &PreTradeSell{At: sell.CommittedAt, Price: sell.AveragePrice}, ""
}

// preTradeRead 는 캐시를 거친 읽기임. 실계좌 검증이 도는 동안은 읽지 않고(verifyHold — 검증이 rate budget 의 우선),
// 앞 읽기가 있으면 그것을 보임.
func (c *Console) preTradeRead(ctx context.Context, now time.Time, market, symbol string) preTradeFetch {
	if c.opts.PreTrade == nil {
		return preTradeFetch{Err: "시세 읽기가 이 콘솔에 연결되어 있지 않음", Say: "이 콘솔은 시세를 읽도록 연결되어 있지 않아요."}
	}
	hold, holdReason := c.verifyHold(now)
	key := market + "|" + symbol
	holdErr := "검증 중 — 읽기 보류(" + holdReason + ")"
	const holdSay = "실계좌 검증이 도는 중이라 시세를 읽지 않았어요."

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
		return preTradeFetch{Err: holdErr, Say: holdSay}
	case hold && entry.present:
		return preTradeFetch{Reading: entry.reading, Present: true, At: entry.at, Err: holdErr}
	case entry.present:
		return preTradeFetch{Reading: entry.reading, Present: true, At: entry.at, Err: entry.lastErr}
	case hold:
		return preTradeFetch{Err: holdErr, Say: holdSay}
	default:
		return preTradeFetch{Err: "시세를 읽지 못함 — " + entry.lastErr}
	}
}

// remember 는 조회한 종목을 최근 목록 맨 앞에 둠(같은 종목은 한 번, 최대 preTradeRecentCap 개).
func (p *preTradeCache) remember(chip ptChip) {
	p.recentMu.Lock()
	defer p.recentMu.Unlock()
	next := []ptChip{chip}
	for _, old := range p.recent {
		if old.Symbol != chip.Symbol && len(next) < preTradeRecentCap {
			next = append(next, old)
		}
	}
	p.recent = next
}

// recentChips 는 최근 칩 — 보유 칩에 이미 있는 종목과 지금 보는 종목은 뺌.
func (p *preTradeCache) recentChips(held []ptChip, current string) []ptChip {
	p.recentMu.Lock()
	defer p.recentMu.Unlock()
	skip := map[string]bool{current: true}
	for _, h := range held {
		skip[h.Symbol] = true
	}
	var out []ptChip
	for _, chip := range p.recent {
		if !skip[chip.Symbol] {
			out = append(out, chip)
		}
	}
	return out
}

// ptHeldChips 는 보유 스냅숏의 행을 칩으로 바꿈 — 종목 코드 형식이 맞는 것만, 이름은 이력 화면과 같은 검사(safeInstrumentName).
func ptHeldChips(rows []domain.Position) []ptChip {
	var out []ptChip
	for _, row := range rows {
		symbol, _, ok := preTradeSymbol(row.Symbol)
		if !ok {
			continue
		}
		name, _ := safeInstrumentName(row.Name)
		out = append(out, ptChip{Symbol: symbol, Name: name})
		if len(out) == preTradeHeldCap {
			break
		}
	}
	return out
}

// ptClip 은 화면에 되돌려 보일 입력을 32자로 자름 — 계산에는 원문이 가므로 긴 값은 거기서 입력 오류가 됨.
func ptClip(s string) string {
	if r := []rune(s); len(r) > 32 {
		return string(r[:32])
	}
	return s
}
