# Branch Test Map: `TestUnsetDesiredAndEffectiveLabelsBothExplainInheritance`

- Source: `internal/positionpolicy/model_test.go` (29-34) — 편집 전 판(Go 소스 = base `dace86eac` 와 같은 바이트). AST branches 1.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`, 편집 전 HEAD).
- a217 의 새 시험(design §4 의 1~11)은 3.1 RED 에서 이 표에 더함.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 31:2` | `if state.DesiredLabel() != "공통 정책 상속" \|\| state.EffectiveLabel() != "공통 정책 상속" {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(편집 전) | 해당 없음(시험 함수) |
