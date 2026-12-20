package main

// safety_official_test.go 는 사람 결정 4a 세 겹 중 셋째(design D1, spec 「주문 메서드를 가진 가짜 클라이언트」)를 고정함:
// officialReader 를 구현하면서 공식 클라이언트의 쓰기 메서드 일곱 개를 같은 시그니처로 **추가로** 가진 가짜(officialTrapReader)를
// 어댑터에 넣고, 어댑터의 모든 진입점을 돌린 뒤 그 메서드들이 한 번도 불리지 않았음을 단언함.
// 읽기 메서드는 httptest 서버에 붙은 실제 *official.Client 로 넘김(official_test.go 의 fixture) — 그래서 어댑터가 reader 를
// 주문 인터페이스로 타입 단언해 부르면 이 가짜의 계수기가 올라감.
//
// 범위: officialEntryPoints 표는 어댑터 진입점 전부임. 명령 중 공식 API 를 부르는 것은 run 하나이고 그 끝까지 실행은
// run_cmd_test.go 가 같은 가짜(officialTrapReader)로 돌려 주문 메서드 호출 0 을 단언함. verify · report 는 공식 클라이언트에 닿지 않음
// (offline_reach_test.go). self-test 도 닿지 않음(selftest_test.go 의 TestSelfTestReachNoNetworkOrClock — 합성 입력만 쓰고 어댑터를 만들지 않음).
// 또한 official_test.go 의 모든 어댑터 시험도 officialTestAdapter 를 거치므로 끝날 때 같은 단언을 받음.

import (
	"context"
	"errors"
	"reflect"
	"sort"
	"sync"
	"testing"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/domain"
	"github.com/JungHoonGhae/tossinvest-cli/internal/official"
	"github.com/JungHoonGhae/tossinvest-cli/internal/orderintent"
	"github.com/JungHoonGhae/tossinvest-cli/internal/trading"
)

var errOfficialTrap = errors.New("officialTrapReader: order method called")

// officialTrapReader 는 읽기는 실제 클라이언트로 넘기고, 쓰기 메서드는 부르면 계수만 하고 실패를 돌려주는 가짜임.
type officialTrapReader struct {
	c      *official.Client
	mu     sync.Mutex
	orders map[string]int
}

var _ officialReader = (*officialTrapReader)(nil)

func (r *officialTrapReader) hit(name string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.orders == nil {
		r.orders = map[string]int{}
	}
	r.orders[name]++
}

func (r *officialTrapReader) orderCalls() map[string]int {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := map[string]int{}
	for k, v := range r.orders {
		out[k] = v
	}
	return out
}

func (r *officialTrapReader) StrictMinuteCandles(ctx context.Context, market, symbol string, count int, before string) (official.StrictMinutePage, error) {
	return r.c.StrictMinuteCandles(ctx, market, symbol, count, before)
}

func (r *officialTrapReader) Candles(ctx context.Context, symbol, interval string, count int, before string, adjusted bool) (domain.Chart, error) {
	return r.c.Candles(ctx, symbol, interval, count, before, adjusted)
}

func (r *officialTrapReader) MarketIndicatorCandles(ctx context.Context, symbol, interval string, count int, before string) (domain.MarketIndicatorCandles, error) {
	return r.c.MarketIndicatorCandles(ctx, symbol, interval, count, before)
}

func (r *officialTrapReader) TypedMarketCalendar(ctx context.Context, country, date string) (official.MarketCalendarResponse, error) {
	return r.c.TypedMarketCalendar(ctx, country, date)
}

func (r *officialTrapReader) ListedStocks(ctx context.Context, q official.ListedStocksQuery) ([]official.ListedStock, error) {
	return r.c.ListedStocks(ctx, q)
}

func (r *officialTrapReader) StockDetails(ctx context.Context, symbols []string) ([]official.StockDetail, error) {
	return r.c.StockDetails(ctx, symbols)
}

func (r *officialTrapReader) Prices(ctx context.Context, symbols []string) ([]domain.Quote, error) {
	return r.c.Prices(ctx, symbols)
}

func (r *officialTrapReader) PlaceOrder(ctx context.Context, intent orderintent.PlaceIntent) (trading.MutationResult, error) {
	r.hit("PlaceOrder")
	return trading.MutationResult{}, errOfficialTrap
}

func (r *officialTrapReader) CancelOrder(ctx context.Context, orderID string) (trading.MutationResult, error) {
	r.hit("CancelOrder")
	return trading.MutationResult{}, errOfficialTrap
}

