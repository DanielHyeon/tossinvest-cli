package engine_test

// a221 — 작업 중 엔진 익절 매도를 취소한 관측 주기에 그 매도의 종결 증거가 이미 원장에 있으면, 그 주기에 원장을 새로 읽어
// 같은 시세로 한 번 더 판정해 새 보유 수량으로 손절함(design D1 · D2 · D2b · D2c · D2d · D3-i).
// 합성 값만: KR 005930 · 진입 70000 · 초기 손절 68000 · 10 주. 주문 · 취소는 하네스의 가짜 제출기로만 감(실계좌 0).
// 고정물마다 먼저 「재확인 갈래에 닿는지」(그 주기에 익절 매도 취소가 나갔는지)를 단언함 — 닿지 않는 고정물은 변이를 공허하게 통과시킴(r1 P1-2).

import (
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/app/engine"
	"github.com/JungHoonGhae/tossinvest-cli/internal/execgw"
	"github.com/JungHoonGhae/tossinvest-cli/internal/exitpolicy"
	"github.com/JungHoonGhae/tossinvest-cli/internal/journal"
	"github.com/JungHoonGhae/tossinvest-cli/internal/obs"
)

const a221Symbol = "005930"

// a221Cycle 은 한 관측 주기에서 한 포지션에 일어난 일임. 판정 행은 보류(working_order_not_cleared) · 손절 · 그 밖으로 나눔 —
// 체결 훅(PROPOSAL_FILLED) · 해제(PROPOSAL_CANCELLED) 행은 판정 행이 아니라 세지 않음.
type a221Cycle struct {
	cycle   engine.ExitCycle
	placed  []string
	cancels int
	reads   int
	rows    []string
}

func (c a221Cycle) count(kind string) int {
	n := 0
	for _, r := range c.rows {
		if r == kind {
			n++
		}
	}
	return n
}

// a221Observe 는 시계를 1 초 넘기고 quotes 를 건 뒤 한 주기를 돌려 id 포지션의 판정 행 · 제출 · 취소 · 시세 조회 수를 모음.
func a221Observe(t *testing.T, h *exitHarness, id string, quotes map[string]float64) a221Cycle {
	t.Helper()
	h.clk.Advance(time.Second)
	for symbol, price := range quotes {
		h.quote(symbol, price)
	}
	beforeP, beforeC, beforeR := len(h.submit.places), len(h.submit.cancels), h.prices.calls
	beforeE := len(a221Events(t, h, id))
	out := a221Cycle{cycle: h.observe()}
	out.cancels, out.reads = len(h.submit.cancels)-beforeC, h.prices.calls-beforeR
	for _, pl := range h.submit.places[beforeP:] {
		out.placed = append(out.placed, fmt.Sprintf("%s %s x%v", pl.Intent.Symbol, strings.ToUpper(pl.Intent.Side), pl.Intent.Quantity))
	}
	for _, e := range a221Events(t, h, id)[beforeE:] {
		switch {
		case e.ArmSuppressedReason == journal.ArmSuppressedWorkingOrder:
			out.rows = append(out.rows, "hold")
		case e.Action == string(exitpolicy.ActionBaselineBreach) || e.Action == string(exitpolicy.ActionLadderStop):
			out.rows = append(out.rows, "stop")
		case e.Action == journal.ExitEventProposalFilled || e.Action == journal.ExitEventProposalCancelled:
		default:
			out.rows = append(out.rows, "other:"+e.Action+"/"+e.ArmSuppressedReason)
		}
	}
	return out
}

func a221Events(t *testing.T, h *exitHarness, id string) []journal.ExitEvent {
	t.Helper()
	events, err := h.journal.ExitEvents(context.Background(), id)
	if err != nil {
		t.Fatalf("ExitEvents: %v", err)
	}
	return events
}

// a221Terminal 은 엔진 매도 하나의 종결 스냅숏(취소 · 체결 filled 주)을 원장에 남김.
func a221Terminal(t *testing.T, h *exitHarness, orderID string, quantity, filled, price float64) {
	t.Helper()
	if _, err := h.journal.RecordFill(context.Background(), journal.FillObservation{OrderID: orderID, AccountRef: exitAccount,
		Symbol: a221Symbol, Market: "kr", TradingDay: "2026-03-30", Side: "SELL", State: "CLOSED_CANCELED", Terminal: true,
		Quantity: decimalText(quantity), FilledQuantity: decimalText(filled), AveragePrice: decimalText(price),
		ObservedAt: h.clk.Now().Format(time.RFC3339)}); err != nil {
		t.Fatalf("terminal of %s: %v", orderID, err)
	}
}

