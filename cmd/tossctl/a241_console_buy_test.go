package main

// a241 L3 — 콘솔 매수 창구 시험. 주문은 지어낸 창구 · 로컬 httptest 서버로만(실주문 · 실 API 0). 운영 설정 · 운영 장부를 읽지 않음.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/JungHoonGhae/tossinvest-cli/internal/accountbudget"
	"github.com/JungHoonGhae/tossinvest-cli/internal/config"
	"github.com/JungHoonGhae/tossinvest-cli/internal/console"
	"github.com/JungHoonGhae/tossinvest-cli/internal/official"
	"github.com/JungHoonGhae/tossinvest-cli/internal/orderintent"
	"github.com/JungHoonGhae/tossinvest-cli/internal/trading"
)

// fakeConsoleOrderer 는 지어낸 공식 발주 창구임 — 받은 의도 · 우선순위 · 호출 수를 기록.
type fakeConsoleOrderer struct {
	mu        sync.Mutex
	intents   []orderintent.PlaceIntent
	priority  []accountbudget.Priority
	err       error
	orderID   string
	callCount int
}

func (f *fakeConsoleOrderer) PlaceOrder(ctx context.Context, intent orderintent.PlaceIntent) (trading.MutationResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.callCount++
	f.intents = append(f.intents, intent)
	f.priority = append(f.priority, accountbudget.PriorityFromContext(ctx))
	if f.err != nil {
		return trading.MutationResult{}, f.err
	}
	return trading.MutationResult{OrderID: f.orderID, Status: "accepted"}, nil
}

const a241Key = "a241c-ABCDEFGHIJKLMNOPQRSTUVWX"

