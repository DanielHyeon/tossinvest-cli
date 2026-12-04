package engine_test

// a225 — 브로커가 확정 거절한 보호 손절은 주기 끝에 매도가능을 한 번 읽고 다음 주기에 그 수량을 넘지 않게 다시 냄(design 시험 1~13).
// 흉내 브로커: 매도가능(limit)을 넘는 매도는 422 insufficient-sellable-quantity 확정 거절(FAILED_CONFIRMED · dispatch_rejected_by_broker —
// execgw 탐침 TestA225EvidenceInsufficientSellableIsADefinitiveGenericRejection 이 고정한 분류), 넘지 않으면 기본 가짜 제출자가 접수.
// 판독기는 가짜(부를 때마다 셈) — 실계좌 · 실 API 호출 0.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/app/engine"
	"github.com/JungHoonGhae/tossinvest-cli/internal/costs"
	"github.com/JungHoonGhae/tossinvest-cli/internal/domain"
	"github.com/JungHoonGhae/tossinvest-cli/internal/execgw"
	"github.com/JungHoonGhae/tossinvest-cli/internal/exitpolicy"
	"github.com/JungHoonGhae/tossinvest-cli/internal/journal"
	"github.com/JungHoonGhae/tossinvest-cli/internal/obs"
)

// --- 고정물 ---------------------------------------------------------------------

// a225Reader 는 가짜 매도가능 판독기임. block 이면 ctx 가 끝날 때까지(최대 8 초 — 기본 재시도 예산) 막힘 — 판독 시한(M19)을 잼.
// advance 는 판독 도중 흐른 시간을 흉내 냄(신선도 기준 — M20).
type a225Reader struct {
	h       *exitHarness
	calls   []string
	value   float64
	values  map[string]float64
	err     error
	block   bool
	panics  bool
	advance time.Duration
}

func (r *a225Reader) SellableQuantity(ctx context.Context, symbol string) (domain.SellableQuantity, error) {
	r.calls = append(r.calls, symbol)
	if r.panics {
		panic("a225: the sellable reader panicked")
	}
	if r.block {
		select {
		case <-ctx.Done():
			return domain.SellableQuantity{}, ctx.Err()
		case <-time.After(8 * time.Second):
			return domain.SellableQuantity{}, errors.New("a225: the read was never cut by its deadline")
		}
	}
	if r.advance > 0 {
		r.h.clk.Advance(r.advance)
	}
	if r.err != nil {
		return domain.SellableQuantity{}, r.err
	}
	v := r.value
	if got, ok := r.values[symbol]; ok {
		v = got
	}
	return domain.SellableQuantity{Symbol: symbol, Quantity: v, FetchedAt: r.h.clk.Now()}, nil
}

// a225CapBroker 는 종목별 브로커 매도가능(limit)을 흉내 냄 — 넘는 매도는 확정 거절, reason 이 있으면 그 사유로 거절(반대 미체결 등).
type a225CapBroker struct {
	*fakeSubmitter
	h           *exitHarness
	t           *testing.T
	limit       float64
	limits      map[string]float64
	reason      map[string]execgw.ReasonCode
	rejected    int
	afterReject func(symbol string)
}

func (b *a225CapBroker) Place(ctx context.Context, req execgw.PlaceRequest) (execgw.Outcome, error) {
	limit := b.limit
	if v, ok := b.limits[req.Intent.Symbol]; ok {
		limit = v
	}
	reason, forced := b.reason[req.Intent.Symbol]
	if !forced && (req.Intent.Side != "sell" || req.Intent.Quantity <= limit) {
		return b.fakeSubmitter.Place(ctx, req)
	}
	if !forced {
		reason = execgw.ReasonCode(journal.ReasonDispatchRejected)
	}
	b.places = append(b.places, req)
	b.rejected++
	b.h.ids++
	attemptID := fmt.Sprintf("a-a225-cap-rej-%d", b.h.ids)
	attempt, err := b.h.journal.Prepare(ctx, journal.PrepareRequest{
		Intent: journal.Intent{
			ID: req.IntentID, Market: "kr", TradingDay: "2026-03-30", AccountRef: exitAccount,
			Symbol: req.Intent.Symbol, Side: "SELL", OrderType: "LIMIT", TimeInForce: "DAY",
			Quantity: decimalText(req.Intent.Quantity), Price: decimalText(req.Intent.Price), Currency: "KRW",
			Source: "engine", Fingerprint: "fp-" + attemptID,
		},
		Kind: journal.KindPlace, AttemptID: attemptID, AccountRef: exitAccount,
	})
	if err != nil {
		b.t.Fatalf("Prepare: %v", err)
	}
	const detail = `official: API error 422: {"error":{"code":"insufficient-sellable-quantity","message":"주문수량이 일반매도가능수량을 초과하였습니다"}}`
	if err := attempt.MarkDispatchStarted(ctx); err != nil {
		b.t.Fatal(err)
	}
	if err := attempt.Settle(ctx, journal.StateFailedConfirmed, string(reason), detail); err != nil {
		b.t.Fatal(err)
	}
	if b.afterReject != nil {
		b.afterReject(req.Intent.Symbol)
	}
	return execgw.Outcome{IntentID: req.IntentID, AttemptID: attemptID, State: journal.StateFailedConfirmed,
		Reason: reason, Detail: detail}, nil
}

