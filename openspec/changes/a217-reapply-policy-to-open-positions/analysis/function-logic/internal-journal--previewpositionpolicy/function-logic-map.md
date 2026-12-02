# Function Logic Map: `previewPositionPolicy`

- Source: `internal/journal/position_policy.go` (215-294)
- Qualified: `previewPositionPolicy`
- Revision: `current` — 편집 후 판(a217 GREEN, HEAD `14e2308b3` + 작업 트리), `source_sha256` dfd0215bfd458f99…
- AST evidence: `ast.json` — AST branches 23 · returns 13 · calls 9
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.

**역할.** 쓰기 없는 순수 판정: CAS · CLOSING/미체결 exit(RELEASE/READOPT 만 거부) · 포지션 상태 · 명령별 after 계산.

**a217 편집(반영 — design 근거).** 미체결 exit/CLOSING 거부 조건에 REAPPLY 를 더하고, switch 에 REAPPLY case(편입 provenance · MANAGED, desired = effective = 대상). exit 행 판정은 PlanReapply 가 함.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `current` | lifecycle + exit 요약 State | `positionPolicyTx` | — |
| `req.Action` | OVERRIDE · INHERIT · RELEASE · READOPT | Request | B20 default → ErrInvalidRequest |

불변식: 쓰기 없음. OVERRIDE/INHERIT 은 미체결 exit 를 통과시킴(B3 은 RELEASE/READOPT 만).

## Branches and early returns

Exact AST return positions: 217:3, 223:4, 229:3, 244:4, 249:4, 254:4, 257:4, 263:4, 266:4, 279:4, 282:4, 288:3, 290:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 216:2` | `if current.AdoptionGeneration != req.ExpectedGeneration \|\| current.Version != req.ExpectedVersion {` | 원문 참조(편집 후) | return(L217) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation` |
| B2 | `if at 219:2` | `if current.PositionState == PositionClosing \|\| current.HasPendingExit {` | 원문 참조(편집 후) | — | taken: `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation`, `TestPositionPolicyRejectsFreeActorReasonAndUnknownState` 외 1 |
| B3 | `if at 221:3` | `if req.Action == positionpolicy.ActionRelease \|\| req.Action == positionpolicy.ActionReadopt \|\|` | 원문 참조(편집 후) | return(L223) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation`, `TestPositionPolicyRejectsFreeActorReasonAndUnknownState` |
| B4 | `switch at 226:2` | `switch current.PositionState {` | 원문 참조(편집 후) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` |
| B5 | `case at 227:2` | `case PositionOpening, PositionOpen, PositionScaling, PositionClosing:` | 원문 참조(편집 후) | — | taken: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` 외 26 |
| B6 | `case at 228:2` | `default:` | 원문 참조(편집 후) | return(L229) | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B7 | `if at 235:2` | `if current.Version == 0 {` | 원문 참조(편집 후) | — | taken: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` 외 26 |
| B8 | `switch at 241:2` | `switch req.Action {` | 원문 참조(편집 후) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` |
| B9 | `case at 242:2` | `case positionpolicy.ActionOverride:` | 원문 참조(편집 후) | — | taken: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyCommandsNeverRebindSavedExitSnapshot` 외 3 |
| B10 | `if at 243:3` | `if current.Status != positionpolicy.StatusManaged {` | 원문 참조(편집 후) | return(L244) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyCommandsNeverRebindSavedExitSnapshot` |
| B11 | `case at 247:2` | `case positionpolicy.ActionInherit:` | 원문 참조(편집 후) | — | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B12 | `if at 248:3` | `if current.Status != positionpolicy.StatusManaged {` | 원문 참조(편집 후) | return(L249) | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B13 | `case at 252:2` | `case positionpolicy.ActionRelease:` | 원문 참조(편집 후) | — | taken: `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration`, `TestReadOnlyPositionPoliciesPreservesReleasedLifecycle` 외 8 |
| B14 | `if at 253:3` | `if !current.ExternalLifecycleEligible() {` | 원문 참조(편집 후) | return(L254) | taken: `TestPositionPolicyReleaseAndReadoptRequireExternalAdoptionAtJournalBoundary` |
| B15 | `if at 256:3` | `if current.Status != positionpolicy.StatusManaged {` | 원문 참조(편집 후) | return(L257) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration`, `TestReadOnlyPositionPoliciesPreservesReleasedLifecycle` |
| B16 | `case at 261:2` | `case positionpolicy.ActionReadopt:` | 원문 참조(편집 후) | — | taken: `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration`, `TestPositionPolicyReadoptResetsExitStateAtFreshT0` 외 5 |
| B17 | `if at 262:3` | `if !current.ExternalLifecycleEligible() {` | 원문 참조(편집 후) | return(L263) | taken: `TestPositionPolicyReleaseAndReadoptRequireExternalAdoptionAtJournalBoundary`, `TestPositionPolicyReadoptRejectsIneligibleHolding` |
| B18 | `if at 265:3` | `if current.Status != positionpolicy.StatusReleased {` | 원문 참조(편집 후) | return(L266) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration`, `TestPositionPolicyReadoptResetsExitStateAtFreshT0` |
| B19 | `if at 273:3` | `if after.EffectivePolicyID == "" {` | 원문 참조(편집 후) | — | taken: `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` |
| B20 | `case at 276:2` | `case positionpolicy.ActionReapply:` | 원문 참조(편집 후) | — | taken: `TestA217ReapplyKeepsProgressAndProtectionWithoutApproval`, `TestA217ApprovedLoweringWritesTheNewProtectionAndAuditsIt` 외 12 |
| B21 | `if at 278:3` | `if !current.ExternalLifecycleEligible() {` | 원문 참조(편집 후) | return(L279) | taken: `TestA217RefusalsWriteNothing` |
| B22 | `if at 281:3` | `if current.Status != positionpolicy.StatusManaged {` | 원문 참조(편집 후) | return(L282) | taken: `TestA217ReleasedPositionIsRefused` |
| B23 | `case at 287:2` | `default:` | 원문 참조(편집 후) | return(L288) | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `fmt.Errorf` | 기계 열거(post-edit) | 원문 L229 참조 | AST L229 |
| `Format` | 기계 열거(post-edit) | 원문 L234 참조 | AST L234 |
| `req.At.UTC` | 기계 열거(post-edit) | 원문 L234 참조 | AST L234 |
| `strings.TrimSpace` | 기계 열거(post-edit) | 원문 L246 참조 | AST L246 |
| `current.ExternalLifecycleEligible` | 기계 열거(post-edit) | 원문 L253 참조 | AST L253 |

## State mutations and fallbacks

- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문 · 호출 표와 소스의 a217 한글 주석이 정본. 편집 전 판은 git 이력(커밋 43ecf88c3).

## Safety conclusion

- Safe edit boundary: B3 조건과 B8 switch 의 새 case.
- High-risk impact: yes(거부 판정 — 미체결 청산 중 정책 교체 금지).
