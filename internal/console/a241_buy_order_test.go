package console

// a241 L3 — 콘솔 지정가 매수의 거부 갈래 · 경계 시험. 주문 창구는 지어낸 fakeBuyDesk 뿐이고(실주문 · 실 API 0),
// 거부 갈래마다 「브로커 호출 0」 을 잼. 값은 전부 지어낸 것.

import (
	"context"
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"net/netip"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/journal"
	"github.com/JungHoonGhae/tossinvest-cli/internal/runlock"
)

// buyOn 은 켜진 · 루프백 허용 · trading 게이트 열린 지어낸 창구임.
func buyOn() *fakeBuyDesk {
	return &fakeBuyDesk{settings: DeskSettings{Enabled: true, TradingOpen: true}, number: "ORD-FAKE-1"}
}

type buyRig struct {
	h    *harness
	desk *fakeBuyDesk
	stub *stubPreTrade
	now  *time.Time
}

func newBuyRig(t *testing.T, in preTradeInput, desk *fakeBuyDesk) *buyRig {
	t.Helper()
	stub := &stubPreTrade{reading: in.Reading}
	now := in.Now
	h := ptHarness(t, stub, &now, func(o *Options) {
		o.BuyLimit = desk
		// US 종목명도 지어냄 — 종목명 없음 갈래는 따로 잼.
		o.InstrumentNames = &a061InstrumentNames{rows: append(append([]InstrumentName(nil), ptNames...),
			InstrumentName{Market: "us", Symbol: ptUSSymbol, Name: "예시테크"})}
	})
	return &buyRig{h: h, desk: desk, stub: stub, now: &now}
}

var (
	buyTicketField = regexp.MustCompile(`name="ticket" value="([^"]+)"`)
	buyPriceField  = regexp.MustCompile(`name="price" value="([^"]+)"><input type="hidden" name="qty" value="([^"]+)"><input type="hidden" name="side"`)
)

// preview 는 확인 화면을 받아 확정 폼 값을 돌려줌(표지가 없으면 nil).
func (g *buyRig) preview(t *testing.T, symbol, price, qty string) (string, url.Values) {
	t.Helper()
	resp := g.h.post(t, "/buy-check/preview", url.Values{"csrf": {g.h.csrf}, "symbol": {symbol}, "price": {price}, "by": {"shares"}, "qty": {qty}})
	page := body(t, resp)
	if resp.StatusCode != http.StatusOK {
		return page, nil
	}
	m := buyTicketField.FindStringSubmatch(page)
	p := buyPriceField.FindStringSubmatch(page)
	if m == nil || p == nil {
		return page, nil
	}
	return page, url.Values{"csrf": {g.h.csrf}, "ticket": {m[1]}, "symbol": {symbol}, "price": {p[1]}, "qty": {p[2]},
		"side": {"buy"}, "type": {"limit"}}
}

func (g *buyRig) confirm(t *testing.T, form url.Values) (int, string) {
	t.Helper()
	resp := g.h.post(t, "/buy-check/confirm", form)
	return resp.StatusCode, body(t, resp)
}

func (g *buyRig) mustTicket(t *testing.T, symbol, price, qty string) url.Values {
	t.Helper()
	page, form := g.preview(t, symbol, price, qty)
	if form == nil {
		t.Fatalf("확인 표지가 발급되지 않음: %s", page)
	}
	return form
}

func (g *buyRig) ledger(t *testing.T) []buyLedgerLine {
	t.Helper()
	lines, _ := g.desk.Ledger()
	out := make([]buyLedgerLine, 0, len(lines))
	for _, raw := range lines {
		var l buyLedgerLine
		if err := json.Unmarshal([]byte(raw), &l); err != nil {
			t.Fatal(err)
		}
		out = append(out, l)
	}
	return out
}

func acceptedLine(day string, krw int64, key string) string {
	raw, _ := json.Marshal(buyLedgerLine{At: day + "T09:00:00+09:00", Day: day, Market: "KR", Symbol: "777777", Shares: 1,
		Price: "1", TotalKRW: krw, Key: key, Result: buyResultAccepted})
	return string(raw)
}

func TestA241BuyHappyPathKR(t *testing.T) {
	g := newBuyRig(t, ptKRInput(10040), buyOn())
	page, form := g.preview(t, ptKRSymbol, "", "10")
	if form == nil {
		t.Fatalf("표지 없음: %s", page)
	}
	for _, want := range []string{"<h1>주문 확인</h1>", "<b>예시전자</b>", "10,040원 지정가로 10주 매수(100,400원)",
		`<span class="state none">추격 신호 없음</span>`, `<dt>손절선</dt><dd class="num">9,7`, "오늘 콘솔 주문 0원 / 5,000만 원", `name="side" value="buy"`, `name="type" value="limit"`,
		"같은 종목 · 가격 · 수량으로 10분 안에 다시 주문하면 중복으로 보고 한 번만 나가요."} {
		if !strings.Contains(page, want) {
			t.Errorf("확인 화면에 %q 없음", want)
		}
	}
	if g.desk.calls() != 0 {
		t.Fatal("확인 화면이 발주함")
	}
	status, res := g.confirm(t, form)
	if status != http.StatusOK || !strings.Contains(res, "주문을 접수했어요") || !strings.Contains(res, "ORD-FAKE-1") || !strings.Contains(res, "토스 앱에서 확인하세요.") {
		t.Fatalf("확정 = %d %s", status, res)
	}
	if len(g.desk.submitted) != 1 {
		t.Fatalf("브로커 호출 %d, want 1", len(g.desk.submitted))
	}
	got := g.desk.submitted[0]
	if got.Market != "KR" || got.Symbol != ptKRSymbol || got.Shares != 10 || got.Price != "10040" ||
		!strings.HasPrefix(got.Key, buyKeyPrefix) || !journal.ValidClientOrderID(got.Key) {
		t.Fatalf("발주 = %+v", got)
	}
	lines := g.ledger(t)
	if len(lines) != 2 || lines[0].Result != buyResultSubmitting || lines[1].Result != buyResultAccepted ||
		lines[1].Number != "ORD-FAKE-1" || lines[0].Key != got.Key || lines[1].TotalKRW != 100400 || lines[0].Peer != "127.0.0.1" ||
		lines[0].Name != "예시전자" || lines[0].Day != "2026-03-18" || lines[0].At != "2026-03-18T10:00:00+09:00" ||
		lines[0].State != ptStateNone || len(lines[0].Reasons) != 0 || lines[0].Market != "KR" || lines[0].Shares != 10 || lines[0].Price != "10040" {
		t.Fatalf("기록 = %+v", lines)
	}
	// 리다이렉트가 아니라 바로 그림 — 주문 내용이 URL 에 실리지 않음.
	if strings.Contains(res, "?price=") || strings.Contains(res, "qty=") {
		t.Fatalf("결과 화면 링크에 주문 내용: %s", res)
	}
}