// a225Pager 는 빈 OPEN 목록 판독기임 — a197 단계의 판독 횟수를 셈.
type a225Pager struct{ calls int }

func (p *a225Pager) OrdersPageRaw(context.Context, execgw.OrderQuery, string) (execgw.OrderPage, error) {
	p.calls++
	return execgw.OrderPage{}, nil
}

type a225Fixture struct {
	*exitHarness
	broker *a225CapBroker
	reader *a225Reader
	sink   *a129Sink
}

// a225Setup 은 흉내 브로커(기본 매도가능 6) · 판독기(nil 이면 달지 않음) · 전용 로거(withLog)를 꽂은 하네스임.
func a225Setup(t *testing.T, reader *a225Reader, withLog bool, mutate func(*engine.ExitObserverOptions)) *a225Fixture {
	t.Helper()
	f := &a225Fixture{reader: reader, sink: &a129Sink{}}
	f.exitHarness = newExitHarness(t, func(o *engine.ExitObserverOptions) {
		f.broker = &a225CapBroker{fakeSubmitter: o.Submit.(*fakeSubmitter), t: t, limit: 6}
		o.Submit = f.broker
		if reader != nil {
			o.Sellable = reader
		}
		if withLog {
			o.ExitOrderLog = obs.NewLogger(obs.LogOptions{Writer: f.sink, JSON: true, Clock: o.Clock})
		}
		if mutate != nil {
			mutate(o)
		}
	})
	f.broker.h = f.exitHarness
	if reader != nil {
		reader.h = f.exitHarness
	}
	return f
}

// open 은 종목마다 보유 10 · 보호선 68000 포지션을 열고 첫 주기(시세 70100)를 돌림.
func (f *a225Fixture) open(symbols ...string) []journal.Position {
	f.t.Helper()
	var out []journal.Position
	for _, s := range symbols {
		out = append(out, f.entry(s, "10", "70000", "68000", "70000"))
	}
	f.clk.Advance(time.Second)
	for _, s := range symbols {
		f.quote(s, 70100)
	}
	if c := f.observe(); c.Err != nil {
		f.t.Fatalf("opening cycle: %v", c.Err)
	}
	return out
}

// cycle 은 시계를 advance 만큼 옮기고 시세를 넣어 한 주기를 돌린 뒤, 그 주기의 제출을 「종목 sell xN」 으로 돌려줌.
func (f *a225Fixture) cycle(advance time.Duration, quotes map[string]float64) []string {
	f.t.Helper()
	before := len(f.broker.places)
	f.clk.Advance(advance)
	for s, p := range quotes {
		f.quote(s, p)
	}
	c := f.observe()
	placed := a225Placed(f.broker.places[before:])
	reads := 0
	if f.reader != nil {
		reads = len(f.reader.calls)
	}
	f.t.Logf("cycle placed=%v rejected_total=%d reads_total=%d err=%v", placed, f.broker.rejected, reads, c.Err)
	return placed
}

// lines 는 전용 로거의 a225 줄을 stage 별로 셈 — 모두 warn · exit.proposal_capped · normal 이어야 함(D7, 새 critical 0).
func (f *a225Fixture) lines(stage string) int {
	f.t.Helper()
	n := 0
	for _, raw := range strings.Split(strings.TrimSpace(f.sink.String()), "\n") {
		if raw == "" {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(raw), &m); err != nil {
			f.t.Fatalf("log line %q: %v", raw, err)
		}
		st, _ := m["stage"].(string)
		if !strings.HasPrefix(st, "a225_") {
			continue
		}
		if m["event"] != string(obs.EventExitProposalCapped) || m["level"] != "WARN" || m["severity"] == string(obs.SeverityCritical) {
			f.t.Errorf("a225 line %q: want a warn exit.proposal_capped line of normal grade", raw)
		}
		if st == stage {
			n++
		}
	}
	return n
}

// cappedOrderLines 는 a129 주문 줄(stage 없음) 중 수량이 quantity 이고 capped=true 인 줄을 셈.
func (f *a225Fixture) cappedOrderLines(quantity string) int {
	f.t.Helper()
	n := 0
	for _, raw := range strings.Split(strings.TrimSpace(f.sink.String()), "\n") {
		var m map[string]any
		if raw == "" || json.Unmarshal([]byte(raw), &m) != nil || m["stage"] != nil {
			continue
		}
		if fmt.Sprint(m[obs.FieldQuantity]) == quantity && m["capped"] == true {
			n++
		}
	}
	return n
}

func a225Want(t *testing.T, what string, got []string, want ...string) {
	t.Helper()
	if strings.Join(got, ";") != strings.Join(want, ";") {
		t.Fatalf("%s placed = %v, want %v", what, got, want)
	}
}

