# Branch Test Map: `ExitObserver.externalBuyLog`

- Source: `internal/app/engine/a197_external_opposite_buy.go` (440-454) — 편집 후 판(a226 3.1 RED · 3.2 GREEN — freeze `5d8cf023d` 기준). AST branches 2.
- RED observed: 그 분기를 탄(taken) 시험 중 `analysis/tdd/red.txt` 에서 FAIL 한 것. GREEN: 편집 후 커버리지 실측(`analysis/harness/btm-coverage-post.json` · `.log`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 441:2` | `if o.opts.ExitOrderLog == nil {` | taken: `TestA197TheStageRunsWithoutTheDedicatedLogger` | red.txt FAIL 시험 중 이 분기를 탄 것 0(대조 · 회귀) | PASS · taken(커버리지) |
| B2 | `if at 449:2` | `if warn {` | taken: `TestA197AnUnreadableRowStopsEveryCancel`, `TestA197AnIncompleteReadCancelsNothing` 외 6 | FAIL(red.txt): `TestA226TheA197HandlerLineSurvivesAPanickingSink`, `TestA226TheA197StageLineSurvivesAPanickingSink` | PASS · taken(커버리지) |
