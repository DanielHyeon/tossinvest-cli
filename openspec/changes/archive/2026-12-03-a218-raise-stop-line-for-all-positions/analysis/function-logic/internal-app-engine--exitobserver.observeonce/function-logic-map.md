# Function Logic Map: `ExitObserver.ObserveOnce`

- Source: `internal/app/engine/exitloop.go` (515-594)
- Qualified: `ExitObserver.ObserveOnce`
- Revision: `current` — 편집 후 판(a218 GREEN, HEAD `7a5fc9add` + 작업 트리), `source_sha256` 98101ac0c7c18488…
- AST evidence: `ast.json` — AST branches 8 · returns 5 · calls 25
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.

**역할.** 청산 주기 하나: SLO 양보 → workingSet → 일괄 시세 → 포지션별 judge → reportSourceAge → settleUnobserved.

**a218 편집(반영 — design 근거).** D5(구현 리뷰 r1 P3-2 · P3-4 처분 반영): 함수 첫머리에 `giveback := &givebackCycle{…}` · `defer o.recordGivebackMarks(ctx, giveback)`(맨 먼저 등록 → settleUnobserved · 주문 줄 · 보호 경보 defer 뒤 맨 마지막에 돎), `giveback.at = observation.at`, 작업 집합 성공 뒤 `giveback.states = states`, 순회의 판정 진입 자리에 `giveback.judged[id] = quote`(시세 없음 · 만료로 건너뛴 포지션은 안 넣음). 토글 · 핸들 판단 · 거절(refused) 제외 · recover · 실패 로그 · 커밋 뒤 메모리 갱신은 a218_giveback.go. 자리는 구조 시험 TestA218GivebackRecordingRunsAfterTheCycleSettles 가 고정.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `states` | workingSet 결과 | journal | B2 → cycle.Err |
| `quotes` | symbol → observedQuote | o.observe | B4 → checkOutage |

불변식: 판정 · 제출이 모든 보고 · 기록보다 먼저, 기록 실패가 판정을 막지 않음.

## Branches and early returns

Exact AST return positions: 534:3, 540:3, 553:3, 559:3, 593:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 528:2` | `if o.opts.SLO != nil && o.opts.SLO.FillDetectionBehind() {` | 원문 참조(편집 후) | return(L534) | taken: `TestTheCycleYieldsToFillDetection` |
| B2 | `if at 538:2` | `if err != nil {` | 원문 참조(편집 후) | return(L540) | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestAPositionWithNoEntryDecisionIsSkippedAndAlertedOnce` |
| B3 | `if at 543:2` | `if len(states) == 0 {` | 원문 참조(편집 후) | return(L553) | taken: `TestAPositionWithNoEntryDecisionIsSkippedAndAlertedOnce`, `TestAnAccountHoldingNothingIsNotInAnOutage` 외 2 |
| B4 | `if at 556:2` | `if err != nil {` | 원문 참조(편집 후) | return(L559) | taken: `TestAFailedObservationHoldsTheJudgement`, `TestAQuoteWithNoLastTradeIsNotAnObservation` 외 1 |
| B5 | `range at 565:2` | `for _, state := range states {` | 원문 참조(편집 후) | — | taken: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` 외 51 |
| B6 | `if at 567:3` | `if !ok {` | 원문 참조(편집 후) | — | taken: `TestA163AHeldPositionThatWasNotJudgedKeepsItsLatch`, `TestA163TheReportComesAfterEveryJudgementAndBeforeTheUnobservedSettlement` |
| B7 | `if at 575:3` | `if !o.quoteUsable(quote) {` | 원문 참조(편집 후) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` |
| B8 | `if at 584:3` | `if err := o.judge(ctx, state, quote, observation, &cycle); err != nil && cycle.Err == nil {` | 원문 참조(편집 후) | return(L593) | taken: `TestA218RatchetPartialCrossingMatchesOff` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `o.recordGivebackMarks` | 기계 열거(post-edit) | 원문 L519 참조 | AST L519 |
| `o.endExitOrderCycle` | 기계 열거(post-edit) | 원문 L521 참조 | AST L521 |
| `o.flushStrategyProtectionAlerts` | 기계 열거(post-edit) | 원문 L524 참조 | AST L524 |
| `UTC` | 기계 열거(post-edit) | 원문 L525 참조 | AST L525 |
| `o.clk.Now` | 기계 열거(post-edit) | 원문 L525 참조 | AST L525 |
| `o.opts.SLO.FillDetectionBehind` | 기계 열거(post-edit) | 원문 L528 참조 | AST L528 |
| `o.checkOutage` | 기계 열거(post-edit) | 원문 L533 참조 | AST L533 |
| `o.workingSet` | 기계 열거(post-edit) | 원문 L537 참조 | AST L537 |
| `len` | 기계 열거(post-edit) | 원문 L543 참조 | AST L543 |
| `o.settleUnobserved` | 기계 열거(post-edit) | 원문 L545 참조 | AST L545 |
| `o.observe` | 기계 열거(post-edit) | 원문 L555 참조 | AST L555 |
| `symbolsOf` | 기계 열거(post-edit) | 원문 L555 참조 | AST L555 |
| `strings.ToUpper` | 기계 열거(post-edit) | 원문 L566 참조 | AST L566 |
| `strings.TrimSpace` | 기계 열거(post-edit) | 원문 L566 참조 | AST L566 |
| `o.noteUnobservedCause` | 기계 열거(post-edit) | 원문 L572 참조 | AST L572 |
| `o.quoteUsable` | 기계 열거(post-edit) | 원문 L575 참조 | AST L575 |
| `o.noteJudged` | 기계 열거(post-edit) | 원문 L583 참조 | AST L583 |
| `o.judge` | 기계 열거(post-edit) | 원문 L584 참조 | AST L584 |
| `o.reportSourceAge` | 기계 열거(post-edit) | 원문 L590 참조 | AST L590 |

## State mutations and fallbacks

- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문 · 호출 표와 소스의 a218 한글 주석이 정본. 편집 전 판은 git 이력(커밋 dc5a1e737).

## Safety conclusion

- Safe edit boundary: L570 뒤 호출 한 줄.
- High-risk impact: 간접(주기 끝 — 판정 뒤, 단 저널 잠금 대기가 다음 주기 손절을 늦출 수 있음 — 탐침 참조).
