# Branch Test Map: `ExitObserver.record`

- Source: `internal/app/engine/exitloop.go` (1337-1480) — 편집 후 판(a217 GREEN, HEAD `2608df408` + 작업 트리). AST branches 19.
- RED observed: 그 분기를 타는 시험 중 `analysis/tdd/red.txt` · `red-r1.txt`(구현 리뷰 r1 처분) 에 FAIL 로 적힌 a217 시험이 있으면 그 이름, 없으면 기존 동작(RED 대상 아님). GREEN 은 편집 후 커버리지 실측(`analysis/harness/btm-coverage-post.json` · `.log`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 1340:2` | `if !o.quoteUsable(quote) {` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` | —(기존 동작 · RED 대상 아님) | — |
| B2 | `if at 1363:2` | `if judgement.ObservationSource == "" {` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` | —(기존 동작 · RED 대상 아님) | — |
| B3 | `if at 1364:3` | `if quote.FetchedAt.IsZero() {` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | —(기존 동작 · RED 대상 아님) | — |
| B4 | `else at 1366:10` | `} else {` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | —(기존 동작 · RED 대상 아님) | — |
| B5 | `if at 1387:2` | `if orderable && m.floorExpectedState != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` | —(기존 동작 · RED 대상 아님) | — |
| B6 | `else at 1392:9` | `} else if orderable && (snapshot.CancelPendingFirst \|\| isFullExit(proposal)) {` | taken: `TestABaselineBreachProposesTheWholePosition`, `TestABreachDisplacesAnOutstandingTakeProfit` 외 10 | —(기존 동작 · RED 대상 아님) | PASS · taken(커버리지) |
| B7 | `if at 1392:9` | `} else if orderable && (snapshot.CancelPendingFirst \|\| isFullExit(proposal)) {` | taken: `TestABaselineBreachProposesTheWholePosition`, `TestABreachDisplacesAnOutstandingTakeProfit` 외 10 | —(기존 동작 · RED 대상 아님) | PASS · taken(커버리지) |
| B8 | `if at 1393:3` | `if m.reJudge && !isProtective(proposal) {` | 시험 없음(본문 미실행) — 조건만 평가: `TestABaselineBreachProposesTheWholePosition`, `TestABreachDisplacesAnOutstandingTakeProfit` | —(기존 동작 · RED 대상 아님) | — |
| B9 | `else at 1415:10` | `} else {` | 시험 없음(본문 미실행) — 조건만 평가: `TestABaselineBreachProposesTheWholePosition`, `TestABreachDisplacesAnOutstandingTakeProfit` | —(기존 동작 · RED 대상 아님) | — |
| B10 | `if at 1417:4` | `if isProtective(proposal) {` | taken: `TestABaselineBreachProposesTheWholePosition`, `TestABreachDisplacesAnOutstandingTakeProfit` 외 10 | —(기존 동작 · RED 대상 아님) | PASS · taken(커버리지) |
| B11 | `if at 1421:4` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestABaselineBreachProposesTheWholePosition`, `TestABreachDisplacesAnOutstandingTakeProfit` | —(기존 동작 · RED 대상 아님) | — |
| B12 | `if at 1424:4` | `if !cleared.cleared {` | taken: `TestABreachDisplacesAnOutstandingTakeProfit`, `TestAnUncancellableEntryWithholdsTheLiquidationAndAlertsPastTheBound` | —(기존 동작 · RED 대상 아님) | PASS · taken(커버리지) |
| B13 | `else at 1431:11` | `} else {` | 시험 없음(본문 미실행) — 조건만 평가: `TestABaselineBreachProposesTheWholePosition`, `TestABreachDisplacesAnOutstandingTakeProfit` | —(기존 동작 · RED 대상 아님) | — |
| B14 | `if at 1439:2` | `if orderable {` | taken: `TestAFailedObservationHoldsTheJudgement`, `TestABaselineBreachProposesTheWholePosition` 외 17 | FAIL(red.txt): `TestA217OpenStateCycleJudgementIsRefusedWhenAReapplyLandsBeforeItIsRecorded` 외 1 | PASS · taken(커버리지) |
| B15 | `if at 1441:3` | `if intentID == "" {` | 시험 없음(본문 미실행) — 조건만 평가: `TestAFailedObservationHoldsTheJudgement`, `TestABaselineBreachProposesTheWholePosition` | —(기존 동작 · RED 대상 아님) | — |
| B16 | `if at 1453:2` | `if err != nil {` | taken: `TestA217OpenStateCycleJudgementIsRefusedWhenAReapplyLandsBeforeItIsRecorded`, `TestA217WorkingSetCycleJudgementIsRefusedWhenAReapplyLandsBeforeItIsRecorded` | FAIL(red.txt): `TestA217OpenStateCycleJudgementIsRefusedWhenAReapplyLandsBeforeItIsRecorded` 외 1 | PASS · taken(커버리지) |
| B17 | `if at 1454:3` | `if errors.Is(err, journal.ErrProposalPending) {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA217OpenStateCycleJudgementIsRefusedWhenAReapplyLandsBeforeItIsRecorded`, `TestA217WorkingSetCycleJudgementIsRefusedWhenAReapplyLandsBeforeItIsRecorded` | —(기존 동작 · RED 대상 아님) | — |
| B18 | `if at 1460:3` | `if errors.Is(err, journal.ErrExitSnapshotQuarantined) {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA217OpenStateCycleJudgementIsRefusedWhenAReapplyLandsBeforeItIsRecorded`, `TestA217WorkingSetCycleJudgementIsRefusedWhenAReapplyLandsBeforeItIsRecorded` | —(기존 동작 · RED 대상 아님) | — |
| B19 | `if at 1473:2` | `if recorded.ArmedProposal == nil \|\| recorded.ArmOutcome != journal.ExitArmArmed {` | taken: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` 외 22 | FAIL(red.txt): `TestA217NextCycleJudgesWithTheReappliedLadder` 외 7 | PASS · taken(커버리지) |
