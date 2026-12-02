# Function Logic Map: `Console.renderOptimizationPreview`

- Source: `internal/console/optimization_view.go` (168-173)
- Qualified: `Console.renderOptimizationPreview`
- Revision: `current`(편집 뒤 판, `source_sha256` 4598c2b65fd99d11…). 편집 전 판은 이 번들의 git 이력(커밋 3a84d9cd0 · 06fba27bc · cb92585fe)
- AST evidence: `ast.json` — AST branches 0 · returns 0 · calls 3
- Risk scan: `risk-pattern-report.md`

**역할.** preview 화면 렌더(CSP 는 preview 스크립트 해시 포함).

**a216 편집.** 편집함(D4): `previewPage` 결과에 `commonPolicyPreviewFor(preview)`(실제 before · config 불변 · after floor-only)를 붙여 렌더.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `preview` | store preview 결과 | `handleOptimizationSave` B6 · B9 갈래 | — |

불변식: 상태 200 · `optimizationPreviewCSP` 고정.

## Branches and early returns

Exact AST return positions: 

| Branch | Anchor | Condition | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | — | 분기 없음 — preview 렌더(공통 정책 줄 포함) | — | — | `TestA216PreviewShowsTheRealBeforeAndFloorOnly` · `TestRiskPreviewWaitsThreeSecondsAndAppliesSameCapabilityExactlyOnce` |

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
