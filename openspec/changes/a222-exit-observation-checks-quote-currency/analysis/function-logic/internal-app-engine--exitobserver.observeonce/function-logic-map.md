# Function Logic Map: `ExitObserver.ObserveOnce`

- Source: `internal/app/engine/exitloop.go` (515-594)
- Qualified: `ExitObserver.ObserveOnce`
- Revision: `current` — 편집 전 판(Go 소스 = base `412636f8d` 와 같은 바이트), `source_sha256` 4d7dd7832ada25a3…
- AST evidence: `ast.json` — AST branches 8 · returns 5 · calls 25
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** 청산 관측 한 주기: 체결 감지 양보(B1) → 작업 집합(B2 오류 · B3 비어 있음 → a090 settle) → 시세 한 번(`observe`, B4 오류 → 계정 두절 사다리) → 포지션 순회(B5): 기호로 시세 조회(B6 없음 → `no_quote` 미관측) · 사용 임대(B7 만료 → `quote_expired` 미관측) · 판정 진입(`noteJudged` · `judge`, B8 첫 오류 보존) → source age 보고 → a090 `settleUnobserved`.

**a222 편집 예정(design · edit-surface).** D1(freeze 99df104b4 — r2 처분): 거름은 B6(L567) 의 `continue` 뒤 · B7(L575) 앞 갈래 하나 — 시세 통화(공백 제거 · 대문자)가 KRW · USD 이고 `adoptionCurrency(state.position.Market)` 가 알려졌고 둘이 다르며 **오규모 방향**이면(KR · USD 꼬리표: `quote.Price` < 진입가/20, US · KRW 꼬리표: `quote.Price` > max(진입가, 고점)×20 — 고점은 유한 양수일 때만, 경계 배타, `math/big.Rat` 정확 비교) `o.noteUnobservedCause(&cycle, id, unobservedQuoteCurrencyMismatch)` 후 `continue`. 진입가 판단 불가 · 반대 방향 · 규모 맞음은 거르지 않음. **경고는 B7(L575) 통과 뒤 · `cycle.Judged++`(L581) 앞** — 꼬리표만 엇갈린(거르지 않은) 시세를 판정할 때만 `UnobservedLog` 에 새 EventType 경고 1 줄, 포지션별 연속 구간마다 한 번(메모리 래치 — 꼬리표가 시장 통화로 돌아오거나 빈 값이면 해제). B7 에서 만료로 거부된 시세는 경고 0. D2: 거른 포지션은 `cycle.Judged` · `giveback.judged` · `noteJudged` 에 안 들어감. B1~B8 · defer 순서 · `observe` 호출 · `reportSourceAge` · `settleUnobserved` 순서 무편집. 자리 · 진입가 출처 · 로거 근거는 edit-surface §1, 경고 자리는 design D1(r2 P2-2).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `state.position.Market` | "kr" · "us"(대소문자 · 공백 무관), 그 밖 = 모름 | journal positions(`workingSet`) | D1: 모름 → 거르지 않음(지금처럼 판정) |
| (D1 새로 읽음) `quote.Currency` | 브로커 원문 — KRW · USD · 빈 값 · enum 밖 | `observe` L948 ← `domain.Quote.Currency` ← `official.adaptPrices` L174 | 빈 · 모름 → 거르지 않음 |
| (D1 새로 읽음) `state.state.EntryPrice` · `state.state.HighWater` · `quote.Price` | 양수 십진 문자열 | `workingSet` 이 채운 `journal.ExitState`(exit_state.go L108) · `observe` L948 `decimalOf` | 진입가 · 시세가 유한 양수 십진이 아니면 규모 판단 불가 → 거르지 않음(꼬리표가 엇갈리면 경고만); 고점이 아니면 진입가만 기준 |
| `quotes` | 관리 기호 → 관측가(양수 · 유한 · 시각 유효) | `observe` 반환 | B4 오류 → `checkOutage`, 순회 없음 |

불변식: 판정 진입(`noteJudged`)에 닿지 못한 보유 포지션은 원인과 함께 a090 미관측 집계에 들어감(조용한 건너뛰기 없음 — exit-policy spec 「미관측」). 시세 읽기는 주기당 `observe` 한 번(브로커 호출 수 불변). `settleUnobserved` 는 모든 판정 뒤 한 번. 새 갈래는 쓰기 · 브로커 호출 없음.

## Branches and early returns

