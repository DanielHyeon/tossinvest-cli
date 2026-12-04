# Function Logic Map: `ExitObserver.ObserveOnce`

- Source: `internal/app/engine/exitloop.go` (515-594)
- Qualified: `ExitObserver.ObserveOnce`
- Revision: `current` — 편집 전 판(Go 소스 = base `412636f8d` 와 같은 바이트), `source_sha256` 4d7dd7832ada25a3…
- AST evidence: `ast.json` — AST branches 8 · returns 5 · calls 25
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** 관측 한 주기: 체결 감지 뒤처짐이면 양보(B1) → 작업 집합(B2 오류 · B3 빈 목록) → 시세 한 묶음(B4 오류) → 포지션 순회(B5): 시세 없음(B6) · 임대 만료(B7)는 미관측 원인만 적고, 나머지는 cycle.Judged · giveback · noteJudged 뒤 judge(B8 첫 오류 보존) → reportSourceAge → settleUnobserved.

**a221 편집 예정(design · edit-surface).** D2 · D5: B8 의 judge 반환에서 「같은 주기 재판정 대상」 표시를 받아 모으고, 순회(B5)가 끝난 뒤 · reportSourceAge · settleUnobserved 앞에서(design D2) 표시된 포지션만 그 포지션 상태를 원장에서 새로 읽어(design D3 — workingSet 전체 재호출 금지, 같은 자격 유도 재사용) **같은 시세**로 judge 를 한 번 더 부름. 재판정은 cycle.Judged · noteJudged · giveback.judged 를 다시 세지 않음(D5). 재판정 안에서는 재확인 · 표시 없음(최대 한 번). a222 가 같은 함수의 B6 · B7 사이(L573/575)에 갈래를 더함 — 겹치는 함수, 늦게 착지하는 쪽이 번들 재생성(edit-surface §6).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `o.opts.SLO` | nil 또는 체결 감지 SLO | 엔진 배선 | B1 → 주기 양보 |
| `states`(workingSet) | 보유 · exit 대상 포지션(격리 행은 뒤) | 원장 Positions · OpenExitStateResults | B2 → cycle.Err · return |
| `quotes`(observe) | 기호 → observedQuote | 공식 시세 한 묶음(Retrier) | B4 → cycle.Err · checkOutage · return |
| `observation` | 주기 시각 | o.clk | — |

불변식: 포지션당 주기마다 judge 한 번(지금) — a221 뒤 표시된 포지션만 최대 두 번. 판정 순서는 states 순서(격리 행 뒤). 미관측 집계(a090)는 o.cycleUnobserved 의 owner 가 이 주기의 &cycle 일 때만 정산됨(exit_unobserved.go L93-103 · L142-146).

## Branches and early returns

Exact AST return positions: 534:3, 540:3, 553:3, 559:3, 593:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 528:2` | `if o.opts.SLO != nil && o.opts.SLO.FillDetectionBehind() {` | 원문 참조(편집 전) | return(L534) | taken: `TestA111OneBatchAndFillDetectionPriorityRemainUnchanged`, `TestTheCycleYieldsToFillDetection` |
| B2 | `if at 538:2` | `if err != nil {` | 원문 참조(편집 전) | return(L540) | 시험 없음(본문 미실행) — 조건만 평가: `TestRunReportsAFailedCycle`, `TestRunSaysNothingAboutASuccessfulCycle` |
| B3 | `if at 543:2` | `if len(states) == 0 {` | 원문 참조(편집 전) | return(L553) | taken: `TestA150UnrecoverablePositionIsCountedAndWarned`, `TestTheWholeExitPathEndToEnd` 외 2 |
| B4 | `if at 556:2` | `if err != nil {` | 원문 참조(편집 전) | return(L559) | taken: `TestA092OutageTighteningRecordsWithoutSending`, `TestA092CredentialTighteningRecordsWithoutSending` 외 9 |
| B5 | `range at 565:2` | `for _, state := range states {` | 원문 참조(편집 전) | — | taken: `TestRunReportsAFailedCycle`, `TestRunSaysNothingAboutASuccessfulCycle` 외 238 |
| B6 | `if at 567:3` | `if !ok {` | 원문 참조(편집 전) | — | taken: `TestA111ValidSiblingIsJudgedWithoutLendingFreshnessToInvalidSymbol`, `TestA111FallbackObservationSourceIsDurableAndRestartMonotone` 외 3 |
| B7 | `if at 575:3` | `if !o.quoteUsable(quote) {` | 원문 참조(편집 전) | — | taken: `TestA091ALaterStopStillGoesOutInTheSameCycle`, `TestA111SlowFirstPositionExpiresLaterQuoteWithoutAbandoningStartedProtection` 외 1 |
| B8 | `if at 584:3` | `if err := o.judge(ctx, state, quote, observation, &cycle); err != nil && cycle.Err == nil {` | 원문 참조(편집 전) | return(L593) | taken: `TestRunReportsAFailedCycle`, `TestAFailedCycleAloneRaisesNoAlert` 외 15 |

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

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a221 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: B8 의 반환 처리 + 순회 뒤 · reportSourceAge 앞의 새 블록(새 헬퍼는 새 파일).
- High-risk impact: yes(손절 판정 시점).
