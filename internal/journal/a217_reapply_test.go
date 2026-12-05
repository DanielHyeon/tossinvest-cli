package journal

// a217 — 열린 편입 포지션의 정책 재적용(REAPPLY) 원장 시험. design §4 의 1~7 · 9 · 10 · 12~17 · 19.
// 값은 전부 합성 값(진입 10000 · 초기 손절 9500, 수량 10)이고 운영 저널 · config 에 닿지 않음.

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/exitpolicy"
	"github.com/JungHoonGhae/tossinvest-cli/internal/positionpolicy"
)

var a217At = time.Date(2026, 12, 3, 1, 0, 0, 0, time.UTC)

// a217Adopted 는 편입 포지션 하나와 그 exit 행(OpenAdoptedExitState 의 실제 seed)을 만듦.
func a217Adopted(t *testing.T, j *Journal, id string, seq int, policyID string) {
	t.Helper()
	ctx := context.Background()
	symbol := "S" + id
	if _, err := j.db.ExecContext(ctx, `INSERT INTO positions
		(id, account_ref, market, symbol, instance_seq, state, quantity, avg_price, adoption_id)
		VALUES (?,'acct-1','kr',?,?,'OPEN','10','10000',NULL)`, id, symbol, seq); err != nil {
		t.Fatal(err)
	}
	if _, err := j.AdoptPosition(ctx, AdoptionRequest{
		PositionID: id, Symbol: symbol, Market: "kr", Quantity: "10", CostBasis: "9000",
		ObservedPrice: "10000", SyntheticStop: "9500", ObservedAt: "2026-12-01T00:00:00Z", ExitPolicyID: policyID,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := j.OpenAdoptedExitState(ctx, id); err != nil {
		t.Fatal(err)
	}
}

// a217EngineEntryLadder 는 엔진이 진입한(entry decision 있는) HYBRID_50 LADDER 포지션을 엶.
func a217EngineEntryLadder(t *testing.T, j *Journal) string {
	t.Helper()
	o := place(t, j, order{intentID: "i-entry", attemptID: "a-entry", orderID: "o-entry",
		decisionID: "d-entry", side: "BUY", quantity: "10"})
	if _, err := j.RecordFill(context.Background(), terminalFill(o, "10", "10000")); err != nil {
		t.Fatal(err)
	}
	p := currentPosition(t, j, o)
	if _, err := j.OpenExitState(context.Background(), ExitStateSeed{PositionID: p.ID, PolicyKind: ExitPolicyLadder,
		PolicyID: exitpolicy.CommonLadderHybrid50, EntryPrice: "10000", InitialStop: "9500"}); err != nil {
		t.Fatal(err)
	}
	return p.ID
}

// a217SetProgress 는 판정이 남겼을 진행 값을 직접 놓음(SEED 행 — 증거 열은 비어 있음).
func a217SetProgress(t *testing.T, j *Journal, id, high, baseline string, rung int, taken string) {
	t.Helper()
	if _, err := j.db.ExecContext(context.Background(), `UPDATE exit_states
		SET high_water=?, baseline_price=?, active_rung=?, taken_ratio_total=? WHERE position_id=?`,
		high, baseline, nullableRung(rung), taken, id); err != nil {
		t.Fatal(err)
	}
}

func a217Request(t *testing.T, j *Journal, id, target string, lower bool) positionpolicy.Request {
	t.Helper()
	state, err := j.PositionPolicy(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	return positionpolicy.Request{
		PositionID: id, ExpectedGeneration: state.AdoptionGeneration, ExpectedVersion: state.Version,
		Action: positionpolicy.ActionReapply, PolicyID: target, Actor: positionpolicy.ActorLocalOperator,
		Reason: positionpolicy.ReasonPolicyReapply, At: a217At,
		Reapply: &positionpolicy.ReapplyRequest{LowerProtection: lower},
	}
}

// a217Reapply 는 엔진 서비스가 하는 순서 그대로 preview → (preview 의 exit 진행 값을 결속) → apply 를 부름.
func a217Reapply(t *testing.T, j *Journal, id, target string, lower bool) (positionpolicy.Preview, positionpolicy.State, error) {
	t.Helper()
	req := a217Request(t, j, id, target, lower)
	preview, err := j.PreviewPositionPolicy(context.Background(), req)
	if err != nil {
		return preview, positionpolicy.State{}, err
	}
	if preview.Reapply == nil {
		t.Fatalf("REAPPLY preview carries no reapply section: %+v", preview)
	}
	expected := preview.Reapply.Before
	req.Reapply = &positionpolicy.ReapplyRequest{LowerProtection: lower, Expected: &expected}
	after, err := j.ApplyPositionPolicy(context.Background(), req)
	return preview, after, err
}

// a217Ledger 는 「아무것도 안 씀」을 재는 원장 사진임(exit 행 · lifecycle · 감사 두 표 · exit 이벤트).
type a217Ledger struct {
	Exit                                                ExitState
	Lifecycles, PolicyEvents, ReapplyEvents, ExitEvents int
}

func a217Snapshot(t *testing.T, j *Journal, id string) a217Ledger {
	t.Helper()
	count := func(table string) int {
		var n int
		if err := j.db.QueryRow(`SELECT count(*) FROM `+table+` WHERE position_id=?`, id).Scan(&n); err != nil {
			t.Fatalf("counting %s: %v", table, err)
		}
		return n
	}
	return a217Ledger{Exit: exitStateOf(t, j, id), Lifecycles: count("position_policy_lifecycles"),
		PolicyEvents: count("position_policy_events"), ReapplyEvents: count("position_policy_reapply_events"),
		ExitEvents: count("exit_events")}
}

func a217AssertUnchanged(t *testing.T, j *Journal, id string, before a217Ledger) {
	t.Helper()
	if after := a217Snapshot(t, j, id); !reflect.DeepEqual(before, after) {
		t.Fatalf("refused REAPPLY wrote something:\nbefore=%+v\nafter =%+v", before, after)
	}
}

func a217Identity(t *testing.T, policyID string) exitpolicy.PolicyIdentity {
	t.Helper()
	ladder, err := exitpolicy.CommonLadderForPosition(policyID, true)
	if err != nil {
		t.Fatal(err)
	}
	identity, err := ladder.Identity()
	if err != nil {
		t.Fatal(err)
	}
	return identity
}

// design §4-1: BALANCED rung2 → HYBRID_50. 정책만 바뀌고 진행 값 · generation 유지, 하향 미승인이라 보호선 10200 유지.
func TestA217ReapplyKeepsProgressAndProtectionWithoutApproval(t *testing.T) {
	j := exitFixture(t)
	a217Adopted(t, j, "p-a", 7, exitpolicy.CommonLadderBalanced)
	a217SetProgress(t, j, "p-a", "10420", "10200", 2, "0.4375")
	before := exitStateOf(t, j, "p-a")

	preview, after, err := a217Reapply(t, j, "p-a", exitpolicy.CommonLadderHybrid50, false)
	if err != nil {
		t.Fatal(err)
	}
	r := preview.Reapply
	if r.ComputedProtection != "10120" || r.AppliedProtection != "10200" || !r.LoweringAvailable ||
		r.TargetActiveRung != 1 || r.TargetPolicyID != exitpolicy.CommonLadderHybrid50 {
		t.Fatalf("preview = %+v", r)
	}
	if after.Version != 1 || after.Status != positionpolicy.StatusManaged ||
		after.DesiredPolicyID != exitpolicy.CommonLadderHybrid50 || after.EffectivePolicyID != exitpolicy.CommonLadderHybrid50 ||
		after.AdoptionGeneration != 1 {
		t.Fatalf("lifecycle after = %+v", after)
	}
	got := exitStateOf(t, j, "p-a")
	if got.PolicyKind != ExitPolicyLadder || got.PolicyIdentity != a217Identity(t, exitpolicy.CommonLadderHybrid50) {
		t.Fatalf("policy = %s %+v", got.PolicyKind, got.PolicyIdentity)
	}
	if got.EntryPrice != before.EntryPrice || got.InitialStop != before.InitialStop || got.InitialRisk != before.InitialRisk ||
		got.HighWater != "10420" || got.TakenRatioTotal != "0.4375" || got.LifecycleGeneration != before.LifecycleGeneration ||
		got.PositionGeneration != before.PositionGeneration || got.RatchetLevel != before.RatchetLevel {
		t.Fatalf("progress moved:\nbefore=%+v\nafter =%+v", before, got)
	}
	if got.ActiveRung != 1 || got.Baseline != "10200" || got.SnapshotStatus != SnapshotStatusSeed ||
		got.Snapshot.Snapshot != nil || got.Pending() || got.Completed {
		t.Fatalf("exit after = rung %d baseline %s status %s", got.ActiveRung, got.Baseline, got.SnapshotStatus)
	}
	audit, err := j.PositionPolicyAudit(context.Background(), "p-a")
	if err != nil || len(audit) != 1 || audit[0].Action != positionpolicy.ActionReapply ||
		audit[0].Reason != positionpolicy.ReasonPolicyReapply ||
		!strings.Contains(audit[0].AfterJSON, `"lower_protection_approved":false`) ||
		!strings.Contains(audit[0].BeforeJSON, `"Baseline":"10200"`) {
		t.Fatalf("audit = %+v err=%v", audit, err)
	}
	ledger := a217Snapshot(t, j, "p-a")
	if ledger.PolicyEvents != 0 || ledger.ReapplyEvents != 1 {
		t.Fatalf("audit rows = %+v — REAPPLY must use only the companion table", ledger)
	}
	events, err := j.ExitEvents(context.Background(), "p-a")
	if err != nil {
		t.Fatal(err)
	}
	last := events[len(events)-1]
	if last.Action != ExitEventReapplied || last.BaselineAfter != "10200" || last.LevelAfter != "1" ||
		last.HighWater != "10420" || last.ProposedIntentID != "" {
		t.Fatalf("REAPPLIED event = %+v", last)
	}
}

// design §4-2: 같은 입력 + 하향 승인 → 보호선 10120, 감사에 승인 true.
func TestA217ApprovedLoweringWritesTheNewProtectionAndAuditsIt(t *testing.T) {
	j := exitFixture(t)
	a217Adopted(t, j, "p-a", 7, exitpolicy.CommonLadderBalanced)
	a217SetProgress(t, j, "p-a", "10420", "10200", 2, "0.4375")
	if _, _, err := a217Reapply(t, j, "p-a", exitpolicy.CommonLadderHybrid50, true); err != nil {
		t.Fatal(err)
	}
	if got := exitStateOf(t, j, "p-a"); got.Baseline != "10120" || got.ActiveRung != 1 {
		t.Fatalf("lowered exit = rung %d baseline %s", got.ActiveRung, got.Baseline)
	}
	var approved int
	if err := j.db.QueryRow(`SELECT lower_protection_approved FROM position_policy_reapply_events
		WHERE position_id='p-a'`).Scan(&approved); err != nil || approved != 1 {
		t.Fatalf("approved column = %d err=%v", approved, err)
	}
	audit, _ := j.PositionPolicyAudit(context.Background(), "p-a")
	if len(audit) != 1 || !strings.Contains(audit[0].AfterJSON, `"lower_protection_approved":true`) {
		t.Fatalf("audit = %+v", audit)
	}
}

// design §4-3: 새 정책 보호선이 더 높으면 올라감.
func TestA217ReapplyRaisesProtection(t *testing.T) {
	j := exitFixture(t)
	a217Adopted(t, j, "p-a", 7, exitpolicy.CommonLadderHybrid50)
	a217SetProgress(t, j, "p-a", "10460", "10120", 1, "0.25")
	if _, _, err := a217Reapply(t, j, "p-a", exitpolicy.CommonLadderBalanced, false); err != nil {
		t.Fatal(err)
	}
	if got := exitStateOf(t, j, "p-a"); got.Baseline != "10200" || got.ActiveRung != 2 || got.TakenRatioTotal != "0.25" {
		t.Fatalf("raised exit = rung %d baseline %s taken %s", got.ActiveRung, got.Baseline, got.TakenRatioTotal)
	}
}

// design §4-4 · §4-14 · §4-16 · §4-17: 거부 각각 — preview 와 apply(현재 행으로 만든 기대값) 둘 다 거부, 아무것도 안 씀.
func TestA217RefusalsWriteNothing(t *testing.T) {
	cases := []struct {
		name   string
		setup  func(t *testing.T, j *Journal) string
		target string
		want   error
	}{
		// 엔진 진입 행은 LADDER 로 엶 — RATCHET 이면 RATCHET 거부(ErrIneligible 을 감쌈)가 provenance 거부를 가려 시험이 우연에 기댐.
		{"engine entry", func(t *testing.T, j *Journal) string {
			return a217EngineEntryLadder(t, j)
		}, exitpolicy.CommonLadderBalanced, positionpolicy.ErrIneligible},
		{"engine entry to the copy", func(t *testing.T, j *Journal) string {
			return a217EngineEntryLadder(t, j)
		}, exitpolicy.CommonLadderHybrid50AdoptedFloorOnly, positionpolicy.ErrIneligible},
		{"ratchet adopted", func(t *testing.T, j *Journal) string {
			a217Adopted(t, j, "p-r", 7, "")
			return "p-r"
		}, exitpolicy.CommonLadderHybrid50, positionpolicy.ErrReapplyRatchet},
		{"pending exit", func(t *testing.T, j *Journal) string {
			a217Adopted(t, j, "p-a", 7, exitpolicy.CommonLadderBalanced)
			if _, err := j.db.Exec(`UPDATE exit_states SET pending_action='LADDER_PARTIAL', pending_level='1' WHERE position_id='p-a'`); err != nil {
				t.Fatal(err)
			}
			return "p-a"
		}, exitpolicy.CommonLadderHybrid50, positionpolicy.ErrExitConflict},
		{"closing", func(t *testing.T, j *Journal) string {
			a217Adopted(t, j, "p-a", 7, exitpolicy.CommonLadderBalanced)
			if _, err := j.db.Exec(`UPDATE positions SET state='CLOSING' WHERE id='p-a'`); err != nil {
				t.Fatal(err)
			}
			return "p-a"
		}, exitpolicy.CommonLadderHybrid50, positionpolicy.ErrExitConflict},
		{"completed", func(t *testing.T, j *Journal) string {
			a217Adopted(t, j, "p-a", 7, exitpolicy.CommonLadderBalanced)
			if _, err := j.db.Exec(`UPDATE exit_states SET completed=1 WHERE position_id='p-a'`); err != nil {
				t.Fatal(err)
			}
			return "p-a"
		}, exitpolicy.CommonLadderHybrid50, positionpolicy.ErrExitConflict},
		{"same policy", func(t *testing.T, j *Journal) string {
			a217Adopted(t, j, "p-a", 7, exitpolicy.CommonLadderBalanced)
			return "p-a"
		}, exitpolicy.CommonLadderBalanced, positionpolicy.ErrReapplySamePolicy},
		{"unregistered", func(t *testing.T, j *Journal) string {
			a217Adopted(t, j, "p-a", 7, exitpolicy.CommonLadderBalanced)
			return "p-a"
		}, "COMMON_LADDER_NOPE", positionpolicy.ErrInvalidRequest},
		{"quarantined", func(t *testing.T, j *Journal) string {
			a217Adopted(t, j, "p-a", 7, exitpolicy.CommonLadderBalanced)
			if _, err := j.QuarantineExitSnapshot(context.Background(), "p-a", 7, QuarantineReasonAmbiguousRecovery, "a217 fixture"); err != nil {
				t.Fatal(err)
			}
			return "p-a"
		}, exitpolicy.CommonLadderHybrid50, positionpolicy.ErrReapplyQuarantined},
		{"BALANCED final take passed at +7 pct", func(t *testing.T, j *Journal) string {
			a217Adopted(t, j, "p-a", 7, exitpolicy.CommonLadderHybrid50)
			a217SetProgress(t, j, "p-a", "10700", "10380", 3, "0.5")
			return "p-a"
		}, exitpolicy.CommonLadderBalanced, positionpolicy.ErrReapplyFinalTakePassed},
		{"BALANCED final take exactly at +6.0 pct", func(t *testing.T, j *Journal) string {
			a217Adopted(t, j, "p-a", 7, exitpolicy.CommonLadderHybrid50)
			a217SetProgress(t, j, "p-a", "10600", "10250", 2, "0.5")
			return "p-a"
		}, exitpolicy.CommonLadderBalanced, positionpolicy.ErrReapplyFinalTakePassed},
		{"copy row to HYBRID_50", func(t *testing.T, j *Journal) string {
			a217Adopted(t, j, "p-c", 7, exitpolicy.CommonLadderHybrid50AdoptedFloorOnly)
			return "p-c"
		}, exitpolicy.CommonLadderHybrid50, positionpolicy.ErrReapplyFloorOnlyTarget},
		{"copy row to BALANCED", func(t *testing.T, j *Journal) string {
			a217Adopted(t, j, "p-c", 7, exitpolicy.CommonLadderHybrid50AdoptedFloorOnly)
			return "p-c"
		}, exitpolicy.CommonLadderBalanced, positionpolicy.ErrReapplyFloorOnlyTarget},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			j := exitFixture(t)
			id := c.setup(t, j)
			before := a217Snapshot(t, j, id)
			req := a217Request(t, j, id, c.target, false)
			if _, err := j.PreviewPositionPolicy(context.Background(), req); !errors.Is(err, c.want) ||
				(c.want == positionpolicy.ErrIneligible && errors.Is(err, positionpolicy.ErrReapplyRatchet)) {
				t.Fatalf("preview err = %v, want %v", err, c.want)
			}
			// apply 도 스스로 거부해야 함 — 현재 행에서 만든 기대값을 실어 preview 를 건너뛴 경우.
			progress := exitStateOf(t, j, id).ReapplyProgress()
			req.Reapply = &positionpolicy.ReapplyRequest{Expected: &progress}
			if _, err := j.ApplyPositionPolicy(context.Background(), req); !errors.Is(err, c.want) {
				t.Fatalf("apply err = %v, want %v", err, c.want)
			}
			a217AssertUnchanged(t, j, id, before)
		})
	}
}

// RELEASED 는 lifecycle 상태 거부(기존 ErrUnknownState), 아무것도 안 씀.
func TestA217ReleasedPositionIsRefused(t *testing.T) {
	j := exitFixture(t)
	a217Adopted(t, j, "p-a", 7, exitpolicy.CommonLadderBalanced)
	release := a217Request(t, j, "p-a", "", false)
	release.Action, release.Reason, release.Reapply = positionpolicy.ActionRelease, positionpolicy.ReasonRelease, nil
	if _, err := j.ApplyPositionPolicy(context.Background(), release); err != nil {
		t.Fatal(err)
	}
	before := a217Snapshot(t, j, "p-a")
	if _, err := j.PreviewPositionPolicy(context.Background(), a217Request(t, j, "p-a", exitpolicy.CommonLadderHybrid50, false)); !errors.Is(err, positionpolicy.ErrUnknownState) {
		t.Fatalf("preview err = %v", err)
	}
	a217AssertUnchanged(t, j, "p-a", before)
}

// apply 에 preview 결속 기대값이 없으면 fail-closed(엔진 서비스 밖에서 온 요청).
func TestA217ApplyWithoutTheBoundExpectationIsRefused(t *testing.T) {
	j := exitFixture(t)
	a217Adopted(t, j, "p-a", 7, exitpolicy.CommonLadderBalanced)
	before := a217Snapshot(t, j, "p-a")
	if _, err := j.ApplyPositionPolicy(context.Background(), a217Request(t, j, "p-a", exitpolicy.CommonLadderHybrid50, false)); !errors.Is(err, positionpolicy.ErrInvalidRequest) {
		t.Fatalf("apply without expectation err = %v", err)
	}
	a217AssertUnchanged(t, j, "p-a", before)
}

// a217Judgement 는 주어진 행 상태 · 정책으로 엔진과 같은 스냅숏 판정을 만듦(1.3 실험의 헬퍼와 같은 꼴).
func a217Judgement(t *testing.T, state ExitState, policyID, observation, price string) ExitJudgement {
	t.Helper()
	policy, err := exitpolicy.CommonLadderForPosition(policyID, true)
	if err != nil {
		t.Fatal(err)
	}
	identity, _ := policy.Identity()
	evaluation := exitpolicy.LadderSnapshotInput{
		Context: exitpolicy.SnapshotContext{PositionID: state.PositionID, PositionGeneration: state.PositionGeneration,
			ObservationID: observation, RemainingQuantity: "10"},
		Input: exitpolicy.LadderInput{EntryPrice: state.EntryPrice, InitialStop: state.InitialStop, ObservedPrice: price,
			HighWater: state.HighWater, Baseline: state.Baseline,
			State: exitpolicy.LadderState{PolicyID: identity.ID, PolicyVersion: identity.Version, PolicyDigest: identity.Digest,
				ActivatedRung: state.ActiveRung, TakenRatioTotal: state.TakenRatioTotal, PendingRung: exitpolicy.NoRung},
			Policy: policy},
	}
	snapshot, err := exitpolicy.EvaluateLadderSnapshot(evaluation)
	if err != nil {
		t.Fatal(err)
	}
	judgement := judgementForSnapshot(snapshot, exitpolicy.NewLadderRecoveryPolicy(evaluation))
	judgement.LifecycleGeneration = state.LifecycleGeneration
	version := state.LifecycleVersion
	judgement.LifecycleVersion = &version
	return judgement
}

// design §4-5 · M3: preview 뒤 엔진 판정이 행을 바꾸면 apply 는 version mismatch 와 같은 거부, 아무것도 안 씀.
func TestA217ExitMovedAfterPreviewRefusesTheApply(t *testing.T) {
	j := exitFixture(t)
	a217Adopted(t, j, "p-a", 7, exitpolicy.CommonLadderHybrid50)
	req := a217Request(t, j, "p-a", exitpolicy.CommonLadderBalanced, false)
	preview, err := j.PreviewPositionPolicy(context.Background(), req)
	if err != nil || preview.Reapply == nil {
		t.Fatalf("preview = %+v err=%v", preview, err)
	}
	// 엔진 판정: 고점 10260 → HYBRID_50 rung0.
	if err := j.RecordExitJudgement(context.Background(), a217Judgement(t, exitStateOf(t, j, "p-a"),
		exitpolicy.CommonLadderHybrid50, "obs-moved", "10260")); err != nil {
		t.Fatal(err)
	}
	before := a217Snapshot(t, j, "p-a")
	expected := preview.Reapply.Before
	req.Reapply = &positionpolicy.ReapplyRequest{Expected: &expected}
	if _, err := j.ApplyPositionPolicy(context.Background(), req); !errors.Is(err, positionpolicy.ErrVersionMismatch) {
		t.Fatalf("apply after exit moved err = %v", err)
	}
	a217AssertUnchanged(t, j, "p-a", before)
}

// design §4-19 · G2: preview 성공 뒤 격리가 생기면 쓰기 tx 안 검사가 거부 — 아무것도 안 쓰고 격리는 그대로.
func TestA217QuarantineCreatedAfterPreviewRefusesInsideTheWriteTransaction(t *testing.T) {
	j := exitFixture(t)
	a217Adopted(t, j, "p-a", 7, exitpolicy.CommonLadderBalanced)
	req := a217Request(t, j, "p-a", exitpolicy.CommonLadderHybrid50, false)
	preview, err := j.PreviewPositionPolicy(context.Background(), req)
	if err != nil || preview.Reapply == nil {
		t.Fatalf("preview = %+v err=%v", preview, err)
	}
	q, err := j.QuarantineExitSnapshot(context.Background(), "p-a", 7, QuarantineReasonAmbiguousRecovery, "a217 after preview")
	if err != nil {
		t.Fatal(err)
	}
	before := a217Snapshot(t, j, "p-a")
	expected := preview.Reapply.Before
	req.Reapply = &positionpolicy.ReapplyRequest{Expected: &expected}
	if _, err := j.ApplyPositionPolicy(context.Background(), req); !errors.Is(err, positionpolicy.ErrReapplyQuarantined) {
		t.Fatalf("apply after quarantine err = %v", err)
	}
	a217AssertUnchanged(t, j, "p-a", before)
	active, ok, err := j.ActiveExitSnapshotQuarantine(context.Background(), "p-a", 7)
	if err != nil || !ok || active.Version != q.Version {
		t.Fatalf("quarantine after refusal = %+v ok=%v err=%v", active, ok, err)
	}
}

// design §4-6: 주입 crash point 마다 lifecycle · exit state · 두 이벤트(REAPPLIED · 동반 감사)가 함께 롤백.
func TestA217ReapplyRollsBackTogetherAtEveryInjectedCrashPoint(t *testing.T) {
	for _, stage := range []string{"position_policy_after_state", "reapply_after_exit_state",
		"reapply_after_exit_event", "position_policy_after_audit"} {
		t.Run(stage, func(t *testing.T) {
			j := exitFixture(t)
			a217Adopted(t, j, "p-a", 7, exitpolicy.CommonLadderBalanced)
			a217SetProgress(t, j, "p-a", "10420", "10200", 2, "0.4375")
			before := a217Snapshot(t, j, "p-a")
			reached := false
			j.exitWriteHook = func(s string) error {
				if s == stage {
					reached = true
					return errors.New("injected crash point")
				}
				return nil
			}
			if _, _, err := a217Reapply(t, j, "p-a", exitpolicy.CommonLadderHybrid50, false); err == nil {
				t.Fatal("injected failure unexpectedly committed")
			}
			j.exitWriteHook = nil
			if !reached {
				t.Fatalf("crash point %s was never reached", stage)
			}
			a217AssertUnchanged(t, j, "p-a", before)
		})
	}
}

// design §4-7 · M2 · F1: REAPPLY 전 lifecycle version 으로 읽은 늦은 판정은 거부 — 정책 복귀 · 보호선 하향 없음.
// lifecycle 행이 없는 포지션(version 0)과 이미 명령을 받은 포지션 둘 다. 엔진 읽기(ExitState · OpenExitStateResults)가 version 을 실음.
func TestA217LateJudgementFromBeforeTheReapplyIsRefused(t *testing.T) {
	for _, withLifecycle := range []bool{false, true} {
		name := "no lifecycle row (version 0)"
		if withLifecycle {
			name = "lifecycle row from an earlier command"
		}
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			j := exitFixture(t)
			a217Adopted(t, j, "p-a", 7, exitpolicy.CommonLadderHybrid50)
			// J1: 고점 10260 → HYBRID_50 rung0, 보호선 10000.
			if err := j.RecordExitJudgement(ctx, a217Judgement(t, exitStateOf(t, j, "p-a"),
				exitpolicy.CommonLadderHybrid50, "obs-1", "10260")); err != nil {
				t.Fatal(err)
			}
			wantVersion := int64(0)
			if withLifecycle {
				override := a217Request(t, j, "p-a", exitpolicy.CommonLadderRunner, false)
				override.Action, override.Reason, override.Reapply = positionpolicy.ActionOverride, positionpolicy.ReasonPolicyOverride, nil
				if _, err := j.ApplyPositionPolicy(ctx, override); err != nil {
					t.Fatal(err)
				}
				wantVersion = 1
			}
			pre := exitStateOf(t, j, "p-a")
			if pre.LifecycleVersion != wantVersion {
				t.Fatalf("ExitState lifecycle version = %d, want %d", pre.LifecycleVersion, wantVersion)
			}
			late := a217Judgement(t, pre, exitpolicy.CommonLadderHybrid50, "obs-late", "10270")
			// REAPPLY → BALANCED: 고점 10260 = +2.6% → rung1 lock 1.0% = 10100 = max(10000, 10100).
			if _, _, err := a217Reapply(t, j, "p-a", exitpolicy.CommonLadderBalanced, false); err != nil {
				t.Fatal(err)
			}
			mid := exitStateOf(t, j, "p-a")
			if mid.Baseline != "10100" || mid.LifecycleVersion != wantVersion+1 {
				t.Fatalf("after REAPPLY baseline %s version %d", mid.Baseline, mid.LifecycleVersion)
			}
			results, err := j.OpenExitStateResults(ctx, "acct-1")
			if err != nil || len(results) != 1 || results[0].State.LifecycleVersion != wantVersion+1 {
				t.Fatalf("OpenExitStateResults = %+v err=%v", results, err)
			}
			if err := j.RecordExitJudgement(ctx, late); !errors.Is(err, ErrExitLifecycleStale) {
				t.Fatalf("late judgement err = %v, want ErrExitLifecycleStale", err)
			}
			post := exitStateOf(t, j, "p-a")
			if post.PolicyIdentity != a217Identity(t, exitpolicy.CommonLadderBalanced) || post.Baseline != "10100" ||
				post.ActiveRung != 1 || post.SnapshotStatus != SnapshotStatusSeed {
				t.Fatalf("late judgement changed the row: policy %s baseline %s rung %d", post.PolicyID, post.Baseline, post.ActiveRung)
			}
			// 대조: 새 상태 · 현재 version 으로 다시 계산한 판정은 기록됨(가드는 version 만 봄).
			if err := j.RecordExitJudgement(ctx, a217Judgement(t, post, exitpolicy.CommonLadderBalanced, "obs-2", "10270")); err != nil {
				t.Fatalf("fresh judgement after REAPPLY: %v", err)
			}
		})
	}
}

