# Function Logic Map: `ExitObserver.ObserveOnce`

- Source: `internal/app/engine/exitloop.go` (518-608)
- Qualified: `ExitObserver.ObserveOnce`
- Revision: `current` — 편집 후 판(a222 3.1 RED `750476ec0` · 3.2 GREEN `4def38ff2` · 4.3 구현 리뷰 수리), `source_sha256` 036e2432f959beed…
- AST evidence: `ast.json` — AST branches 9 · returns 5 · calls 29
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.

**역할.** 청산 관측 한 주기: 체결 감지 양보(B1) → 작업 집합(B2 오류 · B3 비어 있음 → a090 settle) → 시세 한 번(`observe`, B4 오류 → 계정 두절 사다리) → 포지션 순회(B5): 기호로 시세 조회(B6 없음 → `no_quote` 미관측) · 통화 대조(B7 오규모 → `quote_currency_mismatch` 미관측) · 사용 임대(B8 만료 → `quote_expired` 미관측) · 통화 경고 래치 · 판정 진입(`noteJudged` · `judge`, B9 첫 오류 보존) → 통화 경고 래치 정리 → source age 보고 → a090 `settleUnobserved`.

**a222 편집 결과(3.1 · 3.2).** D1 · D2(3.2): B6(`!ok` → `no_quote`) 의 `continue` 뒤에 대입 `currency := quoteCurrencyCheck(quote.Currency, state.position.Market, state.state.EntryPrice, state.state.HighWater, quote.Price)` 와 새 갈래 B7(`currency == quoteCurrencyMisScaled` → `o.noteUnobservedCause(&cycle, id, unobservedQuoteCurrencyMismatch)` · `continue`)을 둠. 옛 B7(`quoteUsable`)은 B8, 옛 B8(judge 오류)은 B9 로 밀림. B8 통과 뒤 · `cycle.Judged++` 앞에 `o.noteQuoteCurrency(state, currency, quote.Currency)` 호출 하나 — 꼬리표만 엇갈린 시세의 경고(연속 구간 래치) · 래치 해제(r2 P2-2 · P3-5). 술어(방향 · big.Rat · CanonicalDecimal · 고점 기준) · 래치는 새 파일 exit_quote_currency.go 의 새 함수. 4.3(구현 리뷰 P3-4): 순회 뒤 · `reportSourceAge` 앞에 `o.pruneQuoteCurrencyWarned(&cycle)` 호출 하나(분기 없음) — 경고 래치를 이번 주기 a090 held 로 정리(체결 나이 래치와 같은 기준). B1~B6 · defer 순서 · `observe` 호출 · `reportSourceAge` · `settleUnobserved` 순서 무편집.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `state.position.Market` | "kr" · "us"(대소문자 · 공백 무관), 그 밖 = 모름 | journal positions(`workingSet`) | D1: 모름 → 거르지 않음(지금처럼 판정) |
| (D1 새로 읽음) `quote.Currency` | 브로커 원문 — KRW · USD · 빈 값 · enum 밖 | `observe` B7 뒤 리터럴 ← `domain.Quote.Currency` ← `official.adaptPrices` L174 | 빈 · 모름 → 거르지 않음 |
| (D1 새로 읽음) `state.state.EntryPrice` · `state.state.HighWater` · `quote.Price` | 양수 십진 문자열 | `workingSet` 이 채운 `journal.ExitState`(exit_state.go L108) · `observe` B7 뒤 리터럴 `decimalOf` | 진입가 · 시세가 유한 양수 십진이 아니면 규모 판단 불가 → 거르지 않음(꼬리표가 엇갈리면 경고만); 고점이 아니면 진입가만 기준 |
| `quotes` | 관리 기호 → 관측가(양수 · 유한 · 시각 유효) | `observe` 반환 | B4 오류 → `checkOutage`, 순회 없음 |

불변식: 판정 진입(`noteJudged`)에 닿지 못한 보유 포지션은 원인과 함께 a090 미관측 집계에 들어감(조용한 건너뛰기 없음 — exit-policy spec 「미관측」). 시세 읽기는 주기당 `observe` 한 번(브로커 호출 수 불변). `settleUnobserved` 는 모든 판정 뒤 한 번. 새 갈래는 쓰기 · 브로커 호출 없음.

## Branches and early returns

