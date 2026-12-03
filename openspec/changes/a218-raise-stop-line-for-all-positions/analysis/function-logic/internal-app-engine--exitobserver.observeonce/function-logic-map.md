# Function Logic Map: `ExitObserver.ObserveOnce`

- Source: `internal/app/engine/exitloop.go` (500-572)
- Qualified: `ExitObserver.ObserveOnce`
- Revision: `current` — 편집 전 판(Go 소스 = base `bad2ba5f5` 와 같은 바이트), `source_sha256` e130c6d92e115669…
- AST evidence: `ast.json` — AST branches 8 · returns 5 · calls 24
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** 청산 주기 하나: SLO 양보 → workingSet → 일괄 시세 → 포지션별 judge → reportSourceAge → settleUnobserved.

**a218 편집 예정(design · edit-surface).** D5: settleUnobserved(L570) 뒤 · return(L571) 앞에 눌림 기록 호출 한 줄(새 파일 함수 — 토글 판단 · recover · 로그는 그 함수 안). 쓰기 기한 방식은 edit-surface (바)-D5 탐침 결과로 Manager 결정 대기(context 기한이 busy 대기를 못 끊음).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `states` | workingSet 결과 | journal | B2 → cycle.Err |
| `quotes` | symbol → observedQuote | o.observe | B4 → checkOutage |

불변식: 판정 · 제출이 모든 보고 · 기록보다 먼저, 기록 실패가 판정을 막지 않음.

## Branches and early returns

Exact AST return positions: 514:3, 520:3, 532:3, 538:3, 571:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 508:2` | `if o.opts.SLO != nil && o.opts.SLO.FillDetectionBehind() {` | 원문 참조(편집 전) | return(L514) | taken: `TestTheCycleYieldsToFillDetection` |
| B2 | `if at 518:2` | `if err != nil {` | 원문 참조(편집 전) | return(L520) | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestAPositionWithNoEntryDecisionIsSkippedAndAlertedOnce` |
| B3 | `if at 522:2` | `if len(states) == 0 {` | 원문 참조(편집 전) | return(L532) | taken: `TestAPositionWithNoEntryDecisionIsSkippedAndAlertedOnce`, `TestAnAccountHoldingNothingIsNotInAnOutage` 외 2 |
| B4 | `if at 535:2` | `if err != nil {` | 원문 참조(편집 전) | return(L538) | taken: `TestAFailedObservationHoldsTheJudgement`, `TestAQuoteWithNoLastTradeIsNotAnObservation` 외 1 |
| B5 | `range at 544:2` | `for _, state := range states {` | 원문 참조(편집 전) | — | taken: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` 외 38 |
| B6 | `if at 546:3` | `if !ok {` | 원문 참조(편집 전) | — | taken: `TestA163AHeldPositionThatWasNotJudgedKeepsItsLatch`, `TestA163TheReportComesAfterEveryJudgementAndBeforeTheUnobservedSettlement` |
| B7 | `if at 554:3` | `if !o.quoteUsable(quote) {` | 원문 참조(편집 전) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` |
| B8 | `if at 562:3` | `if err := o.judge(ctx, state, quote, observation, &cycle); err != nil && cycle.Err == nil {` | 원문 참조(편집 전) | return(L571) | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `o.endExitOrderCycle` | 기계 열거(pre-edit) | 원문 L502 참조 | AST L502 |
| `o.flushStrategyProtectionAlerts` | 기계 열거(pre-edit) | 원문 L505 참조 | AST L505 |
| `UTC` | 기계 열거(pre-edit) | 원문 L506 참조 | AST L506 |
| `o.clk.Now` | 기계 열거(pre-edit) | 원문 L506 참조 | AST L506 |
| `o.opts.SLO.FillDetectionBehind` | 기계 열거(pre-edit) | 원문 L508 참조 | AST L508 |
| `o.checkOutage` | 기계 열거(pre-edit) | 원문 L513 참조 | AST L513 |
| `o.workingSet` | 기계 열거(pre-edit) | 원문 L517 참조 | AST L517 |
| `len` | 기계 열거(pre-edit) | 원문 L522 참조 | AST L522 |
| `o.settleUnobserved` | 기계 열거(pre-edit) | 원문 L524 참조 | AST L524 |
| `o.observe` | 기계 열거(pre-edit) | 원문 L534 참조 | AST L534 |
| `symbolsOf` | 기계 열거(pre-edit) | 원문 L534 참조 | AST L534 |
| `strings.ToUpper` | 기계 열거(pre-edit) | 원문 L545 참조 | AST L545 |
| `strings.TrimSpace` | 기계 열거(pre-edit) | 원문 L545 참조 | AST L545 |
| `o.noteUnobservedCause` | 기계 열거(pre-edit) | 원문 L551 참조 | AST L551 |
| `o.quoteUsable` | 기계 열거(pre-edit) | 원문 L554 참조 | AST L554 |
| `o.noteJudged` | 기계 열거(pre-edit) | 원문 L561 참조 | AST L561 |
| `o.judge` | 기계 열거(pre-edit) | 원문 L562 참조 | AST L562 |
| `o.reportSourceAge` | 기계 열거(pre-edit) | 원문 L568 참조 | AST L568 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a218 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: L570 뒤 호출 한 줄.
- High-risk impact: 간접(주기 끝 — 판정 뒤, 단 저널 잠금 대기가 다음 주기 손절을 늦출 수 있음 — 탐침 참조).