const a225Sym = "005930"

var (
	a225Below = map[string]float64{a225Sym: 67900}
	a225Above = map[string]float64{a225Sym: 70100}
)

// --- 시험 1 · 정상 경로 ---------------------------------------------------------------

// 시험 1(RED · evidence H1 을 뒤집음): 편입 포지션(보유 10)에 앱 매도 4 가 작업 중(브로커 매도가능 6) — c1 sell x10 거절 → 주기 끝 판독 1 →
// c2 sell x6 접수 · 상한 warn 1. a197 토글 · 판독기를 달아도 a197 판독 0(열 조건이 다름).
func TestA225AStopRefusedOverAnAppSellGoesOutWithinSellableNextCycle(t *testing.T) {
	reader := &a225Reader{value: 6}
	pager := &a225Pager{}
	f := a225Setup(t, reader, true, func(o *engine.ExitObserverOptions) {
		o.ExternalBuyCancel = true
		o.OpenOrders = pager
	})
	p := a217Adopt(t, f.exitHarness, exitpolicy.CommonLadderBalanced)
	f.clk.Advance(time.Second)
	f.quote(a217Symbol, 10120)
	if c := f.observe(); c.Err != nil || c.Opened != 1 {
		t.Fatalf("opening cycle: opened=%d err=%v", c.Opened, c.Err)
	}
	a225Want(t, "c1", f.cycle(5*time.Second, map[string]float64{a217Symbol: 9390}), a217Symbol+" sell x10")
	if len(reader.calls) != 1 { // 양성 대조: 확정 거절 뒤에는 판독이 일어남
		t.Fatalf("reads after the refused stop = %d, want 1", len(reader.calls))
	}
	a225Want(t, "c2", f.cycle(5*time.Second, map[string]float64{a217Symbol: 9380}), a217Symbol+" sell x6")
	if st := f.state(p.ID); st.PendingAction == "" {
		t.Fatal("the capped stop was not accepted and armed")
	}
	if got := f.lines("a225_sellable_cap"); got != 1 {
		t.Fatalf("cap warn lines = %d, want 1", got)
	}
	if got := f.cappedOrderLines("6"); got != 1 { // Manager Q1: 상한이 걸린 제출은 a129 주문 줄에 capped=true
		t.Fatalf("a129 order lines for the capped 6-share stop marked capped = %d, want 1", got)
	}
	if pager.calls != 0 || len(f.broker.cancels) != 0 {
		t.Fatalf("a197 reads = %d cancels = %d, want 0 and 0", pager.calls, len(f.broker.cancels))
	}
	if len(reader.calls) != 1 {
		t.Fatalf("reads = %d, want exactly the one read after the refusal", len(reader.calls))
	}
}

// 시험 1 짝(정상 경로): 거절 없는 손절은 판독 0 · 제출 바이트 그대로(첫 제출 앞 브로커 조회 0).
func TestA225AStopThatIsAcceptedReadsNothing(t *testing.T) {
	reader := &a225Reader{value: 6}
	f := a225Setup(t, reader, true, nil)
	f.broker.limit = 10
	f.open(a225Sym)
	a225Want(t, "c1", f.cycle(5*time.Second, a225Below), a225Sym+" sell x10")
	f.cycle(5*time.Second, a225Below)
	f.cycle(5*time.Second, a225Below)
	if len(reader.calls) != 0 || f.lines("a225_sellable_cap")+f.lines("a225_sellable_read_failed")+f.lines("a225_sellable_expired") != 0 {
		t.Fatalf("reads = %d lines = %q, want no read and no a225 line on the normal path", len(reader.calls), f.sink.String())
	}
}

// --- 시험 2 · 2b · 2c: 상한 규칙(D4 · D5) -------------------------------------------------

func TestA225TheCapOnlyLowersAndNeverZeroes(t *testing.T) {
	for name, tc := range map[string]struct {
		sellable float64
		want     string
	}{
		"zero (2)":                {0, "x10"},
		"below one share (2)":     {0.5, "x10"},
		"negative (2)":            {-3, "x10"},
		"fraction floors (2b)":    {5.5, "x5"},
		"equal to judged (2c)":    {10, "x10"},
		"above judged (2c)":       {15, "x10"},
		"one share is a cap (2)":  {1, "x1"},
		"nine floors to nine (2)": {9.99, "x9"},
	} {
		t.Run(name, func(t *testing.T) {
			reader := &a225Reader{value: tc.sellable}
			f := a225Setup(t, reader, true, nil)
			f.open(a225Sym)
			a225Want(t, "c1", f.cycle(5*time.Second, a225Below), a225Sym+" sell x10")
			a225Want(t, "c2", f.cycle(5*time.Second, a225Below), a225Sym+" sell "+tc.want)
			if len(reader.calls) < 1 {
				t.Fatalf("no read after the refusal — this case measures nothing")
			}
		})
	}
}

// --- 시험 3: 판독 실패 · 시한 -----------------------------------------------------------

