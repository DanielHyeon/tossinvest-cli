# Branch Test Map: `ExitObserver.applyFloor`

- Source: `internal/app/engine/exitloop.go` (1853-1905) — 편집 전 판(Go 소스 = base `c95e5c8dc` 와 같은 바이트 — HEAD d0bcd2df7 의 Go 차이는 새 증거 시험 파일 넷뿐). AST branches 7.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`, 편집 전 HEAD).
- a225 의 새 시험(design 「시험」 1~10)은 3.1 RED 에서 이 표에 더함.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 1854:2` | `if o.opts.Floor == nil {` | taken: `TestNoFloorSourceCapsNothing`, `TestA197AnExternalBuyIsCancelledAtTheCycleEndAndTheStopFollows` 외 28 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B2 | `if at 1858:2` | `if err != nil {` | taken: `TestAFloorThatCannotBeComputedSellsNothing`, `TestA091AFloorThatCannotBeComputedIsTheSameReport` 외 12 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B3 | `if at 1867:2` | `if !applies {` | taken: `TestAFailedObservationHoldsTheJudgement`, `TestABaselineBreachProposesTheWholePosition` 외 65 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B4 | `if at 1871:2` | `if err != nil {` | taken: `TestA129DEveryOtherOutcomeLeavesOneLineAfterItsRelease` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B5 | `if at 1874:2` | `if cmp >= 0 {` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheConfirmedFloorCapsTheLiquidation`, `TestAZeroFloorSubmitsNothingAndLeavesTheLevelProposable` | 해당 없음(편집 전) | — |
| B6 | `if at 1878:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheConfirmedFloorCapsTheLiquidation`, `TestAZeroFloorSubmitsNothingAndLeavesTheLevelProposable` | 해당 없음(편집 전) | — |
| B7 | `if at 1881:2` | `if isZeroQuantity(floor.Quantity) {` | taken: `TestAZeroFloorSubmitsNothingAndLeavesTheLevelProposable`, `TestA129DEveryOtherOutcomeLeavesOneLineAfterItsRelease` 외 9 | 해당 없음(편집 전) | PASS · taken(커버리지) |
