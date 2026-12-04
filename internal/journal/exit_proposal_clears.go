package journal

// ClearsTheProposal 은 청소가 무장된 발의를 풀어도 되는 판정임 — 입증된 비수용 · attempt 없음이거나, 접수 확정 주문이 전부
// 종결 증거를 가짐(ORDERS_CLOSED). 매도의 취소 접수만으로는 참이 아님(a094 D−4.3).
// a221 D2b: 해제 트랜잭션(ReleaseClearedExitProposal)과 엔진의 첫 판 읽기 전용 재확인이 이 판정 하나를 함께 씀 — 판정 둘 금지.
func (v ExitIntentVerdict) ClearsTheProposal() bool {
	return v.releasesUnaccepted() || v == ExitIntentOrdersClosed
}