func TestA225AFailedReadLeavesTheNextStopWhole(t *testing.T) {
	reader := &a225Reader{err: errors.New("a225: broker unavailable")}
	f := a225Setup(t, reader, true, nil)
	f.open(a225Sym)
	a225Want(t, "c1", f.cycle(5*time.Second, a225Below), a225Sym+" sell x10")
	a225Want(t, "c2", f.cycle(5*time.Second, a225Below), a225Sym+" sell x10")
	if len(reader.calls) != 1 || f.lines("a225_sellable_read_failed") != 1 {
		t.Fatalf("reads = %d read-failed lines = %d, want 1 and 1", len(reader.calls), f.lines("a225_sellable_read_failed"))
	}
}

// 시험 3(r2 P2-A · M19): ctx 가 끝날 때까지 막히는 판독기 — 그 주기는 1.5 초 남짓에 끝나야 함(시한이 없으면 8 초 뒤에야 끝남 — 상한 3.5 초는 부하 여유).
func TestA225TheReadIsCutWithinItsDeadline(t *testing.T) {
	reader := &a225Reader{block: true}
	f := a225Setup(t, reader, true, nil)
	f.open(a225Sym)
	start := time.Now()
	a225Want(t, "c1", f.cycle(5*time.Second, a225Below), a225Sym+" sell x10")
	if elapsed := time.Since(start); elapsed > 3500*time.Millisecond {
		t.Fatalf("the cycle with a blocked sellable read took %s, want it cut at the 1.5 s deadline", elapsed)
	}
	if len(reader.calls) != 1 || f.lines("a225_sellable_read_failed") != 1 {
		t.Fatalf("reads = %d read-failed lines = %d, want 1 and 1", len(reader.calls), f.lines("a225_sellable_read_failed"))
	}
	a225Want(t, "c2", f.cycle(5*time.Second, a225Below), a225Sym+" sell x10")
}

// --- 시험 4: 낡음 · 판독 전 닫힘 -----------------------------------------------------------

// 4a(M22): 판독한 주기의 바로 다음 주기에 제출이 없으면 기억은 그 주기 끝에 만료(warn 1) — 그다음 주기 손절은 판정 수량.
func TestA225AMemoryNotUsedInTheNextCycleExpires(t *testing.T) {
	reader := &a225Reader{value: 6}
	f := a225Setup(t, reader, true, nil)
	f.open(a225Sym)
	a225Want(t, "c1", f.cycle(5*time.Second, a225Below), a225Sym+" sell x10")
	a225Want(t, "c2 (above the line)", f.cycle(5*time.Second, a225Above))
	if got := f.lines("a225_sellable_expired"); got != 1 {
		t.Fatalf("expired lines = %d, want 1", got)
	}
	a225Want(t, "c3", f.cycle(0, a225Below), a225Sym+" sell x10")
}

// 4b(M7): 다음 주기라도 판독 요청 뒤 10 초가 지났으면 쓰지 않음(warn 1).
func TestA225AMemoryOlderThanTenSecondsIsNotUsed(t *testing.T) {
	reader := &a225Reader{value: 6}
	f := a225Setup(t, reader, true, nil)
	f.open(a225Sym)
	a225Want(t, "c1", f.cycle(5*time.Second, a225Below), a225Sym+" sell x10")
	a225Want(t, "c2", f.cycle(10*time.Second+time.Millisecond, a225Below), a225Sym+" sell x10")
	if got := f.lines("a225_sellable_expired"); got != 1 {
		t.Fatalf("expired lines = %d, want 1", got)
	}
	// 경계: 정확히 10 초는 유효(「10 초 이내」).
	g := a225Setup(t, &a225Reader{value: 6}, true, nil)
	g.open(a225Sym)
	g.cycle(5*time.Second, a225Below)
	a225Want(t, "boundary c2", g.cycle(10*time.Second, a225Below), a225Sym+" sell x6")
}

// 4d(M20): 신선도 기준은 판독 요청 시작 — 판독이 2 초 걸렸어도 요청 뒤 11 초면 쓰지 않음(완료 · FetchedAt 기준이면 9 초라 쓰게 됨).
func TestA225FreshnessIsMeasuredFromTheReadRequest(t *testing.T) {
	reader := &a225Reader{value: 6, advance: 2 * time.Second}
	f := a225Setup(t, reader, true, nil)
	f.open(a225Sym)
	a225Want(t, "c1", f.cycle(5*time.Second, a225Below), a225Sym+" sell x10")
	a225Want(t, "c2", f.cycle(9*time.Second, a225Below), a225Sym+" sell x10")
}

