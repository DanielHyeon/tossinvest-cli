package engine

// a218 — KR · US(a219)의 모든 관리 포지션에 고점을 따라 올라가는 손절 하한을 판정 입력에 겹침(engine overlay, a150 admitted floor 와 같은 계열).
//
// 하한 = max(비용 포함 본전, watermark × 0.98), watermark = max(저장 고점, 이번 관측가), 무장 = watermark ≥ 진입가 × 1.012(경계 포함),
// US 는 그에 더해 watermark ≥ 본전 × 1.007(a219 — 고점과 본전 사이 여유, 관측가와 하한 사이는 보장 안 함).
// 하한이 판정 입력 보호선보다 높고 이번 관측가보다 낮을 때만 올림(결정 ② — 켜는 순간 일괄 매도 없음). 정책 identity · 진입가 · 초기 손절 ·
// 고점 · rung · 익절 비율 · 저장 line 은 건드리지 않음 — 올린 값은 정상 판정 tx 로만 커밋되고 평가기의 max(이전, …) 로 단조가 지켜짐.
//
// 상수는 설정화하지 않음(사용자 결정 3 · ⓐ — 손절 % 설정화 보류와 같은 이유, 근거 데이터는 눌림 기록이 쌓음). KR 비용 모형상 본전 ≈ +0.50%
// 이라 +1.2% ~ +2.55% 구간의 하한은 본전이고, 그 위부터 고점 × 0.98 이 하한이 됨(evidence3 §6). US(DefaultModel)는 본전 ≈ +2.12% 라
// 실효 무장 ≈ +2.84%, 하한은 본전 구간을 지나 ≈ +4.21% 부터 고점 × 0.98(a219 design D2).

import (
	"github.com/JungHoonGhae/tossinvest-cli/internal/clock"
	"github.com/JungHoonGhae/tossinvest-cli/internal/exitpolicy"
	"github.com/JungHoonGhae/tossinvest-cli/internal/riskcalc"
)

const (
	// trailingFloorTrigger 는 무장 배율임 — watermark 수익률 +1.2% 이상(사용자 결정 3).
	trailingFloorTrigger = "1.012"
	// trailingFloorKeep 는 추적 배율임 — 고점에서 2.0% 아래(W 2.0%, 사용자 결정 3 · ⓐ).
	trailingFloorKeep = "0.98"
	// trailingFloorUSBreakEvenMargin 은 US 무장의 본전 여유 배율임 — watermark ≥ 비용 포함 본전 × 1.007(사용자 결정 U2, 2026-12-04 「1」).
	// KR 은 무장(+1.2%) 때 고점과 본전(≈ +0.50%) 사이가 약 0.7% 라 US 도 같은 수준의 틈을 두고 무장함 — 이번 관측으로 막 무장된 주기에는
	// 본전(하한)과 관측가 사이에 약 0.7% 틈이 생김. 저장 고점이 이미 여유 이상이던 포지션(배포 순간 등)은 관측가가 본전 바로 위일 수 있어 보장 안 함(design D2).
	trailingFloorUSBreakEvenMargin = "1.007"
)

// trailingFloorMark 는 이 주기에 a218 이 판정 입력에 한 일의 표지임(managed 의 한 필드). 영값 = a218 이 바꾼 것 없음.
type trailingFloorMark struct {
	// fitBaseline 은 표 교체 방어(checkLadderPolicyStillFits)의 비교값임 — a218 하한을 넣기 전 값(a150 이 올렸으면 그 값, D4 로 a150 을
	// 뺀 주기에도 a150 값 — design D2). D3 되돌림 값도 이것임. 비면 m.state.Baseline 과 비교함.
	fitBaseline string
	// raised 는 a218 하한이 이 주기 판정 입력 보호선을 올렸음 — D3(발의 · 복구 선택 검사와 되돌림)의 대상.
	raised bool
	// ownsFence 는 울타리(floorExpectedState)를 a218 이 세웠음 — 되돌릴 때 nil 로 돌림(a150 이 세운 울타리는 남김).
	ownsFence bool
}

