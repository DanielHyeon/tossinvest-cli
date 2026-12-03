# Branch Test Map: `NewContext`

- Source: `internal/app/engine/engine.go` (452-640) — 편집 전 판(Go 소스 = base `bad2ba5f5` 와 같은 바이트). AST branches 18.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`, 편집 전 HEAD).
- a218 의 새 시험(design 「시험」 1~20)은 3.1 RED 에서 이 표에 더함.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 454:2` | `if err != nil {` | taken: `TestNewRefusesWithoutCredentials`, `TestNewRefusesIncompleteCredentials` 외 1 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B2 | `if at 461:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheWholeExitPathEndToEnd`, `TestACrashBetweenArmingAndFillingResumesWithoutASecondOrder` | 해당 없음(편집 전) | — |
| B3 | `if at 465:2` | `if clk == nil {` | taken: `TestNewIgnoresOpenAPIConfigToggles`, `TestNewResolvesPathsFromConfigDir` 외 11 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B4 | `if at 479:2` | `if opts.Publisher != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheWholeExitPathEndToEnd`, `TestACrashBetweenArmingAndFillingResumesWithoutASecondOrder` | 해당 없음(편집 전) | — |
| B5 | `if at 487:2` | `if err := recordGateSettings(auditLog, gate, cfg.Engine.Adoption, notifications,` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheWholeExitPathEndToEnd`, `TestACrashBetweenArmingAndFillingResumesWithoutASecondOrder` | 해당 없음(편집 전) | — |
| B6 | `if at 496:2` | `if _, err := auditLog.RecordChange(audit.ActionExternalOppositeBuyCancel, "engine.cancel_external_opposite_buy",` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheWholeExitPathEndToEnd`, `TestACrashBetweenArmingAndFillingResumesWithoutASecondOrder` | 해당 없음(편집 전) | — |
| B7 | `if at 508:2` | `if err != nil {` | taken: `TestStartupRefusesWhenTheAccountCannotBeResolved` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B8 | `if at 515:2` | `if err != nil {` | taken: `TestStartupRefusesOnADisallowedFilesystem` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B9 | `if at 524:2` | `if err := bindApplyHooks(jrn, tradeOutcomeRefusalSink(opts.Logger)); err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheWholeExitPathEndToEnd`, `TestACrashBetweenArmingAndFillingResumesWithoutASecondOrder` | 해당 없음(편집 전) | — |
| B10 | `if at 531:2` | `if opts.BudgetFactory != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheWholeExitPathEndToEnd`, `TestACrashBetweenArmingAndFillingResumesWithoutASecondOrder` | 해당 없음(편집 전) | — |
| B11 | `if at 533:3` | `if err != nil {` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | 해당 없음(편집 전) | — |
| B12 | `if at 552:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheWholeExitPathEndToEnd`, `TestACrashBetweenArmingAndFillingResumesWithoutASecondOrder` | 해당 없음(편집 전) | — |
| B13 | `if at 567:2` | `if gate.Enabled && guardian == nil && !opts.disableProductionGuardian {` | taken: `TestA163TheAssembledObserverWritesItsLinesToTheDedicatedLogger`, `TestA163TheProductionAssemblyReadsTheLoadedToggle` 외 7 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B14 | `if at 569:3` | `if factory == nil {` | taken: `TestA163TheAssembledObserverWritesItsLinesToTheDedicatedLogger`, `TestA163TheProductionAssemblyReadsTheLoadedToggle` 외 7 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B15 | `if at 575:3` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA163TheAssembledObserverWritesItsLinesToTheDedicatedLogger`, `TestA163TheProductionAssemblyReadsTheLoadedToggle` | 해당 없음(편집 전) | — |
| B16 | `if at 597:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheWholeExitPathEndToEnd`, `TestACrashBetweenArmingAndFillingResumesWithoutASecondOrder` | 해당 없음(편집 전) | — |
| B17 | `if at 601:2` | `if !automation.RunsExitSide() { // a199: 청산 전용 기동도 Guardian 을 둠 — exit 관측이 그 위험 감소 발급을 씀` | taken: `TestTheWholeExitPathEndToEnd`, `TestACrashBetweenArmingAndFillingResumesWithoutASecondOrder` 외 13 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B18 | `if at 606:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheWholeExitPathEndToEnd`, `TestACrashBetweenArmingAndFillingResumesWithoutASecondOrder` | 해당 없음(편집 전) | — |
