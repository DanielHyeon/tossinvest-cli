package engine_test

// a221 4.1 — 변이 원장에서 살아남은 갈래(M14 · M15 · M16 · M18)를 못 박는 시험. 설계 시험 번호 밖(FLM 에서 찾은 갈래)이며
// 각 시험은 그 갈래가 없을 때 달라지는 관측(손절 · 보류 행 수 · 주기 오류)을 단언함. 합성 값만 — 가짜 제출자 · 임시 원장.

import (
	"context"
	"fmt"
	"reflect"
	"testing"

	"github.com/JungHoonGhae/tossinvest-cli/internal/exitpolicy"
	"github.com/JungHoonGhae/tossinvest-cli/internal/journal"
)

// M15 — 첫 읽기 뒤에 나타난 엔진 매도가 있으면 재확인은 치움이 아님: 그 주기 보류 행 하나 · 손절 0(그 매도를 아직 다루지 않았음).
// 새 매도는 첫 판 치우기의 첫 UnsettledOnSymbol 호출(작업 중 목록을 읽은 바로 뒤)에서 넣음.
func TestA221AnOrderAfterTheFirstReadKeepsTheHold(t *testing.T) {
	h := a218Harness(t, false, nil)
	p, _ := a221Fixture(t, h, "", "")
	a221Arm(t, h, p.ID, 72100)
	calls := 0
	h.submit.unsettled = func(_ context.Context, _, symbol string) ([]journal.AttemptRecord, error) {
		if symbol == a221Symbol {
			if calls++; calls == 1 {
				h.a094RecordSell("a221-after-read", 1, 73000, journal.StateConfirmed)
			}
		}
		return nil, nil
	}
	c2 := a221Observe(t, h, p.ID, map[string]float64{a221Symbol: 69000})
	// 고정물: 첫 판 치우기는 익절 하나만 취소했고(새 매도는 첫 읽기에 없었음) 새 매도는 아직 작업 중. 재확인은 그 매도를 보고
	// UnsettledOnSymbol 앞에서 멈추므로 두 번째 호출은 없음(calls == 1) — 멈춘 자리가 바로 이 갈래임.
	live, err := h.journal.LiveOrdersForSymbol(context.Background(), exitAccount, "kr", a221Symbol)
	if c2.cancels != 1 || calls != 1 || err != nil || len(live) != 1 {
		t.Fatalf("fixture: cancels = %d unsettled calls = %d live = %v err = %v — want the take-profit cancelled and the new sell working",
			c2.cancels, calls, live, err)
	}
	if len(c2.placed) != 0 || !reflect.DeepEqual(c2.rows, []string{"hold"}) {
		t.Errorf("c2 placed = %v rows = %v, want no stop and one hold — an order the first read did not see is not cleared", c2.placed, c2.rows)
	}
}

// M14 — 이 주기에 취소한 매도가 종결 증거 없이 아직 작업 중 목록에 있으면 재확인은 치움이 아님(발의 intent 의 판정이 「풀어도 됨」 이어도):
// 5d 모양(무장 발의 + 다른 intent 의 매도)에서 그 매도가 취소 전에 일부 체결되고(보유 수량 변함 → D2c 가 재판정을 막지 않음) 종결 기록은 없음.
func TestA221ACancelledSellStillWorkingKeepsTheHold(t *testing.T) {
	h := a218Harness(t, false, nil)
	p := h.entry(a221Symbol, "10", "70000", "68000", "70000")
	a221Observe(t, h, p.ID, map[string]float64{a221Symbol: 70100})
	h.a094ArmOn(p, a221Symbol, "exit-tp-armed", string(exitpolicy.ActionRatchetPartial))
	h.a094RecordSell("old-sell", 4, 72000, journal.StateConfirmed)
	h.submit.settle = func(orderID string) {
		if _, err := h.journal.RecordFill(context.Background(), journal.FillObservation{OrderID: orderID, AccountRef: exitAccount,
			Symbol: a221Symbol, Market: "kr", TradingDay: "2026-03-30", Side: "SELL", State: "PARTIALLY_FILLED", Terminal: false,
			Quantity: "4", FilledQuantity: "2", AveragePrice: "72000", ObservedAt: h.clk.Now().Format("2006-01-02T15:04:05Z07:00")}); err != nil {
			t.Fatalf("partial fill of %s: %v", orderID, err)
		}
	}
	c2 := a221Observe(t, h, p.ID, map[string]float64{a221Symbol: 67900})
	if c2.cancels != 1 {
		t.Fatalf("fixture: cancels = %d, want the other intent's sell cancelled", c2.cancels)
	}
	if got := a221Quantity(t, h, p.ID); got != "8" {
		t.Fatalf("fixture: quantity after the partial fill = %s, want 8 (the re-read must see a moved quantity)", got)
	}
	if len(c2.placed) != 0 || !reflect.DeepEqual(c2.rows, []string{"hold"}) {
		t.Errorf("c2 placed = %v rows = %v, want no stop and one hold — a cancelled sell without its closing record is not cleared", c2.placed, c2.rows)
	}
}

