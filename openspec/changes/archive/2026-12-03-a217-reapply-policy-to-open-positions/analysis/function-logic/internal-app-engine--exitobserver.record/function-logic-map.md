# Function Logic Map: `ExitObserver.record`

- Source: `internal/app/engine/exitloop.go` (1337-1480)
- Qualified: `ExitObserver.record`
- Revision: `current` — 편집 후 판(a217 GREEN, HEAD `2608df408` + 작업 트리), `source_sha256` e130c6d92e115669…
- AST evidence: `ast.json` — AST branches 19 · returns 6 · calls 27
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.

**역할.** 판정 스냅숏으로 ExitJudgement 를 만들고(Provenance · LifecycleGeneration) 청소 · 무장 결정 뒤 RecordExitJudgementResult → 무장되면 제출.

**a217 편집(반영 — design 근거).** ExitJudgement 리터럴에 `LifecycleVersion: &m.state.LifecycleVersion` 한 필드(늘 non-nil).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `m.state` | 주기 시작에 읽은 ExitState | workingSet | — |

불변식: 기록이 제출보다 먼저(크래시 계약). 기록 실패면 제출 없음.

## Branches and early returns

Exact AST return positions: 1341:3, 1422:5, 1458:4, 1471:3, 1474:3, 1478:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 1340:2` | `if !o.quoteUsable(quote) {` | 원문 참조(편집 후) | return(L1341) | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` |
| B2 | `if at 1363:2` | `if judgement.ObservationSource == "" {` | 원문 참조(편집 후) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` |
| B3 | `if at 1364:3` | `if quote.FetchedAt.IsZero() {` | 원문 참조(편집 후) | — | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B4 | `else at 1366:10` | `} else {` | 원문 참조(편집 후) | — | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B5 | `if at 1387:2` | `if orderable && m.floorExpectedState != nil {` | 원문 참조(편집 후) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` |
| B6 | `else at 1392:9` | `} else if orderable && (snapshot.CancelPendingFirst \|\| isFullExit(proposal)) {` | 원문 참조(편집 후) | — | taken: `TestABaselineBreachProposesTheWholePosition`, `TestABreachDisplacesAnOutstandingTakeProfit` 외 10 |
| B7 | `if at 1392:9` | `} else if orderable && (snapshot.CancelPendingFirst \|\| isFullExit(proposal)) {` | 원문 참조(편집 후) | — | taken: `TestABaselineBreachProposesTheWholePosition`, `TestABreachDisplacesAnOutstandingTakeProfit` 외 10 |
| B8 | `if at 1393:3` | `if m.reJudge && !isProtective(proposal) {` | 원문 참조(편집 후) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestABaselineBreachProposesTheWholePosition`, `TestABreachDisplacesAnOutstandingTakeProfit` |
| B9 | `else at 1415:10` | `} else {` | 원문 참조(편집 후) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestABaselineBreachProposesTheWholePosition`, `TestABreachDisplacesAnOutstandingTakeProfit` |
| B10 | `if at 1417:4` | `if isProtective(proposal) {` | 원문 참조(편집 후) | — | taken: `TestABaselineBreachProposesTheWholePosition`, `TestABreachDisplacesAnOutstandingTakeProfit` 외 10 |
| B11 | `if at 1421:4` | `if err != nil {` | 원문 참조(편집 후) | return(L1422) | 시험 없음(본문 미실행) — 조건만 평가: `TestABaselineBreachProposesTheWholePosition`, `TestABreachDisplacesAnOutstandingTakeProfit` |
| B12 | `if at 1424:4` | `if !cleared.cleared {` | 원문 참조(편집 후) | — | taken: `TestABreachDisplacesAnOutstandingTakeProfit`, `TestAnUncancellableEntryWithholdsTheLiquidationAndAlertsPastTheBound` |
| B13 | `else at 1431:11` | `} else {` | 원문 참조(편집 후) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestABaselineBreachProposesTheWholePosition`, `TestABreachDisplacesAnOutstandingTakeProfit` |
| B14 | `if at 1439:2` | `if orderable {` | 원문 참조(편집 후) | — | taken: `TestAFailedObservationHoldsTheJudgement`, `TestABaselineBreachProposesTheWholePosition` 외 17 |
| B15 | `if at 1441:3` | `if intentID == "" {` | 원문 참조(편집 후) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestAFailedObservationHoldsTheJudgement`, `TestABaselineBreachProposesTheWholePosition` |
| B16 | `if at 1453:2` | `if err != nil {` | 원문 참조(편집 후) | — | taken: `TestA217OpenStateCycleJudgementIsRefusedWhenAReapplyLandsBeforeItIsRecorded`, `TestA217WorkingSetCycleJudgementIsRefusedWhenAReapplyLandsBeforeItIsRecorded` |
| B17 | `if at 1454:3` | `if errors.Is(err, journal.ErrProposalPending) {` | 원문 참조(편집 후) | return(L1458) | 시험 없음(본문 미실행) — 조건만 평가: `TestA217OpenStateCycleJudgementIsRefusedWhenAReapplyLandsBeforeItIsRecorded`, `TestA217WorkingSetCycleJudgementIsRefusedWhenAReapplyLandsBeforeItIsRecorded` |
| B18 | `if at 1460:3` | `if errors.Is(err, journal.ErrExitSnapshotQuarantined) {` | 원문 참조(편집 후) | return(L1471) | 시험 없음(본문 미실행) — 조건만 평가: `TestA217OpenStateCycleJudgementIsRefusedWhenAReapplyLandsBeforeItIsRecorded`, `TestA217WorkingSetCycleJudgementIsRefusedWhenAReapplyLandsBeforeItIsRecorded` |
| B19 | `if at 1473:2` | `if recorded.ArmedProposal == nil \|\| recorded.ArmOutcome != journal.ExitArmArmed {` | 원문 참조(편집 후) | return(L1474) | taken: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` 외 22 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `o.quoteUsable` | 기계 열거(post-edit) | 원문 L1340 참조 | AST L1340 |
| `snapshot.ExecutableProposal` | 기계 열거(post-edit) | 원문 L1343 참조 | AST L1343 |
| `proposal.Zero` | 기계 열거(post-edit) | 원문 L1345 참조 | AST L1345 |
| `reJudgingVersion` | 기계 열거(post-edit) | 원문 L1350 참조 | AST L1350 |
| `string` | 기계 열거(post-edit) | 원문 L1356 참조 | AST L1356 |
| `quote.FetchedAt.IsZero` | 기계 열거(post-edit) | 원문 L1364 참조 | AST L1364 |
| `strconv.FormatUint` | 기계 열거(post-edit) | 원문 L1365 참조 | AST L1365 |
| `isFullExit` | 기계 열거(post-edit) | 원문 L1392 참조 | AST L1392 |
| `isProtective` | 기계 열거(post-edit) | 원문 L1393 참조 | AST L1393 |
| `accountbudget.WithPriority` | 기계 열거(post-edit) | 원문 L1416 참조 | AST L1416 |
| `o.clearTheSymbol` | 기계 열거(post-edit) | 원문 L1420 참조 | AST L1420 |
| `o.noteDelay` | 기계 열거(post-edit) | 원문 L1427 참조 | AST L1427 |
| `cleared.why` | 기계 열거(post-edit) | 원문 L1427 참조 | AST L1427 |
| `o.noteClearFailure` | 기계 열거(post-edit) | 원문 L1428 참조 | AST L1428 |
| `o.clearDelay` | 기계 열거(post-edit) | 원문 L1432 참조 | AST L1432 |
| `o.endClearStreak` | 기계 열거(post-edit) | 원문 L1433 참조 | AST L1433 |
| `exitIntentID` | 기계 열거(post-edit) | 원문 L1440 참조 | AST L1440 |
| `o.opts.NewID` | 기계 열거(post-edit) | 원문 L1442 참조 | AST L1442 |
| `o.opts.Journal.RecordExitJudgementResult` | 기계 열거(post-edit) | 원문 L1452 참조 | AST L1452 |
| `errors.Is` | 기계 열거(post-edit) | 원문 L1454 참조 | AST L1454 |
| `o.announceQuarantineFromLedger` | 기계 열거(post-edit) | 원문 L1469 참조 | AST L1469 |
| `fmt.Errorf` | 기계 열거(post-edit) | 원문 L1471 참조 | AST L1471 |
| `o.submit` | 기계 열거(post-edit) | 원문 L1478 참조 | AST L1478 |

## State mutations and fallbacks

- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문 · 호출 표와 소스의 a217 한글 주석이 정본. 편집 전 판은 git 이력(커밋 43ecf88c3).

## Safety conclusion

- Safe edit boundary: judgement 리터럴의 필드 하나.
- High-risk impact: yes(손절 판정 기록 · 제출).