// ladderFitBaseline 은 표 교체 방어가 rung lock 과 비교할 보호선임(design D2).
func (m managed) ladderFitBaseline() string {
	if m.trailing.fitBaseline != "" {
		return m.trailing.fitBaseline
	}
	return m.state.Baseline
}

// dropBreachedAdmittedFloor 는 a150 admitted floor 를 이미 깨진 저장 손절선 주기에서 뺌(design D4 · 결정 ③ · ⓑ — 토글 무관).
//
// workingSet 은 가격을 읽기 전에 admitted stop 으로 판정 입력을 올리고 울타리를 세움. 그 주기의 관측가가 저장 보호선 아래면, 울타리가 선
// 판정은 record 의 보류(ArmSuppressedFloorReconciliation)로 손절을 한 주기 미루고, pending 이 있으면 정리 갈래가 울타리를 깨 다음 주기로
// 넘어감(r1 P1-1). 그래서 그 주기는 a150 하한 · 울타리를 빼고 admitted floor 가 없는 포지션과 똑같이 판정해 같은 주기에 손절을 무장함.
// 울타리 사본은 상향 직전 행이라(workingSet L741) 그대로 되돌리면 a150 이 없는 경로와 바이트가 같음(edit-surface (사)).
func dropBreachedAdmittedFloor(m managed, quote observedQuote) managed {
	if m.floorExpectedState == nil {
		return m
	}
	// 평가기의 돌파와 같은 엄격 「<」 — 같으면 깨진 것이 아님. 비교가 안 되면 지금 동작 그대로 둠.
	if below, err := riskcalc.CompareDecimal(quote.Price, m.floorExpectedState.Baseline); err != nil || below >= 0 {
		return m
	}
	// 표 교체 방어의 비교값은 a150 이 올린 값 그대로 — 저장 보호선과 비교하면 「저장 < lock ≤ admitted」 포지션이 이 주기 거절돼
	// 손절이 무장되지 않음(r2 P3-1).
	m.trailing.fitBaseline = m.state.Baseline
	m.state = *m.floorExpectedState
	m.floorExpectedState = nil
	return m
}

// raiseTrailingFloor 는 KR · US 추적 하한을 판정 입력 보호선에 겹침(a218 design D1 · a219 D1). 토글 거짓 · 격리 재판정 주기 · KR · US 아님 · 무장 전 ·
// 하한이 보호선 이하 · 하한이 관측가 이상이면 m 을 그대로 돌려줌 — 그 경로는 OFF 와 같음.
func (o *ExitObserver) raiseTrailingFloor(m managed, quote observedQuote, breakEven string) managed {
	// 재판정 주기는 처음부터 뺌 — 한 번뿐인 재판정 기회를 울타리 충돌로 태우지 않음(D3, r1 P2-2).
	if !o.opts.TrailingFloor || m.reJudge {
		return m
	}
	// KR · US 만 — 알 수 없는 시장은 지금처럼 무동작(실제로는 judge 의 본전 계산이 먼저 거절함).
	market, err := clock.ParseMarket(m.position.Market)
	if err != nil || (market != clock.MarketKR && market != clock.MarketUS) {
		return m
	}
	watermark, armed, err := trailingFloorWatermark(m, quote, breakEven, market)
	if err != nil || !armed {
		return m
	}
	trail, err := exitpolicy.ScaledPrice(watermark, trailingFloorKeep)
	if err != nil {
		return m
	}
	// 본전도 평가기 표기로 — 하한 값 전체가 formatPrice 관례(D1, r2 P3-6). 재상향 고리가 없는 근거는 아래 수치 비교임.
	floorBreakEven, err := exitpolicy.ScaledPrice(breakEven, "1")
	if err != nil {
		return m
	}
	floor, err := riskcalc.MaxDecimal(floorBreakEven, trail)
	if err != nil {
		return m
	}
	// 하한이 지금 판정 입력(a150 이 올렸으면 그 값)보다 높을 때만 — 같은 값을 다시 계산하는 주기는 refresh 경로 그대로.
	if above, err := riskcalc.CompareDecimal(floor, m.state.Baseline); err != nil || above <= 0 {
		return m
	}
	// 이번 관측가보다 낮을 때만 — 하한 자신이 그 주기 돌파를 만들 수 없음(결정 ② · 5).
	if below, err := riskcalc.CompareDecimal(floor, quote.Price); err != nil || below >= 0 {
		return m
	}
	m.trailing.fitBaseline = m.state.Baseline
	if m.floorExpectedState == nil {
		// 울타리는 올리기 전 행 — 저널 tx 가 그 주기에 읽은 행과 비교해 달라졌으면 격리가 아니라 관측 충돌로 거절함(D2).
		previous := m.state
		m.floorExpectedState = &previous
		m.trailing.ownsFence = true
	}
	m.state.Baseline = floor
	m.trailing.raised = true
	return m
}

