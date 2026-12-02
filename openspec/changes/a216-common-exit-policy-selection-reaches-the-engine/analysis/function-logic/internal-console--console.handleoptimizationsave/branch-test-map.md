# Branch Test Map: `Console.handleOptimizationSave`

- Source: `internal/console/optimization.go` (187-245) — 편집 전 판. AST branches 11.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 인용 시험을 편집 전 HEAD 에서 돌린 원문(`analysis/flm-preedit-tests.txt`).
- a216 의 새 시험(design §4 의 1~9)은 3.1 RED 에서 이 표에 더한다.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 188:2` | 폼 검증 실패 | `TestOptimizationRejectsUnexpectedAndDuplicateFields` | 해당 없음(편집 전) | PASS(편집 전 HEAD, `analysis/flm-preedit-tests.txt`) |
| B2 | `if at 193:2` | `Optimization` nil | `TestOptimizationLifecycleUnwiredRefusesPOSTInsteadOfLegacyBypass` | 해당 없음(편집 전) | PASS(편집 전 HEAD, `analysis/flm-preedit-tests.txt`) |
| B3 | `switch at 198:2` | `action` 갈래 선택 | `TestRiskPreviewWaitsThreeSecondsAndAppliesSameCapabilityExactlyOnce` | 해당 없음(편집 전) | PASS(편집 전 HEAD, `analysis/flm-preedit-tests.txt`) |
| B4 | `case at 199:2` | `apply` | `TestRiskPreviewWaitsThreeSecondsAndAppliesSameCapabilityExactlyOnce` | 해당 없음(편집 전) | PASS(편집 전 HEAD, `analysis/flm-preedit-tests.txt`) |
| B5 | `if at 203:3` | `Apply` 오류 | `TestOptimizationApplyMapsCASConflictTo412WithoutRetry` | 해당 없음(편집 전) | PASS(편집 전 HEAD, `analysis/flm-preedit-tests.txt`) |
| B6 | `case at 210:2` | `rollback-preview` | 시험 없음(콘솔 시험에 `rollback-preview` 요청 0 — rg 확인) | 해당 없음(편집 전) | — |
| B7 | `if at 214:3` | rollback 숫자 · 카테고리 파싱 실패 | 시험 없음 | 해당 없음(편집 전) | — |
| B8 | `if at 221:3` | `PreviewRollback` 오류 | 시험 없음 | 해당 없음(편집 전) | — |
| B9 | `case at 226:2` | 기본(preview) | `TestOptimizationPreviewRequiresSessionAndCSRFAndNeverUsesLegacySave` | 해당 없음(편집 전) | PASS(편집 전 HEAD, `analysis/flm-preedit-tests.txt`) |
| B10 | `if at 231:3` | base · 카테고리 · key · option 누락/파싱 실패 | 시험 없음 | 해당 없음(편집 전) | — |
| B11 | `if at 239:3` | `Preview` 오류(서버 미등록 option 등) | `TestOptimizationLifecycleRejectsAClientInventedPolicy` | 해당 없음(편집 전) | PASS(편집 전 HEAD, `analysis/flm-preedit-tests.txt`) |
