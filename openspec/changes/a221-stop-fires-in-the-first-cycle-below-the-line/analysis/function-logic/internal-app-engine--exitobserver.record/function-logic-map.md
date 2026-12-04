# Function Logic Map: `ExitObserver.record`

- Source: `internal/app/engine/exitloop.go` (1376-1528)
- Qualified: `ExitObserver.record`
- Revision: `current` — 편집 뒤 판(a221 3.3 작업 트리 — GREEN ed3696411 + 계약 시험 갱신), `source_sha256` 773dd80d289c48cd…
- AST evidence: `ast.json` — AST branches 21 · returns 6 · calls 28
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** 판정 기록 + 무장 시 제출: 임대(B1) → 관측 출처(B2~B4) → 무장 억제 갈래: a150 울타리(B5) / 치우기 필요(B6 · B7 orderable && (CancelPendingFirst || 전량 청산)) 안에서 재판정 익절 보류(B8) 또는 clearTheSymbol(B9 · B10 우선순위 · B11 오류) — 치움 아님(B12 → noteDelay · noteClearFailure · orderable=false · working_order_not_cleared) / 치움(B13 → clearDelay · endClearStreak) → 발의(B14 · B15) → RecordExitJudgementResult(B16~B18 오류 갈래) → 무장 아님이면 return(B19) → submit.

**a221 편집(실제 — GREEN · 3.3 diff).** D2 · D2d: `afterClear := false` 선언, B12(치움 아님) 갈래에서 noteClearFailure 를 `if !o.judgingAfterClear` 로 감싸고 `afterClear = cleared.closedOnReread`, RecordExitJudgementResult 성공 뒤 `if afterClear { o.markAfterClear(...) }`(보류 행 커밋 뒤에만 표시). 나머지 갈래 무편집. A163 렌더 핀 갱신(analysis/render-hash/record-diff.txt).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `m`(managed) | workingSet 이 만든 포지션 · 상태 · 정책 신원 · floorExpectedState · reJudge | 원장 읽기(workingSet) | — |
| `snapshot` | 평가기 출력 line | EvaluateRatchet/LadderSnapshot | — |
| `quote` | observedQuote | observe | B1 임대 만료 → nil |
| `cleared`(clearTheSymbol) | clearResult{cleared, countable, awaitingClose} | 원장 + 취소 전송 | B11 오류 → return err |

불변식: 치움은 무장 앞(L1409-1424 주석). 치우지 못한 충돌 위에는 무장 · 제출 없음(a094). 재판정(격리 재판정 m.reJudge)은 보호 청산을 보류하지 않음(B8 — isProtective 제외). 발의 무장 · 제출은 RecordExitJudgementResult 커밋 뒤.

## Branches and early returns

