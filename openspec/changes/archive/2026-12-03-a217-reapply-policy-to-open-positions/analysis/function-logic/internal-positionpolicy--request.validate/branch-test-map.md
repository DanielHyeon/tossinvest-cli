# Branch Test Map: `Request.Validate`

- Source: `internal/positionpolicy/model.go` (150-201) — 편집 후 판(a217 GREEN, HEAD `2608df408` + 작업 트리). AST branches 18.
- RED observed: 그 분기를 타는 시험 중 `analysis/tdd/red.txt` · `red-r1.txt`(구현 리뷰 r1 처분) 에 FAIL 로 적힌 a217 시험이 있으면 그 이름, 없으면 기존 동작(RED 대상 아님). GREEN 은 편집 후 커버리지 실측(`analysis/harness/btm-coverage-post.json` · `.log`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 151:2` | `if strings.TrimSpace(r.PositionID) == "" \|\| r.ExpectedGeneration < 1 \|\| r.ExpectedVersion < 0 {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation` | —(기존 동작 · RED 대상 아님) | — |
| B2 | `if at 154:2` | `if r.Actor != ActorLocalOperator {` | taken: `TestPositionPolicyRejectsFreeActorReasonAndUnknownState` | —(기존 동작 · RED 대상 아님) | PASS · taken(커버리지) |
| B3 | `if at 164:2` | `if wantReason == "" \|\| r.Reason != wantReason {` | taken: `TestPositionPolicyRejectsFreeActorReasonAndUnknownState`, `TestA217ValidateAcceptsTheCopyOnlyForReapply` | FAIL(red.txt): `TestA217ValidateAcceptsTheCopyOnlyForReapply` | PASS · taken(커버리지) |
| B4 | `if at 168:2` | `if r.Action == ActionOverride {` | taken: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyCommandsNeverRebindSavedExitSnapshot` 외 4 | FAIL(red.txt): `TestA217LateJudgementFromBeforeTheReapplyIsRefused` 외 1 | PASS · taken(커버리지) |
| B5 | `else at 172:9` | `} else if r.Action == ActionReapply {` | taken: `TestA217ReapplyKeepsProgressAndProtectionWithoutApproval`, `TestA217ApprovedLoweringWritesTheNewProtectionAndAuditsIt` 외 23 | FAIL(red.txt): `TestA217ReapplyKeepsProgressAndProtectionWithoutApproval` 외 24 | PASS · taken(커버리지) |
| B6 | `if at 169:3` | `if _, ok := exitpolicy.CommonPolicyByID(policyID); !ok {` | taken: `TestA217ValidateAcceptsTheCopyOnlyForReapply` | FAIL(red.txt): `TestA217ValidateAcceptsTheCopyOnlyForReapply` | PASS · taken(커버리지) |
| B7 | `if at 172:9` | `} else if r.Action == ActionReapply {` | taken: `TestA217ReapplyKeepsProgressAndProtectionWithoutApproval`, `TestA217ApprovedLoweringWritesTheNewProtectionAndAuditsIt` 외 23 | FAIL(red.txt): `TestA217ReapplyKeepsProgressAndProtectionWithoutApproval` 외 24 | PASS · taken(커버리지) |
| B8 | `else at 177:9` | `} else if policyID != "" {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` | —(기존 동작 · RED 대상 아님) | — |
| B9 | `if at 174:3` | `if !IsReapplyTarget(policyID) {` | taken: `TestA217RefusalsWriteNothing`, `TestA217ValidateAcceptsTheCopyOnlyForReapply` | FAIL(red.txt): `TestA217RefusalsWriteNothing` 외 1 | PASS · taken(커버리지) |
| B10 | `if at 177:9` | `} else if policyID != "" {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` | —(기존 동작 · RED 대상 아님) | — |
| B11 | `if at 180:2` | `if r.At.IsZero() {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation` | —(기존 동작 · RED 대상 아님) | — |
| B12 | `if at 183:2` | `if r.Action == ActionReadopt {` | taken: `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration`, `TestPositionPolicyReadoptResetsExitStateAtFreshT0` 외 5 | —(기존 동작 · RED 대상 아님) | PASS · taken(커버리지) |
| B13 | `else at 193:9` | `} else if r.ReAdoption != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation` | —(기존 동작 · RED 대상 아님) | — |
| B14 | `if at 184:3` | `if r.ReAdoption == nil \|\| strings.TrimSpace(r.ReAdoption.ObservedPrice) == "" \|\|` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration`, `TestPositionPolicyReadoptResetsExitStateAtFreshT0` | —(기존 동작 · RED 대상 아님) | — |
| B15 | `if at 188:3` | `if id := strings.TrimSpace(r.ReAdoption.PolicyID); id != "" {` | taken: `TestPositionPolicyReadoptResetsExitStateAtFreshT0`, `TestPositionPolicyReleaseAndReadoptRequireExternalAdoptionAtJournalBoundary` 외 4 | —(기존 동작 · RED 대상 아님) | PASS · taken(커버리지) |
| B16 | `if at 189:4` | `if _, ok := exitpolicy.CommonPolicyByID(id); !ok {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReadoptResetsExitStateAtFreshT0`, `TestPositionPolicyReleaseAndReadoptRequireExternalAdoptionAtJournalBoundary` | —(기존 동작 · RED 대상 아님) | — |
| B17 | `if at 193:9` | `} else if r.ReAdoption != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation` | —(기존 동작 · RED 대상 아님) | — |
| B18 | `if at 197:2` | `if r.Reapply != nil && r.Action != ActionReapply {` | taken: `TestA217ValidateAcceptsTheCopyOnlyForReapply` | FAIL(red.txt): `TestA217ValidateAcceptsTheCopyOnlyForReapply` | PASS · taken(커버리지) |
