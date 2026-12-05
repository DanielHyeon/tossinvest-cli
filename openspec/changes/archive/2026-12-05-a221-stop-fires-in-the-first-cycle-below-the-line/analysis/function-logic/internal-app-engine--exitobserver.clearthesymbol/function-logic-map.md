# Function Logic Map: `ExitObserver.clearTheSymbol`

- Source: `internal/app/engine/exitloop.go` (1732-1842)
- Qualified: `ExitObserver.clearTheSymbol`
- Revision: `current` — 편집 뒤 판(a221 3.3 작업 트리 — GREEN ed3696411 + 계약 시험 갱신), `source_sha256` 773dd80d289c48cd…
- AST evidence: `ast.json` — AST branches 18 · returns 8 · calls 34
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** 청산 앞 길 치우기: 작업 중 주문(B1 오류) · 미종결 mutation(B2 오류 · B3 있으면 치움 아님) → 작업 중 주문마다(B4): 엔진 취소 접수 조회 실패(B5) · 이미 접수(B6 — 매도면 B7 종결 대기) · 매도이고 발의 치우기 아님(B8 건너뜀) · 읽을 수 없음(B9) · 취소 결정 실패(B10) · 취소 실패(B11) · 성공 → noteClearCancelConfirmed, 매도면 B12 L1804 치움 아님(종결 증거 대기) → 치움 아님이면 return(B13) → 발의 해제(B14~B17 ReleaseClearedExitProposal).

**a221 편집(실제 — GREEN · 3.3 diff).** D1 · D2b: 순회 전 `cancelledSells` 맵, 매도 취소 접수 확정 갈래에서 `res.cleared=false` 대신 그 주문을 맵에 적음, 순회 뒤 맵이 비지 않으면 `res.closedOnReread = res.cleared && !o.judgingAfterClear && o.closedOnReread(...)` 후 `res.cleared, res.awaitingClose = false, true`(HEAD 와 같은 보류 결과). 재확인은 읽기 전용(원장 · 미종결 판정, 허용식 ClearsTheProposal).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `live` | 접수 확정 · 종결 증거 없는 PLACE/AMEND 주문 | Journal.LiveOrdersForSymbol(fills.go — confirmedOrderTerminalEvidence 없는 것) | B1 → 오류 |
| `unsettled` | 같은 종목 미종결 attempt | Submit.UnsettledOnSymbol(주문 경로와 같은 판정) | B2 → 오류, B3 → 치움 아님 |
| `withPending` | snapshot.CancelPendingFirst | 평가기 | 거짓이면 매도 건너뜀(B8) |
| `m.state.Pending()` · `PendingIntentID` | 무장된 발의 | 원장 exit_states | B15 intent 없음 → 치움 아님 |

불변식: 매도의 취소 접수는 치움 아님(a094 D−4.3 — 종결 체결 기록 전에는 손절 수량을 정할 수 없음). 엔진 취소가 이미 접수된 주문은 다시 취소하지 않음. 해제는 마지막 · 성공일 때만. 이 경로의 mutation 은 취소뿐.

## Branches and early returns

