# Branch Test Map: `ExitObserver.record`

- Source: `internal/app/engine/exitloop.go` (1375-1518) — 편집 전 판(Go 소스 = base `412636f8d` 와 같은 바이트). AST branches 19.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`, 편집 전 HEAD).
- a221 의 새 시험(design 「시험」 1~10)은 3.1 RED 에서 이 표에 더함.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 1378:2` | `if !o.quoteUsable(quote) {` | 시험 없음(본문 미실행) — 조건만 평가: `TestRunReportsAFailedCycle`, `TestRunSaysNothingAboutASuccessfulCycle` | 해당 없음(편집 전) | — |
| B2 | `if at 1401:2` | `if judgement.ObservationSource == "" {` | 시험 없음(본문 미실행) — 조건만 평가: `TestRunReportsAFailedCycle`, `TestRunSaysNothingAboutASuccessfulCycle` | 해당 없음(편집 전) | — |
| B3 | `if at 1402:3` | `if quote.FetchedAt.IsZero() {` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | 해당 없음(편집 전) | — |
| B4 | `else at 1404:10` | `} else {` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | 해당 없음(편집 전) | — |
| B5 | `if at 1425:2` | `if orderable && m.floorExpectedState != nil {` | taken: `TestA150MismatchedStopCannotWeakenAdmittedProtection`, `TestA150RaisedFloorPersistsAcrossRestartAndPendingSell` 외 7 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B6 | `else at 1430:9` | `} else if orderable && (snapshot.CancelPendingFirst \|\| isFullExit(proposal)) {` | taken: `TestAReJudgementDoesNotCancelAWorkingOrderBeforeItIsAllowedTo`, `TestAReJudgementNeverWithholdsAStop` 외 143 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B7 | `if at 1430:9` | `} else if orderable && (snapshot.CancelPendingFirst \|\| isFullExit(proposal)) {` | taken: `TestAReJudgementDoesNotCancelAWorkingOrderBeforeItIsAllowedTo`, `TestAReJudgementNeverWithholdsAStop` 외 143 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B8 | `if at 1431:3` | `if m.reJudge && !isProtective(proposal) {` | taken: `TestAReJudgementDoesNotCancelAWorkingOrderBeforeItIsAllowedTo`, `TestASuppressedReJudgeArmingIsNotedAsADelay` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B9 | `else at 1453:10` | `} else {` | 시험 없음(본문 미실행) — 조건만 평가: `TestAReJudgementNeverWithholdsAStop`, `TestA087EligibleLowerLimitReachesPlaceIntentAsLimit` | 해당 없음(편집 전) | — |
| B10 | `if at 1455:4` | `if isProtective(proposal) {` | taken: `TestAReJudgementNeverWithholdsAStop`, `TestA087EligibleLowerLimitReachesPlaceIntentAsLimit` 외 140 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B11 | `if at 1459:4` | `if err != nil {` | taken: `TestA094AListReadFailureIsAnErrorAsBefore` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B12 | `if at 1462:4` | `if !cleared.cleared {` | taken: `TestA094ACancelledSellStillHoldsTheStopAfterTheProposalIsReleased`, `TestA094ABlockedSenderDoesNotHoldAnotherStop` 외 40 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B13 | `else at 1469:11` | `} else {` | 시험 없음(본문 미실행) — 조건만 평가: `TestAReJudgementNeverWithholdsAStop`, `TestA087EligibleLowerLimitReachesPlaceIntentAsLimit` | 해당 없음(편집 전) | — |
| B14 | `if at 1477:2` | `if orderable {` | taken: `TestRunReportsAFailedCycle`, `TestAFailedCycleAloneRaisesNoAlert` 외 145 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B15 | `if at 1479:3` | `if intentID == "" {` | 시험 없음(본문 미실행) — 조건만 평가: `TestRunReportsAFailedCycle`, `TestAFailedCycleAloneRaisesNoAlert` | 해당 없음(편집 전) | — |
| B16 | `if at 1491:2` | `if err != nil {` | taken: `TestRunReportsAFailedCycle`, `TestAFailedCycleAloneRaisesNoAlert` 외 13 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B17 | `if at 1492:3` | `if errors.Is(err, journal.ErrProposalPending) {` | taken: `TestA198AnArmedSellIsCancelledOnceAndTheStopWaitsForItsClosingRecord`, `TestA198ARefusedCancelIsLoggedOnceWithoutAccountQuantityPriceOrDetail` 외 2 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B18 | `if at 1498:3` | `if errors.Is(err, journal.ErrExitSnapshotQuarantined) {` | taken: `TestRunReportsAFailedCycle`, `TestAFailedCycleAloneRaisesNoAlert` 외 4 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B19 | `if at 1511:2` | `if recorded.ArmedProposal == nil \|\| recorded.ArmOutcome != journal.ExitArmArmed {` | taken: `TestRunReportsAFailedCycle`, `TestRunSaysNothingAboutASuccessfulCycle` 외 192 | 해당 없음(편집 전) | PASS · taken(커버리지) |
