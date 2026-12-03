# Branch Test Map: `mergeEngine`

- Source: `internal/config/engine.go` (349-393) — 편집 전 판(Go 소스 = base `bad2ba5f5` 와 같은 바이트). AST branches 7.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`, 편집 전 HEAD).
- a218 의 새 시험(design 「시험」 1~20)은 3.1 RED 에서 이 표에 더함.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 350:2` | `if raw == nil {` | taken: `TestA163TheSourceAgeReportToggleDefaultsOff`, `TestA163AnOffToggleLeavesConfigShowByteIdentical` 외 3 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B2 | `if at 353:2` | `if raw.Autostart != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA163TheSourceAgeReportToggleDefaultsOff`, `TestA163AnOffToggleLeavesConfigShowByteIdentical` | 해당 없음(편집 전) | — |
| B3 | `if at 357:2` | `if raw.ExitPolicy != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA163TheSourceAgeReportToggleDefaultsOff`, `TestA163AnOffToggleLeavesConfigShowByteIdentical` | 해당 없음(편집 전) | — |
| B4 | `if at 370:2` | `if raw.ExitSourceAgeReport != nil {` | taken: `TestA163TheSourceAgeReportToggleDefaultsOff`, `TestA163AnOffToggleLeavesConfigShowByteIdentical` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B5 | `if at 374:2` | `if raw.CancelExternalOppositeBuy != nil {` | taken: `TestA197TheExternalBuyToggleDefaultsOff` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B6 | `if at 377:2` | `if raw.AutomationGate == nil {` | taken: `TestA163TheSourceAgeReportToggleDefaultsOff`, `TestA163AnOffToggleLeavesConfigShowByteIdentical` 외 6 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B7 | `if at 381:2` | `if gate.Enabled != nil {` | taken: `TestA163TheSourceAgeReportToggleDefaultsOff`, `TestA197TheExternalBuyToggleDefaultsOff` | 해당 없음(편집 전) | PASS · taken(커버리지) |
