package journal

// a217 — 열린 편입 포지션의 정책 재적용(REAPPLY) 원장 쪽.
//
// REAPPLY 는 기존 ApplyPositionPolicy 쓰기 tx 안에서 lifecycle CAS 뒤에 이 파일의 finishReapplyTx 로 넘어와, exit 행 갱신 →
// REAPPLIED exit 이벤트 → 동반 감사 표 → commit 을 한 트랜잭션으로 마침(design D2 · M7). 해제 단계가 없어 관측 대상에서 빠지는
// 순간이 없고, 어느 단계든 실패하면 lifecycle 까지 함께 롤백됨.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/JungHoonGhae/tossinvest-cli/internal/positionpolicy"
)

// ExitEventReapplied 는 REAPPLY 가 남기는 exit 이벤트 이름임. 자유 열(high_water · baseline_after · level_after)만 채우고
// proposed_intent_id · 증거 열은 비움 — 증거 열을 채우면 이력 읽기가 손상으로 보고, intent 를 채우면 무장 행으로 오인됨(edit-surface §9.1 · (다)).
const ExitEventReapplied = "REAPPLIED"

// schemaV37 은 REAPPLY 감사 동반 표를 더함(design M7). 기존 position_policy_events 의 action · reason CHECK 는 손대지 않음 —
// 저장소 관례(v17 · v18)대로 제약을 넓히는 대신 동반 표를 둠. 롤백 이미지(v36)는 이 저널을 ErrSchemaTooNew 로 거부함(백업 복원 필요).
const schemaV37 = `
CREATE TABLE position_policy_reapply_events (
	id                        INTEGER PRIMARY KEY AUTOINCREMENT,
	position_id               TEXT NOT NULL,
	adoption_generation       INTEGER NOT NULL,
	action                    TEXT NOT NULL CHECK (action = 'REAPPLY'),
	before_json               TEXT NOT NULL,
	after_json                TEXT NOT NULL,
	actor                     TEXT NOT NULL CHECK (actor = 'LOCAL_OPERATOR'),
	reason                    TEXT NOT NULL CHECK (reason = 'OPERATOR_POLICY_REAPPLY'),
	lower_protection_approved INTEGER NOT NULL CHECK (lower_protection_approved IN (0,1)),
	created_at                TEXT NOT NULL,
	FOREIGN KEY(position_id, adoption_generation)
		REFERENCES position_policy_lifecycles(position_id, adoption_generation)
) STRICT;

CREATE INDEX idx_position_policy_reapply_events
	ON position_policy_reapply_events(position_id, adoption_generation, id);
`

// exitStateVersionedSelect 는 exitStateSelect 에 「최신 generation lifecycle 행의 version(행 없음 = 0)」 열 하나를 더하고
// exit_states 에 별칭 e 를 붙인 SELECT 임(design M2 · M7 · G1). 판정 tx 의 lifecycle 읽기(recordExitJudgementTx)와 같은 행을
// 고르므로 같은 순간이면 같은 값을 봄. 기존 exitStateSelect 사용처 7 곳은 그대로 둠(edit-surface §9.2).
var exitStateVersionedSelect = strings.Replace(exitStateSelect, " FROM exit_states", `,
	coalesce((SELECT v.version FROM position_policy_lifecycles v WHERE v.position_id=e.position_id
		ORDER BY v.adoption_generation DESC LIMIT 1),0) FROM exit_states e`, 1)

// versionedExitRow 는 기존 scanExitStateResult 가 쓰는 Scan 인자 끝에 version 자리 하나를 붙여 줌 — 스캔 함수 무편집으로 열 추가.
type versionedExitRow struct {
	row     rowScanner
	version *int64
}

func (r versionedExitRow) Scan(dest ...any) error {
	return r.row.Scan(append(dest, r.version)...)
}

// scanVersionedExitStateResult 는 exitStateVersionedSelect 한 행을 읽어 ExitState.LifecycleVersion 까지 채움.
func scanVersionedExitStateResult(row rowScanner) (ExitStateResult, error) {
	var version int64
	result, err := scanExitStateResult(versionedExitRow{row: row, version: &version})
	result.State.LifecycleVersion = version
	return result, err
}