// refuseCase 는 표지를 받은 뒤 확정 전에 무언가를 바꿔 거부를 만드는 갈래임.
type refuseCase struct {
	name   string
	in     func() preTradeInput
	price  string
	qty    string
	before func(t *testing.T, g *buyRig, form url.Values)
	status int
	want   string
	record bool // 거부 줄이 남아야 함
}

func TestA241BuyRefusalsCallTheBrokerZeroTimes(t *testing.T) {
	kr := func() preTradeInput { return ptKRInput(10040) }
	us := func() preTradeInput { return ptUSInput(100.5, "1500") }
	cases := []refuseCase{
		{name: "토글 꺼짐", in: kr, qty: "10", status: http.StatusForbidden, want: "콘솔 매수 꺼짐",
			before: func(_ *testing.T, g *buyRig, _ url.Values) { g.desk.settings.Enabled = false }},
		{name: "설정 읽기 실패", in: kr, qty: "10", status: http.StatusForbidden, want: "콘솔 매수 꺼짐",
			before: func(_ *testing.T, g *buyRig, _ url.Values) { g.desk.settingsErr = errors.New("fabricated") }},
		{name: "peer 밖", in: kr, qty: "10", status: http.StatusForbidden, want: "이 기기에서는 주문할 수 없어요", record: true,
			before: func(_ *testing.T, g *buyRig, _ url.Values) { g.desk.settings.AllowedPeers = []string{"100.64.0.9"} }},
		{name: "peer 목록에 CIDR", in: kr, qty: "10", status: http.StatusForbidden, want: "이 기기에서는 주문할 수 없어요", record: true,
			before: func(_ *testing.T, g *buyRig, _ url.Values) { g.desk.settings.AllowedPeers = []string{"127.0.0.0/8"} }},
		{name: "CSRF 틀림", in: kr, qty: "10", status: http.StatusForbidden, want: "CSRF",
			before: func(_ *testing.T, _ *buyRig, f url.Values) { f.Set("csrf", "WRONG") }},
		{name: "표지 없음", in: kr, qty: "10", status: http.StatusConflict, want: "확인 표지가 없어요", record: true,
			before: func(_ *testing.T, _ *buyRig, f url.Values) { f.Set("ticket", "NOPE") }},
		{name: "표지 만료", in: kr, qty: "10", status: http.StatusConflict, want: "확인 표지가 만료됐어요(5분)", record: true,
			before: func(_ *testing.T, g *buyRig, _ url.Values) { *g.now = g.now.Add(buyTicketTTL) }},
		{name: "매도", in: kr, qty: "10", status: http.StatusUnprocessableEntity, want: "지정가 매수만 할 수 있어요", record: true,
			before: func(_ *testing.T, _ *buyRig, f url.Values) { f.Set("side", "sell") }},
		{name: "시장가", in: kr, qty: "10", status: http.StatusUnprocessableEntity, want: "지정가 매수만 할 수 있어요", record: true,
			before: func(_ *testing.T, _ *buyRig, f url.Values) { f.Set("type", "market") }},
		{name: "수량 바꿈", in: kr, qty: "10", status: http.StatusConflict, want: "확인 화면과 다른 값", record: true,
			before: func(_ *testing.T, _ *buyRig, f url.Values) { f.Set("qty", "11") }},
		{name: "가격 바꿈", in: kr, qty: "10", status: http.StatusConflict, want: "확인 화면과 다른 값", record: true,
			before: func(_ *testing.T, _ *buyRig, f url.Values) { f.Set("price", "10030") }},
		{name: "종목 바꿈", in: kr, qty: "10", status: http.StatusConflict, want: "확인 화면과 다른 값", record: true,
			before: func(_ *testing.T, _ *buyRig, f url.Values) { f.Set("symbol", "777777") }},
		{name: "소수 주", in: kr, qty: "10", status: http.StatusConflict, want: "확인 화면과 다른 값", record: true,
			before: func(_ *testing.T, _ *buyRig, f url.Values) { f.Set("qty", "10.5") }},
		{name: "앞 0 수량", in: kr, qty: "10", status: http.StatusUnprocessableEntity, want: "1 이상의 정수 주 수만", record: true,
			before: func(_ *testing.T, _ *buyRig, f url.Values) { f.Set("qty", "010") }},
		{name: "판정 못 함(지금)", in: kr, qty: "10", status: http.StatusUnprocessableEntity, want: "주문 안전 기준을 확인하지 못해", record: true,
			before: func(_ *testing.T, g *buyRig, _ url.Values) {
				g.stub.mu.Lock()
				g.stub.reading.CalendarErr = "fabricated calendar"
				g.stub.mu.Unlock()
				*g.now = g.now.Add(preTradeTTL)
			}},
		{name: "US 환율 없음(지금)", in: us, price: "100", qty: "20", status: http.StatusUnprocessableEntity, want: "주문 안전 기준을 확인하지 못해", record: true,
			before: func(_ *testing.T, g *buyRig, _ url.Values) {
				g.stub.mu.Lock()
				g.stub.reading.USDKRW, g.stub.reading.FXErr = "", "fabricated fx"
				g.stub.mu.Unlock()
				*g.now = g.now.Add(preTradeTTL)
			}},
		{name: "1회 3,000,001", in: us, price: "100", qty: "20", status: http.StatusUnprocessableEntity, want: buyOnceCapText, record: true,
			before: func(_ *testing.T, g *buyRig, _ url.Values) {
				g.stub.mu.Lock()
				g.stub.reading.USDKRW = "1500.0005" // 2,000 × 1500.0005 = 3,000,001
				g.stub.mu.Unlock()
				*g.now = g.now.Add(preTradeTTL)
			}},
		{name: "하루 50,000,001", in: kr, qty: "10", status: http.StatusUnprocessableEntity, want: buyDailyCapText, record: true,
			before: func(_ *testing.T, g *buyRig, _ url.Values) {
				g.desk.ledger = []string{acceptedLine("2026-03-18", 49_899_601, "a241c-OLD")} // + 100,400 = 50,000,001
			}},
		{name: "기록 읽기 실패", in: kr, qty: "10", status: http.StatusServiceUnavailable, want: "기록을 읽지 못해", record: false,
			before: func(_ *testing.T, g *buyRig, _ url.Values) { g.desk.ledgerErr = errors.New("fabricated read") }},
		{name: "기록 줄 깨짐", in: kr, qty: "10", status: http.StatusServiceUnavailable, want: "기록을 읽지 못해", record: true,
			before: func(_ *testing.T, g *buyRig, _ url.Values) {
				g.desk.ledger = []string{`{"day":"2026-03-18","result":"accepted"`}
			}},
		{name: "budget 없음", in: kr, qty: "10", status: http.StatusServiceUnavailable, want: "rate budget", record: true,
			before: func(_ *testing.T, g *buyRig, _ url.Values) { g.desk.readyErr = errors.New("fabricated: budget OFF") }},
		{name: "발주 전 기록 실패", in: kr, qty: "10", status: http.StatusServiceUnavailable, want: "기록을 남기지 못해 주문하지 않았어요",
			before: func(_ *testing.T, g *buyRig, _ url.Values) {
				g.desk.appendErr = func(string) error { return errors.New("fabricated disk full") }
			}},
		{name: "실계좌 검증 중", in: kr, qty: "10", status: http.StatusConflict, want: "실계좌 검증이 도는 중", record: true,
			before: func(t *testing.T, g *buyRig, _ url.Values) {
				marker := filepath.Join(t.TempDir(), "verify.lock")
				if _, err := runlock.Acquire(marker, time.Now()); err != nil {
					t.Fatal(err)
				}
				g.h.opts.RunLockPath = marker
			}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := newBuyRig(t, tc.in(), buyOn())
			form := g.mustTicket(t, map[bool]string{true: ptUSSymbol, false: ptKRSymbol}[tc.in().Market == "US"], tc.price, tc.qty)
			tc.before(t, g, form)
			g.desk.mu.Lock()
			before, readyBefore := len(g.desk.ledger), g.desk.readyCalls
			g.desk.mu.Unlock()
			status, res := g.confirm(t, form)
			if status != tc.status || !strings.Contains(res, tc.want) {
				t.Fatalf("확정 = %d, want %d · %q\n%s", status, tc.status, tc.want, res)
			}
			if n := g.desk.calls(); n != 0 {
				t.Fatalf("거부 갈래에서 브로커 호출 %d", n)
			}
			// 결속 확인(Ready) 앞의 거부는 Ready 를 부르지 않음 — 앞 검사가 뒤의 재확인에 기대지 않게(변이 X07 · X10 · X11).
			if tc.name != "budget 없음" && tc.name != "발주 전 기록 실패" {
				g.desk.mu.Lock()
				got := g.desk.readyCalls - readyBefore
				g.desk.mu.Unlock()
				if got != 0 {
					t.Fatalf("Ready 앞에서 거부해야 할 갈래가 Ready 를 %d 번 부름", got)
				}
			}
			g.desk.mu.Lock()
			after := g.desk.ledger[before:]
			g.desk.mu.Unlock()
			if tc.record {
				if len(after) != 1 || !strings.Contains(after[0], `"result":"rejected"`) {
					t.Fatalf("거부 줄 = %q", after)
				}
				var l buyLedgerLine
				if err := json.Unmarshal([]byte(after[0]), &l); err != nil || l.Peer != "127.0.0.1" || !strings.Contains(l.Why, strings.Split(tc.want, "(")[0]) {
					t.Fatalf("거부 줄 칸 = %+v %v", l, err)
				}
			} else if len(after) != 0 {
				t.Fatalf("기록하지 말아야 할 갈래에서 줄 %q", after)
			}
		})
	}
}

