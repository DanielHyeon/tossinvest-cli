# Branch Test Map: `Console.renderOptimizationPreview`

- Source: `internal/console/optimization_view.go` (168-173) — 편집 뒤 판. AST branches 0.
- RED observed: 인용에 a216 시험이 있으면 그 시험의 편집 전 실패 원문 `analysis/tdd/red.txt`(커밋 29d0e6b32), 아니면 해당 없음(a216 이전 시험). GREEN 은 편집 뒤 시험별 실행(`analysis/coverage-post/runs.txt`), 인용 이름은 그 분기 본문 블록을 실행한 시험(`analysis/coverage-post/*.json`, `analysis/harness/covmap.py`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | — | 분기 없음 — preview 렌더(공통 정책 줄 포함) | `TestA216PreviewShowsTheRealBeforeAndFloorOnly` · `TestRiskPreviewWaitsThreeSecondsAndAppliesSameCapabilityExactlyOnce` | yes — `analysis/tdd/red.txt` | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