// 4c(M11): 판독 차례 전에 포지션이 닫히면(앱 매도 체결 · 엔진 밖 감소 보정) 판독 0 · 상한 0.
func TestA225APositionClosedBeforeItsTurnIsNotRead(t *testing.T) {
	reader := &a225Reader{value: 6}
	f := a225Setup(t, reader, true, nil)
	f.open(a225Sym)
	f.broker.afterReject = func(symbol string) {
		ctx := context.Background()
		watermark, err := f.journal.FillWatermark(ctx, symbol)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.journal.ApplyPositionAdjustment(ctx, journal.AdjustmentRequest{
			AccountRef: exitAccount, Market: "kr", Symbol: symbol, Kind: "EXTERNAL",
			ExpectedPrevQuantity: "10", ExpectedFillWatermark: watermark, NewQuantity: "0", NewAvgPrice: "0",
			BrokerAsOf: f.clk.Now().Format(time.RFC3339), Evidence: "a225 synthetic: the app sell filled between refusal and cycle end",
		}); err != nil {
			t.Fatalf("ApplyPositionAdjustment: %v", err)
		}
	}
	a225Want(t, "c1", f.cycle(5*time.Second, a225Below), a225Sym+" sell x10")
	if len(reader.calls) != 0 {
		t.Fatalf("reads = %d, want none for a position closed before its turn", len(reader.calls))
	}
}

// --- 시험 5: 열 조건 밖(통합) --------------------------------------------------------------

func TestA225RefusalsOutsideTheOpenConditionReadNothing(t *testing.T) {
	for name, mutate := range map[string]func(f *a225Fixture){
		"opposite pending": func(f *a225Fixture) {
			f.broker.reason = map[string]execgw.ReasonCode{a225Sym: execgw.ReasonOppositePendingOrder}
		},
		"broker auth refusal": func(f *a225Fixture) {
			f.broker.reason = map[string]execgw.ReasonCode{a225Sym: execgw.ReasonBrokerAuthRejected}
		},
		"in doubt": func(f *a225Fixture) {
			f.broker.limit = 100
			f.broker.placeOutcome = &execgw.Outcome{State: journal.StateInDoubt}
		},
		"not dispatched": func(f *a225Fixture) {
			f.broker.limit = 100
			f.broker.placeOutcome = &execgw.Outcome{State: journal.StateNotDispatched, Reason: execgw.ReasonCode(journal.ReasonDispatchRejected)}
		},
	} {
		t.Run(name, func(t *testing.T) {
			reader := &a225Reader{value: 6}
			f := a225Setup(t, reader, true, nil)
			f.open(a225Sym)
			mutate(f)
			// 손절이 실제로 나갔음을 단언 — 하네스가 바뀌어 제출이 없어지면 「판독 0」 이 공허하게 참이 됨(gstack P3-D).
			a225Want(t, "c1", f.cycle(5*time.Second, a225Below), a225Sym+" sell x10")
			f.cycle(5*time.Second, a225Below)
			if len(reader.calls) != 0 {
				t.Fatalf("reads = %d, want none outside the open condition", len(reader.calls))
			}
		})
	}
}

// --- 시험 7: 차례 · a197 · 재도달 ------------------------------------------------------------

// 7(M12 · M15): 두 포지션이 같은 주기에 거절 — 그 주기 판독 1, 다음 주기 다른 포지션 판독 1.
func TestA225OneReadPerCycleAcrossRefusedPositions(t *testing.T) {
	reader := &a225Reader{value: 6}
	f := a225Setup(t, reader, true, nil)
	f.open(a225Sym, "000660")
	both := map[string]float64{a225Sym: 67900, "000660": 67900}
	f.cycle(5*time.Second, both)
	if len(reader.calls) != 1 {
		t.Fatalf("reads after two refusals = %d, want one per cycle", len(reader.calls))
	}
	f.cycle(5*time.Second, both)
	if len(reader.calls) != 2 || reader.calls[0] == reader.calls[1] {
		t.Fatalf("reads = %v, want the other position read in the next cycle", reader.calls)
	}
}

// 7a-2(변이 N2): 대기열 순서가 아니라 가장 오래 안 읽은 포지션(한 번도 안 읽음이 맨 앞)을 먼저 읽음.
// c1 첫째 판독 · c2 둘째 판독(첫째는 간격 안) 뒤 c3 에는 첫째 · 둘째가 간격을 넘었어도 아직 안 읽은 셋째를 읽어야 함 — 대기열 첫 항목(첫째)이 아님.
func TestA225TheLongestUnreadPositionIsReadFirst(t *testing.T) {
	syms := []string{a225Sym, "000660", "035420"}
	reader := &a225Reader{value: 6}
	f := a225Setup(t, reader, true, nil)
	f.open(syms...)
	// 매도가능 상한 6 주도 거절되게 함 — 세 포지션이 매 주기 다시 대기열에 들어옴.
	f.broker.limits = map[string]float64{syms[0]: 5, syms[1]: 5, syms[2]: 5}
	below := map[string]float64{syms[0]: 67900, syms[1]: 67900, syms[2]: 67900}
	f.cycle(5*time.Second, below)  // 판독 1: 대기열 첫 항목(모두 안 읽음)
	f.cycle(5*time.Second, below)  // 판독 2: 첫째는 5 초 간격 안 — 안 읽은 다음 항목
	f.cycle(10*time.Second, below) // 판독 3: 셋 다 간격 밖 — 한 번도 안 읽은 하나
	if len(reader.calls) != 3 {
		t.Fatalf("reads = %v, want one per cycle", reader.calls)
	}
	seen := map[string]bool{reader.calls[0]: true, reader.calls[1]: true}
	if len(seen) != 2 || seen[reader.calls[2]] {
		t.Fatalf("reads = %v, want the never-read position third, not the queue head", reader.calls)
	}
}

