package positionpolicy

// a217 — REAPPLY 계획(PlanReapply)과 요청 검증의 순수 시험. 값은 전부 합성 값(진입 10000 · 초기 손절 9500)임.

import (
	"errors"
	"testing"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/exitpolicy"
)

// a217Progress 는 편입 LADDER 행의 exit 진행 값을 만듦(정책 identity 는 편입 해소 결과에서 유도).
func a217Progress(t *testing.T, policyID, highWater, baseline string, rung int, taken string) ExitProgress {
	t.Helper()
	ladder, err := exitpolicy.CommonLadderForPosition(policyID, true)
	if err != nil {
		t.Fatal(err)
	}
	identity, err := ladder.Identity()
	if err != nil {
		t.Fatal(err)
	}
	return ExitProgress{
		PolicyKind: ExitKindLadder, PolicyID: identity.ID, PolicyVersion: identity.Version,
		PolicyDigest: identity.Digest, EntryPrice: "10000", InitialStop: "9500",
		Baseline: baseline, HighWater: highWater, ActiveRung: rung, TakenRatioTotal: taken,
	}
}

// design §4-1 · §4-2: BALANCED rung2(보호선 10200, 부분익절 0.4375) → HYBRID_50 은 rung1 · P_new 10120.
// 기본은 보호선 유지(max), 하향은 lower 요청일 때만.
func TestA217PlanReapplyKeepsTheHigherProtectionUnlessLoweringIsApproved(t *testing.T) {
	current := a217Progress(t, exitpolicy.CommonLadderBalanced, "10420", "10200", 2, "0.4375")
	keep, err := PlanReapply(current, exitpolicy.CommonLadderHybrid50, false)
	if err != nil {
		t.Fatal(err)
	}
	if keep.ActiveRung != 1 || keep.ComputedProtection != "10120" || keep.AppliedProtection != "10200" ||
		!keep.LoweringAvailable {
		t.Fatalf("keep plan = %+v, want rung 1 · P_new 10120 · applied 10200 · lowering available", keep)
	}
	lower, err := PlanReapply(current, exitpolicy.CommonLadderHybrid50, true)
	if err != nil {
		t.Fatal(err)
	}
	if lower.AppliedProtection != "10120" || !lower.LoweringAvailable {
		t.Fatalf("lower plan = %+v, want applied 10120", lower)
	}
	want, _ := exitpolicy.CommonLadderForPosition(exitpolicy.CommonLadderHybrid50, true)
	wantIdentity, _ := want.Identity()
	if keep.Identity != wantIdentity {
		t.Fatalf("identity = %+v, want %+v", keep.Identity, wantIdentity)
	}
}

// design §4-3: 새 정책 보호선이 더 높으면 올라감(하향 가능 표지 없음).
func TestA217PlanReapplyRaisesProtection(t *testing.T) {
	current := a217Progress(t, exitpolicy.CommonLadderHybrid50, "10460", "10120", 1, "0.25")
	plan, err := PlanReapply(current, exitpolicy.CommonLadderBalanced, false)
	if err != nil {
		t.Fatal(err)
	}
	if plan.ActiveRung != 2 || plan.ComputedProtection != "10200" || plan.AppliedProtection != "10200" ||
		plan.LoweringAvailable {
		t.Fatalf("plan = %+v, want rung 2 · 10200 raised", plan)
	}
	// lower 요청이 있어도 올라가는 값은 그대로 올라감.
	if lowered, err := PlanReapply(current, exitpolicy.CommonLadderBalanced, true); err != nil ||
		lowered.AppliedProtection != "10200" {
		t.Fatalf("lower flag on a raise = %+v err=%v", lowered, err)
	}
}

// design D1 · §4-4 의 순수 거부 갈래(각각 이름 있는 오류, 기존 분류를 감쌈).
func TestA217PlanReapplyRefusesEachNamedCase(t *testing.T) {
	balanced := a217Progress(t, exitpolicy.CommonLadderBalanced, "10100", "9500", exitpolicy.NoRung, "0")
	ratchet := balanced
	ratchet.PolicyKind, ratchet.PolicyID = "RATCHET", ""
	completed := balanced
	completed.Completed = true
	pending := balanced
	pending.PendingAction = "LADDER_PARTIAL"
	cases := []struct {
		name    string
		current ExitProgress
		target  string
		want    []error
	}{
		{"ratchet", ratchet, exitpolicy.CommonLadderHybrid50, []error{ErrReapplyRatchet, ErrIneligible}},
		{"same policy", balanced, exitpolicy.CommonLadderBalanced, []error{ErrReapplySamePolicy, ErrInvalidRequest}},
		{"unregistered", balanced, "COMMON_LADDER_NOPE", []error{ErrInvalidRequest}},
		{"completed", completed, exitpolicy.CommonLadderHybrid50, []error{ErrReapplyCompleted, ErrExitConflict}},
		{"pending", pending, exitpolicy.CommonLadderHybrid50, []error{ErrExitConflict}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := PlanReapply(c.current, c.target, false)
			for _, want := range c.want {
				if !errors.Is(err, want) {
					t.Fatalf("err = %v, want %v", err, want)
				}
			}
		})
	}
}

