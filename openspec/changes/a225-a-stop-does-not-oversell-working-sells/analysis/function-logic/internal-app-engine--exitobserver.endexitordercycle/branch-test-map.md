# Branch Test Map: `ExitObserver.endExitOrderCycle`

- Source: `internal/app/engine/exit_order_log.go` (235-259) — 편집 전 판(Go 소스 = base `c95e5c8dc` 와 같은 바이트 — HEAD d0bcd2df7 의 Go 차이는 새 증거 시험 파일 넷뿐). AST branches 4.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`, 편집 전 HEAD).
- a225 의 새 시험(design 「시험」 1~10)은 3.1 RED 에서 이 표에 더함.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 240:2` | `if o.opts.ExitOrderLog == nil {` | taken: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestAPositionWithNoEntryDecisionIsSkippedAndAlertedOnce` 외 90 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B2 | `range at 245:2` | `for _, q := range queue {` | taken: `TestA129AConfirmedStopAndItsFillsEachLeaveALine`, `TestA129BTheFillFollowRunsAfterTheJudgementOfTheSameCycle` 외 40 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B3 | `range at 250:2` | `for id := range o.exitOrderRefused {` | taken: `TestA129DEveryOtherOutcomeLeavesOneLineAfterItsRelease`, `TestA129ENoLineCarriesTheAccount` 외 26 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B4 | `if at 251:3` | `if !o.exitOrderRefusedNow[id] {` | taken: `TestA129MTheRefusalLatchDoesNotOutliveItsEpisode`, `TestA198AConfirmedCancelClearsTheFailureMark` | 해당 없음(편집 전) | PASS · taken(커버리지) |
