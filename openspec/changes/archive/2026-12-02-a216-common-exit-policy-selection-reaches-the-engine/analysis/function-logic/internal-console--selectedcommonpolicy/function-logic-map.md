# Function Logic Map: `selectedCommonPolicy`

- Source: `internal/console/settings_tabs.go` (245-250)
- Qualified: `selectedCommonPolicy`
- Revision: `current`(편집 뒤 판, `source_sha256` 0fde260633a56d4a…). 편집 전 판은 이 번들의 git 이력(커밋 3a84d9cd0 · 06fba27bc · cb92585fe)
- AST evidence: `ast.json` — AST branches 1 · returns 2 · calls 1
- Risk scan: `risk-pattern-report.md`

**역할.** 현재 선택의 한 함수: config 값(trim)만, 모르거나 거부된 값은 선택 없음.

**a216 편집.** 편집함(D3): 인자를 (이력 desired 사전, legacy) → config 값 하나로 — 이력 우선 갈래 삭제.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `cfg` | commonPolicyValue | config seam | 비교 불가 → 빈 값 |

불변식: 이력 desired 는 이 함수의 입력이 아님.

## Branches and early returns

Exact AST return positions: 247:3, 249:2

| Branch | Anchor | Condition | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 246:2` | 모름 · 거부 | — | return(247) 빈 값(아니면 249 cfg.ID) | `TestA216UnknownAndRejectedValuesNeverDriveANotice` · `TestA216UnwiredSeamAppliesAndSaysItDidNotReachTheEngine` 외 26 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `cfg.comparable` | 비교 가능 여부 | — | AST 246 |

## State mutations and fallbacks

- 순수 함수.

## Safety conclusion

- 표시 전용. 생산 호출자 2(`commonPolicySummary` · `fillCommonPolicy`).
