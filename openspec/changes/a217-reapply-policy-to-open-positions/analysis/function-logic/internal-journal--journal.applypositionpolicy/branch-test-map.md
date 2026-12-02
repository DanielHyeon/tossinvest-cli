# Branch Test Map: `Journal.ApplyPositionPolicy`

- Source: `internal/journal/position_policy.go` (120-204) — 편집 전 판(Go 소스 = base `dace86eac` 와 같은 바이트). AST branches 20.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`, 편집 전 HEAD).
- a217 의 새 시험(design §4 의 1~11)은 3.1 RED 에서 이 표에 더함.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 121:2` | `if err := req.Validate(); err != nil {` | taken: `TestPositionPolicyRejectsFreeActorReasonAndUnknownState` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B2 | `if at 125:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation` | 해당 없음(편집 전) | — |
| B3 | `if at 131:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation` | 해당 없음(편집 전) | — |
| B4 | `if at 134:2` | `if current.AdoptionGeneration != req.ExpectedGeneration \|\| current.Version != req.ExpectedVersion {` | taken: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` 외 1 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B5 | `if at 139:2` | `if err != nil {` | taken: `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation`, `TestPositionPolicyReleaseAndReadoptRequireExternalAdoptionAtJournalBoundary` 외 2 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B6 | `if at 144:2` | `if req.Action == positionpolicy.ActionReadopt {` | taken: `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration`, `TestPositionPolicyReadoptResetsExitStateAtFreshT0` 외 3 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B7 | `else at 153:9` | `} else if current.Version == 0 {` | taken: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` 외 10 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B8 | `if at 145:3` | `if err := resetExitStateForReadoptTx(ctx, tx, req.PositionID, after.AdoptionGeneration,` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration`, `TestPositionPolicyReadoptResetsExitStateAtFreshT0` | 해당 없음(편집 전) | — |
| B9 | `if at 153:9` | `} else if current.Version == 0 {` | taken: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` 외 10 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B10 | `else at 158:9` | `} else {` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | 해당 없음(편집 전) | — |
| B11 | `if at 165:3` | `if err == nil {` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | 해당 없음(편집 전) | — |
| B12 | `if at 168:4` | `if err == nil && affected != 1 {` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | 해당 없음(편집 전) | — |
| B13 | `if at 173:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` | 해당 없음(편집 전) | — |
| B14 | `if at 174:3` | `if isUniqueViolation(err) {` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | 해당 없음(편집 전) | — |
| B15 | `if at 179:2` | `if err := j.runExitWriteHook("position_policy_after_state"); err != nil {` | taken: `TestPositionPolicyLifecycleAndAuditRollbackTogetherOnInjectedCrashPoint` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B16 | `if at 184:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` | 해당 없음(편집 전) | — |
| B17 | `if at 188:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` | 해당 없음(편집 전) | — |
| B18 | `if at 191:2` | `if _, err := tx.ExecContext(ctx, 'INSERT INTO position_policy_events` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` | 해당 없음(편집 전) | — |
| B19 | `if at 197:2` | `if err := j.runExitWriteHook("position_policy_after_audit"); err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` | 해당 없음(편집 전) | — |
| B20 | `if at 200:2` | `if err := tx.Commit(); err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` | 해당 없음(편집 전) | — |
