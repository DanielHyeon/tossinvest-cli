# Function Logic Map: `ExitObserver.ObserveOnce`

- Source: `internal/app/engine/exitloop.go` (520-601)
- Qualified: `ExitObserver.ObserveOnce`
- Revision: `current` — 편집 뒤 판(a221 3.3 작업 트리 — GREEN ed3696411 + 계약 시험 갱신), `source_sha256` 773dd80d289c48cd…
- AST evidence: `ast.json` — AST branches 8 · returns 5 · calls 26
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** 관측 한 주기: 체결 감지 뒤처짐이면 양보(B1) → 작업 집합(B2 오류 · B3 빈 목록) → 시세 한 묶음(B4 오류) → 포지션 순회(B5): 시세 없음(B6) · 임대 만료(B7)는 미관측 원인만 적고, 나머지는 cycle.Judged · giveback · noteJudged 뒤 judge(B8 첫 오류 보존) → reportSourceAge → settleUnobserved.

**a221 편집(실제 — GREEN · 3.3 diff).** D2 · D5: 포지션 순회 뒤 · a163 reportSourceAge 앞에 `o.judgeAfterClear(ctx, states, quotes, observation, &cycle)` 한 줄(새 파일 exit_after_clear.go). 순회 안 B1~B8 무편집 — cycle.Judged · noteJudged · giveback 은 재판정이 다시 세지 않음.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `o.opts.SLO` | nil 또는 체결 감지 SLO | 엔진 배선 | B1 → 주기 양보 |
| `states`(workingSet) | 보유 · exit 대상 포지션(격리 행은 뒤) | 원장 Positions · OpenExitStateResults | B2 → cycle.Err · return |
| `quotes`(observe) | 기호 → observedQuote | 공식 시세 한 묶음(Retrier) | B4 → cycle.Err · checkOutage · return |
| `observation` | 주기 시각 | o.clk | — |

불변식: 포지션당 주기마다 judge 한 번(지금) — a221 뒤 표시된 포지션만 최대 두 번. 판정 순서는 states 순서(격리 행 뒤). 미관측 집계(a090)는 o.cycleUnobserved 의 owner 가 이 주기의 &cycle 일 때만 정산됨(exit_unobserved.go L93-103 · L142-146).

## Branches and early returns

Exact AST return positions: 539:3, 545:3, 558:3, 564:3, 600:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 533:2` | `if o.opts.SLO != nil && o.opts.SLO.FillDetectionBehind() {` | 원문 참조 | return(L539) | taken: `TestA111OneBatchAndFillDetectionPriorityRemainUnchanged`, `TestTheCycleYieldsToFillDetection` |
| B2 | `if at 543:2` | `if err != nil {` | 원문 참조 | return(L545) | 시험 없음(본문 미실행) — 조건만 평가: `TestRunReportsAFailedCycle`, `TestRunSaysNothingAboutASuccessfulCycle` |
| B3 | `if at 548:2` | `if len(states) == 0 {` | 원문 참조 | return(L558) | taken: `TestA150UnrecoverablePositionIsCountedAndWarned`, `TestTheWholeExitPathEndToEnd` 외 2 |
| B4 | `if at 561:2` | `if err != nil {` | 원문 참조 | return(L564) | taken: `TestA092OutageTighteningRecordsWithoutSending`, `TestA092CredentialTighteningRecordsWithoutSending` 외 9 |
| B5 | `range at 570:2` | `for _, state := range states {` | 원문 참조 | — | taken: `TestRunReportsAFailedCycle`, `TestRunSaysNothingAboutASuccessfulCycle` 외 253 |
| B6 | `if at 572:3` | `if !ok {` | 원문 참조 | — | taken: `TestA111ValidSiblingIsJudgedWithoutLendingFreshnessToInvalidSymbol`, `TestA111FallbackObservationSourceIsDurableAndRestartMonotone` 외 5 |
| B7 | `if at 580:3` | `if !o.quoteUsable(quote) {` | 원문 참조 | — | taken: `TestA091ALaterStopStillGoesOutInTheSameCycle`, `TestA111SlowFirstPositionExpiresLaterQuoteWithoutAbandoningStartedProtection` 외 1 |
| B8 | `if at 589:3` | `if err := o.judge(ctx, state, quote, observation, &cycle); err != nil && cycle.Err == nil {` | 원문 참조 | return(L600) | taken: `TestRunReportsAFailedCycle`, `TestAFailedCycleAloneRaisesNoAlert` 외 15 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `o.recordGivebackMarks` | 기계 열거(post-edit) | 원문 L524 참조 | AST L524 |
| `o.endExitOrderCycle` | 기계 열거(post-edit) | 원문 L526 참조 | AST L526 |
| `o.flushStrategyProtectionAlerts` | 기계 열거(post-edit) | 원문 L529 참조 | AST L529 |
| `UTC` | 기계 열거(post-edit) | 원문 L530 참조 | AST L530 |
| `o.clk.Now` | 기계 열거(post-edit) | 원문 L530 참조 | AST L530 |
| `o.opts.SLO.FillDetectionBehind` | 기계 열거(post-edit) | 원문 L533 참조 | AST L533 |
| `o.checkOutage` | 기계 열거(post-edit) | 원문 L538 참조 | AST L538 |
| `o.workingSet` | 기계 열거(post-edit) | 원문 L542 참조 | AST L542 |
| `len` | 기계 열거(post-edit) | 원문 L548 참조 | AST L548 |
| `o.settleUnobserved` | 기계 열거(post-edit) | 원문 L550 참조 | AST L550 |
| `o.observe` | 기계 열거(post-edit) | 원문 L560 참조 | AST L560 |
| `symbolsOf` | 기계 열거(post-edit) | 원문 L560 참조 | AST L560 |
| `strings.ToUpper` | 기계 열거(post-edit) | 원문 L571 참조 | AST L571 |
| `strings.TrimSpace` | 기계 열거(post-edit) | 원문 L571 참조 | AST L571 |
| `o.noteUnobservedCause` | 기계 열거(post-edit) | 원문 L577 참조 | AST L577 |
| `o.quoteUsable` | 기계 열거(post-edit) | 원문 L580 참조 | AST L580 |
| `o.noteJudged` | 기계 열거(post-edit) | 원문 L588 참조 | AST L588 |
| `o.judge` | 기계 열거(post-edit) | 원문 L589 참조 | AST L589 |
| `o.judgeAfterClear` | 기계 열거(post-edit) | 원문 L594 참조 | AST L594 |
| `o.reportSourceAge` | 기계 열거(post-edit) | 원문 L597 참조 | AST L597 |

## State mutations and fallbacks

- 이 번들은 편집 뒤 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a221 이 더한 것은 위 「a221 편집(실제)」 문단.

## Safety conclusion

- Safe edit boundary: B8 의 반환 처리 + 순회 뒤 · reportSourceAge 앞의 새 블록(새 헬퍼는 새 파일).
- High-risk impact: yes(손절 판정 시점).
