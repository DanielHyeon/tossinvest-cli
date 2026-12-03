package engine_test

// a217 — REAPPLY 의 엔진 쪽 시험. design §4-8(다음 주기 새 표) · §4-15(사본 뒤 부분익절 없음) · §10 G1 시험 18(openState 경로 늦은 판정 거부) ·
// G3 시험 20~22(유지/하향 capability · 확인 · 3 초). 실제 journal · 실제 관측 루프, 브로커 면만 가짜. 합성 값(편입 10000 · 손절 9500).

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/app/engine"
	"github.com/JungHoonGhae/tossinvest-cli/internal/domain"
	"github.com/JungHoonGhae/tossinvest-cli/internal/exitpolicy"
	"github.com/JungHoonGhae/tossinvest-cli/internal/journal"
	"github.com/JungHoonGhae/tossinvest-cli/internal/positionpolicy"
)

const a217Symbol = "999217"

// a217HookPrices 는 관측 루프의 가격 읽기 직전(작업 집합을 읽은 뒤 · 판정 기록 전)에 한 번 hook 을 돌림 — 그 창에 REAPPLY 를 끼움.
type a217HookPrices struct {
	inner engine.PriceReader
	hook  func()
}

func (p *a217HookPrices) Prices(ctx context.Context, symbols []string) ([]domain.Quote, error) {
	if hook := p.hook; hook != nil {
		p.hook = nil
		hook()
	}
	return p.inner.Prices(ctx, symbols)
}

func a217Harness(t *testing.T) (*exitHarness, *a217HookPrices) {
	t.Helper()
	hooked := &a217HookPrices{}
	h := newExitHarness(t, func(options *engine.ExitObserverOptions) {
		hooked.inner = options.Prices
		options.Prices = hooked
	})
	return h, hooked
}

// a217Adopt 는 보유를 접어 넣고 정책 ID 를 가진 편입 기록을 남김(exit 행은 다음 관측 주기의 openState 가 엶).
func a217Adopt(t *testing.T, h *exitHarness, policyID string) journal.Position {
	t.Helper()
	ctx := context.Background()
	watermark, err := h.journal.FillWatermark(ctx, a217Symbol)
	if err != nil {
		t.Fatal(err)
	}
	fold, err := h.journal.ApplyPositionAdjustment(ctx, journal.AdjustmentRequest{
		AccountRef: exitAccount, Market: "kr", Symbol: a217Symbol, Kind: journal.AdjustmentExternal,
		ExpectedPrevQuantity: "0", ExpectedFillWatermark: watermark, NewQuantity: "10", NewAvgPrice: "9000",
		BrokerAsOf: h.clk.Now().Format("2006-01-02T15:04:05Z07:00"), Evidence: "a217 fixture",
	})
	if err != nil {
		t.Fatalf("fold: %v", err)
	}
	if _, err := h.journal.AdoptPosition(ctx, journal.AdoptionRequest{
		PositionID: fold.Position.ID, Symbol: a217Symbol, Market: "kr", Quantity: "10", CostBasis: "9000",
		ObservedPrice: "10000", SyntheticStop: "9500", ObservedAt: journal.RFC3339(h.clk.Now()), ExitPolicyID: policyID,
	}); err != nil {
		t.Fatalf("adopt: %v", err)
	}
	return fold.Position
}

func a217Service(t *testing.T, h *exitHarness) *engine.PositionPolicyCommandService {
	t.Helper()
	service, err := engine.NewPositionPolicyCommandService(&engine.Context{Journal: h.journal}, h.clk)
	if err != nil {
		t.Fatal(err)
	}
	return service
}

