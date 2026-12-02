# Branch Test Map: `Console.commonPolicySummary`

- Source: `internal/console/settings_tabs.go` (230-242) — 편집 뒤 판. AST branches 4.
- RED observed: 인용에 a216 시험이 있으면 그 시험의 편집 전 실패 원문 `analysis/tdd/red.txt`(커밋 29d0e6b32), 아니면 해당 없음(a216 이전 시험). GREEN 은 편집 뒤 시험별 실행(`analysis/coverage-post/runs.txt`), 인용 이름은 그 분기 본문 블록을 실행한 시험(`analysis/coverage-post/*.json`, `analysis/harness/covmap.py`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `switch at 232:2` | 값 상태 분기 | `TestTheEntryPointsCarryTheTargetsCurrentLine` | 해당 없음(a216 이전 시험) | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B2 | `case at 233:2` | config 모름 | `TestTheEntryPointsCarryTheTargetsCurrentLine` | 해당 없음(a216 이전 시험) | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B3 | `case at 235:2` | config 거부 | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/internal-console--console.commonpolicysummary.json`) | — | — |
| B4 | `if at 238:2` | 선택 있음 | `TestA216TilesSelectTheConfigAndDisableTheHistoryChoice` | yes — `analysis/tdd/red.txt` | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
