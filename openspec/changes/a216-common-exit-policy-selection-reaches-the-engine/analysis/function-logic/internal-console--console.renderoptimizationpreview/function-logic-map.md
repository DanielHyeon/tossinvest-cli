# Function Logic Map: `Console.renderOptimizationPreview`

- Source: `internal/console/optimization_view.go` (159-161)
- Qualified: `Console.renderOptimizationPreview`
- Revision: `current`(편집 전 판 — HEAD `7b95cf4e4` 워킹트리 = base `4552d55d9` 와 같은 Go 바이트, `source_sha256` 1f54437e13fb7b62…)
- AST evidence: `ast.json` — AST branches 0 · returns 0 · calls 2
- Risk scan: `risk-pattern-report.md`

**역할.** preview 화면 렌더(CSP 는 preview 스크립트 해시 포함).

**a216 편집 예정(design).** D4: config before · floor-only 를 읽어 page 에 넘기는 자리로 쓰일 수 있음(`previewPage` 시그니처를 바꾸지 않는 선택) — 구현 선택에 따라 편집.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `preview` | store preview 결과 | `handleOptimizationSave` B6 · B9 갈래 | — |

불변식: 상태 200 · `optimizationPreviewCSP` 고정.

## Branches and early returns

Exact AST return positions: 

| Branch | Anchor | Condition | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | — | 분기 없음 — preview 렌더 | — | — | `TestRiskPreviewWaitsThreeSecondsAndAppliesSameCapabilityExactlyOnce` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `c.renderHTML` | 렌더 | — | AST 160 |
| `c.previewPage` | page 조립 | — | AST 160 |

## State mutations and fallbacks

- 상태 변경 없음.

## Safety conclusion

- Safe edit boundary: page 조립 입력 추가.
- High-risk impact: 표시.