// design §4-12 · F5: REAPPLY 뒤 옛 정책 heartbeat(RefreshExitObservation)는 거부, 행 무변경.
func TestA217OldPolicyHeartbeatAfterReapplyIsRefused(t *testing.T) {
	ctx := context.Background()
	j := exitFixture(t)
	a217Adopted(t, j, "p-a", 7, exitpolicy.CommonLadderHybrid50)
	if err := j.RecordExitJudgement(ctx, a217Judgement(t, exitStateOf(t, j, "p-a"),
		exitpolicy.CommonLadderHybrid50, "obs-1", "10260")); err != nil {
		t.Fatal(err)
	}
	pre := exitStateOf(t, j, "p-a")
	flat := a217Judgement(t, pre, exitpolicy.CommonLadderHybrid50, "obs-flat", "10250")
	if _, _, err := a217Reapply(t, j, "p-a", exitpolicy.CommonLadderBalanced, false); err != nil {
		t.Fatal(err)
	}
	before := a217Snapshot(t, j, "p-a")
	err := j.RefreshExitObservation(ctx, ExitObservationRefresh{PositionID: "p-a",
		LifecycleGeneration: pre.LifecycleGeneration, Snapshot: flat.Snapshot, RecoveryPolicy: flat.RecoveryPolicy,
		ObservationSource: flat.ObservationSource, ObservedAt: flat.ObservedAt, Provenance: flat.Provenance})
	if err == nil {
		t.Fatal("old-policy heartbeat was accepted after REAPPLY")
	}
	a217AssertUnchanged(t, j, "p-a", before)
}