func TestA241BuyBoundariesPass(t *testing.T) {
	// 1회 3,000,000(US 2,000달러 × 1500) 은 나감.
	g := newBuyRig(t, ptUSInput(100.5, "1500"), buyOn())
	if status, res := g.confirm(t, g.mustTicket(t, ptUSSymbol, "100", "20")); status != http.StatusOK {
		t.Fatalf("3,000,000: %d %s", status, res)
	}
	if g.desk.submitted[0].Price != "100.00" || g.desk.submitted[0].Shares != 20 || g.desk.submitted[0].Market != "US" {
		t.Fatalf("US 발주 = %+v", g.desk.submitted[0])
	}
	// 하루 누적 + 이번 = 50,000,000 은 나감(거부 · 브로커 오류 · 다른 날 줄은 세지 않음).
	g = newBuyRig(t, ptKRInput(10040), buyOn())
	rejected, _ := json.Marshal(buyLedgerLine{Day: "2026-03-18", TotalKRW: 3_000_000, Key: "a241c-R", Result: buyResultRejected})
	brokerErr, _ := json.Marshal(buyLedgerLine{Day: "2026-03-18", TotalKRW: 3_000_000, Key: "a241c-B", Result: buyResultBrokerRefused})
	g.desk.ledger = []string{acceptedLine("2026-03-18", 49_899_600, "a241c-OLD"), string(rejected), string(brokerErr),
		acceptedLine("2026-03-17", 50_000_000, "a241c-YESTERDAY")}
	if status, res := g.confirm(t, g.mustTicket(t, ptKRSymbol, "", "10")); status != http.StatusOK {
		t.Fatalf("50,000,000: %d %s", status, res)
	}
	// 4분 59초 된 표지는 아직 씀.
	g = newBuyRig(t, ptKRInput(10040), buyOn())
	form := g.mustTicket(t, ptKRSymbol, "", "10")
	*g.now = g.now.Add(buyTicketTTL - time.Second)
	if status, res := g.confirm(t, form); status != http.StatusOK {
		t.Fatalf("4:59 표지: %d %s", status, res)
	}
}

func TestA241BuyTicketIsSingleUse(t *testing.T) {
	g := newBuyRig(t, ptKRInput(10040), buyOn())
	form := g.mustTicket(t, ptKRSymbol, "", "10")
	var wg sync.WaitGroup
	statuses := make([]int, 2)
	for i := range statuses {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			resp, err := g.h.client.PostForm(g.h.srv.URL+"/buy-check/confirm", form)
			if err != nil {
				t.Error(err)
				return
			}
			resp.Body.Close()
			statuses[i] = resp.StatusCode
		}(i)
	}
	wg.Wait()
	if g.desk.calls() != 1 {
		t.Fatalf("두 번 눌림에 브로커 호출 %d, want 1", g.desk.calls())
	}
	if !(statuses[0] == http.StatusOK && statuses[1] == http.StatusConflict) && !(statuses[1] == http.StatusOK && statuses[0] == http.StatusConflict) {
		t.Fatalf("두 응답 = %v, want 200 하나 · 409 하나", statuses)
	}
	status, res := g.confirm(t, form)
	if status != http.StatusConflict || !strings.Contains(res, "이미 사용한 표지") {
		t.Fatalf("세 번째 = %d %s", status, res)
	}
}

