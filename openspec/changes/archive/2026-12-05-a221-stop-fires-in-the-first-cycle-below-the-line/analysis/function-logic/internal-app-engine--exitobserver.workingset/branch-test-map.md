# Branch Test Map: `ExitObserver.workingSet`

- Source: `internal/app/engine/exitloop.go` (627-781) — 편집 뒤 판(a221 3.3 작업 트리 — GREEN ed3696411 + 계약 시험 갱신). AST branches 29.
- RED observed: 분기 단위 RED 없음 — a221 의 RED 는 시험 단위(`analysis/tdd/red.txt`), GREEN 은 `analysis/tdd/green.txt`. 아래 GREEN 열은 편집 뒤 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 629:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestRunReportsAFailedCycle`, `TestRunSaysNothingAboutASuccessfulCycle` | 해당 없음(시험 단위 red.txt) | — |
| B2 | `if at 633:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestRunReportsAFailedCycle`, `TestRunSaysNothingAboutASuccessfulCycle` | 해당 없음(시험 단위 red.txt) | — |
| B3 | `range at 637:2` | `for _, result := range stateResults {` | taken: `TestRunReportsAFailedCycle`, `TestRunSaysNothingAboutASuccessfulCycle` 외 224 | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
| B4 | `range at 642:2` | `for _, p := range positions {` | taken: `TestRunReportsAFailedCycle`, `TestRunSaysNothingAboutASuccessfulCycle` 외 282 | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
| B5 | `if at 643:3` | `if p.State == journal.PositionClosed \|\| isZeroQuantity(p.Quantity) {` | taken: `TestA163AClosedPositionLeavesTheLatch`, `TestTheWholeExitPathEndToEnd` | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
| B6 | `if at 646:3` | `if !p.ExitEligible() {` | taken: `TestAPositionWithNoEntryDecisionIsSkippedAndAlertedOnce` | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
| B7 | `if at 660:3` | `if !p.Adopted() {` | taken: `TestRunReportsAFailedCycle`, `TestRunSaysNothingAboutASuccessfulCycle` 외 265 | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
| B8 | `if at 663:4` | `if err == nil && !protection.Legacy && ok && result.Corruption == nil && !strategyProtectionMatchesExit(protection, p, state) {` | taken: `TestA150ExistingExitRemainsManagedWhenLatchFails`, `TestA150StopBreachUsesSellableFloorWhenLatchFails` 외 13 | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
| B9 | `if at 666:4` | `if err != nil {` | taken: `TestA150ForeignGenerationDoesNotSeedButExistingExitSurvives`, `TestA150ExistingExitRemainsManagedWhenLatchFails` 외 16 | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
| B10 | `if at 669:5` | `if campaign != "" {` | taken: `TestA150ForeignGenerationDoesNotSeedButExistingExitSurvives`, `TestA150ExistingExitRemainsManagedWhenLatchFails` 외 16 | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
| B11 | `if at 670:6` | `if latchErr := o.opts.Journal.ReconcileStrategyProtection(ctx, campaign, p); latchErr != nil {` | taken: `TestA150ExistingExitRemainsManagedWhenLatchFails`, `TestA150StopBreachUsesSellableFloorWhenLatchFails` 외 1 | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
| B12 | `if at 675:5` | `if cycle.Err == nil {` | taken: `TestA150ForeignGenerationDoesNotSeedButExistingExitSurvives`, `TestA150ExistingExitRemainsManagedWhenLatchFails` 외 16 | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
| B13 | `if at 679:5` | `if !ok && protection.Policy == nil {` | taken: `TestA150ForeignGenerationDoesNotSeedButExistingExitSurvives`, `TestA150UnrecoverablePositionIsCountedAndWarned` | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
| B14 | `if at 686:3` | `if !ok {` | taken: `TestA087EligibleLowerLimitReachesPlaceIntentAsLimit`, `TestA087DormantBoardKeepsLegacyPlaceIntent` 외 203 | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
| B15 | `if at 688:4` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA087EligibleLowerLimitReachesPlaceIntentAsLimit`, `TestA087DormantBoardKeepsLegacyPlaceIntent` | 해당 없음(시험 단위 red.txt) | — |
| B16 | `if at 689:5` | `if cycle.Err == nil {` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | 해당 없음(시험 단위 red.txt) | — |
| B17 | `if at 694:4` | `if opened.PositionID == "" {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA087EligibleLowerLimitReachesPlaceIntentAsLimit`, `TestA087DormantBoardKeepsLegacyPlaceIntent` | 해당 없음(시험 단위 red.txt) | — |
| B18 | `if at 705:3` | `if result.Corruption != nil {` | taken: `TestACorruptSnapshotQuarantineIsAnnouncedWhenItIsCreated`, `TestCorruptPositionAlertCannotDelayAnotherEmergencyExit` | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
| B19 | `if at 708:4` | `if qerr != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestACorruptSnapshotQuarantineIsAnnouncedWhenItIsCreated`, `TestCorruptPositionAlertCannotDelayAnotherEmergencyExit` | 해당 없음(시험 단위 red.txt) | — |
| B20 | `if at 709:5` | `if cycle.Err == nil {` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | 해당 없음(시험 단위 red.txt) | — |
| B21 | `if at 719:3` | `if q, active, qerr := o.opts.Journal.ActiveExitSnapshotQuarantine(ctx, p.ID, p.InstanceSeq); qerr != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestRunReportsAFailedCycle`, `TestRunSaysNothingAboutASuccessfulCycle` | 해당 없음(시험 단위 red.txt) | — |
| B22 | `else at 724:10` | `} else if active && !q.NeedsReJudgement() {` | taken: `TestAnAlreadyActiveQuarantineIsNotAnnouncedAgain`, `TestAQuarantineIsAnnouncedOnceAcrossBothPaths` 외 2 | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
| B23 | `if at 720:4` | `if cycle.Err == nil {` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | 해당 없음(시험 단위 red.txt) | — |
| B24 | `if at 724:10` | `} else if active && !q.NeedsReJudgement() {` | taken: `TestAnAlreadyActiveQuarantineIsNotAnnouncedAgain`, `TestAQuarantineIsAnnouncedOnceAcrossBothPaths` 외 2 | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
| B25 | `else at 728:10` | `} else if active {` | taken: `TestASupersededQuarantineIsReJudgedAndReleased`, `TestTheReJudgementRetryIsSpentByTheAttempt` 외 5 | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
| B26 | `if at 728:10` | `} else if active {` | taken: `TestASupersededQuarantineIsReJudgedAndReleased`, `TestTheReJudgementRetryIsSpentByTheAttempt` 외 5 | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
| B27 | `if at 752:3` | `if identityErr != nil {` | taken: `TestALegacyIdentityQuarantineIsAnnouncedWhenItIsCreated`, `TestAQuarantineAnnouncementCarriesItsIdentity` 외 3 | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
| B28 | `if at 755:4` | `if qerr != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestALegacyIdentityQuarantineIsAnnouncedWhenItIsCreated`, `TestAQuarantineAnnouncementCarriesItsIdentity` | 해당 없음(시험 단위 red.txt) | — |
| B29 | `if at 756:5` | `if cycle.Err == nil {` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | 해당 없음(시험 단위 red.txt) | — |
