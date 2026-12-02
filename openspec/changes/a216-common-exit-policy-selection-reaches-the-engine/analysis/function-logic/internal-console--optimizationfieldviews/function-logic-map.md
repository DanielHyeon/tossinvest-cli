# Function Logic Map: `optimizationFieldViews`

- Source: `internal/console/optimization_view.go` (232-246)
- Qualified: `optimizationFieldViews`
- Revision: `current`(편집 전 판 — HEAD `7b95cf4e4` 워킹트리 = base `4552d55d9` 와 같은 Go 바이트, `source_sha256` 1f54437e13fb7b62…)
- AST evidence: `ast.json` — AST branches 1 · returns 1 · calls 11
- Risk scan: `risk-pattern-report.md`

**역할.** 레지스트리 필드를 화면 행으로: 기본값 · Desired(스냅숏) · Effective(스냅숏 effective, 없으면 descriptor 대체값 — 이 키는 늘 「기존 RATCHET 유지」).

**a216 편집 예정(design).** D3: 이 키의 Effective 를 엔진 값(D5 RPC)으로, 새 줄 「다음 기동 값(config)」 — 이 함수에서 하거나 `handleOptimization` 에서 후처리(구현 선택, 편집 시에만 필요한 번들).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `fields` | 카테고리 필드 | `view.Registry.Fields` | — |
| `snapshot` | 현재 스냅숏 | `Optimization.Read` | — |

불변식: 표시 값은 descriptor option 의 Display — 서버 정의 값만.

## Branches and early returns

Exact AST return positions: 245:2

| Branch | Anchor | Condition | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `range at 234:2` | 필드 순회 | 행 추가 | return(245) | `TestA154ContractScopeRejectsForgedControls` · `TestActualApplyCASConflictRendersInputFreeRecoveryWithoutRetry` 외 9 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `displayOption` | option ID → 표시 | — | AST 239-240 |

## State mutations and fallbacks

- 상태 변경 없음.

## Safety conclusion

- Safe edit boundary: Effective · 새 줄의 값 출처.
- High-risk impact: 표시(엔진 값으로 오인되던 대체값을 실제 값으로).