func TestA241BuyServerChecksTicketFieldsItself(t *testing.T) {
	// 확인 화면을 거치지 않은 표지(종목명 없음 · 호가 어긋남 · 0주 · 시장 밖)도 서버가 막음 — 확정 route 의 마지막 방어.
	cases := []struct {
		name   string
		ticket buyTicket
		qty    string
		want   string
	}{
		{"종목명 없음", buyTicket{market: "KR", symbol: ptKRSymbol, name: "", price: big.NewRat(10040, 1), priceText: "10040", shares: 10, totalKRW: 100400}, "10", buyNameMissing},
		{"호가 어긋남", buyTicket{market: "KR", symbol: ptKRSymbol, name: "예시전자", price: big.NewRat(10041, 1), priceText: "10041", shares: 10, totalKRW: 100410}, "10", "호가 단위에 맞지 않는"},
		{"0주", buyTicket{market: "KR", symbol: ptKRSymbol, name: "예시전자", price: big.NewRat(10040, 1), priceText: "10040", shares: 0, totalKRW: 0}, "0", "1 이상의 정수 주 수만"},
		{"시장 밖", buyTicket{market: "JP", symbol: ptKRSymbol, name: "예시전자", price: big.NewRat(10040, 1), priceText: "10040", shares: 10, totalKRW: 100400}, "10", "한국 · 미국 종목만"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := newBuyRig(t, ptKRInput(10040), buyOn())
			tk := tc.ticket
			tk.id, tk.key, tk.issued = "FORGED"+tc.name, "a241c-FORGED", *g.now
			// 해시는 게시하는 값과 맞게 — 해시 검사를 지나 뒤의 검사에 닿게 함. 시장 밖은 게시 종목의 시장(KR)으로 해시를 만듦.
			market := tk.market
			if market == "JP" {
				market = "KR"
			}
			tk.hash = buyTicketHash(market, tk.symbol, tk.name, tk.priceText, tk.shares, tk.totalKRW, tk.key)
			if err := g.h.buyTickets.issue(&tk, *g.now); err != nil {
				t.Fatal(err)
			}
			status, res := g.confirm(t, url.Values{"csrf": {g.h.csrf}, "ticket": {tk.id}, "symbol": {tk.symbol}, "price": {tk.priceText},
				"qty": {tc.qty}, "side": {"buy"}, "type": {"limit"}})
			if status < 400 || !strings.Contains(res, tc.want) {
				t.Fatalf("확정 = %d, want %q\n%s", status, tc.want, res)
			}
			if g.desk.calls() != 0 {
				t.Fatal("브로커 호출")
			}
		})
	}
}

func TestA241BuyPreviewBlocksWithoutATicket(t *testing.T) {
	cases := []struct {
		name string
		in   func() preTradeInput
		desk func(*fakeBuyDesk)
		opts func(*Options)
		sym  string
		qty  string
		want string
	}{
		{name: "종목명 없음", in: func() preTradeInput { return ptKRInput(10040) }, sym: "777000", qty: "10", want: buyNameMissing},
		{name: "판정 못 함", in: func() preTradeInput {
			in := ptKRInput(10040)
			in.Reading.CalendarErr = "fabricated"
			return in
		}, sym: ptKRSymbol, qty: "10", want: "장 시간(거래일 달력)"},
		{name: "수량 없음", in: func() preTradeInput { return ptKRInput(10040) }, sym: ptKRSymbol, qty: "", want: "살 가격과 주 수를 먼저"},
		{name: "1회 초과", in: func() preTradeInput { return ptKRInput(10040) }, sym: ptKRSymbol, qty: "300", want: buyOnceCapText},
		{name: "US 환율 없음", in: func() preTradeInput { return ptUSInput(100.5, "") }, sym: ptUSSymbol, qty: "1", want: "원/달러 환율"},
		{name: "trading 게이트 꺼짐", in: func() preTradeInput { return ptKRInput(10040) }, desk: func(d *fakeBuyDesk) { d.settings.TradingOpen = false }, sym: ptKRSymbol, qty: "10", want: "주문 설정이 꺼져 있어"},
		{name: "하루 초과", in: func() preTradeInput { return ptKRInput(10040) }, desk: func(d *fakeBuyDesk) {
			d.ledger = []string{acceptedLine("2026-03-18", 49_950_000, "a241c-OLD")}
		}, sym: ptKRSymbol, qty: "10", want: buyDailyCapText},
		{name: "기록 읽기 실패", in: func() preTradeInput { return ptKRInput(10040) }, desk: func(d *fakeBuyDesk) { d.ledgerErr = errors.New("fabricated") }, sym: ptKRSymbol, qty: "10", want: "기록을 읽지 못해"},
		{name: "budget 없음", in: func() preTradeInput { return ptKRInput(10040) }, desk: func(d *fakeBuyDesk) { d.readyErr = errors.New("fabricated") }, sym: ptKRSymbol, qty: "10", want: "rate budget"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			desk := buyOn()
			if tc.desk != nil {
				tc.desk(desk)
			}
			g := newBuyRig(t, tc.in(), desk)
			page, form := g.preview(t, tc.sym, "", tc.qty)
			if form != nil || !strings.Contains(page, tc.want) || !strings.Contains(page, `<p class="blocked" role="alert">`) ||
				!strings.Contains(page, `type="button" disabled`) || strings.Contains(page, `action="/buy-check/confirm"`) {
				t.Fatalf("확인 화면이 막지 않음(want %q):\n%s", tc.want, page)
			}
			if g.desk.calls() != 0 || len(g.h.buyTickets.m) != 0 {
				t.Fatalf("브로커 %d · 표지 %d", g.desk.calls(), len(g.h.buyTickets.m))
			}
		})
	}
	// 1회 초과면 「300만 원 안에서는 최대 N주」.
	g := newBuyRig(t, ptKRInput(10040), buyOn())
	if page, _ := g.preview(t, ptKRSymbol, "", "300"); !strings.Contains(page, "300만 원 안에서는 최대 298주") {
		t.Fatalf("최대 주 수 안내 없음:\n%s", page)
	}
}

func TestA241BuyPreviewRefusesWhenOffOrOutsideThePeerList(t *testing.T) {
	for name, desk := range map[string]*fakeBuyDesk{
		"꺼짐":     {settings: DeskSettings{Enabled: false, TradingOpen: true}},
		"peer 밖": {settings: DeskSettings{Enabled: true, TradingOpen: true, AllowedPeers: []string{"100.64.0.9"}}},
	} {
		g := newBuyRig(t, ptKRInput(10040), desk)
		resp := g.h.post(t, "/buy-check/preview", url.Values{"csrf": {g.h.csrf}, "symbol": {ptKRSymbol}, "qty": {"10"}})
		if resp.StatusCode != http.StatusForbidden || len(g.h.buyTickets.m) != 0 {
			t.Fatalf("%s: %d · 표지 %d", name, resp.StatusCode, len(g.h.buyTickets.m))
		}
	}
	// 배선 없음도 꺼짐.
	g := newBuyRig(t, ptKRInput(10040), nil)
	g.h.opts.BuyLimit = nil
	if resp := g.h.post(t, "/buy-check/confirm", url.Values{"csrf": {g.h.csrf}}); resp.StatusCode != http.StatusForbidden ||
		!strings.Contains(body(t, resp), buyToggleOff) {
		t.Fatal("배선 없는 확정이 꺼짐으로 거부되지 않음")
	}
}