Exact AST return positions: 534:3, 540:3, 553:3, 559:3, 593:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 528:2` | `if o.opts.SLO != nil && o.opts.SLO.FillDetectionBehind() {` | 원문 참조(편집 전) | return(L534) | taken: `TestTheCycleYieldsToFillDetection`, `TestA090R3bTheThresholdRunsFromTheLastJudgementAcrossYieldsAndBlackouts` 외 3 |
| B2 | `if at 538:2` | `if err != nil {` | 원문 참조(편집 전) | return(L540) | taken: `TestA090R3bAWorkingSetErrorKeepsTheBase` |
| B3 | `if at 543:2` | `if len(states) == 0 {` | 원문 참조(편집 전) | return(L553) | taken: `TestAPositionWithNoEntryDecisionIsSkippedAndAlertedOnce`, `TestAnAccountHoldingNothingIsNotInAnOutage` 외 4 |
| B4 | `if at 556:2` | `if err != nil {` | 원문 참조(편집 전) | return(L559) | taken: `TestAFailedObservationHoldsTheJudgement`, `TestAQuoteWithNoLastTradeIsNotAnObservation` 외 13 |
| B5 | `range at 565:2` | `for _, state := range states {` | 원문 참조(편집 전) | — | taken: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` 외 88 |
| B6 | `if at 567:3` | `if !ok {` | 원문 참조(편집 전) | — | taken: `TestA090R1AZeroQuoteSiblingIsCountedAndLoggedAtNormalGrade`, `TestA090R2AnAbsentSiblingIsCountedLikeAZeroQuote` 외 21 |
| B7 | `if at 575:3` | `if !o.quoteUsable(quote) {` | 원문 참조(편집 전) | — | taken: `TestA090R7AQuoteThatExpiredMidCycleIsCountedAsExpired`, `TestA111SlowFirstPositionExpiresLaterQuoteWithoutAbandoningStartedProtection` 외 1 |
| B8 | `if at 584:3` | `if err := o.judge(ctx, state, quote, observation, &cycle); err != nil && cycle.Err == nil {` | 원문 참조(편집 전) | return(L593) | taken: `TestA090R16AJudgementThatEndsAtOnceStillCountsAsObserved` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `o.recordGivebackMarks` | 기계 열거(pre-edit) | 원문 L519 참조 | AST L519 |
| `o.endExitOrderCycle` | 기계 열거(pre-edit) | 원문 L521 참조 | AST L521 |
| `o.flushStrategyProtectionAlerts` | 기계 열거(pre-edit) | 원문 L524 참조 | AST L524 |
| `UTC` | 기계 열거(pre-edit) | 원문 L525 참조 | AST L525 |
| `o.clk.Now` | 기계 열거(pre-edit) | 원문 L525 참조 | AST L525 |
| `o.opts.SLO.FillDetectionBehind` | 기계 열거(pre-edit) | 원문 L528 참조 | AST L528 |
| `o.checkOutage` | 기계 열거(pre-edit) | 원문 L533 참조 | AST L533 |
| `o.workingSet` | 기계 열거(pre-edit) | 원문 L537 참조 | AST L537 |
| `len` | 기계 열거(pre-edit) | 원문 L543 참조 | AST L543 |
| `o.settleUnobserved` | 기계 열거(pre-edit) | 원문 L545 참조 | AST L545 |
| `o.observe` | 기계 열거(pre-edit) | 원문 L555 참조 | AST L555 |
| `symbolsOf` | 기계 열거(pre-edit) | 원문 L555 참조 | AST L555 |
| `strings.ToUpper` | 기계 열거(pre-edit) | 원문 L566 참조 | AST L566 |
| `strings.TrimSpace` | 기계 열거(pre-edit) | 원문 L566 참조 | AST L566 |
| `o.noteUnobservedCause` | 기계 열거(pre-edit) | 원문 L572 참조 | AST L572 |
| `o.quoteUsable` | 기계 열거(pre-edit) | 원문 L575 참조 | AST L575 |
| `o.noteJudged` | 기계 열거(pre-edit) | 원문 L583 참조 | AST L583 |
| `o.judge` | 기계 열거(pre-edit) | 원문 L584 참조 | AST L584 |
| `o.reportSourceAge` | 기계 열거(pre-edit) | 원문 L590 참조 | AST L590 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a222 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: B6 과 B7 사이 거름 갈래 하나 · B7 과 L581 사이 경고 호출 하나(+ exit_unobserved.go 원인 상수 · 새 파일의 술어 · 경고 래치 · obs EventType 상수).
- High-risk impact: yes(손절 · 익절 판정 진입 문 — 거른 주기에는 그 포지션의 손절도 판정되지 않음; 지속되면 a090 critical 알림 · 진입 강화).
