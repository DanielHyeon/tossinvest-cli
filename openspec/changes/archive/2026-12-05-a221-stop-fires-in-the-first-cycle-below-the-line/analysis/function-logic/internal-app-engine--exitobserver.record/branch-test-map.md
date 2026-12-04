# Branch Test Map: `ExitObserver.record`

- Source: `internal/app/engine/exitloop.go` (1376-1528) — 편집 뒤 판(a221 3.3 작업 트리 — GREEN ed3696411 + 계약 시험 갱신). AST branches 21.
- RED observed: 분기 단위 RED 없음 — a221 의 RED 는 시험 단위(`analysis/tdd/red.txt`), GREEN 은 `analysis/tdd/green.txt`. 아래 GREEN 열은 편집 뒤 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 1379:2` | `if !o.quoteUsable(quote) {` | 시험 없음(본문 미실행) — 조건만 평가: `TestRunReportsAFailedCycle`, `TestRunSaysNothingAboutASuccessfulCycle` | 해당 없음(시험 단위 red.txt) | — |
| B2 | `if at 1402:2` | `if judgement.ObservationSource == "" {` | 시험 없음(본문 미실행) — 조건만 평가: `TestRunReportsAFailedCycle`, `TestRunSaysNothingAboutASuccessfulCycle` | 해당 없음(시험 단위 red.txt) | — |
| B3 | `if at 1403:3` | `if quote.FetchedAt.IsZero() {` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | 해당 없음(시험 단위 red.txt) | — |
| B4 | `else at 1405:10` | `} else {` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | 해당 없음(시험 단위 red.txt) | — |
| B5 | `if at 1427:2` | `if orderable && m.floorExpectedState != nil {` | taken: `TestA150MismatchedStopCannotWeakenAdmittedProtection`, `TestA150RaisedFloorPersistsAcrossRestartAndPendingSell` 외 7 | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
| B6 | `else at 1432:9` | `} else if orderable && (snapshot.CancelPendingFirst \|\| isFullExit(proposal)) {` | taken: `TestAReJudgementDoesNotCancelAWorkingOrderBeforeItIsAllowedTo`, `TestAReJudgementNeverWithholdsAStop` 외 158 | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
| B7 | `if at 1432:9` | `} else if orderable && (snapshot.CancelPendingFirst \|\| isFullExit(proposal)) {` | taken: `TestAReJudgementDoesNotCancelAWorkingOrderBeforeItIsAllowedTo`, `TestAReJudgementNeverWithholdsAStop` 외 158 | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
| B8 | `if at 1433:3` | `if m.reJudge && !isProtective(proposal) {` | taken: `TestAReJudgementDoesNotCancelAWorkingOrderBeforeItIsAllowedTo`, `TestASuppressedReJudgeArmingIsNotedAsADelay` | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
| B9 | `else at 1455:10` | `} else {` | 시험 없음(본문 미실행) — 조건만 평가: `TestAReJudgementNeverWithholdsAStop`, `TestA087EligibleLowerLimitReachesPlaceIntentAsLimit` | 해당 없음(시험 단위 red.txt) | — |
| B10 | `if at 1457:4` | `if isProtective(proposal) {` | taken: `TestAReJudgementNeverWithholdsAStop`, `TestA087EligibleLowerLimitReachesPlaceIntentAsLimit` 외 155 | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
| B11 | `if at 1461:4` | `if err != nil {` | taken: `TestA094AListReadFailureIsAnErrorAsBefore` | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
| B12 | `if at 1464:4` | `if !cleared.cleared {` | taken: `TestA094ACancelledSellStillHoldsTheStopAfterTheProposalIsReleased`, `TestA094ABlockedSenderDoesNotHoldAnotherStop` 외 53 | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
| B13 | `else at 1475:11` | `} else {` | 시험 없음(본문 미실행) — 조건만 평가: `TestAReJudgementNeverWithholdsAStop`, `TestA087EligibleLowerLimitReachesPlaceIntentAsLimit` | 해당 없음(시험 단위 red.txt) | — |
| B14 | `if at 1469:5` | `if !o.judgingAfterClear {` | taken: `TestA094ACancelledSellStillHoldsTheStopAfterTheProposalIsReleased`, `TestA094ABlockedSenderDoesNotHoldAnotherStop` 외 53 | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
| B15 | `if at 1483:2` | `if orderable {` | taken: `TestRunReportsAFailedCycle`, `TestAFailedCycleAloneRaisesNoAlert` 외 160 | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
| B16 | `if at 1485:3` | `if intentID == "" {` | 시험 없음(본문 미실행) — 조건만 평가: `TestRunReportsAFailedCycle`, `TestAFailedCycleAloneRaisesNoAlert` | 해당 없음(시험 단위 red.txt) | — |
| B17 | `if at 1497:2` | `if err != nil {` | taken: `TestRunReportsAFailedCycle`, `TestAFailedCycleAloneRaisesNoAlert` 외 13 | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
| B18 | `if at 1498:3` | `if errors.Is(err, journal.ErrProposalPending) {` | taken: `TestA198AnArmedSellIsCancelledOnceAndTheStopWaitsForItsClosingRecord`, `TestA198ARefusedCancelIsLoggedOnceWithoutAccountQuantityPriceOrDetail` 외 2 | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
| B19 | `if at 1504:3` | `if errors.Is(err, journal.ErrExitSnapshotQuarantined) {` | taken: `TestRunReportsAFailedCycle`, `TestAFailedCycleAloneRaisesNoAlert` 외 4 | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
| B20 | `if at 1517:2` | `if afterClear {` | taken: `TestA218OffJudgementsMatchTheHeadGolden`, `TestA221TheStopFiresInTheCycleTheTakeProfitIsCancelled` 외 10 | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
| B21 | `if at 1521:2` | `if recorded.ArmedProposal == nil \|\| recorded.ArmOutcome != journal.ExitArmArmed {` | taken: `TestRunReportsAFailedCycle`, `TestRunSaysNothingAboutASuccessfulCycle` 외 207 | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
