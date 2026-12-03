# a217 4.1 변이 원장

- 하네스: `harness.py`(사본 · pid 디렉터리 · 시작 sha 단언 · 무변이 대조군 먼저 · 한 번에 한 변이 · 복원 sha256 단언 · 전용 GOCACHE + `-trimpath`), 목록 `mutants.py`.
- 대상: HEAD `e21057b1c`(GREEN) — 사본 `/tmp/claude-1000/-mnt-D-Axipient-workspace-TossOS/301659bc-5238-4fe8-bdaf-873fdfb91f01/scratchpad/mut/mut-4138328`. 원문 `run.log` · `ledger.json`(M10 재실행은 `run-M10.log` · `ledger-M10.json`).
- 무변이 대조군: `go test -count=1 -run TestA217 ./internal/positionpolicy ./internal/journal ./internal/app/engine` → rc=0(run.log 첫 절).
- 닿음: 모든 변이는 사본 파일에서 정확히 한 자리 치환(개수 1 단언)이고, 판정은 컴파일 성공 뒤 **행동 시험의 FAIL** 로 남(아래 첫 실패 시험). 컴파일 실패로 「잡힌」 변이는 0(M10 1 차 실행은 무효 처리 후 재실행).
- 결과: **19 개 전부 CAUGHT, SURVIVED 0**. tasks 4.1 최소 목록 17 항목 + 보강 2(M4b 브라우저 confirm 이 하향을 정함 · M11b 작업 집합 경로 version 0).

