# Branch Test Map: `previewPositionPolicy`

- Source: `internal/journal/position_policy.go` (206-272) — 편집 전 판(Go 소스 = base `dace86eac` 와 같은 바이트). AST branches 20.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`, 편집 전 HEAD).
- a217 의 새 시험(design §4 의 1~11)은 3.1 RED 에서 이 표에 더함.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 207:2` | `if current.AdoptionGeneration != req.ExpectedGeneration \|\| current.Version != req.ExpectedVersion {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation` | 해당 없음(편집 전) | — |
| B2 | `if at 210:2` | `if current.PositionState == PositionClosing \|\| current.HasPendingExit {` | taken: `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation`, `TestPositionPolicyRejectsFreeActorReasonAndUnknownState` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B3 | `if at 211:3` | `if req.Action == positionpolicy.ActionRelease \|\| req.Action == positionpolicy.ActionReadopt {` | taken: `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation`, `TestPositionPolicyRejectsFreeActorReasonAndUnknownState` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B4 | `switch at 215:2` | `switch current.PositionState {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` | 해당 없음(편집 전) | — |
| B5 | `case at 216:2` | `case PositionOpening, PositionOpen, PositionScaling, PositionClosing:` | taken: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` 외 12 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B6 | `case at 217:2` | `default:` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | 해당 없음(편집 전) | — |
| B7 | `if at 224:2` | `if current.Version == 0 {` | taken: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` 외 12 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B8 | `switch at 230:2` | `switch req.Action {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` | 해당 없음(편집 전) | — |
| B9 | `case at 231:2` | `case positionpolicy.ActionOverride:` | taken: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyCommandsNeverRebindSavedExitSnapshot` 외 2 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B10 | `if at 232:3` | `if current.Status != positionpolicy.StatusManaged {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyCommandsNeverRebindSavedExitSnapshot` | 해당 없음(편집 전) | — |
| B11 | `case at 236:2` | `case positionpolicy.ActionInherit:` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | 해당 없음(편집 전) | — |
| B12 | `if at 237:3` | `if current.Status != positionpolicy.StatusManaged {` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | 해당 없음(편집 전) | — |
| B13 | `case at 241:2` | `case positionpolicy.ActionRelease:` | taken: `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration`, `TestReadOnlyPositionPoliciesPreservesReleasedLifecycle` 외 7 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B14 | `if at 242:3` | `if !current.ExternalLifecycleEligible() {` | taken: `TestPositionPolicyReleaseAndReadoptRequireExternalAdoptionAtJournalBoundary` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B15 | `if at 245:3` | `if current.Status != positionpolicy.StatusManaged {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration`, `TestReadOnlyPositionPoliciesPreservesReleasedLifecycle` | 해당 없음(편집 전) | — |
| B16 | `case at 250:2` | `case positionpolicy.ActionReadopt:` | taken: `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration`, `TestPositionPolicyReadoptResetsExitStateAtFreshT0` 외 5 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B17 | `if at 251:3` | `if !current.ExternalLifecycleEligible() {` | taken: `TestPositionPolicyReleaseAndReadoptRequireExternalAdoptionAtJournalBoundary`, `TestPositionPolicyReadoptRejectsIneligibleHolding` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B18 | `if at 254:3` | `if current.Status != positionpolicy.StatusReleased {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration`, `TestPositionPolicyReadoptResetsExitStateAtFreshT0` | 해당 없음(편집 전) | — |
| B19 | `if at 262:3` | `if after.EffectivePolicyID == "" {` | taken: `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B20 | `case at 265:2` | `default:` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | 해당 없음(편집 전) | — |