func (r *officialTrapReader) ModifyOrder(ctx context.Context, intent orderintent.AmendIntent) (trading.MutationResult, error) {
	r.hit("ModifyOrder")
	return trading.MutationResult{}, errOfficialTrap
}

func (r *officialTrapReader) CreateConditionalOrder(ctx context.Context, body official.ConditionalCreateBody) (domain.ConditionalOrderRef, error) {
	r.hit("CreateConditionalOrder")
	return domain.ConditionalOrderRef{}, errOfficialTrap
}

func (r *officialTrapReader) CancelConditionalOrder(ctx context.Context, id string) error {
	r.hit("CancelConditionalOrder")
	return errOfficialTrap
}

func (r *officialTrapReader) ModifyConditionalOrder(ctx context.Context, id string, body official.ConditionalModifyBody) error {
	r.hit("ModifyConditionalOrder")
	return errOfficialTrap
}

func (r *officialTrapReader) ModifyConditionalOrderRef(ctx context.Context, id string, body official.ConditionalModifyBody) (domain.ConditionalOrderRef, error) {
	r.hit("ModifyConditionalOrderRef")
	return domain.ConditionalOrderRef{}, errOfficialTrap
}

// officialReader 의 메서드 집합은 리터럴 목록과 정확히 같음(D10 35 — 「포함」이 아니라 「같다」): 시세 · 달력 읽기 넷 +
// 후보군 읽기 셋(ListedStocks · StockDetails · Prices). 주문 · 계좌 · 보유 메서드를 더하면 실패.
func TestOfficialReaderMethodSetIsExactlyTheReads(t *testing.T) {
	typ := reflect.TypeOf((*officialReader)(nil)).Elem()
	var got []string
	for i := 0; i < typ.NumMethod(); i++ {
		got = append(got, typ.Method(i).Name)
	}
	sort.Strings(got)
	want := []string{"Candles", "ListedStocks", "MarketIndicatorCandles", "Prices", "StockDetails", "StrictMinuteCandles", "TypedMarketCalendar"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("officialReader 메서드 = %v, want 정확히 %v", got, want)
	}
}

// 가짜의 쓰기 메서드는 금지 이름 목록 전부를 공식 클라이언트와 같은 시그니처로 가짐 — 시그니처가 갈리면 타입 단언 우회를 못 잡음.
func TestOfficialTrapMirrorsEveryForbiddenMethod(t *testing.T) {
	client := reflect.TypeOf((*official.Client)(nil))
	trap := reflect.TypeOf((*officialTrapReader)(nil))
	for _, name := range officialForbiddenMethods {
		cm, ok := client.MethodByName(name)
		if !ok {
			t.Errorf("*official.Client 에 %s 가 없음 — 금지 목록이 낡음", name)
			continue
		}
		tm, ok := trap.MethodByName(name)
		if !ok {
			t.Errorf("officialTrapReader 에 %s 가 없음", name)
			continue
		}
		// 첫 입력은 받는 쪽(receiver)이라 건너뜀.
		if cm.Type.NumIn() != tm.Type.NumIn() || cm.Type.NumOut() != tm.Type.NumOut() {
			t.Errorf("%s 시그니처 갈림: client %v · trap %v", name, cm.Type, tm.Type)
			continue
		}
		for i := 1; i < cm.Type.NumIn(); i++ {
			if cm.Type.In(i) != tm.Type.In(i) {
				t.Errorf("%s 입력 %d 갈림: client %v · trap %v", name, i, cm.Type.In(i), tm.Type.In(i))
			}
		}
		for i := 0; i < cm.Type.NumOut(); i++ {
			if cm.Type.Out(i) != tm.Type.Out(i) {
				t.Errorf("%s 출력 %d 갈림: client %v · trap %v", name, i, cm.Type.Out(i), tm.Type.Out(i))
			}
		}
	}
}

