# Function Logic Map: `writePositionPolicyRPCError`

- Source: `internal/app/engine/position_policy_transport.go` (269-299)
- Qualified: `writePositionPolicyRPCError`
- Revision: `current` — 편집 후 판(a217 GREEN, HEAD `2608df408` + 작업 트리), `source_sha256` 3480da47b52e5c03…
- AST evidence: `ast.json` — AST branches 13 · returns 0 · calls 14
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.

**역할.** 엔진 RPC 오류를 상태 코드 · 코드 문자열로 바꿈(errors.Is 순서대로 첫 일치).

**a217 편집(반영 — design 근거).** R3: 하향 확인 누락(`ErrLowerProtectionConfirmationRequired`)을 일반 확인 갈래보다 먼저 `lower_confirmation_required` 로.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `err` | 명령 오류 | 서비스 | 모르는 오류 → 500 internal |

불변식: 응답 본문은 code · message 뿐.

## Branches and early returns

Exact AST return positions: 

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `switch at 271:2` | `switch {` | 원문 참조(편집 후) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestA217LowerConfirmationHasItsOwnRPCCode` |
| B2 | `case at 272:2` | `case errors.Is(err, positionpolicy.ErrInvalidRequest):` | 원문 참조(편집 후) | — | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B3 | `case at 274:2` | `case errors.Is(err, positionpolicy.ErrPositionNotFound):` | 원문 참조(편집 후) | — | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B4 | `case at 276:2` | `case errors.Is(err, positionpolicy.ErrVersionMismatch):` | 원문 참조(편집 후) | — | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B5 | `case at 278:2` | `case errors.Is(err, positionpolicy.ErrExitConflict):` | 원문 참조(편집 후) | — | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B6 | `case at 280:2` | `case errors.Is(err, positionpolicy.ErrUnknownState):` | 원문 참조(편집 후) | — | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B7 | `case at 282:2` | `case errors.Is(err, positionpolicy.ErrIneligible):` | 원문 참조(편집 후) | — | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B8 | `case at 284:2` | `case errors.Is(err, positionpolicy.ErrCapabilityTooEarly):` | 원문 참조(편집 후) | — | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B9 | `case at 286:2` | `case errors.Is(err, positionpolicy.ErrCapabilityExpired):` | 원문 참조(편집 후) | — | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B10 | `case at 288:2` | `case errors.Is(err, positionpolicy.ErrCapabilityStale):` | 원문 참조(편집 후) | — | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B11 | `case at 290:2` | `case errors.Is(err, positionpolicy.ErrCapabilityInvalid):` | 원문 참조(편집 후) | — | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B12 | `case at 292:2` | `case errors.Is(err, positionpolicy.ErrLowerProtectionConfirmationRequired):` | 원문 참조(편집 후) | — | taken: `TestA217LowerConfirmationHasItsOwnRPCCode` |
| B13 | `case at 295:2` | `case errors.Is(err, positionpolicy.ErrConfirmationRequired):` | 원문 참조(편집 후) | — | taken: `TestA217LowerConfirmationHasItsOwnRPCCode` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `errors.Is` | 기계 열거(post-edit) | 원문 L272 참조 | AST L272 |
| `writeRPCError` | 기계 열거(post-edit) | 원문 L298 참조 | AST L298 |
| `err.Error` | 기계 열거(post-edit) | 원문 L298 참조 | AST L298 |

## State mutations and fallbacks

- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문 · 호출 표와 소스의 a217 한글 주석이 정본. 편집 전 판은 git 이력(커밋 43ecf88c3).

## Safety conclusion

- Safe edit boundary: switch case 하나.
- High-risk impact: no(오류 표기).
