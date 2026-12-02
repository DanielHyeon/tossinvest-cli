# Function Logic Map: `PositionPolicyCommandService.Apply`

- Source: `internal/app/engine/position_policy_command.go` (181-218)
- Qualified: `PositionPolicyCommandService.Apply`
- Revision: `current` — 편집 후 판(a217 GREEN, HEAD `14e2308b3` + 작업 트리), `source_sha256` 24f9c5db95e20abd…
- AST evidence: `ast.json` — AST branches 6 · returns 7 · calls 8
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.

**역할.** 1 회용 capability 검증 → 위험 명령(RELEASE/READOPT) 확인 체크 → capability 소비 → 현재 State == preview before → journal 적용 → 결과 == preview after.

**a217 편집(반영 — design 근거).** 확인 필수 조건에 `grant.request.LowersProtection()`(하향 REAPPLY) 추가.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `apply.Capability` | 발급된 1 회용 token | 콘솔 | B1 → capability 오류 |
| `apply.Confirmed` | 체크박스 | 콘솔 | B2 → ErrConfirmationRequired, 미소비 |

불변식: 확인 누락은 capability 를 소비하지 않음, 그 뒤 실패는 소비.

## Branches and early returns

Exact AST return positions: 187:3, 195:3, 204:3, 207:3, 211:3, 214:3, 217:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 186:2` | `if err != nil {` | 원문 참조(편집 후) | return(L187) | taken: `TestPositionPolicyCapabilityRequiresPreviewIsTimedAndOneTime`, `TestPositionPolicyDangerousCapabilityRequiresServerSideConfirmation` 외 3 |
| B2 | `if at 190:2` | `if (grant.request.Action == positionpolicy.ActionRelease \|\|` | 원문 참조(편집 후) | return(L195) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyCapabilityRequiresPreviewIsTimedAndOneTime`, `TestPositionPolicyDangerousCapabilityRequiresServerSideConfirmation` |
| B3 | `if at 203:2` | `if err != nil {` | 원문 참조(편집 후) | return(L204) | taken: `TestPositionPolicyCapabilityRejectsExpiryOtherEngineStaleAndConcurrentReplay` |
| B4 | `if at 206:2` | `if current != grant.before {` | 원문 참조(편집 후) | return(L207) | taken: `TestPositionPolicyCapabilityRejectsExpiryOtherEngineStaleAndConcurrentReplay` |
| B5 | `if at 210:2` | `if err != nil {` | 원문 참조(편집 후) | return(L211) | taken: `TestPositionPolicyCapabilityRejectsExpiryOtherEngineStaleAndConcurrentReplay` |
| B6 | `if at 213:2` | `if result != grant.after {` | 원문 참조(편집 후) | return(L214) | taken: `TestPositionPolicyCapabilityRejectsExpiryOtherEngineStaleAndConcurrentReplay` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `s.mu.Lock` | 기계 열거(post-edit) | 원문 L183 참조 | AST L183 |
| `s.mu.Unlock` | 기계 열거(post-edit) | 원문 L184 참조 | AST L184 |
| `s.verifyCapability` | 기계 열거(post-edit) | 원문 L185 참조 | AST L185 |
| `grant.request.LowersProtection` | 기계 열거(post-edit) | 원문 L191 참조 | AST L191 |
| `append` | 기계 열거(post-edit) | 원문 L201 참조 | AST L201 |
| `s.j.PositionPolicy` | 기계 열거(post-edit) | 원문 L202 참조 | AST L202 |
| `s.j.ApplyPositionPolicy` | 기계 열거(post-edit) | 원문 L209 참조 | AST L209 |
| `fmt.Errorf` | 기계 열거(post-edit) | 원문 L214 참조 | AST L214 |

## State mutations and fallbacks

- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문 · 호출 표와 소스의 a217 한글 주석이 정본. 편집 전 판은 git 이력(커밋 43ecf88c3).

## Safety conclusion

- Safe edit boundary: B2 조건식.
- High-risk impact: yes(위험 명령 확인).