| # | 변이 | 파일 | 판정 | 첫 실패 시험(최대 3) | 비고 |
|---|---|---|---|---|---|
| M1 | max 를 새 값으로 — 하향 무승인(P_new 를 늘 씀) | `internal/positionpolicy/a217_reapply.go` | **CAUGHT** | --- FAIL: TestA217PlanReapplyKeepsTheHigherProtectionUnlessLoweringIsApproved (0.00s); --- FAIL: TestA217ReapplyKeepsProgressAndProtectionWithoutApproval (0.32s); --- FAIL: TestA217KeepCapabilityNeverLowersEvenWhenConfirmed (0.31s) |  |
| M2 | generation 증가 — exit lifecycle_generation +1 | `internal/journal/a217_reapply.go` | **CAUGHT** | --- FAIL: TestA217ReapplyKeepsProgressAndProtectionWithoutApproval (0.27s); --- FAIL: TestA217LateJudgementFromBeforeTheReapplyIsRefused (0.46s); --- FAIL: TestA217LateJudgementFromBeforeTheReapplyIsRefused/no_lifecycle_row_(version_0) (0.23s) |  |
| M3 | high-water · taken 초기화 | `internal/journal/a217_reapply.go` | **CAUGHT** | --- FAIL: TestA217ReapplyKeepsProgressAndProtectionWithoutApproval (0.25s); --- FAIL: TestA217ReapplyRaisesProtection (0.28s); --- FAIL: TestA217HybridToTheFloorOnlyCopyKeepsRungAndProtection (0.23s) |  |
| M4a | 하향 플래그 capability 결속 제거(엔진이 하향 선택을 버림) | `internal/app/engine/a217_reapply_binding.go` | **CAUGHT** | --- FAIL: TestA217LowerCapabilityRequiresConfirmationAndIsNotConsumedWithoutIt (0.29s); --- FAIL: TestA217LowerCapabilityWaitsThreeSeconds (0.29s) |  |
| M4b | 브라우저 confirm 이 하향을 정함(결속 우회) | `internal/app/engine/position_policy_command.go` | **CAUGHT** | --- FAIL: TestA217KeepCapabilityNeverLowersEvenWhenConfirmed (0.29s) |  |
| M5 | preview-before 비교 제거(M3) | `internal/journal/a217_reapply.go` | **CAUGHT** | --- FAIL: TestA217ExitMovedAfterPreviewRefusesTheApply (0.22s) |  |
| M6 | lifecycle version 판정 가드 제거(M2) | `internal/journal/exit_state.go` | **CAUGHT** | --- FAIL: TestA217LateJudgementFromBeforeTheReapplyIsRefused (0.48s); --- FAIL: TestA217LateJudgementFromBeforeTheReapplyIsRefused/no_lifecycle_row_(version_0) (0.23s); --- FAIL: TestA217LateJudgementFromBeforeTheReapplyIsRefused/lifecycle_row_from_an_earlier_command (0.24s) |  |
| M7 | 엔진 판정이 version 을 안 실음(nil) | `internal/app/engine/exitloop.go` | **CAUGHT** | --- FAIL: TestA217OpenStateCycleJudgementIsRefusedWhenAReapplyLandsBeforeItIsRecorded (0.32s); --- FAIL: TestA217WorkingSetCycleJudgementIsRefusedWhenAReapplyLandsBeforeItIsRecorded (0.32s) |  |
| M8 | lifecycle 행 없음(version 0)을 nil 로 매핑 | `internal/app/engine/exitloop.go` | **CAUGHT** | --- FAIL: TestA217OpenStateCycleJudgementIsRefusedWhenAReapplyLandsBeforeItIsRecorded (0.34s); --- FAIL: TestA217WorkingSetCycleJudgementIsRefusedWhenAReapplyLandsBeforeItIsRecorded (0.32s) |  |
| M9 | 격리 거부 제거 | `internal/journal/a217_reapply.go` | **CAUGHT** | --- FAIL: TestA217RefusalsWriteNothing (3.49s); --- FAIL: TestA217RefusalsWriteNothing/quarantined (0.22s); --- FAIL: TestA217QuarantineCreatedAfterPreviewRefusesInsideTheWriteTransaction (0.22s) |  |
| M10 | 격리 검사를 쓰기 tx 밖(preview)으로만 — 쓰기 tx 는 격리를 안 봄 | `internal/journal/a217_reapply.go` | **CAUGHT** | --- FAIL: TestA217RefusalsWriteNothing (3.36s); --- FAIL: TestA217RefusalsWriteNothing/quarantined (0.23s); --- FAIL: TestA217QuarantineCreatedAfterPreviewRefusesInsideTheWriteTransaction (0.27s) | 1차는 사본 컴파일 실패(`result` 이름 겹침 — 판정 아님) → 변이 이름을 고쳐 `A217_ONLY=M10` 으로 재실행(HEAD 14e2308b3 — e21057b1c 와 생산 diff 0, a163 핀 시험 한 줄만 다름) |
| M11 | openState 경로(Journal.ExitState) version 누락 | `internal/journal/apply_hook.go` | **CAUGHT** | --- FAIL: TestA217LateJudgementFromBeforeTheReapplyIsRefused (0.45s); --- FAIL: TestA217LateJudgementFromBeforeTheReapplyIsRefused/no_lifecycle_row_(version_0) (0.23s); --- FAIL: TestA217LateJudgementFromBeforeTheReapplyIsRefused/lifecycle_row_from_an_earlier_command (0.22s) |  |
| M11b | 작업 집합 경로(OpenExitStateResults) version 누락(0 으로) | `internal/journal/exit_snapshot.go` | **CAUGHT** | --- FAIL: TestA217LateJudgementFromBeforeTheReapplyIsRefused (0.52s); --- FAIL: TestA217LateJudgementFromBeforeTheReapplyIsRefused/no_lifecycle_row_(version_0) (0.27s); --- FAIL: TestA217LateJudgementFromBeforeTheReapplyIsRefused/lifecycle_row_from_an_earlier_command (0.25s) |  |
| M12 | FinalTakeFull 거부 제거(§8 B3) | `internal/positionpolicy/a217_reapply.go` | **CAUGHT** | --- FAIL: TestA217FinalTakeFullBoundaryIsTheLadderItself (0.00s); --- FAIL: TestA217RefusalsWriteNothing (3.29s); --- FAIL: TestA217RefusalsWriteNothing/BALANCED_final_take_passed_at_+7_pct (0.23s) |  |
| M13 | 사본 행 부분익절 대상 거부 제거(§9) | `internal/positionpolicy/a217_reapply.go` | **CAUGHT** | --- FAIL: TestA217FloorOnlyCopyRowsMoveOnlyToFloorOnlyLadders (0.00s); --- FAIL: TestA217RefusalsWriteNothing (3.30s); --- FAIL: TestA217RefusalsWriteNothing/copy_row_to_HYBRID_50 (0.22s) |  |
| M14 | SEED → EVALUATED | `internal/journal/a217_reapply.go` | **CAUGHT** | --- FAIL: TestA217ReapplyKeepsProgressAndProtectionWithoutApproval (0.31s); --- FAIL: TestA217LateJudgementFromBeforeTheReapplyIsRefused (0.45s); --- FAIL: TestA217LateJudgementFromBeforeTheReapplyIsRefused/no_lifecycle_row_(version_0) (0.23s) |  |
| M15 | OVERRIDE 가 사본 ID 를 받음 | `internal/positionpolicy/model.go` | **CAUGHT** | --- FAIL: TestA217ValidateAcceptsTheCopyOnlyForReapply (0.00s) |  |
| M16 | REAPPLY 를 기존 position_policy_events 경로로 기록(동반 표 우회) | `internal/journal/position_policy.go` | **CAUGHT** | --- FAIL: TestA217ReapplyKeepsProgressAndProtectionWithoutApproval (0.26s); --- FAIL: TestA217ApprovedLoweringWritesTheNewProtectionAndAuditsIt (0.23s); --- FAIL: TestA217ReapplyRaisesProtection (0.25s) |  |
| M17 | provenance 검사 제거(REAPPLY case) | `internal/journal/position_policy.go` | **CAUGHT** | --- FAIL: TestA217RefusalsWriteNothing (3.40s); --- FAIL: TestA217RefusalsWriteNothing/engine_entry (0.30s); --- FAIL: TestA217RefusalsWriteNothing/engine_entry_to_the_copy (0.31s) |  |

