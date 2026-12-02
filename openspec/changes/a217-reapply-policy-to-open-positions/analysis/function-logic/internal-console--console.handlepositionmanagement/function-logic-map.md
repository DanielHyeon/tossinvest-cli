# Function Logic Map: `Console.handlePositionManagement`

- Source: `internal/console/position_policy.go` (223-338)
- Qualified: `Console.handlePositionManagement`
- Revision: `current` — 편집 전 판(Go 소스 = base `dace86eac` 와 같은 바이트), `source_sha256` 287825beeac9e85d…
- AST evidence: `ast.json` — AST branches 25 · returns 2 · calls 58
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** `/position-management` 화면 조립: 편입 설정 · 대사 차단 · exit 줄 · 격리 · 행마다 정책 버튼(B21-B25).

**a217 편집 예정(design).** D7: MANAGED 편입 행만 REAPPLY 버튼(현재 effective 제외), 엔진 진입 행 정책 버튼 0 · 안내 문구, OVERRIDE · INHERIT 버튼 제거. 직접 시계 호출 추가 금지(a111 시험).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `state` | PositionPolicies 목록 | 엔진 RPC | B5-B7 |

불변식: 읽기 전용 화면, 버튼은 서명 token 만.

## Branches and early returns

Exact AST return positions: 238:3, 254:3

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 228:2` | `if c.opts.Settings == nil {` | 원문 참조(편집 전) | — | taken: `TestPositionManagementIsInputFreeResponsiveAndExplicit`, `TestPositionPolicyTokenTamperAndCSRFFailBeforeCommander` 외 26 |
| B2 | `else at 230:9` | `} else if desired, verdict, err := c.opts.Settings.Load(); err != nil {` | 원문 참조(편집 전) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionManagementShowsActualDesiredEffectiveAndEscapedBlocks`, `TestPositionManagementKeepsEffectiveUnknownWhenRuntimeFails` |
| B3 | `if at 230:9` | `} else if desired, verdict, err := c.opts.Settings.Load(); err != nil {` | 원문 참조(편집 전) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionManagementShowsActualDesiredEffectiveAndEscapedBlocks`, `TestPositionManagementKeepsEffectiveUnknownWhenRuntimeFails` |
| B4 | `else at 232:9` | `} else {` | 원문 참조(편집 전) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionManagementShowsActualDesiredEffectiveAndEscapedBlocks`, `TestPositionManagementKeepsEffectiveUnknownWhenRuntimeFails` |
| B5 | `if at 236:2` | `if c.opts.PositionPolicies == nil {` | 원문 참조(편집 전) | return(L238) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionManagementIsInputFreeResponsiveAndExplicit`, `TestPositionPolicyTokenTamperAndCSRFFailBeforeCommander` |
| B6 | `if at 241:2` | `if runtimeErr != nil {` | 원문 참조(편집 전) | — | taken: `TestPositionManagementKeepsEffectiveUnknownWhenRuntimeFails` |
| B7 | `else at 243:9` | `} else {` | 원문 참조(편집 전) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionManagementIsInputFreeResponsiveAndExplicit`, `TestPositionPolicyTokenTamperAndCSRFFailBeforeCommander` |
| B8 | `range at 246:3` | `for _, block := range runtime.Blocks {` | 원문 참조(편집 전) | — | taken: `TestPositionManagementShowsActualDesiredEffectiveAndEscapedBlocks`, `TestReleasedLifecycleWinsAcrossTradingViews` |
| B9 | `if at 251:2` | `if err != nil {` | 원문 참조(편집 전) | return(L254) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionManagementIsInputFreeResponsiveAndExplicit`, `TestPositionPolicyTokenTamperAndCSRFFailBeforeCommander` |
| B10 | `if at 259:2` | `if exitJournal.Readable() {` | 원문 참조(편집 전) | — | taken: `TestASuccessfulPolicyChangeDropsTheCachedReading`, `TestTheCommandScreenReadsTheEngineDirectly` 외 7 |
| B11 | `range at 260:3` | `for _, row := range exits {` | 원문 참조(편집 전) | — | taken: `TestASuccessfulPolicyChangeDropsTheCachedReading`, `TestTheCommandScreenReadsTheEngineDirectly` 외 7 |
| B12 | `if at 269:2` | `if commander, ok := c.exitQuarantines(); ok {` | 원문 참조(편집 전) | — | taken: `TestA111PositionManagementRechecksFreshnessAfterQuarantineRead`, `TestA111PositionManagementSamplesResponseTimeAfterMarkerRead` 외 9 |
| B13 | `if at 271:3` | `if quarantineErr != nil {` | 원문 참조(편집 전) | — | taken: `TestAFailedQuarantineReadDoesNotBlankTheWholeScreen` |
| B14 | `range at 274:3` | `for _, row := range rows {` | 원문 참조(편집 전) | — | taken: `TestTheConsoleOffersReleaseOnlyForAQuarantinedRow`, `TestTheReleasePreviewShowsWhatIsKeptAndWarnsAboutRequarantine` 외 5 |
| B15 | `range at 285:2` | `for _, state := range states {` | 원문 참조(편집 전) | — | taken: `TestPositionManagementIsInputFreeResponsiveAndExplicit`, `TestPositionPolicyTokenTamperAndCSRFFailBeforeCommander` 외 28 |
| B16 | `if at 293:3` | `if !exitJournal.Readable() {` | 원문 참조(편집 전) | — | taken: `TestPositionManagementIsInputFreeResponsiveAndExplicit`, `TestPositionPolicyTokenTamperAndCSRFFailBeforeCommander` 외 19 |
| B17 | `if at 299:3` | `if stored, ok := exitByPosition[state.PositionID]; ok && stored.HasExit &&` | 원문 참조(편집 전) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionManagementIsInputFreeResponsiveAndExplicit`, `TestPositionPolicyTokenTamperAndCSRFFailBeforeCommander` |
| B18 | `if at 304:4` | `if view.Snapshot != nil {` | 원문 참조(편집 전) | — | taken: `TestA111ActualPositionsAndPositionManagementRoutesRenderTheSameFreshLine`, `TestA111PositionManagementRechecksFreshnessAfterQuarantineRead` 외 2 |
| B19 | `if at 310:3` | `if management.Block != nil {` | 원문 참조(편집 전) | — | taken: `TestPositionManagementShowsActualDesiredEffectiveAndEscapedBlocks` |
| B20 | `if at 320:3` | `if quarantine, ok := quarantines[state.PositionID]; ok {` | 원문 참조(편집 전) | — | taken: `TestTheConsoleOffersReleaseOnlyForAQuarantinedRow`, `TestTheReleasePreviewShowsWhatIsKeptAndWarnsAboutRequarantine` 외 5 |
| B21 | `if at 323:3` | `if state.Status == positionpolicy.StatusManaged {` | 원문 참조(편집 전) | — | taken: `TestPositionManagementIsInputFreeResponsiveAndExplicit`, `TestPositionPolicyTokenTamperAndCSRFFailBeforeCommander` 외 25 |
| B22 | `else at 332:10` | `} else if state.Status == positionpolicy.StatusReleased && state.ExternalLifecycleEligible() {` | 원문 참조(편집 전) | — | taken: `TestPositionPolicyReleaseCarriesEngineCapabilityAndCheckbox`, `TestPositionPolicyPreviewExplainsReleaseAndFreshReadoptSemantics` 외 2 |
| B23 | `range at 325:4` | `for _, policy := range exitpolicy.RegisteredCommonPolicies() {` | 원문 참조(편집 전) | — | taken: `TestPositionManagementIsInputFreeResponsiveAndExplicit`, `TestPositionPolicyTokenTamperAndCSRFFailBeforeCommander` 외 25 |
| B24 | `if at 329:4` | `if state.ExternalLifecycleEligible() {` | 원문 참조(편집 전) | — | taken: `TestPositionManagementIsInputFreeResponsiveAndExplicit`, `TestPositionPolicyTokenTamperAndCSRFFailBeforeCommander` 외 25 |
| B25 | `if at 332:10` | `} else if state.Status == positionpolicy.StatusReleased && state.ExternalLifecycleEligible() {` | 원문 참조(편집 전) | — | taken: `TestPositionPolicyReleaseCarriesEngineCapabilityAndCheckbox`, `TestPositionPolicyPreviewExplainsReleaseAndFreshReadoptSemantics` 외 2 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `c.chromeOnRequest` | 기계 열거(pre-edit) | 원문 L225 참조 | AST L225 |
| `Get` | 기계 열거(pre-edit) | 원문 L226 참조 | AST L226 |
| `r.URL.Query` | 기계 열거(pre-edit) | 원문 L226 참조 | AST L226 |
| `positionpolicy.Descriptor` | 기계 열거(pre-edit) | 원문 L226 참조 | AST L226 |
| `c.opts.Settings.Load` | 기계 열거(pre-edit) | 원문 L230 참조 | AST L230 |
| `err.Error` | 기계 열거(pre-edit) | 원문 L231 참조 | AST L231 |
| `desiredAdoptionSettingsDisplay` | 기계 열거(pre-edit) | 원문 L233 참조 | AST L233 |
| `c.render` | 기계 열거(pre-edit) | 원문 L237 참조 | AST L237 |
| `c.opts.PositionPolicies.Runtime` | 기계 열거(pre-edit) | 원문 L240 참조 | AST L240 |
| `r.Context` | 기계 열거(pre-edit) | 원문 L240 참조 | AST L240 |
| `runtimeErr.Error` | 기계 열거(pre-edit) | 원문 L242 참조 | AST L242 |
| `adoptionSettingsDisplay` | 기계 열거(pre-edit) | 원문 L244 참조 | AST L244 |
| `append` | 기계 열거(pre-edit) | 원문 L247 참조 | AST L247 |
| `newReconcileBlockView` | 기계 열거(pre-edit) | 원문 L247 참조 | AST L247 |
| `c.now` | 기계 열거(pre-edit) | 원문 L247 참조 | AST L247 |
| `c.opts.PositionPolicies.List` | 기계 열거(pre-edit) | 원문 L250 참조 | AST L250 |
| `c.livePositions` | 기계 열거(pre-edit) | 원문 L256 참조 | AST L256 |
| `make` | 기계 열거(pre-edit) | 원문 L258 참조 | AST L258 |
| `len` | 기계 열거(pre-edit) | 원문 L258 참조 | AST L258 |
| `exitJournal.Readable` | 기계 열거(pre-edit) | 원문 L259 참조 | AST L259 |
| `strings.TrimSpace` | 기계 열거(pre-edit) | 원문 L261 참조 | AST L261 |
| `c.holdingNames` | 기계 열거(pre-edit) | 원문 L264 참조 | AST L264 |
| `c.exitQuarantines` | 기계 열거(pre-edit) | 원문 L269 참조 | AST L269 |
| `commander.Quarantines` | 기계 열거(pre-edit) | 원문 L270 참조 | AST L270 |
| `quarantineErr.Error` | 기계 열거(pre-edit) | 원문 L272 참조 | AST L272 |
| `c.readProtectionMarker` | 기계 열거(pre-edit) | 원문 L282 참조 | AST L282 |
| `protectionLivenessAt` | 기계 열거(pre-edit) | 원문 L284 참조 | AST L284 |
| `positionpolicy.ProjectManagement` | 기계 열거(pre-edit) | 원문 L286 참조 | AST L286 |
| `symbolKey` | 기계 열거(pre-edit) | 원문 L297 참조 | AST L297 |
| `operatorview.BuildExitLine` | 기계 열거(pre-edit) | 원문 L298 참조 | AST L298 |
| `exitFreshness` | 기계 열거(pre-edit) | 원문 L301 참조 | AST L301 |
| `c.newQuarantineBadge` | 기계 열거(pre-edit) | 원문 L321 참조 | AST L321 |
| `c.policyAction` | 기계 열거(pre-edit) | 원문 L324 참조 | AST L324 |
| `exitpolicy.RegisteredCommonPolicies` | 기계 열거(pre-edit) | 원문 L325 참조 | AST L325 |
| `state.ExternalLifecycleEligible` | 기계 열거(pre-edit) | 원문 L329 참조 | AST L329 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a217 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: B21-B25 버튼 갈래.
- High-risk impact: 간접(운영자가 누를 명령 노출).
