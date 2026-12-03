# Branch Test Map: `NewContext`

- Source: `internal/app/engine/engine.go` (454-647) — 편집 후 판(a218 GREEN, HEAD `5f7fc848a` + 작업 트리). AST branches 19.
- RED observed: 그 분기를 타는 시험 중 `analysis/tdd/red.txt` 에 FAIL 로 적힌 a218 시험이 있으면 그 이름, 없으면 기존 동작(RED 대상 아님). GREEN 은 편집 후 커버리지 실측(`analysis/harness/btm-coverage-post.json` · `.log`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 456:2` | `if err != nil {` | taken: `TestNewRefusesWithoutCredentials`, `TestNewRefusesIncompleteCredentials` 외 1 | —(기존 동작 · RED 대상 아님) | PASS · taken(커버리지) |
| B2 | `if at 463:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheWholeExitPathEndToEnd`, `TestACrashBetweenArmingAndFillingResumesWithoutASecondOrder` | —(기존 동작 · RED 대상 아님) | — |
| B3 | `if at 467:2` | `if clk == nil {` | taken: `TestNewIgnoresOpenAPIConfigToggles`, `TestNewResolvesPathsFromConfigDir` 외 11 | —(기존 동작 · RED 대상 아님) | PASS · taken(커버리지) |
| B4 | `if at 481:2` | `if opts.Publisher != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheWholeExitPathEndToEnd`, `TestACrashBetweenArmingAndFillingResumesWithoutASecondOrder` | —(기존 동작 · RED 대상 아님) | — |
| B5 | `if at 489:2` | `if err := recordGateSettings(auditLog, gate, cfg.Engine.Adoption, notifications,` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheWholeExitPathEndToEnd`, `TestACrashBetweenArmingAndFillingResumesWithoutASecondOrder` | —(기존 동작 · RED 대상 아님) | — |
| B6 | `if at 498:2` | `if _, err := auditLog.RecordChange(audit.ActionExternalOppositeBuyCancel, "engine.cancel_external_opposite_buy",` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheWholeExitPathEndToEnd`, `TestACrashBetweenArmingAndFillingResumesWithoutASecondOrder` | —(기존 동작 · RED 대상 아님) | — |
| B7 | `if at 503:2` | `if _, err := auditLog.RecordChange(audit.ActionExitTrailingFloor, "engine.exit_trailing_floor",` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheWholeExitPathEndToEnd`, `TestACrashBetweenArmingAndFillingResumesWithoutASecondOrder` | —(기존 동작 · RED 대상 아님) | — |
| B8 | `if at 515:2` | `if err != nil {` | taken: `TestStartupRefusesWhenTheAccountCannotBeResolved` | —(기존 동작 · RED 대상 아님) | PASS · taken(커버리지) |
| B9 | `if at 522:2` | `if err != nil {` | taken: `TestStartupRefusesOnADisallowedFilesystem` | —(기존 동작 · RED 대상 아님) | PASS · taken(커버리지) |
| B10 | `if at 531:2` | `if err := bindApplyHooks(jrn, tradeOutcomeRefusalSink(opts.Logger)); err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheWholeExitPathEndToEnd`, `TestACrashBetweenArmingAndFillingResumesWithoutASecondOrder` | —(기존 동작 · RED 대상 아님) | — |
| B11 | `if at 538:2` | `if opts.BudgetFactory != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheWholeExitPathEndToEnd`, `TestACrashBetweenArmingAndFillingResumesWithoutASecondOrder` | —(기존 동작 · RED 대상 아님) | — |
| B12 | `if at 540:3` | `if err != nil {` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | —(기존 동작 · RED 대상 아님) | — |
| B13 | `if at 559:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheWholeExitPathEndToEnd`, `TestACrashBetweenArmingAndFillingResumesWithoutASecondOrder` | —(기존 동작 · RED 대상 아님) | — |
| B14 | `if at 574:2` | `if gate.Enabled && guardian == nil && !opts.disableProductionGuardian {` | taken: `TestA163TheAssembledObserverWritesItsLinesToTheDedicatedLogger`, `TestA163TheProductionAssemblyReadsTheLoadedToggle` 외 9 | FAIL(red.txt): `TestA218TheProductionAssemblyReadsTheLoadedToggleAndOwnsTheHandle` 외 1 | PASS · taken(커버리지) |
| B15 | `if at 576:3` | `if factory == nil {` | taken: `TestA163TheAssembledObserverWritesItsLinesToTheDedicatedLogger`, `TestA163TheProductionAssemblyReadsTheLoadedToggle` 외 9 | FAIL(red.txt): `TestA218TheProductionAssemblyReadsTheLoadedToggleAndOwnsTheHandle` 외 1 | PASS · taken(커버리지) |
| B16 | `if at 582:3` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA163TheAssembledObserverWritesItsLinesToTheDedicatedLogger`, `TestA163TheProductionAssemblyReadsTheLoadedToggle` | —(기존 동작 · RED 대상 아님) | — |
| B17 | `if at 604:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheWholeExitPathEndToEnd`, `TestACrashBetweenArmingAndFillingResumesWithoutASecondOrder` | —(기존 동작 · RED 대상 아님) | — |
| B18 | `if at 608:2` | `if !automation.RunsExitSide() { // a199: 청산 전용 기동도 Guardian 을 둠 — exit 관측이 그 위험 감소 발급을 씀` | taken: `TestTheWholeExitPathEndToEnd`, `TestACrashBetweenArmingAndFillingResumesWithoutASecondOrder` 외 13 | —(기존 동작 · RED 대상 아님) | PASS · taken(커버리지) |
| B19 | `if at 613:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheWholeExitPathEndToEnd`, `TestACrashBetweenArmingAndFillingResumesWithoutASecondOrder` | —(기존 동작 · RED 대상 아님) | — |
