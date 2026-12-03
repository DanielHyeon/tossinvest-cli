# Branch Test Map: `ExitObserver.recordGivebackMarks`

- Source: `internal/app/engine/a218_giveback.go` (71-118) — 편집 전 판(Go 소스 = base `2a7fa2cad` 와 같은 바이트). AST branches 13.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`, 편집 전 HEAD).
- a219 의 새 시험(design 「시험」 1~10)은 3.1 RED 에서 이 표에 더함.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 72:2` | `if !o.opts.TrailingFloor \|\| o.opts.GivebackMarks == nil \|\| g == nil \|\| g.states == nil {` | taken: `TestA218TriggerBoundaryRaisesToTheBreakEven`, `TestA218FloorTracksTheStoredHighWater` 외 66 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B2 | `if at 76:3` | `if recover() != nil {` | taken: `TestA218GivebackFailureLinesAreClassedAndBounded`, `TestA218GivebackFailureDoesNotTouchTheJudgement` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B3 | `if at 80:2` | `if o.givebackMarked == nil {` | taken: `TestA218GivebackMemoryIsCommittedOnlyAndPruned`, `TestA218GivebackMarksOnlyWhatWasJudged` 외 3 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B4 | `range at 85:2` | `for _, m := range g.states {` | taken: `TestA218GivebackMemoryIsCommittedOnlyAndPruned`, `TestA218GivebackMarksOnlyWhatWasJudged` 외 3 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B5 | `if at 89:3` | `if !judged \|\| m.identityErr != nil \|\| o.refused[m.position.ID] {` | taken: `TestA218GivebackMarksOnlyWhatWasJudged` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B6 | `if at 93:3` | `if observedAt.IsZero() {` | taken: `TestA218GivebackMemoryIsCommittedOnlyAndPruned`, `TestA218GivebackMarksOnlyWhatWasJudged` 외 1 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B7 | `range at 96:3` | `for _, mark := range givebackMarksFor(m, quote, observedAt) {` | taken: `TestA218GivebackMemoryIsCommittedOnlyAndPruned`, `TestA218GivebackMarksOnlyWhatWasJudged` 외 3 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B8 | `if at 97:4` | `if !o.givebackMarked[givebackKeyOf(mark)] {` | taken: `TestA218GivebackMemoryIsCommittedOnlyAndPruned`, `TestA218GivebackMarksOnlyWhatWasJudged` 외 3 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B9 | `range at 102:2` | `for key := range o.givebackMarked {` | taken: `TestA218GivebackMemoryIsCommittedOnlyAndPruned`, `TestA218GivebackMarksRecordEachFirstCrossingOnce` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B10 | `if at 103:3` | `if !managedNow[key.position] {` | taken: `TestA218GivebackMemoryIsCommittedOnlyAndPruned` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B11 | `if at 107:2` | `if len(fresh) == 0 {` | taken: `TestA218GivebackMemoryIsCommittedOnlyAndPruned`, `TestA218GivebackMarksOnlyWhatWasJudged` 외 2 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B12 | `if at 110:2` | `if err := o.opts.GivebackMarks.Record(ctx, fresh); err != nil {` | taken: `TestA218GivebackMemoryIsCommittedOnlyAndPruned`, `TestA218GivebackMarksOnlyWhatWasJudged` 외 2 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B13 | `range at 115:2` | `for _, mark := range fresh {` | taken: `TestA218GivebackMemoryIsCommittedOnlyAndPruned`, `TestA218GivebackMarksRecordEachFirstCrossingOnce` | 해당 없음(편집 전) | PASS · taken(커버리지) |