// a221Fixture 는 RATCHET(ladder 가 비면) 또는 그 LADDER 정책 포지션을 엶. settle: "" = 취소 접수와 함께 체결 0 종결 기록(하네스 기본),
// "late" = 종결 기록 없음, "half" = 취소 전 절반 체결 뒤 종결. lastOrder 는 마지막 엔진 매도의 주문 번호를 돌려줌.
func a221Fixture(t *testing.T, h *exitHarness, ladder, settle string) (journal.Position, func() string) {
	t.Helper()
	var lastOrder string
	record := h.submit.record
	h.submit.record = func(req execgw.PlaceRequest) string { lastOrder = record(req); return lastOrder }
	p := h.entry(a221Symbol, "10", "70000", "68000", "70000")
	switch settle {
	case "late":
		h.submit.settle = nil
	case "half":
		h.submit.settle = func(orderID string) {
			pl := h.submit.places[len(h.submit.places)-1]
			a221Terminal(t, h, orderID, pl.Intent.Quantity, float64(int(pl.Intent.Quantity/2)), pl.Intent.Price)
		}
	}
	if ladder != "" {
		a218Seed(t, h, p, journal.ExitPolicyLadder, ladder, "70000", "68000", "")
	}
	return p, func() string { return lastOrder }
}

// a221Shape 는 설계 시험 1 · 2 · 3 의 모양임: 첫 주기에 익절 매도 하나가 작업 중이 되고, 둘째 주기 시세가 보호선 아래.
type a221Shape struct {
	name           string
	ladder, settle string
	prices         [2]float64
	want           string
}

var a221Shapes = []a221Shape{
	{"RATCHET C6", "", "", [2]float64{72100, 69000}, "005930 SELL x10"},
	{"RATCHET half filled before cancel", "", "half", [2]float64{72100, 69000}, "005930 SELL x8"},
	{"LADDER H50", exitpolicy.CommonLadderHybrid50, "", [2]float64{72100, 70500}, "005930 SELL x10"},
	{"LADDER H50 half filled before cancel", exitpolicy.CommonLadderHybrid50, "half", [2]float64{72100, 70500}, "005930 SELL x9"},
	{"LADDER BAL", exitpolicy.CommonLadderBalanced, "", [2]float64{71750, 70500}, "005930 SELL x10"},
}

// a221Arm 은 첫 주기를 돌려 익절 매도 하나가 작업 중임을 확인함(고정물 단언).
func a221Arm(t *testing.T, h *exitHarness, id string, price float64) {
	t.Helper()
	c1 := a221Observe(t, h, id, map[string]float64{a221Symbol: price})
	if c1.cycle.Err != nil || len(c1.placed) != 1 || !h.state(id).Pending() {
		t.Fatalf("fixture: the take-profit is not working after c1 (err=%v placed=%v pending=%v)", c1.cycle.Err, c1.placed, h.state(id).Pending())
	}
}

// 시험 1 · 2 · 3 · 9 · 15 — 같은 주기 종결 증거가 있으면 첫 아래 주기에 새 보유 수량으로 손절(토글 OFF · ON).
func TestA221TheStopFiresInTheCycleTheTakeProfitIsCancelled(t *testing.T) {
	for _, s := range a221Shapes {
		for _, on := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/toggle=%v", s.name, on), func(t *testing.T) {
				h := a218Harness(t, on, nil)
				p, _ := a221Fixture(t, h, s.ladder, s.settle)
				a221Arm(t, h, p.ID, s.prices[0])
				c2 := a221Observe(t, h, p.ID, map[string]float64{a221Symbol: s.prices[1]})
				if c2.cancels != 1 {
					t.Fatalf("fixture: cancels in c2 = %d, want the working take-profit cancelled once", c2.cancels)
				}
				if c2.cycle.Err != nil {
					t.Fatalf("c2 err = %v — the after-clear signal must not leak into the cycle (test 15)", c2.cycle.Err)
				}
				if !reflect.DeepEqual(c2.placed, []string{s.want}) {
					t.Errorf("c2 placed = %v, want [%s] in the cycle the take-profit is cancelled", c2.placed, s.want)
				}
				if !reflect.DeepEqual(c2.rows, []string{"hold", "stop"}) {
					t.Errorf("c2 judgement rows = %v, want [hold stop] — the hold commits first, then the stop", c2.rows)
				}
				if c2.reads != 1 {
					t.Errorf("price reads in c2 = %d, want 1 — the re-judgement uses the same quote", c2.reads)
				}
			})
		}
	}
}

// 시험 1v — 같은 모양을 실제 게이트웨이의 미종결 판정 · 원장 CANCEL attempt(ConfirmedCancelOf) 위에서.
func TestA221TheSameCycleStopHoldsOverTheRealGateway(t *testing.T) {
	h, sub, _ := a094Harness(t, nil)
	sub.cancelRecords = true
	sub.unsettled = a094RealGateway(t, h).UnsettledOnSymbol
	p := h.entry(a221Symbol, "10", "70000", "68000", "70000")
	a221Arm(t, h, p.ID, 72100)
	tp := sub.lastOrder
	c2 := a221Observe(t, h, p.ID, map[string]float64{a221Symbol: 69000})
	if _, accepted, err := h.journal.ConfirmedCancelOf(context.Background(), exitAccount, "kr", "2026-03-30", a221Symbol, tp); err != nil || !accepted {
		t.Fatalf("fixture: no confirmed CANCEL attempt on %s (accepted=%v err=%v)", tp, accepted, err)
	}
	if !reflect.DeepEqual(c2.placed, []string{"005930 SELL x10"}) || !reflect.DeepEqual(c2.rows, []string{"hold", "stop"}) {
		t.Errorf("c2 placed = %v rows = %v, want [005930 SELL x10] and [hold stop]", c2.placed, c2.rows)
	}
}

