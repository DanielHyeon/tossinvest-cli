package engine

import (
	"context"

	"github.com/JungHoonGhae/tossinvest-cli/internal/journal"
)

// ClearStreakForTest 는 포지션 하나의 연속 치움 실패 셈임(a221 D2d — 재판정 판이 다시 세지 않는지). TESTS ONLY.
func (o *ExitObserver) ClearStreakForTest(positionID string) int {
	if s := o.clearStreak[positionID]; s != nil {
		return s.failures
	}
	return 0
}

// DelayRunningForTest 는 포지션의 청산 지연 타이머가 돌고 있는지임(a221 D2c — 재판정 생략이 타이머를 지우지 않는지). TESTS ONLY.
func (o *ExitObserver) DelayRunningForTest(positionID string) bool {
	_, running := o.delayedSince[positionID]
	return running
}

// AfterClearMarksForTest 는 주기 끝에 남은 치움 뒤 재판정 표시 수임(a221 D2 — 재판정 안에서 표시하지 않는지, r2 P3-1). TESTS ONLY.
func (o *ExitObserver) AfterClearMarksForTest() int { return len(o.afterClearMarks) }

// ClosedOnRereadForTest 는 첫 판 읽기 전용 재확인을 바로 부름(a221 D2b — 허용식). orders 는 첫 읽기 목록이자 이 주기에 취소한 매도.
// TESTS ONLY.
func (o *ExitObserver) ClosedOnRereadForTest(ctx context.Context, p journal.Position, st journal.ExitState, withPending bool,
	orders []string) bool {
	first := make([]journal.LiveOrder, 0, len(orders))
	cancelled := map[string]bool{}
	for _, id := range orders {
		first = append(first, journal.LiveOrder{OrderID: id})
		cancelled[id] = true
	}
	return o.closedOnReread(ctx, managed{position: p, state: st}, withPending, first, cancelled)
}