// trailingFloorWatermark 는 watermark = max(저장 고점, 관측가) 와 무장 여부(watermark ≥ 진입가 × 1.012, 경계 포함)를 냄.
// US 는 그에 더해 watermark ≥ 본전 × 1.007(경계 포함)이어야 무장함(a219 D2) — 하한 · 눌림 기록이 이 한 함수를 같이 씀.
// KR 은 본전을 읽지 않음(호출자가 빈 값을 넘겨도 됨). US 본전이 비거나 깨졌으면 오류 — 두 호출자 모두 「무장 안 됨」 으로 읽음.
func trailingFloorWatermark(m managed, quote observedQuote, breakEven string, market clock.Market) (string, bool, error) {
	watermark, err := riskcalc.MaxDecimal(m.state.HighWater, quote.Price)
	if err != nil {
		return "", false, err
	}
	trigger, err := exitpolicy.ScaledPrice(m.state.EntryPrice, trailingFloorTrigger)
	if err != nil {
		return "", false, err
	}
	cmp, err := riskcalc.CompareDecimal(watermark, trigger)
	if err != nil {
		return "", false, err
	}
	// KR · 진입 배율 미달은 여기서 끝 — KR 무장 식은 a218 그대로임.
	if market != clock.MarketUS || cmp < 0 {
		return watermark, cmp >= 0, nil
	}
	margin, err := exitpolicy.ScaledPrice(breakEven, trailingFloorUSBreakEvenMargin)
	if err != nil {
		return "", false, err
	}
	cmp, err = riskcalc.CompareDecimal(watermark, margin)
	if err != nil {
		return "", false, err
	}
	return watermark, cmp >= 0, nil
}

// trailingFloorMustYield 는 하한을 넣은 평가 결과로 그 주기에 하한을 빼야 하는지 판정함(design D3 — 하한은 발의 없는 주기에만 커밋).
//
//	(a) 실행 가능한 발의가 있음(보호 발의 · rung 승격 익절) — 하한 없이도 같은 발의가 나오므로 그 주기는 OFF 와 같이 무장함.
//	(b) 같은 저장 line 과 그 평가를 복구 선택에 넣으면 거부됨(RATCHET BREAKEVEN · 부분익절 전 — 다음 라인 Partial 의
//	    NextProtection 이 보호선을 따라감, 그리고 OFF 에도 거부되는 1.0R 통과 주기). 저널 tx 와 같은 입력(같은 열 · 같은 디코더).
func (o *ExitObserver) trailingFloorMustYield(m managed, snapshot exitpolicy.ExitLineSnapshot) bool {
	if !m.trailing.raised {
		return false
	}
	if !snapshot.ExecutableProposal().Zero() {
		return true
	}
	var saved *exitpolicy.ExitLineSnapshot
	if stored := m.state.Snapshot.Snapshot; stored != nil {
		line := stored.Line
		saved = &line
	}
	_, _, err := exitpolicy.SelectRecoverySnapshot(saved, snapshot)
	return err != nil
}

// withoutTrailingFloor 는 a218 이 바꾼 것만 되돌린 managed 임 — a150 값 · 울타리는 남김(design D3, 시험 18).
func (m managed) withoutTrailingFloor() managed {
	m.state.Baseline = m.trailing.fitBaseline
	if m.trailing.ownsFence {
		m.floorExpectedState = nil
	}
	m.trailing.raised, m.trailing.ownsFence = false, false
	return m
}
