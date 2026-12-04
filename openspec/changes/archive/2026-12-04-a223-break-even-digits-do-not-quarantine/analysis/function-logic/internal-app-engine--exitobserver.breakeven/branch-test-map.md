# Branch Test Map: `ExitObserver.breakEven`

- Source: `internal/app/engine/exitloop.go` (1090-1100) — 편집 후 판(a223 3.2 GREEN `3d6ec4725`). AST branches 2.
- RED observed: 그 분기를 탄(taken) 시험 중 `analysis/tdd/red.txt` 에서 FAIL 한 것. GREEN: 편집 후 커버리지 실측(`analysis/harness/btm-coverage-post.json` · `.log`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 1092:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA220OneRCrossingKeepsJudging`, `TestA220ManualSellsInTheSameStageKeepJudging` | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a223 이전부터 있던 분기 또는 설계상 통과 — red.txt 머리 분류) | — |
| B2 | `if at 1096:2` | `if quantity == "" \|\| isZeroQuantity(quantity) {` | taken: `TestA218AnUnpricedBreakEvenIsRefusedAsBefore`, `TestA219GivebackComputesEachUSBreakEvenOnly` 외 1 | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a223 이전부터 있던 분기 또는 설계상 통과 — red.txt 머리 분류) | PASS · taken(커버리지) |
