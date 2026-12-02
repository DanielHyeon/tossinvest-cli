# Function Logic Map: `previewPositionPolicy`

- Source: `internal/journal/position_policy.go` (206-272)
- Qualified: `previewPositionPolicy`
- Revision: `current` — 편집 전 판(Go 소스 = base `dace86eac` 와 같은 바이트), `source_sha256` d50e9063ddde4571…
- AST evidence: `ast.json` — AST branches 20 · returns 11 · calls 7
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** 쓰기 없는 순수 판정: CAS · CLOSING/미체결 exit(RELEASE/READOPT 만 거부) · 포지션 상태 · 명령별 after 계산.

**a217 편집 예정(design).** D1: REAPPLY 를 B3 의 미체결 exit/CLOSING 거부에 포함, B8 switch 에 REAPPLY case(편입 provenance · MANAGED · LADDER · 대상 ≠ 현재 · 등록 정책).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `current` | lifecycle + exit 요약 State | `positionPolicyTx` | — |
| `req.Action` | OVERRIDE · INHERIT · RELEASE · READOPT | Request | B20 default → ErrInvalidRequest |

불변식: 쓰기 없음. OVERRIDE/INHERIT 은 미체결 exit 를 통과시킴(B3 은 RELEASE/READOPT 만).

## Branches and early returns

Exact AST return positions: 208:3, 212:4, 218:3, 233:4, 238:4, 243:4, 246:4, 252:4, 255:4, 266:3, 268:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 207:2` | `if current.AdoptionGeneration != req.ExpectedGeneration \|\| current.Version != req.ExpectedVersion {` | 원문 참조(편집 전) | return(L208) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation` |
| B2 | `if at 210:2` | `if current.PositionState == PositionClosing \|\| current.HasPendingExit {` | 원문 참조(편집 전) | — | taken: `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation`, `TestPositionPolicyRejectsFreeActorReasonAndUnknownState` |
| B3 | `if at 211:3` | `if req.Action == positionpolicy.ActionRelease \|\| req.Action == positionpolicy.ActionReadopt {` | 원문 참조(편집 전) | return(L212) | taken: `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation`, `TestPositionPolicyRejectsFreeActorReasonAndUnknownState` |
| B4 | `switch at 215:2` | `switch current.PositionState {` | 원문 참조(편집 전) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` |
| B5 | `case at 216:2` | `case PositionOpening, PositionOpen, PositionScaling, PositionClosing:` | 원문 참조(편집 전) | — | taken: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` 외 12 |
| B6 | `case at 217:2` | `default:` | 원문 참조(편집 전) | return(L218) | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B7 | `if at 224:2` | `if current.Version == 0 {` | 원문 참조(편집 전) | — | taken: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` 외 12 |
| B8 | `switch at 230:2` | `switch req.Action {` | 원문 참조(편집 전) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` |
| B9 | `case at 231:2` | `case positionpolicy.ActionOverride:` | 원문 참조(편집 전) | — | taken: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyCommandsNeverRebindSavedExitSnapshot` 외 2 |
| B10 | `if at 232:3` | `if current.Status != positionpolicy.StatusManaged {` | 원문 참조(편집 전) | return(L233) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyCommandsNeverRebindSavedExitSnapshot` |
| B11 | `case at 236:2` | `case positionpolicy.ActionInherit:` | 원문 참조(편집 전) | — | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B12 | `if at 237:3` | `if current.Status != positionpolicy.StatusManaged {` | 원문 참조(편집 전) | return(L238) | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B13 | `case at 241:2` | `case positionpolicy.ActionRelease:` | 원문 참조(편집 전) | — | taken: `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration`, `TestReadOnlyPositionPoliciesPreservesReleasedLifecycle` 외 7 |
| B14 | `if at 242:3` | `if !current.ExternalLifecycleEligible() {` | 원문 참조(편집 전) | return(L243) | taken: `TestPositionPolicyReleaseAndReadoptRequireExternalAdoptionAtJournalBoundary` |
| B15 | `if at 245:3` | `if current.Status != positionpolicy.StatusManaged {` | 원문 참조(편집 전) | return(L246) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration`, `TestReadOnlyPositionPoliciesPreservesReleasedLifecycle` |
| B16 | `case at 250:2` | `case positionpolicy.ActionReadopt:` | 원문 참조(편집 전) | — | taken: `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration`, `TestPositionPolicyReadoptResetsExitStateAtFreshT0` 외 5 |
| B17 | `if at 251:3` | `if !current.ExternalLifecycleEligible() {` | 원문 참조(편집 전) | return(L252) | taken: `TestPositionPolicyReleaseAndReadoptRequireExternalAdoptionAtJournalBoundary`, `TestPositionPolicyReadoptRejectsIneligibleHolding` |
| B18 | `if at 254:3` | `if current.Status != positionpolicy.StatusReleased {` | 원문 참조(편집 전) | return(L255) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration`, `TestPositionPolicyReadoptResetsExitStateAtFreshT0` |
| B19 | `if at 262:3` | `if after.EffectivePolicyID == "" {` | 원문 참조(편집 전) | — | taken: `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` |
| B20 | `case at 265:2` | `default:` | 원문 참조(편집 전) | return(L266) | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `fmt.Errorf` | 기계 열거(pre-edit) | 원문 L218 참조 | AST L218 |
| `Format` | 기계 열거(pre-edit) | 원문 L223 참조 | AST L223 |
| `req.At.UTC` | 기계 열거(pre-edit) | 원문 L223 참조 | AST L223 |
| `strings.TrimSpace` | 기계 열거(pre-edit) | 원문 L235 참조 | AST L235 |
| `current.ExternalLifecycleEligible` | 기계 열거(pre-edit) | 원문 L242 참조 | AST L242 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a217 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: B3 조건과 B8 switch 의 새 case.
- High-risk impact: yes(거부 판정 — 미체결 청산 중 정책 교체 금지).
