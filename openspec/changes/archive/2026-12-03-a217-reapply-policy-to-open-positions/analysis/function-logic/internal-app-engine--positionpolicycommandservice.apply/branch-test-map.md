# Branch Test Map: `PositionPolicyCommandService.Apply`

- Source: `internal/app/engine/position_policy_command.go` (181-222) — 편집 후 판(a217 GREEN, HEAD `2608df408` + 작업 트리). AST branches 7.
- RED observed: 그 분기를 타는 시험 중 `analysis/tdd/red.txt` · `red-r1.txt`(구현 리뷰 r1 처분) 에 FAIL 로 적힌 a217 시험이 있으면 그 이름, 없으면 기존 동작(RED 대상 아님). GREEN 은 편집 후 커버리지 실측(`analysis/harness/btm-coverage-post.json` · `.log`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 186:2` | `if err != nil {` | taken: `TestPositionPolicyCapabilityRequiresPreviewIsTimedAndOneTime`, `TestPositionPolicyDangerousCapabilityRequiresServerSideConfirmation` 외 3 | FAIL(red.txt): `TestA217LowerCapabilityWaitsThreeSeconds` | PASS · taken(커버리지) |
| B2 | `if at 190:2` | `if (grant.request.Action == positionpolicy.ActionRelease \|\|` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyCapabilityRequiresPreviewIsTimedAndOneTime`, `TestPositionPolicyDangerousCapabilityRequiresServerSideConfirmation` | —(기존 동작 · RED 대상 아님) | — |
| B3 | `if at 195:3` | `if grant.request.LowersProtection() {` | taken: `TestA217LowerCapabilityRequiresConfirmationAndIsNotConsumedWithoutIt`, `TestA217UnconfirmedLowerIsTheLoweringRefusal` | FAIL(red.txt): `TestA217LowerCapabilityRequiresConfirmationAndIsNotConsumedWithoutIt` 외 1 | PASS · taken(커버리지) |
| B4 | `if at 207:2` | `if err != nil {` | taken: `TestPositionPolicyCapabilityRejectsExpiryOtherEngineStaleAndConcurrentReplay` | —(기존 동작 · RED 대상 아님) | PASS · taken(커버리지) |
| B5 | `if at 210:2` | `if current != grant.before {` | taken: `TestPositionPolicyCapabilityRejectsExpiryOtherEngineStaleAndConcurrentReplay` | —(기존 동작 · RED 대상 아님) | PASS · taken(커버리지) |
| B6 | `if at 214:2` | `if err != nil {` | taken: `TestPositionPolicyCapabilityRejectsExpiryOtherEngineStaleAndConcurrentReplay` | —(기존 동작 · RED 대상 아님) | PASS · taken(커버리지) |
| B7 | `if at 217:2` | `if result != grant.after {` | taken: `TestPositionPolicyCapabilityRejectsExpiryOtherEngineStaleAndConcurrentReplay` | —(기존 동작 · RED 대상 아님) | PASS · taken(커버리지) |