// design §4-13 · F6: REAPPLIED 이벤트가 있어도 ExitEvents · 계정 exit 이력 읽기가 깨지지 않고, 그 행의 증거 열 · intent 는 비어 있음.
func TestA217ReappliedEventKeepsExitHistoryReadable(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "journal.db")
	j := openTestJournalAt(t, path)
	if err := j.SetApplyHooks(ApplyHooks{Project: ProjectPosition, Exit: ApplyExitFill}); err != nil {
		t.Fatal(err)
	}
	a217Adopted(t, j, "p-a", 7, exitpolicy.CommonLadderBalanced)
	if _, _, err := a217Reapply(t, j, "p-a", exitpolicy.CommonLadderHybrid50, false); err != nil {
		t.Fatal(err)
	}
	if _, err := j.ExitEvents(ctx, "p-a"); err != nil {
		t.Fatalf("ExitEvents after REAPPLIED: %v", err)
	}
	var evidence sql.NullString
	var intent sql.NullString
	if err := j.db.QueryRow(`SELECT coalesce(policy_id,'')||coalesce(snapshot_id,'')||coalesce(decision_id,'')||
		coalesce(effective_snapshot_json,'')||coalesce(observation_id,''), proposed_intent_id
		FROM exit_events WHERE position_id='p-a' AND action=?`, ExitEventReapplied).Scan(&evidence, &intent); err != nil {
		t.Fatal(err)
	}
	if evidence.String != "" || intent.Valid {
		t.Fatalf("REAPPLIED row carries evidence %q / intent %v", evidence.String, intent)
	}
	ro, err := OpenReadOnly(ctx, ReadOnlyOptions{Path: path})
	if err != nil {
		t.Fatal(err)
	}
	defer ro.Close()
	events, err := ro.AccountExitEvents(ctx, "acct-1", 50)
	if err != nil {
		t.Fatalf("AccountExitEvents after REAPPLIED: %v", err)
	}
	found := false
	for _, event := range events {
		found = found || event.Event.Action == ExitEventReapplied
	}
	if !found {
		t.Fatalf("account exit history lacks the REAPPLIED row: %+v", events)
	}
}