// 시험 4(회귀) — 종결 증거가 늦으면 그 주기는 보류, 증거 뒤 첫 주기에 손절(지금과 같음).
func TestA221ALateTerminalStillWaitsForTheEvidence(t *testing.T) {
	h := a218Harness(t, false, nil)
	p, last := a221Fixture(t, h, "", "late")
	a221Arm(t, h, p.ID, 72100)
	tp := last()
	for i := 2; i <= 3; i++ {
		c := a221Observe(t, h, p.ID, map[string]float64{a221Symbol: 69000})
		if len(c.placed) != 0 || c.count("stop") != 0 || c.count("hold") != 1 {
			t.Fatalf("c%d placed = %v rows = %v, want no stop and one hold before the terminal evidence", i, c.placed, c.rows)
		}
	}
	a221Terminal(t, h, tp, 4, 0, 72100)
	c4 := a221Observe(t, h, p.ID, map[string]float64{a221Symbol: 69000})
	if !reflect.DeepEqual(c4.placed, []string{"005930 SELL x10"}) {
		t.Errorf("c4 placed = %v, want the stop in the first cycle after the evidence", c4.placed)
	}
}

// a221Refusing 은 한 주문 번호의 취소만 거절하는 제출기임(시험 5 — 같은 주기에 성공한 매도 취소 + 다른 원인).
type a221Refusing struct {
	*fakeSubmitter
	refuse string
}

func (s *a221Refusing) Cancel(ctx context.Context, req execgw.CancelRequest) (execgw.Outcome, error) {
	if req.Intent.OrderID == s.refuse {
		s.cancels = append(s.cancels, req)
		return execgw.Outcome{Reason: execgw.ReasonSymbolInFlight, Detail: "busy"}, errors.New("cancel refused")
	}
	return s.fakeSubmitter.Cancel(ctx, req)
}

// 시험 5(회귀) — 다른 원인이 함께 있으면 재판정 0 · 보류 하나, 브로커 Cancel 호출 수는 HEAD 와 같음.
func TestA221AnotherCauseKeepsTheHold(t *testing.T) {
	cases := []struct {
		name        string
		wantCancels int
		arrange     func(t *testing.T, h *exitHarness, refusing *a221Refusing)
	}{
		{"another sell's cancel is refused", 2, func(t *testing.T, h *exitHarness, refusing *a221Refusing) {
			_, order := h.a094RecordSell("a221-other", 1, 73000, journal.StateConfirmed)
			refusing.refuse = order
		}},
		{"another sell's earlier cancel awaits its close", 1, func(t *testing.T, h *exitHarness, _ *a221Refusing) {
			_, order := h.a094RecordSell("a221-other", 1, 73000, journal.StateConfirmed)
			h.a094RecordCancelOn(order, "SELL", journal.StateConfirmed)
		}},
		{"an unsettled attempt appears only at the re-check", 1, func(t *testing.T, h *exitHarness, _ *a221Refusing) {
			calls := 0
			h.submit.unsettled = func(context.Context, string, string) ([]journal.AttemptRecord, error) {
				calls++
				if calls == 2 {
					return []journal.AttemptRecord{{ID: "a221-late", Kind: journal.KindPlace, State: journal.StateAcked}}, nil
				}
				return nil, nil
			}
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var refusing *a221Refusing
			h := a218Harness(t, false, func(o *engine.ExitObserverOptions) {
				refusing = &a221Refusing{fakeSubmitter: o.Submit.(*fakeSubmitter)}
				o.Submit = refusing
			})
			p, _ := a221Fixture(t, h, "", "")
			a221Arm(t, h, p.ID, 72100)
			c.arrange(t, h, refusing)
			c2 := a221Observe(t, h, p.ID, map[string]float64{a221Symbol: 69000})
			if c2.cancels != c.wantCancels {
				t.Errorf("cancels in c2 = %d, want %d (HEAD)", c2.cancels, c.wantCancels)
			}
			if len(c2.placed) != 0 || !reflect.DeepEqual(c2.rows, []string{"hold"}) {
				t.Errorf("c2 placed = %v rows = %v, want no stop and exactly one hold", c2.placed, c2.rows)
			}
		})
	}
}

// a221Recheck 는 첫 판 읽기 전용 재확인의 시험 창임(GREEN 에서 a221_export_test.go 가 채움).
type a221Recheck interface {
	ClosedOnRereadForTest(ctx context.Context, p journal.Position, st journal.ExitState, withPending bool, orders []string) bool
}

