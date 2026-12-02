# Function Logic Map: `TestPositionPolicyStaleReturns412AndNeverRetries`

- Source: `internal/console/position_policy_test.go` (245-267)
- Qualified: `TestPositionPolicyStaleReturns412AndNeverRetries`
- Revision: `current` — 편집 전 판(Go 소스 = base `dace86eac` 와 같은 바이트), `source_sha256` c5ad77b135bb7372…
- AST evidence: `ast.json` — AST branches 3 · returns 0 · calls 14
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** version 충돌이 412 이고 재시도 없음을 고정. 「균형형」 OVERRIDE 버튼 token 으로 진행.

**a217 편집 예정(design).** D7: OVERRIDE 버튼이 없어지므로 다른 버튼(REAPPLY) token 으로 진행하게 바꿈 — 단언(412 · 재시도 1 회) 그대로.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| 픽스처 State | 편입 · effective BALANCED | 시험 | — |

불변식: 시험 함수.

## Branches and early returns

Exact AST return positions: 

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 258:2` | `if resp.StatusCode != http.StatusPreconditionFailed {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B2 | `if at 261:2` | `if commander.applies != 1 {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B3 | `if at 264:2` | `if text := body(t, resp); !strings.Contains(text, "자동 재시도하지 않았") {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `managedPolicyState` | 기계 열거(pre-edit) | 원문 L247 참조 | AST L247 |
| `policyHarness` | 기계 열거(pre-edit) | 원문 L249 참조 | AST L249 |
| `h.authenticate` | 기계 열거(pre-edit) | 원문 L250 참조 | AST L250 |
| `actionToken` | 기계 열거(pre-edit) | 원문 L251 참조 | AST L251 |
| `h.page` | 기계 열거(pre-edit) | 원문 L251 참조 | AST L251 |
| `body` | 기계 열거(pre-edit) | 원문 L252 참조 | AST L252 |
| `h.post` | 기계 열거(pre-edit) | 원문 L252 참조 | AST L252 |
| `applyToken` | 기계 열거(pre-edit) | 원문 L256 참조 | AST L256 |
| `t.Fatalf` | 기계 열거(pre-edit) | 원문 L259 참조 | AST L259 |
| `strings.Contains` | 기계 열거(pre-edit) | 원문 L264 참조 | AST L264 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a217 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: 버튼 라벨.
- High-risk impact: no.