// design §4-9: REAPPLY 는 generation 을 올리지 않으므로 성과 분석의 「재편입」 판정에 걸리지 않음.
func TestA217ReappliedPositionIsNotReadAsReadopted(t *testing.T) {
	j := exitFixture(t)
	a217Adopted(t, j, "p-a", 7, exitpolicy.CommonLadderBalanced)
	if _, _, err := a217Reapply(t, j, "p-a", exitpolicy.CommonLadderHybrid50, false); err != nil {
		t.Fatal(err)
	}
	if _, reason := adoptionEpoch(context.Background(), journalReader{j: j}, "p-a"); reason == OutcomeRefusalReadopted {
		t.Fatal("a REAPPLY was classified as a re-adoption")
	}
	if got := exitStateOf(t, j, "p-a"); got.LifecycleGeneration != 1 {
		t.Fatalf("lifecycle generation = %d", got.LifecycleGeneration)
	}
}

// design §4-15: 편입 HYBRID_50 → 사본. rung · 보호선은 같은 표라 그대로, identity 는 사본.
func TestA217HybridToTheFloorOnlyCopyKeepsRungAndProtection(t *testing.T) {
	j := exitFixture(t)
	a217Adopted(t, j, "p-a", 7, exitpolicy.CommonLadderHybrid50)
	a217SetProgress(t, j, "p-a", "10310", "10120", 1, "0.25")
	if _, _, err := a217Reapply(t, j, "p-a", exitpolicy.CommonLadderHybrid50AdoptedFloorOnly, false); err != nil {
		t.Fatal(err)
	}
	got := exitStateOf(t, j, "p-a")
	if got.PolicyIdentity != a217Identity(t, exitpolicy.CommonLadderHybrid50AdoptedFloorOnly) ||
		got.ActiveRung != 1 || got.Baseline != "10120" || got.TakenRatioTotal != "0.25" {
		t.Fatalf("copy exit = %+v", got)
	}
	// 사본 행 → RUNNER 는 허용(§4-16).
	if _, _, err := a217Reapply(t, j, "p-a", exitpolicy.CommonLadderRunner, false); err != nil {
		t.Fatalf("copy → RUNNER: %v", err)
	}
}

