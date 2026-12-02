# Branch Test Map: `Console.handleOptimization`

- Source: `internal/console/optimization.go` (65-119) — 편집 뒤 판. AST branches 12.
- RED observed: 인용에 a216 시험이 있으면 그 시험의 편집 전 실패 원문 `analysis/tdd/red.txt`(커밋 29d0e6b32), 아니면 해당 없음(a216 이전 시험). GREEN 은 편집 뒤 시험별 실행(`analysis/coverage-post/runs.txt`), 인용 이름은 그 분기 본문 블록을 실행한 시험(`analysis/coverage-post/*.json`, `analysis/harness/covmap.py`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 66:2` | GET·HEAD 아님 | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/internal-console--console.handleoptimization.json`) | — | — |
| B2 | `if at 73:2` | category 빈 값 | `TestOptimizationCategoryOrderMobileTouchFocusAndCSP` · `TestOptimizationDOMHasNoArbitraryInputAndSubmitsOnlyOwnerOptions` 외 3 | 해당 없음(a216 이전 시험) | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B3 | `if at 80:2` | 모르는 카테고리 | `TestOptimizationUnknownCategoryFallsBackToOverviewWithoutMutation` | 해당 없음(a216 이전 시험) | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B4 | `if at 86:2` | ExitPolicies 배선됨 | `TestA216ApplySavesTheConfigExactlyOnce` · `TestA216HistoryReadFailureSuppressesOnlyTheHistoryNotice` 외 9 | yes — `analysis/tdd/red.txt` | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B5 | `if at 88:3` | Load 오류 | `TestA216UnknownAndRejectedValuesNeverDriveANotice` | yes — `analysis/tdd/red.txt` | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B6 | `else at 90:10` | Load 성공 | `TestA216TilesSelectTheConfigAndDisableTheHistoryChoice`(else 갈래 — 커버리지 블록 경계상 다음 문장으로 셈, 손으로 정정) | yes — `analysis/tdd/red.txt` | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B7 | `if at 94:2` | Optimization 배선됨 | `TestA216ApplySavesTheConfigExactlyOnce` · `TestA216HistoryReadFailureSuppressesOnlyTheHistoryNotice` 외 27 | yes — `analysis/tdd/red.txt` | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B8 | `if at 96:3` | Read 오류 | `TestA216HistoryReadFailureSuppressesOnlyTheHistoryNotice` · `TestOptimizationCategorySummaryFailsClosedForUnavailableLifecycle` 외 1 | yes — `analysis/tdd/red.txt` | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B9 | `else at 98:10` | Read 성공 | `TestA216TilesSelectTheConfigAndDisableTheHistoryChoice`(else 갈래 — 손으로 정정) | yes — `analysis/tdd/red.txt` | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B10 | `if at 109:2` | Protections 배선됨 | `TestExitProtectionCurrentRowUsesOnlyOpaqueActionAndCheckbox` · `TestExitProtectionWeakeningPreviewRequiresCheckboxAndThreeSeconds` | 해당 없음(a216 이전 시험) | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B11 | `if at 112:3` | List 오류 | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/internal-console--console.handleoptimization.json`) | — | — |
| B12 | `else at 114:10` | List 성공 | `TestExitProtectionCurrentRowUsesOnlyOpaqueActionAndCheckbox`(else 갈래 — 손으로 정정) | 해당 없음(a216 이전 시험) | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
