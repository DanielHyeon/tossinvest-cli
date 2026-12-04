# Function Logic Map: `ExitObserver.clearTheSymbol`

- Source: `internal/app/engine/exitloop.go` (1722-1824)
- Qualified: `ExitObserver.clearTheSymbol`
- Revision: `current` — 편집 전 판(Go 소스 = base `412636f8d` 와 같은 바이트), `source_sha256` 4d7dd7832ada25a3…
- AST evidence: `ast.json` — AST branches 17 · returns 8 · calls 32
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** 청산 앞 길 치우기: 작업 중 주문(B1 오류) · 미종결 mutation(B2 오류 · B3 있으면 치움 아님) → 작업 중 주문마다(B4): 엔진 취소 접수 조회 실패(B5) · 이미 접수(B6 — 매도면 B7 종결 대기) · 매도이고 발의 치우기 아님(B8 건너뜀) · 읽을 수 없음(B9) · 취소 결정 실패(B10) · 취소 실패(B11) · 성공 → noteClearCancelConfirmed, 매도면 B12 L1804 치움 아님(종결 증거 대기) → 치움 아님이면 return(B13) → 발의 해제(B14~B17 ReleaseClearedExitProposal).

**a221 편집 예정(design · edit-surface).** D1: 순회(B4) 안에서 이 주기에 취소 접수 확정된 매도(B12)와 그 밖의 원인(B5 · B7 앞 주기 취소 대기 · B9 · B10 · B11)을 구분해 두고, 끝(B13 앞)에서 원인이 이 주기 매도 취소뿐이면 원장만 다시 읽음(`LiveOrdersForSymbol` · `UnsettledOnSymbol` — 브로커 호출 0). 그 매도들이 모두 작업 중 목록에서 빠졌고 미종결 0 이면 재판정 요청 표시를 실은 결과를 돌려줌(새 clearResult 필드 — exit_held_proposal.go 타입). 종결 적용 훅이 이미 발의를 풀었으면 B16 ReleaseClearedExitProposal 이 released=false · ORDERS_CLOSED 를 돌려줌(증거 §5 「1차 시도 효과 0」) — design D2b: 재확인은 읽기만(해제 없음) — 해제는 재판정 판의 clearTheSymbol 이 HEAD 경로(B13 뒤 B14~B17 ReleaseClearedExitProposal, 주문 번호별 종결 증거)로 함(edit-surface §4). 재판정 판에서는 재확인 안 함.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `live` | 접수 확정 · 종결 증거 없는 PLACE/AMEND 주문 | Journal.LiveOrdersForSymbol(fills.go — confirmedOrderTerminalEvidence 없는 것) | B1 → 오류 |
| `unsettled` | 같은 종목 미종결 attempt | Submit.UnsettledOnSymbol(주문 경로와 같은 판정) | B2 → 오류, B3 → 치움 아님 |
| `withPending` | snapshot.CancelPendingFirst | 평가기 | 거짓이면 매도 건너뜀(B8) |
| `m.state.Pending()` · `PendingIntentID` | 무장된 발의 | 원장 exit_states | B15 intent 없음 → 치움 아님 |

불변식: 매도의 취소 접수는 치움 아님(a094 D−4.3 — 종결 체결 기록 전에는 손절 수량을 정할 수 없음). 엔진 취소가 이미 접수된 주문은 다시 취소하지 않음. 해제는 마지막 · 성공일 때만. 이 경로의 mutation 은 취소뿐.

## Branches and early returns

