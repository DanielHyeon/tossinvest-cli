# Branch Test Map: `Context.ExitObserver`

- Source: `internal/app/engine/exitwiring.go` (319-373) — 편집 전 판(Go 소스 = base `c95e5c8dc` 와 같은 바이트 — HEAD d0bcd2df7 의 Go 차이는 새 증거 시험 파일 넷뿐). AST branches 6.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`, 편집 전 HEAD).
- a225 의 새 시험(design 「시험」 1~10)은 3.1 RED 에서 이 표에 더함.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 320:2` | `if c == nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA129TheEngineAssemblyPassesTheExitOrderLoggerThrough`, `TestA091TheProductionAssemblyReadsTheLoadedSwitch` | 해당 없음(편집 전) | — |
| B2 | `if at 323:2` | `if !c.Automation.RunsExitSide() { // a199: 청산 전용 기동도 손절 · 익절을 관측함` | taken: `TestTheExitObserverIsUnavailableWithoutAVerifiedGate` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B3 | `if at 327:2` | `if !ok {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA129TheEngineAssemblyPassesTheExitOrderLoggerThrough`, `TestA091TheProductionAssemblyReadsTheLoadedSwitch` | 해당 없음(편집 전) | — |
| B4 | `if at 344:2` | `if opts.Names == nil {` | taken: `TestA129TheEngineAssemblyPassesTheExitOrderLoggerThrough`, `TestA091TheProductionAssemblyReadsTheLoadedSwitch` 외 9 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B5 | `if at 349:2` | `if c.Notifier != nil {` | taken: `TestA129TheEngineAssemblyPassesTheExitOrderLoggerThrough`, `TestA091TheProductionAssemblyReadsTheLoadedSwitch` 외 9 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B6 | `if at 369:2` | `if opts.Floor == nil {` | taken: `TestA129TheEngineAssemblyPassesTheExitOrderLoggerThrough`, `TestA091TheProductionAssemblyReadsTheLoadedSwitch` 외 9 | 해당 없음(편집 전) | PASS · taken(커버리지) |
