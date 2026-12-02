# Branch Test Map: `ExitObserver.record`

- Source: `internal/app/engine/exitloop.go` (1337-1478) — 편집 전 판(Go 소스 = base `dace86eac` 와 같은 바이트). AST branches 19.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`, 편집 전 HEAD).
- a217 의 새 시험(design §4 의 1~11)은 3.1 RED 에서 이 표에 더함.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 1340:2` | `if !o.quoteUsable(quote) {` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` | 해당 없음(편집 전) | — |
| B2 | `if at 1361:2` | `if judgement.ObservationSource == "" {` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` | 해당 없음(편집 전) | — |
| B3 | `if at 1362:3` | `if quote.FetchedAt.IsZero() {` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | 해당 없음(편집 전) | — |
| B4 | `else at 1364:10` | `} else {` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | 해당 없음(편집 전) | — |
| B5 | `if at 1385:2` | `if orderable && m.floorExpectedState != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` | 해당 없음(편집 전) | — |
| B6 | `else at 1390:9` | `} else if orderable && (snapshot.CancelPendingFirst \|\| isFullExit(proposal)) {` | taken: `TestABaselineBreachProposesTheWholePosition`, `TestABreachDisplacesAnOutstandingTakeProfit` 외 10 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B7 | `if at 1390:9` | `} else if orderable && (snapshot.CancelPendingFirst \|\| isFullExit(proposal)) {` | taken: `TestABaselineBreachProposesTheWholePosition`, `TestABreachDisplacesAnOutstandingTakeProfit` 외 10 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B8 | `if at 1391:3` | `if m.reJudge && !isProtective(proposal) {` | 시험 없음(본문 미실행) — 조건만 평가: `TestABaselineBreachProposesTheWholePosition`, `TestABreachDisplacesAnOutstandingTakeProfit` | 해당 없음(편집 전) | — |
| B9 | `else at 1413:10` | `} else {` | 시험 없음(본문 미실행) — 조건만 평가: `TestABaselineBreachProposesTheWholePosition`, `TestABreachDisplacesAnOutstandingTakeProfit` | 해당 없음(편집 전) | — |
| B10 | `if at 1415:4` | `if isProtective(proposal) {` | taken: `TestABaselineBreachProposesTheWholePosition`, `TestABreachDisplacesAnOutstandingTakeProfit` 외 10 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B11 | `if at 1419:4` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestABaselineBreachProposesTheWholePosition`, `TestABreachDisplacesAnOutstandingTakeProfit` | 해당 없음(편집 전) | — |
| B12 | `if at 1422:4` | `if !cleared.cleared {` | taken: `TestABreachDisplacesAnOutstandingTakeProfit`, `TestAnUncancellableEntryWithholdsTheLiquidationAndAlertsPastTheBound` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B13 | `else at 1429:11` | `} else {` | 시험 없음(본문 미실행) — 조건만 평가: `TestABaselineBreachProposesTheWholePosition`, `TestABreachDisplacesAnOutstandingTakeProfit` | 해당 없음(편집 전) | — |
| B14 | `if at 1437:2` | `if orderable {` | taken: `TestAFailedObservationHoldsTheJudgement`, `TestABaselineBreachProposesTheWholePosition` 외 15 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B15 | `if at 1439:3` | `if intentID == "" {` | 시험 없음(본문 미실행) — 조건만 평가: `TestAFailedObservationHoldsTheJudgement`, `TestABaselineBreachProposesTheWholePosition` | 해당 없음(편집 전) | — |
| B16 | `if at 1451:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` | 해당 없음(편집 전) | — |
| B17 | `if at 1452:3` | `if errors.Is(err, journal.ErrProposalPending) {` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | 해당 없음(편집 전) | — |
| B18 | `if at 1458:3` | `if errors.Is(err, journal.ErrExitSnapshotQuarantined) {` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | 해당 없음(편집 전) | — |
| B19 | `if at 1471:2` | `if recorded.ArmedProposal == nil \|\| recorded.ArmOutcome != journal.ExitArmArmed {` | taken: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` 외 14 | 해당 없음(편집 전) | PASS · taken(커버리지) |
