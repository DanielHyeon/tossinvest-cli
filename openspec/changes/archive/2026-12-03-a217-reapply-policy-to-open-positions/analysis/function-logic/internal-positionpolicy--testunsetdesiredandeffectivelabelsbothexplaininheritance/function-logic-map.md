# Function Logic Map: `TestUnsetDesiredAndEffectiveLabelsBothExplainInheritance`

- Source: `internal/positionpolicy/model_test.go` (29-35)
- Qualified: `TestUnsetDesiredAndEffectiveLabelsBothExplainInheritance`
- Revision: `current` — 편집 후 판(a217 GREEN, HEAD `2608df408` + 작업 트리), `source_sha256` ef96d22764c45371…
- AST evidence: `ast.json` — AST branches 1 · returns 0 · calls 5
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.

**역할.** 빈 desired/effective 문구가 둘 다 「공통 정책 상속」임을 고정하는 시험.

**a217 편집(반영 — design 근거).** 뒤집힘(D7): 빈 effective 기대값 「저장된 정책 없음」.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `State{}` | 빈 State | 시험 | — |

불변식: 시험 함수.

## Branches and early returns

Exact AST return positions: 

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 32:2` | `if state.DesiredLabel() != "공통 정책 상속" \|\| state.EffectiveLabel() != "저장된 정책 없음" {` | 원문 참조(편집 후) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `state.DesiredLabel` | 기계 열거(post-edit) | 원문 L32 참조 | AST L32 |
| `state.EffectiveLabel` | 기계 열거(post-edit) | 원문 L32 참조 | AST L32 |
| `t.Fatalf` | 기계 열거(post-edit) | 원문 L33 참조 | AST L33 |

## State mutations and fallbacks

- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문 · 호출 표와 소스의 a217 한글 주석이 정본. 편집 전 판은 git 이력(커밋 43ecf88c3).

## Safety conclusion

- Safe edit boundary: effective 기대 문구.
- High-risk impact: no.
