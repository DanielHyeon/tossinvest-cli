# Function Logic Map: `reasonForPolicyAction`

- Source: `internal/console/position_policy.go` (355-363)
- Qualified: `reasonForPolicyAction`
- Revision: `current` — 편집 후 판(a217 GREEN, HEAD `2608df408` + 작업 트리), `source_sha256` 82c80ccf5268af02…
- AST evidence: `ast.json` — AST branches 0 · returns 1 · calls 0
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.

**역할.** action → 서버 정의 reason 표. token 서명 · 검증(`verifyPositionPolicyToken`)이 이 표로 action/reason 쌍을 맞춤.

**a217 편집(반영 — design 근거).** REAPPLY → OPERATOR_POLICY_REAPPLY 한 줄.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `action` | enum | 호출자 | 모르는 값은 빈 reason |

불변식: 순수 함수.

## Branches and early returns

Exact AST return positions: 356:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `branchless happy path at 355:1` | 분기 없음 | — | return(L356) | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| (호출 없음) | — | — | AST calls 0 |

## State mutations and fallbacks

- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문 · 호출 표와 소스의 a217 한글 주석이 정본. 편집 전 판은 git 이력(커밋 43ecf88c3).

## Safety conclusion

- Safe edit boundary: 표 항목 추가.
- High-risk impact: no.
