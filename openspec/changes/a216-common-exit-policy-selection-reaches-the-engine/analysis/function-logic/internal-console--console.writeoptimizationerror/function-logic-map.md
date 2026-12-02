# Function Logic Map: `Console.writeOptimizationError`

- Source: `internal/console/optimization_view.go` (283-300)
- Qualified: `Console.writeOptimizationError`
- Revision: `current`(편집 전 판 — HEAD `7b95cf4e4` 워킹트리 = base `4552d55d9` 와 같은 Go 바이트, `source_sha256` 1f54437e13fb7b62…)
- AST evidence: `ast.json` — AST branches 8 · returns 0 · calls 14
- Risk scan: `risk-pattern-report.md`

**역할.** store 오류를 거절 화면(상태 코드 · 문구)으로. 기본 갈래 문구는 「아무것도 변경되지 않았다」.

**a216 편집 예정(design).** D2: 새 `ErrExternalCommitFailed`(훅 실패 — 적용 롤백, config 무변경)에 맞는 문구 case 가 필요하고, 훅 성공 뒤 commit 실패(원 SQLite 오류 — B8 기본 갈래로 옴)는 「아무것도 변경되지 않았다」가 **거짓**(config 는 저장됐을 수 있음)이 되므로 기본 갈래 앞에서 갈라야 함(콘솔이 훅 실행 여부를 아는 방식은 구현 선택 — edit-surface §7b).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `err` | store 오류(감싼 것 포함) | `Optimization.Apply` · `Preview` · `PreviewRollback` | — |

불변식: 모든 갈래가 거절 화면 — 자동 재시도 · 재적용 없음.

## Branches and early returns

Exact AST return positions: 

| Branch | Anchor | Condition | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `switch at 284:2` | 오류 종류 선택 | — | — | `TestOptimizationApplyMapsCASConflictTo412WithoutRetry` |
| B2 | `case at 285:2` | `ErrVersionConflict` | 412 | — | `TestOptimizationApplyMapsCASConflictTo412WithoutRetry` |
| B3 | `case at 287:2` | `ErrCapabilityTooEarly` | 425 | — | `TestRiskPreviewWaitsThreeSecondsAndAppliesSameCapabilityExactlyOnce` |
| B4 | `case at 289:2` | `ErrCapabilityExpired` | 410 | — | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage/runs.txt`, 블록 `analysis/coverage/internal-console--console.writeoptimizationerror.json`) |
| B5 | `case at 291:2` | `ErrCapabilityInvalid` | 403 | — | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage/runs.txt`, 블록 `analysis/coverage/internal-console--console.writeoptimizationerror.json`) |
| B6 | `case at 293:2` | `ErrConfirmationRequired` | 400 | — | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage/runs.txt`, 블록 `analysis/coverage/internal-console--console.writeoptimizationerror.json`) |
| B7 | `case at 295:2` | `ErrInsufficientEvidence` | 409 | — | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage/runs.txt`, 블록 `analysis/coverage/internal-console--console.writeoptimizationerror.json`) |
| B8 | `case at 297:2` | 그 밖 — 「아무것도 변경되지 않았다」 | 400 | — | `TestA154ActualOptimizationDatabaseUnchanged` · `TestA154NoAuthorityAndForgedResearchKey` 외 3 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `errors.Is` | 오류 분류 | — | AST 285-295 |
| `c.refuse` | 거절 화면 | — | AST 286-298 |

## State mutations and fallbacks

- 상태 변경 없음.

## Safety conclusion

- Safe edit boundary: case 추가 · 기본 문구 앞 분기.
- High-risk impact: 표시(적용 결과를 운영자가 오인하지 않게).
