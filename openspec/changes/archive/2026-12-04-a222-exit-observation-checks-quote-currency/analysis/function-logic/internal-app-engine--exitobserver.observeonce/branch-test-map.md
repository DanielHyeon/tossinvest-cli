# Branch Test Map: `ExitObserver.ObserveOnce`

- Source: `internal/app/engine/exitloop.go` (518-608) — 편집 후 판(a222 3.1 RED `750476ec0` · 3.2 GREEN `4def38ff2` · 4.3 구현 리뷰 수리). AST branches 9.
- RED observed: 그 분기를 탄(taken) 시험 중 `analysis/tdd/red.txt` 에서 FAIL 한 것. GREEN: 편집 후 커버리지 실측(`analysis/harness/btm-coverage-post.json` · `.log`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 531:2` | `if o.opts.SLO != nil && o.opts.SLO.FillDetectionBehind() {` | taken: `TestTheCycleYieldsToFillDetection`, `TestA090R3bTheThresholdRunsFromTheLastJudgementAcrossYieldsAndBlackouts` 외 3 | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a222 이전부터 있던 분기 또는 불변식 고정 — red.txt 머리 분류) | PASS · taken(커버리지) |
| B2 | `if at 541:2` | `if err != nil {` | taken: `TestA090R3bAWorkingSetErrorKeepsTheBase` | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a222 이전부터 있던 분기 또는 불변식 고정 — red.txt 머리 분류) | PASS · taken(커버리지) |
| B3 | `if at 546:2` | `if len(states) == 0 {` | taken: `TestAPositionWithNoEntryDecisionIsSkippedAndAlertedOnce`, `TestAnAccountHoldingNothingIsNotInAnOutage` 외 4 | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a222 이전부터 있던 분기 또는 불변식 고정 — red.txt 머리 분류) | PASS · taken(커버리지) |
| B4 | `if at 559:2` | `if err != nil {` | taken: `TestAFailedObservationHoldsTheJudgement`, `TestAQuoteWithNoLastTradeIsNotAnObservation` 외 13 | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a222 이전부터 있던 분기 또는 불변식 고정 — red.txt 머리 분류) | PASS · taken(커버리지) |
| B5 | `range at 568:2` | `for _, state := range states {` | taken: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` 외 102 | FAIL(red.txt): `TestA222JustPastTheBoundaryIsFiltered`, `TestA222KRPositionDoesNotJudgeAUSDTaggedQuote` 외 5 | PASS · taken(커버리지) |
| B6 | `if at 570:3` | `if !ok {` | taken: `TestA090R1AZeroQuoteSiblingIsCountedAndLoggedAtNormalGrade`, `TestA090R2AnAbsentSiblingIsCountedLikeAZeroQuote` 외 22 | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a222 이전부터 있던 분기 또는 불변식 고정 — red.txt 머리 분류) | PASS · taken(커버리지) |
| B7 | `if at 581:3` | `if currency == quoteCurrencyMisScaled {` | taken: `TestA222KRPositionDoesNotJudgeAUSDTaggedQuote`, `TestA222USPositionDoesNotJudgeAKRWTaggedQuote` 외 5 | FAIL(red.txt): `TestA222JustPastTheBoundaryIsFiltered`, `TestA222KRPositionDoesNotJudgeAUSDTaggedQuote` 외 3 | PASS · taken(커버리지) |
| B8 | `if at 585:3` | `if !o.quoteUsable(quote) {` | taken: `TestA090R7AQuoteThatExpiredMidCycleIsCountedAsExpired`, `TestA111SlowFirstPositionExpiresLaterQuoteWithoutAbandoningStartedProtection` 외 2 | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a222 이전부터 있던 분기 또는 불변식 고정 — red.txt 머리 분류) | PASS · taken(커버리지) |
| B9 | `if at 596:3` | `if err := o.judge(ctx, state, quote, observation, &cycle); err != nil && cycle.Err == nil {` | taken: `TestA090R16AJudgementThatEndsAtOnceStillCountsAsObserved` | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a222 이전부터 있던 분기 또는 불변식 고정 — red.txt 머리 분류) | PASS · taken(커버리지) |
