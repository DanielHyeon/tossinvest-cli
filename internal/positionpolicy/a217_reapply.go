package positionpolicy

// a217 RED 단계 선언 — 계약(상수 · 타입)만, 동작은 아직 없음.

import (
	"errors"
	"fmt"

	"github.com/JungHoonGhae/tossinvest-cli/internal/exitpolicy"
)

const (
	ActionReapply       Action = "REAPPLY"
	ReasonPolicyReapply Reason = "OPERATOR_POLICY_REAPPLY"
	ExitKindLadder             = "LADDER"
)

var (
	ErrReapplyRatchet         = fmt.Errorf("%w: ratchet", ErrIneligible)
	ErrReapplySamePolicy      = fmt.Errorf("%w: same", ErrInvalidRequest)
	ErrReapplyFinalTakePassed = fmt.Errorf("%w: final", ErrIneligible)
	ErrReapplyFloorOnlyTarget = fmt.Errorf("%w: floor", ErrIneligible)
	ErrReapplyQuarantined     = fmt.Errorf("%w: quarantined", ErrExitConflict)
	ErrReapplyCompleted       = fmt.Errorf("%w: completed", ErrExitConflict)
	errA217NotImplemented     = errors.New("a217: not implemented")
)

type ExitProgress struct {
	PolicyKind, PolicyID, PolicyVersion, PolicyDigest string
	EntryPrice, InitialStop, Baseline, HighWater      string
	ActiveRung                                        int
	TakenRatioTotal                                   string
	Completed                                         bool
	PendingAction, PendingLevel, PendingIntentID      string
}

type ReapplyRequest struct {
	LowerProtection bool          `json:"lower_protection"`
	Expected        *ExitProgress `json:"expected,omitempty"`
}

type ReapplyPreview struct {
	Before                  ExitProgress
	TargetPolicyID          string
	TargetActiveRung        int
	ComputedProtection      string
	AppliedProtection       string
	LoweringAvailable       bool
	LowerProtection         bool
	LastObservedPrice       string
	ProtectionAtOrAboveLast bool
}

type ReapplyPlan struct {
	Identity           exitpolicy.PolicyIdentity
	ActiveRung         int
	ComputedProtection string
	AppliedProtection  string
	LoweringAvailable  bool
}

func PlanReapply(ExitProgress, string, bool) (ReapplyPlan, error) {
	return ReapplyPlan{}, errA217NotImplemented
}

func (r Request) LowersProtection() bool { return false }