// 시험 5b — 주문 번호로 종결 증거가 없는 매도는 미체결 목록에서 빠져도 치움이 아님(허용식 거짓 → 재판정 0, r1 P2-6 · r2 P2-3).
// 목록에서 빠지는 두 모양: (가) 접수 확정인데 주문 번호가 없음(intent 판정은 AWAITING_CLOSE) — 첫 판 재확인의 허용식이 막아야 함.
// (나) 같은 주문 번호를 다른 intent 도 소유 — 원장은 목록에서 조용히 빼지 않고 신원 충돌 오류를 냄(fills.go guardTrackedFillIdentity) —
// 재확인 읽기 실패는 보류이고 cycle.Err 로 새지 않음. design 의 「소유 모호 → 목록에서 빠짐」 전제는 (나)에서 성립하지 않음(구현 보고).
func TestA221AnOrderWithoutTerminalEvidenceIsNotCleared(t *testing.T) {
	ctx := context.Background()
	for _, shape := range []string{"no order number", "shared order number"} {
		t.Run(shape, func(t *testing.T) {
			h := a218Harness(t, false, nil)
			p, last := a221Fixture(t, h, "", "")
			a221Arm(t, h, p.ID, 72100)
			tp, intent := last(), h.state(p.ID).PendingIntentID
			h.submit.settle = func(orderID string) {
				if shape == "no order number" {
					if _, err := openRaw(t, h).ExecContext(ctx, `UPDATE mutation_attempts SET broker_order_id='' WHERE broker_order_id=?`, orderID); err != nil {
						t.Fatal(err)
					}
					return
				}
				h.ids++
				shadow := fmt.Sprintf("a221-shadow-%d", h.ids)
				attempt, err := h.journal.Prepare(ctx, journal.PrepareRequest{
					Intent: journal.Intent{ID: shadow, Market: "kr", TradingDay: "2026-03-30", AccountRef: exitAccount, Symbol: a221Symbol,
						Side: "SELL", OrderType: "LIMIT", TimeInForce: "DAY", Quantity: "4", Price: "72100", Currency: "KRW",
						Source: "engine/test", Fingerprint: "fp-" + shadow},
					Kind: journal.KindPlace, AttemptID: "a-" + shadow, AccountRef: exitAccount,
				})
				if err != nil {
					t.Fatalf("shadow owner: %v", err)
				}
				for _, step := range []error{attempt.MarkDispatchStarted(ctx), attempt.MarkAcked(ctx, orderID),
					attempt.Settle(ctx, journal.StateConfirmed, "broker_accepted", "")} {
					if step != nil {
						t.Fatalf("shadow owner: %v", step)
					}
				}
			}
			c2 := a221Observe(t, h, p.ID, map[string]float64{a221Symbol: 69000})
			if c2.cancels != 1 {
				t.Fatalf("fixture: cancels = %d", c2.cancels)
			}
			live, err := h.journal.LiveOrdersForSymbol(ctx, exitAccount, "kr", a221Symbol)
			if shape == "no order number" {
				if err != nil || len(live) != 0 {
					t.Fatalf("fixture: the sell must have left the working list (live=%v err=%v)", live, err)
				}
				if facts, err := h.journal.ExitIntentAttempts(ctx, intent); err != nil || facts.Verdict != journal.ExitIntentAwaitingClose {
					t.Fatalf("fixture: verdict of %s = %v (err %v), want AWAITING_CLOSE", intent, facts.Verdict, err)
				}
			} else if err == nil {
				t.Fatalf("fixture: a shared order number must make the working list fail (live=%v)", live)
			}
			if c2.cycle.Err != nil || len(c2.placed) != 0 || !reflect.DeepEqual(c2.rows, []string{"hold"}) {
				t.Errorf("c2 err = %v placed = %v rows = %v, want no error, no stop and one hold", c2.cycle.Err, c2.placed, c2.rows)
			}
			if shape != "no order number" {
				return
			}
			recheck, ok := any(h.observer).(a221Recheck)
			if !ok {
				t.Fatal("no read-only re-check on the observer (design D2b)")
			}
			if recheck.ClosedOnRereadForTest(ctx, p, h.state(p.ID), true, []string{tp}) {
				t.Error("the read-only re-check calls a sell without terminal evidence closed")
			}
		})
	}
}

