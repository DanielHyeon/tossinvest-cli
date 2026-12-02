# Function Logic Map: `TestUnsetDesiredAndEffectiveLabelsBothExplainInheritance`

- Source: `internal/positionpolicy/model_test.go` (29-34)
- Qualified: `TestUnsetDesiredAndEffectiveLabelsBothExplainInheritance`
- Revision: `current` — 편집 전 판(Go 소스 = base `dace86eac` 와 같은 바이트), `source_sha256` 7a7a90f10323d9d2…
- AST evidence: `ast.json` — AST branches 1 · returns 0 · calls 5
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** 빈 desired/effective 문구가 둘 다 「공통 정책 상속」임을 고정하는 시험.

**a217 편집 예정(design).** D7: effective 단언을 「저장된 정책 없음」으로(desired 는 그대로).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `State{}` | 빈 State | 시험 | — |

불변식: 시험 함수.

## Branches and early returns

Exact AST return positions: 

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 31:2` | `if state.DesiredLabel() != "공통 정책 상속" \|\| state.EffectiveLabel() != "공통 정책 상속" {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `state.DesiredLabel` | 기계 열거(pre-edit) | 원문 L31 참조 | AST L31 |
| `state.EffectiveLabel` | 기계 열거(pre-edit) | 원문 L31 참조 | AST L31 |
| `t.Fatalf` | 기계 열거(pre-edit) | 원문 L32 참조 | AST L32 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a217 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: effective 기대 문구.
- High-risk impact: no.