func a217ReapplyRequest(t *testing.T, h *exitHarness, positionID, target string, lower bool) positionpolicy.Request {
	t.Helper()
	state, err := h.journal.PositionPolicy(context.Background(), positionID)
	if err != nil {
		t.Fatal(err)
	}
	req := positionpolicy.Request{PositionID: positionID, ExpectedGeneration: state.AdoptionGeneration,
		ExpectedVersion: state.Version, Action: positionpolicy.ActionReapply, PolicyID: target,
		Actor: positionpolicy.ActorLocalOperator, Reason: positionpolicy.ReasonPolicyReapply}
	if lower {
		req.Reapply = &positionpolicy.ReapplyRequest{LowerProtection: true}
	}
	return req
}

// a217ReapplyNow 는 콘솔이 하는 순서(엔진 서비스 Preview → Apply)로 유지 REAPPLY 하나를 적용함.
func a217ReapplyNow(t *testing.T, h *exitHarness, service *engine.PositionPolicyCommandService, positionID, target string) {
	t.Helper()
	ctx := context.Background()
	preview, err := service.Preview(ctx, a217ReapplyRequest(t, h, positionID, target, false))
	if err != nil {
		t.Fatalf("REAPPLY preview: %v", err)
	}
	if _, err := service.Apply(ctx, positionpolicy.ApplyRequest{Capability: preview.Capability}); err != nil {
		t.Fatalf("REAPPLY apply: %v", err)
	}
}

func a217Observe(t *testing.T, h *exitHarness, price float64) engine.ExitCycle {
	t.Helper()
	h.quote(a217Symbol, price)
	return h.observe()
}

func a217NotQuarantined(t *testing.T, h *exitHarness, p journal.Position) {
	t.Helper()
	if _, active, err := h.journal.ActiveExitSnapshotQuarantine(context.Background(), p.ID, p.InstanceSeq); err != nil || active {
		t.Fatalf("position quarantined after REAPPLY: active=%v err=%v", active, err)
	}
}

// design §4-8: REAPPLY 커밋 뒤 다음 관측 주기가 새 정책 표로 판정(격리 없이, 재기동 없이).
func TestA217NextCycleJudgesWithTheReappliedLadder(t *testing.T) {
	h, _ := a217Harness(t)
	p := a217Adopt(t, h, exitpolicy.CommonLadderBalanced)
	if cycle := a217Observe(t, h, 10120); cycle.Err != nil || cycle.Proposed != 0 {
		t.Fatalf("opening cycle: %+v", cycle)
	}
	a217ReapplyNow(t, h, a217Service(t, h), p.ID, exitpolicy.CommonLadderHybrid50)
	// 10260 = +2.6%: BALANCED 면 rung1(2.5%) 부분익절 25% 발의 · 보호선 10100, HYBRID_50 이면 rung0(1.8%) 발의 없음 · 보호선 10000.
	cycle := a217Observe(t, h, 10260)
	if cycle.Err != nil || cycle.Proposed != 0 {
		t.Fatalf("next cycle after REAPPLY: err=%v proposed=%d", cycle.Err, cycle.Proposed)
	}
	state := h.state(p.ID)
	if state.PolicyID != exitpolicy.CommonLadderHybrid50 || state.ActiveRung != 0 || state.Baseline != "10000" ||
		state.SnapshotStatus != journal.SnapshotStatusEvaluated {
		t.Fatalf("judged state = policy %s rung %d baseline %s status %s", state.PolicyID, state.ActiveRung,
			state.Baseline, state.SnapshotStatus)
	}
	a217NotQuarantined(t, h, p)
}

