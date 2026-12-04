# Branch Test Map: `ExitObserver.applyFloor`

- Source: `internal/app/engine/exitloop.go` (1890-1942) — 편집 후 판(a225 3.1 RED · 3.2 GREEN — freeze `8924b229e` 기준). AST branches 7.
- RED observed: 그 분기를 탄(taken) 시험 중 `analysis/tdd/red.txt` 에서 FAIL 한 것. GREEN: 편집 후 커버리지 실측(`analysis/harness/btm-coverage-post.json` · `.log`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 1891:2` | `if o.opts.Floor == nil {` | taken: `TestNoFloorSourceCapsNothing`, `TestA197AnExternalBuyIsCancelledAtTheCycleEndAndTheStopFollows` 외 28 | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a225 이전부터 있던 분기 또는 불변식 고정 — red.txt 머리 분류) | PASS · taken(커버리지) |
| B2 | `if at 1895:2` | `if err != nil {` | taken: `TestAFloorThatCannotBeComputedSellsNothing`, `TestA091AFloorThatCannotBeComputedIsTheSameReport` 외 12 | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a225 이전부터 있던 분기 또는 불변식 고정 — red.txt 머리 분류) | PASS · taken(커버리지) |
| B3 | `if at 1904:2` | `if !applies {` | taken: `TestAFailedObservationHoldsTheJudgement`, `TestABaselineBreachProposesTheWholePosition` 외 101 | FAIL(red.txt): `TestA225AFailedReadLeavesTheNextStopWhole`, `TestA225ALedgerSellRefusalGoesOutWithinSellableNextCycle` 외 10 | PASS · taken(커버리지) |
| B4 | `if at 1908:2` | `if err != nil {` | taken: `TestA129DEveryOtherOutcomeLeavesOneLineAfterItsRelease` | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a225 이전부터 있던 분기 또는 불변식 고정 — red.txt 머리 분류) | PASS · taken(커버리지) |
| B5 | `if at 1911:2` | `if cmp >= 0 {` | taken: `TestA225TheConfirmedFloorWinsOverTheSellableCap` | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a225 이전부터 있던 분기 또는 불변식 고정 — red.txt 머리 분류) | PASS · taken(커버리지) |
| B6 | `if at 1915:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheConfirmedFloorCapsTheLiquidation`, `TestAZeroFloorSubmitsNothingAndLeavesTheLevelProposable` | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a225 이전부터 있던 분기 또는 불변식 고정 — red.txt 머리 분류) | — |
| B7 | `if at 1918:2` | `if isZeroQuantity(floor.Quantity) {` | taken: `TestAZeroFloorSubmitsNothingAndLeavesTheLevelProposable`, `TestA129DEveryOtherOutcomeLeavesOneLineAfterItsRelease` 외 9 | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a225 이전부터 있던 분기 또는 불변식 고정 — red.txt 머리 분류) | PASS · taken(커버리지) |
