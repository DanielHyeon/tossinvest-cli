# Branch Test Map: `ExitObserver.recordGivebackMarks`

- Source: `internal/app/engine/a218_giveback.go` (73-128) — 편집 전 판(Go 소스 = base `412636f8d` 와 같은 바이트). AST branches 15.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`, 편집 전 HEAD).
- a223 의 새 시험(design 「시험」 1~7)은 3.1 RED 에서 이 표에 더함.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 74:2` | `if !o.opts.TrailingFloor \|\| o.opts.GivebackMarks == nil \|\| g == nil \|\| g.states == nil {` | taken: `TestA220OneRCrossingKeepsJudging`, `TestA220ManualSellsInTheSameStageKeepJudging` 외 21 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B2 | `if at 78:3` | `if recover() != nil {` | taken: `TestA218GivebackFailureDoesNotTouchTheJudgement`, `TestA218GivebackFailureLinesAreClassedAndBounded` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B3 | `if at 82:2` | `if o.givebackMarked == nil {` | taken: `TestA218GivebackMarksRecordEachFirstCrossingOnce`, `TestA218GivebackFailureDoesNotTouchTheJudgement` 외 7 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B4 | `range at 87:2` | `for _, m := range g.states {` | taken: `TestA218GivebackMarksRecordEachFirstCrossingOnce`, `TestA218GivebackFailureDoesNotTouchTheJudgement` 외 7 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B5 | `if at 91:3` | `if !judged \|\| m.identityErr != nil \|\| o.refused[m.position.ID] {` | taken: `TestA218GivebackMarksOnlyWhatWasJudged` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B6 | `if at 95:3` | `if observedAt.IsZero() {` | taken: `TestA218GivebackMemoryIsCommittedOnlyAndPruned`, `TestA218GivebackMarksOnlyWhatWasJudged` 외 2 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B7 | `if at 101:3` | `if market, err := clock.ParseMarket(m.position.Market); err == nil && market == clock.MarketUS {` | taken: `TestA219USGivebackMarksStartOnlyAfterArming`, `TestA219OffLeavesUSPositionsAlone` 외 2 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B8 | `if at 102:4` | `if breakEven, err = o.breakEven(m); err != nil {` | taken: `TestA219GivebackComputesEachUSBreakEvenOnly` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B9 | `range at 106:3` | `for _, mark := range givebackMarksFor(m, quote, breakEven, observedAt) {` | taken: `TestA218GivebackMarksRecordEachFirstCrossingOnce`, `TestA218GivebackFailureDoesNotTouchTheJudgement` 외 7 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B10 | `if at 107:4` | `if !o.givebackMarked[givebackKeyOf(mark)] {` | taken: `TestA218GivebackMarksRecordEachFirstCrossingOnce`, `TestA218GivebackFailureDoesNotTouchTheJudgement` 외 7 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B11 | `range at 112:2` | `for key := range o.givebackMarked {` | taken: `TestA218GivebackMarksRecordEachFirstCrossingOnce`, `TestA219USGivebackMarksStartOnlyAfterArming` 외 1 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B12 | `if at 113:3` | `if !managedNow[key.position] {` | taken: `TestA218GivebackMemoryIsCommittedOnlyAndPruned` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B13 | `if at 117:2` | `if len(fresh) == 0 {` | taken: `TestA218GivebackMarksRecordEachFirstCrossingOnce`, `TestA218GivebackFailureDoesNotTouchTheJudgement` 외 4 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B14 | `if at 120:2` | `if err := o.opts.GivebackMarks.Record(ctx, fresh); err != nil {` | taken: `TestA218GivebackFailureDoesNotTouchTheJudgement`, `TestA218GivebackMemoryIsCommittedOnlyAndPruned` 외 2 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B15 | `range at 125:2` | `for _, mark := range fresh {` | taken: `TestA218GivebackMarksRecordEachFirstCrossingOnce`, `TestA219USGivebackMarksStartOnlyAfterArming` 외 4 | 해당 없음(편집 전) | PASS · taken(커버리지) |