Exact AST return positions: 1380:3, 1462:5, 1502:4, 1515:3, 1522:3, 1526:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 1379:2` | `if !o.quoteUsable(quote) {` | 원문 참조 | return(L1380) | 시험 없음(본문 미실행) — 조건만 평가: `TestRunReportsAFailedCycle`, `TestRunSaysNothingAboutASuccessfulCycle` |
| B2 | `if at 1402:2` | `if judgement.ObservationSource == "" {` | 원문 참조 | — | 시험 없음(본문 미실행) — 조건만 평가: `TestRunReportsAFailedCycle`, `TestRunSaysNothingAboutASuccessfulCycle` |
| B3 | `if at 1403:3` | `if quote.FetchedAt.IsZero() {` | 원문 참조 | — | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B4 | `else at 1405:10` | `} else {` | 원문 참조 | — | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B5 | `if at 1427:2` | `if orderable && m.floorExpectedState != nil {` | 원문 참조 | — | taken: `TestA150MismatchedStopCannotWeakenAdmittedProtection`, `TestA150RaisedFloorPersistsAcrossRestartAndPendingSell` 외 7 |
| B6 | `else at 1432:9` | `} else if orderable && (snapshot.CancelPendingFirst \|\| isFullExit(proposal)) {` | 원문 참조 | — | taken: `TestAReJudgementDoesNotCancelAWorkingOrderBeforeItIsAllowedTo`, `TestAReJudgementNeverWithholdsAStop` 외 158 |
| B7 | `if at 1432:9` | `} else if orderable && (snapshot.CancelPendingFirst \|\| isFullExit(proposal)) {` | 원문 참조 | — | taken: `TestAReJudgementDoesNotCancelAWorkingOrderBeforeItIsAllowedTo`, `TestAReJudgementNeverWithholdsAStop` 외 158 |
| B8 | `if at 1433:3` | `if m.reJudge && !isProtective(proposal) {` | 원문 참조 | — | taken: `TestAReJudgementDoesNotCancelAWorkingOrderBeforeItIsAllowedTo`, `TestASuppressedReJudgeArmingIsNotedAsADelay` |
| B9 | `else at 1455:10` | `} else {` | 원문 참조 | — | 시험 없음(본문 미실행) — 조건만 평가: `TestAReJudgementNeverWithholdsAStop`, `TestA087EligibleLowerLimitReachesPlaceIntentAsLimit` |
| B10 | `if at 1457:4` | `if isProtective(proposal) {` | 원문 참조 | — | taken: `TestAReJudgementNeverWithholdsAStop`, `TestA087EligibleLowerLimitReachesPlaceIntentAsLimit` 외 155 |
| B11 | `if at 1461:4` | `if err != nil {` | 원문 참조 | return(L1462) | taken: `TestA094AListReadFailureIsAnErrorAsBefore` |
| B12 | `if at 1464:4` | `if !cleared.cleared {` | 원문 참조 | — | taken: `TestA094ACancelledSellStillHoldsTheStopAfterTheProposalIsReleased`, `TestA094ABlockedSenderDoesNotHoldAnotherStop` 외 53 |
| B13 | `else at 1475:11` | `} else {` | 원문 참조 | — | 시험 없음(본문 미실행) — 조건만 평가: `TestAReJudgementNeverWithholdsAStop`, `TestA087EligibleLowerLimitReachesPlaceIntentAsLimit` |
| B14 | `if at 1469:5` | `if !o.judgingAfterClear {` | 원문 참조 | — | taken: `TestA094ACancelledSellStillHoldsTheStopAfterTheProposalIsReleased`, `TestA094ABlockedSenderDoesNotHoldAnotherStop` 외 53 |
| B15 | `if at 1483:2` | `if orderable {` | 원문 참조 | — | taken: `TestRunReportsAFailedCycle`, `TestAFailedCycleAloneRaisesNoAlert` 외 160 |
| B16 | `if at 1485:3` | `if intentID == "" {` | 원문 참조 | — | 시험 없음(본문 미실행) — 조건만 평가: `TestRunReportsAFailedCycle`, `TestAFailedCycleAloneRaisesNoAlert` |
| B17 | `if at 1497:2` | `if err != nil {` | 원문 참조 | — | taken: `TestRunReportsAFailedCycle`, `TestAFailedCycleAloneRaisesNoAlert` 외 13 |
| B18 | `if at 1498:3` | `if errors.Is(err, journal.ErrProposalPending) {` | 원문 참조 | return(L1502) | taken: `TestA198AnArmedSellIsCancelledOnceAndTheStopWaitsForItsClosingRecord`, `TestA198ARefusedCancelIsLoggedOnceWithoutAccountQuantityPriceOrDetail` 외 2 |
| B19 | `if at 1504:3` | `if errors.Is(err, journal.ErrExitSnapshotQuarantined) {` | 원문 참조 | return(L1515) | taken: `TestRunReportsAFailedCycle`, `TestAFailedCycleAloneRaisesNoAlert` 외 4 |
| B20 | `if at 1517:2` | `if afterClear {` | 원문 참조 | — | taken: `TestA218OffJudgementsMatchTheHeadGolden`, `TestA221TheStopFiresInTheCycleTheTakeProfitIsCancelled` 외 10 |
| B21 | `if at 1521:2` | `if recorded.ArmedProposal == nil \|\| recorded.ArmOutcome != journal.ExitArmArmed {` | 원문 참조 | return(L1522) | taken: `TestRunReportsAFailedCycle`, `TestRunSaysNothingAboutASuccessfulCycle` 외 207 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `o.quoteUsable` | 기계 열거(post-edit) | 원문 L1379 참조 | AST L1379 |
| `snapshot.ExecutableProposal` | 기계 열거(post-edit) | 원문 L1382 참조 | AST L1382 |
| `proposal.Zero` | 기계 열거(post-edit) | 원문 L1384 참조 | AST L1384 |
| `reJudgingVersion` | 기계 열거(post-edit) | 원문 L1389 참조 | AST L1389 |
| `string` | 기계 열거(post-edit) | 원문 L1395 참조 | AST L1395 |
| `quote.FetchedAt.IsZero` | 기계 열거(post-edit) | 원문 L1403 참조 | AST L1403 |
| `strconv.FormatUint` | 기계 열거(post-edit) | 원문 L1404 참조 | AST L1404 |
| `isFullExit` | 기계 열거(post-edit) | 원문 L1432 참조 | AST L1432 |
| `isProtective` | 기계 열거(post-edit) | 원문 L1433 참조 | AST L1433 |
| `accountbudget.WithPriority` | 기계 열거(post-edit) | 원문 L1456 참조 | AST L1456 |
| `o.clearTheSymbol` | 기계 열거(post-edit) | 원문 L1460 참조 | AST L1460 |
| `o.noteDelay` | 기계 열거(post-edit) | 원문 L1467 참조 | AST L1467 |
| `cleared.why` | 기계 열거(post-edit) | 원문 L1467 참조 | AST L1467 |
| `o.noteClearFailure` | 기계 열거(post-edit) | 원문 L1470 참조 | AST L1470 |
| `o.clearDelay` | 기계 열거(post-edit) | 원문 L1476 참조 | AST L1476 |
| `o.endClearStreak` | 기계 열거(post-edit) | 원문 L1477 참조 | AST L1477 |
| `exitIntentID` | 기계 열거(post-edit) | 원문 L1484 참조 | AST L1484 |
| `o.opts.NewID` | 기계 열거(post-edit) | 원문 L1486 참조 | AST L1486 |
| `o.opts.Journal.RecordExitJudgementResult` | 기계 열거(post-edit) | 원문 L1496 참조 | AST L1496 |
| `errors.Is` | 기계 열거(post-edit) | 원문 L1498 참조 | AST L1498 |
| `o.announceQuarantineFromLedger` | 기계 열거(post-edit) | 원문 L1513 참조 | AST L1513 |
| `fmt.Errorf` | 기계 열거(post-edit) | 원문 L1515 참조 | AST L1515 |
| `o.markAfterClear` | 기계 열거(post-edit) | 원문 L1519 참조 | AST L1519 |
| `o.submit` | 기계 열거(post-edit) | 원문 L1526 참조 | AST L1526 |

## State mutations and fallbacks

- 이 번들은 편집 뒤 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a221 이 더한 것은 위 「a221 편집(실제)」 문단.

## Safety conclusion

- Safe edit boundary: B12 갈래 안(치움 아님 처리)만.
- High-risk impact: yes(손절 무장 · 제출).
