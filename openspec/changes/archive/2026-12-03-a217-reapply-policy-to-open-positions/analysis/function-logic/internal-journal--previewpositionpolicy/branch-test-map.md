# Branch Test Map: `previewPositionPolicy`

- Source: `internal/journal/position_policy.go` (215-294) — 편집 후 판(a217 GREEN, HEAD `2608df408` + 작업 트리). AST branches 23.
- RED observed: 그 분기를 타는 시험 중 `analysis/tdd/red.txt` · `red-r1.txt`(구현 리뷰 r1 처분) 에 FAIL 로 적힌 a217 시험이 있으면 그 이름, 없으면 기존 동작(RED 대상 아님). GREEN 은 편집 후 커버리지 실측(`analysis/harness/btm-coverage-post.json` · `.log`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 216:2` | `if current.AdoptionGeneration != req.ExpectedGeneration \|\| current.Version != req.ExpectedVersion {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation` | —(기존 동작 · RED 대상 아님) | — |
| B2 | `if at 219:2` | `if current.PositionState == PositionClosing \|\| current.HasPendingExit {` | taken: `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation`, `TestPositionPolicyRejectsFreeActorReasonAndUnknownState` 외 1 | FAIL(red.txt): `TestA217RefusalsWriteNothing` | PASS · taken(커버리지) |
| B3 | `if at 221:3` | `if req.Action == positionpolicy.ActionRelease \|\| req.Action == positionpolicy.ActionReadopt \|\|` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation`, `TestPositionPolicyRejectsFreeActorReasonAndUnknownState` | —(기존 동작 · RED 대상 아님) | — |
| B4 | `switch at 226:2` | `switch current.PositionState {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` | —(기존 동작 · RED 대상 아님) | — |
| B5 | `case at 227:2` | `case PositionOpening, PositionOpen, PositionScaling, PositionClosing:` | taken: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` 외 28 | FAIL(red.txt): `TestA217ReapplyKeepsProgressAndProtectionWithoutApproval` 외 15 | PASS · taken(커버리지) |
| B6 | `case at 228:2` | `default:` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | —(기존 동작 · RED 대상 아님) | — |
| B7 | `if at 235:2` | `if current.Version == 0 {` | taken: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` 외 28 | FAIL(red.txt): `TestA217ReapplyKeepsProgressAndProtectionWithoutApproval` 외 15 | PASS · taken(커버리지) |
| B8 | `switch at 241:2` | `switch req.Action {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` | —(기존 동작 · RED 대상 아님) | — |
| B9 | `case at 242:2` | `case positionpolicy.ActionOverride:` | taken: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyCommandsNeverRebindSavedExitSnapshot` 외 3 | FAIL(red.txt): `TestA217LateJudgementFromBeforeTheReapplyIsRefused` | PASS · taken(커버리지) |
| B10 | `if at 243:3` | `if current.Status != positionpolicy.StatusManaged {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyCommandsNeverRebindSavedExitSnapshot` | —(기존 동작 · RED 대상 아님) | — |
| B11 | `case at 247:2` | `case positionpolicy.ActionInherit:` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | —(기존 동작 · RED 대상 아님) | — |
| B12 | `if at 248:3` | `if current.Status != positionpolicy.StatusManaged {` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | —(기존 동작 · RED 대상 아님) | — |
| B13 | `case at 252:2` | `case positionpolicy.ActionRelease:` | taken: `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration`, `TestReadOnlyPositionPoliciesPreservesReleasedLifecycle` 외 8 | FAIL(red.txt): `TestA217ReleasedPositionIsRefused` | PASS · taken(커버리지) |
| B14 | `if at 253:3` | `if !current.ExternalLifecycleEligible() {` | taken: `TestPositionPolicyReleaseAndReadoptRequireExternalAdoptionAtJournalBoundary` | —(기존 동작 · RED 대상 아님) | PASS · taken(커버리지) |
| B15 | `if at 256:3` | `if current.Status != positionpolicy.StatusManaged {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration`, `TestReadOnlyPositionPoliciesPreservesReleasedLifecycle` | —(기존 동작 · RED 대상 아님) | — |
| B16 | `case at 261:2` | `case positionpolicy.ActionReadopt:` | taken: `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration`, `TestPositionPolicyReadoptResetsExitStateAtFreshT0` 외 5 | —(기존 동작 · RED 대상 아님) | PASS · taken(커버리지) |
| B17 | `if at 262:3` | `if !current.ExternalLifecycleEligible() {` | taken: `TestPositionPolicyReleaseAndReadoptRequireExternalAdoptionAtJournalBoundary`, `TestPositionPolicyReadoptRejectsIneligibleHolding` | —(기존 동작 · RED 대상 아님) | PASS · taken(커버리지) |
| B18 | `if at 265:3` | `if current.Status != positionpolicy.StatusReleased {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration`, `TestPositionPolicyReadoptResetsExitStateAtFreshT0` | —(기존 동작 · RED 대상 아님) | — |
| B19 | `if at 273:3` | `if after.EffectivePolicyID == "" {` | taken: `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` | —(기존 동작 · RED 대상 아님) | PASS · taken(커버리지) |
| B20 | `case at 276:2` | `case positionpolicy.ActionReapply:` | taken: `TestA217ReapplyKeepsProgressAndProtectionWithoutApproval`, `TestA217ApprovedLoweringWritesTheNewProtectionAndAuditsIt` 외 14 | FAIL(red.txt): `TestA217ReapplyKeepsProgressAndProtectionWithoutApproval` 외 15 | PASS · taken(커버리지) |
| B21 | `if at 278:3` | `if !current.ExternalLifecycleEligible() {` | taken: `TestA217RefusalsWriteNothing` | FAIL(red.txt): `TestA217RefusalsWriteNothing` | PASS · taken(커버리지) |
| B22 | `if at 281:3` | `if current.Status != positionpolicy.StatusManaged {` | taken: `TestA217ReleasedPositionIsRefused` | FAIL(red.txt): `TestA217ReleasedPositionIsRefused` | PASS · taken(커버리지) |
| B23 | `case at 287:2` | `default:` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | —(기존 동작 · RED 대상 아님) | — |
