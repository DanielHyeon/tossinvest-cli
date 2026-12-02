# Function Logic Map: `TestPositionManagementOffersReleaseOnlyForExternalAdoption`

- Source: `internal/console/position_policy_test.go` (303-337)
- Qualified: `TestPositionManagementOffersReleaseOnlyForExternalAdoption`
- Revision: `current` — 편집 후 판(a217 GREEN, HEAD `14e2308b3` + 작업 트리), `source_sha256` 7c25c441a0d3133d…
- AST evidence: `ast.json` — AST branches 6 · returns 0 · calls 22
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.

**역할.** 엔진 진입 행은 정책 버튼은 있고 해제는 없음, 편입 행은 해제 있음을 고정.

**a217 편집(반영 — design 근거).** 뒤집힘(D7): 엔진 진입 하위 시험 — 정책 버튼 0 · 「개시 때 정한 정책으로 끝까지 관리됨」.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| 픽스처 State | managedPolicyState | 시험 | — |

불변식: 시험 함수.

## Branches and early returns

Exact AST return positions: 

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 313:3` | `if strings.Contains(page, "자동관리 해제") {` | 원문 참조(편집 후) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B2 | `if at 316:3` | `if strings.Contains(page, 'name="action_token"') {` | 원문 참조(편집 후) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B3 | `range at 319:3` | `for _, want := range []string{"개시 때 정한 정책으로 끝까지 관리됨", string(positionpolicy.ProvenanceEngineEntry), string(positionpolicy.EligibilityExitOnly)} {` | 원문 참조(편집 후) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B4 | `if at 320:4` | `if !strings.Contains(page, want) {` | 원문 참조(편집 후) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B5 | `range at 331:3` | `for _, want := range []string{"자동관리 해제", string(positionpolicy.ProvenanceExternalAdoption), string(positionpolicy.EligibilityExternalLifecycle)} {` | 원문 참조(편집 후) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B6 | `if at 332:4` | `if !strings.Contains(page, want) {` | 원문 참조(편집 후) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `t.Run` | 기계 열거(post-edit) | 원문 L305 참조 | AST L305 |
| `managedPolicyState` | 기계 열거(post-edit) | 원문 L306 참조 | AST L306 |
| `policyHarness` | 기계 열거(post-edit) | 원문 L310 참조 | AST L310 |
| `h.authenticate` | 기계 열거(post-edit) | 원문 L311 참조 | AST L311 |
| `h.page` | 기계 열거(post-edit) | 원문 L312 참조 | AST L312 |
| `strings.Contains` | 기계 열거(post-edit) | 원문 L313 참조 | AST L313 |
| `t.Fatal` | 기계 열거(post-edit) | 원문 L314 참조 | AST L314 |
| `string` | 기계 열거(post-edit) | 원문 L319 참조 | AST L319 |
| `t.Errorf` | 기계 열거(post-edit) | 원문 L321 참조 | AST L321 |

## State mutations and fallbacks

- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문 · 호출 표와 소스의 a217 한글 주석이 정본. 편집 전 판은 git 이력(커밋 43ecf88c3).

## Safety conclusion

- Safe edit boundary: 엔진 진입 하위 시험 기대값.
- High-risk impact: no.
