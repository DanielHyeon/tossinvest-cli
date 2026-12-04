# Branch Test Map: `ExitObserver.submit`

- Source: `internal/app/engine/exitloop.go` (1574-1700) — 편집 전 판(Go 소스 = base `c95e5c8dc` 와 같은 바이트 — HEAD d0bcd2df7 의 Go 차이는 새 증거 시험 파일 넷뿐). AST branches 18.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`, 편집 전 HEAD).
- a225 의 새 시험(design 「시험」 1~10)은 3.1 RED 에서 이 표에 더함.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 1579:2` | `if err != nil {` | taken: `TestA129DEveryOtherOutcomeLeavesOneLineAfterItsRelease` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B2 | `if at 1586:2` | `if isZeroQuantity(submitQuantity) {` | taken: `TestAZeroFloorSubmitsNothingAndLeavesTheLevelProposable`, `TestAFloorThatCannotBeComputedSellsNothing` 외 17 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B3 | `if at 1608:2` | `if err != nil {` | taken: `TestA129DEveryOtherOutcomeLeavesOneLineAfterItsRelease`, `TestA129OAFailedReleaseStillSurfaces` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B4 | `if at 1619:2` | `if err := o.opts.Journal.AttachExitIntent(ctx, m.position.ID, intentID); err != nil {` | taken: `TestA129DEveryOtherOutcomeLeavesOneLineAfterItsRelease` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B5 | `if at 1625:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestAFailedObservationHoldsTheJudgement`, `TestABaselineBreachProposesTheWholePosition` | 해당 없음(편집 전) | — |
| B6 | `if at 1632:2` | `if isProtective(proposal) {` | taken: `TestABaselineBreachProposesTheWholePosition`, `TestABreachDisplacesAnOutstandingTakeProfit` 외 85 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B7 | `if at 1641:2` | `if isProtective(proposal) {` | taken: `TestABaselineBreachProposesTheWholePosition`, `TestABreachDisplacesAnOutstandingTakeProfit` 외 84 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B8 | `switch at 1646:2` | `switch {` | 시험 없음(본문 미실행) — 조건만 평가: `TestAFailedObservationHoldsTheJudgement`, `TestABaselineBreachProposesTheWholePosition` | 해당 없음(편집 전) | — |
| B9 | `case at 1647:2` | `case out.State == journal.StateConfirmed:` | taken: `TestAFailedObservationHoldsTheJudgement`, `TestABaselineBreachProposesTheWholePosition` 외 59 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B10 | `case at 1657:2` | `case out.State == journal.StateInDoubt \|\| out.State == journal.StateUnresolvedInDoubt:` | taken: `TestAnInDoubtSubmissionKeepsTheProposalArmed`, `TestA129DEveryOtherOutcomeLeavesOneLineAfterItsRelease` 외 11 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B11 | `if at 1662:3` | `if out.State == journal.StateUnresolvedInDoubt {` | taken: `TestA129DEveryOtherOutcomeLeavesOneLineAfterItsRelease` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B12 | `case at 1667:2` | `case out.Reason == execgw.ReasonSymbolInFlight:` | taken: `TestA129DEveryOtherOutcomeLeavesOneLineAfterItsRelease`, `TestA129OAFailedReleaseStillSurfaces` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B13 | `case at 1672:2` | `case out.AttemptID != "" && out.State != journal.StateNotDispatched && out.State != journal.StateFailedConfirmed:` | taken: `TestA129DEveryOtherOutcomeLeavesOneLineAfterItsRelease`, `TestA094AnUnrecordedOutcomeKeepsTheProposalArmed` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B14 | `if at 1676:3` | `if err == nil {` | taken: `TestA129DEveryOtherOutcomeLeavesOneLineAfterItsRelease` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B15 | `case at 1682:2` | `default:` | taken: `TestARefusedProposalReleasesTheLevelAndAlerts`, `TestA129DEveryOtherOutcomeLeavesOneLineAfterItsRelease` 외 40 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B16 | `if at 1684:3` | `if detail == "" && err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestARefusedProposalReleasesTheLevelAndAlerts`, `TestA129DEveryOtherOutcomeLeavesOneLineAfterItsRelease` | 해당 없음(편집 전) | — |
| B17 | `if at 1689:3` | `if externalBuyOpens(proposal, out) {` | taken: `TestA197AnExternalBuyIsCancelledAtTheCycleEndAndTheStopFollows`, `TestA197TheToggleOffReadsAndCancelsNothing` 외 22 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B18 | `if at 1693:3` | `if out.State == journal.StateFailedConfirmed {` | taken: `TestARefusedProposalReleasesTheLevelAndAlerts`, `TestA129DEveryOtherOutcomeLeavesOneLineAfterItsRelease` 외 40 | 해당 없음(편집 전) | PASS · taken(커버리지) |
