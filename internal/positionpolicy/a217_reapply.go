package positionpolicy

// a217 — 열린 편입 포지션의 정책 재적용(REAPPLY) 계약과 계획.
//
// 계획(PlanReapply)은 저장소 · 시세를 읽지 않는 순수 함수임. 원장(쓰기 tx 안 판정 · preview)과 콘솔(버튼 노출)이 같은 함수를
// 불러, 화면이 그린 버튼과 원장이 받아들이는 명령이 갈라지지 않게 함(design §10 G4 「콘솔 버튼 감추기도 같은 함수」).

import (
	"fmt"
	"math/big"
	"strings"

	"github.com/JungHoonGhae/tossinvest-cli/internal/exitpolicy"
)

const (
	ActionReapply       Action = "REAPPLY"
	ReasonPolicyReapply Reason = "OPERATOR_POLICY_REAPPLY"
	// ExitKindLadder 는 원장의 exit 정책 종류 LADDER 표기임(journal.ExitPolicyLadder 와 같은 값 — journal 시험이 고정).
	ExitKindLadder = "LADDER"
)

// 거부 사유는 기존 분류를 감쌈 — 엔진 RPC · 콘솔의 오류 매핑을 그대로 쓰고, 콘솔은 errors.Is 로 사유 문구를 고름.
var (
	ErrReapplyRatchet         = fmt.Errorf("%w: a RATCHET position has no ladder to re-apply onto — release and re-adopt", ErrIneligible)
	ErrReapplySamePolicy      = fmt.Errorf("%w: the target policy is already the position's policy", ErrInvalidRequest)
	ErrReapplyFinalTakePassed = fmt.Errorf("%w: the high water already passed the target's final full take-profit rung", ErrIneligible)
	ErrReapplyFloorOnlyTarget = fmt.Errorf("%w: a floor-only copy row moves only to a ladder with no partial or final take-profit", ErrIneligible)
	ErrReapplyQuarantined     = fmt.Errorf("%w: the position has an active exit snapshot quarantine — lift it first", ErrExitConflict)
	ErrReapplyCompleted       = fmt.Errorf("%w: the exit state is completed", ErrExitConflict)
	// ErrReapplyLegacyExit 은 v10 증거(snapshot_status · position_generation)가 없는 옛 exit 행 거부임(구현 리뷰 r1 R1) — SEED 로 덮으면
	// position_generation 이 비어 행이 손상으로 읽히고 엔진이 매 주기 격리해 손절 판정이 멈춤. 판정이 한 번 기록되면 다시 가능.
	ErrReapplyLegacyExit = fmt.Errorf("%w: the exit state predates the v10 snapshot evidence — no judgement recorded yet", ErrUnknownState)
	// ErrLowerProtectionConfirmationRequired 는 「보호선 낮춰 적용」을 확인 없이 낸 경우임(R3) — 기존 확인 오류를 감싸 미소비 규칙은 같음.
	ErrLowerProtectionConfirmationRequired = fmt.Errorf("%w: lowering the protection requires the danger acknowledgement", ErrConfirmationRequired)
)

// ExitProgress 는 REAPPLY 가 읽고 · 비교하고 · 감사에 남기는 exit 행의 진행 값임. preview 가 읽은 값이 capability 에 묶이고,
// 쓰기 tx 가 현재 행에서 다시 만든 값과 통째로 같아야 씀(design M3 — 다르면 version mismatch 와 같은 거부).
type ExitProgress struct {
	PolicyKind      string
	PolicyID        string
	PolicyVersion   string
	PolicyDigest    string
	EntryPrice      string
	InitialStop     string
	Baseline        string
	HighWater       string
	ActiveRung      int
	TakenRatioTotal string
	Completed       bool
	PendingAction   string
	PendingLevel    string
	PendingIntentID string
}

// ReapplyRequest 는 REAPPLY 요청에만 붙음. LowerProtection 은 콘솔의 별도 「보호선 낮춰 적용」 preview 가 싣고,
// Expected 는 엔진 서비스가 preview 결과에서 capability 에 결속함(브라우저가 정할 수 없음).
type ReapplyRequest struct {
	LowerProtection bool          `json:"lower_protection"`
	Expected        *ExitProgress `json:"expected,omitempty"`
}