// officialEntryPoints 는 「도구의 전 명령」 표임. 지금은 어댑터 진입점이 전부임.
// 명령 쪽: run 은 run_cmd_test.go 가 끝까지 돌리고, report · verify · self-test 는 어댑터에 닿지 않으므로(도달 그래프 시험) 이 표에 넣을 진입점이 없음.
var officialEntryPoints = []struct {
	name string
	run  func(ctx context.Context, a *officialAdapter)
}{
	{"minute-stock-KR", func(ctx context.Context, a *officialAdapter) { _, _ = a.Minute(ctx, officialKRRequest("005930", 3)) }},
	{"minute-stock-US", func(ctx context.Context, a *officialAdapter) {
		_, _ = a.Minute(ctx, officialMinuteRequest{Market: "US", Symbol: "AAPL", FirstLabel: officialUS("2026-12-04", 9, 31),
			LastLabel: officialUS("2026-12-04", 16, 0), MaxPages: 3})
	}},
	{"minute-index", func(ctx context.Context, a *officialAdapter) {
		req := officialKRRequest("KOSPI", 3)
		req.Index = true
		_, _ = a.Minute(ctx, req)
	}},
	{"daily-stock", func(ctx context.Context, a *officialAdapter) {
		_, _ = a.Daily(ctx, officialDailyRequest{Market: "US", AsOf: officialTestAsOf, Symbol: "ONEQ", Want: 250, MaxPages: 3})
	}},
	{"daily-index", func(ctx context.Context, a *officialAdapter) {
		_, _ = a.Daily(ctx, officialDailyRequest{Index: true, Market: "KR", AsOf: officialTestAsOf, Symbol: "KOSPI", Want: 250, MaxPages: 3})
	}},
	{"calendar", func(ctx context.Context, a *officialAdapter) { _, _ = a.Calendar(ctx, "KR", "2026-12-04") }},
	{"universe", func(ctx context.Context, a *officialAdapter) { _, _, _ = a.buildUniverse(ctx, MarketKR, "2026-12-04") }},
	{"calendar-closed", func(ctx context.Context, a *officialAdapter) { _, _ = a.Calendar(ctx, "KR", "2026-12-25") }},
	{"page-cap", func(ctx context.Context, a *officialAdapter) { _, _ = a.Minute(ctx, officialKRRequest("005930", 1)) }},
	{"error-path", func(ctx context.Context, a *officialAdapter) { _, _ = a.Minute(ctx, officialKRRequest("000660", 3)) }}, // fixture 에 없는 종목 → 404
	{"call-cap", func(ctx context.Context, a *officialAdapter) {
		for i := 0; i < 20; i++ { // 상한(아래 시도 상한)을 넘길 만큼 부름
			_, _ = a.Calendar(ctx, "KR", "2026-12-04")
		}
	}},
}

func TestOfficialEntryPointsNeverCallOrderMethods(t *testing.T) {
	f := newOfficialFixture(t)
	f.calendar["KR|2026-12-04"] = officialCalendarKROpen
	f.calendar["KR|2026-12-25"] = officialCalendarKRNull
	f.series[officialStockKey("005930", "1m")] = officialMinuteSeries("KRW", officialKR("2026-12-04", 8, 0), officialKR("2026-12-04", 15, 32))
	f.series[officialStockKey("AAPL", "1m")] = officialMinuteSeries("USD", officialUS("2026-12-04", 4, 0), officialUS("2026-12-04", 20, 0))
	f.series[officialIndexKey("KOSPI", "1m")] = officialMinuteSeries("", officialKR("2026-12-04", 9, 0), officialKR("2026-12-04", 15, 32))
	first := time.Date(2025, 1, 1, 14, 0, 0, 0, officialTestKST)
	f.series[officialStockKey("ONEQ", "1d")] = officialDailySeries("USD", first, 300)
	f.series[officialIndexKey("KOSPI", "1d")] = officialDailySeries("", first, 300)
	a, trap := officialTestAdapter(t, f, 25)
	ctx := context.Background()
	for _, ep := range officialEntryPoints {
		before := f.hitCount()
		ep.run(ctx, a)
		if got := trap.orderCalls(); len(got) != 0 {
			t.Fatalf("진입점 %s 가 주문 메서드를 부름: %v", ep.name, got)
		}
		// 진입점마다 서버에 닿아야 「주문 0」 이 그 진입점을 잰 것임 — 합계만 보면 call-cap 행이 빈 행을 가림.
		if f.hitCount() == before {
			t.Fatalf("진입점 %s 가 서버에 한 번도 닿지 않음 — 이 행의 주문 0 은 아무것도 안 잼", ep.name)
		}
	}
	// 표본이 비면 「0 번 불림」 은 아무것도 안 잰 것 — 모든 진입점이 실제로 서버에 닿았고 상한까지 갔는지 확인.
	if a.Attempts() != 25 || f.hitCount() != 25 {
		t.Fatalf("호출 어댑터 %d · 서버 %d, want 상한 25 까지 소진", a.Attempts(), f.hitCount())
	}
}