## 해석 · 한계
- M11(openState 경로 `Journal.ExitState` version 누락)은 엔진 시험(시험 18)만으로는 닿지 않음: 열린 exit 행이 없는 포지션에는 lifecycle 행이 생길 수 없어(OVERRIDE · INHERIT 는 MANAGED 필요, READOPT 는 exit 행 필요) openState 순간의 version 은 늘 0 이고, 그래서 누락해도 결과가 같음. 그 대신 journal 시험 7 이 `ExitState` 가 version 을 싣는다는 것을 직접 단언해 잡음(아래 「우연이 지키는 안전」 아님 — 읽기를 직접 고정).
- M8(행 없음 → nil)은 lifecycle 행이 없는 포지션(시험 18 · 작업 집합 시험)에서 잡힘.
- 변이는 a217 시험(-run TestA217)만으로 판정함 — 기존 시험이 추가로 잡는지는 재지 않음.

## 구현 리뷰 r1 처분 변이 (HEAD `aa29406ba`, `A217_ONLY=M18,M19,M20` — `ledger-M18-M19-M20.json` · `run-M18-M19-M20.log`, 무변이 대조군 rc=0)

| # | 변이 | 판정 | 첫 실패 시험 | 닿음 |
|---|---|---|---|---|
| M18 | legacy(v10 증거 없음) exit 행 거부 제거(R1) | **CAUGHT** | TestA217LegacyExitRowIsRefusedAndStaysReadable | 변이 사본에서 REAPPLY 가 거부 없이 진행(시험의 「err = nil, want ErrReapplyLegacyExit」) — 거부 갈래 자리를 지나감 |
| M19 | exit 행 · REAPPLIED 시각을 preview 시각으로(R2) | **CAUGHT** | TestA217ExitTimestampsAreTheApplyTime | — |
| M20 | 하향 확인 누락을 일반 확인 오류로(R3) | **CAUGHT** | TestA217UnconfirmedLowerIsTheLoweringRefusal | — |

합계 22 개 전부 CAUGHT · SURVIVED 0.
