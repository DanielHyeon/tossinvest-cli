# Branch Test Map: `ExitObserver.workingSet`

- Source: `internal/app/engine/exitloop.go` (620-780) — 편집 전 판(Go 소스 = base `412636f8d` 와 같은 바이트). AST branches 31.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`, 편집 전 HEAD).
- a221 의 새 시험(design 「시험」 1~10)은 3.1 RED 에서 이 표에 더함.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 622:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestRunReportsAFailedCycle`, `TestRunSaysNothingAboutASuccessfulCycle` | 해당 없음(편집 전) | — |
| B2 | `if at 626:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestRunReportsAFailedCycle`, `TestRunSaysNothingAboutASuccessfulCycle` | 해당 없음(편집 전) | — |
| B3 | `range at 630:2` | `for _, result := range stateResults {` | taken: `TestRunReportsAFailedCycle`, `TestRunSaysNothingAboutASuccessfulCycle` 외 209 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B4 | `range at 635:2` | `for _, p := range positions {` | taken: `TestRunReportsAFailedCycle`, `TestRunSaysNothingAboutASuccessfulCycle` 외 267 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B5 | `if at 636:3` | `if p.State == journal.PositionClosed \|\| isZeroQuantity(p.Quantity) {` | taken: `TestA163AClosedPositionLeavesTheLatch`, `TestTheWholeExitPathEndToEnd` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B6 | `if at 639:3` | `if !p.ExitEligible() {` | taken: `TestAPositionWithNoEntryDecisionIsSkippedAndAlertedOnce` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B7 | `if at 653:3` | `if !p.Adopted() {` | taken: `TestRunReportsAFailedCycle`, `TestRunSaysNothingAboutASuccessfulCycle` 외 250 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B8 | `if at 656:4` | `if err == nil && !protection.Legacy && ok && result.Corruption == nil && !strategyProtectionMatchesExit(protection, p, state) {` | taken: `TestA150ExistingExitRemainsManagedWhenLatchFails`, `TestA150StopBreachUsesSellableFloorWhenLatchFails` 외 13 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B9 | `if at 659:4` | `if err != nil {` | taken: `TestA150ForeignGenerationDoesNotSeedButExistingExitSurvives`, `TestA150ExistingExitRemainsManagedWhenLatchFails` 외 16 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B10 | `if at 662:5` | `if campaign != "" {` | taken: `TestA150ForeignGenerationDoesNotSeedButExistingExitSurvives`, `TestA150ExistingExitRemainsManagedWhenLatchFails` 외 16 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B11 | `if at 663:6` | `if latchErr := o.opts.Journal.ReconcileStrategyProtection(ctx, campaign, p); latchErr != nil {` | taken: `TestA150ExistingExitRemainsManagedWhenLatchFails`, `TestA150StopBreachUsesSellableFloorWhenLatchFails` 외 1 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B12 | `if at 668:5` | `if cycle.Err == nil {` | taken: `TestA150ForeignGenerationDoesNotSeedButExistingExitSurvives`, `TestA150ExistingExitRemainsManagedWhenLatchFails` 외 16 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B13 | `if at 672:5` | `if !ok && protection.Policy == nil {` | taken: `TestA150ForeignGenerationDoesNotSeedButExistingExitSurvives`, `TestA150UnrecoverablePositionIsCountedAndWarned` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B14 | `if at 679:3` | `if !ok {` | taken: `TestA087EligibleLowerLimitReachesPlaceIntentAsLimit`, `TestA087DormantBoardKeepsLegacyPlaceIntent` 외 188 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B15 | `if at 681:4` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA087EligibleLowerLimitReachesPlaceIntentAsLimit`, `TestA087DormantBoardKeepsLegacyPlaceIntent` | 해당 없음(편집 전) | — |
| B16 | `if at 682:5` | `if cycle.Err == nil {` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | 해당 없음(편집 전) | — |
| B17 | `if at 687:4` | `if opened.PositionID == "" {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA087EligibleLowerLimitReachesPlaceIntentAsLimit`, `TestA087DormantBoardKeepsLegacyPlaceIntent` | 해당 없음(편집 전) | — |
| B18 | `if at 698:3` | `if result.Corruption != nil {` | taken: `TestACorruptSnapshotQuarantineIsAnnouncedWhenItIsCreated`, `TestCorruptPositionAlertCannotDelayAnotherEmergencyExit` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B19 | `if at 701:4` | `if qerr != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestACorruptSnapshotQuarantineIsAnnouncedWhenItIsCreated`, `TestCorruptPositionAlertCannotDelayAnotherEmergencyExit` | 해당 없음(편집 전) | — |
| B20 | `if at 702:5` | `if cycle.Err == nil {` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | 해당 없음(편집 전) | — |
| B21 | `if at 712:3` | `if q, active, qerr := o.opts.Journal.ActiveExitSnapshotQuarantine(ctx, p.ID, p.InstanceSeq); qerr != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestRunReportsAFailedCycle`, `TestRunSaysNothingAboutASuccessfulCycle` | 해당 없음(편집 전) | — |
| B22 | `else at 717:10` | `} else if active && !q.NeedsReJudgement() {` | taken: `TestAnAlreadyActiveQuarantineIsNotAnnouncedAgain`, `TestAQuarantineIsAnnouncedOnceAcrossBothPaths` 외 2 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B23 | `if at 713:4` | `if cycle.Err == nil {` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | 해당 없음(편집 전) | — |
| B24 | `if at 717:10` | `} else if active && !q.NeedsReJudgement() {` | taken: `TestAnAlreadyActiveQuarantineIsNotAnnouncedAgain`, `TestAQuarantineIsAnnouncedOnceAcrossBothPaths` 외 2 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B25 | `else at 721:10` | `} else if active {` | taken: `TestASupersededQuarantineIsReJudgedAndReleased`, `TestTheReJudgementRetryIsSpentByTheAttempt` 외 4 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B26 | `if at 721:10` | `} else if active {` | taken: `TestASupersededQuarantineIsReJudgedAndReleased`, `TestTheReJudgementRetryIsSpentByTheAttempt` 외 4 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B27 | `if at 745:3` | `if identityErr != nil {` | taken: `TestALegacyIdentityQuarantineIsAnnouncedWhenItIsCreated`, `TestAQuarantineAnnouncementCarriesItsIdentity` 외 3 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B28 | `if at 748:4` | `if qerr != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestALegacyIdentityQuarantineIsAnnouncedWhenItIsCreated`, `TestAQuarantineAnnouncementCarriesItsIdentity` | 해당 없음(편집 전) | — |
| B29 | `if at 749:5` | `if cycle.Err == nil {` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | 해당 없음(편집 전) | — |
| B30 | `if at 763:3` | `if protection.Policy != nil && protection.PositionGeneration == p.InstanceSeq {` | taken: `TestA150ExitSeedsAdmittedPolicyAfterConfigurationChange`, `TestA150RestartAfterLatchSeedsAdmittedExit` 외 19 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B31 | `if at 764:4` | `if cmp, compareErr := riskcalc.CompareDecimal(protection.Risk.StopPrice, state.Baseline); compareErr == nil && cmp > 0 {` | taken: `TestA150MismatchedStopCannotWeakenAdmittedProtection`, `TestA150RaisedFloorPersistsAcrossRestartAndPendingSell` 외 10 | 해당 없음(편집 전) | PASS · taken(커버리지) |
