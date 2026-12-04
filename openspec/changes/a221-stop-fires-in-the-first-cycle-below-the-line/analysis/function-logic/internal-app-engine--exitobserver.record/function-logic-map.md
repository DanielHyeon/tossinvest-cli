# Function Logic Map: `ExitObserver.record`

- Source: `internal/app/engine/exitloop.go` (1375-1518)
- Qualified: `ExitObserver.record`
- Revision: `current` — 편집 전 판(Go 소스 = base `412636f8d` 와 같은 바이트), `source_sha256` 4d7dd7832ada25a3…
- AST evidence: `ast.json` — AST branches 19 · returns 6 · calls 27
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** 판정 기록 + 무장 시 제출: 임대(B1) → 관측 출처(B2~B4) → 무장 억제 갈래: a150 울타리(B5) / 치우기 필요(B6 · B7 orderable && (CancelPendingFirst || 전량 청산)) 안에서 재판정 익절 보류(B8) 또는 clearTheSymbol(B9 · B10 우선순위 · B11 오류) — 치움 아님(B12 → noteDelay · noteClearFailure · orderable=false · working_order_not_cleared) / 치움(B13 → clearDelay · endClearStreak) → 발의(B14 · B15) → RecordExitJudgementResult(B16~B18 오류 갈래) → 무장 아님이면 return(B19) → submit.

**a221 편집 예정(design · edit-surface).** D2 · D4: B12(치움 아님) 갈래에서 clearTheSymbol 이 「이 주기 매도 취소만이 원인이고 원장 재확인이 치움을 확인함」 을 알리면 그 판정은 무장 · 제출하지 않고(후보 A 기각) 호출자에게 같은 주기 재판정을 요청함. 첫 판정은 HEAD 보류 갈래 그대로 기록 · 커밋(design D2 · D4 확정, 격리 재판정 포지션이면 같은 tx 의 격리 해제 포함)한 뒤에만 재판정 표시(cycle 의 비공개 필드 — cycle.Err 로 새지 않음, r1 P3-3). 재판정 판(managed 표지)에서는 표시하지 않음. 나머지 갈래 무편집. A163 렌더 핀 대상 함수(a163_judgement_pin_test.go L58).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `m`(managed) | workingSet 이 만든 포지션 · 상태 · 정책 신원 · floorExpectedState · reJudge | 원장 읽기(workingSet) | — |
| `snapshot` | 평가기 출력 line | EvaluateRatchet/LadderSnapshot | — |
| `quote` | observedQuote | observe | B1 임대 만료 → nil |
| `cleared`(clearTheSymbol) | clearResult{cleared, countable, awaitingClose} | 원장 + 취소 전송 | B11 오류 → return err |

불변식: 치움은 무장 앞(L1409-1424 주석). 치우지 못한 충돌 위에는 무장 · 제출 없음(a094). 재판정(격리 재판정 m.reJudge)은 보호 청산을 보류하지 않음(B8 — isProtective 제외). 발의 무장 · 제출은 RecordExitJudgementResult 커밋 뒤.

## Branches and early returns

