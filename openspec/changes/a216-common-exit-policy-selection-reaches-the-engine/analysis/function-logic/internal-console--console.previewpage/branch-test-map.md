# Branch Test Map: `Console.previewPage`

- Source: `internal/console/optimization_view.go` (148-157) — 편집 전 판. AST branches 1.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 인용 시험을 편집 전 HEAD 에서 시험별로 돌린 결과(`analysis/coverage/runs.txt`), 인용 이름은 그 분기 본문 블록을 실행한 시험(`analysis/coverage/*.json`, `analysis/harness/covmap.py`).
- a216 의 새 시험(design r1 §4 의 1~10)은 3.1 RED 에서 이 표에 더한다.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 152:2` | 대기 중(risk · 남은 시간 > 0) | `TestActualApplyCASConflictRendersInputFreeRecoveryWithoutRetry` · `TestOptimizationPreviewRequiresSessionAndCSRFAndNeverUsesLegacySave` 외 2 | 해당 없음(편집 전) | PASS(편집 전 HEAD `7b95cf4e4`, 시험별 `-coverprofile` 실행 — `analysis/coverage/runs.txt`) |