func TestA241BuyResultsAfterTheBroker(t *testing.T) {
	// 게이트(trading.*)가 브로커 전에 막음 — not_sent, 누적에 안 셈.
	g := newBuyRig(t, ptKRInput(10040), buyOn())
	g.desk.submitErr, g.desk.notSent = errors.New("주문 설정 trading.place 가 꺼져 있어요."), true
	status, res := g.confirm(t, g.mustTicket(t, ptKRSymbol, "", "10"))
	if status != http.StatusConflict || !strings.Contains(res, "trading.place 가 꺼져 있어요") {
		t.Fatalf("not_sent = %d %s", status, res)
	}
	lines := g.ledger(t)
	if lines[len(lines)-1].Result != buyResultNotSent {
		t.Fatalf("마지막 줄 = %+v", lines[len(lines)-1])
	}
	raw, _ := g.desk.Ledger()
	if spent, err := buySpentOn(raw, "2026-03-18"); err != nil || spent != 0 {
		t.Fatalf("not_sent 누적 = %d %v", spent, err)
	}

	// 브로커 오류 — 원문을 보이지 않고 「알 수 없어요」, 누적에 안 셈(사람 결정 D6-4a).
	g = newBuyRig(t, ptKRInput(10040), buyOn())
	g.desk.submitErr = errors.New("fabricated broker said ACCOUNT-123 rejected")
	status, res = g.confirm(t, g.mustTicket(t, ptKRSymbol, "", "10"))
	if status != http.StatusBadGateway || !strings.Contains(res, "주문 결과를 알 수 없어요") || strings.Contains(res, "ACCOUNT-123") {
		t.Fatalf("브로커 오류 = %d %s", status, res)
	}
	if strings.Contains(strings.Join(mustLedger(g), "\n"), "ACCOUNT-123") {
		t.Fatal("브로커 오류 원문이 기록에 남음")
	}

	// 결과 기록 실패 — 접수됐지만 기록 실패를 크게, 누적은 발주 전 줄로 셈.
	g = newBuyRig(t, ptKRInput(10040), buyOn())
	g.desk.appendErr = func(line string) error {
		if strings.Contains(line, `"result":"accepted"`) {
			return errors.New("fabricated disk full")
		}
		return nil
	}
	status, res = g.confirm(t, g.mustTicket(t, ptKRSymbol, "", "10"))
	if status != http.StatusOK || !strings.Contains(res, "접수됐지만 기록 실패") || !strings.Contains(res, "ORD-FAKE-1") {
		t.Fatalf("결과 기록 실패 = %d %s", status, res)
	}
	if spent, err := buySpentOn(mustLedger(g), "2026-03-18"); err != nil || spent != 100400 {
		t.Fatalf("결과 줄 없는 발주의 누적 = %d %v, want 100400", spent, err)
	}
}

func mustLedger(g *buyRig) []string {
	lines, _ := g.desk.Ledger()
	return lines
}

func TestA241BuySpentOnCountsOnlyAcceptedToday(t *testing.T) {
	line := func(day, result, key string, krw int64) string {
		raw, _ := json.Marshal(buyLedgerLine{Day: day, Result: result, Key: key, TotalKRW: krw})
		return string(raw)
	}
	lines := []string{
		line("2026-03-18", buyResultAccepted, "A", 1_000_000),
		line("2026-03-18", buyResultRejected, "R", 2_000_000),
		line("2026-03-18", buyResultSubmitting, "B", 300_000), line("2026-03-18", buyResultBrokerError, "B", 300_000), // 결과 모름 — 셈(D1-9)
		line("2026-03-18", buyResultSubmitting, "J", 700_000), line("2026-03-18", buyResultBrokerRefused, "J", 700_000), // 브로커 거절 — 안 셈
		line("2026-03-18", buyResultSubmitting, "N", 400_000), line("2026-03-18", buyResultNotSent, "N", 400_000),
		line("2026-03-18", buyResultSubmitting, "O", 50_000), // 결과 줄 없음 → 셈
		line("2026-03-17", buyResultAccepted, "Y", 9_000_000),
		line("2026-03-19", buyResultAccepted, "T", 9_000_000),
	}
	if got, err := buySpentOn(lines, "2026-03-18"); err != nil || got != 1_350_000 {
		t.Fatalf("누적 = %d %v, want 1,350,000(접수 1,000,000 + 결과 모름 300,000 + 결과 줄 없음 50,000)", got, err)
	}
	for name, bad := range map[string]string{
		"잘린 줄":    `{"day":"2026-03-18"`,
		"모르는 칸":   `{"day":"2026-03-18","result":"accepted","key":"K","total_krw":1,"extra":1}`,
		"모르는 결과":  `{"day":"2026-03-18","result":"maybe","key":"K","total_krw":1}`,
		"날짜 형식":   `{"day":"2026-3-18","result":"accepted","key":"K","total_krw":1}`,
		"음수":      `{"day":"2026-03-18","result":"accepted","key":"K","total_krw":-1}`,
		"키 없는 발주": `{"day":"2026-03-18","result":"submitting","key":"","total_krw":1}`,
		"값 둘":     `{"day":"2026-03-18","result":"accepted","key":"K","total_krw":1}{}`,
		"빈 줄":     ``,
	} {
		if _, err := buySpentOn([]string{bad}, "2026-03-18"); err == nil {
			t.Errorf("%s: 읽기 실패가 아님", name)
		}
	}
}

func TestA241BuyDayIsTheKSTCalendarDate(t *testing.T) {
	before := time.Date(2026, 3, 17, 14, 59, 59, 0, time.UTC) // KST 3/17 23:59:59
	after := time.Date(2026, 3, 17, 15, 0, 0, 0, time.UTC)    // KST 3/18 00:00:00
	if d, at := buyDay(before); d != "2026-03-17" || at != "2026-03-17T23:59:59+09:00" {
		t.Fatalf("자정 전 = %s %s", d, at)
	}
	if d, _ := buyDay(after); d != "2026-03-18" {
		t.Fatalf("자정 = %s", d)
	}
	// 어제 50,000,000 접수 뒤 KST 자정이 지나면 0 부터.
	g := newBuyRig(t, ptKRInput(10040), buyOn())
	g.desk.ledger = []string{acceptedLine("2026-03-17", 50_000_000, "a241c-Y")}
	if status, res := g.confirm(t, g.mustTicket(t, ptKRSymbol, "", "10")); status != http.StatusOK {
		t.Fatalf("다음 날 = %d %s", status, res)
	}
}

