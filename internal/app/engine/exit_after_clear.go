package engine

// a221 — 치움 뒤 재판정. 작업 중 엔진 익절 매도를 취소한 관측 주기에 그 매도의 종결 증거가 이미 원장에 있으면, 그 주기 안에서
// 포지션을 원장에서 새로 읽어 같은 시세로 한 번 더 판정함(design D1 · D2 · D2b · D2c · D2d · D3-i).
// 이름의 「재판정」은 이 change 의 치움 뒤 재판정이고 a084 의 격리 재판정(managed.reJudge · 선택기 개정 도장)과 다름(D8).

import (
	"context"
	"strings"

	"github.com/JungHoonGhae/tossinvest-cli/internal/journal"
	"github.com/JungHoonGhae/tossinvest-cli/internal/riskcalc"
)

// admittedFloorOverlay 는 a150 admitted floor 가 저장 보호선보다 높으면 판정 입력 기준선을 그 값으로 올리고 원래 상태를 울타리로
// 돌려줌(메모리뿐 — 원장 무변). workingSet 과 치움 뒤 다시 읽기가 같은 유도 하나를 씀(D3-i, workingSet 에서 옮김 — 의미 무변).
func admittedFloorOverlay(p journal.Position, state journal.ExitState,
	protection journal.StrategyProtection) (journal.ExitState, *journal.ExitState) {
	var floorExpectedState *journal.ExitState
	if protection.Policy != nil && protection.PositionGeneration == p.InstanceSeq {
		if cmp, compareErr := riskcalc.CompareDecimal(protection.Risk.StopPrice, state.Baseline); compareErr == nil && cmp > 0 {
			previous := state
			floorExpectedState = &previous
			state.Baseline = protection.Risk.StopPrice
		}
	}
	return state, floorExpectedState
}

// closedOnReread 는 첫 판 청소가 이 주기에 취소 접수 확정한 매도들이 그 사이 종결로 빠졌는지 원장만 다시 읽어 봄(D1 · D2b).
// 읽기 전용 — 해제 · 원장 쓰기 · 브로커 호출 0. 읽기 실패 · 남은 매도 · 첫 읽기에 없던 주문 · 미종결 · 허용식 거짓은 전부 거짓(보류).
func (o *ExitObserver) closedOnReread(ctx context.Context, m managed, withPending bool,
	first []journal.LiveOrder, cancelled map[string]bool) bool {
	seen := make(map[string]bool, len(first))
	for _, order := range first {
		seen[order.OrderID] = true
	}
	live, err := o.opts.Journal.LiveOrdersForSymbol(ctx, o.opts.AccountRef, m.position.Market, m.position.Symbol)
	if err != nil {
		return false
	}
	for _, order := range live {
		if cancelled[order.OrderID] || !seen[order.OrderID] {
			return false
		}
	}
	unsettled, err := o.opts.Submit.UnsettledOnSymbol(ctx, m.position.Market, m.position.Symbol)
	if err != nil || len(unsettled) > 0 {
		return false
	}
	if !withPending || !m.state.Pending() {
		return true
	}
	// 목록에서 빠짐만으로는 치움이 아님 — 발의 intent 의 주문별 종결 증거를 해제와 같은 허용식으로 봄(해제는 재판정 판이 HEAD 경로로).
	intentID := strings.TrimSpace(m.state.PendingIntentID)
	if intentID == "" {
		return false
	}
	facts, err := o.opts.Journal.ExitIntentAttempts(ctx, intentID)
	return err == nil && facts.Verdict.ClearsTheProposal()
}

// markAfterClear 는 첫 판 보류 기록이 커밋된 뒤 그 포지션을 이 주기 치움 뒤 재판정 대상으로 표시함(D2).
func (o *ExitObserver) markAfterClear(positionID string) {
	if o.afterClearMarks == nil {
		o.afterClearMarks = map[string]bool{}
	}
	o.afterClearMarks[positionID] = true
}

