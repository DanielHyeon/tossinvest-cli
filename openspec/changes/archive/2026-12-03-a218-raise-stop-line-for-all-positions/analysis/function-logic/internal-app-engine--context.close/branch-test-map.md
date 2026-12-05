# Branch Test Map: `Context.Close`

- Source: `internal/app/engine/engine.go` (651-666) — 편집 후 판(a218 GREEN, HEAD `7a5fc9add` + 작업 트리). AST branches 3.
- RED observed: 그 분기를 타는 시험 중 `analysis/tdd/red.txt` 에 FAIL 로 적힌 a218 시험이 있으면 그 이름, 없으면 기존 동작(RED 대상 아님). GREEN 은 편집 후 커버리지 실측(`analysis/harness/btm-coverage-post.json` · `.log`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 652:2` | `if c == nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheWholeExitPathEndToEnd`, `TestACrashBetweenArmingAndFillingResumesWithoutASecondOrder` | —(기존 동작 · RED 대상 아님) | — |
| B2 | `if at 656:2` | `if marks := c.givebackMarks; marks != nil {` | taken: `TestA218TheProductionAssemblyReadsTheLoadedToggleAndOwnsTheHandle` | FAIL(red.txt): `TestA218TheProductionAssemblyReadsTheLoadedToggleAndOwnsTheHandle` | PASS · taken(커버리지) |
| B3 | `if at 662:2` | `if j != nil {` | taken: `TestTheWholeExitPathEndToEnd`, `TestACrashBetweenArmingAndFillingResumesWithoutASecondOrder` 외 24 | FAIL(red.txt): `TestA218TheProductionAssemblyReadsTheLoadedToggleAndOwnsTheHandle` 외 1 | PASS · taken(커버리지) |