// design §4-10: v36 → v37 은 동반 표만 더함 — 기존 표 정의 · 행 무변.
func TestA217MigrationV36ToV37AddsOnlyTheCompanionTable(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "journal.db")
	old := openJournalAtSchema(t, path, 36)
	if _, err := old.db.Exec(`INSERT INTO positions (id, account_ref, market, symbol, instance_seq, state, quantity, avg_price)
		VALUES ('p-old','acct-1','kr','005930',1,'OPEN','10','70000');
		INSERT INTO position_policy_lifecycles VALUES ('p-old',1,1,'MANAGED','COMMON_LADDER_BALANCED','t0','t0');
		INSERT INTO position_policy_events (position_id,adoption_generation,action,before_json,after_json,actor,reason,created_at)
		VALUES ('p-old',1,'OVERRIDE','{}','{}','LOCAL_OPERATOR','OPERATOR_POLICY_OVERRIDE','t0');`); err != nil {
		t.Fatal(err)
	}
	definition := func(j *Journal, table string) string {
		var sqlText string
		if err := j.db.QueryRow(`SELECT sql FROM sqlite_master WHERE type='table' AND name=?`, table).Scan(&sqlText); err != nil {
			t.Fatalf("%s definition: %v", table, err)
		}
		return sqlText
	}
	oldEvents, oldLifecycles := definition(old, "position_policy_events"), definition(old, "position_policy_lifecycles")
	if err := old.Close(); err != nil {
		t.Fatal(err)
	}
	j := openJournalAtSchema(t, path, 37)
	defer j.Close()
	// a218: 상수 단언(SchemaVersion == 37)은 v38 에서 뺌 — 이 시험은 v37 단계로 연 저널의 버전만 잼.
	if version, err := j.SchemaVersion(ctx); err != nil || version != 37 {
		t.Fatalf("version=%d err=%v", version, err)
	}
	if definition(j, "position_policy_events") != oldEvents || definition(j, "position_policy_lifecycles") != oldLifecycles {
		t.Fatal("v37 changed an existing table definition")
	}
	var events, reapply int
	if err := j.db.QueryRow(`SELECT count(*) FROM position_policy_events`).Scan(&events); err != nil || events != 1 {
		t.Fatalf("legacy audit rows = %d err=%v", events, err)
	}
	if err := j.db.QueryRow(`SELECT count(*) FROM position_policy_reapply_events`).Scan(&reapply); err != nil || reapply != 0 {
		t.Fatalf("companion rows = %d err=%v", reapply, err)
	}
	if !strings.Contains(definition(j, "position_policy_reapply_events"), "REFERENCES position_policy_lifecycles") {
		t.Fatal("companion table lacks the lifecycle foreign key")
	}
}

