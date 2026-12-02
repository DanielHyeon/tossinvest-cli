# Branch Test Map: `Console.handlePositionManagement`

- Source: `internal/console/position_policy.go` (223-338) — 편집 전 판(Go 소스 = base `dace86eac` 와 같은 바이트). AST branches 25.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`, 편집 전 HEAD).
- a217 의 새 시험(design §4 의 1~11)은 3.1 RED 에서 이 표에 더함.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 228:2` | `if c.opts.Settings == nil {` | taken: `TestPositionManagementIsInputFreeResponsiveAndExplicit`, `TestPositionPolicyTokenTamperAndCSRFFailBeforeCommander` 외 26 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B2 | `else at 230:9` | `} else if desired, verdict, err := c.opts.Settings.Load(); err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionManagementShowsActualDesiredEffectiveAndEscapedBlocks`, `TestPositionManagementKeepsEffectiveUnknownWhenRuntimeFails` | 해당 없음(편집 전) | — |
| B3 | `if at 230:9` | `} else if desired, verdict, err := c.opts.Settings.Load(); err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionManagementShowsActualDesiredEffectiveAndEscapedBlocks`, `TestPositionManagementKeepsEffectiveUnknownWhenRuntimeFails` | 해당 없음(편집 전) | — |
| B4 | `else at 232:9` | `} else {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionManagementShowsActualDesiredEffectiveAndEscapedBlocks`, `TestPositionManagementKeepsEffectiveUnknownWhenRuntimeFails` | 해당 없음(편집 전) | — |
| B5 | `if at 236:2` | `if c.opts.PositionPolicies == nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionManagementIsInputFreeResponsiveAndExplicit`, `TestPositionPolicyTokenTamperAndCSRFFailBeforeCommander` | 해당 없음(편집 전) | — |
| B6 | `if at 241:2` | `if runtimeErr != nil {` | taken: `TestPositionManagementKeepsEffectiveUnknownWhenRuntimeFails` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B7 | `else at 243:9` | `} else {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionManagementIsInputFreeResponsiveAndExplicit`, `TestPositionPolicyTokenTamperAndCSRFFailBeforeCommander` | 해당 없음(편집 전) | — |
| B8 | `range at 246:3` | `for _, block := range runtime.Blocks {` | taken: `TestPositionManagementShowsActualDesiredEffectiveAndEscapedBlocks`, `TestReleasedLifecycleWinsAcrossTradingViews` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B9 | `if at 251:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionManagementIsInputFreeResponsiveAndExplicit`, `TestPositionPolicyTokenTamperAndCSRFFailBeforeCommander` | 해당 없음(편집 전) | — |
| B10 | `if at 259:2` | `if exitJournal.Readable() {` | taken: `TestASuccessfulPolicyChangeDropsTheCachedReading`, `TestTheCommandScreenReadsTheEngineDirectly` 외 7 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B11 | `range at 260:3` | `for _, row := range exits {` | taken: `TestASuccessfulPolicyChangeDropsTheCachedReading`, `TestTheCommandScreenReadsTheEngineDirectly` 외 7 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B12 | `if at 269:2` | `if commander, ok := c.exitQuarantines(); ok {` | taken: `TestA111PositionManagementRechecksFreshnessAfterQuarantineRead`, `TestA111PositionManagementSamplesResponseTimeAfterMarkerRead` 외 9 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B13 | `if at 271:3` | `if quarantineErr != nil {` | taken: `TestAFailedQuarantineReadDoesNotBlankTheWholeScreen` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B14 | `range at 274:3` | `for _, row := range rows {` | taken: `TestTheConsoleOffersReleaseOnlyForAQuarantinedRow`, `TestTheReleasePreviewShowsWhatIsKeptAndWarnsAboutRequarantine` 외 5 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B15 | `range at 285:2` | `for _, state := range states {` | taken: `TestPositionManagementIsInputFreeResponsiveAndExplicit`, `TestPositionPolicyTokenTamperAndCSRFFailBeforeCommander` 외 28 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B16 | `if at 293:3` | `if !exitJournal.Readable() {` | taken: `TestPositionManagementIsInputFreeResponsiveAndExplicit`, `TestPositionPolicyTokenTamperAndCSRFFailBeforeCommander` 외 19 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B17 | `if at 299:3` | `if stored, ok := exitByPosition[state.PositionID]; ok && stored.HasExit &&` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionManagementIsInputFreeResponsiveAndExplicit`, `TestPositionPolicyTokenTamperAndCSRFFailBeforeCommander` | 해당 없음(편집 전) | — |
| B18 | `if at 304:4` | `if view.Snapshot != nil {` | taken: `TestA111ActualPositionsAndPositionManagementRoutesRenderTheSameFreshLine`, `TestA111PositionManagementRechecksFreshnessAfterQuarantineRead` 외 2 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B19 | `if at 310:3` | `if management.Block != nil {` | taken: `TestPositionManagementShowsActualDesiredEffectiveAndEscapedBlocks` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B20 | `if at 320:3` | `if quarantine, ok := quarantines[state.PositionID]; ok {` | taken: `TestTheConsoleOffersReleaseOnlyForAQuarantinedRow`, `TestTheReleasePreviewShowsWhatIsKeptAndWarnsAboutRequarantine` 외 5 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B21 | `if at 323:3` | `if state.Status == positionpolicy.StatusManaged {` | taken: `TestPositionManagementIsInputFreeResponsiveAndExplicit`, `TestPositionPolicyTokenTamperAndCSRFFailBeforeCommander` 외 25 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B22 | `else at 332:10` | `} else if state.Status == positionpolicy.StatusReleased && state.ExternalLifecycleEligible() {` | taken: `TestPositionPolicyReleaseCarriesEngineCapabilityAndCheckbox`, `TestPositionPolicyPreviewExplainsReleaseAndFreshReadoptSemantics` 외 2 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B23 | `range at 325:4` | `for _, policy := range exitpolicy.RegisteredCommonPolicies() {` | taken: `TestPositionManagementIsInputFreeResponsiveAndExplicit`, `TestPositionPolicyTokenTamperAndCSRFFailBeforeCommander` 외 25 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B24 | `if at 329:4` | `if state.ExternalLifecycleEligible() {` | taken: `TestPositionManagementIsInputFreeResponsiveAndExplicit`, `TestPositionPolicyTokenTamperAndCSRFFailBeforeCommander` 외 25 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B25 | `if at 332:10` | `} else if state.Status == positionpolicy.StatusReleased && state.ExternalLifecycleEligible() {` | taken: `TestPositionPolicyReleaseCarriesEngineCapabilityAndCheckbox`, `TestPositionPolicyPreviewExplainsReleaseAndFreshReadoptSemantics` 외 2 | 해당 없음(편집 전) | PASS · taken(커버리지) |
