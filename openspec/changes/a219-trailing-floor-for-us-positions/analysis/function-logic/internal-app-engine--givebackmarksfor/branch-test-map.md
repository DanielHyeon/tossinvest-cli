# Branch Test Map: `givebackMarksFor`

- Source: `internal/app/engine/a218_giveback.go` (36-59) — 편집 후 판(a219 3.2 GREEN). AST branches 5.
- RED observed: 그 분기를 탄(taken) 시험 중 `analysis/tdd/red.txt`((A0)·(B))에서 FAIL 한 것. GREEN: 편집 후 커버리지 실측(`analysis/harness/btm-coverage-post.json` · `.log`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 38:2` | `if err != nil \|\| (market != clock.MarketKR && market != clock.MarketUS) {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA218OnlyAToggledKRJudgementTakesTheFloor`, `TestA218GivebackMemoryIsCommittedOnlyAndPruned` | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a219 이전부터 있던 분기 또는 설계상 통과 — red.txt 끝 절) | — |
| B2 | `if at 42:2` | `if err != nil \|\| !armed {` | taken: `TestA218GivebackMemoryIsCommittedOnlyAndPruned`, `TestA219USArmsOnlyFromTheBreakEvenMargin` 외 4 | FAIL(red.txt): `TestA219GivebackComputesEachUSBreakEvenOnly`, `TestA219MixedCycleUsesEachPositionsOwnBreakEven` 외 3 | PASS · taken(커버리지) |
| B3 | `range at 46:2` | `for _, th := range givebackThresholds {` | taken: `TestA218OnlyAToggledKRJudgementTakesTheFloor`, `TestA218GivebackMemoryIsCommittedOnlyAndPruned` 외 9 | FAIL(red.txt): `TestA218OnlyAToggledKRJudgementTakesTheFloor`, `TestA219GivebackComputesEachUSBreakEvenOnly` 외 4 | PASS · taken(커버리지) |
| B4 | `if at 48:3` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA218OnlyAToggledKRJudgementTakesTheFloor`, `TestA218GivebackMemoryIsCommittedOnlyAndPruned` | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a219 이전부터 있던 분기 또는 설계상 통과 — red.txt 끝 절) | — |
| B5 | `if at 51:3` | `if cmp, err := riskcalc.CompareDecimal(quote.Price, limit); err != nil \|\| cmp > 0 {` | taken: `TestA218GivebackMarksRecordEachFirstCrossingOnce`, `TestA218GivebackFailureDoesNotTouchTheJudgement` 외 5 | FAIL(red.txt): `TestA219GivebackComputesEachUSBreakEvenOnly`, `TestA219MixedCycleUsesEachPositionsOwnBreakEven` 외 3 | PASS · taken(커버리지) |
