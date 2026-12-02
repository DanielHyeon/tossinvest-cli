# Function Logic Map: `Request.Validate`

- Source: `internal/positionpolicy/model.go` (146-187)
- Qualified: `Request.Validate`
- Revision: `current` — 편집 전 판(Go 소스 = base `dace86eac` 와 같은 바이트), `source_sha256` dc7b7532858e5487…
- AST evidence: `ast.json` — AST branches 14 · returns 10 · calls 18
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** 명령 요청의 서버 정의 모양 검증: 위치 · generation · version, actor, action/reason 쌍, 정책 ID(OVERRIDE 만), 시각, READOPT 관측.

**a217 편집 예정(design).** D1 · D4: REAPPLY action/reason 쌍, REAPPLY 의 정책 ID(등록 3 개), 하향 플래그는 REAPPLY 만.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `r.Action` | 4 enum | 콘솔 token | B3 → ErrInvalidRequest |
| `r.PolicyID` | OVERRIDE 만 등록 정책 | 콘솔 token | B6 · B7 → ErrInvalidRequest |

불변식: 자유 문자열 actor/reason 거부, READOPT 관측은 엔진만 채움.

## Branches and early returns

Exact AST return positions: 148:3, 151:3, 160:3, 165:4, 168:3, 171:3, 176:4, 180:5, 184:3, 186:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 147:2` | `if strings.TrimSpace(r.PositionID) == "" \|\| r.ExpectedGeneration < 1 \|\| r.ExpectedVersion < 0 {` | 원문 참조(편집 전) | return(L148) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation` |
| B2 | `if at 150:2` | `if r.Actor != ActorLocalOperator {` | 원문 참조(편집 전) | return(L151) | taken: `TestPositionPolicyRejectsFreeActorReasonAndUnknownState` |
| B3 | `if at 159:2` | `if wantReason == "" \|\| r.Reason != wantReason {` | 원문 참조(편집 전) | return(L160) | taken: `TestPositionPolicyRejectsFreeActorReasonAndUnknownState` |
| B4 | `if at 163:2` | `if r.Action == ActionOverride {` | 원문 참조(편집 전) | — | taken: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyCommandsNeverRebindSavedExitSnapshot` 외 2 |
| B5 | `else at 167:9` | `} else if policyID != "" {` | 원문 참조(편집 전) | return(L168) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` |
| B6 | `if at 164:3` | `if _, ok := exitpolicy.CommonPolicyByID(policyID); !ok {` | 원문 참조(편집 전) | return(L165) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyCommandsNeverRebindSavedExitSnapshot` |
| B7 | `if at 167:9` | `} else if policyID != "" {` | 원문 참조(편집 전) | return(L168) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` |
| B8 | `if at 170:2` | `if r.At.IsZero() {` | 원문 참조(편집 전) | return(L171) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation` |
| B9 | `if at 173:2` | `if r.Action == ActionReadopt {` | 원문 참조(편집 전) | — | taken: `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration`, `TestPositionPolicyReadoptResetsExitStateAtFreshT0` 외 5 |
| B10 | `else at 183:9` | `} else if r.ReAdoption != nil {` | 원문 참조(편집 전) | return(L184) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation` |
| B11 | `if at 174:3` | `if r.ReAdoption == nil \|\| strings.TrimSpace(r.ReAdoption.ObservedPrice) == "" \|\|` | 원문 참조(편집 전) | return(L176) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration`, `TestPositionPolicyReadoptResetsExitStateAtFreshT0` |
| B12 | `if at 178:3` | `if id := strings.TrimSpace(r.ReAdoption.PolicyID); id != "" {` | 원문 참조(편집 전) | — | taken: `TestPositionPolicyReadoptResetsExitStateAtFreshT0`, `TestPositionPolicyReleaseAndReadoptRequireExternalAdoptionAtJournalBoundary` 외 4 |
| B13 | `if at 179:4` | `if _, ok := exitpolicy.CommonPolicyByID(id); !ok {` | 원문 참조(편집 전) | return(L180) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReadoptResetsExitStateAtFreshT0`, `TestPositionPolicyReleaseAndReadoptRequireExternalAdoptionAtJournalBoundary` |
| B14 | `if at 183:9` | `} else if r.ReAdoption != nil {` | 원문 참조(편집 전) | return(L184) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `strings.TrimSpace` | 기계 열거(pre-edit) | 원문 L147 참조 | AST L147 |
| `fmt.Errorf` | 기계 열거(pre-edit) | 원문 L148 참조 | AST L148 |
| `exitpolicy.CommonPolicyByID` | 기계 열거(pre-edit) | 원문 L164 참조 | AST L164 |
| `r.At.IsZero` | 기계 열거(pre-edit) | 원문 L170 참조 | AST L170 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a217 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: action 표 · 정책 ID 갈래.
- High-risk impact: yes(명령 경계 검증).