// 시험 5c — 다시 읽기가 쓰기 · 경보 갈래(여기서는 그 사이 손상된 exit 상태)를 만나면 재판정 0 · 보류, 그 주기 격리 쓰기 · 알림 0.
// 손상은 P1 의 보류 기록 뒤 · 재판정 앞에 넣음: 종목 순서상 P1(005930) 뒤에 판정되는 P2(035720)의 손절 치우기가 부르는 미종결 판정에서.
func TestA221AWriteBranchOnTheRereadHolds(t *testing.T) {
	h := a218Harness(t, false, nil)
	p, _ := a221Fixture(t, h, "", "")
	other := h.entry("035720", "10", "70000", "68000", "70000")
	a221Arm(t, h, p.ID, 72100)
	injected := false
	h.submit.unsettled = func(_ context.Context, _, symbol string) ([]journal.AttemptRecord, error) {
		if symbol == "035720" && !injected {
			if n := len(a221Events(t, h, p.ID)); n == 0 || a221Events(t, h, p.ID)[n-1].ArmSuppressedReason != journal.ArmSuppressedWorkingOrder {
				t.Fatal("fixture: the corruption must land after the first position's hold row")
			}
			if _, err := openRaw(t, h).Exec(`UPDATE exit_states SET snapshot_status=NULL WHERE position_id=?`, p.ID); err != nil {
				t.Fatal(err)
			}
			injected = true
		}
		return nil, nil
	}
	alerts := len(h.alerts.events)
	c2 := a221Observe(t, h, p.ID, map[string]float64{a221Symbol: 69000, "035720": 67000})
	if !injected || c2.cancels != 1 {
		t.Fatalf("fixture: injected=%v cancels=%d — the corruption did not land between the hold and the re-judgement", injected, c2.cancels)
	}
	if !reflect.DeepEqual(c2.placed, []string{"035720 SELL x10"}) || !reflect.DeepEqual(c2.rows, []string{"hold"}) {
		t.Errorf("c2 placed = %v rows = %v, want only the other position's stop and one hold for the corrupted one", c2.placed, c2.rows)
	}
	if _, active, err := h.journal.ActiveExitSnapshotQuarantine(context.Background(), p.ID, p.InstanceSeq); err != nil || active {
		t.Errorf("quarantine active=%v err=%v after c2, want none written by the re-read", active, err)
	}
	if got := len(h.alerts.events) - alerts; got != 0 {
		t.Errorf("alerts in c2 = %d, want 0 — the re-read writes and announces nothing", got)
	}
	_ = other
}

// 시험 5d — 새로 읽은 발의 · 보유 수량이 첫 판과 같으면 재판정 0, 지연 타이머 · 연속 계수 유지(다음 주기 손절 — HEAD 와 같음).
// 모양은 a094 R7: 무장 발의(attempt 없음)와 다른 intent 의 엔진 매도가 작업 중이고, 그 매도가 취소와 함께 종결됨.
func TestA221AnUnchangedRereadIsNotJudgedAgain(t *testing.T) {
	h := a218Harness(t, false, nil)
	p := h.entry(a221Symbol, "10", "70000", "68000", "70000")
	a221Observe(t, h, p.ID, map[string]float64{a221Symbol: 70100})
	h.a094ArmOn(p, a221Symbol, "exit-tp-armed", string(exitpolicy.ActionRatchetPartial))
	h.a094RecordSell("old-sell", 4, 72000, journal.StateConfirmed)
	c2 := a221Observe(t, h, p.ID, map[string]float64{a221Symbol: 67900})
	if c2.cancels != 1 {
		t.Fatalf("fixture: cancels = %d, want the other intent's sell cancelled", c2.cancels)
	}
	if len(c2.placed) != 0 || !reflect.DeepEqual(c2.rows, []string{"hold"}) {
		t.Errorf("c2 placed = %v rows = %v, want no stop and one hold", c2.placed, c2.rows)
	}
	if got := h.observer.ClearStreakForTest(p.ID); got != 1 {
		t.Errorf("clear streak = %d, want 1 — an unchanged re-read must not end it", got)
	}
	if !h.observer.DelayRunningForTest(p.ID) || !h.state(p.ID).Pending() {
		t.Errorf("delay running = %v pending = %v, want the timer and the proposal kept", h.observer.DelayRunningForTest(p.ID), h.state(p.ID).Pending())
	}
	c3 := a221Observe(t, h, p.ID, map[string]float64{a221Symbol: 67900})
	if !reflect.DeepEqual(c3.placed, []string{"005930 SELL x10"}) {
		t.Errorf("c3 placed = %v, want the stop one cycle later (HEAD)", c3.placed)
	}
}

// 시험 5e(대조) — 발의 없는 판정은 엔진 매도를 취소하지 않으므로 재확인에 들어오지 않음.
// 아래 「이 주기 sell x10」 단언은 HEAD 동작(a221 무관)을 그대로 고정함 — 발의 없는 손절은 다른 intent 의 작업 중 엔진 매도(4 주)를 치우지 않음
// (clearTheSymbol `if !buy && !withPending`) → 작업 중 매도 합 14 > 보유 10. issues.md I-A 참조. 후속 수리가 이 단언을 뒤집어야 함.
func TestA221NoProposalCancelsNoSell(t *testing.T) {
	h := a218Harness(t, false, nil)
	p := h.entry(a221Symbol, "10", "70000", "68000", "70000")
	a221Observe(t, h, p.ID, map[string]float64{a221Symbol: 70100})
	h.a094RecordSell("old-sell", 4, 72000, journal.StateConfirmed)
	c2 := a221Observe(t, h, p.ID, map[string]float64{a221Symbol: 67900})
	if c2.cancels != 0 || c2.count("hold") != 0 {
		t.Errorf("cancels = %d rows = %v, want no sell cancelled and no hold without a proposal", c2.cancels, c2.rows)
	}
	if !reflect.DeepEqual(c2.placed, []string{"005930 SELL x10"}) {
		t.Errorf("c2 placed = %v, want the current HEAD stop x10 over the working sell (issues I-A)", c2.placed)
	}
}

