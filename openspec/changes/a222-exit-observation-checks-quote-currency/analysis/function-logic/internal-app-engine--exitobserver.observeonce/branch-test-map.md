# Branch Test Map: `ExitObserver.ObserveOnce`

- Source: `internal/app/engine/exitloop.go` (515-594) — 편집 전 판(Go 소스 = base `412636f8d` 와 같은 바이트). AST branches 8.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`, 편집 전 HEAD).
- a222 의 새 시험(design 「시험」 1~6)은 3.1 RED 에서 이 표에 더함.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 528:2` | `if o.opts.SLO != nil && o.opts.SLO.FillDetectionBehind() {` | taken: `TestTheCycleYieldsToFillDetection`, `TestA090R3bTheThresholdRunsFromTheLastJudgementAcrossYieldsAndBlackouts` 외 3 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B2 | `if at 538:2` | `if err != nil {` | taken: `TestA090R3bAWorkingSetErrorKeepsTheBase` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B3 | `if at 543:2` | `if len(states) == 0 {` | taken: `TestAPositionWithNoEntryDecisionIsSkippedAndAlertedOnce`, `TestAnAccountHoldingNothingIsNotInAnOutage` 외 4 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B4 | `if at 556:2` | `if err != nil {` | taken: `TestAFailedObservationHoldsTheJudgement`, `TestAQuoteWithNoLastTradeIsNotAnObservation` 외 13 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B5 | `range at 565:2` | `for _, state := range states {` | taken: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` 외 88 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B6 | `if at 567:3` | `if !ok {` | taken: `TestA090R1AZeroQuoteSiblingIsCountedAndLoggedAtNormalGrade`, `TestA090R2AnAbsentSiblingIsCountedLikeAZeroQuote` 외 21 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B7 | `if at 575:3` | `if !o.quoteUsable(quote) {` | taken: `TestA090R7AQuoteThatExpiredMidCycleIsCountedAsExpired`, `TestA111SlowFirstPositionExpiresLaterQuoteWithoutAbandoningStartedProtection` 외 1 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B8 | `if at 584:3` | `if err := o.judge(ctx, state, quote, observation, &cycle); err != nil && cycle.Err == nil {` | taken: `TestA090R16AJudgementThatEndsAtOnceStillCountsAsObserved` | 해당 없음(편집 전) | PASS · taken(커버리지) |
