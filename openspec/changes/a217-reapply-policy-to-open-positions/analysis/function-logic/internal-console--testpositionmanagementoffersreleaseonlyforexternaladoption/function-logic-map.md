# Function Logic Map: `TestPositionManagementOffersReleaseOnlyForExternalAdoption`

- Source: `internal/console/position_policy_test.go` (302-332)
- Qualified: `TestPositionManagementOffersReleaseOnlyForExternalAdoption`
- Revision: `current` — 편집 전 판(Go 소스 = base `dace86eac` 와 같은 바이트), `source_sha256` c5ad77b135bb7372…
- AST evidence: `ast.json` — AST branches 5 · returns 0 · calls 20
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** 엔진 진입 행은 정책 버튼은 있고 해제는 없음, 편입 행은 해제 있음을 고정.

**a217 편집 예정(design).** D7: 엔진 진입 하위 시험의 「균형형」 요구를 「정책 버튼 없음 + 안내 문구」로.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| 픽스처 State | managedPolicyState | 시험 | — |

불변식: 시험 함수.

## Branches and early returns

Exact AST return positions: 

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 311:3` | `if strings.Contains(page, "자동관리 해제") {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B2 | `range at 314:3` | `for _, want := range []string{"균형형", string(positionpolicy.ProvenanceEngineEntry), string(positionpolicy.EligibilityExitOnly)} {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B3 | `if at 315:4` | `if !strings.Contains(page, want) {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B4 | `range at 326:3` | `for _, want := range []string{"자동관리 해제", string(positionpolicy.ProvenanceExternalAdoption), string(positionpolicy.EligibilityExternalLifecycle)} {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B5 | `if at 327:4` | `if !strings.Contains(page, want) {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `t.Run` | 기계 열거(pre-edit) | 원문 L303 참조 | AST L303 |
| `managedPolicyState` | 기계 열거(pre-edit) | 원문 L304 참조 | AST L304 |
| `policyHarness` | 기계 열거(pre-edit) | 원문 L308 참조 | AST L308 |
| `h.authenticate` | 기계 열거(pre-edit) | 원문 L309 참조 | AST L309 |
| `h.page` | 기계 열거(pre-edit) | 원문 L310 참조 | AST L310 |
| `strings.Contains` | 기계 열거(pre-edit) | 원문 L311 참조 | AST L311 |
| `t.Fatal` | 기계 열거(pre-edit) | 원문 L312 참조 | AST L312 |
| `string` | 기계 열거(pre-edit) | 원문 L314 참조 | AST L314 |
| `t.Errorf` | 기계 열거(pre-edit) | 원문 L316 참조 | AST L316 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a217 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: 엔진 진입 하위 시험 기대값.
- High-risk impact: no.