Exact AST return positions: 1379:3, 1460:5, 1496:4, 1509:3, 1512:3, 1516:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 1378:2` | `if !o.quoteUsable(quote) {` | 원문 참조(편집 전) | return(L1379) | 시험 없음(본문 미실행) — 조건만 평가: `TestRunReportsAFailedCycle`, `TestRunSaysNothingAboutASuccessfulCycle` |
| B2 | `if at 1401:2` | `if judgement.ObservationSource == "" {` | 원문 참조(편집 전) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestRunReportsAFailedCycle`, `TestRunSaysNothingAboutASuccessfulCycle` |
| B3 | `if at 1402:3` | `if quote.FetchedAt.IsZero() {` | 원문 참조(편집 전) | — | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B4 | `else at 1404:10` | `} else {` | 원문 참조(편집 전) | — | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B5 | `if at 1425:2` | `if orderable && m.floorExpectedState != nil {` | 원문 참조(편집 전) | — | taken: `TestA150MismatchedStopCannotWeakenAdmittedProtection`, `TestA150RaisedFloorPersistsAcrossRestartAndPendingSell` 외 7 |
| B6 | `else at 1430:9` | `} else if orderable && (snapshot.CancelPendingFirst \|\| isFullExit(proposal)) {` | 원문 참조(편집 전) | — | taken: `TestAReJudgementDoesNotCancelAWorkingOrderBeforeItIsAllowedTo`, `TestAReJudgementNeverWithholdsAStop` 외 143 |
| B7 | `if at 1430:9` | `} else if orderable && (snapshot.CancelPendingFirst \|\| isFullExit(proposal)) {` | 원문 참조(편집 전) | — | taken: `TestAReJudgementDoesNotCancelAWorkingOrderBeforeItIsAllowedTo`, `TestAReJudgementNeverWithholdsAStop` 외 143 |
| B8 | `if at 1431:3` | `if m.reJudge && !isProtective(proposal) {` | 원문 참조(편집 전) | — | taken: `TestAReJudgementDoesNotCancelAWorkingOrderBeforeItIsAllowedTo`, `TestASuppressedReJudgeArmingIsNotedAsADelay` |
| B9 | `else at 1453:10` | `} else {` | 원문 참조(편집 전) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestAReJudgementNeverWithholdsAStop`, `TestA087EligibleLowerLimitReachesPlaceIntentAsLimit` |
| B10 | `if at 1455:4` | `if isProtective(proposal) {` | 원문 참조(편집 전) | — | taken: `TestAReJudgementNeverWithholdsAStop`, `TestA087EligibleLowerLimitReachesPlaceIntentAsLimit` 외 140 |
| B11 | `if at 1459:4` | `if err != nil {` | 원문 참조(편집 전) | return(L1460) | taken: `TestA094AListReadFailureIsAnErrorAsBefore` |
| B12 | `if at 1462:4` | `if !cleared.cleared {` | 원문 참조(편집 전) | — | taken: `TestA094ACancelledSellStillHoldsTheStopAfterTheProposalIsReleased`, `TestA094ABlockedSenderDoesNotHoldAnotherStop` 외 40 |
| B13 | `else at 1469:11` | `} else {` | 원문 참조(편집 전) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestAReJudgementNeverWithholdsAStop`, `TestA087EligibleLowerLimitReachesPlaceIntentAsLimit` |
| B14 | `if at 1477:2` | `if orderable {` | 원문 참조(편집 전) | — | taken: `TestRunReportsAFailedCycle`, `TestAFailedCycleAloneRaisesNoAlert` 외 145 |
| B15 | `if at 1479:3` | `if intentID == "" {` | 원문 참조(편집 전) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestRunReportsAFailedCycle`, `TestAFailedCycleAloneRaisesNoAlert` |
| B16 | `if at 1491:2` | `if err != nil {` | 원문 참조(편집 전) | — | taken: `TestRunReportsAFailedCycle`, `TestAFailedCycleAloneRaisesNoAlert` 외 13 |
| B17 | `if at 1492:3` | `if errors.Is(err, journal.ErrProposalPending) {` | 원문 참조(편집 전) | return(L1496) | taken: `TestA198AnArmedSellIsCancelledOnceAndTheStopWaitsForItsClosingRecord`, `TestA198ARefusedCancelIsLoggedOnceWithoutAccountQuantityPriceOrDetail` 외 2 |
| B18 | `if at 1498:3` | `if errors.Is(err, journal.ErrExitSnapshotQuarantined) {` | 원문 참조(편집 전) | return(L1509) | taken: `TestRunReportsAFailedCycle`, `TestAFailedCycleAloneRaisesNoAlert` 외 4 |
| B19 | `if at 1511:2` | `if recorded.ArmedProposal == nil \|\| recorded.ArmOutcome != journal.ExitArmArmed {` | 원문 참조(편집 전) | return(L1512) | taken: `TestRunReportsAFailedCycle`, `TestRunSaysNothingAboutASuccessfulCycle` 외 192 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `o.quoteUsable` | 기계 열거(pre-edit) | 원문 L1378 참조 | AST L1378 |
| `snapshot.ExecutableProposal` | 기계 열거(pre-edit) | 원문 L1381 참조 | AST L1381 |
| `proposal.Zero` | 기계 열거(pre-edit) | 원문 L1383 참조 | AST L1383 |
| `reJudgingVersion` | 기계 열거(pre-edit) | 원문 L1388 참조 | AST L1388 |
| `string` | 기계 열거(pre-edit) | 원문 L1394 참조 | AST L1394 |
| `quote.FetchedAt.IsZero` | 기계 열거(pre-edit) | 원문 L1402 참조 | AST L1402 |
| `strconv.FormatUint` | 기계 열거(pre-edit) | 원문 L1403 참조 | AST L1403 |
| `isFullExit` | 기계 열거(pre-edit) | 원문 L1430 참조 | AST L1430 |
| `isProtective` | 기계 열거(pre-edit) | 원문 L1431 참조 | AST L1431 |
| `accountbudget.WithPriority` | 기계 열거(pre-edit) | 원문 L1454 참조 | AST L1454 |
| `o.clearTheSymbol` | 기계 열거(pre-edit) | 원문 L1458 참조 | AST L1458 |
| `o.noteDelay` | 기계 열거(pre-edit) | 원문 L1465 참조 | AST L1465 |
| `cleared.why` | 기계 열거(pre-edit) | 원문 L1465 참조 | AST L1465 |
| `o.noteClearFailure` | 기계 열거(pre-edit) | 원문 L1466 참조 | AST L1466 |
| `o.clearDelay` | 기계 열거(pre-edit) | 원문 L1470 참조 | AST L1470 |
| `o.endClearStreak` | 기계 열거(pre-edit) | 원문 L1471 참조 | AST L1471 |
| `exitIntentID` | 기계 열거(pre-edit) | 원문 L1478 참조 | AST L1478 |
| `o.opts.NewID` | 기계 열거(pre-edit) | 원문 L1480 참조 | AST L1480 |
| `o.opts.Journal.RecordExitJudgementResult` | 기계 열거(pre-edit) | 원문 L1490 참조 | AST L1490 |
| `errors.Is` | 기계 열거(pre-edit) | 원문 L1492 참조 | AST L1492 |
| `o.announceQuarantineFromLedger` | 기계 열거(pre-edit) | 원문 L1507 참조 | AST L1507 |
| `fmt.Errorf` | 기계 열거(pre-edit) | 원문 L1509 참조 | AST L1509 |
| `o.submit` | 기계 열거(pre-edit) | 원문 L1516 참조 | AST L1516 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a221 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: B12 갈래 안(치움 아님 처리)만.
- High-risk impact: yes(손절 무장 · 제출).