// ReapplyPreview 는 승인 전에 보일 값임(design D4 · D7).
type ReapplyPreview struct {
	Before           ExitProgress
	TargetPolicyID   string
	TargetActiveRung int
	// ComputedProtection 은 새 정책 표로 계산한 보호선(P_new), AppliedProtection 은 실제로 쓸 값(max 또는 승인된 하향).
	ComputedProtection string
	AppliedProtection  string
	LoweringAvailable  bool
	LowerProtection    bool
	// LastObservedPrice 는 저장된 마지막 평가 스냅숏의 관측가(없으면 빈 값), ProtectionAtOrAboveLast 는 적용 보호선이 그 이상인지.
	LastObservedPrice       string
	ProtectionAtOrAboveLast bool
}

// ReapplyPlan 은 쓰기 tx 가 exit 행에 넣을 값임.
type ReapplyPlan struct {
	Identity           exitpolicy.PolicyIdentity
	ActiveRung         int
	ComputedProtection string
	AppliedProtection  string
	LoweringAvailable  bool
}

// ReapplyTargets 는 편입 포지션의 REAPPLY 대상 목록임: 등록 공통 정책(등록 순서) + 편입 보호선 사본(design §9 A1).
func ReapplyTargets() []string {
	out := make([]string, 0, 4)
	for _, policy := range exitpolicy.RegisteredCommonPolicies() {
		out = append(out, policy.ID)
	}
	return append(out, exitpolicy.CommonLadderHybrid50AdoptedFloorOnly)
}

// IsReapplyTarget 은 REAPPLY 가 받는 정책 ID 인지 알려줌(OVERRIDE 의 등록 3 개와 다름 — 사본 포함).
func IsReapplyTarget(id string) bool {
	id = strings.TrimSpace(id)
	if _, ok := exitpolicy.CommonPolicyByID(id); ok {
		return true
	}
	return exitpolicy.IsAdoptedFloorOnlyPolicyID(id)
}

// LowersProtection 은 이 요청이 「보호선 낮춰 적용」 선택인지 알려줌 — 그 선택만 위험 확인(체크박스 · 3 초)을 받음.
func (r Request) LowersProtection() bool {
	return r.Action == ActionReapply && r.Reapply != nil && r.Reapply.LowerProtection
}

