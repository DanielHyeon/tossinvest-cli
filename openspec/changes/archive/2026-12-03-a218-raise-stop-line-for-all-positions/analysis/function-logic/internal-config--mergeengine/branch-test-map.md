# Branch Test Map: `mergeEngine`

- Source: `internal/config/engine.go` (355-403) — 편집 후 판(a218 GREEN, HEAD `7a5fc9add` + 작업 트리). AST branches 8.
- RED observed: 그 분기를 타는 시험 중 `analysis/tdd/red.txt` 에 FAIL 로 적힌 a218 시험이 있으면 그 이름, 없으면 기존 동작(RED 대상 아님). GREEN 은 편집 후 커버리지 실측(`analysis/harness/btm-coverage-post.json` · `.log`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 356:2` | `if raw == nil {` | taken: `TestA163TheSourceAgeReportToggleDefaultsOff`, `TestA163AnOffToggleLeavesConfigShowByteIdentical` 외 5 | FAIL(red.txt): `TestA218TheTrailingFloorToggleDefaultsOff` | PASS · taken(커버리지) |
| B2 | `if at 359:2` | `if raw.Autostart != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA163TheSourceAgeReportToggleDefaultsOff`, `TestA163AnOffToggleLeavesConfigShowByteIdentical` | —(기존 동작 · RED 대상 아님) | — |
| B3 | `if at 363:2` | `if raw.ExitPolicy != nil {` | taken: `TestA218SavingTheCommonExitPolicyKeepsTheToggle` | FAIL(red.txt): `TestA218SavingTheCommonExitPolicyKeepsTheToggle` | PASS · taken(커버리지) |
| B4 | `if at 376:2` | `if raw.ExitSourceAgeReport != nil {` | taken: `TestA163TheSourceAgeReportToggleDefaultsOff`, `TestA163AnOffToggleLeavesConfigShowByteIdentical` | —(기존 동작 · RED 대상 아님) | PASS · taken(커버리지) |
| B5 | `if at 380:2` | `if raw.CancelExternalOppositeBuy != nil {` | taken: `TestA197TheExternalBuyToggleDefaultsOff` | —(기존 동작 · RED 대상 아님) | PASS · taken(커버리지) |
| B6 | `if at 384:2` | `if raw.ExitTrailingFloor != nil {` | taken: `TestA218TheTrailingFloorToggleDefaultsOff`, `TestA218SavingTheCommonExitPolicyKeepsTheToggle` | FAIL(red.txt): `TestA218TheTrailingFloorToggleDefaultsOff` 외 1 | PASS · taken(커버리지) |
| B7 | `if at 387:2` | `if raw.AutomationGate == nil {` | taken: `TestA163TheSourceAgeReportToggleDefaultsOff`, `TestA163AnOffToggleLeavesConfigShowByteIdentical` 외 7 | FAIL(red.txt): `TestA218TheTrailingFloorToggleDefaultsOff` | PASS · taken(커버리지) |
| B8 | `if at 391:2` | `if gate.Enabled != nil {` | taken: `TestA163TheSourceAgeReportToggleDefaultsOff`, `TestA197TheExternalBuyToggleDefaultsOff` 외 2 | FAIL(red.txt): `TestA218TheTrailingFloorToggleDefaultsOff` 외 1 | PASS · taken(커버리지) |