func a241Desk(t *testing.T, configJSON string, off consoleBuyOrderer, readyErr error) *consoleBuyDesk {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	if configJSON != "" {
		if err := os.WriteFile(path, []byte(configJSON), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return &consoleBuyDesk{
		cfg:        config.NewService(path),
		ledgerPath: filepath.Join(dir, "data", consoleBuyLedgerFile),
		orderer:    func(context.Context) (consoleBuyOrderer, error) { return off, nil },
		bound:      func(context.Context) error { return readyErr },
	}
}

const a241OpenConfig = `{"schema_version":5,"trading":{"place":true,"allow_live_order_actions":true},
"console":{"buy_order":{"enabled":true,"allowed_peers":["100.64.0.9"]}}}`

func TestA241ConsoleBuyIntentIsALimitBuyWithTheKey(t *testing.T) {
	kr, err := consoleBuyIntent("KR", "999999", 10, "10040", a241Key)
	if err != nil {
		t.Fatal(err)
	}
	want := orderintent.PlaceIntent{Symbol: "999999", Market: "kr", Side: "buy", OrderType: "limit", Quantity: 10, Price: 10040,
		CurrencyMode: "KRW", ClientOrderID: a241Key}
	if kr != want {
		t.Fatalf("KR 의도 = %+v", kr)
	}
	us, err := consoleBuyIntent("US", "ZZTEST", 3, "12.34", a241Key)
	if err != nil || us.Market != "us" || us.CurrencyMode != "USD" || us.Price != 12.34 || us.Side != "buy" || us.OrderType != "limit" {
		t.Fatalf("US 의도 = %+v %v", us, err)
	}
	for name, call := range map[string]func() error{
		"시장 밖":  func() error { _, err := consoleBuyIntent("JP", "1", 1, "1", a241Key); return err },
		"0주":    func() error { _, err := consoleBuyIntent("KR", "1", 0, "1", a241Key); return err },
		"가격 0":  func() error { _, err := consoleBuyIntent("KR", "1", 1, "0", a241Key); return err },
		"가격 글자": func() error { _, err := consoleBuyIntent("KR", "1", 1, "abc", a241Key); return err },
		"키 없음":  func() error { _, err := consoleBuyIntent("KR", "1", 1, "1", ""); return err },
		"키 문자":  func() error { _, err := consoleBuyIntent("KR", "1", 1, "1", "a241c-has space"); return err },
	} {
		if call() == nil {
			t.Errorf("%s: 의도가 만들어짐", name)
		}
	}
}

func TestA241ConsoleBuySubmitGoesThroughTheTradingGate(t *testing.T) {
	off := &fakeConsoleOrderer{orderID: "ORD-FAKE-9"}
	d := a241Desk(t, a241OpenConfig, off, nil)
	// 부르는 쪽이 Critical 을 달고 와도 콘솔 발주는 Normal 로 내려감.
	ctx := accountbudget.WithPriority(context.Background(), accountbudget.Critical)
	number, sent, err := d.submit(ctx, "KR", "999999", 10, "10040", a241Key)
	if err != nil || !sent || number != "ORD-FAKE-9" {
		t.Fatalf("발주 = %q %v %v", number, sent, err)
	}
	if off.callCount != 1 || off.intents[0].ClientOrderID != a241Key || off.intents[0].Side != "buy" || off.intents[0].OrderType != "limit" {
		t.Fatalf("브로커가 받은 의도 = %+v", off.intents)
	}
	if off.priority[0] != accountbudget.Normal {
		t.Fatalf("우선순위 = %v, want Normal", off.priority[0])
	}

	cases := map[string]struct {
		config   string
		readyErr error
		want     string
	}{
		"trading.place 꺼짐": {`{"schema_version":5,"trading":{"place":false,"allow_live_order_actions":true}}`, nil, "trading.place"},
		"live 꺼짐":          {`{"schema_version":5,"trading":{"place":true,"allow_live_order_actions":false}}`, nil, "allow_live_order_actions"},
		"설정 없음":            {"", nil, "trading.place"},
		"budget 결속 아님":     {a241OpenConfig, errors.New("fabricated: budget OFF"), "rate budget 결속을 확인하지 못했어요"},
		"설정 깨짐":            {`{"trading":`, nil, "주문 설정을 읽지 못했어요"},
	}
	for name, tc := range cases {
		off := &fakeConsoleOrderer{orderID: "X"}
		d := a241Desk(t, tc.config, off, tc.readyErr)
		_, sent, err := d.submit(context.Background(), "KR", "999999", 10, "10040", a241Key)
		if err == nil || sent || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: sent=%v err=%v, want 거부(%q)", name, sent, err, tc.want)
		}
		if off.callCount != 0 {
			t.Errorf("%s: 브로커 호출 %d", name, off.callCount)
		}
	}

	// 브로커 오류는 「보냄」 — 접수 여부를 모르는 상태.
	off = &fakeConsoleOrderer{err: errors.New("fabricated broker failure")}
	d = a241Desk(t, a241OpenConfig, off, nil)
	if _, sent, err := d.submit(context.Background(), "KR", "999999", 10, "10040", a241Key); err == nil || !sent || off.callCount != 1 {
		t.Fatalf("브로커 오류: sent=%v err=%v calls=%d", sent, err, off.callCount)
	}
}

func TestA241ConsoleBuyKeyReachesTheWireBody(t *testing.T) {
	// 로컬 httptest 서버 — 실 API 아님. 공식 클라이언트의 실제 요청 본문에 멱등 키 · BUY · LIMIT 가 실리는지 잼.
	var gotBody map[string]any
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.Method+" "+r.URL.Path)
		switch r.URL.Path {
		case "/oauth2/token":
			_, _ = w.Write([]byte(`{"access_token":"AT","expires_in":3600,"token_type":"Bearer"}`))
		case "/api/v1/orders":
			_ = json.NewDecoder(r.Body).Decode(&gotBody)
			_, _ = w.Write([]byte(`{"result":{"orderId":"ORD-LOCAL-1","clientOrderId":"` + a241Key + `"}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	client := official.New(official.Credentials{APIKey: "fake", SecretKey: "fake"}, filepath.Join(t.TempDir(), "t.json"),
		official.WithBaseURL(srv.URL), official.WithHTTPClient(srv.Client()), official.WithAccountSeq(7))
	d := a241Desk(t, a241OpenConfig, client, nil)
	number, sent, err := d.submit(context.Background(), "KR", "999999", 10, "10040", a241Key)
	if err != nil || !sent || number != "ORD-LOCAL-1" {
		t.Fatalf("발주 = %q %v %v", number, sent, err)
	}
	if gotBody["clientOrderId"] != a241Key || gotBody["side"] != "BUY" || gotBody["orderType"] != "LIMIT" ||
		gotBody["price"] != "10040" || gotBody["quantity"] != "10" || gotBody["symbol"] != "999999" {
		t.Fatalf("요청 본문 = %v", gotBody)
	}
	for _, p := range paths {
		if strings.Contains(p, "/api/v1/orders/") || strings.HasPrefix(p, "DELETE") {
			t.Fatalf("발주 말고 다른 주문 요청: %v", paths)
		}
	}
}

func TestA241ConsoleBuyBrokerIsPlaceOnly(t *testing.T) {
	b := &consoleBuyBroker{off: &fakeConsoleOrderer{}}
	if _, err := b.CancelPendingOrder(context.Background(), orderintent.CancelIntent{OrderID: "1"}); !errors.Is(err, errConsoleBuyPlaceOnly) {
		t.Fatal("취소가 막히지 않음")
	}
	if _, err := b.AmendPendingOrder(context.Background(), orderintent.AmendIntent{OrderID: "1"}); !errors.Is(err, errConsoleBuyPlaceOnly) {
		t.Fatal("정정이 막히지 않음")
	}
	if _, err := b.GetOrderAvailableActions(context.Background(), "1"); !errors.Is(err, errConsoleBuyPlaceOnly) {
		t.Fatal("동작 조회가 막히지 않음")
	}
	if b.sent || b.off.(*fakeConsoleOrderer).callCount != 0 {
		t.Fatal("발주 아닌 요청이 브로커에 닿음")
	}
}

func TestA241ConsoleBuyBudgetBinding(t *testing.T) {
	creds := official.Credentials{APIKey: "fake", SecretKey: "fake"}
	// OFF(기본) — 거부.
	off := &rootOptions{budgetOwner: newRootBudgetOwner(func(string) (string, bool) { return "", false }, nil)}
	if err := consoleBuyBudgetBound(context.Background(), off, official.New(creds, filepath.Join(t.TempDir(), "t.json"))); err == nil ||
		!strings.Contains(err.Error(), "꺼져 있음") {
		t.Fatalf("OFF = %v", err)
	}
	// 주인 없음 · 클라이언트 없음 — 거부.
	if err := consoleBuyBudgetBound(context.Background(), &rootOptions{}, official.New(creds, "x")); err == nil {
		t.Fatal("budget 주인 없이 통과")
	}
	// required — 같은 budget 으로 만든 클라이언트만 통과, 결속 없는 클라이언트는 거부.
	root := &rootOptions{budgetOwner: a166Owner(a166RootManifest(t))}
	t.Cleanup(func() { _ = root.budgetOwner.Close() })
	bound, err := newRootOfficialClient(context.Background(), root, creds, filepath.Join(t.TempDir(), "t.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := consoleBuyBudgetBound(context.Background(), root, bound); err != nil {
		t.Fatalf("결속된 클라이언트 = %v", err)
	}
	if err := consoleBuyBudgetBound(context.Background(), root, official.New(creds, filepath.Join(t.TempDir(), "u.json"))); err == nil ||
		!strings.Contains(err.Error(), "결속되지 않음") {
		t.Fatalf("결속 없는 클라이언트 = %v", err)
	}
}

func TestA241ConsoleBuyLedgerFile(t *testing.T) {
	d := a241Desk(t, a241OpenConfig, &fakeConsoleOrderer{}, nil)
	if lines, err := d.lines(); err != nil || lines != nil {
		t.Fatalf("파일 없음 = %v %v", lines, err)
	}
	for _, line := range []string{`{"a":1}`, `{"b":2}`} {
		if err := d.appendLine(line); err != nil {
			t.Fatal(err)
		}
	}
	lines, err := d.lines()
	if err != nil || strings.Join(lines, "|") != `{"a":1}|{"b":2}` {
		t.Fatalf("줄 = %q %v", lines, err)
	}
	st, err := os.Stat(d.ledgerPath)
	if err != nil || st.Mode().Perm() != 0o600 {
		t.Fatalf("권한 = %v %v", st.Mode(), err)
	}
	for _, bad := range []string{"", "a\nb", "a\rb"} {
		if d.appendLine(bad) == nil {
			t.Errorf("%q 가 덧붙음", bad)
		}
	}
	// 쓰다 끊긴 마지막 줄은 읽기 실패.
	f, err := os.OpenFile(d.ledgerPath, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.WriteString(`{"c":`)
	_ = f.Close()
	if _, err := d.lines(); err == nil {
		t.Fatal("끊긴 줄이 읽힘")
	}
}

func TestA241ConsoleBuySettings(t *testing.T) {
	d := a241Desk(t, a241OpenConfig, nil, nil)
	on, peers, open, err := d.settings()
	if err != nil || !on || !open || strings.Join(peers, ",") != "100.64.0.9" {
		t.Fatalf("설정 = %v %v %v %v", on, peers, open, err)
	}
	// trading 게이트는 둘 다 켜져야 열림.
	for _, cfg := range []string{`{"trading":{"place":true,"allow_live_order_actions":false}}`, `{"trading":{"place":false,"allow_live_order_actions":true}}`} {
		if _, _, open, err := a241Desk(t, cfg, nil, nil).settings(); err != nil || open {
			t.Fatalf("%s: open=%v err=%v", cfg, open, err)
		}
	}
	d = a241Desk(t, "", nil, nil)
	if on, peers, open, err := d.settings(); err != nil || on || open || peers != nil {
		t.Fatalf("파일 없음 = %v %v %v %v", on, peers, open, err)
	}
	d = a241Desk(t, `{"console":{"buy_order":{"enabled":"yes"}}}`, nil, nil)
	if _, _, _, err := d.settings(); err == nil {
		t.Fatal("틀린 형식이 읽힘")
	}
}

func TestA241ConsoleBuySeamCarriesFiveMethods(t *testing.T) {
	var seam console.BuyLimitDesk = consoleBuyLimitView{}
	typ := reflect.TypeOf(seam)
	var names []string
	for i := 0; i < typ.NumMethod(); i++ {
		names = append(names, typ.Method(i).Name)
	}
	if strings.Join(names, ",") != "Append,Ledger,Ready,Settings,Submit" {
		t.Fatalf("콘솔에 건너가는 메서드 = %v", names)
	}
	if reflect.TypeOf(consoleBuyLimitView{}).Field(0).IsExported() {
		t.Fatal("창구가 공개 칸으로 건너감")
	}
	if !consoleOptionFields(t)["BuyLimit"] {
		t.Fatal("runConsole 이 BuyLimit 을 배선하지 않음")
	}
}

func TestA241ConsoleBuyViewCarriesSentThrough(t *testing.T) {
	// 게이트가 막으면 콘솔에 Sent=false 로 건너감 — 「결과 모름」 으로 바뀌지 않음.
	off := &fakeConsoleOrderer{orderID: "X"}
	v := consoleBuyLimitView{desk: a241Desk(t, `{"trading":{"place":false,"allow_live_order_actions":true}}`, off, nil)}
	r, err := v.Submit(context.Background(), console.DeskTicket{Market: "KR", Symbol: "999999", Shares: 1, Price: "10040", Key: a241Key})
	if err == nil || r.Sent || off.callCount != 0 || strings.Contains(err.Error(), "/") {
		t.Fatalf("게이트 거부 = %+v %v calls=%d", r, err, off.callCount)
	}
	off = &fakeConsoleOrderer{orderID: "ORD-9"}
	v = consoleBuyLimitView{desk: a241Desk(t, a241OpenConfig, off, nil)}
	if r, err := v.Submit(context.Background(), console.DeskTicket{Market: "KR", Symbol: "999999", Shares: 1, Price: "10040", Key: a241Key}); err != nil || !r.Sent || r.Number != "ORD-9" {
		t.Fatalf("접수 = %+v %v", r, err)
	}
	// 설정 파일을 못 읽어도 경로가 문장에 실리지 않음.
	v = consoleBuyLimitView{desk: a241Desk(t, `{"trading":`, off, nil)}
	if _, err := v.Submit(context.Background(), console.DeskTicket{Market: "KR", Symbol: "999999", Shares: 1, Price: "10040", Key: a241Key}); err == nil || strings.Contains(err.Error(), "config.json") {
		t.Fatalf("설정 오류 문장 = %v", err)
	}
}

func TestA241ConsoleBuyBrokerRefusalIsOnlyADefiniteNo(t *testing.T) {
	// 브로커가 받지 않았다고 말한 것만 거절(누적에서 뺌) — 나머지는 접수됐을 수 있어 「결과 모름」(D1-9 2번).
	for _, tc := range []struct {
		name string
		err  error
		want bool
	}{
		{"4xx 업무 거절", &official.APIError{Code: 400, Body: "fabricated"}, true},
		{"감싼 4xx", fmt.Errorf("wrapped: %w", &official.APIError{Code: 422}), true},
		{"401", fmt.Errorf("%w (HTTP 401)", official.ErrAuth), true},
		{"IP", official.ErrIPNotAllowed, true},
		{"404", &official.APIError{Code: 404}, true},
		{"429 — 체결 엔진에 닿았을 수 있음", official.ErrRateLimited, false},
		{"408 — 목록 밖 4xx", &official.APIError{Code: 408}, false},
		{"409 — 목록 밖 4xx", &official.APIError{Code: 409}, false},
		{"budget 안 보냄", accountbudget.ErrNotSent, true},
		{"5xx", official.ErrServer, false},
		{"전송 오류", official.ErrTransport, false},
		{"시간 초과", context.DeadlineExceeded, false},
		{"메아리 불일치", errors.New("order response echoed clientOrderId \"x\" but the request sent \"y\""), false},
		{"오류 없음", nil, false},
	} {
		if got := consoleBuyBrokerRefused(tc.err); got != tc.want {
			t.Errorf("%s: %v, want %v", tc.name, got, tc.want)
		}
	}
	// 어댑터: 보낸 요청의 거절만 Rejected.
	ticket := console.DeskTicket{Market: "KR", Symbol: "999999", Shares: 1, Price: "10040", Key: a241Key}
	off := &fakeConsoleOrderer{err: &official.APIError{Code: 400, Body: "fabricated"}}
	r, err := consoleBuyLimitView{desk: a241Desk(t, a241OpenConfig, off, nil)}.Submit(context.Background(), ticket)
	if err == nil || !r.Sent || !r.Rejected {
		t.Fatalf("브로커 거절 = %+v %v", r, err)
	}
	off = &fakeConsoleOrderer{err: official.ErrServer}
	if r, _ := (consoleBuyLimitView{desk: a241Desk(t, a241OpenConfig, off, nil)}).Submit(context.Background(), ticket); !r.Sent || r.Rejected {
		t.Fatalf("5xx = %+v", r)
	}
	// 보내지 않은 거부는 Rejected 가 아님(Sent=false 로 따로 감).
	off = &fakeConsoleOrderer{}
	if r, _ := (consoleBuyLimitView{desk: a241Desk(t, `{"trading":{"place":false,"allow_live_order_actions":true}}`, off, nil)}).Submit(context.Background(), ticket); r.Sent || r.Rejected {
		t.Fatalf("게이트 거부 = %+v", r)
	}
}
