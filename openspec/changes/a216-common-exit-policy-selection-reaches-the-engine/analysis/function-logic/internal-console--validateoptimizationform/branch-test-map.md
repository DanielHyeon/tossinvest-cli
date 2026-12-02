# Branch Test Map: `validateOptimizationForm`

- Source: `internal/console/optimization.go` (247-291) — 편집 전 판. AST branches 16.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 인용 시험을 편집 전 HEAD 에서 돌린 원문(`analysis/flm-preedit-tests.txt`).
- a216 의 새 시험(design §4 의 1~9)은 3.1 RED 에서 이 표에 더한다.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 249:2` | 미디어 타입 파싱 실패 또는 다른 타입 | `TestOptimizationRejectsMultipartBeforeReadingPollutedValues` | 해당 없음(편집 전) | PASS(편집 전 HEAD, `analysis/flm-preedit-tests.txt`) |
| B2 | `if at 253:2` | `action` 값 둘 이상 | 시험 없음(중복 시험은 `base_version` 만 중복) | 해당 없음(편집 전) | — |
| B3 | `if at 257:2` | `action` 값 하나 | `TestRiskPreviewWaitsThreeSecondsAndAppliesSameCapabilityExactlyOnce` | 해당 없음(편집 전) | PASS(편집 전 HEAD, `analysis/flm-preedit-tests.txt`) |
| B4 | `switch at 261:2` | action 별 필수 집합 선택 | `TestOptimizationRejectsUnexpectedAndDuplicateFields` | 해당 없음(편집 전) | PASS(편집 전 HEAD, `analysis/flm-preedit-tests.txt`) |
| B5 | `case at 262:2` | 빈 action(preview) | `TestOptimizationRejectsUnexpectedAndDuplicateFields` | 해당 없음(편집 전) | PASS(편집 전 HEAD, `analysis/flm-preedit-tests.txt`) |
| B6 | `range at 263:3` | preview 필수 넷 추가 | `TestOptimizationRejectsUnexpectedAndDuplicateFields` | 해당 없음(편집 전) | PASS(편집 전 HEAD, `analysis/flm-preedit-tests.txt`) |
| B7 | `case at 266:2` | `apply` | `TestRiskPreviewWaitsThreeSecondsAndAppliesSameCapabilityExactlyOnce` | 해당 없음(편집 전) | PASS(편집 전 HEAD, `analysis/flm-preedit-tests.txt`) |
| B8 | `range at 267:3` | apply 필수 셋 추가 | `TestRiskPreviewWaitsThreeSecondsAndAppliesSameCapabilityExactlyOnce` | 해당 없음(편집 전) | PASS(편집 전 HEAD, `analysis/flm-preedit-tests.txt`) |
| B9 | `case at 270:2` | `rollback-preview` | 시험 없음 | 해당 없음(편집 전) | — |
| B10 | `range at 271:3` | rollback 필수 넷 추가 | 시험 없음 | 해당 없음(편집 전) | — |
| B11 | `case at 274:2` | 그 밖의 action | 시험 없음(모르는 action 요청 시험 0) | 해당 없음(편집 전) | — |
| B12 | `range at 277:2` | 받은 필드 순회 | `TestOptimizationRejectsUnexpectedAndDuplicateFields` | 해당 없음(편집 전) | PASS(편집 전 HEAD, `analysis/flm-preedit-tests.txt`) |
| B13 | `if at 278:3` | 필수가 아닌 필드 | `TestOptimizationRejectsUnexpectedAndDuplicateFields`(unexpected) | 해당 없음(편집 전) | PASS(편집 전 HEAD, `analysis/flm-preedit-tests.txt`) |
| B14 | `if at 281:3` | 필드 값이 1개가 아님 | `TestOptimizationRejectsUnexpectedAndDuplicateFields`(duplicate) | 해당 없음(편집 전) | PASS(편집 전 HEAD, `analysis/flm-preedit-tests.txt`) |
| B15 | `range at 285:2` | 필수 필드 순회 | `TestOptimizationRejectsUnexpectedAndDuplicateFields` | 해당 없음(편집 전) | PASS(편집 전 HEAD, `analysis/flm-preedit-tests.txt`) |
| B16 | `if at 286:3` | 필수 필드 누락 | `TestOptimizationRejectsUnexpectedAndDuplicateFields`(missing required) | 해당 없음(편집 전) | PASS(편집 전 HEAD, `analysis/flm-preedit-tests.txt`) |