// ReapplyProgress 는 REAPPLY 가 비교 · 계획 · 감사에 쓰는 진행 값을 행에서 뽑음.
func (s ExitState) ReapplyProgress() positionpolicy.ExitProgress {
	return positionpolicy.ExitProgress{
		PolicyKind: s.PolicyKind, PolicyID: strings.TrimSpace(s.PolicyID),
		PolicyVersion: s.PolicyIdentity.Version, PolicyDigest: s.PolicyIdentity.Digest,
		EntryPrice: s.EntryPrice, InitialStop: s.InitialStop, Baseline: s.Baseline, HighWater: s.HighWater,
		ActiveRung: s.ActiveRung, TakenRatioTotal: s.TakenRatioTotal, Completed: s.Completed,
		PendingAction: s.PendingAction, PendingLevel: s.PendingLevel, PendingIntentID: s.PendingIntentID,
	}
}

// readReapplyExitTx 는 REAPPLY 대상 exit 행을 tx 안에서 읽고, 행 없음 · 손상(G7) · 같은 position generation(instance_seq)의
// 활성 판정 격리(F2 · G6)를 거부함. 쓰기 tx 에서도 부르므로 preview 뒤에 생긴 격리도 여기서 걸림(G2).
func readReapplyExitTx(ctx context.Context, tx *sql.Tx, positionID string) (ExitState, error) {
	result, err := scanExitStateResult(tx.QueryRowContext(ctx, exitStateSelect+` WHERE position_id=?`, positionID))
	// scanExitStateResult 는 행 없음을 ErrExitStateNotFound 로 바꿔 돌려줌(gstack GS2) — 그 이름으로 분류함.
	if errors.Is(err, ErrExitStateNotFound) {
		return ExitState{}, fmt.Errorf("%w: %s has no exit state to re-apply", positionpolicy.ErrUnknownState, positionID)
	}
	if err != nil {
		return ExitState{}, fmt.Errorf("journal: reading the exit state to re-apply for %s: %w", positionID, err)
	}
	if result.Corruption != nil {
		// 손상 행을 SEED 로 덮으면 격리될 증거가 사라짐 — 거부하고 아무것도 안 씀.
		return ExitState{}, fmt.Errorf("%w: %v", positionpolicy.ErrUnknownState, result.Corruption)
	}
	// v10 증거가 없는 옛 행(legacy_snapshot_absent)은 SEED 로 덮으면 position_generation 이 비어 손상 행이 됨(구현 리뷰 r1 R1) —
	// 증거를 지어내지 않고 거부함. 엔진이 한 번 판정하면 v10 으로 채워져 다시 재적용할 수 있음.
	if result.State.SnapshotStatus == "" || result.State.PositionGeneration < 0 {
		return ExitState{}, positionpolicy.ErrReapplyLegacyExit
	}
	var generation int64
	if err := tx.QueryRowContext(ctx, `SELECT instance_seq FROM positions WHERE id=?`, positionID).Scan(&generation); err != nil {
		return ExitState{}, fmt.Errorf("journal: reading the position generation of %s: %w", positionID, err)
	}
	if _, active, err := activeExitSnapshotQuarantineTx(ctx, tx, positionID, generation); err != nil {
		return ExitState{}, fmt.Errorf("journal: reading the quarantine of %s: %w", positionID, err)
	} else if active {
		return ExitState{}, positionpolicy.ErrReapplyQuarantined
	}
	return result.State, nil
}