// positionpolicy 의 exit kind 상수는 원장의 LADDER 표기와 같아야 함(순환 import 없이 두 곳에 있는 값).
func TestA217ExitKindMatchesTheJournal(t *testing.T) {
	if positionpolicy.ExitKindLadder != ExitPolicyLadder {
		t.Fatalf("positionpolicy.ExitKindLadder = %q, journal = %q", positionpolicy.ExitKindLadder, ExitPolicyLadder)
	}
}

// a217Legacy 는 v10 증거 17 열을 비운 옛 exit 행을 만듦(TestKnownLegacyIdentityIsResolvedInMemoryWithoutBackfill 와 같은 UPDATE).
func a217Legacy(t *testing.T, j *Journal, id string) {
	t.Helper()
	if _, err := j.db.Exec(`UPDATE exit_states SET snapshot_status=NULL, policy_version=NULL,
		policy_digest=NULL, snapshot_id=NULL, decision_id=NULL, observation_id=NULL,
		position_generation=NULL, next_target=NULL, next_protection=NULL,
		last_observation_source=NULL, last_observed_at=NULL, snapshot_action=NULL,
		snapshot_ratio=NULL, projected_quantity=NULL, state_only=NULL,
		suppressed_reason=NULL, effective_snapshot_json=NULL WHERE position_id=?`, id); err != nil {
		t.Fatal(err)
	}
}

