# Function Logic Map: `Journal.OpenExitStateResults`

- Source: `internal/journal/exit_snapshot.go` (723-744)
- Qualified: `Journal.OpenExitStateResults`
- Revision: `current` — 편집 후 판(a217 GREEN, HEAD `2608df408` + 작업 트리), `source_sha256` 54122a55c1258c1e…
- AST evidence: `ast.json` — AST branches 4 · returns 4 · calls 9
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.

**역할.** 엔진 작업 집합의 원천: 계정의 미완료 · 현재 MANAGED generation exit 행을 SELECT 한 번으로 읽음(`currentManagedExitLifecycle` 술어).

**a217 편집(반영 — design 근거).** M7: SELECT 를 `exitStateVersionedSelect`(별칭 e · 최신 lifecycle version 열)로, scan 을 `scanVersionedExitStateResult` 로.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `accountRef` | 계정 | 엔진 | B1 → 오류 |

불변식: 한 SELECT(같은 스냅숏)로 행과 술어를 읽음.

## Branches and early returns

Exact AST return positions: 729:3, 736:4, 741:3, 743:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 728:2` | `if err != nil {` | 원문 참조(편집 후) | return(L729) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReleaseRemovesExactGenerationFromWorkingSet`, `TestExitSnapshotOutputDigestRejectsForgedDerivedLine` |
| B2 | `for at 733:2` | `for rows.Next() {` | 원문 참조(편집 후) | — | taken: `TestPositionPolicyReleaseRemovesExactGenerationFromWorkingSet`, `TestExitSnapshotOutputDigestRejectsForgedDerivedLine` 외 7 |
| B3 | `if at 735:3` | `if err != nil {` | 원문 참조(편집 후) | return(L736) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReleaseRemovesExactGenerationFromWorkingSet`, `TestExitSnapshotOutputDigestRejectsForgedDerivedLine` |
| B4 | `if at 740:2` | `if err := rows.Err(); err != nil {` | 원문 참조(편집 후) | return(L741) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReleaseRemovesExactGenerationFromWorkingSet`, `TestExitSnapshotOutputDigestRejectsForgedDerivedLine` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `j.db.QueryContext` | 기계 열거(post-edit) | 원문 L725 참조 | AST L725 |
| `strings.TrimSpace` | 기계 열거(post-edit) | 원문 L727 참조 | AST L727 |
| `fmt.Errorf` | 기계 열거(post-edit) | 원문 L729 참조 | AST L729 |
| `rows.Close` | 기계 열거(post-edit) | 원문 L731 참조 | AST L731 |
| `rows.Next` | 기계 열거(post-edit) | 원문 L733 참조 | AST L733 |
| `scanVersionedExitStateResult` | 기계 열거(post-edit) | 원문 L734 참조 | AST L734 |
| `append` | 기계 열거(post-edit) | 원문 L738 참조 | AST L738 |
| `rows.Err` | 기계 열거(post-edit) | 원문 L740 참조 | AST L740 |

## State mutations and fallbacks

- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문 · 호출 표와 소스의 a217 한글 주석이 정본. 편집 전 판은 git 이력(커밋 43ecf88c3).

## Safety conclusion

- Safe edit boundary: SELECT 열 하나 · scan 감싸개.
- High-risk impact: yes(엔진 작업 집합).
