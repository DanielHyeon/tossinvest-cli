# Branch Test Map: `ExitObserver.ObserveOnce`

- Source: `internal/app/engine/exitloop.go` (511-590) — 편집 후 판(a218 GREEN, HEAD `11c1df0c7` + 작업 트리). AST branches 8.
- RED observed: 그 분기를 타는 시험 중 `analysis/tdd/red.txt` 에 FAIL 로 적힌 a218 시험이 있으면 그 이름, 없으면 기존 동작(RED 대상 아님). GREEN 은 편집 후 커버리지 실측(`analysis/harness/btm-coverage-post.json` · `.log`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 524:2` | `if o.opts.SLO != nil && o.opts.SLO.FillDetectionBehind() {` | taken: `TestTheCycleYieldsToFillDetection` | —(기존 동작 · RED 대상 아님) | PASS · taken(커버리지) |
| B2 | `if at 534:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestAPositionWithNoEntryDecisionIsSkippedAndAlertedOnce` | —(기존 동작 · RED 대상 아님) | — |
| B3 | `if at 539:2` | `if len(states) == 0 {` | taken: `TestAPositionWithNoEntryDecisionIsSkippedAndAlertedOnce`, `TestAnAccountHoldingNothingIsNotInAnOutage` 외 2 | —(기존 동작 · RED 대상 아님) | PASS · taken(커버리지) |
| B4 | `if at 552:2` | `if err != nil {` | taken: `TestAFailedObservationHoldsTheJudgement`, `TestAQuoteWithNoLastTradeIsNotAnObservation` 외 1 | —(기존 동작 · RED 대상 아님) | PASS · taken(커버리지) |
| B5 | `range at 561:2` | `for _, state := range states {` | taken: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` 외 51 | FAIL(red.txt): `TestA218TriggerBoundaryRaisesToTheBreakEven` 외 8 | PASS · taken(커버리지) |
| B6 | `if at 563:3` | `if !ok {` | taken: `TestA163AHeldPositionThatWasNotJudgedKeepsItsLatch`, `TestA163TheReportComesAfterEveryJudgementAndBeforeTheUnobservedSettlement` | —(기존 동작 · RED 대상 아님) | PASS · taken(커버리지) |
| B7 | `if at 571:3` | `if !o.quoteUsable(quote) {` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` | —(기존 동작 · RED 대상 아님) | — |
| B8 | `if at 580:3` | `if err := o.judge(ctx, state, quote, observation, &cycle); err != nil && cycle.Err == nil {` | taken: `TestA218RatchetPartialCrossingMatchesOff` | —(기존 동작 · RED 대상 아님) | PASS · taken(커버리지) |
