# Function Logic Map: `State.EffectiveLabel`

- Source: `internal/positionpolicy/model.go` (118-123)
- Qualified: `State.EffectiveLabel`
- Revision: `current` — 편집 전 판(Go 소스 = base `dace86eac` 와 같은 바이트), `source_sha256` dc7b7532858e5487…
- AST evidence: `ast.json` — AST branches 1 · returns 2 · calls 0
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** effective 정책 표시 문구. 빈 값이면 「공통 정책 상속」.

**a217 편집 예정(design).** D7: 빈 값 → 「저장된 정책 없음」.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `s.EffectivePolicyID` | exit_states.policy_id 또는 빈 값 | scanPositionPolicyScope | — |

불변식: 표시 전용.

## Branches and early returns

Exact AST return positions: 120:3, 122:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 119:2` | `if s.EffectivePolicyID == "" {` | 원문 참조(편집 전) | return(L120) | taken: `TestUnsetDesiredAndEffectiveLabelsBothExplainInheritance`, `TestPositionPolicyReleaseCarriesEngineCapabilityAndCheckbox` 외 2 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| (호출 없음) | — | — | AST calls 0 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a217 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: 빈 값 문구.
- High-risk impact: no(표시).
