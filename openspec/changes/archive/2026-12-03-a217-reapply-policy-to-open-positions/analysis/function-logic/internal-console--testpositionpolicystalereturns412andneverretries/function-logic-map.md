# Function Logic Map: `TestPositionPolicyStaleReturns412AndNeverRetries`

- Source: `internal/console/position_policy_test.go` (245-268)
- Qualified: `TestPositionPolicyStaleReturns412AndNeverRetries`
- Revision: `current` — 편집 후 판(a217 GREEN, HEAD `2608df408` + 작업 트리), `source_sha256` 7c25c441a0d3133d…
- AST evidence: `ast.json` — AST branches 3 · returns 0 · calls 14
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.

**역할.** version 충돌이 412 이고 재시도 없음을 고정. 「균형형」 OVERRIDE 버튼 token 으로 진행.

**a217 편집(반영 — design 근거).** 뒤집힘(D7): OVERRIDE 버튼 대신 합성 저널 편입 행의 REAPPLY 버튼으로 412 · 무재시도를 잼.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| 픽스처 State | 편입 · effective BALANCED | 시험 | — |

불변식: 시험 함수.

## Branches and early returns

Exact AST return positions: 

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 259:2` | `if resp.StatusCode != http.StatusPreconditionFailed {` | 원문 참조(편집 후) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B2 | `if at 262:2` | `if commander.applies != 1 {` | 원문 참조(편집 후) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B3 | `if at 265:2` | `if text := body(t, resp); !strings.Contains(text, "자동 재시도하지 않았") {` | 원문 참조(편집 후) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `managedPolicyState` | 기계 열거(post-edit) | 원문 L248 참조 | AST L248 |
| `a217PolicyHarnessWithAdoptedExit` | 기계 열거(post-edit) | 원문 L250 참조 | AST L250 |
| `h.authenticate` | 기계 열거(post-edit) | 원문 L251 참조 | AST L251 |
| `actionToken` | 기계 열거(post-edit) | 원문 L252 참조 | AST L252 |
| `h.page` | 기계 열거(post-edit) | 원문 L252 참조 | AST L252 |
| `body` | 기계 열거(post-edit) | 원문 L253 참조 | AST L253 |
| `h.post` | 기계 열거(post-edit) | 원문 L253 참조 | AST L253 |
| `applyToken` | 기계 열거(post-edit) | 원문 L257 참조 | AST L257 |
| `t.Fatalf` | 기계 열거(post-edit) | 원문 L260 참조 | AST L260 |
| `strings.Contains` | 기계 열거(post-edit) | 원문 L265 참조 | AST L265 |

## State mutations and fallbacks

- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문 · 호출 표와 소스의 a217 한글 주석이 정본. 편집 전 판은 git 이력(커밋 43ecf88c3).

## Safety conclusion

- Safe edit boundary: 버튼 라벨.
- High-risk impact: no.
