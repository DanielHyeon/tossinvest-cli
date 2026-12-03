# Function Logic Map: `ExitObserver.ObserveOnce`

- Source: `internal/app/engine/exitloop.go` (511-585)
- Qualified: `ExitObserver.ObserveOnce`
- Revision: `current` — 편집 후 판(a218 GREEN, HEAD `5f7fc848a` + 작업 트리), `source_sha256` b3a010efb14a844d…
- AST evidence: `ast.json` — AST branches 8 · returns 5 · calls 25
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.

**역할.** 청산 주기 하나: SLO 양보 → workingSet → 일괄 시세 → 포지션별 judge → reportSourceAge → settleUnobserved.

**a218 편집(반영 — design 근거).** D5: settleUnobserved 뒤 · return 앞에 `o.recordGivebackMarks(ctx, states, quotes, observation.at)` 한 줄(a218_giveback.go — 토글 · 핸들 판단 · recover · 실패 로그 · 커밋 뒤 메모리 갱신은 그 함수 안, 전용 핸들 busy 50 ms). 자리는 구조 시험 TestA218GivebackRecordingRunsAfterTheCycleSettles 가 고정.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `states` | workingSet 결과 | journal | B2 → cycle.Err |
| `quotes` | symbol → observedQuote | o.observe | B4 → checkOutage |

불변식: 판정 · 제출이 모든 보고 · 기록보다 먼저, 기록 실패가 판정을 막지 않음.

## Branches and early returns

Exact AST return positions: 525:3, 531:3, 543:3, 549:3, 584:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 519:2` | `if o.opts.SLO != nil && o.opts.SLO.FillDetectionBehind() {` | 원문 참조(편집 후) | return(L525) | taken: `TestTheCycleYieldsToFillDetection` |
| B2 | `if at 529:2` | `if err != nil {` | 원문 참조(편집 후) | return(L531) | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestAPositionWithNoEntryDecisionIsSkippedAndAlertedOnce` |
| B3 | `if at 533:2` | `if len(states) == 0 {` | 원문 참조(편집 후) | return(L543) | taken: `TestAPositionWithNoEntryDecisionIsSkippedAndAlertedOnce`, `TestAnAccountHoldingNothingIsNotInAnOutage` 외 2 |
| B4 | `if at 546:2` | `if err != nil {` | 원문 참조(편집 후) | return(L549) | taken: `TestAFailedObservationHoldsTheJudgement`, `TestAQuoteWithNoLastTradeIsNotAnObservation` 외 1 |
| B5 | `range at 555:2` | `for _, state := range states {` | 원문 참조(편집 후) | — | taken: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` 외 51 |
| B6 | `if at 557:3` | `if !ok {` | 원문 참조(편집 후) | — | taken: `TestA163AHeldPositionThatWasNotJudgedKeepsItsLatch`, `TestA163TheReportComesAfterEveryJudgementAndBeforeTheUnobservedSettlement` |
| B7 | `if at 565:3` | `if !o.quoteUsable(quote) {` | 원문 참조(편집 후) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` |
| B8 | `if at 573:3` | `if err := o.judge(ctx, state, quote, observation, &cycle); err != nil && cycle.Err == nil {` | 원문 참조(편집 후) | return(L584) | taken: `TestA218RatchetPartialCrossingMatchesOff` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `o.endExitOrderCycle` | 기계 열거(post-edit) | 원문 L513 참조 | AST L513 |
| `o.flushStrategyProtectionAlerts` | 기계 열거(post-edit) | 원문 L516 참조 | AST L516 |
| `UTC` | 기계 열거(post-edit) | 원문 L517 참조 | AST L517 |
| `o.clk.Now` | 기계 열거(post-edit) | 원문 L517 참조 | AST L517 |
| `o.opts.SLO.FillDetectionBehind` | 기계 열거(post-edit) | 원문 L519 참조 | AST L519 |
| `o.checkOutage` | 기계 열거(post-edit) | 원문 L524 참조 | AST L524 |
| `o.workingSet` | 기계 열거(post-edit) | 원문 L528 참조 | AST L528 |
| `len` | 기계 열거(post-edit) | 원문 L533 참조 | AST L533 |
| `o.settleUnobserved` | 기계 열거(post-edit) | 원문 L535 참조 | AST L535 |
| `o.observe` | 기계 열거(post-edit) | 원문 L545 참조 | AST L545 |
| `symbolsOf` | 기계 열거(post-edit) | 원문 L545 참조 | AST L545 |
| `strings.ToUpper` | 기계 열거(post-edit) | 원문 L556 참조 | AST L556 |
| `strings.TrimSpace` | 기계 열거(post-edit) | 원문 L556 참조 | AST L556 |
| `o.noteUnobservedCause` | 기계 열거(post-edit) | 원문 L562 참조 | AST L562 |
| `o.quoteUsable` | 기계 열거(post-edit) | 원문 L565 참조 | AST L565 |
| `o.noteJudged` | 기계 열거(post-edit) | 원문 L572 참조 | AST L572 |
| `o.judge` | 기계 열거(post-edit) | 원문 L573 참조 | AST L573 |
| `o.reportSourceAge` | 기계 열거(post-edit) | 원문 L579 참조 | AST L579 |
| `o.recordGivebackMarks` | 기계 열거(post-edit) | 원문 L583 참조 | AST L583 |

## State mutations and fallbacks

- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문 · 호출 표와 소스의 a218 한글 주석이 정본. 편집 전 판은 git 이력(커밋 dc5a1e737).

## Safety conclusion

- Safe edit boundary: L570 뒤 호출 한 줄.
- High-risk impact: 간접(주기 끝 — 판정 뒤, 단 저널 잠금 대기가 다음 주기 손절을 늦출 수 있음 — 탐침 참조).
