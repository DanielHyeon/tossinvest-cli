# Branch Test Map: `ExitObserver.breakEven`

- Source: `internal/app/engine/exitloop.go` (1090-1100) — 편집 전 판(Go 소스 = base `412636f8d` 와 같은 바이트). AST branches 2.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`, 편집 전 HEAD).
- a223 의 새 시험(design 「시험」 1~7)은 3.1 RED 에서 이 표에 더함.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 1092:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA220OneRCrossingKeepsJudging`, `TestA220ManualSellsInTheSameStageKeepJudging` | 해당 없음(편집 전) | — |
| B2 | `if at 1096:2` | `if quantity == "" \|\| isZeroQuantity(quantity) {` | taken: `TestA218AnUnpricedBreakEvenIsRefusedAsBefore`, `TestA219GivebackComputesEachUSBreakEvenOnly` | 해당 없음(편집 전) | PASS · taken(커버리지) |
