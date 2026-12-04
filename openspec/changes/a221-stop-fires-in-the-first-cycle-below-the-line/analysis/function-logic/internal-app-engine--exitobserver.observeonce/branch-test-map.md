# Branch Test Map: `ExitObserver.ObserveOnce`

- Source: `internal/app/engine/exitloop.go` (515-594) — 편집 전 판(Go 소스 = base `412636f8d` 와 같은 바이트). AST branches 8.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`, 편집 전 HEAD).
- a221 의 새 시험(design 「시험」 1~10)은 3.1 RED 에서 이 표에 더함.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 528:2` | `if o.opts.SLO != nil && o.opts.SLO.FillDetectionBehind() {` | taken: `TestA111OneBatchAndFillDetectionPriorityRemainUnchanged`, `TestTheCycleYieldsToFillDetection` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B2 | `if at 538:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestRunReportsAFailedCycle`, `TestRunSaysNothingAboutASuccessfulCycle` | 해당 없음(편집 전) | — |
| B3 | `if at 543:2` | `if len(states) == 0 {` | taken: `TestA150UnrecoverablePositionIsCountedAndWarned`, `TestTheWholeExitPathEndToEnd` 외 2 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B4 | `if at 556:2` | `if err != nil {` | taken: `TestA092OutageTighteningRecordsWithoutSending`, `TestA092CredentialTighteningRecordsWithoutSending` 외 9 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B5 | `range at 565:2` | `for _, state := range states {` | taken: `TestRunReportsAFailedCycle`, `TestRunSaysNothingAboutASuccessfulCycle` 외 238 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B6 | `if at 567:3` | `if !ok {` | taken: `TestA111ValidSiblingIsJudgedWithoutLendingFreshnessToInvalidSymbol`, `TestA111FallbackObservationSourceIsDurableAndRestartMonotone` 외 3 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B7 | `if at 575:3` | `if !o.quoteUsable(quote) {` | taken: `TestA091ALaterStopStillGoesOutInTheSameCycle`, `TestA111SlowFirstPositionExpiresLaterQuoteWithoutAbandoningStartedProtection` 외 1 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B8 | `if at 584:3` | `if err := o.judge(ctx, state, quote, observation, &cycle); err != nil && cycle.Err == nil {` | taken: `TestRunReportsAFailedCycle`, `TestAFailedCycleAloneRaisesNoAlert` 외 15 | 해당 없음(편집 전) | PASS · taken(커버리지) |
