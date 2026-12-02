# Branch Test Map: `Journal.PositionPolicyAudit`

- Source: `internal/journal/position_policy.go` (329-347) — 편집 전 판(Go 소스 = base `dace86eac` 와 같은 바이트). AST branches 3.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`, 편집 전 HEAD).
- a217 의 새 시험(design §4 의 1~11)은 3.1 RED 에서 이 표에 더함.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 333:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation` | 해당 없음(편집 전) | — |
| B2 | `for at 338:2` | `for rows.Next() {` | taken: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyConcurrentCASCommitsExactlyOneWinner` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B3 | `if at 340:3` | `if err := rows.Scan(&event.ID, &event.PositionID, &event.AdoptionGeneration, &event.Action,` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyConcurrentCASCommitsExactlyOneWinner` | 해당 없음(편집 전) | — |