// judgeAfterClear 는 표시된 포지션만 원장에서 새로 읽어 같은 시세로 한 번 더 판정함(D2). ObserveOnce 의 포지션 순회 뒤 ·
// reportSourceAge · settleUnobserved 앞에서 한 번 — cycle.Judged · noteJudged · giveback 은 다시 세지 않음(D5).
// 표시는 여기서 비움(주기 끝에 남지 않음). 재판정 안에서는 재확인 · 표시가 없으므로 포지션당 최대 한 번.
func (o *ExitObserver) judgeAfterClear(ctx context.Context, states []managed, quotes map[string]observedQuote,
	observation cycleObservation, cycle *ExitCycle) {
	marks := o.afterClearMarks
	o.afterClearMarks = nil
	for _, first := range states {
		if !marks[first.position.ID] {
			continue
		}
		fresh, ok := o.rereadAfterClear(ctx, first)
		if !ok || !rereadMoved(first, fresh) {
			continue
		}
		quote, ok := quotes[strings.ToUpper(strings.TrimSpace(fresh.position.Symbol))]
		if !ok {
			continue
		}
		o.judgingAfterClear = true
		err := o.judge(ctx, fresh, quote, observation, cycle)
		o.judgingAfterClear = false
		if err != nil && cycle.Err == nil {
			cycle.Err = err
		}
	}
}

// rereadMoved 는 D2c — 새로 읽은 발의 또는 보유 수량이 첫 판 입력과 다를 때만 참. 같으면 판정 입력이 같아 DecisionID 가 같고
// 기록이 말없이 끝나며 그 앞에서 지연 타이머 · 연속 계수를 지우므로 재판정하지 않음. 수량 비교 실패는 「같음」(보류 쪽).
func rereadMoved(first, fresh managed) bool {
	if fresh.state.PendingAction != first.state.PendingAction {
		return true
	}
	cmp, err := riskcalc.CompareDecimal(fresh.position.Quantity, first.position.Quantity)
	return err == nil && cmp != 0
}

// rereadAfterClear 는 치움 뒤 재판정할 포지션 하나를 원장에서 새로 읽음(D3-i). workingSet 과 같은 판정 함수(isZeroQuantity ·
// ExitEligible · strategyProtectionMatchesExit · 격리 · managedPolicyIdentity · admittedFloorOverlay)를 쓰되, workingSet 에서 쓰기 ·
// 경보가 나는 갈래(상태 열기 · 손상/신원 격리 쓰기 · 보호 대사 · 미관리 경보 · 보호 대조 오류)나 격리를 만나면 거짓 — 재판정하지 않고
// 보류(그 쓰기 · 경보는 다음 주기 workingSet 이 지금처럼 함). 원장 쓰기 · 알림 · markHeld · cycle 접근 0(미관측 집계 무변, r1 P1-1).
func (o *ExitObserver) rereadAfterClear(ctx context.Context, first managed) (managed, bool) {
	positions, err := o.opts.Journal.Positions(ctx, o.opts.AccountRef)
	if err != nil {
		return managed{}, false
	}
	var p journal.Position
	found := false
	for _, candidate := range positions {
		if candidate.ID == first.position.ID {
			p, found = candidate, true
			break
		}
	}
	// 세대가 바뀌었으면 같은 시세로 다시 판정할 전제가 깨짐.
	if !found || p.InstanceSeq != first.position.InstanceSeq ||
		p.State == journal.PositionClosed || isZeroQuantity(p.Quantity) || !p.ExitEligible() {
		return managed{}, false
	}
	results, err := o.opts.Journal.OpenExitStateResults(ctx, o.opts.AccountRef)
	if err != nil {
		return managed{}, false
	}
	var result journal.ExitStateResult
	found = false
	for _, candidate := range results {
		if candidate.State.PositionID == p.ID {
			result, found = candidate, true
			break
		}
	}
	if !found || result.Corruption != nil {
		return managed{}, false
	}
	state := result.State
	var protection journal.StrategyProtection
	if !p.Adopted() {
		protection, _, err = o.opts.Journal.StrategyProtectionForPosition(ctx, p)
		if err != nil || (!protection.Legacy && !strategyProtectionMatchesExit(protection, p, state)) {
			return managed{}, false
		}
	}
	if _, active, err := o.opts.Journal.ActiveExitSnapshotQuarantine(ctx, p.ID, p.InstanceSeq); err != nil || active {
		return managed{}, false
	}
	identity, err := managedPolicyIdentity(state, p.Adopted())
	if err != nil {
		return managed{}, false
	}
	state, floorExpectedState := admittedFloorOverlay(p, state, protection)
	return managed{position: p, state: state, policyIdentity: identity, floorExpectedState: floorExpectedState}, true
}