// 7b(M14 · r2 P3-5): a197 이 판독한 주기엔 a225 판독 0 이고 대기열이 남아 다음 주기 끝에 판독 1.
func TestA225AnA197ReadCycleDefersTheSellableRead(t *testing.T) {
	reader := &a225Reader{value: 6}
	pager := &a225Pager{}
	f := a225Setup(t, reader, true, func(o *engine.ExitObserverOptions) {
		o.ExternalBuyCancel = true
		o.OpenOrders = pager
	})
	f.open(a225Sym, "000660")
	f.broker.reason = map[string]execgw.ReasonCode{"000660": execgw.ReasonOppositePendingOrder}
	f.cycle(5*time.Second, map[string]float64{a225Sym: 67900, "000660": 67900})
	if pager.calls == 0 || len(reader.calls) != 0 {
		t.Fatalf("a197 reads = %d a225 reads = %d, want a197 to read and a225 to wait", pager.calls, len(reader.calls))
	}
	f.cycle(5*time.Second, map[string]float64{a225Sym: 67890, "000660": 70100})
	if len(reader.calls) != 1 || reader.calls[0] != a225Sym {
		t.Fatalf("a225 reads = %v, want the deferred read of %s in the next cycle", reader.calls, a225Sym)
	}
}

// 7c(M24 · M13): 판독 전에 그 포지션이 submit 에 다시 닿아 접수되면 대기열 항목이 지워짐 — 다음 판독 0.
// 재판독 간격(10 초) 안이면 다시 거절돼도 판독 0.
func TestA225AResubmissionBeforeTheReadClearsTheQueue(t *testing.T) {
	reader := &a225Reader{value: 6}
	f := a225Setup(t, reader, true, nil)
	f.open(a225Sym)
	a225Want(t, "c1", f.cycle(5*time.Second, a225Below), a225Sym+" sell x10") // 판독 1(T)
	f.broker.limit = 5
	a225Want(t, "c2", f.cycle(5*time.Second, a225Below), a225Sym+" sell x6") // 상한 x6 도 거절 → 다시 대기열, 간격 5 초 — 판독 0
	if len(reader.calls) != 1 {
		t.Fatalf("reads after c2 = %d, want 1 (the re-read gap is 10 s)", len(reader.calls))
	}
	f.broker.limit = 10
	a225Want(t, "c3", f.cycle(5*time.Second, a225Below), a225Sym+" sell x10") // 접수 — 대기열 항목 지움
	if len(reader.calls) != 1 {
		t.Fatalf("reads after c3 = %d, want 1 (the accepted resubmission cleared the queue)", len(reader.calls))
	}
}

// --- 시험 8: 확정 하한과 함께(D6 · M23) -------------------------------------------------------

func TestA225TheConfirmedFloorWinsOverTheSellableCap(t *testing.T) {
	for name, floor := range map[string]string{
		"floor above sellable": "8",
		"floor below sellable": "4",
		"floor at judged":      "10",
	} {
		t.Run(name, func(t *testing.T) {
			reader := &a225Reader{value: 6}
			f := a225Setup(t, reader, true, nil)
			f.open(a225Sym)
			a225Want(t, "c1", f.cycle(5*time.Second, a225Below), a225Sym+" sell x10")
			f.floor.applies, f.floor.quantity, f.floor.bound = true, floor, "sellable"
			a225Want(t, "c2", f.cycle(5*time.Second, a225Below), a225Sym+" sell x"+floor)
			if floor != "10" {
				alert, ok := f.alerts.first(obs.EventExitProposalCapped)
				if !ok || fmt.Sprint(alert.Fields["proposed"]) != "10" {
					t.Fatalf("confirmed-floor alert = %+v, want proposed 10 (unchanged by a225)", alert)
				}
			}
			if got := f.lines("a225_sellable_cap"); got != 0 {
				t.Fatalf("a225 cap lines = %d, want none when the confirmed floor applies", got)
			}
		})
	}
}

// --- 시험 10 · 11 · 13 ------------------------------------------------------------------