func TestA241BuyPeerAllowed(t *testing.T) {
	lo, tail := netip.MustParseAddr("127.0.0.1"), netip.MustParseAddr("100.64.0.9")
	cases := []struct {
		peer netip.Addr
		list []string
		ok   bool
		err  bool
	}{
		{lo, nil, true, false},
		{netip.MustParseAddr("::1"), nil, true, false},
		{tail, nil, false, false},
		{netip.MustParseAddr("172.30.85.7"), nil, false, false}, // 콘솔 허용 CIDR 안의 다른 컨테이너
		{tail, []string{"100.64.0.9"}, true, false},
		{tail, []string{" 100.64.0.9 "}, true, false},
		{lo, []string{"100.64.0.9"}, false, false}, // 목록이 있으면 루프백도 목록에 있어야 함
		{netip.MustParseAddr("100.64.0.10"), []string{"100.64.0.9"}, false, false},
		{tail, []string{"100.64.0.0/10"}, false, true},
		{tail, []string{"100.64.0.9", "not-an-ip"}, false, true},
	}
	for _, tc := range cases {
		ok, err := buyPeerAllowed(tc.peer, tc.list)
		if ok != tc.ok || (err != nil) != tc.err {
			t.Errorf("peer %s list %q = %v %v, want %v err=%v", tc.peer, tc.list, ok, err, tc.ok, tc.err)
		}
	}
	// 실제 peer 는 소켓 주소 — X-Forwarded-For 는 보지 않음.
	r, _ := http.NewRequest(http.MethodPost, "/buy-check/confirm", nil)
	r.RemoteAddr, r.Header = "172.30.85.7:5555", http.Header{"X-Forwarded-For": {"127.0.0.1"}}
	if addr, ok := buyPeer(r); !ok || addr.String() != "172.30.85.7" {
		t.Fatalf("peer = %v %v", addr, ok)
	}
}

func TestA241BuyScreenWhenOn(t *testing.T) {
	g := newBuyRig(t, ptKRInput(10040), buyOn())
	g.desk.ledger = []string{acceptedLine("2026-03-18", 1_234_000, "a241c-OLD")}
	page := body(t, g.h.get(t, "/buy-check?symbol="+ptKRSymbol+"&by=shares&qty=10"))
	for _, want := range []string{`<form method="post" action="/buy-check/preview" class="buy-go"><input type="hidden" name="csrf" value="` + g.h.csrf + `">`,
		`<button class="btn" type="submit">매수</button>`, "오늘 콘솔 주문 1,234,000원 / 5,000만 원", "이 화면에서는 지정가 매수만 할 수 있어요."} {
		if !strings.Contains(page, want) {
			t.Errorf("켜진 화면에 %q 없음", want)
		}
	}
	// 판정 못 함이면 매수 단추 없음.
	in := ptKRInput(10040)
	in.Reading.CalendarErr = "fabricated"
	g = newBuyRig(t, in, buyOn())
	if page := body(t, g.h.get(t, "/buy-check?symbol="+ptKRSymbol+"&qty=10")); strings.Contains(page, `action="/buy-check/preview"`) {
		t.Fatal("판정 못 함인데 매수 단추")
	}
	// peer 밖이면 단추 대신 문장.
	desk := buyOn()
	desk.settings.AllowedPeers = []string{"100.64.0.9"}
	g = newBuyRig(t, ptKRInput(10040), desk)
	page = body(t, g.h.get(t, "/buy-check?symbol="+ptKRSymbol+"&qty=10"))
	if strings.Contains(page, `action="/buy-check/preview"`) || !strings.Contains(page, "이 기기는 주문 허용 목록에 없어") {
		t.Fatalf("peer 밖 화면:\n%s", page)
	}
	// 1회 초과면 최대 주 수.
	g = newBuyRig(t, ptKRInput(10040), buyOn())
	if page := body(t, g.h.get(t, "/buy-check?symbol="+ptKRSymbol+"&qty=300")); !strings.Contains(page, "300만 원 안에서는 최대 298주") {
		t.Fatal("최대 주 수 안내 없음")
	}
	// 기록을 못 읽으면 누적 줄이 그렇게 말함.
	g = newBuyRig(t, ptKRInput(10040), buyOn())
	g.desk.ledgerErr = errors.New("fabricated")
	if page := body(t, g.h.get(t, "/buy-check?symbol="+ptKRSymbol+"&qty=10")); !strings.Contains(page, "오늘 콘솔 주문 금액을 읽지 못했어요") {
		t.Fatal("누적 읽기 실패 문장 없음")
	}
}

func TestA241BuyConfirmPageHasNoMotionAndNoTyping(t *testing.T) {
	g := newBuyRig(t, ptKRInput(10040), buyOn())
	page, form := g.preview(t, ptKRSymbol, "", "10")
	if form == nil {
		t.Fatal("표지 없음")
	}
	for _, bad := range []string{"transition", "animation", "<script", `type="text"`, "<textarea"} {
		if strings.Contains(page, bad) {
			t.Errorf("확인 화면에 %q — 확정에 전환 효과 · 타이핑 확인 금지", bad)
		}
	}
}

