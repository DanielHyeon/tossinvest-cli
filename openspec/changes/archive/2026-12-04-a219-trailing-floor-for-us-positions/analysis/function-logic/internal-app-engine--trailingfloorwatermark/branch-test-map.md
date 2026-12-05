# Branch Test Map: `trailingFloorWatermark`

- Source: `internal/app/engine/a218_trailing_floor.go` (124-150) — 편집 후 판(a219 3.2 GREEN). AST branches 6.
- RED observed: 그 분기를 탄(taken) 시험 중 `analysis/tdd/red.txt`((A0)·(B))에서 FAIL 한 것. GREEN: 편집 후 커버리지 실측(`analysis/harness/btm-coverage-post.json` · `.log`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 126:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA218FloorStaysBelowTheQuoteAndNeverFalls`, `TestA218OnlyAToggledKRJudgementTakesTheFloor` | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a219 이전부터 있던 분기 또는 설계상 통과 — red.txt 끝 절) | — |
| B2 | `if at 130:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA218FloorStaysBelowTheQuoteAndNeverFalls`, `TestA218OnlyAToggledKRJudgementTakesTheFloor` | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a219 이전부터 있던 분기 또는 설계상 통과 — red.txt 끝 절) | — |
| B3 | `if at 134:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA218FloorStaysBelowTheQuoteAndNeverFalls`, `TestA218OnlyAToggledKRJudgementTakesTheFloor` | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a219 이전부터 있던 분기 또는 설계상 통과 — red.txt 끝 절) | — |
| B4 | `if at 138:2` | `if market != clock.MarketUS \|\| cmp < 0 {` | taken: `TestA218FloorStaysBelowTheQuoteAndNeverFalls`, `TestA218OnlyAToggledKRJudgementTakesTheFloor` 외 23 | FAIL(red.txt): `TestA218OnlyAToggledKRJudgementTakesTheFloor`, `TestA219GivebackComputesEachUSBreakEvenOnly` 외 2 | PASS · taken(커버리지) |
| B5 | `if at 142:2` | `if err != nil {` | taken: `TestA219USStillNeedsTheEntryTrigger` | FAIL(red.txt): `TestA219USStillNeedsTheEntryTrigger` | PASS · taken(커버리지) |
| B6 | `if at 146:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA218OnlyAToggledKRJudgementTakesTheFloor`, `TestA219USArmsOnlyFromTheBreakEvenMargin` | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a219 이전부터 있던 분기 또는 설계상 통과 — red.txt 끝 절) | — |