Exact AST return positions: 1726:3, 1730:3, 1735:3, 1808:3, 1813:4, 1817:4, 1820:4, 1823:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 1725:2` | `if err != nil {` | 원문 참조(편집 전) | return(L1726) | taken: `TestA094AListReadFailureIsAnErrorAsBefore` |
| B2 | `if at 1729:2` | `if err != nil {` | 원문 참조(편집 전) | return(L1730) | 시험 없음(본문 미실행) — 조건만 평가: `TestAReJudgementNeverWithholdsAStop`, `TestA087EligibleLowerLimitReachesPlaceIntentAsLimit` |
| B3 | `if at 1732:2` | `if len(unsettled) > 0 {` | 원문 참조(편집 전) | return(L1735) | taken: `TestA094AnotherIntentInFlightStopsTheArmReleaseLoop`, `TestA094AnInFlightEngineCancelIsNotCountedButAnInDoubtOneIs` 외 3 |
| B4 | `range at 1738:2` | `for _, order := range live {` | 원문 참조(편집 전) | — | taken: `TestA094ACancelledSellStillHoldsTheStopAfterTheProposalIsReleased`, `TestA094AYesterdaysCancelDoesNotHoldTodaysReusedOrder` 외 38 |
| B5 | `if at 1744:3` | `if err != nil {` | 원문 참조(편집 전) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestA094ACancelledSellStillHoldsTheStopAfterTheProposalIsReleased`, `TestA094AYesterdaysCancelDoesNotHoldTodaysReusedOrder` |
| B6 | `if at 1751:3` | `if accepted {` | 원문 참조(편집 전) | — | taken: `TestA094ACancelledSellStillHoldsTheStopAfterTheProposalIsReleased`, `TestA094ACancelledSellIsNotClearedUntilItsClosingRecord` 외 7 |
| B7 | `if at 1752:4` | `if !buy {` | 원문 참조(편집 전) | — | taken: `TestA094ACancelledSellStillHoldsTheStopAfterTheProposalIsReleased`, `TestA094ACancelledSellIsNotClearedUntilItsClosingRecord` 외 5 |
| B8 | `if at 1757:3` | `if !buy && !withPending {` | 원문 참조(편집 전) | — | taken: `TestA094AYesterdaysCancelDoesNotHoldTodaysReusedOrder`, `TestA094AnOwnSideSellDoesNotWithholdAStopWithoutAProposal` |
| B9 | `if at 1762:3` | `if qerr != nil \|\| perr != nil {` | 원문 참조(편집 전) | — | taken: `TestA198AnUnreadableWorkingOrderIsLoggedOnce` |
| B10 | `if at 1780:3` | `if err != nil {` | 원문 참조(편집 전) | — | taken: `TestA198AnUnrecordableCancelDecisionIsLoggedOnce`, `TestA198OnlyTheCancelDecisionFailingStillWithholdsTheStop` |
| B11 | `if at 1796:3` | `if err != nil \|\| out.State != journal.StateConfirmed {` | 원문 참조(편집 전) | — | taken: `TestA094AnOrdinaryDelayKeepsItsBody`, `TestA094ConsecutiveClearFailuresRaiseAnEarlierAlert` 외 15 |
| B12 | `if at 1802:3` | `if !buy {` | 원문 참조(편집 전) | — | taken: `TestA094ACancelledSellStillHoldsTheStopAfterTheProposalIsReleased`, `TestA094AnotherIntentsCancelledSellStillHoldsTheStop` 외 8 |
| B13 | `if at 1807:2` | `if !res.cleared {` | 원문 참조(편집 전) | return(L1808) | taken: `TestA094ACancelledSellStillHoldsTheStopAfterTheProposalIsReleased`, `TestA094AnotherIntentsCancelledSellStillHoldsTheStop` 외 28 |
| B14 | `if at 1810:2` | `if withPending && m.state.Pending() {` | 원문 참조(편집 전) | — | taken: `TestA094ABlockedSenderDoesNotHoldAnotherStop`, `TestA094AnEpisodeIsOneRowAcrossRestarts` 외 7 |
| B15 | `if at 1811:3` | `if strings.TrimSpace(m.state.PendingIntentID) == "" {` | 원문 참조(편집 전) | return(L1813) | 시험 없음(본문 미실행) — 조건만 평가: `TestA094ABlockedSenderDoesNotHoldAnotherStop`, `TestA094AnEpisodeIsOneRowAcrossRestarts` |
| B16 | `if at 1816:3` | `if err != nil {` | 원문 참조(편집 전) | return(L1817) | 시험 없음(본문 미실행) — 조건만 평가: `TestA094ABlockedSenderDoesNotHoldAnotherStop`, `TestA094AnEpisodeIsOneRowAcrossRestarts` |
| B17 | `if at 1819:3` | `if !released {` | 원문 참조(편집 전) | return(L1820) | taken: `TestA094ABlockedSenderDoesNotHoldAnotherStop`, `TestA094AnEpisodeIsOneRowAcrossRestarts` 외 6 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `o.opts.Journal.LiveOrdersForSymbol` | 기계 열거(pre-edit) | 원문 L1723 참조 | AST L1723 |
| `fmt.Errorf` | 기계 열거(pre-edit) | 원문 L1726 참조 | AST L1726 |
| `o.opts.Submit.UnsettledOnSymbol` | 기계 열거(pre-edit) | 원문 L1728 참조 | AST L1728 |
| `len` | 기계 열거(pre-edit) | 원문 L1732 참조 | AST L1732 |
| `onlyEngineCancelsInFlight` | 기계 열거(pre-edit) | 원문 L1735 참조 | AST L1735 |
| `clearTargets` | 기계 열거(pre-edit) | 원문 L1735 참조 | AST L1735 |
| `strings.EqualFold` | 기계 열거(pre-edit) | 원문 L1739 참조 | AST L1739 |
| `strings.TrimSpace` | 기계 열거(pre-edit) | 원문 L1739 참조 | AST L1739 |
| `o.opts.Journal.ConfirmedCancelOf` | 기계 열거(pre-edit) | 원문 L1743 참조 | AST L1743 |
| `o.warnEpisode` | 기계 열거(pre-edit) | 원문 L1745 참조 | AST L1745 |
| `o.noteClearCancelFailure` | 기계 열거(pre-edit) | 원문 L1747 참조 | AST L1747 |
| `floatOf` | 기계 열거(pre-edit) | 원문 L1760 참조 | AST L1760 |
| `workingOrderPrice` | 기계 열거(pre-edit) | 원문 L1761 참조 | AST L1761 |
| `IssueReduction` | 기계 열거(pre-edit) | 원문 L1770 참조 | AST L1770 |
| `strings.ToLower` | 기계 열거(pre-edit) | 원문 L1773 참조 | AST L1773 |
| `strings.ToUpper` | 기계 열거(pre-edit) | 원문 L1775 참조 | AST L1775 |
| `fmt.Sprintf` | 기계 열거(pre-edit) | 원문 L1777 참조 | AST L1777 |
| `o.opts.Submit.Cancel` | 기계 열거(pre-edit) | 원문 L1785 참조 | AST L1785 |
| `string` | 기계 열거(pre-edit) | 원문 L1797 참조 | AST L1797 |
| `o.noteClearCancelConfirmed` | 기계 열거(pre-edit) | 원문 L1801 참조 | AST L1801 |
| `m.state.Pending` | 기계 열거(pre-edit) | 원문 L1810 참조 | AST L1810 |
| `o.opts.Journal.ReleaseClearedExitProposal` | 기계 열거(pre-edit) | 원문 L1815 참조 | AST L1815 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a221 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: 순회 안 B12 갈래의 표시 + 순회 뒤 · B13 앞의 재확인 블록(+ B16/B17 의 이미-풀림 처리, Pre-Edit 결정).
- High-risk impact: yes(치움 판정 → 손절 무장 여부 · 과매도 방지).