func TestA241BuyTicketStoreRace(t *testing.T) {
	var s buyTicketStore
	now := time.Date(2026, 3, 18, 1, 0, 0, 0, time.UTC)
	if err := s.issue(&buyTicket{id: "T", issued: now}, now); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	ok := 0
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, bad := s.take("T", now); bad == "" {
				mu.Lock()
				ok++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if ok != 1 {
		t.Fatalf("표지를 쓴 요청 %d, want 1", ok)
	}
	// 상한: 만료되지 않은 표지가 가득이면 발급 거부, 만료되면 치움.
	var full buyTicketStore
	for i := 0; i < buyTicketCap; i++ {
		if err := full.issue(&buyTicket{id: string(rune('A' + i)), issued: now}, now); err != nil {
			t.Fatal(err)
		}
	}
	if err := full.issue(&buyTicket{id: "over", issued: now}, now); err == nil {
		t.Fatal("상한을 넘어 발급")
	}
	if err := full.issue(&buyTicket{id: "later", issued: now.Add(buyTicketTTL)}, now.Add(buyTicketTTL)); err != nil {
		t.Fatalf("만료 뒤 발급 거부: %v", err)
	}
}

func TestA241BuyConfirmDoesNotQueueBehindAnother(t *testing.T) {
	g := newBuyRig(t, ptKRInput(10040), buyOn())
	form := g.mustTicket(t, ptKRSymbol, "", "10")
	g.h.buyMu.Lock()
	// 줄을 서면(Lock) 이 요청이 끝나지 않음 — 5초 상한으로 잼.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, g.h.srv.URL+"/buy-check/confirm", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := g.h.client.Do(req)
	if err != nil {
		cancel()
		g.h.buyMu.Unlock()
		t.Fatalf("처리 중 확정이 기다림(줄 섬): %v", err)
	}
	res := body(t, resp)
	resp.Body.Close()
	cancel()
	g.h.buyMu.Unlock()
	if resp.StatusCode != http.StatusConflict || !strings.Contains(res, "다른 확정이 처리 중") || g.desk.calls() != 0 {
		t.Fatalf("처리 중 확정 = %d %s calls=%d", resp.StatusCode, res, g.desk.calls())
	}
	// 표지는 쓰지 않았으므로 다시 누르면 나감.
	if status, res := g.confirm(t, form); status != http.StatusOK {
		t.Fatalf("다시 누름 = %d %s", status, res)
	}
}

func TestA241BuyRejectLinesStopAtTheCap(t *testing.T) {
	desk := buyOn()
	desk.settings.AllowedPeers = []string{"100.64.0.9"}
	g := newBuyRig(t, ptKRInput(10040), desk)
	filler := acceptedLine("2026-03-18", 1, "a241c-OLD") // 상한은 그날 줄 수로 셈
	for i := 0; i < buyLedgerRejectCap; i++ {
		desk.ledger = append(desk.ledger, filler)
	}
	status, _ := g.confirm(t, url.Values{"csrf": {g.h.csrf}, "ticket": {"X"}})
	if status != http.StatusForbidden || len(desk.ledger) != buyLedgerRejectCap {
		t.Fatalf("상한 뒤 거부 줄: status=%d lines=%d", status, len(desk.ledger))
	}
	desk.ledger = desk.ledger[:buyLedgerRejectCap-1]
	g.confirm(t, url.Values{"csrf": {g.h.csrf}, "ticket": {"X"}})
	if len(desk.ledger) != buyLedgerRejectCap {
		t.Fatalf("상한 아래에서는 거부 줄을 써야 함: %d", len(desk.ledger))
	}
}

func TestA241BuyOverCapRejectLineDoesNotBlockLaterDays(t *testing.T) {
	big, _ := json.Marshal(buyLedgerLine{Day: "2026-03-17", TotalKRW: 90_000_000, Key: "a241c-X", Result: buyResultRejected})
	if got, err := buySpentOn([]string{string(big)}, "2026-03-18"); err != nil || got != 0 {
		t.Fatalf("상한 넘는 거부 줄 = %d %v, want 0 · 오류 없음", got, err)
	}
	over, _ := json.Marshal(buyLedgerLine{Day: "2026-03-17", TotalKRW: 50_000_001, Key: "a241c-Y", Result: buyResultSubmitting})
	if _, err := buySpentOn([]string{string(over)}, "2026-03-18"); err == nil {
		t.Fatal("하루 상한을 넘는 발주 줄이 읽힘")
	}
	ok, _ := json.Marshal(buyLedgerLine{Day: "2026-03-18", TotalKRW: 3_000_000, Key: "a241c-Z", Result: buyResultAccepted})
	if got, err := buySpentOn([]string{string(ok)}, "2026-03-18"); err != nil || got != 3_000_000 {
		t.Fatalf("상한과 같은 접수 줄 = %d %v", got, err)
	}
}

func TestA241BuyHumanDecisionTextsAreVerbatim(t *testing.T) {
	// 사람 결정 원문(D1-8 · spec) — 상수를 시험이 참조만 하면 문구가 바뀌어도 통과하므로 글자로 고정.
	for got, want := range map[string]string{
		buyNameMissing:  "종목 이름을 확인하지 못해 주문을 막았어요. (조회 오류 후 최대 1분 뒤 다시 시도해 주세요)",
		buyToggleOff:    "콘솔 매수 꺼짐",
		buyOnceCapText:  "1회 상한 300만 원 초과",
		buyDailyCapText: "하루 상한 5,000만 원 초과",
	} {
		if got != want {
			t.Errorf("문구 %q, want %q", got, want)
		}
	}
}

func TestA241BuyChaseAndOffHoursStillConfirm(t *testing.T) {
	// 「추격 자리」 · 「장 밖 시간」 은 막지 않음(D6-12) — 확인 · 확정이 나감.
	chase := ptKRInput(10360)
	off := ptKRInput(10100)
	off.Now = time.Date(2026, 3, 18, 8, 30, 0, 0, ptSeoul)
	for name, in := range map[string]preTradeInput{"추격 자리": chase, "장 밖 시간": off} {
		g := newBuyRig(t, in, buyOn())
		status, res := g.confirm(t, g.mustTicket(t, ptKRSymbol, "", "10"))
		if status != http.StatusOK || g.desk.calls() != 1 {
			t.Fatalf("%s: %d calls=%d %s", name, status, g.desk.calls(), res)
		}
		if l := g.ledger(t); l[0].State != map[string]string{"추격 자리": ptStateChase, "장 밖 시간": ptStateOffHours}[name] || len(l[0].Reasons) == 0 {
			t.Fatalf("%s: 기록 상태 = %+v", name, l[0])
		}
	}
	// 추격 + 판정 못 한 기준(달력 실패)은 추격 자리(배지 순서 추격 > 판정 못 함).
	in := ptKRInput(10360)
	in.Reading.CalendarErr = "fabricated"
	if got := computePreTrade(in); got.State != ptStateChase {
		t.Fatalf("추격 + 달력 실패 = %q", got.State)
	}
}

func TestA241BuyLedgerKeepsTheLargerWon(t *testing.T) {
	// 확정 때 환율이 올랐으면(한도 안) 기록 줄은 올라간 원화 금액.
	g := newBuyRig(t, ptUSInput(100.5, "1400"), buyOn())
	form := g.mustTicket(t, ptUSSymbol, "100", "20") // 2,000 × 1400 = 2,800,000
	g.stub.mu.Lock()
	g.stub.reading.USDKRW = "1400.25" // 2,800,500
	g.stub.mu.Unlock()
	*g.now = g.now.Add(preTradeTTL)
	if status, res := g.confirm(t, form); status != http.StatusOK {
		t.Fatalf("확정 = %d %s", status, res)
	}
	for _, l := range g.ledger(t) {
		if l.TotalKRW != 2_800_500 {
			t.Fatalf("기록 금액 = %d, want 2,800,500", l.TotalKRW)
		}
	}
	// 환율이 내렸으면 표지(확인 화면) 금액 — 큰 쪽. 47,200,001 + 2,800,000 > 5,000만 → 하루 상한 거부.
	g = newBuyRig(t, ptUSInput(100.5, "1400"), buyOn())
	usDay, _ := buyDay(*g.now)                                             // 뉴욕 11:00 = 한국 다음 날 00:00
	g.desk.ledger = []string{acceptedLine(usDay, 47_200_000, "a241c-OLD")} // + 2,800,000 = 5,000만 정확히
	form = g.mustTicket(t, ptUSSymbol, "100", "20")
	g.desk.ledger = append(g.desk.ledger, acceptedLine(usDay, 1, "a241c-ONE")) // 확인 뒤 1원 더 — 큰 쪽(2,800,000)이면 넘음
	g.stub.mu.Lock()
	g.stub.reading.USDKRW = "1300"
	g.stub.mu.Unlock()
	*g.now = g.now.Add(preTradeTTL)
	if status, res := g.confirm(t, form); status != http.StatusUnprocessableEntity || !strings.Contains(res, buyDailyCapText) || g.desk.calls() != 0 {
		t.Fatalf("환율 내림 = %d %s", status, res)
	}
	// 지금 환산이 int64 를 넘으면 상한 초과로 거부.
	g = newBuyRig(t, ptUSInput(100.5, "1400"), buyOn())
	form = g.mustTicket(t, ptUSSymbol, "100", "1")
	g.stub.mu.Lock()
	g.stub.reading.USDKRW = "100000000000000000000"
	g.stub.mu.Unlock()
	*g.now = g.now.Add(preTradeTTL)
	if status, res := g.confirm(t, form); status != http.StatusUnprocessableEntity || !strings.Contains(res, buyOnceCapText) || g.desk.calls() != 0 {
		t.Fatalf("큰 환율 = %d %s", status, res)
	}
}

func TestA241BuySpentCountsAKeyOnce(t *testing.T) {
	sub, _ := json.Marshal(buyLedgerLine{Day: "2026-03-18", TotalKRW: 100, Key: "K", Result: buyResultSubmitting})
	acc, _ := json.Marshal(buyLedgerLine{Day: "2026-03-18", TotalKRW: 100, Key: "K", Result: buyResultAccepted})
	if got, err := buySpentOn([]string{string(sub), string(acc)}, "2026-03-18"); err != nil || got != 100 {
		t.Fatalf("발주 전 + 접수 한 쌍 = %d %v, want 100", got, err)
	}
}

func TestA241BuyResultRecordFailureWordingByResult(t *testing.T) {
	g := newBuyRig(t, ptKRInput(10040), buyOn())
	g.desk.submitErr = errors.New("fabricated")
	g.desk.appendErr = func(line string) error {
		if strings.Contains(line, `"result":"broker_error"`) {
			return errors.New("fabricated disk full")
		}
		return nil
	}
	_, res := g.confirm(t, g.mustTicket(t, ptKRSymbol, "", "10"))
	if !strings.Contains(res, "주문 결과를 기록하지 못했어요") || strings.Contains(res, "접수됐지만") {
		t.Fatalf("결과 모름 + 기록 실패 화면 = %s", res)
	}
}

func TestA241BuyPreviewMoreBlocks(t *testing.T) {
	// 검증 중이면 확인 화면도 막음.
	// (시세는 캐시에 있어야 판정이 됨 — 검증 중에는 새로 읽지 않으므로 먼저 한 번 읽어 둠.)
	g := newBuyRig(t, ptKRInput(10040), buyOn())
	body(t, g.h.get(t, "/buy-check?symbol="+ptKRSymbol))
	marker := filepath.Join(t.TempDir(), "verify.lock")
	if _, err := runlock.Acquire(marker, time.Now()); err != nil {
		t.Fatal(err)
	}
	g.h.opts.RunLockPath = marker
	if page, form := g.preview(t, ptKRSymbol, "", "10"); form != nil || !strings.Contains(page, "실계좌 검증이 도는 중이라 주문할 수 없어요") {
		t.Fatalf("검증 중 확인 화면:\n%s", page)
	}
	// 금액 모드: 100,000원 → 10,040원 9주.
	g = newBuyRig(t, ptKRInput(10040), buyOn())
	resp := g.h.post(t, "/buy-check/preview", url.Values{"csrf": {g.h.csrf}, "symbol": {ptKRSymbol}, "by": {"amount"}, "qty": {"100000"}})
	if page := body(t, resp); !strings.Contains(page, `name="qty" value="9"`) || !strings.Contains(page, "10,040원 지정가로 9주 매수(90,360원)") {
		t.Fatalf("금액 모드 확인 화면:\n%s", page)
	}
	// US 확인 화면은 원화 환산을 같이 보임 · trading 게이트 꺼짐 안내.
	desk := buyOn()
	desk.settings.TradingOpen = false
	g = newBuyRig(t, ptUSInput(100.5, "1500"), desk)
	page, _ := g.preview(t, ptUSSymbol, "100", "20")
	if !strings.Contains(page, "$2,000.00 · 약 3,000,000원") || !strings.Contains(page, "이 화면은 그 설정을 바꾸지 않아요") {
		t.Fatalf("US · 게이트 꺼짐 확인 화면:\n%s", page)
	}
}

func TestA241BuyLateChecksBeforeSubmitting(t *testing.T) {
	cases := map[string]struct {
		age  time.Duration
		hook func(g *buyRig, t *testing.T)
		want string
	}{
		"앞 단계가 길어 표지 5분 넘김": {4 * time.Minute, func(g *buyRig, _ *testing.T) { *g.now = g.now.Add(time.Minute) }, "확인 표지가 만료됐어요"},
		"앞 단계 상한 넘김":        {0, func(g *buyRig, _ *testing.T) { *g.now = g.now.Add(buyConfirmPrepLimit + time.Second) }, "확인이 너무 오래 걸려"},
		"그 사이 검증 시작": {0, func(g *buyRig, t *testing.T) {
			marker := filepath.Join(t.TempDir(), "verify.lock")
			if _, err := runlock.Acquire(marker, time.Now()); err != nil {
				t.Fatal(err)
			}
			g.h.opts.RunLockPath = marker
		}, "실계좌 검증이 도는 중"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			g := newBuyRig(t, ptKRInput(10040), buyOn())
			*g.now = g.now.Add(-tc.age) // 표지를 age 전에 받음
			form := g.mustTicket(t, ptKRSymbol, "", "10")
			*g.now = g.now.Add(tc.age)
			g.desk.readyHook = func() { tc.hook(g, t) }
			status, res := g.confirm(t, form)
			if status < 400 || !strings.Contains(res, tc.want) || g.desk.calls() != 0 {
				t.Fatalf("%d calls=%d %s", status, g.desk.calls(), res)
			}
			for _, l := range g.ledger(t) {
				if l.Result == buyResultSubmitting {
					t.Fatal("발주 전 줄이 남음 — 발주하지 않을 시도")
				}
			}
		})
	}
}