// M16 — 첫 판 보류 뒤 · 재판정 앞에 그 포지션이 (재판정 대상 아닌) 격리에 들어가면 재판정하지 않음: 보류 행 하나 · 손절 0 · 주기 오류 0.
// 격리는 종목 순서상 뒤 포지션(035720)의 손절 치우기 중에 넣음(시험 5c 와 같은 자리).
func TestA221AQuarantineAfterTheHoldStopsTheReJudgement(t *testing.T) {
	ctx := context.Background()
	h := a218Harness(t, false, nil)
	p, _ := a221Fixture(t, h, "", "")
	h.entry("035720", "10", "70000", "68000", "70000")
	a221Arm(t, h, p.ID, 72100)
	injected := false
	h.submit.unsettled = func(_ context.Context, _, symbol string) ([]journal.AttemptRecord, error) {
		if symbol == "035720" && !injected {
			if _, err := h.journal.QuarantineExitSnapshot(ctx, p.ID, p.InstanceSeq, journal.QuarantineReasonAmbiguousRecovery, "a221 synthetic"); err != nil {
				t.Fatal(err)
			}
			injected = true
		}
		return nil, nil
	}
	c2 := a221Observe(t, h, p.ID, map[string]float64{a221Symbol: 69000, "035720": 67000})
	q, active, err := h.journal.ActiveExitSnapshotQuarantine(ctx, p.ID, p.InstanceSeq)
	if !injected || c2.cancels != 1 || err != nil || !active || q.NeedsReJudgement() {
		t.Fatalf("fixture: injected=%v cancels=%d active=%v needs=%v err=%v", injected, c2.cancels, active, q.NeedsReJudgement(), err)
	}
	if !reflect.DeepEqual(c2.placed, []string{"035720 SELL x10"}) || !reflect.DeepEqual(c2.rows, []string{"hold"}) || c2.cycle.Err != nil {
		t.Errorf("c2 placed = %v rows = %v err = %v, want only the other stop, one hold and no error", c2.placed, c2.rows, c2.cycle.Err)
	}
}

// M18 — 재판정 판의 오류는 주기 오류로 남음(첫 판 judge 오류와 같은 규칙 — 첫 오류 보존). 첫 판 재확인 뒤 · 재판정 앞에 같은 주문 번호를
// 다른 intent 도 접수 확정한 것으로 만들면(계좌 범위 신원 가드) 재판정 판의 치우기가 작업 중 목록을 읽지 못함.
func TestA221AReJudgementErrorIsTheCycleError(t *testing.T) {
	ctx := context.Background()
	h := a218Harness(t, false, nil)
	p, last := a221Fixture(t, h, "", "")
	h.entry("035720", "10", "70000", "68000", "70000")
	a221Arm(t, h, p.ID, 72100)
	tp := last()
	injected := false
	h.submit.unsettled = func(_ context.Context, _, symbol string) ([]journal.AttemptRecord, error) {
		if symbol == "035720" && !injected {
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
			for _, step := range []error{attempt.MarkDispatchStarted(ctx), attempt.MarkAcked(ctx, tp),
				attempt.Settle(ctx, journal.StateConfirmed, "broker_accepted", "")} {
				if step != nil {
					t.Fatalf("shadow owner: %v", step)
				}
			}
			injected = true
		}
		return nil, nil
	}
	c2 := a221Observe(t, h, p.ID, map[string]float64{a221Symbol: 69000, "035720": 67000})
	if !injected || c2.cancels != 1 {
		t.Fatalf("fixture: injected=%v cancels=%d", injected, c2.cancels)
	}
	if c2.cycle.Err == nil {
		t.Errorf("c2 err = nil, want the re-judgement's working-order read failure (placed %v rows %v)", c2.placed, c2.rows)
	}
	if !reflect.DeepEqual(c2.placed, []string{"035720 SELL x10"}) {
		t.Errorf("c2 placed = %v, want only the other position's stop", c2.placed)
	}
}

// a221Quantity 는 원장의 포지션 보유 수량임(고정물 단언용).
func a221Quantity(t *testing.T, h *exitHarness, id string) string {
	t.Helper()
	positions, err := h.journal.Positions(context.Background(), exitAccount)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range positions {
		if p.ID == id {
			return p.Quantity
		}
	}
	return ""
}