// PlanReapply 는 현재 진행 값을 대상 정책으로 옮길 때의 새 rung · 보호선을 계산하고, 재적용할 수 없으면 이름 있는 오류를 돌려줌.
//
// 계산은 새 식이 아니라 기존 EvaluateLadder 재사용(design M1): 새 정책 · 미도달 rung · 관측가 = 고점 · 직전 보호선 = 초기 손절로
// 부르고 NextState.ActivatedRung 과 Baseline(P_new)만 씀. 반환된 발의(Action)는 버림 — 지난 rung 의 부분익절을 소급하지 않음.
func PlanReapply(current ExitProgress, target string, lower bool) (ReapplyPlan, error) {
	target = strings.TrimSpace(target)
	if !IsReapplyTarget(target) {
		return ReapplyPlan{}, fmt.Errorf("%w: %q is not a re-apply target", ErrInvalidRequest, target)
	}
	// 미체결 청산 · 완료 행은 정책을 바꾸지 않음(D1) — 판정 중인 발의의 정체가 바뀌면 안 됨.
	if current.PendingAction != "" {
		return ReapplyPlan{}, fmt.Errorf("%w: %s is pending", ErrExitConflict, current.PendingAction)
	}
	if current.Completed {
		return ReapplyPlan{}, ErrReapplyCompleted
	}
	// RATCHET 의 R 기준 상태를 % 기준 rung 으로 옮기는 대응 표가 없음 — 해제 · 재편입 안내.
	if current.PolicyKind != ExitKindLadder {
		return ReapplyPlan{}, ErrReapplyRatchet
	}
	if strings.TrimSpace(current.PolicyID) == target {
		return ReapplyPlan{}, ErrReapplySamePolicy
	}
	ladder, err := exitpolicy.CommonLadderForPosition(target, true)
	if err != nil {
		return ReapplyPlan{}, fmt.Errorf("%w: %v", ErrInvalidRequest, err)
	}
	// 사본 행은 부분익절 · 최종 전량 익절이 없는 표로만 옮김(design §9 · G9(b)) — 정책 ID 목록이 아니라 해소된 표로 판정함.
	if exitpolicy.IsAdoptedFloorOnlyPolicyID(current.PolicyID) && !floorOnlyLadder(ladder) {
		return ReapplyPlan{}, ErrReapplyFloorOnlyTarget
	}
	identity, err := ladder.Identity()
	if err != nil {
		return ReapplyPlan{}, err
	}
	out, err := exitpolicy.EvaluateLadder(exitpolicy.LadderInput{
		EntryPrice: current.EntryPrice, InitialStop: current.InitialStop,
		ObservedPrice: current.HighWater, HighWater: current.HighWater, Baseline: current.InitialStop,
		State: exitpolicy.LadderState{PolicyID: identity.ID, PolicyVersion: identity.Version, PolicyDigest: identity.Digest,
			ActivatedRung: exitpolicy.NoRung, TakenRatioTotal: current.TakenRatioTotal,
			PendingAction: exitpolicy.ActionNone, PendingRung: exitpolicy.NoRung},
		Policy: ladder,
	})
	if err != nil {
		return ReapplyPlan{}, fmt.Errorf("%w: %v", ErrInvalidRequest, err)
	}
	rung := out.NextState.ActivatedRung
	// 최종 전량 익절 rung 을 이미 지났으면 그 익절이 영원히 안 나고 보호선이 고정됨(design §8 B3 · G4) — 거부.
	if ladder.FinalTakeFull && rung == len(ladder.Rungs)-1 {
		return ReapplyPlan{}, ErrReapplyFinalTakePassed
	}
	computed, err := decimalRat(out.Baseline)
	if err != nil {
		return ReapplyPlan{}, err
	}
	baseline, err := decimalRat(current.Baseline)
	if err != nil {
		return ReapplyPlan{}, err
	}
	plan := ReapplyPlan{Identity: identity, ActiveRung: rung, ComputedProtection: out.Baseline,
		AppliedProtection: current.Baseline, LoweringAvailable: computed.Cmp(baseline) < 0}
	// 보호선은 기본 max(현재, P_new). 더 낮은 P_new 는 「낮춰 적용」 승인이 있을 때만 씀(D4 · 안전 불변식 6).
	if computed.Cmp(baseline) > 0 || (plan.LoweringAvailable && lower) {
		plan.AppliedProtection = out.Baseline
	}
	return plan, nil
}

// ProtectionAtOrAbove 는 보호선이 관측가 이상인지 알려줌(관측가를 못 읽으면 거짓 — 화면이 「관측가 없음」을 따로 말함).
func ProtectionAtOrAbove(protection, observed string) bool {
	p, err := decimalRat(protection)
	if err != nil {
		return false
	}
	o, err := decimalRat(observed)
	if err != nil {
		return false
	}
	return p.Cmp(o) >= 0
}

// floorOnlyLadder 는 모든 rung 의 부분익절이 0 이고 최종 전량 익절이 없는 표인지 봄(「1/3」 같은 분수 표기 포함).
func floorOnlyLadder(ladder exitpolicy.LadderPolicy) bool {
	if ladder.FinalTakeFull {
		return false
	}
	for _, rung := range ladder.Rungs {
		ratio, err := decimalRat(rung.PartialRatio)
		if err != nil || ratio.Sign() != 0 {
			return false
		}
	}
	return true
}

func decimalRat(value string) (*big.Rat, error) {
	r, ok := new(big.Rat).SetString(strings.TrimSpace(value))
	if !ok {
		return nil, fmt.Errorf("%w: %q is not a decimal", ErrInvalidRequest, value)
	}
	return r, nil
}
