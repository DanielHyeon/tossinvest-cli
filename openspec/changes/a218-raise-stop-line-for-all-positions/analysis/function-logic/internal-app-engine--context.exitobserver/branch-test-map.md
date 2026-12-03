# Branch Test Map: `Context.ExitObserver`

- Source: `internal/app/engine/exitwiring.go` (319-373) — 편집 후 판(a218 GREEN, HEAD `5f7fc848a` + 작업 트리). AST branches 6.
- RED observed: 그 분기를 타는 시험 중 `analysis/tdd/red.txt` 에 FAIL 로 적힌 a218 시험이 있으면 그 이름, 없으면 기존 동작(RED 대상 아님). GREEN 은 편집 후 커버리지 실측(`analysis/harness/btm-coverage-post.json` · `.log`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 320:2` | `if c == nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA163TheAssembledObserverWritesItsLinesToTheDedicatedLogger`, `TestA163TheProductionAssemblyReadsTheLoadedToggle` | —(기존 동작 · RED 대상 아님) | — |
| B2 | `if at 323:2` | `if !c.Automation.RunsExitSide() { // a199: 청산 전용 기동도 손절 · 익절을 관측함` | 시험 없음(본문 미실행) — 조건만 평가: `TestA163TheAssembledObserverWritesItsLinesToTheDedicatedLogger`, `TestA163TheProductionAssemblyReadsTheLoadedToggle` | —(기존 동작 · RED 대상 아님) | — |
| B3 | `if at 327:2` | `if !ok {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA163TheAssembledObserverWritesItsLinesToTheDedicatedLogger`, `TestA163TheProductionAssemblyReadsTheLoadedToggle` | —(기존 동작 · RED 대상 아님) | — |
| B4 | `if at 344:2` | `if opts.Names == nil {` | taken: `TestA163TheAssembledObserverWritesItsLinesToTheDedicatedLogger`, `TestA163TheProductionAssemblyReadsTheLoadedToggle` 외 4 | FAIL(red.txt): `TestA218TheProductionAssemblyReadsTheLoadedToggleAndOwnsTheHandle` | PASS · taken(커버리지) |
| B5 | `if at 349:2` | `if c.Notifier != nil {` | taken: `TestA163TheAssembledObserverWritesItsLinesToTheDedicatedLogger`, `TestA163TheProductionAssemblyReadsTheLoadedToggle` 외 4 | FAIL(red.txt): `TestA218TheProductionAssemblyReadsTheLoadedToggleAndOwnsTheHandle` | PASS · taken(커버리지) |
| B6 | `if at 369:2` | `if opts.Floor == nil {` | taken: `TestA163TheAssembledObserverWritesItsLinesToTheDedicatedLogger`, `TestA163TheProductionAssemblyReadsTheLoadedToggle` 외 4 | FAIL(red.txt): `TestA218TheProductionAssemblyReadsTheLoadedToggleAndOwnsTheHandle` | PASS · taken(커버리지) |