Exact AST return positions: 1736:3, 1740:3, 1745:3, 1826:3, 1831:4, 1835:4, 1838:4, 1841:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 1735:2` | `if err != nil {` | 원문 참조 | return(L1736) | taken: `TestA094AListReadFailureIsAnErrorAsBefore` |
| B2 | `if at 1739:2` | `if err != nil {` | 원문 참조 | return(L1740) | 시험 없음(본문 미실행) — 조건만 평가: `TestAReJudgementNeverWithholdsAStop`, `TestA087EligibleLowerLimitReachesPlaceIntentAsLimit` |
| B3 | `if at 1742:2` | `if len(unsettled) > 0 {` | 원문 참조 | return(L1745) | taken: `TestA094AnotherIntentInFlightStopsTheArmReleaseLoop`, `TestA094AnInFlightEngineCancelIsNotCountedButAnInDoubtOneIs` 외 4 |
| B4 | `range at 1749:2` | `for _, order := range live {` | 원문 참조 | — | taken: `TestA094ACancelledSellStillHoldsTheStopAfterTheProposalIsReleased`, `TestA094AYesterdaysCancelDoesNotHoldTodaysReusedOrder` 외 52 |
| B5 | `if at 1755:3` | `if err != nil {` | 원문 참조 | — | 시험 없음(본문 미실행) — 조건만 평가: `TestA094ACancelledSellStillHoldsTheStopAfterTheProposalIsReleased`, `TestA094AYesterdaysCancelDoesNotHoldTodaysReusedOrder` |
| B6 | `if at 1762:3` | `if accepted {` | 원문 참조 | — | taken: `TestA094ACancelledSellStillHoldsTheStopAfterTheProposalIsReleased`, `TestA094ACancelledSellIsNotClearedUntilItsClosingRecord` 외 8 |
| B7 | `if at 1763:4` | `if !buy {` | 원문 참조 | — | taken: `TestA094ACancelledSellStillHoldsTheStopAfterTheProposalIsReleased`, `TestA094ACancelledSellIsNotClearedUntilItsClosingRecord` 외 6 |
| B8 | `if at 1768:3` | `if !buy && !withPending {` | 원문 참조 | — | taken: `TestA094AYesterdaysCancelDoesNotHoldTodaysReusedOrder`, `TestA094AnOwnSideSellDoesNotWithholdAStopWithoutAProposal` 외 1 |
| B9 | `if at 1773:3` | `if qerr != nil \|\| perr != nil {` | 원문 참조 | — | taken: `TestA198AnUnreadableWorkingOrderIsLoggedOnce` |
| B10 | `if at 1791:3` | `if err != nil {` | 원문 참조 | — | taken: `TestA198AnUnrecordableCancelDecisionIsLoggedOnce`, `TestA198OnlyTheCancelDecisionFailingStillWithholdsTheStop` |
| B11 | `if at 1807:3` | `if err != nil \|\| out.State != journal.StateConfirmed {` | 원문 참조 | — | taken: `TestA094AnOrdinaryDelayKeepsItsBody`, `TestA094ConsecutiveClearFailuresRaiseAnEarlierAlert` 외 16 |
| B12 | `if at 1813:3` | `if !buy {` | 원문 참조 | — | taken: `TestA094ACancelledSellStillHoldsTheStopAfterTheProposalIsReleased`, `TestA094AnotherIntentsCancelledSellStillHoldsTheStop` 외 21 |
| B13 | `if at 1819:2` | `if len(cancelledSells) > 0 {` | 원문 참조 | — | taken: `TestA094ACancelledSellStillHoldsTheStopAfterTheProposalIsReleased`, `TestA094AnotherIntentsCancelledSellStillHoldsTheStop` 외 21 |
| B14 | `if at 1825:2` | `if !res.cleared {` | 원문 참조 | return(L1826) | taken: `TestA094ACancelledSellStillHoldsTheStopAfterTheProposalIsReleased`, `TestA094AnotherIntentsCancelledSellStillHoldsTheStop` 외 41 |
| B15 | `if at 1828:2` | `if withPending && m.state.Pending() {` | 원문 참조 | — | taken: `TestA094ABlockedSenderDoesNotHoldAnotherStop`, `TestA094AnEpisodeIsOneRowAcrossRestarts` 외 8 |
| B16 | `if at 1829:3` | `if strings.TrimSpace(m.state.PendingIntentID) == "" {` | 원문 참조 | return(L1831) | 시험 없음(본문 미실행) — 조건만 평가: `TestA094ABlockedSenderDoesNotHoldAnotherStop`, `TestA094AnEpisodeIsOneRowAcrossRestarts` |
| B17 | `if at 1834:3` | `if err != nil {` | 원문 참조 | return(L1835) | 시험 없음(본문 미실행) — 조건만 평가: `TestA094ABlockedSenderDoesNotHoldAnotherStop`, `TestA094AnEpisodeIsOneRowAcrossRestarts` |
| B18 | `if at 1837:3` | `if !released {` | 원문 참조 | return(L1838) | taken: `TestA094ABlockedSenderDoesNotHoldAnotherStop`, `TestA094AnEpisodeIsOneRowAcrossRestarts` 외 6 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `o.opts.Journal.LiveOrdersForSymbol` | 기계 열거(post-edit) | 원문 L1733 참조 | AST L1733 |
| `fmt.Errorf` | 기계 열거(post-edit) | 원문 L1736 참조 | AST L1736 |
| `o.opts.Submit.UnsettledOnSymbol` | 기계 열거(post-edit) | 원문 L1738 참조 | AST L1738 |
| `len` | 기계 열거(post-edit) | 원문 L1742 참조 | AST L1742 |
| `onlyEngineCancelsInFlight` | 기계 열거(post-edit) | 원문 L1745 참조 | AST L1745 |
| `clearTargets` | 기계 열거(post-edit) | 원문 L1745 참조 | AST L1745 |
| `strings.EqualFold` | 기계 열거(post-edit) | 원문 L1750 참조 | AST L1750 |
| `strings.TrimSpace` | 기계 열거(post-edit) | 원문 L1750 참조 | AST L1750 |
| `o.opts.Journal.ConfirmedCancelOf` | 기계 열거(post-edit) | 원문 L1754 참조 | AST L1754 |
| `o.warnEpisode` | 기계 열거(post-edit) | 원문 L1756 참조 | AST L1756 |
| `o.noteClearCancelFailure` | 기계 열거(post-edit) | 원문 L1758 참조 | AST L1758 |
| `floatOf` | 기계 열거(post-edit) | 원문 L1771 참조 | AST L1771 |
| `workingOrderPrice` | 기계 열거(post-edit) | 원문 L1772 참조 | AST L1772 |
| `IssueReduction` | 기계 열거(post-edit) | 원문 L1781 참조 | AST L1781 |
| `strings.ToLower` | 기계 열거(post-edit) | 원문 L1784 참조 | AST L1784 |
| `strings.ToUpper` | 기계 열거(post-edit) | 원문 L1786 참조 | AST L1786 |
| `fmt.Sprintf` | 기계 열거(post-edit) | 원문 L1788 참조 | AST L1788 |
| `o.opts.Submit.Cancel` | 기계 열거(post-edit) | 원문 L1796 참조 | AST L1796 |
| `string` | 기계 열거(post-edit) | 원문 L1808 참조 | AST L1808 |
| `o.noteClearCancelConfirmed` | 기계 열거(post-edit) | 원문 L1812 참조 | AST L1812 |
| `o.closedOnReread` | 기계 열거(post-edit) | 원문 L1822 참조 | AST L1822 |
| `m.state.Pending` | 기계 열거(post-edit) | 원문 L1828 참조 | AST L1828 |
| `o.opts.Journal.ReleaseClearedExitProposal` | 기계 열거(post-edit) | 원문 L1833 참조 | AST L1833 |

## State mutations and fallbacks

- 이 번들은 편집 뒤 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a221 이 더한 것은 위 「a221 편집(실제)」 문단.

## Safety conclusion

- Safe edit boundary: 순회 안 B12 갈래의 표시 + 순회 뒤 · B13 앞의 재확인 블록(+ B16/B17 의 이미-풀림 처리, Pre-Edit 결정).
- High-risk impact: yes(치움 판정 → 손절 무장 여부 · 과매도 방지).