// previewReapply 는 REAPPLY preview 에 바뀌는 값 · 위험을 붙임(D4 · D7). 쓰기 없음 — 같은 계산을 쓰기 tx 가 다시 함.
func (j *Journal) previewReapply(ctx context.Context, req positionpolicy.Request,
	preview positionpolicy.Preview) (positionpolicy.Preview, error) {
	tx, err := j.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return positionpolicy.Preview{}, err
	}
	defer tx.Rollback()
	state, err := readReapplyExitTx(ctx, tx, strings.TrimSpace(req.PositionID))
	if err != nil {
		return positionpolicy.Preview{}, err
	}
	progress := state.ReapplyProgress()
	lower := req.LowersProtection()
	plan, err := positionpolicy.PlanReapply(progress, req.PolicyID, lower)
	if err != nil {
		return positionpolicy.Preview{}, err
	}
	// 관측가는 저장된 마지막 평가 스냅숏 값 — exit_states 에 관측가 열이 없음(edit-surface (가)). SEED 행이면 없음.
	observed := ""
	if state.Snapshot.Snapshot != nil {
		observed = state.Snapshot.Snapshot.Line.ObservedPrice
	}
	preview.Reapply = &positionpolicy.ReapplyPreview{
		Before: progress, TargetPolicyID: strings.TrimSpace(req.PolicyID), TargetActiveRung: plan.ActiveRung,
		ComputedProtection: plan.ComputedProtection, AppliedProtection: plan.AppliedProtection,
		LoweringAvailable: plan.LoweringAvailable, LowerProtection: lower, LastObservedPrice: observed,
		ProtectionAtOrAboveLast: observed != "" && positionpolicy.ProtectionAtOrAbove(plan.AppliedProtection, observed),
	}
	return preview, nil
}

// reapplyAuditSide 는 동반 감사 표의 before/after JSON 한쪽임(design D6).
type reapplyAuditSide struct {
	Lifecycle               positionpolicy.State        `json:"lifecycle"`
	Exit                    positionpolicy.ExitProgress `json:"exit"`
	LowerProtectionApproved *bool                       `json:"lower_protection_approved,omitempty"`
}