Exact AST return positions: 537:3, 543:3, 556:3, 562:3, 607:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 531:2` | `if o.opts.SLO != nil && o.opts.SLO.FillDetectionBehind() {` | 원문 참조 | return(L537) | taken: `TestTheCycleYieldsToFillDetection`, `TestA090R3bTheThresholdRunsFromTheLastJudgementAcrossYieldsAndBlackouts` 외 3 |
| B2 | `if at 541:2` | `if err != nil {` | 원문 참조 | return(L543) | taken: `TestA090R3bAWorkingSetErrorKeepsTheBase` |
| B3 | `if at 546:2` | `if len(states) == 0 {` | 원문 참조 | return(L556) | taken: `TestAPositionWithNoEntryDecisionIsSkippedAndAlertedOnce`, `TestAnAccountHoldingNothingIsNotInAnOutage` 외 4 |
| B4 | `if at 559:2` | `if err != nil {` | 원문 참조 | return(L562) | taken: `TestAFailedObservationHoldsTheJudgement`, `TestAQuoteWithNoLastTradeIsNotAnObservation` 외 13 |
| B5 | `range at 568:2` | `for _, state := range states {` | 원문 참조 | — | taken: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` 외 102 |
| B6 | `if at 570:3` | `if !ok {` | 원문 참조 | — | taken: `TestA090R1AZeroQuoteSiblingIsCountedAndLoggedAtNormalGrade`, `TestA090R2AnAbsentSiblingIsCountedLikeAZeroQuote` 외 22 |
| B7 | `if at 581:3` | `if currency == quoteCurrencyMisScaled {` | 원문 참조 | — | taken: `TestA222KRPositionDoesNotJudgeAUSDTaggedQuote`, `TestA222USPositionDoesNotJudgeAKRWTaggedQuote` 외 5 |
| B8 | `if at 585:3` | `if !o.quoteUsable(quote) {` | 원문 참조 | — | taken: `TestA090R7AQuoteThatExpiredMidCycleIsCountedAsExpired`, `TestA111SlowFirstPositionExpiresLaterQuoteWithoutAbandoningStartedProtection` 외 2 |
| B9 | `if at 596:3` | `if err := o.judge(ctx, state, quote, observation, &cycle); err != nil && cycle.Err == nil {` | 원문 참조 | return(L607) | taken: `TestA090R16AJudgementThatEndsAtOnceStillCountsAsObserved` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `o.recordGivebackMarks` | 기계 열거(post-edit) | 원문 L522 참조 | AST L522 |
| `o.endExitOrderCycle` | 기계 열거(post-edit) | 원문 L524 참조 | AST L524 |
| `o.flushStrategyProtectionAlerts` | 기계 열거(post-edit) | 원문 L527 참조 | AST L527 |
| `UTC` | 기계 열거(post-edit) | 원문 L528 참조 | AST L528 |
| `o.clk.Now` | 기계 열거(post-edit) | 원문 L528 참조 | AST L528 |
| `o.opts.SLO.FillDetectionBehind` | 기계 열거(post-edit) | 원문 L531 참조 | AST L531 |
| `o.checkOutage` | 기계 열거(post-edit) | 원문 L536 참조 | AST L536 |
| `o.workingSet` | 기계 열거(post-edit) | 원문 L540 참조 | AST L540 |
| `len` | 기계 열거(post-edit) | 원문 L546 참조 | AST L546 |
| `o.settleUnobserved` | 기계 열거(post-edit) | 원문 L548 참조 | AST L548 |
| `o.observe` | 기계 열거(post-edit) | 원문 L558 참조 | AST L558 |
| `symbolsOf` | 기계 열거(post-edit) | 원문 L558 참조 | AST L558 |
| `strings.ToUpper` | 기계 열거(post-edit) | 원문 L569 참조 | AST L569 |
| `strings.TrimSpace` | 기계 열거(post-edit) | 원문 L569 참조 | AST L569 |
| `o.noteUnobservedCause` | 기계 열거(post-edit) | 원문 L575 참조 | AST L575 |
| `quoteCurrencyCheck` | 기계 열거(post-edit) | 원문 L580 참조 | AST L580 |
| `o.quoteUsable` | 기계 열거(post-edit) | 원문 L585 참조 | AST L585 |
| `o.noteQuoteCurrency` | 기계 열거(post-edit) | 원문 L592 참조 | AST L592 |
| `o.noteJudged` | 기계 열거(post-edit) | 원문 L595 참조 | AST L595 |
| `o.judge` | 기계 열거(post-edit) | 원문 L596 참조 | AST L596 |
| `o.pruneQuoteCurrencyWarned` | 기계 열거(post-edit) | 원문 L601 참조 | AST L601 |
| `o.reportSourceAge` | 기계 열거(post-edit) | 원문 L604 참조 | AST L604 |

## State mutations and fallbacks

- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임(편집 전 판은 git 역사의 1.4 커밋 63905ba96 · 2.1 문장 정정 4a8495c1f).

## Safety conclusion

- Safe edit boundary: B6 뒤 대입 · 거름 갈래 B7 · B8 뒤 경고 호출 하나 · 순회 뒤 래치 정리 호출 하나(+ 새 파일의 술어 · 경고 래치 · 정리, exit_unobserved.go 원인 const 블록의 상수 하나, observedQuote · ExitObserver 필드, obs EventType 상수).
- High-risk impact: yes(손절 · 익절 판정 진입 문 — 거른 주기에는 그 포지션의 손절도 판정되지 않음; 지속되면 a090 critical 알림 · 진입 강화).
