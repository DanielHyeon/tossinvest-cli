# Function Logic Map: `PositionPolicyCommandService.Apply`

- Source: `internal/app/engine/position_policy_command.go` (181-217)
- Qualified: `PositionPolicyCommandService.Apply`
- Revision: `current` — 편집 전 판(Go 소스 = base `dace86eac` 와 같은 바이트), `source_sha256` 211e06d12ddddb93…
- AST evidence: `ast.json` — AST branches 6 · returns 7 · calls 7
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** 1 회용 capability 검증 → 위험 명령(RELEASE/READOPT) 확인 체크 → capability 소비 → 현재 State == preview before → journal 적용 → 결과 == preview after.

**a217 편집 예정(design).** D4: 하향 REAPPLY 도 B2 확인 체크 대상. (B6 은 commit 뒤 비교라 D5 의 「아무것도 안 씀」은 journal tx 안 비교로 — edit-surface §8-2.)

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `apply.Capability` | 발급된 1 회용 token | 콘솔 | B1 → capability 오류 |
| `apply.Confirmed` | 체크박스 | 콘솔 | B2 → ErrConfirmationRequired, 미소비 |

불변식: 확인 누락은 capability 를 소비하지 않음, 그 뒤 실패는 소비.

## Branches and early returns

Exact AST return positions: 187:3, 194:3, 203:3, 206:3, 210:3, 213:3, 216:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 186:2` | `if err != nil {` | 원문 참조(편집 전) | return(L187) | taken: `TestPositionPolicyCapabilityRequiresPreviewIsTimedAndOneTime`, `TestPositionPolicyDangerousCapabilityRequiresServerSideConfirmation` 외 2 |
| B2 | `if at 189:2` | `if (grant.request.Action == positionpolicy.ActionRelease \|\|` | 원문 참조(편집 전) | return(L194) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyCapabilityRequiresPreviewIsTimedAndOneTime`, `TestPositionPolicyDangerousCapabilityRequiresServerSideConfirmation` |
| B3 | `if at 202:2` | `if err != nil {` | 원문 참조(편집 전) | return(L203) | taken: `TestPositionPolicyCapabilityRejectsExpiryOtherEngineStaleAndConcurrentReplay` |
| B4 | `if at 205:2` | `if current != grant.before {` | 원문 참조(편집 전) | return(L206) | taken: `TestPositionPolicyCapabilityRejectsExpiryOtherEngineStaleAndConcurrentReplay` |
| B5 | `if at 209:2` | `if err != nil {` | 원문 참조(편집 전) | return(L210) | taken: `TestPositionPolicyCapabilityRejectsExpiryOtherEngineStaleAndConcurrentReplay` |
| B6 | `if at 212:2` | `if result != grant.after {` | 원문 참조(편집 전) | return(L213) | taken: `TestPositionPolicyCapabilityRejectsExpiryOtherEngineStaleAndConcurrentReplay` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `s.mu.Lock` | 기계 열거(pre-edit) | 원문 L183 참조 | AST L183 |
| `s.mu.Unlock` | 기계 열거(pre-edit) | 원문 L184 참조 | AST L184 |
| `s.verifyCapability` | 기계 열거(pre-edit) | 원문 L185 참조 | AST L185 |
| `append` | 기계 열거(pre-edit) | 원문 L200 참조 | AST L200 |
| `s.j.PositionPolicy` | 기계 열거(pre-edit) | 원문 L201 참조 | AST L201 |
| `s.j.ApplyPositionPolicy` | 기계 열거(pre-edit) | 원문 L208 참조 | AST L208 |
| `fmt.Errorf` | 기계 열거(pre-edit) | 원문 L213 참조 | AST L213 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a217 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: B2 조건식.
- High-risk impact: yes(위험 명령 확인).