// 구현 리뷰 r1 R1: v10 증거가 없는 옛 exit 행의 REAPPLY 는 preview · apply 둘 다 거부하고 아무것도 안 씀 — 덮으면 position_generation 이
// 빈 채 SEED 가 되어 행이 손상(partial_policy_tuple)으로 읽히고 엔진이 매 주기 격리해 손절 판정이 멈췄음(리뷰 탐침).
func TestA217LegacyExitRowIsRefusedAndStaysReadable(t *testing.T) {
	j := exitFixture(t)
	a217Adopted(t, j, "p-a", 7, exitpolicy.CommonLadderBalanced)
	a217Legacy(t, j, "p-a")
	if results, err := j.OpenExitStateResults(context.Background(), "acct-1"); err != nil || len(results) != 1 ||
		results[0].Corruption != nil || results[0].State.Snapshot.UnknownReason != "legacy_snapshot_absent" {
		t.Fatalf("fixture is not a readable legacy row: %+v err=%v", results, err)
	}
	before := a217Snapshot(t, j, "p-a")
	req := a217Request(t, j, "p-a", exitpolicy.CommonLadderHybrid50, false)
	if _, err := j.PreviewPositionPolicy(context.Background(), req); !errors.Is(err, positionpolicy.ErrReapplyLegacyExit) ||
		!errors.Is(err, positionpolicy.ErrUnknownState) {
		t.Fatalf("preview err = %v, want ErrReapplyLegacyExit", err)
	}
	progress := exitStateOf(t, j, "p-a").ReapplyProgress()
	req.Reapply = &positionpolicy.ReapplyRequest{Expected: &progress}
	if _, err := j.ApplyPositionPolicy(context.Background(), req); !errors.Is(err, positionpolicy.ErrReapplyLegacyExit) {
		t.Fatalf("apply err = %v, want ErrReapplyLegacyExit", err)
	}
	a217AssertUnchanged(t, j, "p-a", before)
	results, err := j.OpenExitStateResults(context.Background(), "acct-1")
	if err != nil || len(results) != 1 || results[0].Corruption != nil {
		t.Fatalf("legacy row after the refusal: %+v err=%v", results, err)
	}
}