// 시험 6 — 재판정 무산(시세 임대가 그 사이 끝남): 주문 0 · 보류 행 1 · 지연 타이머 · 연속 계수는 HEAD 와 같음.
func TestA221AnExpiredQuoteCancelsTheReJudgement(t *testing.T) {
	h := a218Harness(t, false, nil)
	p, _ := a221Fixture(t, h, "", "")
	a221Arm(t, h, p.ID, 72100)
	settle := h.submit.settle
	h.submit.settle = func(orderID string) {
		settle(orderID)
		h.clk.Advance(execgw.QueryPriceEvidenceDuration + time.Second)
	}
	c2 := a221Observe(t, h, p.ID, map[string]float64{a221Symbol: 69000})
	if c2.cancels != 1 {
		t.Fatalf("fixture: cancels = %d", c2.cancels)
	}
	if len(c2.placed) != 0 || !reflect.DeepEqual(c2.rows, []string{"hold"}) {
		t.Errorf("c2 placed = %v rows = %v, want no stop on an expired quote and one hold", c2.placed, c2.rows)
	}
	if h.observer.ClearStreakForTest(p.ID) != 1 || !h.observer.DelayRunningForTest(p.ID) {
		t.Errorf("streak = %d delay = %v, want 1 and running (HEAD hold branch)", h.observer.ClearStreakForTest(p.ID), h.observer.DelayRunningForTest(p.ID))
	}
}

// a221Marks 는 주기 끝의 치움 뒤 재판정 표시 수 창임(GREEN 에서 a221_export_test.go 가 채움).
type a221Marks interface{ AfterClearMarksForTest() int }

// 시험 7 — 재판정은 한 번: 재판정의 치우기가 다시 막혀도(세 번째 미종결 판정에서만 미종결) 주문 0, 보류 행 2, 연속 계수는 +1 만,
// 주기 끝에 표시가 비어 있음(재판정 안에서는 재확인 · 표시 없음).
func TestA221TheReJudgementRunsOnce(t *testing.T) {
	h := a218Harness(t, false, nil)
	p, _ := a221Fixture(t, h, "", "")
	a221Arm(t, h, p.ID, 72100)
	calls := 0
	h.submit.unsettled = func(context.Context, string, string) ([]journal.AttemptRecord, error) {
		calls++
		if calls == 3 {
			return []journal.AttemptRecord{{ID: "a221-x", Kind: journal.KindPlace, State: journal.StateAcked}}, nil
		}
		return nil, nil
	}
	c2 := a221Observe(t, h, p.ID, map[string]float64{a221Symbol: 69000})
	if c2.cycle.Err != nil || len(c2.placed) != 0 {
		t.Fatalf("c2 err = %v placed = %v, want no order", c2.cycle.Err, c2.placed)
	}
	if !reflect.DeepEqual(c2.rows, []string{"hold", "hold"}) || calls != 3 {
		t.Errorf("c2 rows = %v unsettled calls = %d, want [hold hold] after exactly 3 calls", c2.rows, calls)
	}
	if got := h.observer.ClearStreakForTest(p.ID); got != 1 {
		t.Errorf("clear streak = %d, want 1 — one position fails to clear once per cycle (D2d)", got)
	}
	marks, ok := any(h.observer).(a221Marks)
	if !ok {
		t.Fatal("no after-clear marks on the observer (design D2)")
	}
	if got := marks.AfterClearMarksForTest(); got != 0 {
		t.Errorf("after-clear marks at the end of the cycle = %d, want 0", got)
	}
}

// 시험 7b(M4) — 재판정 판의 치우기가 새로 나타난 엔진 매도를 취소하고 그 매도가 같은 주기에 종결돼도 재확인 · 표시는 없음.
// 재판정 판이 매도를 취소하려면 발의가 남아 있어야 하므로(발의 없는 판정은 매도를 안 취소함) 5d 모양(다른 intent 의 매도 + 무장 발의)에
// 그 매도의 절반 체결을 얹어 보유 수량을 바꿈(D2c 재판정 진입). 새 매도는 종목 순서상 P1(005930) 뒤의 P2(035720) 손절 치우기에서
// 넣음(첫 판 보류 뒤 · 재판정 앞). 기대: 주기 끝 표시 0, P1 손절 0, P1 보류 행 2.
func TestA221TheReJudgementDoesNotMarkAgain(t *testing.T) {
	h := a218Harness(t, false, nil)
	p := h.entry(a221Symbol, "10", "70000", "68000", "70000")
	h.entry("035720", "10", "70000", "68000", "70000")
	a221Observe(t, h, p.ID, map[string]float64{a221Symbol: 70100, "035720": 70100})
	h.a094ArmOn(p, a221Symbol, "exit-tp-armed", string(exitpolicy.ActionRatchetPartial))
	h.a094RecordSell("old-sell", 4, 72000, journal.StateConfirmed)
	settle := h.submit.settle
	settled := 0
	h.submit.settle = func(orderID string) {
		if settled++; settled == 1 {
			a221Terminal(t, h, orderID, 4, 2, 72000)
			return
		}
		settle(orderID)
	}
	injected := false
	h.submit.unsettled = func(_ context.Context, _, symbol string) ([]journal.AttemptRecord, error) {
		if symbol == "035720" && !injected {
			h.a094RecordSell("a221-new", 1, 73000, journal.StateConfirmed)
			injected = true
		}
		return nil, nil
	}
	c2 := a221Observe(t, h, p.ID, map[string]float64{a221Symbol: 67900, "035720": 67000})
	if !injected || c2.cancels != 2 {
		t.Fatalf("fixture: injected=%v cancels=%d placed=%v rows=%v — want the old sell and the new sell cancelled in c2",
			injected, c2.cancels, c2.placed, c2.rows)
	}
	if !reflect.DeepEqual(c2.placed, []string{"035720 SELL x10"}) || !reflect.DeepEqual(c2.rows, []string{"hold", "hold"}) {
		t.Errorf("c2 placed = %v rows = %v, want only the other stop and [hold hold]", c2.placed, c2.rows)
	}
	if got := any(h.observer).(a221Marks).AfterClearMarksForTest(); got != 0 {
		t.Errorf("after-clear marks at the end of the cycle = %d, want 0 — the re-judgement must not re-check", got)
	}
}

