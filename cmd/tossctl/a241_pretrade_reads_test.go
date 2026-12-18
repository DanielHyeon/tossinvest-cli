package main

// a241 L1 — 「사기 전 확인」 읽기 seam 시험. 브로커는 지어낸 가짜(주문 메서드는 nil 인터페이스라 부르면 panic) — 실 API 0.

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/console"
	"github.com/JungHoonGhae/tossinvest-cli/internal/domain"
	"github.com/JungHoonGhae/tossinvest-cli/internal/official"
	"github.com/JungHoonGhae/tossinvest-cli/internal/verifylive"
)

type preTradeFakeBroker struct {
	verifylive.Broker // nil — 주문 · 계좌 메서드를 부르면 panic(이 seam 은 부르지 않아야 함)

	mu       sync.Mutex
	calendar *stubScheduleCalendar
	quotes   []domain.Quote
	chart    domain.Chart
	rate     domain.ExchangeRate
	calls    []string
}

func (b *preTradeFakeBroker) record(call string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.calls = append(b.calls, call)
}

func (b *preTradeFakeBroker) Prices(_ context.Context, symbols []string) ([]domain.Quote, error) {
	b.record("prices:" + symbols[0])
	return b.quotes, nil
}

func (b *preTradeFakeBroker) Candles(_ context.Context, symbol, interval string, count int, before string, adjusted bool) (domain.Chart, error) {
	b.record("candles:" + symbol + ":" + interval + ":" + before)
	if count != preTradeDailyCount || !adjusted {
		return domain.Chart{}, errors.New("unexpected candle request shape")
	}
	return b.chart, nil
}

func (b *preTradeFakeBroker) ExchangeRate(_ context.Context, base, quote string) (domain.ExchangeRate, error) {
	b.record("fx:" + base + "/" + quote)
	return b.rate, nil
}

func (b *preTradeFakeBroker) TypedMarketCalendar(ctx context.Context, country, date string) (official.MarketCalendarResponse, error) {
	b.record("calendar:" + country)
	return b.calendar.TypedMarketCalendar(ctx, country, date)
}

// ptInstall 은 가짜 브로커를 콘솔 공유 해석기의 공장으로 끼우고 해석 횟수를 셈.
func ptInstall(t *testing.T, broker verifylive.Broker, err error) *int {
	t.Helper()
	resolved := 0
	previous := verifyBrokerFactory
	verifyBrokerFactory = func(context.Context, *rootOptions) (verifylive.Broker, string, error) {
		resolved++
		return broker, "fabricated-account", err
	}
	t.Cleanup(func() { verifyBrokerFactory = previous })
	return &resolved
}

