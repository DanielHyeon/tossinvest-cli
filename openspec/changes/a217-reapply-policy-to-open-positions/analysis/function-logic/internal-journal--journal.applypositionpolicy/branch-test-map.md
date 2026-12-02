# Branch Test Map: `Journal.ApplyPositionPolicy`

- Source: `internal/journal/position_policy.go` (125-213) — 편집 후 판(a217 GREEN, HEAD `14e2308b3` + 작업 트리). AST branches 21.
- RED observed: 그 분기를 타는 시험 중 `analysis/tdd/red.txt` 에 FAIL 로 적힌 a217 시험이 있으면 그 이름, 없으면 기존 동작(RED 대상 아님). GREEN 은 편집 후 커버리지 실측(`analysis/harness/btm-coverage-post.json` · `.log`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 126:2` | `if err := req.Validate(); err != nil {` | taken: `TestPositionPolicyRejectsFreeActorReasonAndUnknownState`, `TestA217RefusalsWriteNothing` | FAIL(red.txt): `TestA217RefusalsWriteNothing` | PASS · taken(커버리지) |
| B2 | `if at 130:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation` | —(기존 동작 · RED 대상 아님) | — |
| B3 | `if at 136:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation` | —(기존 동작 · RED 대상 아님) | — |
| B4 | `if at 139:2` | `if current.AdoptionGeneration != req.ExpectedGeneration \|\| current.Version != req.ExpectedVersion {` | taken: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` 외 1 | —(기존 동작 · RED 대상 아님) | PASS · taken(커버리지) |
| B5 | `if at 144:2` | `if err != nil {` | taken: `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation`, `TestPositionPolicyReleaseAndReadoptRequireExternalAdoptionAtJournalBoundary` 외 3 | FAIL(red.txt): `TestA217RefusalsWriteNothing` | PASS · taken(커버리지) |
| B6 | `if at 149:2` | `if req.Action == positionpolicy.ActionReadopt {` | taken: `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration`, `TestPositionPolicyReadoptResetsExitStateAtFreshT0` 외 3 | —(기존 동작 · RED 대상 아님) | PASS · taken(커버리지) |
| B7 | `else at 158:9` | `} else if current.Version == 0 {` | taken: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` 외 24 | FAIL(red.txt): `TestA217ReapplyKeepsProgressAndProtectionWithoutApproval` 외 13 | PASS · taken(커버리지) |
| B8 | `if at 150:3` | `if err := resetExitStateForReadoptTx(ctx, tx, req.PositionID, after.AdoptionGeneration,` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration`, `TestPositionPolicyReadoptResetsExitStateAtFreshT0` | —(기존 동작 · RED 대상 아님) | — |
| B9 | `if at 158:9` | `} else if current.Version == 0 {` | taken: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` 외 24 | FAIL(red.txt): `TestA217ReapplyKeepsProgressAndProtectionWithoutApproval` 외 13 | PASS · taken(커버리지) |
| B10 | `else at 163:9` | `} else {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA217LateJudgementFromBeforeTheReapplyIsRefused`, `TestA217HybridToTheFloorOnlyCopyKeepsRungAndProtection` | —(기존 동작 · RED 대상 아님) | — |
| B11 | `if at 170:3` | `if err == nil {` | taken: `TestA217LateJudgementFromBeforeTheReapplyIsRefused`, `TestA217HybridToTheFloorOnlyCopyKeepsRungAndProtection` | FAIL(red.txt): `TestA217LateJudgementFromBeforeTheReapplyIsRefused` 외 1 | PASS · taken(커버리지) |
| B12 | `if at 173:4` | `if err == nil && affected != 1 {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA217LateJudgementFromBeforeTheReapplyIsRefused`, `TestA217HybridToTheFloorOnlyCopyKeepsRungAndProtection` | —(기존 동작 · RED 대상 아님) | — |
| B13 | `if at 178:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` | —(기존 동작 · RED 대상 아님) | — |
| B14 | `if at 179:3` | `if isUniqueViolation(err) {` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | —(기존 동작 · RED 대상 아님) | — |
| B15 | `if at 184:2` | `if err := j.runExitWriteHook("position_policy_after_state"); err != nil {` | taken: `TestPositionPolicyLifecycleAndAuditRollbackTogetherOnInjectedCrashPoint`, `TestA217ReapplyRollsBackTogetherAtEveryInjectedCrashPoint` | FAIL(red.txt): `TestA217ReapplyRollsBackTogetherAtEveryInjectedCrashPoint` | PASS · taken(커버리지) |
| B16 | `if at 187:2` | `if req.Action == positionpolicy.ActionReapply {` | taken: `TestA217ReapplyKeepsProgressAndProtectionWithoutApproval`, `TestA217ApprovedLoweringWritesTheNewProtectionAndAuditsIt` 외 11 | FAIL(red.txt): `TestA217ReapplyKeepsProgressAndProtectionWithoutApproval` 외 12 | PASS · taken(커버리지) |
| B17 | `if at 193:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` | —(기존 동작 · RED 대상 아님) | — |
| B18 | `if at 197:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` | —(기존 동작 · RED 대상 아님) | — |
| B19 | `if at 200:2` | `if _, err := tx.ExecContext(ctx, 'INSERT INTO position_policy_events` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` | —(기존 동작 · RED 대상 아님) | — |
| B20 | `if at 206:2` | `if err := j.runExitWriteHook("position_policy_after_audit"); err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` | —(기존 동작 · RED 대상 아님) | — |
| B21 | `if at 209:2` | `if err := tx.Commit(); err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` | —(기존 동작 · RED 대상 아님) | — |
