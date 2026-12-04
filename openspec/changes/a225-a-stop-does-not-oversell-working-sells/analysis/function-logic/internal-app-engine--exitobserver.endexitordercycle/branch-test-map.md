# Branch Test Map: `ExitObserver.endExitOrderCycle`

- Source: `internal/app/engine/exit_order_log.go` (235-263) — 편집 후 판(a225 3.1 RED · 3.2 GREEN — freeze `8924b229e` 기준). AST branches 4.
- RED observed: 그 분기를 탄(taken) 시험 중 `analysis/tdd/red.txt` 에서 FAIL 한 것. GREEN: 편집 후 커버리지 실측(`analysis/harness/btm-coverage-post.json` · `.log`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 244:2` | `if o.opts.ExitOrderLog == nil {` | taken: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestAPositionWithNoEntryDecisionIsSkippedAndAlertedOnce` 외 108 | FAIL(red.txt): `TestA225ALedgerSellRefusalGoesOutWithinSellableNextCycle`, `TestA225TheStageRunsWithoutTheExitOrderLog` | PASS · taken(커버리지) |
| B2 | `range at 249:2` | `for _, q := range queue {` | taken: `TestA129AConfirmedStopAndItsFillsEachLeaveALine`, `TestA129BTheFillFollowRunsAfterTheJudgementOfTheSameCycle` 외 55 | FAIL(red.txt): `TestA225AFailedReadLeavesTheNextStopWhole`, `TestA225AMemoryNotUsedInTheNextCycleExpires` 외 8 | PASS · taken(커버리지) |
| B3 | `range at 254:2` | `for id := range o.exitOrderRefused {` | taken: `TestA129DEveryOtherOutcomeLeavesOneLineAfterItsRelease`, `TestA129ENoLineCarriesTheAccount` 외 40 | FAIL(red.txt): `TestA225AFailedReadLeavesTheNextStopWhole`, `TestA225AMemoryNotUsedInTheNextCycleExpires` 외 8 | PASS · taken(커버리지) |
| B4 | `if at 255:3` | `if !o.exitOrderRefusedNow[id] {` | taken: `TestA129MTheRefusalLatchDoesNotOutliveItsEpisode`, `TestA198AConfirmedCancelClearsTheFailureMark` 외 2 | FAIL(red.txt): `TestA225AMemoryNotUsedInTheNextCycleExpires`, `TestA225AnA197ReadCycleDefersTheSellableRead` | PASS · taken(커버리지) |