// finishReapplyTx 는 ApplyPositionPolicy 가 lifecycle CAS 를 쓴 같은 tx 를 받아 REAPPLY 를 마침.
// 순서: exit 행 재확인(손상 · 격리 · preview 기대값) → 계획 → exit UPDATE → REAPPLIED 이벤트 → 동반 감사 → commit.
// generation · 진입가 · 초기 손절 · 고점 · taken · position_generation 은 UPDATE 하지 않음(D2 · D3 유지).
func (j *Journal) finishReapplyTx(ctx context.Context, tx *sql.Tx, current, after positionpolicy.State,
	req positionpolicy.Request) (positionpolicy.State, error) {
	if req.Reapply == nil || req.Reapply.Expected == nil {
		return positionpolicy.State{}, fmt.Errorf("%w: re-apply needs the exit progress bound at preview", positionpolicy.ErrInvalidRequest)
	}
	id := strings.TrimSpace(req.PositionID)
	state, err := readReapplyExitTx(ctx, tx, id)
	if err != nil {
		return positionpolicy.State{}, err
	}
	before := state.ReapplyProgress()
	// preview 뒤 판정 · 발의 · 고점 변화가 있었으면 승인한 값이 아님(M3) — version mismatch 와 같은 거부.
	if before != *req.Reapply.Expected {
		return positionpolicy.State{}, fmt.Errorf("%w: the exit progress moved after the preview", positionpolicy.ErrVersionMismatch)
	}
	plan, err := positionpolicy.PlanReapply(before, req.PolicyID, req.Reapply.LowerProtection)
	if err != nil {
		return positionpolicy.State{}, err
	}
	// 행 identity 는 편입 포지션의 고정 의미(seedPolicyIdentity)로 쓰고, 계획이 판정에 쓴 표의 identity 와 같아야 함 — 다음 주기
	// EvaluateLadder 의 identity 일치 검사를 통과시키는 조건(edit-surface (가)).
	identity, err := seedPolicyIdentity(ExitPolicyLadder, strings.TrimSpace(req.PolicyID), true, plan.Identity)
	if err != nil {
		return positionpolicy.State{}, err
	}
	// exit 행 · REAPPLIED 이벤트 시각은 apply 시점 서버 시각(R2) — lifecycle · 감사의 시각은 기존 명령과 같이 preview 때 찍은 req.At
	// (결속된 after 와 같아야 Apply 의 결과 대조가 맞음)이지만, exit 이력은 판정 이벤트와 같은 시계로 정렬돼야 하기 때문.
	now := j.nowString()
	// SEED + 증거 13 열 NULL: 옛 정책 다이제스트를 담은 스냅숏을 지워 다음 주기가 새 표로 전체 판정하게 함(M1 · READOPT 와 같은 열 집합).
	result, err := tx.ExecContext(ctx, `UPDATE exit_states SET
		policy_kind=?,policy_id=?,policy_version=?,policy_digest=?,active_rung=?,baseline_price=?,updated_at=?,
		snapshot_status=?,snapshot_id=NULL,decision_id=NULL,observation_id=NULL,next_target=NULL,next_protection=NULL,
		last_observation_source=NULL,last_observed_at=NULL,snapshot_action=NULL,snapshot_ratio=NULL,
		projected_quantity=NULL,state_only=NULL,suppressed_reason=NULL,effective_snapshot_json=NULL
		WHERE position_id=? AND completed=0`,
		ExitPolicyLadder, identity.ID, identity.Version, identity.Digest, nullableRung(plan.ActiveRung),
		plan.AppliedProtection, now, SnapshotStatusSeed, id)
	if err != nil {
		return positionpolicy.State{}, fmt.Errorf("journal: re-applying the exit policy of %s: %w", id, err)
	}
	if affected, err := result.RowsAffected(); err != nil || affected != 1 {
		return positionpolicy.State{}, fmt.Errorf("%w: exit state of %s changed under the re-apply", positionpolicy.ErrVersionMismatch, id)
	}
	if err := j.runExitWriteHook("reapply_after_exit_state"); err != nil {
		return positionpolicy.State{}, err
	}
	if err := appendExitEventTx(ctx, tx, exitEventRow{
		PositionID: id, HighWater: state.HighWater, BaselineAfter: plan.AppliedProtection,
		LevelAfter: levelAfter(state.RatchetLevel, plan.ActiveRung), Action: ExitEventReapplied, CreatedAt: now,
	}); err != nil {
		return positionpolicy.State{}, err
	}
	if err := j.runExitWriteHook("reapply_after_exit_event"); err != nil {
		return positionpolicy.State{}, err
	}
	// 감사의 「하향 승인」은 실제로 낮춘 경우만 참 — 요청 표지가 있어도 새 값이 더 높으면 하향은 없었음.
	approved := req.Reapply.LowerProtection && plan.LoweringAvailable
	afterProgress := before
	afterProgress.PolicyKind, afterProgress.PolicyID = ExitPolicyLadder, identity.ID
	afterProgress.PolicyVersion, afterProgress.PolicyDigest = identity.Version, identity.Digest
	afterProgress.ActiveRung, afterProgress.Baseline = plan.ActiveRung, plan.AppliedProtection
	beforeJSON, err := json.Marshal(reapplyAuditSide{Lifecycle: current, Exit: before})
	if err != nil {
		return positionpolicy.State{}, err
	}
	afterJSON, err := json.Marshal(reapplyAuditSide{Lifecycle: after, Exit: afterProgress, LowerProtectionApproved: &approved})
	if err != nil {
		return positionpolicy.State{}, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO position_policy_reapply_events
		(position_id,adoption_generation,action,before_json,after_json,actor,reason,lower_protection_approved,created_at)
		VALUES (?,?,?,?,?,?,?,?,?)`, id, after.AdoptionGeneration, positionpolicy.ActionReapply,
		string(beforeJSON), string(afterJSON), req.Actor, req.Reason, boolInt(approved), after.UpdatedAt); err != nil {
		return positionpolicy.State{}, fmt.Errorf("journal: auditing the re-apply of %s: %w", id, err)
	}
	if err := j.runExitWriteHook("position_policy_after_audit"); err != nil {
		return positionpolicy.State{}, err
	}
	if err := tx.Commit(); err != nil {
		return positionpolicy.State{}, fmt.Errorf("journal: committing the re-apply of %s: %w", id, err)
	}
	return after, nil
}