// design §8 · §10 G4 · §4-14: BALANCED(최종 rung 6.0% 전량 익절)는 고점이 최종 트리거 이상이면 거부 — 경계 정확히 +6.0% 포함.
func TestA217FinalTakeFullBoundaryIsTheLadderItself(t *testing.T) {
	for _, c := range []struct {
		high   string
		refuse bool
	}{{"10700", true}, {"10600", true}, {"10590", false}} {
		current := a217Progress(t, exitpolicy.CommonLadderHybrid50, c.high, "9500", exitpolicy.NoRung, "0")
		_, err := PlanReapply(current, exitpolicy.CommonLadderBalanced, false)
		if c.refuse && !(errors.Is(err, ErrReapplyFinalTakePassed) && errors.Is(err, ErrIneligible)) {
			t.Fatalf("high %s → BALANCED err=%v, want ErrReapplyFinalTakePassed", c.high, err)
		}
		if !c.refuse && err != nil {
			t.Fatalf("high %s → BALANCED err=%v, want allowed", c.high, err)
		}
	}
	// 같은 포지션(+7%)의 HYBRID_50 · RUNNER 재적용은 허용(최종 전량 익절 없음).
	current := a217Progress(t, exitpolicy.CommonLadderBalanced, "10700", "10350", 3, "0.4375")
	for _, target := range []string{exitpolicy.CommonLadderHybrid50, exitpolicy.CommonLadderRunner} {
		if _, err := PlanReapply(current, target, false); err != nil {
			t.Fatalf("+7%% → %s err=%v, want allowed", target, err)
		}
	}
}

// design §9 · §4-15 · §4-16: 사본 행은 부분익절 · 최종 전량 익절이 없는 정책(RUNNER 편입판)으로만, HYBRID_50 → 사본은 같은 표라 rung · 보호선 그대로.
func TestA217FloorOnlyCopyRowsMoveOnlyToFloorOnlyLadders(t *testing.T) {
	copyRow := a217Progress(t, exitpolicy.CommonLadderHybrid50AdoptedFloorOnly, "10310", "10120", 1, "0")
	if _, err := PlanReapply(copyRow, exitpolicy.CommonLadderRunner, false); err != nil {
		t.Fatalf("copy → RUNNER err=%v, want allowed", err)
	}
	for _, target := range []string{exitpolicy.CommonLadderHybrid50, exitpolicy.CommonLadderBalanced} {
		_, err := PlanReapply(copyRow, target, false)
		if !errors.Is(err, ErrReapplyFloorOnlyTarget) || !errors.Is(err, ErrIneligible) {
			t.Fatalf("copy → %s err=%v, want ErrReapplyFloorOnlyTarget", target, err)
		}
	}
	hybrid := a217Progress(t, exitpolicy.CommonLadderHybrid50, "10310", "10120", 1, "0.25")
	plan, err := PlanReapply(hybrid, exitpolicy.CommonLadderHybrid50AdoptedFloorOnly, false)
	if err != nil {
		t.Fatal(err)
	}
	if plan.ActiveRung != 1 || plan.ComputedProtection != "10120" || plan.AppliedProtection != "10120" ||
		plan.LoweringAvailable || plan.Identity.ID != exitpolicy.CommonLadderHybrid50AdoptedFloorOnly {
		t.Fatalf("HYBRID_50 → copy plan = %+v, want same rung and protection", plan)
	}
}

func a217Request(action Action, reason Reason, policyID string) Request {
	return Request{PositionID: "p-1", ExpectedGeneration: 1, ExpectedVersion: 0, Action: action,
		PolicyID: policyID, Actor: ActorLocalOperator, Reason: reason,
		At: time.Date(2026, 12, 3, 1, 0, 0, 0, time.UTC)}
}

// design §9: REAPPLY 대상 = 등록 3 + 편입 보호선 사본, OVERRIDE 는 그대로 등록 3 개. Reapply 필드는 REAPPLY 만.
func TestA217ValidateAcceptsTheCopyOnlyForReapply(t *testing.T) {
	for _, id := range []string{exitpolicy.CommonLadderBalanced, exitpolicy.CommonLadderRunner,
		exitpolicy.CommonLadderHybrid50, exitpolicy.CommonLadderHybrid50AdoptedFloorOnly} {
		if err := a217Request(ActionReapply, ReasonPolicyReapply, id).Validate(); err != nil {
			t.Fatalf("REAPPLY %s: %v", id, err)
		}
	}
	refused := map[string]Request{
		"override copy":   a217Request(ActionOverride, ReasonPolicyOverride, exitpolicy.CommonLadderHybrid50AdoptedFloorOnly),
		"reapply empty":   a217Request(ActionReapply, ReasonPolicyReapply, ""),
		"reapply unknown": a217Request(ActionReapply, ReasonPolicyReapply, "COMMON_LADDER_NOPE"),
		"reapply ratchet": a217Request(ActionReapply, ReasonPolicyReapply, exitpolicy.RatchetPolicyID),
		"wrong reason":    a217Request(ActionReapply, ReasonPolicyOverride, exitpolicy.CommonLadderBalanced),
	}
	withReapply := a217Request(ActionOverride, ReasonPolicyOverride, exitpolicy.CommonLadderBalanced)
	withReapply.Reapply = &ReapplyRequest{LowerProtection: true}
	refused["override carrying reapply"] = withReapply
	for name, req := range refused {
		if err := req.Validate(); !errors.Is(err, ErrInvalidRequest) {
			t.Fatalf("%s: err=%v, want ErrInvalidRequest", name, err)
		}
	}
	lower := a217Request(ActionReapply, ReasonPolicyReapply, exitpolicy.CommonLadderBalanced)
	if lower.LowersProtection() {
		t.Fatal("a REAPPLY without the lower flag lowers protection")
	}
	lower.Reapply = &ReapplyRequest{LowerProtection: true}
	if !lower.LowersProtection() {
		t.Fatal("a REAPPLY with the lower flag does not report lowering")
	}
}