// 시험 10: 생산 조립은 판독기를 호출자 값과 무관하게 엔진의 공식 판독기로 채우고, 판독은 기록 전용 exit retrier 를 탐.
func TestA225ProductionWiringFillsTheSellableReader(t *testing.T) {
	dir := isolate(t)
	writeGateConfig(t, dir, smallLiveGate())
	writeCredentials(t, dir, "test-api-key-000000", "test-secret")
	writeAttestation(t, dir, nil)
	srv, _ := interlockServer(t, "123-45")
	eng, err := openProtectedGateEngine(t, dir, srv, nil)
	if err != nil {
		t.Fatalf("production assembly: %v", err)
	}
	if eng.Official == nil || eng.Retrier == nil {
		t.Fatal("assembly without an official reader or retrier — this test measures nothing")
	}
	decoy := &a225Reader{}
	observer, err := eng.ExitObserver(engine.ExitObserverOptions{Costs: costs.DefaultModel(), Sellable: decoy})
	if err != nil {
		t.Fatalf("ExitObserver: %v", err)
	}
	opts := observer.OptionsForTest()
	if any(opts.Sellable) != any(eng.Official) {
		t.Fatalf("Sellable = %T, want the engine's official reader regardless of the caller's value", opts.Sellable)
	}
	if opts.Retrier == nil || opts.Retrier == eng.Retrier {
		t.Fatal("the sellable read would ride the shared retrier — the exit goroutine must use its record-only copy")
	}
}

// 시험 11(M17): 전용 로거 없이도 단계가 돎.
func TestA225TheStageRunsWithoutTheExitOrderLog(t *testing.T) {
	reader := &a225Reader{value: 6}
	f := a225Setup(t, reader, false, nil)
	f.open(a225Sym)
	a225Want(t, "c1", f.cycle(5*time.Second, a225Below), a225Sym+" sell x10")
	a225Want(t, "c2", f.cycle(5*time.Second, a225Below), a225Sym+" sell x6")
}

// 시험 13(r2 P3-7 · M21): 판독기 없음 · 판독기 패닉 — 판독 실패로 처리, 관측 루프 계속, 다음 손절은 판정 수량.
func TestA225AMissingOrPanickingReaderIsAFailedRead(t *testing.T) {
	t.Run("nil reader", func(t *testing.T) {
		f := a225Setup(t, nil, true, nil)
		f.open(a225Sym)
		a225Want(t, "c1", f.cycle(5*time.Second, a225Below), a225Sym+" sell x10")
		a225Want(t, "c2", f.cycle(5*time.Second, a225Below), a225Sym+" sell x10")
		if got := f.lines("a225_sellable_read_failed"); got != 1 {
			t.Fatalf("read-failed lines = %d, want 1", got)
		}
	})
	t.Run("panicking reader", func(t *testing.T) {
		reader := &a225Reader{panics: true}
		f := a225Setup(t, reader, true, nil)
		f.open(a225Sym)
		a225Want(t, "c1", f.cycle(5*time.Second, a225Below), a225Sym+" sell x10")
		a225Want(t, "c2", f.cycle(5*time.Second, a225Below), a225Sym+" sell x10")
		if len(reader.calls) != 1 || f.lines("a225_sellable_read_failed") != 1 {
			t.Fatalf("reads = %d read-failed lines = %d, want 1 and 1", len(reader.calls), f.lines("a225_sellable_read_failed"))
		}
	})
}

// --- 리뷰 r1 P1-1 · P2-1: 줄 쓰기는 청산을 막지도 늦추지도 않음(a129 정본 — 주기 끝 · 줄마다 recover) -------------

// a225ObserveContained 는 한 주기를 돌리고 ObserveOnce 밖으로 나온 패닉을 실패로 적음 — 그 주기의 제출을 돌려줌.
func (f *a225Fixture) a225ObserveContained(advance time.Duration, quotes map[string]float64) []string {
	f.t.Helper()
	before := len(f.broker.places)
	func() {
		defer func() {
			if r := recover(); r != nil {
				f.t.Errorf("panic escaped ObserveOnce: %v (places this cycle = %d)", r, len(f.broker.places)-before)
			}
		}()
		f.clk.Advance(advance)
		for s, p := range quotes {
			f.quote(s, p)
		}
		f.observe()
	}()
	return a225Placed(f.broker.places[before:])
}

// P1-1: 상한 줄 · 10 초 만료 줄은 submit 안에서 쓰지 않음 — 그 주기의 Place 가 먼저이고, 줄은 주기 끝에 씀.
func TestA225TheSubmitPathLinesAreWrittenAfterThePlace(t *testing.T) {
	for name, tc := range map[string]struct {
		advance time.Duration
		stage   string
		want    string
	}{
		"cap line":    {5 * time.Second, "a225_sellable_cap", a225Sym + " sell x6"},
		"expiry line": {11 * time.Second, "a225_sellable_expired", a225Sym + " sell x10"},
	} {
		t.Run(name, func(t *testing.T) {
			f := a225Setup(t, &a225Reader{value: 6}, true, nil)
			f.open(a225Sym)
			a225Want(t, "c1", f.cycle(5*time.Second, a225Below), a225Sym+" sell x10")
			before := len(f.broker.places)
			placesAtLine := -1
			f.sink.onWrite = func(p []byte) {
				if strings.Contains(string(p), tc.stage) {
					placesAtLine = len(f.broker.places) - before
				}
			}
			a225Want(t, "c2", f.cycle(tc.advance, a225Below), tc.want)
			if placesAtLine != 1 {
				t.Fatalf("places in this cycle when the %s line was written = %d, want 1 (the stop goes out before the line)", tc.stage, placesAtLine)
			}
		})
	}
}

