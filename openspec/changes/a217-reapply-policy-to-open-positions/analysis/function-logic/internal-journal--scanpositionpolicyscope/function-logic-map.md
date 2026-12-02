# Function Logic Map: `scanPositionPolicyScope`

- Source: `internal/journal/position_policy.go` (296-327)
- Qualified: `scanPositionPolicyScope`
- Revision: `current` — 편집 전 판(Go 소스 = base `dace86eac` 와 같은 바이트), `source_sha256` d50e9063ddde4571…
- AST evidence: `ast.json` — AST branches 4 · returns 2 · calls 7
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** positions × exit_states × 최신 lifecycle 한 행을 `positionpolicy.State` 로 읽음(provenance · eligibility · effective 정책).

**a217 편집 예정(design).** D5: preview before 에 exit 진행 값(policy identity · baseline · high_water · rung · taken · completed)을 넣을 경우 열 추가(edit-surface §8-2 — State 에 넣으면 모든 명령의 Apply B4 가 그 값에 묶임).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `row` | positionPolicySelect 16 열 | SQL | B1 → 오류 |

불변식: RELEASED 면 effective 를 비움(B4).

## Branches and early returns

Exact AST return positions: 304:3, 326:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 301:2` | `if err := row.Scan(&state.PositionID, &state.AccountRef, &state.Market, &state.Symbol,` | 원문 참조(편집 전) | return(L304) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation` |
| B2 | `if at 313:2` | `if hasExit == 1 {` | 원문 참조(편집 전) | — | taken: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation` 외 13 |
| B3 | `if at 316:2` | `if lifecycleGeneration.Valid {` | 원문 참조(편집 전) | — | taken: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` 외 7 |
| B4 | `if at 323:2` | `if state.Status == positionpolicy.StatusReleased {` | 원문 참조(편집 전) | return(L326) | taken: `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration`, `TestReadOnlyPositionPoliciesPreservesReleasedLifecycle` 외 6 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `row.Scan` | 기계 열거(pre-edit) | 원문 L301 참조 | AST L301 |
| `strings.TrimSpace` | 기계 열거(pre-edit) | 원문 L306 참조 | AST L306 |
| `positionpolicy.ClassifyProvenance` | 기계 열거(pre-edit) | 원문 L308 참조 | AST L308 |
| `position.ExitEligible` | 기계 열거(pre-edit) | 원문 L310 참조 | AST L310 |
| `positionpolicy.Status` | 기계 열거(pre-edit) | 원문 L319 참조 | AST L319 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a217 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: 열 · 필드 추가만.
- High-risk impact: 간접(명령 CAS 의 비교 대상).