// design §4-15: 편입 HYBRID_50 → 사본 REAPPLY 뒤에는 부분익절 발의가 없음(보호선은 같은 표대로 올라감).
func TestA217FloorOnlyCopyTakesNoPartialAfterReapply(t *testing.T) {
	h, _ := a217Harness(t)
	p := a217Adopt(t, h, exitpolicy.CommonLadderHybrid50)
	if cycle := a217Observe(t, h, 10190); cycle.Err != nil || cycle.Proposed != 0 {
		t.Fatalf("opening cycle: %+v", cycle)
	}
	a217ReapplyNow(t, h, a217Service(t, h), p.ID, exitpolicy.CommonLadderHybrid50AdoptedFloorOnly)
	cycle := a217Observe(t, h, 10310) // HYBRID_50 이면 rung1 부분익절 25%.
	if cycle.Err != nil || cycle.Proposed != 0 || len(h.submit.places) != 0 {
		t.Fatalf("copy cycle: err=%v proposed=%d places=%d", cycle.Err, cycle.Proposed, len(h.submit.places))
	}
	if state := h.state(p.ID); state.PolicyID != exitpolicy.CommonLadderHybrid50AdoptedFloorOnly ||
		state.ActiveRung != 1 || state.Baseline != "10120" {
		t.Fatalf("copy state = policy %s rung %d baseline %s", state.PolicyID, state.ActiveRung, state.Baseline)
	}
	a217NotQuarantined(t, h, p)
}

// design §10 G1 시험 18 · M2: openState 로 시작한 주기(그 주기에 exit 행을 엶)에 REAPPLY(사본 대상)가 끼면 그 판정은
// 거부되고 옛 HYBRID_50 부분익절은 무장되지 않음. lifecycle 행이 없던 포지션(version 0 → 1)이라 「행 없음 → nil」 변이도 여기서 걸림.
func TestA217OpenStateCycleJudgementIsRefusedWhenAReapplyLandsBeforeItIsRecorded(t *testing.T) {
	h, hooked := a217Harness(t)
	p := a217Adopt(t, h, exitpolicy.CommonLadderHybrid50)
	service := a217Service(t, h)
	hooked.hook = func() { a217ReapplyNow(t, h, service, p.ID, exitpolicy.CommonLadderHybrid50AdoptedFloorOnly) }
	cycle := a217Observe(t, h, 10310)
	if hooked.hook != nil {
		t.Fatal("the REAPPLY hook never ran — the openState window was not exercised")
	}
	if !errors.Is(cycle.Err, journal.ErrExitLifecycleStale) || cycle.Proposed != 0 || len(h.submit.places) != 0 {
		t.Fatalf("openState cycle: err=%v proposed=%d places=%d, want the stale-lifecycle refusal and nothing armed",
			cycle.Err, cycle.Proposed, len(h.submit.places))
	}
	state := h.state(p.ID)
	if state.PolicyID != exitpolicy.CommonLadderHybrid50AdoptedFloorOnly || state.Pending() ||
		state.Baseline != "9500" || state.SnapshotStatus != journal.SnapshotStatusSeed {
		t.Fatalf("after the refused judgement: policy %s pending %q baseline %s status %s", state.PolicyID,
			state.PendingAction, state.Baseline, state.SnapshotStatus)
	}
	// 다음 주기는 새 행(사본)으로 다시 판정 — 부분익절 없음, 보호선은 사본 표대로 10120.
	next := a217Observe(t, h, 10310)
	if next.Err != nil || next.Proposed != 0 {
		t.Fatalf("next cycle: err=%v proposed=%d", next.Err, next.Proposed)
	}
	if state := h.state(p.ID); state.ActiveRung != 1 || state.Baseline != "10120" {
		t.Fatalf("next cycle state: rung %d baseline %s", state.ActiveRung, state.Baseline)
	}
	a217NotQuarantined(t, h, p)
}

