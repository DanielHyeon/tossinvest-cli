# Branch Test Map: `ExitObserver.givebackFailed`

- Source: `internal/app/engine/a218_giveback.go` (142-156) — 편집 후 판(a226 3.1 RED · 3.2 GREEN — freeze `5d8cf023d` 기준). AST branches 2.
- RED observed: 그 분기를 탄(taken) 시험 중 `analysis/tdd/red.txt` 에서 FAIL 한 것. GREEN: 편집 후 커버리지 실측(`analysis/harness/btm-coverage-post.json` · `.log`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 144:2` | `if class != o.givebackFailClass {` | taken: `TestA218GivebackFailureDoesNotTouchTheJudgement`, `TestA218GivebackMemoryIsCommittedOnlyAndPruned` 외 6 | FAIL(red.txt): `TestA226AFailedGivebackRecordLineSurvivesAPanickingSink`, `TestA226APanickingGivebackRecordHandlerLineSurvivesAPanickingSink` 외 1 | PASS · taken(커버리지) |
| B2 | `if at 151:2` | `if now.Sub(o.givebackFailLoggedAt) >= givebackRepeatEvery {` | taken: `TestA218GivebackFailureLinesAreClassedAndBounded`, `TestA226TheGivebackRepeatLineSurvivesAPanickingSink` 외 1 | FAIL(red.txt): `TestA226TheGivebackRepeatLineSurvivesAPanickingSink` | PASS · taken(커버리지) |
