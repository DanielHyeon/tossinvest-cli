# Branch Test Map: `givebackMarksFor`

- Source: `internal/app/engine/a218_giveback.go` (35-57) — 편집 전 판(Go 소스 = base `2a7fa2cad` 와 같은 바이트). AST branches 5.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`, 편집 전 HEAD).
- a219 의 새 시험(design 「시험」 1~10)은 3.1 RED 에서 이 표에 더함.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 36:2` | `if market, err := clock.ParseMarket(m.position.Market); err != nil \|\| market != clock.MarketKR {` | taken: `TestA218OnlyAToggledKRJudgementTakesTheFloor` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B2 | `if at 40:2` | `if err != nil \|\| !armed {` | taken: `TestA218GivebackMemoryIsCommittedOnlyAndPruned` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B3 | `range at 44:2` | `for _, th := range givebackThresholds {` | taken: `TestA218OnlyAToggledKRJudgementTakesTheFloor`, `TestA218GivebackMemoryIsCommittedOnlyAndPruned` 외 4 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B4 | `if at 46:3` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA218OnlyAToggledKRJudgementTakesTheFloor`, `TestA218GivebackMemoryIsCommittedOnlyAndPruned` | 해당 없음(편집 전) | — |
| B5 | `if at 49:3` | `if cmp, err := riskcalc.CompareDecimal(quote.Price, limit); err != nil \|\| cmp > 0 {` | taken: `TestA218GivebackMarksRecordEachFirstCrossingOnce`, `TestA218GivebackFailureDoesNotTouchTheJudgement` | 해당 없음(편집 전) | PASS · taken(커버리지) |
