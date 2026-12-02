# Branch Test Map: `scanPositionPolicyScope`

- Source: `internal/journal/position_policy.go` (296-327) — 편집 전 판(Go 소스 = base `dace86eac` 와 같은 바이트). AST branches 4.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`, 편집 전 HEAD).
- a217 의 새 시험(design §4 의 1~11)은 3.1 RED 에서 이 표에 더함.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 301:2` | `if err := row.Scan(&state.PositionID, &state.AccountRef, &state.Market, &state.Symbol,` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation` | 해당 없음(편집 전) | — |
| B2 | `if at 313:2` | `if hasExit == 1 {` | taken: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation` 외 13 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B3 | `if at 316:2` | `if lifecycleGeneration.Valid {` | taken: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` 외 7 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B4 | `if at 323:2` | `if state.Status == positionpolicy.StatusReleased {` | taken: `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration`, `TestReadOnlyPositionPoliciesPreservesReleasedLifecycle` 외 6 | 해당 없음(편집 전) | PASS · taken(커버리지) |
