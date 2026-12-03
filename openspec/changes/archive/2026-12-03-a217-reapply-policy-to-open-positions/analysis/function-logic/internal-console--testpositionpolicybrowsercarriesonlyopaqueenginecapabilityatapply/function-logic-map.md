# Function Logic Map: `TestPositionPolicyBrowserCarriesOnlyOpaqueEngineCapabilityAtApply`

- Source: `internal/console/position_policy_test.go` (339-362)
- Qualified: `TestPositionPolicyBrowserCarriesOnlyOpaqueEngineCapabilityAtApply`
- Revision: `current` — 편집 후 판(a217 GREEN, HEAD `2608df408` + 작업 트리), `source_sha256` 7c25c441a0d3133d…
- AST evidence: `ast.json` — AST branches 4 · returns 0 · calls 13
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.

**역할.** apply 가 엔진 capability 만 운반하고 일반 변경엔 3 초 문구가 없음을 고정. 「균형형」 token 으로 진행.

**a217 편집(반영 — design 근거).** 뒤집힘(D7): REAPPLY 버튼(하향 없음)으로 불투명 capability 만 실림을 잼.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| 픽스처 State | 편입 · effective BALANCED | 시험 | — |

불변식: 시험 함수.

## Branches and early returns

Exact AST return positions: 

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 348:2` | `if !strings.Contains(preview, 'name="capability" value="opaque-engine-capability"') {` | 원문 참조(편집 후) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B2 | `if at 351:2` | `if strings.Contains(preview, "3초") {` | 원문 참조(편집 후) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B3 | `range at 354:2` | `for _, forbidden := range []string{` | 원문 참조(편집 후) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B4 | `if at 358:3` | `if strings.Contains(preview, forbidden) {` | 원문 참조(편집 후) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `managedPolicyState` | 기계 열거(post-edit) | 원문 L341 참조 | AST L341 |
| `a217PolicyHarnessWithAdoptedExit` | 기계 열거(post-edit) | 원문 L342 참조 | AST L342 |
| `h.authenticate` | 기계 열거(post-edit) | 원문 L343 참조 | AST L343 |
| `actionToken` | 기계 열거(post-edit) | 원문 L344 참조 | AST L344 |
| `h.page` | 기계 열거(post-edit) | 원문 L344 참조 | AST L344 |
| `body` | 기계 열거(post-edit) | 원문 L345 참조 | AST L345 |
| `h.post` | 기계 열거(post-edit) | 원문 L345 참조 | AST L345 |
| `strings.Contains` | 기계 열거(post-edit) | 원문 L348 참조 | AST L348 |
| `t.Fatalf` | 기계 열거(post-edit) | 원문 L349 참조 | AST L349 |
| `t.Errorf` | 기계 열거(post-edit) | 원문 L359 참조 | AST L359 |

## State mutations and fallbacks

- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문 · 호출 표와 소스의 a217 한글 주석이 정본. 편집 전 판은 git 이력(커밋 43ecf88c3).

## Safety conclusion

- Safe edit boundary: 버튼 라벨.
- High-risk impact: no.
