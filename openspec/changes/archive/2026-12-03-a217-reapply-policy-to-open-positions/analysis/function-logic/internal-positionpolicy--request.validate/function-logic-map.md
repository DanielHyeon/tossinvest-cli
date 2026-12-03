# Function Logic Map: `Request.Validate`

- Source: `internal/positionpolicy/model.go` (150-201)
- Qualified: `Request.Validate`
- Revision: `current` — 편집 후 판(a217 GREEN, HEAD `2608df408` + 작업 트리), `source_sha256` db4417a68a527977…
- AST evidence: `ast.json` — AST branches 18 · returns 12 · calls 21
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.

**역할.** 명령 요청의 서버 정의 모양 검증: 위치 · generation · version, actor, action/reason 쌍, 정책 ID(OVERRIDE 만), 시각, READOPT 관측.

**a217 편집(반영 — design 근거).** REAPPLY action/reason 쌍, REAPPLY 만 사본 포함 대상(`IsReapplyTarget`), Reapply 필드는 REAPPLY 만.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `r.Action` | 4 enum | 콘솔 token | B3 → ErrInvalidRequest |
| `r.PolicyID` | OVERRIDE 만 등록 정책 | 콘솔 token | B6 · B7 → ErrInvalidRequest |

불변식: 자유 문자열 actor/reason 거부, READOPT 관측은 엔진만 채움.

## Branches and early returns

Exact AST return positions: 152:3, 155:3, 165:3, 170:4, 175:4, 178:3, 181:3, 186:4, 190:5, 194:3, 198:3, 200:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 151:2` | `if strings.TrimSpace(r.PositionID) == "" \|\| r.ExpectedGeneration < 1 \|\| r.ExpectedVersion < 0 {` | 원문 참조(편집 후) | return(L152) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation` |
| B2 | `if at 154:2` | `if r.Actor != ActorLocalOperator {` | 원문 참조(편집 후) | return(L155) | taken: `TestPositionPolicyRejectsFreeActorReasonAndUnknownState` |
| B3 | `if at 164:2` | `if wantReason == "" \|\| r.Reason != wantReason {` | 원문 참조(편집 후) | return(L165) | taken: `TestPositionPolicyRejectsFreeActorReasonAndUnknownState`, `TestA217ValidateAcceptsTheCopyOnlyForReapply` |
| B4 | `if at 168:2` | `if r.Action == ActionOverride {` | 원문 참조(편집 후) | — | taken: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyCommandsNeverRebindSavedExitSnapshot` 외 4 |
| B5 | `else at 172:9` | `} else if r.Action == ActionReapply {` | 원문 참조(편집 후) | — | taken: `TestA217ReapplyKeepsProgressAndProtectionWithoutApproval`, `TestA217ApprovedLoweringWritesTheNewProtectionAndAuditsIt` 외 23 |
| B6 | `if at 169:3` | `if _, ok := exitpolicy.CommonPolicyByID(policyID); !ok {` | 원문 참조(편집 후) | return(L170) | taken: `TestA217ValidateAcceptsTheCopyOnlyForReapply` |
| B7 | `if at 172:9` | `} else if r.Action == ActionReapply {` | 원문 참조(편집 후) | — | taken: `TestA217ReapplyKeepsProgressAndProtectionWithoutApproval`, `TestA217ApprovedLoweringWritesTheNewProtectionAndAuditsIt` 외 23 |
| B8 | `else at 177:9` | `} else if policyID != "" {` | 원문 참조(편집 후) | return(L178) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` |
| B9 | `if at 174:3` | `if !IsReapplyTarget(policyID) {` | 원문 참조(편집 후) | return(L175) | taken: `TestA217RefusalsWriteNothing`, `TestA217ValidateAcceptsTheCopyOnlyForReapply` |
| B10 | `if at 177:9` | `} else if policyID != "" {` | 원문 참조(편집 후) | return(L178) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` |
| B11 | `if at 180:2` | `if r.At.IsZero() {` | 원문 참조(편집 후) | return(L181) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation` |
| B12 | `if at 183:2` | `if r.Action == ActionReadopt {` | 원문 참조(편집 후) | — | taken: `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration`, `TestPositionPolicyReadoptResetsExitStateAtFreshT0` 외 5 |
| B13 | `else at 193:9` | `} else if r.ReAdoption != nil {` | 원문 참조(편집 후) | return(L194) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation` |
| B14 | `if at 184:3` | `if r.ReAdoption == nil \|\| strings.TrimSpace(r.ReAdoption.ObservedPrice) == "" \|\|` | 원문 참조(편집 후) | return(L186) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration`, `TestPositionPolicyReadoptResetsExitStateAtFreshT0` |
| B15 | `if at 188:3` | `if id := strings.TrimSpace(r.ReAdoption.PolicyID); id != "" {` | 원문 참조(편집 후) | — | taken: `TestPositionPolicyReadoptResetsExitStateAtFreshT0`, `TestPositionPolicyReleaseAndReadoptRequireExternalAdoptionAtJournalBoundary` 외 4 |
| B16 | `if at 189:4` | `if _, ok := exitpolicy.CommonPolicyByID(id); !ok {` | 원문 참조(편집 후) | return(L190) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReadoptResetsExitStateAtFreshT0`, `TestPositionPolicyReleaseAndReadoptRequireExternalAdoptionAtJournalBoundary` |
| B17 | `if at 193:9` | `} else if r.ReAdoption != nil {` | 원문 참조(편집 후) | return(L194) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation` |
| B18 | `if at 197:2` | `if r.Reapply != nil && r.Action != ActionReapply {` | 원문 참조(편집 후) | return(L198) | taken: `TestA217ValidateAcceptsTheCopyOnlyForReapply` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `strings.TrimSpace` | 기계 열거(post-edit) | 원문 L151 참조 | AST L151 |
| `fmt.Errorf` | 기계 열거(post-edit) | 원문 L152 참조 | AST L152 |
| `exitpolicy.CommonPolicyByID` | 기계 열거(post-edit) | 원문 L169 참조 | AST L169 |
| `IsReapplyTarget` | 기계 열거(post-edit) | 원문 L174 참조 | AST L174 |
| `r.At.IsZero` | 기계 열거(post-edit) | 원문 L180 참조 | AST L180 |

## State mutations and fallbacks

- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문 · 호출 표와 소스의 a217 한글 주석이 정본. 편집 전 판은 git 이력(커밋 43ecf88c3).

## Safety conclusion

- Safe edit boundary: action 표 · 정책 ID 갈래.
- High-risk impact: yes(명령 경계 검증).
