# Branch Test Map: `Context.ExitObserver`

- Source: `internal/app/engine/exitwiring.go` (319-376) — 편집 후 판(a225 3.1 RED · 3.2 GREEN — freeze `8924b229e` 기준). AST branches 6.
- RED observed: 그 분기를 탄(taken) 시험 중 `analysis/tdd/red.txt` 에서 FAIL 한 것. GREEN: 편집 후 커버리지 실측(`analysis/harness/btm-coverage-post.json` · `.log`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 320:2` | `if c == nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA129TheEngineAssemblyPassesTheExitOrderLoggerThrough`, `TestA091TheProductionAssemblyReadsTheLoadedSwitch` | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a225 이전부터 있던 분기 또는 불변식 고정 — red.txt 머리 분류) | — |
| B2 | `if at 323:2` | `if !c.Automation.RunsExitSide() { // a199: 청산 전용 기동도 손절 · 익절을 관측함` | taken: `TestTheExitObserverIsUnavailableWithoutAVerifiedGate` | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a225 이전부터 있던 분기 또는 불변식 고정 — red.txt 머리 분류) | PASS · taken(커버리지) |
| B3 | `if at 327:2` | `if !ok {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA129TheEngineAssemblyPassesTheExitOrderLoggerThrough`, `TestA091TheProductionAssemblyReadsTheLoadedSwitch` | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a225 이전부터 있던 분기 또는 불변식 고정 — red.txt 머리 분류) | — |
| B4 | `if at 344:2` | `if opts.Names == nil {` | taken: `TestA129TheEngineAssemblyPassesTheExitOrderLoggerThrough`, `TestA091TheProductionAssemblyReadsTheLoadedSwitch` 외 10 | FAIL(red.txt): `TestA225ProductionWiringFillsTheSellableReader` | PASS · taken(커버리지) |
| B5 | `if at 349:2` | `if c.Notifier != nil {` | taken: `TestA129TheEngineAssemblyPassesTheExitOrderLoggerThrough`, `TestA091TheProductionAssemblyReadsTheLoadedSwitch` 외 10 | FAIL(red.txt): `TestA225ProductionWiringFillsTheSellableReader` | PASS · taken(커버리지) |
| B6 | `if at 372:2` | `if opts.Floor == nil {` | taken: `TestA129TheEngineAssemblyPassesTheExitOrderLoggerThrough`, `TestA091TheProductionAssemblyReadsTheLoadedSwitch` 외 10 | FAIL(red.txt): `TestA225ProductionWiringFillsTheSellableReader` | PASS · taken(커버리지) |