// M2 · M7: 작업 집합(OpenExitStateResults) 경로로 시작한 주기도 같은 거부 — 생산 기록자(record)가 version 을 싣는다는 고정.
func TestA217WorkingSetCycleJudgementIsRefusedWhenAReapplyLandsBeforeItIsRecorded(t *testing.T) {
	h, hooked := a217Harness(t)
	p := a217Adopt(t, h, exitpolicy.CommonLadderHybrid50)
	if cycle := a217Observe(t, h, 10190); cycle.Err != nil {
		t.Fatalf("opening cycle: %v", cycle.Err)
	}
	service := a217Service(t, h)
	hooked.hook = func() { a217ReapplyNow(t, h, service, p.ID, exitpolicy.CommonLadderHybrid50AdoptedFloorOnly) }
	cycle := a217Observe(t, h, 10310)
	if !errors.Is(cycle.Err, journal.ErrExitLifecycleStale) || cycle.Proposed != 0 || len(h.submit.places) != 0 {
		t.Fatalf("working-set cycle: err=%v proposed=%d places=%d", cycle.Err, cycle.Proposed, len(h.submit.places))
	}
	if state := h.state(p.ID); state.PolicyID != exitpolicy.CommonLadderHybrid50AdoptedFloorOnly || state.Pending() ||
		state.Baseline != "10000" {
		t.Fatalf("after the refused judgement: policy %s pending %q baseline %s", state.PolicyID, state.PendingAction, state.Baseline)
	}
}

// a217LoweringFixture: 편입 RUNNER(부분익절 0) 고점 +4.6% → rung1 · 보호선 10200. HYBRID_50 으로 바꾸면 P_new 10120 — 하향 선택이 생김.
func a217LoweringFixture(t *testing.T) (*exitHarness, *engine.PositionPolicyCommandService, journal.Position) {
	t.Helper()
	h, _ := a217Harness(t)
	p := a217Adopt(t, h, exitpolicy.CommonLadderRunner)
	if cycle := a217Observe(t, h, 10460); cycle.Err != nil || cycle.Proposed != 0 {
		t.Fatalf("fixture cycle: %+v", cycle)
	}
	if state := h.state(p.ID); state.ActiveRung != 1 || state.Baseline != "10200" {
		t.Fatalf("fixture state: rung %d baseline %s", state.ActiveRung, state.Baseline)
	}
	return h, a217Service(t, h), p
}

func a217AuditApproved(t *testing.T, h *exitHarness, positionID string) string {
	t.Helper()
	audit, err := h.journal.PositionPolicyAudit(context.Background(), positionID)
	if err != nil || len(audit) != 1 {
		t.Fatalf("audit = %+v err=%v", audit, err)
	}
	return audit[0].AfterJSON
}

// G3 시험 20: 유지 capability 는 확인을 보내도 보호선을 내리지 않음(브라우저 confirm 이 하향을 정하지 못함). 대기 없음.
func TestA217KeepCapabilityNeverLowersEvenWhenConfirmed(t *testing.T) {
	h, service, p := a217LoweringFixture(t)
	ctx := context.Background()
	keep, err := service.Preview(ctx, a217ReapplyRequest(t, h, p.ID, exitpolicy.CommonLadderHybrid50, false))
	if err != nil {
		t.Fatal(err)
	}
	if keep.Reapply == nil || !keep.Reapply.LoweringAvailable || keep.Reapply.ComputedProtection != "10120" ||
		keep.Reapply.AppliedProtection != "10200" {
		t.Fatalf("keep preview = %+v", keep.Reapply)
	}
	if _, err := service.Apply(ctx, positionpolicy.ApplyRequest{Capability: keep.Capability, Confirmed: true}); err != nil {
		t.Fatal(err)
	}
	if state := h.state(p.ID); state.Baseline != "10200" || state.PolicyID != exitpolicy.CommonLadderHybrid50 {
		t.Fatalf("keep applied: baseline %s policy %s", state.Baseline, state.PolicyID)
	}
	if after := a217AuditApproved(t, h, p.ID); !strings.Contains(after, `"lower_protection_approved":false`) {
		t.Fatalf("audit after = %s", after)
	}
}