// 시험 8 — 부수효과 0: 시세 없는 둘째 포지션이 있는 주기에서 재판정이 있든 없든 판정 수 · 미관측 집계 · 기록 · 알림이 같음.
func TestA221TheReJudgementLeavesTheCycleBooksAlone(t *testing.T) {
	type books struct {
		judged, unobserved, records int
		alerts                      map[obs.EventType]int
	}
	run := func(settle string) (books, []string) {
		h := a218Harness(t, false, nil)
		p, _ := a221Fixture(t, h, "", settle)
		h.entry("000660", "10", "70000", "68000", "70000")
		a221Observe(t, h, p.ID, map[string]float64{a221Symbol: 72100, "000660": 70100})
		delete(h.prices.last, "000660")
		c := a221Observe(t, h, p.ID, map[string]float64{a221Symbol: 69000})
		b := books{judged: c.cycle.Judged, unobserved: c.cycle.Unobserved, records: h.observer.UnobservedRecordsForTest(), alerts: map[obs.EventType]int{}}
		for _, e := range h.alerts.events {
			b.alerts[e.Type]++
		}
		return b, c.placed
	}
	with, placed := run("")
	without, held := run("late")
	if !reflect.DeepEqual(placed, []string{"005930 SELL x10"}) || len(held) != 0 {
		t.Fatalf("fixture: re-judged run placed %v, late run placed %v", placed, held)
	}
	if with.unobserved != 1 || with.records != 2 {
		t.Fatalf("fixture: the unquoted position is not counted unobserved (%+v)", with)
	}
	if !reflect.DeepEqual(with, without) {
		t.Errorf("books with a re-judgement %+v, without %+v — want the same", with, without)
	}
}

// 시험 12 — 격리 재판정 대상 포지션(선택기 개정 2 의 ambiguous_recovery 격리)도 c2 같은 주기에 격리 해제 커밋과 손절이 함께(HEAD 는 c3).
func TestA221AQuarantineReJudgedPositionStopsInTheSameCycle(t *testing.T) {
	ctx := context.Background()
	for _, on := range []bool{false, true} {
		t.Run(fmt.Sprintf("toggle=%v", on), func(t *testing.T) {
			h := a218Harness(t, on, nil)
			p, _ := a221Fixture(t, h, "", "")
			a221Arm(t, h, p.ID, 72100)
			if _, err := h.journal.QuarantineExitSnapshot(ctx, p.ID, p.InstanceSeq, journal.QuarantineReasonAmbiguousRecovery, "a221 synthetic"); err != nil {
				t.Fatal(err)
			}
			if _, err := openRaw(t, h).ExecContext(ctx, `UPDATE exit_snapshot_quarantines SET selector_revision=2 WHERE position_id=?`, p.ID); err != nil {
				t.Fatal(err)
			}
			if q, active, err := h.journal.ActiveExitSnapshotQuarantine(ctx, p.ID, p.InstanceSeq); err != nil || !active || !q.NeedsReJudgement() {
				t.Fatalf("fixture: quarantine active=%v needs=%v err=%v", active, q.NeedsReJudgement(), err)
			}
			c2 := a221Observe(t, h, p.ID, map[string]float64{a221Symbol: 69000})
			if c2.cancels != 1 {
				t.Fatalf("fixture: cancels = %d", c2.cancels)
			}
			_, active, err := h.journal.ActiveExitSnapshotQuarantine(ctx, p.ID, p.InstanceSeq)
			if err != nil || active {
				t.Errorf("quarantine still active after c2 (err %v) — the hold row must release it", err)
			}
			if !reflect.DeepEqual(c2.placed, []string{"005930 SELL x10"}) {
				t.Errorf("c2 placed = %v, want the stop in the same cycle", c2.placed)
			}
		})
	}
}

