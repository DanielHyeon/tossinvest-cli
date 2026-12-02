# Branch Test Map: `Console.handleOptimizationSave`

- Source: `internal/console/optimization.go` (179-241) — 편집 뒤 판. AST branches 12.
- RED observed: 인용에 a216 시험이 있으면 그 시험의 편집 전 실패 원문 `analysis/tdd/red.txt`(커밋 29d0e6b32), 아니면 해당 없음(a216 이전 시험). GREEN 은 편집 뒤 시험별 실행(`analysis/coverage-post/runs.txt`), 인용 이름은 그 분기 본문 블록을 실행한 시험(`analysis/coverage-post/*.json`, `analysis/harness/covmap.py`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 180:2` | 폼 검증 실패 | `TestOptimizationRejectsUnexpectedAndDuplicateFields` | 해당 없음(a216 이전 시험) | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B2 | `if at 185:2` | Optimization nil | `TestOptimizationLifecycleUnwiredRefusesPOSTInsteadOfLegacyBypass` | 해당 없음(a216 이전 시험) | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B3 | `switch at 190:2` | action 갈래 | `TestA216ApplySavesTheConfigExactlyOnce` · `TestA216CommitFailureAfterTheSaveSaysTheConfigMayBeSaved` 외 7 | yes — `analysis/tdd/red.txt` | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B4 | `case at 191:2` | apply | `TestA216ApplySavesTheConfigExactlyOnce` · `TestA216CommitFailureAfterTheSaveSaysTheConfigMayBeSaved` 외 7 | yes — `analysis/tdd/red.txt` | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B5 | `if at 197:3` | Apply 오류 | `TestA216CommitFailureAfterTheSaveSaysTheConfigMayBeSaved` · `TestA216RefusedAndReplayedAppliesNeverSave` 외 4 | yes — `analysis/tdd/red.txt` | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B6 | `if at 199:4` | 훅 실패 · 훅 뒤 commit 실패 | `TestA216CommitFailureAfterTheSaveSaysTheConfigMayBeSaved` · `TestA216SaveFailureFailsTheApplyWith500` | yes — `analysis/tdd/red.txt` | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B7 | `case at 206:2` | rollback-preview | `TestA216RollbackSavesTheEmptyValue` | yes — `analysis/tdd/red.txt` | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B8 | `if at 210:3` | rollback 파싱 실패 | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/internal-console--console.handleoptimizationsave.json`) | — | — |
| B9 | `if at 217:3` | PreviewRollback 오류 | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/internal-console--console.handleoptimizationsave.json`) | — | — |
| B10 | `case at 222:2` | preview | `TestA216ApplySavesTheConfigExactlyOnce` · `TestA216CommitFailureAfterTheSaveSaysTheConfigMayBeSaved` 외 15 | yes — `analysis/tdd/red.txt` | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B11 | `if at 227:3` | preview 필드 파싱 실패 | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/internal-console--console.handleoptimizationsave.json`) | — | — |
| B12 | `if at 235:3` | Preview 오류 | `TestA154ActualOptimizationDatabaseUnchanged` · `TestA154NoAuthorityAndForgedResearchKey` 외 4 | 해당 없음(a216 이전 시험) | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
