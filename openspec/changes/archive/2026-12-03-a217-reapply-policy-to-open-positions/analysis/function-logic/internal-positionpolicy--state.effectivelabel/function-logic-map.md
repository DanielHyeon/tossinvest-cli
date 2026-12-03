# Function Logic Map: `State.EffectiveLabel`

- Source: `internal/positionpolicy/model.go` (118-124)
- Qualified: `State.EffectiveLabel`
- Revision: `current` — 편집 후 판(a217 GREEN, HEAD `2608df408` + 작업 트리), `source_sha256` db4417a68a527977…
- AST evidence: `ast.json` — AST branches 1 · returns 2 · calls 0
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.

**역할.** effective 정책 표시 문구. 빈 값이면 「공통 정책 상속」.

**a217 편집(반영 — design 근거).** 빈 effective → 「저장된 정책 없음」.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `s.EffectivePolicyID` | exit_states.policy_id 또는 빈 값 | scanPositionPolicyScope | — |

불변식: 표시 전용.

## Branches and early returns

Exact AST return positions: 121:3, 123:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 119:2` | `if s.EffectivePolicyID == "" {` | 원문 참조(편집 후) | return(L121) | taken: `TestUnsetDesiredAndEffectiveLabelsBothExplainInheritance`, `TestPositionPolicyReleaseCarriesEngineCapabilityAndCheckbox` 외 4 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| (호출 없음) | — | — | AST calls 0 |

## State mutations and fallbacks

- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문 · 호출 표와 소스의 a217 한글 주석이 정본. 편집 전 판은 git 이력(커밋 43ecf88c3).

## Safety conclusion

- Safe edit boundary: 빈 값 문구.
- High-risk impact: no(표시).
