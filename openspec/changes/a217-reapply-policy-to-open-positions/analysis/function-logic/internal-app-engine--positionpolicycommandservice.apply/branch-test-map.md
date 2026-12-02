# Branch Test Map: `PositionPolicyCommandService.Apply`

- Source: `internal/app/engine/position_policy_command.go` (181-217) — 편집 전 판(Go 소스 = base `dace86eac` 와 같은 바이트). AST branches 6.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`, 편집 전 HEAD).
- a217 의 새 시험(design §4 의 1~11)은 3.1 RED 에서 이 표에 더함.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 186:2` | `if err != nil {` | taken: `TestPositionPolicyCapabilityRequiresPreviewIsTimedAndOneTime`, `TestPositionPolicyDangerousCapabilityRequiresServerSideConfirmation` 외 2 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B2 | `if at 189:2` | `if (grant.request.Action == positionpolicy.ActionRelease \|\|` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyCapabilityRequiresPreviewIsTimedAndOneTime`, `TestPositionPolicyDangerousCapabilityRequiresServerSideConfirmation` | 해당 없음(편집 전) | — |
| B3 | `if at 202:2` | `if err != nil {` | taken: `TestPositionPolicyCapabilityRejectsExpiryOtherEngineStaleAndConcurrentReplay` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B4 | `if at 205:2` | `if current != grant.before {` | taken: `TestPositionPolicyCapabilityRejectsExpiryOtherEngineStaleAndConcurrentReplay` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B5 | `if at 209:2` | `if err != nil {` | taken: `TestPositionPolicyCapabilityRejectsExpiryOtherEngineStaleAndConcurrentReplay` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B6 | `if at 212:2` | `if result != grant.after {` | taken: `TestPositionPolicyCapabilityRejectsExpiryOtherEngineStaleAndConcurrentReplay` | 해당 없음(편집 전) | PASS · taken(커버리지) |