func ptRoot(t *testing.T, configJSON string) *rootOptions {
	t.Helper()
	dir := t.TempDir()
	if configJSON != "" {
		if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte(configJSON), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return &rootOptions{configDir: dir}
}

func TestA241PreTradeReadsThroughTheSharedConsoleClient(t *testing.T) {
	calendar := &stubScheduleCalendar{response: productionKRCalendar()}
	broker := &preTradeFakeBroker{
		calendar: calendar,
		// 다른 종목 행이 섞여도 요청한 종목 값만 씀.
		quotes: []domain.Quote{{Symbol: "888888", Last: 1}, {Symbol: "999999", Last: 10100}},
		chart:  domain.Chart{Candles: []domain.Candle{{Low: 9900, High: 10100, Close: 10000, Open: 10000}}},
	}
	resolved := ptInstall(t, broker, nil)
	root := ptRoot(t, `{"engine":{"exit_trailing_floor":true}}`)
	reader := newConsolePreTradeReader(root, newConsoleBroker(root))
	reader.now = func() time.Time { return time.Date(2026, 8, 1, 10, 0, 0, 0, time.FixedZone("KST", 9*3600)) }
	view := consolePreTradeView{reader: reader}

	got, err := view.Read(context.Background(), "KR", "999999")
	if err != nil {
		t.Fatal(err)
	}
	if got.Last != 10100 || got.LastErr != "" {
		t.Fatalf("지금가 = %v (%q), want 요청 종목의 10100", got.Last, got.LastErr)
	}
	if len(got.Daily) != 1 || got.DailyErr != "" {
		t.Fatalf("일봉 = %v (%q)", got.Daily, got.DailyErr)
	}
	if got.CalendarDate != "2026-08-01" || got.Regular == nil || got.CalendarErr != "" {
		t.Fatalf("달력 = %q regular=%v err=%q", got.CalendarDate, got.Regular, got.CalendarErr)
	}
	if country, date, _ := calendar.observation(); country != "KR" || date != "2026-08-01" {
		t.Fatalf("달력 요청 = %s %s, want KR 2026-08-01(거래소 현지 날짜)", country, date)
	}
	if !got.TrailingFloor || got.TrailingFloorErr != "" {
		t.Fatalf("추적 하한 토글 = %v (%q), want config 의 true", got.TrailingFloor, got.TrailingFloorErr)
	}
	if got.USDKRW != "" || got.FXErr != "" {
		t.Fatalf("KR 조회가 환율을 읽음: %q %q", got.USDKRW, got.FXErr)
	}
	want := []string{"prices:999999", "candles:999999:1d:", "calendar:KR"}
	if !reflect.DeepEqual(broker.calls, want) {
		t.Fatalf("브로커 호출 = %v, want %v(시세 1 · 일봉 1 · 달력 1)", broker.calls, want)
	}

	if _, err := view.Read(context.Background(), "KR", "999999"); err != nil {
		t.Fatal(err)
	}
	if *resolved != 1 {
		t.Fatalf("계좌 해석 %d 번 — 콘솔 공유 해석기를 거치면 한 번이어야 함", *resolved)
	}
}

func TestA241PreTradeReadsTheExchangeRateForUSOnly(t *testing.T) {
	broker := &preTradeFakeBroker{
		calendar: &stubScheduleCalendar{err: errors.New("fabricated calendar outage")},
		quotes:   []domain.Quote{{Symbol: "ZZTEST", Last: 12.34}},
		rate:     domain.ExchangeRate{RateRaw: "1400.5"},
	}
	ptInstall(t, broker, nil)
	root := ptRoot(t, "")
	got, err := consolePreTradeView{reader: newConsolePreTradeReader(root, newConsoleBroker(root))}.Read(context.Background(), "US", "ZZTEST")
	if err != nil {
		t.Fatal(err)
	}
	if got.USDKRW != "1400.5" {
		t.Fatalf("환율 = %q, want 원문 1400.5", got.USDKRW)
	}
	if got.CalendarErr == "" || got.Regular != nil {
		t.Fatalf("달력 실패가 칸 사유로 남지 않음: err=%q regular=%v", got.CalendarErr, got.Regular)
	}
	if got.Last != 12.34 {
		t.Fatalf("달력 실패가 다른 칸을 지움: last=%v", got.Last)
	}
}

func TestA241PreTradeResolutionFailureIsReturned(t *testing.T) {
	ptInstall(t, nil, errors.New("fabricated credentials missing"))
	root := ptRoot(t, "")
	if _, err := (consolePreTradeView{reader: newConsolePreTradeReader(root, newConsoleBroker(root))}).Read(context.Background(), "KR", "999999"); err == nil {
		t.Fatal("계좌 해석 실패가 오류로 돌아오지 않음")
	}
}

// TestA241PreTradeSeamCarriesOneReadMethod 는 경계를 건너가는 값의 메서드가 Read 하나뿐인지 봄 — 넓은 브로커가 타입 단언으로도 닿지 않음.
func TestA241PreTradeSeamCarriesOneReadMethod(t *testing.T) {
	var seam console.PreTradeReader = consolePreTradeView{reader: newConsolePreTradeReader(&rootOptions{}, newConsoleBroker(&rootOptions{}))}
	typ := reflect.TypeOf(seam)
	if typ.NumMethod() != 1 || typ.Method(0).Name != "Read" {
		t.Fatalf("console.PreTradeReader 값의 메서드 수 = %d, want [Read]", typ.NumMethod())
	}
	if _, ok := seam.(verifylive.Broker); ok {
		t.Fatal("PreTrade seam 이 verifylive.Broker 로 단언됨")
	}
}
