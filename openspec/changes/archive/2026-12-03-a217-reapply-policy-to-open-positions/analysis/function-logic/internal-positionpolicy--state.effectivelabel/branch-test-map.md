# Branch Test Map: `State.EffectiveLabel`

- Source: `internal/positionpolicy/model.go` (118-124) — 편집 후 판(a217 GREEN, HEAD `2608df408` + 작업 트리). AST branches 1.
- RED observed: 그 분기를 타는 시험 중 `analysis/tdd/red.txt` · `red-r1.txt`(구현 리뷰 r1 처분) 에 FAIL 로 적힌 a217 시험이 있으면 그 이름, 없으면 기존 동작(RED 대상 아님). GREEN 은 편집 후 커버리지 실측(`analysis/harness/btm-coverage-post.json` · `.log`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 119:2` | `if s.EffectivePolicyID == "" {` | taken: `TestUnsetDesiredAndEffectiveLabelsBothExplainInheritance`, `TestPositionPolicyReleaseCarriesEngineCapabilityAndCheckbox` 외 4 | FAIL(red.txt): `TestUnsetDesiredAndEffectiveLabelsBothExplainInheritance` 외 2 | PASS · taken(커버리지) |