// 시험 13 — 값 동치: 같은 주기 재판정의 손절은 HEAD 가 다음 주기에 내던 손절과 action · level · 수량 · 지정가 · 유형이 같음.
func TestA221TheSameCycleStopEqualsTheNextCycleStop(t *testing.T) {
	for _, ladder := range []string{"", exitpolicy.CommonLadderHybrid50} {
		prices := [2]float64{72100, 69000}
		if ladder != "" {
			prices[1] = 70500
		}
		stop := func(settle string) string {
			h := a218Harness(t, false, nil)
			p, last := a221Fixture(t, h, ladder, settle)
			a221Arm(t, h, p.ID, prices[0])
			c := a221Observe(t, h, p.ID, map[string]float64{a221Symbol: prices[1]})
			if settle == "late" {
				a221Terminal(t, h, last(), h.submit.places[len(h.submit.places)-1].Intent.Quantity, 0, prices[0])
				c = a221Observe(t, h, p.ID, map[string]float64{a221Symbol: prices[1]})
			}
			if len(c.placed) != 1 {
				t.Fatalf("ladder %q settle %q: placed %v", ladder, settle, c.placed)
			}
			pl := h.submit.places[len(h.submit.places)-1]
			st := h.state(p.ID)
			return fmt.Sprintf("%s %s x%v @%v %s | %s/%s", pl.Intent.Symbol, pl.Intent.Side, pl.Intent.Quantity, pl.Intent.Price,
				pl.Intent.OrderType, st.PendingAction, st.PendingLevel)
		}
		if same, next := stop(""), stop("late"); same != next {
			t.Errorf("ladder %q: same-cycle stop %q, next-cycle stop %q — want equal", ladder, same, next)
		}
	}
}

// 시험 14 — 순서: 재판정 블록은 포지션 순회 뒤 · reportSourceAge · settleUnobserved 앞(AST).
func TestA221TheReJudgementSitsBeforeTheCycleBooks(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "exitloop.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	pos := map[string]token.Pos{}
	for _, d := range f.Decls {
		fd, ok := d.(*ast.FuncDecl)
		if !ok || fd.Name.Name != "ObserveOnce" {
			continue
		}
		for _, stmt := range fd.Body.List {
			if r, ok := stmt.(*ast.RangeStmt); ok {
				if id, ok := r.X.(*ast.Ident); ok && id.Name == "states" {
					pos["range"] = r.Pos()
				}
			}
			if es, ok := stmt.(*ast.ExprStmt); ok {
				if call, ok := es.X.(*ast.CallExpr); ok {
					if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
						pos[sel.Sel.Name] = call.Pos()
					}
				}
			}
		}
	}
	order := []string{"range", "judgeAfterClear", "reportSourceAge", "settleUnobserved"}
	for i, name := range order {
		if !pos[name].IsValid() {
			t.Fatalf("ObserveOnce has no top-level %s", name)
		}
		if i > 0 && pos[order[i-1]] >= pos[name] {
			t.Errorf("%s is not after %s in ObserveOnce", name, order[i-1])
		}
	}
}

// 시험 10(대조) — 익절 체결 뒤 · 발의 없는 포지션은 지금과 같이 첫 주기에 손절.
func TestA221ControlsKeepTheirFirstCycle(t *testing.T) {
	h := a218Harness(t, false, nil)
	p, last := a221Fixture(t, h, "", "")
	a221Arm(t, h, p.ID, 72100)
	pl := h.submit.places[len(h.submit.places)-1]
	if _, err := h.journal.RecordFill(context.Background(), journal.FillObservation{OrderID: last(), AccountRef: exitAccount, Symbol: a221Symbol,
		Market: "kr", TradingDay: "2026-03-30", Side: "SELL", State: "CLOSED_FILLED", Terminal: true,
		Quantity: decimalText(pl.Intent.Quantity), FilledQuantity: decimalText(pl.Intent.Quantity),
		AveragePrice: decimalText(pl.Intent.Price), ObservedAt: h.clk.Now().Format(time.RFC3339)}); err != nil {
		t.Fatal(err)
	}
	if c := a221Observe(t, h, p.ID, map[string]float64{a221Symbol: 69000}); !reflect.DeepEqual(c.placed, []string{"005930 SELL x6"}) || c.cancels != 0 {
		t.Errorf("filled take-profit: placed %v cancels %d, want [005930 SELL x6] and no cancel", c.placed, c.cancels)
	}
	h2 := a218Harness(t, false, nil)
	p2, _ := a221Fixture(t, h2, "", "")
	a221Observe(t, h2, p2.ID, map[string]float64{a221Symbol: 70500})
	if c := a221Observe(t, h2, p2.ID, map[string]float64{a221Symbol: 67000}); !reflect.DeepEqual(c.placed, []string{"005930 SELL x10"}) || c.count("hold") != 0 {
		t.Errorf("no proposal: placed %v rows %v, want [005930 SELL x10] in the first cycle", c.placed, c.rows)
	}
}