// P1-1: 쓰기 대상이 패닉해도 같은 주기 상한 · 만료 손절이 나가고 패닉은 ObserveOnce 밖으로 안 나감(a129 TestA129GA 와 같은 모양).
func TestA225APanickingSinkDoesNotStopTheStop(t *testing.T) {
	for name, tc := range map[string]struct {
		advance time.Duration
		want    string
	}{
		"capped stop":  {5 * time.Second, a225Sym + " sell x6"},
		"expired read": {11 * time.Second, a225Sym + " sell x10"},
	} {
		t.Run(name, func(t *testing.T) {
			f := a225Setup(t, &a225Reader{value: 6}, true, nil)
			f.open(a225Sym)
			a225Want(t, "c1", f.cycle(5*time.Second, a225Below), a225Sym+" sell x10")
			f.sink.panics = true
			a225Want(t, "c2", f.a225ObserveContained(tc.advance, a225Below), tc.want)
		})
	}
}

// P2-1: 판독 실패 · 단계 패닉의 줄을 쓰는 대상이 패닉해도 그 패닉이 주기 밖으로 안 나가고 다음 주기 손절이 나감.
func TestA225APanickingSinkStaysInsideTheStage(t *testing.T) {
	for name, reader := range map[string]*a225Reader{
		"failed read":    {err: errors.New("a225: read failed")},
		"panicking read": {panics: true},
	} {
		t.Run(name, func(t *testing.T) {
			f := a225Setup(t, reader, true, nil)
			f.open(a225Sym)
			f.sink.panics = true
			a225Want(t, "c1", f.a225ObserveContained(5*time.Second, a225Below), a225Sym+" sell x10")
			a225Want(t, "c2", f.a225ObserveContained(5*time.Second, a225Below), a225Sym+" sell x10")
		})
	}
}

// --- gstack P3-A · P3-C ------------------------------------------------------------------------------------------------

// P3-A: 쓰이지 않고 만료된 기억은 판독마다 한 줄 — 새 판독은 새 구간이라 만료 래치를 풂(운영 집계가 과소하지 않게).
func TestA225EveryUnusedExpiryIsCounted(t *testing.T) {
	reader := &a225Reader{value: 6}
	f := a225Setup(t, reader, true, nil)
	f.open(a225Sym)
	a225Want(t, "c1", f.cycle(5*time.Second, a225Below), a225Sym+" sell x10") // 거절 → 판독 1
	a225Want(t, "c2", f.cycle(5*time.Second, a225Above))                      // 제출 없음 → 만료 1
	a225Want(t, "c3", f.cycle(6*time.Second, a225Below), a225Sym+" sell x10") // 기억 없음 → 전량 거절 → 판독 2(간격 11 초)
	a225Want(t, "c4", f.cycle(5*time.Second, a225Above))                      // 제출 없음 → 만료 2
	if len(reader.calls) != 2 {
		t.Fatalf("reads = %d, want 2", len(reader.calls))
	}
	if got := f.lines("a225_sellable_expired"); got != 2 {
		t.Fatalf("expired lines = %d, want 2 (one per unused memory)", got)
	}
}

// P3-C(회귀 · 대조): 상한 손절이 전량 체결된 뒤 남은 몫은 다음 판정이 다시 손절로 냄 — 공시 문장 「남은 몫은 상한 주문 종결 뒤
// 다음 판정이 다시 손절로 낸다」 를 못 박음. a225 이전부터 있던 레벨 소비 규칙이라 RED 가 아님.
func TestA225TheRemainderGoesOutAfterTheCappedStopFills(t *testing.T) {
	f := a225Setup(t, &a225Reader{value: 6}, true, nil)
	f.open(a225Sym)
	a225Want(t, "c1", f.cycle(5*time.Second, a225Below), a225Sym+" sell x10")
	a225Want(t, "c2", f.cycle(5*time.Second, a225Below), a225Sym+" sell x6")
	ctx := context.Background()
	live, err := f.journal.LiveOrdersForSymbol(ctx, exitAccount, "kr", a225Sym)
	if err != nil || len(live) != 1 {
		t.Fatalf("live orders = %+v err = %v, want the capped stop working", live, err)
	}
	if _, err := f.journal.RecordFill(ctx, journal.FillObservation{
		OrderID: live[0].OrderID, Symbol: a225Sym, Market: "kr", TradingDay: live[0].TradingDay, Side: "SELL",
		AccountRef: exitAccount, State: "CLOSED_FILLED", Terminal: true,
		Quantity: "6", FilledQuantity: "6", AveragePrice: "67900", ObservedAt: f.clk.Now().Format(time.RFC3339),
	}); err != nil {
		t.Fatalf("RecordFill: %v", err)
	}
	f.broker.limit = 100 // 앱 매도 취소됨 — 남은 몫은 팔 수 있음
	a225Want(t, "c3", f.cycle(2*time.Second, a225Below), a225Sym+" sell x4")
}
