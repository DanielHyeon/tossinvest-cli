# Branch Test Map: `ExitObserver.raiseTrailingFloor`

- Source: `internal/app/engine/a218_trailing_floor.go` (74-119) — 편집 후 판(a219 3.2 GREEN). AST branches 9.
- RED observed: 그 분기를 탄(taken) 시험 중 `analysis/tdd/red.txt`((A0)·(B))에서 FAIL 한 것. GREEN: 편집 후 커버리지 실측(`analysis/harness/btm-coverage-post.json` · `.log`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 76:2` | `if !o.opts.TrailingFloor \|\| m.reJudge {` | taken: `TestA218OnlyAToggledKRJudgementTakesTheFloor`, `TestA218ProtectiveProposalCycleIsJudgedAsOff` 외 71 | FAIL(red.txt): `TestA218OnlyAToggledKRJudgementTakesTheFloor`, `TestA219OffAndReJudgementLeaveUSUntouched` 외 1 | PASS · taken(커버리지) |
| B2 | `if at 81:2` | `if err != nil \|\| (market != clock.MarketKR && market != clock.MarketUS) {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA218FloorStaysBelowTheQuoteAndNeverFalls`, `TestA218OnlyAToggledKRJudgementTakesTheFloor` | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a219 이전부터 있던 분기 또는 설계상 통과 — red.txt 끝 절) | — |
| B3 | `if at 85:2` | `if err != nil \|\| !armed {` | taken: `TestA218FloorStaysBelowTheQuoteAndNeverFalls`, `TestA218AdmittedOnlyBreachStillWaitsOneCycle` 외 6 | FAIL(red.txt): `TestA219MixedCycleUsesEachPositionsOwnBreakEven`, `TestA219USArmsOnlyFromTheBreakEvenMargin` 외 1 | PASS · taken(커버리지) |
| B4 | `if at 89:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA218FloorStaysBelowTheQuoteAndNeverFalls`, `TestA218OnlyAToggledKRJudgementTakesTheFloor` | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a219 이전부터 있던 분기 또는 설계상 통과 — red.txt 끝 절) | — |
| B5 | `if at 94:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA218FloorStaysBelowTheQuoteAndNeverFalls`, `TestA218OnlyAToggledKRJudgementTakesTheFloor` | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a219 이전부터 있던 분기 또는 설계상 통과 — red.txt 끝 절) | — |
| B6 | `if at 98:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA218FloorStaysBelowTheQuoteAndNeverFalls`, `TestA218OnlyAToggledKRJudgementTakesTheFloor` | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a219 이전부터 있던 분기 또는 설계상 통과 — red.txt 끝 절) | — |
| B7 | `if at 102:2` | `if above, err := riskcalc.CompareDecimal(floor, m.state.Baseline); err != nil \|\| above <= 0 {` | taken: `TestA218FloorStaysBelowTheQuoteAndNeverFalls`, `TestA218BreachOfTheCommittedFloorSellsInTheSameCycle` 외 5 | FAIL(red.txt): `TestA219OffLeavesUSPositionsAlone`, `TestA219USGivebackMarksStartOnlyAfterArming` | PASS · taken(커버리지) |
| B8 | `if at 106:2` | `if below, err := riskcalc.CompareDecimal(floor, quote.Price); err != nil \|\| below >= 0 {` | taken: `TestA218OnlyAToggledKRJudgementTakesTheFloor`, `TestA218FloorTracksTheStoredHighWater` 외 2 | FAIL(red.txt): `TestA218OnlyAToggledKRJudgementTakesTheFloor`, `TestA219USFloorTracksAndStaysUnderTheQuote` 외 1 | PASS · taken(커버리지) |
| B9 | `if at 110:2` | `if m.floorExpectedState == nil {` | taken: `TestA218FloorStaysBelowTheQuoteAndNeverFalls`, `TestA218OnlyAToggledKRJudgementTakesTheFloor` 외 26 | FAIL(red.txt): `TestA218OnlyAToggledKRJudgementTakesTheFloor`, `TestA219DeploymentMomentPutsTheFloorJustUnderTheQuote` 외 9 | PASS · taken(커버리지) |
