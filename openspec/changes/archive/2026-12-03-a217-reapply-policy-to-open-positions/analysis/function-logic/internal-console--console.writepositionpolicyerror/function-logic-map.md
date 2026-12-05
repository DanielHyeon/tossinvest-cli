# Function Logic Map: `Console.writePositionPolicyError`

- Source: `internal/console/position_policy.go` (428-461)
- Qualified: `Console.writePositionPolicyError`
- Revision: `current` — 편집 후 판(a217 GREEN, HEAD `2608df408` + 작업 트리), `source_sha256` 82c80ccf5268af02…
- AST evidence: `ast.json` — AST branches 11 · returns 0 · calls 20
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.

**역할.** 정책 명령 오류를 운영자 문구 · 상태 코드로 바꿈.

**a217 편집(반영 — design 근거).** R3: 하향 확인 누락 전용 문구 갈래를 일반 확인 갈래 앞에.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `err` | 명령 오류 | 엔진 RPC | default → 400 + 원문 |

불변식: 아무것도 쓰지 않았다는 문장을 유지.

## Branches and early returns

Exact AST return positions: 

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `switch at 429:2` | `switch {` | 원문 참조(편집 후) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReleaseCarriesEngineCapabilityAndCheckbox`, `TestPositionPolicyStaleReturns412AndNeverRetries` |
| B2 | `case at 430:2` | `case errors.Is(err, positionpolicy.ErrVersionMismatch):` | 원문 참조(편집 후) | — | taken: `TestPositionPolicyStaleReturns412AndNeverRetries` |
| B3 | `case at 433:2` | `case errors.Is(err, positionpolicy.ErrExitConflict):` | 원문 참조(편집 후) | — | taken: `TestPositionPolicyActiveExitConflictIs409` |
| B4 | `case at 436:2` | `case errors.Is(err, positionpolicy.ErrIneligible):` | 원문 참조(편집 후) | — | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B5 | `case at 439:2` | `case errors.Is(err, positionpolicy.ErrCapabilityTooEarly):` | 원문 참조(편집 후) | — | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B6 | `case at 442:2` | `case errors.Is(err, positionpolicy.ErrCapabilityExpired):` | 원문 참조(편집 후) | — | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B7 | `case at 445:2` | `case errors.Is(err, positionpolicy.ErrCapabilityStale):` | 원문 참조(편집 후) | — | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B8 | `case at 448:2` | `case errors.Is(err, positionpolicy.ErrCapabilityInvalid):` | 원문 참조(편집 후) | — | taken: `TestARefusedPolicyChangeKeepsTheCachedReading` |
| B9 | `case at 451:2` | `case errors.Is(err, positionpolicy.ErrLowerProtectionConfirmationRequired):` | 원문 참조(편집 후) | — | taken: `TestA217UnconfirmedLowerSaysItIsAboutLowering` |
| B10 | `case at 455:2` | `case errors.Is(err, positionpolicy.ErrConfirmationRequired):` | 원문 참조(편집 후) | — | taken: `TestPositionPolicyReleaseCarriesEngineCapabilityAndCheckbox` |
| B11 | `case at 458:2` | `default:` | 원문 참조(편집 후) | — | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `errors.Is` | 기계 열거(post-edit) | 원문 L430 참조 | AST L430 |
| `c.refuse` | 기계 열거(post-edit) | 원문 L431 참조 | AST L431 |
| `err.Error` | 기계 열거(post-edit) | 원문 L459 참조 | AST L459 |

## State mutations and fallbacks

- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문 · 호출 표와 소스의 a217 한글 주석이 정본. 편집 전 판은 git 이력(커밋 43ecf88c3).

## Safety conclusion

- Safe edit boundary: switch case 하나.
- High-risk impact: no(문구).
