# Branch Test Map: `Console.commonPolicySummary`

- Source: `internal/console/settings_tabs.go` (231-255) — 편집 전 판. AST branches 7.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 인용 시험을 편집 전 HEAD 에서 돌린 원문(`analysis/flm-preedit-tests.txt`).
- a216 의 새 시험(design §4 의 1~9)은 3.1 RED 에서 이 표에 더한다.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 232:2` | 두 seam 다 nil | `TestTheEntryPointsCarryTheTargetsCurrentLine`(fullSettingsHarness 는 두 seam 미배선 — 요약이 빈 값이 아님만 단언) | 해당 없음(편집 전) | PASS(편집 전 HEAD, `analysis/flm-preedit-tests.txt`) |
| B2 | `if at 236:2` | `Optimization` 배선됨 | 시험 없음 | 해당 없음(편집 전) | — |
| B3 | `if at 237:3` | `Read` 성공 | 시험 없음 | 해당 없음(편집 전) | — |
| B4 | `else at 239:10` | `Read` 실패 | 시험 없음 | 해당 없음(편집 전) | — |
| B5 | `if at 244:2` | `ExitPolicies` 배선됨 | 시험 없음 | 해당 없음(편집 전) | — |
| B6 | `if at 246:3` | `Load` 실패 | 시험 없음 | 해당 없음(편집 전) | — |
| B7 | `if at 251:2` | 선택 값 있음 | 시험 없음 | 해당 없음(편집 전) | — |
