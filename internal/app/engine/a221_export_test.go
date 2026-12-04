package engine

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
