# Branch Test Map: `ExitObserver.ObserveOnce`

- Source: `internal/app/engine/exitloop.go` (520-601) — 편집 뒤 판(a221 3.3 작업 트리 — GREEN ed3696411 + 계약 시험 갱신). AST branches 8.
- RED observed: 분기 단위 RED 없음 — a221 의 RED 는 시험 단위(`analysis/tdd/red.txt`), GREEN 은 `analysis/tdd/green.txt`. 아래 GREEN 열은 편집 뒤 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 533:2` | `if o.opts.SLO != nil && o.opts.SLO.FillDetectionBehind() {` | taken: `TestA111OneBatchAndFillDetectionPriorityRemainUnchanged`, `TestTheCycleYieldsToFillDetection` | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
| B2 | `if at 543:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestRunReportsAFailedCycle`, `TestRunSaysNothingAboutASuccessfulCycle` | 해당 없음(시험 단위 red.txt) | — |
| B3 | `if at 548:2` | `if len(states) == 0 {` | taken: `TestA150UnrecoverablePositionIsCountedAndWarned`, `TestTheWholeExitPathEndToEnd` 외 2 | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
| B4 | `if at 561:2` | `if err != nil {` | taken: `TestA092OutageTighteningRecordsWithoutSending`, `TestA092CredentialTighteningRecordsWithoutSending` 외 9 | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
| B5 | `range at 570:2` | `for _, state := range states {` | taken: `TestRunReportsAFailedCycle`, `TestRunSaysNothingAboutASuccessfulCycle` 외 253 | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
| B6 | `if at 572:3` | `if !ok {` | taken: `TestA111ValidSiblingIsJudgedWithoutLendingFreshnessToInvalidSymbol`, `TestA111FallbackObservationSourceIsDurableAndRestartMonotone` 외 5 | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
| B7 | `if at 580:3` | `if !o.quoteUsable(quote) {` | taken: `TestA091ALaterStopStillGoesOutInTheSameCycle`, `TestA111SlowFirstPositionExpiresLaterQuoteWithoutAbandoningStartedProtection` 외 1 | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
| B8 | `if at 589:3` | `if err := o.judge(ctx, state, quote, observation, &cycle); err != nil && cycle.Err == nil {` | taken: `TestRunReportsAFailedCycle`, `TestAFailedCycleAloneRaisesNoAlert` 외 15 | 해당 없음(시험 단위 red.txt) | PASS · taken(커버리지) |
