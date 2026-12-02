# Branch Test Map: `Request.Validate`

- Source: `internal/positionpolicy/model.go` (146-187) — 편집 전 판(Go 소스 = base `dace86eac` 와 같은 바이트). AST branches 14.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`, 편집 전 HEAD).
- a217 의 새 시험(design §4 의 1~11)은 3.1 RED 에서 이 표에 더함.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 147:2` | `if strings.TrimSpace(r.PositionID) == "" \|\| r.ExpectedGeneration < 1 \|\| r.ExpectedVersion < 0 {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation` | 해당 없음(편집 전) | — |
| B2 | `if at 150:2` | `if r.Actor != ActorLocalOperator {` | taken: `TestPositionPolicyRejectsFreeActorReasonAndUnknownState` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B3 | `if at 159:2` | `if wantReason == "" \|\| r.Reason != wantReason {` | taken: `TestPositionPolicyRejectsFreeActorReasonAndUnknownState` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B4 | `if at 163:2` | `if r.Action == ActionOverride {` | taken: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyCommandsNeverRebindSavedExitSnapshot` 외 2 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B5 | `else at 167:9` | `} else if policyID != "" {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` | 해당 없음(편집 전) | — |
| B6 | `if at 164:3` | `if _, ok := exitpolicy.CommonPolicyByID(policyID); !ok {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyCommandsNeverRebindSavedExitSnapshot` | 해당 없음(편집 전) | — |
| B7 | `if at 167:9` | `} else if policyID != "" {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` | 해당 없음(편집 전) | — |
| B8 | `if at 170:2` | `if r.At.IsZero() {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation` | 해당 없음(편집 전) | — |
| B9 | `if at 173:2` | `if r.Action == ActionReadopt {` | taken: `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration`, `TestPositionPolicyReadoptResetsExitStateAtFreshT0` 외 5 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B10 | `else at 183:9` | `} else if r.ReAdoption != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation` | 해당 없음(편집 전) | — |
| B11 | `if at 174:3` | `if r.ReAdoption == nil \|\| strings.TrimSpace(r.ReAdoption.ObservedPrice) == "" \|\|` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration`, `TestPositionPolicyReadoptResetsExitStateAtFreshT0` | 해당 없음(편집 전) | — |
| B12 | `if at 178:3` | `if id := strings.TrimSpace(r.ReAdoption.PolicyID); id != "" {` | taken: `TestPositionPolicyReadoptResetsExitStateAtFreshT0`, `TestPositionPolicyReleaseAndReadoptRequireExternalAdoptionAtJournalBoundary` 외 4 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B13 | `if at 179:4` | `if _, ok := exitpolicy.CommonPolicyByID(id); !ok {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReadoptResetsExitStateAtFreshT0`, `TestPositionPolicyReleaseAndReadoptRequireExternalAdoptionAtJournalBoundary` | 해당 없음(편집 전) | — |
| B14 | `if at 183:9` | `} else if r.ReAdoption != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation` | 해당 없음(편집 전) | — |
