# Branch Test Map: `ExitObserver.clearTheSymbol`

- Source: `internal/app/engine/exitloop.go` (1732-1842) — 편집 뒤 판(a221 3.3 작업 트리 — GREEN ed3696411 + 계약 시험 갱신). AST branches 18.
- RED observed: 분기 단위 RED 없음 — a221 의 RED 는 시험 단위(`analysis/tdd/red.txt`), GREEN 은 `analysis/tdd/green.txt`. 아래 GREEN 열은 편집 뒤 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 1735:2` | `if err != nil {` | taken: `TestA094AListReadFailureIsAnErrorAsBefore` | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
| B2 | `if at 1739:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestAReJudgementNeverWithholdsAStop`, `TestA087EligibleLowerLimitReachesPlaceIntentAsLimit` | 해당 없음(시험 단위 red.txt) | — |
| B3 | `if at 1742:2` | `if len(unsettled) > 0 {` | taken: `TestA094AnotherIntentInFlightStopsTheArmReleaseLoop`, `TestA094AnInFlightEngineCancelIsNotCountedButAnInDoubtOneIs` 외 4 | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
| B4 | `range at 1749:2` | `for _, order := range live {` | taken: `TestA094ACancelledSellStillHoldsTheStopAfterTheProposalIsReleased`, `TestA094AYesterdaysCancelDoesNotHoldTodaysReusedOrder` 외 52 | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
| B5 | `if at 1755:3` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA094ACancelledSellStillHoldsTheStopAfterTheProposalIsReleased`, `TestA094AYesterdaysCancelDoesNotHoldTodaysReusedOrder` | 해당 없음(시험 단위 red.txt) | — |
| B6 | `if at 1762:3` | `if accepted {` | taken: `TestA094ACancelledSellStillHoldsTheStopAfterTheProposalIsReleased`, `TestA094ACancelledSellIsNotClearedUntilItsClosingRecord` 외 8 | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
| B7 | `if at 1763:4` | `if !buy {` | taken: `TestA094ACancelledSellStillHoldsTheStopAfterTheProposalIsReleased`, `TestA094ACancelledSellIsNotClearedUntilItsClosingRecord` 외 6 | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
| B8 | `if at 1768:3` | `if !buy && !withPending {` | taken: `TestA094AYesterdaysCancelDoesNotHoldTodaysReusedOrder`, `TestA094AnOwnSideSellDoesNotWithholdAStopWithoutAProposal` 외 1 | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
| B9 | `if at 1773:3` | `if qerr != nil \|\| perr != nil {` | taken: `TestA198AnUnreadableWorkingOrderIsLoggedOnce` | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
| B10 | `if at 1791:3` | `if err != nil {` | taken: `TestA198AnUnrecordableCancelDecisionIsLoggedOnce`, `TestA198OnlyTheCancelDecisionFailingStillWithholdsTheStop` | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
| B11 | `if at 1807:3` | `if err != nil \|\| out.State != journal.StateConfirmed {` | taken: `TestA094AnOrdinaryDelayKeepsItsBody`, `TestA094ConsecutiveClearFailuresRaiseAnEarlierAlert` 외 16 | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
| B12 | `if at 1813:3` | `if !buy {` | taken: `TestA094ACancelledSellStillHoldsTheStopAfterTheProposalIsReleased`, `TestA094AnotherIntentsCancelledSellStillHoldsTheStop` 외 21 | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
| B13 | `if at 1819:2` | `if len(cancelledSells) > 0 {` | taken: `TestA094ACancelledSellStillHoldsTheStopAfterTheProposalIsReleased`, `TestA094AnotherIntentsCancelledSellStillHoldsTheStop` 외 21 | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
| B14 | `if at 1825:2` | `if !res.cleared {` | taken: `TestA094ACancelledSellStillHoldsTheStopAfterTheProposalIsReleased`, `TestA094AnotherIntentsCancelledSellStillHoldsTheStop` 외 41 | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
| B15 | `if at 1828:2` | `if withPending && m.state.Pending() {` | taken: `TestA094ABlockedSenderDoesNotHoldAnotherStop`, `TestA094AnEpisodeIsOneRowAcrossRestarts` 외 8 | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
| B16 | `if at 1829:3` | `if strings.TrimSpace(m.state.PendingIntentID) == "" {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA094ABlockedSenderDoesNotHoldAnotherStop`, `TestA094AnEpisodeIsOneRowAcrossRestarts` | 해당 없음(시험 단위 red.txt) | — |
| B17 | `if at 1834:3` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA094ABlockedSenderDoesNotHoldAnotherStop`, `TestA094AnEpisodeIsOneRowAcrossRestarts` | 해당 없음(시험 단위 red.txt) | — |
| B18 | `if at 1837:3` | `if !released {` | taken: `TestA094ABlockedSenderDoesNotHoldAnotherStop`, `TestA094AnEpisodeIsOneRowAcrossRestarts` 외 6 | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
