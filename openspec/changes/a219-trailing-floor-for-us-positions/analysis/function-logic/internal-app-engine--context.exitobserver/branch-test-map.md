# Branch Test Map: `Context.ExitObserver`

- Source: `internal/app/engine/exitwiring.go` (319-373) — 편집 전 판(Go 소스 = base `2a7fa2cad` 와 같은 바이트). AST branches 6.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`, 편집 전 HEAD).
- a219 의 새 시험(design 「시험」 1~10)은 3.1 RED 에서 이 표에 더함.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 320:2` | `if c == nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA218TheProductionAssemblyReadsTheLoadedToggleAndOwnsTheHandle`, `TestA090R17TheEngineAssemblyPassesTheDedicatedLoggerThrough` | 해당 없음(편집 전) | — |
| B2 | `if at 323:2` | `if !c.Automation.RunsExitSide() { // a199: 청산 전용 기동도 손절 · 익절을 관측함` | 시험 없음(본문 미실행) — 조건만 평가: `TestA218TheProductionAssemblyReadsTheLoadedToggleAndOwnsTheHandle`, `TestA090R17TheEngineAssemblyPassesTheDedicatedLoggerThrough` | 해당 없음(편집 전) | — |
| B3 | `if at 327:2` | `if !ok {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA218TheProductionAssemblyReadsTheLoadedToggleAndOwnsTheHandle`, `TestA090R17TheEngineAssemblyPassesTheDedicatedLoggerThrough` | 해당 없음(편집 전) | — |
| B4 | `if at 344:2` | `if opts.Names == nil {` | taken: `TestA218TheProductionAssemblyReadsTheLoadedToggleAndOwnsTheHandle`, `TestA090R17TheEngineAssemblyPassesTheDedicatedLoggerThrough` 외 3 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B5 | `if at 349:2` | `if c.Notifier != nil {` | taken: `TestA218TheProductionAssemblyReadsTheLoadedToggleAndOwnsTheHandle`, `TestA090R17TheEngineAssemblyPassesTheDedicatedLoggerThrough` 외 3 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B6 | `if at 369:2` | `if opts.Floor == nil {` | taken: `TestA218TheProductionAssemblyReadsTheLoadedToggleAndOwnsTheHandle`, `TestA090R17TheEngineAssemblyPassesTheDedicatedLoggerThrough` 외 3 | 해당 없음(편집 전) | PASS · taken(커버리지) |
