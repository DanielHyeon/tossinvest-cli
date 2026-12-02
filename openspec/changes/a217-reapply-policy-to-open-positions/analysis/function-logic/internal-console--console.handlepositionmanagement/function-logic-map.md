# Function Logic Map: `Console.handlePositionManagement`

- Source: `internal/console/position_policy.go` (228-341)
- Qualified: `Console.handlePositionManagement`
- Revision: `current` — 편집 후 판(a217 GREEN, HEAD `14e2308b3` + 작업 트리), `source_sha256` cd0403d345172ed8…
- AST evidence: `ast.json` — AST branches 24 · returns 2 · calls 54
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.

**역할.** `/position-management` 화면 조립: 편입 설정 · 대사 차단 · exit 줄 · 격리 · 행마다 정책 버튼(B21-B25).

**a217 편집(반영 — design 근거).** 행 action 블록: INHERIT · OVERRIDE 버튼 제거, `c.reapplyActions`(새 파일)로 REAPPLY 버튼 · 사유 줄, RELEASE 는 그대로.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `state` | PositionPolicies 목록 | 엔진 RPC | B5-B7 |

불변식: 읽기 전용 화면, 버튼은 서명 token 만.

## Branches and early returns

Exact AST return positions: 243:3, 259:3

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 233:2` | `if c.opts.Settings == nil {` | 원문 참조(편집 후) | — | taken: `TestPositionManagementIsInputFreeResponsiveAndExplicit`, `TestPositionPolicyTokenTamperAndCSRFFailBeforeCommander` 외 29 |
| B2 | `else at 235:9` | `} else if desired, verdict, err := c.opts.Settings.Load(); err != nil {` | 원문 참조(편집 후) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionManagementShowsActualDesiredEffectiveAndEscapedBlocks`, `TestPositionManagementKeepsEffectiveUnknownWhenRuntimeFails` |
| B3 | `if at 235:9` | `} else if desired, verdict, err := c.opts.Settings.Load(); err != nil {` | 원문 참조(편집 후) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionManagementShowsActualDesiredEffectiveAndEscapedBlocks`, `TestPositionManagementKeepsEffectiveUnknownWhenRuntimeFails` |
| B4 | `else at 237:9` | `} else {` | 원문 참조(편집 후) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionManagementShowsActualDesiredEffectiveAndEscapedBlocks`, `TestPositionManagementKeepsEffectiveUnknownWhenRuntimeFails` |
| B5 | `if at 241:2` | `if c.opts.PositionPolicies == nil {` | 원문 참조(편집 후) | return(L243) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionManagementIsInputFreeResponsiveAndExplicit`, `TestPositionPolicyTokenTamperAndCSRFFailBeforeCommander` |
| B6 | `if at 246:2` | `if runtimeErr != nil {` | 원문 참조(편집 후) | — | taken: `TestPositionManagementKeepsEffectiveUnknownWhenRuntimeFails` |
| B7 | `else at 248:9` | `} else {` | 원문 참조(편집 후) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionManagementIsInputFreeResponsiveAndExplicit`, `TestPositionPolicyTokenTamperAndCSRFFailBeforeCommander` |
| B8 | `range at 251:3` | `for _, block := range runtime.Blocks {` | 원문 참조(편집 후) | — | taken: `TestPositionManagementShowsActualDesiredEffectiveAndEscapedBlocks`, `TestReleasedLifecycleWinsAcrossTradingViews` |
| B9 | `if at 256:2` | `if err != nil {` | 원문 참조(편집 후) | return(L259) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionManagementIsInputFreeResponsiveAndExplicit`, `TestPositionPolicyTokenTamperAndCSRFFailBeforeCommander` |
| B10 | `if at 264:2` | `if exitJournal.Readable() {` | 원문 참조(편집 후) | — | taken: `TestPositionPolicyStaleReturns412AndNeverRetries`, `TestPositionPolicyBrowserCarriesOnlyOpaqueEngineCapabilityAtApply` 외 12 |
| B11 | `range at 265:3` | `for _, row := range exits {` | 원문 참조(편집 후) | — | taken: `TestPositionPolicyStaleReturns412AndNeverRetries`, `TestPositionPolicyBrowserCarriesOnlyOpaqueEngineCapabilityAtApply` 외 12 |
| B12 | `if at 274:2` | `if commander, ok := c.exitQuarantines(); ok {` | 원문 참조(편집 후) | — | taken: `TestA111PositionManagementRechecksFreshnessAfterQuarantineRead`, `TestA111PositionManagementSamplesResponseTimeAfterMarkerRead` 외 9 |
| B13 | `if at 276:3` | `if quarantineErr != nil {` | 원문 참조(편집 후) | — | taken: `TestAFailedQuarantineReadDoesNotBlankTheWholeScreen` |
| B14 | `range at 279:3` | `for _, row := range rows {` | 원문 참조(편집 후) | — | taken: `TestTheConsoleOffersReleaseOnlyForAQuarantinedRow`, `TestTheReleasePreviewShowsWhatIsKeptAndWarnsAboutRequarantine` 외 5 |
| B15 | `range at 290:2` | `for _, state := range states {` | 원문 참조(편집 후) | — | taken: `TestPositionManagementIsInputFreeResponsiveAndExplicit`, `TestPositionPolicyTokenTamperAndCSRFFailBeforeCommander` 외 31 |
| B16 | `if at 298:3` | `if !exitJournal.Readable() {` | 원문 참조(편집 후) | — | taken: `TestPositionManagementIsInputFreeResponsiveAndExplicit`, `TestPositionPolicyTokenTamperAndCSRFFailBeforeCommander` 외 17 |
| B17 | `if at 304:3` | `if stored, ok := exitByPosition[state.PositionID]; ok && stored.HasExit &&` | 원문 참조(편집 후) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionManagementIsInputFreeResponsiveAndExplicit`, `TestPositionPolicyTokenTamperAndCSRFFailBeforeCommander` |
| B18 | `if at 309:4` | `if view.Snapshot != nil {` | 원문 참조(편집 후) | — | taken: `TestA111ActualPositionsAndPositionManagementRoutesRenderTheSameFreshLine`, `TestA111PositionManagementRechecksFreshnessAfterQuarantineRead` 외 2 |
| B19 | `if at 315:3` | `if management.Block != nil {` | 원문 참조(편집 후) | — | taken: `TestPositionManagementShowsActualDesiredEffectiveAndEscapedBlocks` |
| B20 | `if at 325:3` | `if quarantine, ok := quarantines[state.PositionID]; ok {` | 원문 참조(편집 후) | — | taken: `TestTheConsoleOffersReleaseOnlyForAQuarantinedRow`, `TestTheReleasePreviewShowsWhatIsKeptAndWarnsAboutRequarantine` 외 5 |
| B21 | `if at 328:3` | `if state.Status == positionpolicy.StatusManaged {` | 원문 참조(편집 후) | — | taken: `TestPositionManagementIsInputFreeResponsiveAndExplicit`, `TestPositionPolicyTokenTamperAndCSRFFailBeforeCommander` 외 28 |
| B22 | `else at 335:10` | `} else if state.Status == positionpolicy.StatusReleased && state.ExternalLifecycleEligible() {` | 원문 참조(편집 후) | — | taken: `TestPositionPolicyReleaseCarriesEngineCapabilityAndCheckbox`, `TestPositionPolicyPreviewExplainsReleaseAndFreshReadoptSemantics` 외 2 |
| B23 | `if at 332:4` | `if state.ExternalLifecycleEligible() {` | 원문 참조(편집 후) | — | taken: `TestPositionManagementIsInputFreeResponsiveAndExplicit`, `TestPositionPolicyTokenTamperAndCSRFFailBeforeCommander` 외 28 |
| B24 | `if at 335:10` | `} else if state.Status == positionpolicy.StatusReleased && state.ExternalLifecycleEligible() {` | 원문 참조(편집 후) | — | taken: `TestPositionPolicyReleaseCarriesEngineCapabilityAndCheckbox`, `TestPositionPolicyPreviewExplainsReleaseAndFreshReadoptSemantics` 외 2 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `c.chromeOnRequest` | 기계 열거(post-edit) | 원문 L230 참조 | AST L230 |
| `Get` | 기계 열거(post-edit) | 원문 L231 참조 | AST L231 |
| `r.URL.Query` | 기계 열거(post-edit) | 원문 L231 참조 | AST L231 |
| `positionpolicy.Descriptor` | 기계 열거(post-edit) | 원문 L231 참조 | AST L231 |
| `c.opts.Settings.Load` | 기계 열거(post-edit) | 원문 L235 참조 | AST L235 |
| `err.Error` | 기계 열거(post-edit) | 원문 L236 참조 | AST L236 |
| `desiredAdoptionSettingsDisplay` | 기계 열거(post-edit) | 원문 L238 참조 | AST L238 |
| `c.render` | 기계 열거(post-edit) | 원문 L242 참조 | AST L242 |
| `c.opts.PositionPolicies.Runtime` | 기계 열거(post-edit) | 원문 L245 참조 | AST L245 |
| `r.Context` | 기계 열거(post-edit) | 원문 L245 참조 | AST L245 |
| `runtimeErr.Error` | 기계 열거(post-edit) | 원문 L247 참조 | AST L247 |
| `adoptionSettingsDisplay` | 기계 열거(post-edit) | 원문 L249 참조 | AST L249 |
| `append` | 기계 열거(post-edit) | 원문 L252 참조 | AST L252 |
| `newReconcileBlockView` | 기계 열거(post-edit) | 원문 L252 참조 | AST L252 |
| `c.now` | 기계 열거(post-edit) | 원문 L252 참조 | AST L252 |
| `c.opts.PositionPolicies.List` | 기계 열거(post-edit) | 원문 L255 참조 | AST L255 |
| `c.livePositions` | 기계 열거(post-edit) | 원문 L261 참조 | AST L261 |
| `make` | 기계 열거(post-edit) | 원문 L263 참조 | AST L263 |
| `len` | 기계 열거(post-edit) | 원문 L263 참조 | AST L263 |
| `exitJournal.Readable` | 기계 열거(post-edit) | 원문 L264 참조 | AST L264 |
| `strings.TrimSpace` | 기계 열거(post-edit) | 원문 L266 참조 | AST L266 |
| `c.holdingNames` | 기계 열거(post-edit) | 원문 L269 참조 | AST L269 |
| `c.exitQuarantines` | 기계 열거(post-edit) | 원문 L274 참조 | AST L274 |
| `commander.Quarantines` | 기계 열거(post-edit) | 원문 L275 참조 | AST L275 |
| `quarantineErr.Error` | 기계 열거(post-edit) | 원문 L277 참조 | AST L277 |
| `c.readProtectionMarker` | 기계 열거(post-edit) | 원문 L287 참조 | AST L287 |
| `protectionLivenessAt` | 기계 열거(post-edit) | 원문 L289 참조 | AST L289 |
| `positionpolicy.ProjectManagement` | 기계 열거(post-edit) | 원문 L291 참조 | AST L291 |
| `symbolKey` | 기계 열거(post-edit) | 원문 L302 참조 | AST L302 |
| `operatorview.BuildExitLine` | 기계 열거(post-edit) | 원문 L303 참조 | AST L303 |
| `exitFreshness` | 기계 열거(post-edit) | 원문 L306 참조 | AST L306 |
| `c.newQuarantineBadge` | 기계 열거(post-edit) | 원문 L326 참조 | AST L326 |
| `c.reapplyActions` | 기계 열거(post-edit) | 원문 L331 참조 | AST L331 |
| `state.ExternalLifecycleEligible` | 기계 열거(post-edit) | 원문 L332 참조 | AST L332 |
| `c.policyAction` | 기계 열거(post-edit) | 원문 L333 참조 | AST L333 |

## State mutations and fallbacks

- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문 · 호출 표와 소스의 a217 한글 주석이 정본. 편집 전 판은 git 이력(커밋 43ecf88c3).

## Safety conclusion

- Safe edit boundary: B21-B25 버튼 갈래.
- High-risk impact: 간접(운영자가 누를 명령 노출).
