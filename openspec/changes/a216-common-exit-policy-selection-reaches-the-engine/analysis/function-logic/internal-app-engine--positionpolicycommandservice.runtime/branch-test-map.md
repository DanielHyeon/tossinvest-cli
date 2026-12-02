# Branch Test Map: `PositionPolicyCommandService.Runtime`

- Source: `internal/app/engine/position_policy_command.go` (121-139) — 편집 전 판. AST branches 2.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 인용 시험을 편집 전 HEAD 에서 돌린 원문(`analysis/flm-preedit-tests.txt`).
- a216 의 새 시험(design §4 의 1~9)은 3.1 RED 에서 이 표에 더한다.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 130:2` | `s.blocks` nil | 시험 없음(서비스 직접 시험은 blocks 를 늘 줌) | 해당 없음(편집 전) | — |
| B2 | `range at 133:2` | 차단 목록 순회 | `TestPositionPolicyRuntimeReturnsStartupEffectiveAndSanitizedBlocks` | 해당 없음(편집 전) | PASS(편집 전 HEAD, `analysis/flm-preedit-tests.txt`) |
