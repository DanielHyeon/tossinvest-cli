"""a217 4.1 변이 목록 — tasks 4.1 의 최소 목록 + 보강(M4b · M11b). 각 old 는 사본 파일에서 정확히 한 번 나와야 함(하네스가 단언)."""

PKGS = ["./internal/positionpolicy", "./internal/journal", "./internal/app/engine"]
RUN = "TestA217"
PP = "internal/positionpolicy/a217_reapply.go"
JR = "internal/journal/a217_reapply.go"


def m(id_, what, file, old, new):
    return {"id": id_, "what": what, "file": file, "old": old, "new": new, "pkgs": PKGS, "run": RUN}


MUTANTS = [
    m("M1", "max 를 새 값으로 — 하향 무승인(P_new 를 늘 씀)", PP,
      "if computed.Cmp(baseline) > 0 || (plan.LoweringAvailable && lower) {", "if true {"),
    m("M2", "generation 증가 — exit lifecycle_generation +1", JR,
      "snapshot_status=?,snapshot_id=NULL,", "snapshot_status=?,lifecycle_generation=coalesce(lifecycle_generation,1)+1,snapshot_id=NULL,"),
    m("M3", "high-water · taken 초기화", JR,
      "snapshot_status=?,snapshot_id=NULL,", "snapshot_status=?,high_water=entry_price,taken_ratio_total='0',snapshot_id=NULL,"),
    m("M4a", "하향 플래그 capability 결속 제거(엔진이 하향 선택을 버림)", "internal/app/engine/a217_reapply_binding.go",
      "bound.LowerProtection = req.Reapply.LowerProtection", "bound.LowerProtection = false"),
    m("M4b", "브라우저 confirm 이 하향을 정함(결속 우회)", "internal/app/engine/position_policy_command.go",
      "result, err := s.j.ApplyPositionPolicy(ctx, grant.request)",
      "request := grant.request\n\tif apply.Confirmed && request.Reapply != nil {\n\t\tr := *request.Reapply\n\t\tr.LowerProtection = true\n\t\trequest.Reapply = &r\n\t}\n\tresult, err := s.j.ApplyPositionPolicy(ctx, request)"),
    m("M5", "preview-before 비교 제거(M3)", JR,
      "if before != *req.Reapply.Expected {", "if false {"),
    m("M6", "lifecycle version 판정 가드 제거(M2)", "internal/journal/exit_state.go",
      "if judgement.LifecycleVersion != nil && *judgement.LifecycleVersion != lifecycleVersion {", "if false {"),
    m("M7", "엔진 판정이 version 을 안 실음(nil)", "internal/app/engine/exitloop.go",
      "LifecycleVersion: &m.state.LifecycleVersion,", "LifecycleVersion: nil,"),
    m("M8", "lifecycle 행 없음(version 0)을 nil 로 매핑", "internal/app/engine/exitloop.go",
      "LifecycleVersion: &m.state.LifecycleVersion,",
      "LifecycleVersion: func() *int64 {\n\t\t\tif m.state.LifecycleVersion == 0 {\n\t\t\t\treturn nil\n\t\t\t}\n\t\t\treturn &m.state.LifecycleVersion\n\t\t}(),"),
    m("M9", "격리 거부 제거", JR,
      "} else if active {", "} else if false && active {"),
    m("M10", "격리 검사를 쓰기 tx 밖(preview)으로만 — 쓰기 tx 는 격리를 안 봄", JR,
      "state, err := readReapplyExitTx(ctx, tx, id)",
      "scanned, err := scanExitStateResult(tx.QueryRowContext(ctx, exitStateSelect+` WHERE position_id=?`, id))\n\tstate := scanned.State"),
    m("M11", "openState 경로(Journal.ExitState) version 누락", "internal/journal/apply_hook.go",
      'result, err := scanVersionedExitStateResult(j.db.QueryRowContext(ctx,\n\t\texitStateVersionedSelect+" WHERE e.position_id = ?", strings.TrimSpace(positionID)))',
      'result, err := scanExitStateResult(j.db.QueryRowContext(ctx,\n\t\texitStateSelect+" WHERE position_id = ?", strings.TrimSpace(positionID)))'),
    m("M11b", "작업 집합 경로(OpenExitStateResults) version 누락(0 으로)", "internal/journal/exit_snapshot.go",
      "result, err := scanVersionedExitStateResult(rows)",
      "result, err := scanVersionedExitStateResult(rows)\n\t\tresult.State.LifecycleVersion = 0"),
    m("M12", "FinalTakeFull 거부 제거(§8 B3)", PP,
      "if ladder.FinalTakeFull && rung == len(ladder.Rungs)-1 {", "if false {"),
    m("M13", "사본 행 부분익절 대상 거부 제거(§9)", PP,
      "if exitpolicy.IsAdoptedFloorOnlyPolicyID(current.PolicyID) && !floorOnlyLadder(ladder) {", "if false {"),
    m("M14", "SEED → EVALUATED", JR,
      "plan.AppliedProtection, after.UpdatedAt, SnapshotStatusSeed, id)",
      "plan.AppliedProtection, after.UpdatedAt, SnapshotStatusEvaluated, id)"),
    m("M15", "OVERRIDE 가 사본 ID 를 받음", "internal/positionpolicy/model.go",
      "if _, ok := exitpolicy.CommonPolicyByID(policyID); !ok {", "if !IsReapplyTarget(policyID) {"),
    m("M16", "REAPPLY 를 기존 position_policy_events 경로로 기록(동반 표 우회)", "internal/journal/position_policy.go",
      "return j.finishReapplyTx(ctx, tx, current, after, req)", "_ = j.finishReapplyTx"),
    m("M17", "provenance 검사 제거(REAPPLY case)", "internal/journal/position_policy.go",
      "은 exit 행을 읽는 쪽(PlanReapply)이 함.\n\t\tif !current.ExternalLifecycleEligible() {",
      "은 exit 행을 읽는 쪽(PlanReapply)이 함.\n\t\tif false {"),
]

# 구현 리뷰 r1 처분(Manager 2026-12-03) — R1 「legacy 거부 제거」(필수) · R2 · R3 보강.
MUTANTS += [
    m("M18", "legacy(v10 증거 없음) exit 행 거부 제거(R1)", JR,
      'if result.State.SnapshotStatus == "" || result.State.PositionGeneration < 0 {', "if false {"),
    m("M19", "exit 행 · REAPPLIED 시각을 preview 시각(req.At)으로(R2)", JR,
      "now := j.nowString()", "now := after.UpdatedAt"),
    m("M20", "하향 확인 누락을 일반 확인 오류로(R3)", "internal/app/engine/position_policy_command.go",
      "return positionpolicy.State{}, positionpolicy.ErrLowerProtectionConfirmationRequired",
      "return positionpolicy.State{}, positionpolicy.ErrConfirmationRequired"),
]