// G3 시험 21: 하향 capability 는 확인 없이 거부(ErrConfirmationRequired)하고 소비하지 않음 — 같은 capability 로 확인하면 적용.
func TestA217LowerCapabilityRequiresConfirmationAndIsNotConsumedWithoutIt(t *testing.T) {
	h, service, p := a217LoweringFixture(t)
	ctx := context.Background()
	lower, err := service.Preview(ctx, a217ReapplyRequest(t, h, p.ID, exitpolicy.CommonLadderHybrid50, true))
	if err != nil {
		t.Fatal(err)
	}
	if lower.Reapply == nil || !lower.Reapply.LowerProtection || lower.Reapply.AppliedProtection != "10120" {
		t.Fatalf("lower preview = %+v", lower.Reapply)
	}
	h.clk.Advance(3*time.Second + time.Millisecond)
	if _, err := service.Apply(ctx, positionpolicy.ApplyRequest{Capability: lower.Capability}); !errors.Is(err, positionpolicy.ErrConfirmationRequired) {
		t.Fatalf("unconfirmed lower err = %v", err)
	}
	if state := h.state(p.ID); state.Baseline != "10200" || state.PolicyID != exitpolicy.CommonLadderRunner {
		t.Fatalf("unconfirmed lower changed the row: baseline %s policy %s", state.Baseline, state.PolicyID)
	}
	if _, err := service.Apply(ctx, positionpolicy.ApplyRequest{Capability: lower.Capability, Confirmed: true}); err != nil {
		t.Fatalf("confirmed lower with the same capability: %v", err)
	}
	if state := h.state(p.ID); state.Baseline != "10120" {
		t.Fatalf("lowered baseline = %s", state.Baseline)
	}
	if after := a217AuditApproved(t, h, p.ID); !strings.Contains(after, `"lower_protection_approved":true`) {
		t.Fatalf("audit after = %s", after)
	}
}

// G3 시험 22: 하향 capability 는 3 초 전이면 ErrCapabilityTooEarly(확인이 있어도), 3 초 뒤 적용.
func TestA217LowerCapabilityWaitsThreeSeconds(t *testing.T) {
	h, service, p := a217LoweringFixture(t)
	ctx := context.Background()
	lower, err := service.Preview(ctx, a217ReapplyRequest(t, h, p.ID, exitpolicy.CommonLadderHybrid50, true))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.Apply(ctx, positionpolicy.ApplyRequest{Capability: lower.Capability, Confirmed: true}); !errors.Is(err, positionpolicy.ErrCapabilityTooEarly) {
		t.Fatalf("early lower err = %v", err)
	}
	if state := h.state(p.ID); state.Baseline != "10200" {
		t.Fatalf("early lower changed the baseline: %s", state.Baseline)
	}
	h.clk.Advance(3 * time.Second)
	if _, err := service.Apply(ctx, positionpolicy.ApplyRequest{Capability: lower.Capability, Confirmed: true}); err != nil {
		t.Fatalf("lower after 3s: %v", err)
	}
	if state := h.state(p.ID); state.Baseline != "10120" {
		t.Fatalf("lowered baseline = %s", state.Baseline)
	}
}

// 구현 리뷰 r1 R3: 확인 없는 하향은 하향 전용 오류(일반 확인 오류를 감싸 미소비 규칙은 같음).
func TestA217UnconfirmedLowerIsTheLoweringRefusal(t *testing.T) {
	h, service, p := a217LoweringFixture(t)
	lower, err := service.Preview(context.Background(), a217ReapplyRequest(t, h, p.ID, exitpolicy.CommonLadderHybrid50, true))
	if err != nil {
		t.Fatal(err)
	}
	h.clk.Advance(3*time.Second + time.Millisecond)
	_, err = service.Apply(context.Background(), positionpolicy.ApplyRequest{Capability: lower.Capability})
	if !errors.Is(err, positionpolicy.ErrLowerProtectionConfirmationRequired) || !errors.Is(err, positionpolicy.ErrConfirmationRequired) {
		t.Fatalf("unconfirmed lower err = %v", err)
	}
}
