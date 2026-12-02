# Branch Test Map: `State.EffectiveLabel`

- Source: `internal/positionpolicy/model.go` (118-123) — 편집 전 판(Go 소스 = base `dace86eac` 와 같은 바이트). AST branches 1.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`, 편집 전 HEAD).
- a217 의 새 시험(design §4 의 1~11)은 3.1 RED 에서 이 표에 더함.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 119:2` | `if s.EffectivePolicyID == "" {` | taken: `TestUnsetDesiredAndEffectiveLabelsBothExplainInheritance`, `TestPositionPolicyReleaseCarriesEngineCapabilityAndCheckbox` 외 2 | 해당 없음(편집 전) | PASS · taken(커버리지) |
