# Branch Test Map: `Context.ExitObserver`

- Source: `internal/app/engine/exitwiring.go` (319-373) — 편집 후 판(a219 3.2 GREEN). AST branches 6.
- RED observed: 그 분기를 탄(taken) 시험 중 `analysis/tdd/red.txt`((A0)·(B))에서 FAIL 한 것. GREEN: 편집 후 커버리지 실측(`analysis/harness/btm-coverage-post.json` · `.log`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 320:2` | `if c == nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA218TheProductionAssemblyReadsTheLoadedToggleAndOwnsTheHandle`, `TestA090R17TheEngineAssemblyPassesTheDedicatedLoggerThrough` | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a219 이전부터 있던 분기 또는 설계상 통과 — red.txt 끝 절) | — |
| B2 | `if at 323:2` | `if !c.Automation.RunsExitSide() { // a199: 청산 전용 기동도 손절 · 익절을 관측함` | 시험 없음(본문 미실행) — 조건만 평가: `TestA218TheProductionAssemblyReadsTheLoadedToggleAndOwnsTheHandle`, `TestA090R17TheEngineAssemblyPassesTheDedicatedLoggerThrough` | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a219 이전부터 있던 분기 또는 설계상 통과 — red.txt 끝 절) | — |
| B3 | `if at 327:2` | `if !ok {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA218TheProductionAssemblyReadsTheLoadedToggleAndOwnsTheHandle`, `TestA090R17TheEngineAssemblyPassesTheDedicatedLoggerThrough` | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a219 이전부터 있던 분기 또는 설계상 통과 — red.txt 끝 절) | — |
| B4 | `if at 344:2` | `if opts.Names == nil {` | taken: `TestA218TheProductionAssemblyReadsTheLoadedToggleAndOwnsTheHandle`, `TestA090R17TheEngineAssemblyPassesTheDedicatedLoggerThrough` 외 3 | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a219 이전부터 있던 분기 또는 설계상 통과 — red.txt 끝 절) | PASS · taken(커버리지) |
| B5 | `if at 349:2` | `if c.Notifier != nil {` | taken: `TestA218TheProductionAssemblyReadsTheLoadedToggleAndOwnsTheHandle`, `TestA090R17TheEngineAssemblyPassesTheDedicatedLoggerThrough` 외 3 | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a219 이전부터 있던 분기 또는 설계상 통과 — red.txt 끝 절) | PASS · taken(커버리지) |
| B6 | `if at 369:2` | `if opts.Floor == nil {` | taken: `TestA218TheProductionAssemblyReadsTheLoadedToggleAndOwnsTheHandle`, `TestA090R17TheEngineAssemblyPassesTheDedicatedLoggerThrough` 외 3 | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a219 이전부터 있던 분기 또는 설계상 통과 — red.txt 끝 절) | PASS · taken(커버리지) |