// 구현 리뷰 r1 R2: exit 행 · REAPPLIED 이벤트 시각은 apply 시점 서버 시각(journal 시계), lifecycle · 감사는 preview 때 찍은 req.At.
func TestA217ExitTimestampsAreTheApplyTime(t *testing.T) {
	j := exitFixture(t)
	a217Adopted(t, j, "p-a", 7, exitpolicy.CommonLadderBalanced)
	_, after, err := a217Reapply(t, j, "p-a", exitpolicy.CommonLadderHybrid50, false)
	if err != nil {
		t.Fatal(err)
	}
	applyTime := j.nowString()
	preview := a217At.UTC().Format(time.RFC3339Nano)
	if applyTime == preview {
		t.Fatal("fixture clock equals req.At — the test cannot tell the two apart")
	}
	if after.UpdatedAt != preview {
		t.Fatalf("lifecycle updated_at = %s, want req.At %s", after.UpdatedAt, preview)
	}
	if got := exitStateOf(t, j, "p-a"); got.UpdatedAt != applyTime {
		t.Fatalf("exit updated_at = %s, want apply time %s", got.UpdatedAt, applyTime)
	}
	events, err := j.ExitEvents(context.Background(), "p-a")
	if err != nil {
		t.Fatal(err)
	}
	if last := events[len(events)-1]; last.Action != ExitEventReapplied || last.CreatedAt != applyTime {
		t.Fatalf("REAPPLIED event = %+v, want created_at %s", last, applyTime)
	}
}

// gstack GS2: lifecycle 은 MANAGED 인데 exit 행이 없으면 분류 없는 오류가 아니라 ErrUnknownState(행 없음 이름으로 분류).
func TestA217ManagedLifecycleWithoutExitRowIsUnknownState(t *testing.T) {
	j := exitFixture(t)
	a217Adopted(t, j, "p-a", 7, exitpolicy.CommonLadderBalanced)
	if _, err := j.db.Exec(`INSERT INTO position_policy_lifecycles VALUES ('p-a',1,1,'MANAGED',NULL,'t0','t0');
		DELETE FROM exit_events WHERE position_id='p-a'; DELETE FROM exit_states WHERE position_id='p-a'`); err != nil {
		t.Fatal(err)
	}
	if _, err := j.PreviewPositionPolicy(context.Background(), a217Request(t, j, "p-a", exitpolicy.CommonLadderHybrid50, false)); !errors.Is(err, positionpolicy.ErrUnknownState) {
		t.Fatalf("preview err = %v, want ErrUnknownState", err)
	}
}
