# Branch Test Map: `Console.writeOptimizationError`

- Source: `internal/console/optimization_view.go` (283-300) — 편집 전 판. AST branches 8.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 인용 시험을 편집 전 HEAD 에서 시험별로 돌린 결과(`analysis/coverage/runs.txt`), 인용 이름은 그 분기 본문 블록을 실행한 시험(`analysis/coverage/*.json`, `analysis/harness/covmap.py`).
- a216 의 새 시험(design r1 §4 의 1~10)은 3.1 RED 에서 이 표에 더한다.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `switch at 284:2` | 오류 종류 선택 | `TestOptimizationApplyMapsCASConflictTo412WithoutRetry` | 해당 없음(편집 전) | PASS(편집 전 HEAD `7b95cf4e4`, 시험별 `-coverprofile` 실행 — `analysis/coverage/runs.txt`) |
| B2 | `case at 285:2` | `ErrVersionConflict` | `TestOptimizationApplyMapsCASConflictTo412WithoutRetry` | 해당 없음(편집 전) | PASS(편집 전 HEAD `7b95cf4e4`, 시험별 `-coverprofile` 실행 — `analysis/coverage/runs.txt`) |
| B3 | `case at 287:2` | `ErrCapabilityTooEarly` | `TestRiskPreviewWaitsThreeSecondsAndAppliesSameCapabilityExactlyOnce` | 해당 없음(편집 전) | PASS(편집 전 HEAD `7b95cf4e4`, 시험별 `-coverprofile` 실행 — `analysis/coverage/runs.txt`) |
| B4 | `case at 289:2` | `ErrCapabilityExpired` | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage/runs.txt`, 블록 `analysis/coverage/internal-console--console.writeoptimizationerror.json`) | 해당 없음(편집 전) | — |
| B5 | `case at 291:2` | `ErrCapabilityInvalid` | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage/runs.txt`, 블록 `analysis/coverage/internal-console--console.writeoptimizationerror.json`) | 해당 없음(편집 전) | — |
| B6 | `case at 293:2` | `ErrConfirmationRequired` | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage/runs.txt`, 블록 `analysis/coverage/internal-console--console.writeoptimizationerror.json`) | 해당 없음(편집 전) | — |
| B7 | `case at 295:2` | `ErrInsufficientEvidence` | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage/runs.txt`, 블록 `analysis/coverage/internal-console--console.writeoptimizationerror.json`) | 해당 없음(편집 전) | — |
| B8 | `case at 297:2` | 그 밖 — 「아무것도 변경되지 않았다」 | `TestA154ActualOptimizationDatabaseUnchanged` · `TestA154NoAuthorityAndForgedResearchKey` 외 3 | 해당 없음(편집 전) | PASS(편집 전 HEAD `7b95cf4e4`, 시험별 `-coverprofile` 실행 — `analysis/coverage/runs.txt`) |
