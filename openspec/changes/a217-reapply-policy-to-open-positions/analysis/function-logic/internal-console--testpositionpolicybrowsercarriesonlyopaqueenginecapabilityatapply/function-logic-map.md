# Function Logic Map: `TestPositionPolicyBrowserCarriesOnlyOpaqueEngineCapabilityAtApply`

- Source: `internal/console/position_policy_test.go` (334-356)
- Qualified: `TestPositionPolicyBrowserCarriesOnlyOpaqueEngineCapabilityAtApply`
- Revision: `current` — 편집 전 판(Go 소스 = base `dace86eac` 와 같은 바이트), `source_sha256` c5ad77b135bb7372…
- AST evidence: `ast.json` — AST branches 4 · returns 0 · calls 13
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** apply 가 엔진 capability 만 운반하고 일반 변경엔 3 초 문구가 없음을 고정. 「균형형」 token 으로 진행.

**a217 편집 예정(design).** D7: 버튼 라벨을 REAPPLY 로 — 하향 아닌 REAPPLY 는 일반 변경(3 초 없음)이므로 단언 그대로.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| 픽스처 State | 편입 · effective BALANCED | 시험 | — |

불변식: 시험 함수.

## Branches and early returns

Exact AST return positions: 

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 342:2` | `if !strings.Contains(preview, 'name="capability" value="opaque-engine-capability"') {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B2 | `if at 345:2` | `if strings.Contains(preview, "3초") {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B3 | `range at 348:2` | `for _, forbidden := range []string{` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B4 | `if at 352:3` | `if strings.Contains(preview, forbidden) {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `managedPolicyState` | 기계 열거(pre-edit) | 원문 L335 참조 | AST L335 |
| `policyHarness` | 기계 열거(pre-edit) | 원문 L336 참조 | AST L336 |
| `h.authenticate` | 기계 열거(pre-edit) | 원문 L337 참조 | AST L337 |
| `actionToken` | 기계 열거(pre-edit) | 원문 L338 참조 | AST L338 |
| `h.page` | 기계 열거(pre-edit) | 원문 L338 참조 | AST L338 |
| `body` | 기계 열거(pre-edit) | 원문 L339 참조 | AST L339 |
| `h.post` | 기계 열거(pre-edit) | 원문 L339 참조 | AST L339 |
| `strings.Contains` | 기계 열거(pre-edit) | 원문 L342 참조 | AST L342 |
| `t.Fatalf` | 기계 열거(pre-edit) | 원문 L343 참조 | AST L343 |
| `t.Errorf` | 기계 열거(pre-edit) | 원문 L353 참조 | AST L353 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a217 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: 버튼 라벨.
- High-risk impact: no.
