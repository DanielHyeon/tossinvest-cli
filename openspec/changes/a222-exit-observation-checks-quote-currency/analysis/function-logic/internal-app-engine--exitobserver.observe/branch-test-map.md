# Branch Test Map: `ExitObserver.observe`

- Source: `internal/app/engine/exitloop.go` (915-986) — 편집 전 판(Go 소스 = base `412636f8d` 와 같은 바이트). AST branches 15.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`, 편집 전 HEAD).
- a222 의 새 시험(design 「시험」 1~6)은 3.1 RED 에서 이 표에 더함.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 922:3` | `if qerr != nil {` | taken: `TestAFailedObservationHoldsTheJudgement`, `TestASustainedOutageBlocksEntriesAndAlertsOnce` 외 8 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B2 | `range at 931:3` | `for _, symbol := range symbols {` | taken: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` 외 90 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B3 | `range at 935:3` | `for _, q := range quotes {` | taken: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` 외 90 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B4 | `if at 937:4` | `if _, needed := wanted[symbol]; !needed \|\| q.Last <= 0 \|\| math.IsNaN(q.Last) \|\| math.IsInf(q.Last, 0) {` | taken: `TestAQuoteWithNoLastTradeIsNotAnObservation`, `TestA090R1AZeroQuoteSiblingIsCountedAndLoggedAtNormalGrade` 외 5 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B5 | `if at 941:4` | `if q.FetchedAt.IsZero() {` | taken: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` 외 76 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B6 | `else at 944:11` | `} else if effectiveAt.After(validatedAt) \|\|` | 시험 없음(본문 미실행) — 조건만 평가: `TestA111UnchangedFirstRatchetQuoteCreatesOneEvaluatedSnapshotWithoutSideEffects`, `TestA111AutomaticallyAdoptedCommonLadderEvaluatesItsUnchangedFirstQuote` | 해당 없음(편집 전) | — |
| B7 | `if at 944:11` | `} else if effectiveAt.After(validatedAt) \|\|` | taken: `TestA111QuoteEvidenceUsesOnePostBatchClockAndNeverFallsBackFromBadOfficialTime`, `TestA111InvalidQuoteNeverRefreshesAnEvaluatedSnapshot` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B8 | `if at 951:3` | `if len(next) == 0 {` | taken: `TestAQuoteWithNoLastTradeIsNotAnObservation`, `TestA111QuoteEvidenceUsesOnePostBatchClockAndNeverFallsBackFromBadOfficialTime` 외 3 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B9 | `if at 957:2` | `if err != nil {` | taken: `TestAFailedObservationHoldsTheJudgement`, `TestAQuoteWithNoLastTradeIsNotAnObservation` 외 13 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B10 | `if at 960:2` | `if needsFallback {` | taken: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` 외 76 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B11 | `if at 966:3` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` | 해당 없음(편집 전) | — |
| B12 | `for at 969:3` | `for {` | taken: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` 외 76 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B13 | `if at 971:4` | `if current >= maximum \|\| o.observationSequence.CompareAndSwap(current, maximum) {` | taken: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` 외 76 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B14 | `range at 977:3` | `for symbol, quote := range out {` | taken: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` 외 76 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B15 | `if at 978:4` | `if quote.Source != "" {` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` | 해당 없음(편집 전) | — |
