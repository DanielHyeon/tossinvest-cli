# Function Logic Map: `Journal.OpenExitStateResults`

- Source: `internal/journal/exit_snapshot.go` (723-743)
- Qualified: `Journal.OpenExitStateResults`
- Revision: `current` — 편집 전 판(Go 소스 = base `dace86eac` 와 같은 바이트), `source_sha256` 09af632ae5847ce0…
- AST evidence: `ast.json` — AST branches 4 · returns 4 · calls 9
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** 엔진 작업 집합의 원천: 계정의 미완료 · 현재 MANAGED generation exit 행을 SELECT 한 번으로 읽음(`currentManagedExitLifecycle` 술어).

**a217 편집 예정(design).** M2 권고안(ii): 같은 SELECT 에 현재 lifecycle version 열을 더해(별칭 e 가 있는 유일한 엔진 경로) ExitState 의 새 필드로 넘김 — 다른 6 사용처 무편집.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `accountRef` | 계정 | 엔진 | B1 → 오류 |

불변식: 한 SELECT(같은 스냅숏)로 행과 술어를 읽음.

## Branches and early returns

Exact AST return positions: 728:3, 735:4, 740:3, 742:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 727:2` | `if err != nil {` | 원문 참조(편집 전) | return(L728) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReleaseRemovesExactGenerationFromWorkingSet`, `TestExitSnapshotOutputDigestRejectsForgedDerivedLine` |
| B2 | `for at 732:2` | `for rows.Next() {` | 원문 참조(편집 전) | — | taken: `TestPositionPolicyReleaseRemovesExactGenerationFromWorkingSet`, `TestExitSnapshotOutputDigestRejectsForgedDerivedLine` 외 5 |
| B3 | `if at 734:3` | `if err != nil {` | 원문 참조(편집 전) | return(L735) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReleaseRemovesExactGenerationFromWorkingSet`, `TestExitSnapshotOutputDigestRejectsForgedDerivedLine` |
| B4 | `if at 739:2` | `if err := rows.Err(); err != nil {` | 원문 참조(편집 전) | return(L740) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReleaseRemovesExactGenerationFromWorkingSet`, `TestExitSnapshotOutputDigestRejectsForgedDerivedLine` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `j.db.QueryContext` | 기계 열거(pre-edit) | 원문 L724 참조 | AST L724 |
| `strings.TrimSpace` | 기계 열거(pre-edit) | 원문 L726 참조 | AST L726 |
| `fmt.Errorf` | 기계 열거(pre-edit) | 원문 L728 참조 | AST L728 |
| `rows.Close` | 기계 열거(pre-edit) | 원문 L730 참조 | AST L730 |
| `rows.Next` | 기계 열거(pre-edit) | 원문 L732 참조 | AST L732 |
| `scanExitStateResult` | 기계 열거(pre-edit) | 원문 L733 참조 | AST L733 |
| `append` | 기계 열거(pre-edit) | 원문 L737 참조 | AST L737 |
| `rows.Err` | 기계 열거(pre-edit) | 원문 L739 참조 | AST L739 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a217 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: SELECT 열 하나 · scan 감싸개.
- High-risk impact: yes(엔진 작업 집합).
