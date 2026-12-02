# Branch Test Map: `PositionPolicyCommandService.Runtime`

- Source: `internal/app/engine/position_policy_command.go` (121-141) — 편집 뒤 판. AST branches 2.
- RED observed: 인용에 a216 시험이 있으면 그 시험의 편집 전 실패 원문 `analysis/tdd/red.txt`(커밋 29d0e6b32), 아니면 해당 없음(a216 이전 시험). GREEN 은 편집 뒤 시험별 실행(`analysis/coverage-post/runs.txt`), 인용 이름은 그 분기 본문 블록을 실행한 시험(`analysis/coverage-post/*.json`, `analysis/harness/covmap.py`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 132:2` | blocks nil | `TestA216RuntimeReportsTheStartupCommonPolicyAsKnown` | yes — `analysis/tdd/red.txt` | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B2 | `range at 135:2` | 차단 목록 순회 | `TestPositionPolicyRuntimeReturnsStartupEffectiveAndSanitizedBlocks` | 해당 없음(a216 이전 시험) | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
