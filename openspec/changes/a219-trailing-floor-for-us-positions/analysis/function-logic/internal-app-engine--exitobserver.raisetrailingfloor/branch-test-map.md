# Branch Test Map: `ExitObserver.raiseTrailingFloor`

- Source: `internal/app/engine/a218_trailing_floor.go` (68-111) — 편집 전 판(Go 소스 = base `2a7fa2cad` 와 같은 바이트). AST branches 9.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`, 편집 전 HEAD).
- a219 의 새 시험(design 「시험」 1~10)은 3.1 RED 에서 이 표에 더함.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 70:2` | `if !o.opts.TrailingFloor \|\| m.reJudge {` | taken: `TestA218OnlyAToggledKRJudgementTakesTheFloor`, `TestA218ProtectiveProposalCycleIsJudgedAsOff` 외 67 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B2 | `if at 73:2` | `if market, err := clock.ParseMarket(m.position.Market); err != nil \|\| market != clock.MarketKR {` | taken: `TestA218OnlyAToggledKRJudgementTakesTheFloor` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B3 | `if at 77:2` | `if err != nil \|\| !armed {` | taken: `TestA218FloorStaysBelowTheQuoteAndNeverFalls`, `TestA218AdmittedOnlyBreachStillWaitsOneCycle` 외 2 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B4 | `if at 81:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA218FloorStaysBelowTheQuoteAndNeverFalls`, `TestA218OnlyAToggledKRJudgementTakesTheFloor` | 해당 없음(편집 전) | — |
| B5 | `if at 86:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA218FloorStaysBelowTheQuoteAndNeverFalls`, `TestA218OnlyAToggledKRJudgementTakesTheFloor` | 해당 없음(편집 전) | — |
| B6 | `if at 90:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA218FloorStaysBelowTheQuoteAndNeverFalls`, `TestA218OnlyAToggledKRJudgementTakesTheFloor` | 해당 없음(편집 전) | — |
| B7 | `if at 94:2` | `if above, err := riskcalc.CompareDecimal(floor, m.state.Baseline); err != nil \|\| above <= 0 {` | taken: `TestA218FloorStaysBelowTheQuoteAndNeverFalls`, `TestA218BreachOfTheCommittedFloorSellsInTheSameCycle` 외 3 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B8 | `if at 98:2` | `if below, err := riskcalc.CompareDecimal(floor, quote.Price); err != nil \|\| below >= 0 {` | taken: `TestA218OnlyAToggledKRJudgementTakesTheFloor`, `TestA218FloorTracksTheStoredHighWater` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B9 | `if at 102:2` | `if m.floorExpectedState == nil {` | taken: `TestA218FloorStaysBelowTheQuoteAndNeverFalls`, `TestA218OnlyAToggledKRJudgementTakesTheFloor` 외 14 | 해당 없음(편집 전) | PASS · taken(커버리지) |
