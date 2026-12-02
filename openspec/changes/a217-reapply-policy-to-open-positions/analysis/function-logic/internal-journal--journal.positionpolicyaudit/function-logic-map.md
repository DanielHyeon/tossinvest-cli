# Function Logic Map: `Journal.PositionPolicyAudit`

- Source: `internal/journal/position_policy.go` (351-376)
- Qualified: `Journal.PositionPolicyAudit`
- Revision: `current` — 편집 후 판(a217 GREEN, HEAD `14e2308b3` + 작업 트리), `source_sha256` dfd0215bfd458f99…
- AST evidence: `ast.json` — AST branches 3 · returns 3 · calls 7
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.

**역할.** position_policy_events 를 id 순으로 읽음(생산 호출자 0, 시험만).

**a217 편집(반영 — design 근거).** M7: 기존 표(id 순) 다음 동반 표(id 순)를 UNION ALL 로 붙여 읽음(시간순 병합은 issues.md).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `positionID` | 문자열 | 호출자 | B1 → 오류 |

불변식: 읽기 전용.

## Branches and early returns

Exact AST return positions: 363:3, 371:4, 375:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 362:2` | `if err != nil {` | 원문 참조(편집 후) | return(L363) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation` |
| B2 | `for at 367:2` | `for rows.Next() {` | 원문 참조(편집 후) | — | taken: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyConcurrentCASCommitsExactlyOneWinner` 외 2 |
| B3 | `if at 369:3` | `if err := rows.Scan(&event.ID, &event.PositionID, &event.AdoptionGeneration, &event.Action,` | 원문 참조(편집 후) | return(L371) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyConcurrentCASCommitsExactlyOneWinner` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `strings.TrimSpace` | 기계 열거(post-edit) | 원문 L354 참조 | AST L354 |
| `j.db.QueryContext` | 기계 열거(post-edit) | 원문 L355 참조 | AST L355 |
| `rows.Close` | 기계 열거(post-edit) | 원문 L365 참조 | AST L365 |
| `rows.Next` | 기계 열거(post-edit) | 원문 L367 참조 | AST L367 |
| `rows.Scan` | 기계 열거(post-edit) | 원문 L369 참조 | AST L369 |
| `append` | 기계 열거(post-edit) | 원문 L373 참조 | AST L373 |
| `rows.Err` | 기계 열거(post-edit) | 원문 L375 참조 | AST L375 |

## State mutations and fallbacks

- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문 · 호출 표와 소스의 a217 한글 주석이 정본. 편집 전 판은 git 이력(커밋 43ecf88c3).

## Safety conclusion

- Safe edit boundary: SELECT 합치기.
- High-risk impact: no(감사 표시).
