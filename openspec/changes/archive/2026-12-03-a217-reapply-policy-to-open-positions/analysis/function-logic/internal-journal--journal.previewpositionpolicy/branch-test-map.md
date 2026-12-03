# Branch Test Map: `Journal.PreviewPositionPolicy`

- Source: `internal/journal/position_policy.go` (106-120) — 편집 후 판(a217 GREEN, HEAD `2608df408` + 작업 트리). AST branches 3.
- RED observed: 그 분기를 타는 시험 중 `analysis/tdd/red.txt` · `red-r1.txt`(구현 리뷰 r1 처분) 에 FAIL 로 적힌 a217 시험이 있으면 그 이름, 없으면 기존 동작(RED 대상 아님). GREEN 은 편집 후 커버리지 실측(`analysis/harness/btm-coverage-post.json` · `.log`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 107:2` | `if err := req.Validate(); err != nil {` | taken: `TestA217RefusalsWriteNothing` | FAIL(red.txt): `TestA217RefusalsWriteNothing` | PASS · taken(커버리지) |
| B2 | `if at 111:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestA217ReapplyKeepsProgressAndProtectionWithoutApproval` | —(기존 동작 · RED 대상 아님) | — |
| B3 | `if at 115:2` | `if err != nil \|\| req.Action != positionpolicy.ActionReapply {` | taken: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestA217RefusalsWriteNothing` 외 1 | FAIL(red.txt): `TestA217RefusalsWriteNothing` 외 1 | PASS · taken(커버리지) |
