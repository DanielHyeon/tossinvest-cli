# Function Logic Map: `ExitObserver.record`

- Source: `internal/app/engine/exitloop.go` (1337-1478)
- Qualified: `ExitObserver.record`
- Revision: `current` — 편집 전 판(Go 소스 = base `dace86eac` 와 같은 바이트), `source_sha256` 0a799bac4f3ba8a8…
- AST evidence: `ast.json` — AST branches 19 · returns 6 · calls 27
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** 판정 스냅숏으로 ExitJudgement 를 만들고(Provenance · LifecycleGeneration) 청소 · 무장 결정 뒤 RecordExitJudgementResult → 무장되면 제출.

**a217 편집 예정(design).** M2: 판정 구조체에 읽은 lifecycle version 을 실음(구조체 리터럴 한 필드). 거부 오류는 기존처럼 B16 으로 cycle.Err(경보 · 래치 없음).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `m.state` | 주기 시작에 읽은 ExitState | workingSet | — |

불변식: 기록이 제출보다 먼저(크래시 계약). 기록 실패면 제출 없음.

## Branches and early returns

Exact AST return positions: 1341:3, 1420:5, 1456:4, 1469:3, 1472:3, 1476:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 1340:2` | `if !o.quoteUsable(quote) {` | 원문 참조(편집 전) | return(L1341) | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` |
| B2 | `if at 1361:2` | `if judgement.ObservationSource == "" {` | 원문 참조(편집 전) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` |
| B3 | `if at 1362:3` | `if quote.FetchedAt.IsZero() {` | 원문 참조(편집 전) | — | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B4 | `else at 1364:10` | `} else {` | 원문 참조(편집 전) | — | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B5 | `if at 1385:2` | `if orderable && m.floorExpectedState != nil {` | 원문 참조(편집 전) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` |
| B6 | `else at 1390:9` | `} else if orderable && (snapshot.CancelPendingFirst \|\| isFullExit(proposal)) {` | 원문 참조(편집 전) | — | taken: `TestABaselineBreachProposesTheWholePosition`, `TestABreachDisplacesAnOutstandingTakeProfit` 외 10 |
| B7 | `if at 1390:9` | `} else if orderable && (snapshot.CancelPendingFirst \|\| isFullExit(proposal)) {` | 원문 참조(편집 전) | — | taken: `TestABaselineBreachProposesTheWholePosition`, `TestABreachDisplacesAnOutstandingTakeProfit` 외 10 |
| B8 | `if at 1391:3` | `if m.reJudge && !isProtective(proposal) {` | 원문 참조(편집 전) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestABaselineBreachProposesTheWholePosition`, `TestABreachDisplacesAnOutstandingTakeProfit` |
| B9 | `else at 1413:10` | `} else {` | 원문 참조(편집 전) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestABaselineBreachProposesTheWholePosition`, `TestABreachDisplacesAnOutstandingTakeProfit` |
| B10 | `if at 1415:4` | `if isProtective(proposal) {` | 원문 참조(편집 전) | — | taken: `TestABaselineBreachProposesTheWholePosition`, `TestABreachDisplacesAnOutstandingTakeProfit` 외 10 |
| B11 | `if at 1419:4` | `if err != nil {` | 원문 참조(편집 전) | return(L1420) | 시험 없음(본문 미실행) — 조건만 평가: `TestABaselineBreachProposesTheWholePosition`, `TestABreachDisplacesAnOutstandingTakeProfit` |
| B12 | `if at 1422:4` | `if !cleared.cleared {` | 원문 참조(편집 전) | — | taken: `TestABreachDisplacesAnOutstandingTakeProfit`, `TestAnUncancellableEntryWithholdsTheLiquidationAndAlertsPastTheBound` |
| B13 | `else at 1429:11` | `} else {` | 원문 참조(편집 전) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestABaselineBreachProposesTheWholePosition`, `TestABreachDisplacesAnOutstandingTakeProfit` |
| B14 | `if at 1437:2` | `if orderable {` | 원문 참조(편집 전) | — | taken: `TestAFailedObservationHoldsTheJudgement`, `TestABaselineBreachProposesTheWholePosition` 외 15 |
| B15 | `if at 1439:3` | `if intentID == "" {` | 원문 참조(편집 전) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestAFailedObservationHoldsTheJudgement`, `TestABaselineBreachProposesTheWholePosition` |
| B16 | `if at 1451:2` | `if err != nil {` | 원문 참조(편집 전) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` |
| B17 | `if at 1452:3` | `if errors.Is(err, journal.ErrProposalPending) {` | 원문 참조(편집 전) | return(L1456) | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B18 | `if at 1458:3` | `if errors.Is(err, journal.ErrExitSnapshotQuarantined) {` | 원문 참조(편집 전) | return(L1469) | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B19 | `if at 1471:2` | `if recorded.ArmedProposal == nil \|\| recorded.ArmOutcome != journal.ExitArmArmed {` | 원문 참조(편집 전) | return(L1472) | taken: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` 외 14 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `o.quoteUsable` | 기계 열거(pre-edit) | 원문 L1340 참조 | AST L1340 |
| `snapshot.ExecutableProposal` | 기계 열거(pre-edit) | 원문 L1343 참조 | AST L1343 |
| `proposal.Zero` | 기계 열거(pre-edit) | 원문 L1345 참조 | AST L1345 |
| `reJudgingVersion` | 기계 열거(pre-edit) | 원문 L1350 참조 | AST L1350 |
| `string` | 기계 열거(pre-edit) | 원문 L1354 참조 | AST L1354 |
| `quote.FetchedAt.IsZero` | 기계 열거(pre-edit) | 원문 L1362 참조 | AST L1362 |
| `strconv.FormatUint` | 기계 열거(pre-edit) | 원문 L1363 참조 | AST L1363 |
| `isFullExit` | 기계 열거(pre-edit) | 원문 L1390 참조 | AST L1390 |
| `isProtective` | 기계 열거(pre-edit) | 원문 L1391 참조 | AST L1391 |
| `accountbudget.WithPriority` | 기계 열거(pre-edit) | 원문 L1414 참조 | AST L1414 |
| `o.clearTheSymbol` | 기계 열거(pre-edit) | 원문 L1418 참조 | AST L1418 |
| `o.noteDelay` | 기계 열거(pre-edit) | 원문 L1425 참조 | AST L1425 |
| `cleared.why` | 기계 열거(pre-edit) | 원문 L1425 참조 | AST L1425 |
| `o.noteClearFailure` | 기계 열거(pre-edit) | 원문 L1426 참조 | AST L1426 |
| `o.clearDelay` | 기계 열거(pre-edit) | 원문 L1430 참조 | AST L1430 |
| `o.endClearStreak` | 기계 열거(pre-edit) | 원문 L1431 참조 | AST L1431 |
| `exitIntentID` | 기계 열거(pre-edit) | 원문 L1438 참조 | AST L1438 |
| `o.opts.NewID` | 기계 열거(pre-edit) | 원문 L1440 참조 | AST L1440 |
| `o.opts.Journal.RecordExitJudgementResult` | 기계 열거(pre-edit) | 원문 L1450 참조 | AST L1450 |
| `errors.Is` | 기계 열거(pre-edit) | 원문 L1452 참조 | AST L1452 |
| `o.announceQuarantineFromLedger` | 기계 열거(pre-edit) | 원문 L1467 참조 | AST L1467 |
| `fmt.Errorf` | 기계 열거(pre-edit) | 원문 L1469 참조 | AST L1469 |
| `o.submit` | 기계 열거(pre-edit) | 원문 L1476 참조 | AST L1476 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a217 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: judgement 리터럴의 필드 하나.
- High-risk impact: yes(손절 판정 기록 · 제출).
