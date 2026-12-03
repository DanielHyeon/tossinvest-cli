# Branch Test Map: `ExitObserver.ObserveOnce`

- Source: `internal/app/engine/exitloop.go` (500-572) — 편집 전 판(Go 소스 = base `bad2ba5f5` 와 같은 바이트). AST branches 8.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`, 편집 전 HEAD).
- a218 의 새 시험(design 「시험」 1~20)은 3.1 RED 에서 이 표에 더함.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 508:2` | `if o.opts.SLO != nil && o.opts.SLO.FillDetectionBehind() {` | taken: `TestTheCycleYieldsToFillDetection` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B2 | `if at 518:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestAPositionWithNoEntryDecisionIsSkippedAndAlertedOnce` | 해당 없음(편집 전) | — |
| B3 | `if at 522:2` | `if len(states) == 0 {` | taken: `TestAPositionWithNoEntryDecisionIsSkippedAndAlertedOnce`, `TestAnAccountHoldingNothingIsNotInAnOutage` 외 2 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B4 | `if at 535:2` | `if err != nil {` | taken: `TestAFailedObservationHoldsTheJudgement`, `TestAQuoteWithNoLastTradeIsNotAnObservation` 외 1 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B5 | `range at 544:2` | `for _, state := range states {` | taken: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` 외 38 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B6 | `if at 546:3` | `if !ok {` | taken: `TestA163AHeldPositionThatWasNotJudgedKeepsItsLatch`, `TestA163TheReportComesAfterEveryJudgementAndBeforeTheUnobservedSettlement` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B7 | `if at 554:3` | `if !o.quoteUsable(quote) {` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` | 해당 없음(편집 전) | — |
| B8 | `if at 562:3` | `if err := o.judge(ctx, state, quote, observation, &cycle); err != nil && cycle.Err == nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` | 해당 없음(편집 전) | — |
