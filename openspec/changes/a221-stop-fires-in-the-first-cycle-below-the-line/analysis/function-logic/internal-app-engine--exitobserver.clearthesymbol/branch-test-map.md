# Branch Test Map: `ExitObserver.clearTheSymbol`

- Source: `internal/app/engine/exitloop.go` (1722-1824) — 편집 전 판(Go 소스 = base `412636f8d` 와 같은 바이트). AST branches 17.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`, 편집 전 HEAD).
- a221 의 새 시험(design 「시험」 1~10)은 3.1 RED 에서 이 표에 더함.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 1725:2` | `if err != nil {` | taken: `TestA094AListReadFailureIsAnErrorAsBefore` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B2 | `if at 1729:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestAReJudgementNeverWithholdsAStop`, `TestA087EligibleLowerLimitReachesPlaceIntentAsLimit` | 해당 없음(편집 전) | — |
| B3 | `if at 1732:2` | `if len(unsettled) > 0 {` | taken: `TestA094AnotherIntentInFlightStopsTheArmReleaseLoop`, `TestA094AnInFlightEngineCancelIsNotCountedButAnInDoubtOneIs` 외 3 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B4 | `range at 1738:2` | `for _, order := range live {` | taken: `TestA094ACancelledSellStillHoldsTheStopAfterTheProposalIsReleased`, `TestA094AYesterdaysCancelDoesNotHoldTodaysReusedOrder` 외 38 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B5 | `if at 1744:3` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA094ACancelledSellStillHoldsTheStopAfterTheProposalIsReleased`, `TestA094AYesterdaysCancelDoesNotHoldTodaysReusedOrder` | 해당 없음(편집 전) | — |
| B6 | `if at 1751:3` | `if accepted {` | taken: `TestA094ACancelledSellStillHoldsTheStopAfterTheProposalIsReleased`, `TestA094ACancelledSellIsNotClearedUntilItsClosingRecord` 외 7 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B7 | `if at 1752:4` | `if !buy {` | taken: `TestA094ACancelledSellStillHoldsTheStopAfterTheProposalIsReleased`, `TestA094ACancelledSellIsNotClearedUntilItsClosingRecord` 외 5 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B8 | `if at 1757:3` | `if !buy && !withPending {` | taken: `TestA094AYesterdaysCancelDoesNotHoldTodaysReusedOrder`, `TestA094AnOwnSideSellDoesNotWithholdAStopWithoutAProposal` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B9 | `if at 1762:3` | `if qerr != nil \|\| perr != nil {` | taken: `TestA198AnUnreadableWorkingOrderIsLoggedOnce` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B10 | `if at 1780:3` | `if err != nil {` | taken: `TestA198AnUnrecordableCancelDecisionIsLoggedOnce`, `TestA198OnlyTheCancelDecisionFailingStillWithholdsTheStop` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B11 | `if at 1796:3` | `if err != nil \|\| out.State != journal.StateConfirmed {` | taken: `TestA094AnOrdinaryDelayKeepsItsBody`, `TestA094ConsecutiveClearFailuresRaiseAnEarlierAlert` 외 15 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B12 | `if at 1802:3` | `if !buy {` | taken: `TestA094ACancelledSellStillHoldsTheStopAfterTheProposalIsReleased`, `TestA094AnotherIntentsCancelledSellStillHoldsTheStop` 외 8 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B13 | `if at 1807:2` | `if !res.cleared {` | taken: `TestA094ACancelledSellStillHoldsTheStopAfterTheProposalIsReleased`, `TestA094AnotherIntentsCancelledSellStillHoldsTheStop` 외 28 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B14 | `if at 1810:2` | `if withPending && m.state.Pending() {` | taken: `TestA094ABlockedSenderDoesNotHoldAnotherStop`, `TestA094AnEpisodeIsOneRowAcrossRestarts` 외 7 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B15 | `if at 1811:3` | `if strings.TrimSpace(m.state.PendingIntentID) == "" {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA094ABlockedSenderDoesNotHoldAnotherStop`, `TestA094AnEpisodeIsOneRowAcrossRestarts` | 해당 없음(편집 전) | — |
| B16 | `if at 1816:3` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA094ABlockedSenderDoesNotHoldAnotherStop`, `TestA094AnEpisodeIsOneRowAcrossRestarts` | 해당 없음(편집 전) | — |
| B17 | `if at 1819:3` | `if !released {` | taken: `TestA094ABlockedSenderDoesNotHoldAnotherStop`, `TestA094AnEpisodeIsOneRowAcrossRestarts` 외 6 | 해당 없음(편집 전) | PASS · taken(커버리지) |
