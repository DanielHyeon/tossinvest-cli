# Function Logic Map: `Journal.PositionPolicyAudit`

- Source: `internal/journal/position_policy.go` (329-347)
- Qualified: `Journal.PositionPolicyAudit`
- Revision: `current` — 편집 전 판(Go 소스 = base `dace86eac` 와 같은 바이트), `source_sha256` d50e9063ddde4571…
- AST evidence: `ast.json` — AST branches 3 · returns 3 · calls 7
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** position_policy_events 를 id 순으로 읽음(생산 호출자 0, 시험만).

**a217 편집 예정(design).** M4 (c): 동반 표 `position_policy_reapply_events` 를 합쳐 읽음(edit-surface §9 결론이 (c) 일 때).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `positionID` | 문자열 | 호출자 | B1 → 오류 |

불변식: 읽기 전용.

## Branches and early returns

Exact AST return positions: 334:3, 342:4, 346:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 333:2` | `if err != nil {` | 원문 참조(편집 전) | return(L334) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation` |
| B2 | `for at 338:2` | `for rows.Next() {` | 원문 참조(편집 전) | — | taken: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyConcurrentCASCommitsExactlyOneWinner` |
| B3 | `if at 340:3` | `if err := rows.Scan(&event.ID, &event.PositionID, &event.AdoptionGeneration, &event.Action,` | 원문 참조(편집 전) | return(L342) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyConcurrentCASCommitsExactlyOneWinner` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `j.db.QueryContext` | 기계 열거(pre-edit) | 원문 L330 참조 | AST L330 |
| `strings.TrimSpace` | 기계 열거(pre-edit) | 원문 L332 참조 | AST L332 |
| `rows.Close` | 기계 열거(pre-edit) | 원문 L336 참조 | AST L336 |
| `rows.Next` | 기계 열거(pre-edit) | 원문 L338 참조 | AST L338 |
| `rows.Scan` | 기계 열거(pre-edit) | 원문 L340 참조 | AST L340 |
| `append` | 기계 열거(pre-edit) | 원문 L344 참조 | AST L344 |
| `rows.Err` | 기계 열거(pre-edit) | 원문 L346 참조 | AST L346 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a217 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: SELECT 합치기.
- High-risk impact: no(감사 표시).
