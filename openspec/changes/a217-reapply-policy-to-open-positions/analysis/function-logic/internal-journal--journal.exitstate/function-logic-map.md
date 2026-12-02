# Function Logic Map: `Journal.ExitState`

- Source: `internal/journal/apply_hook.go` (620-625)
- Qualified: `Journal.ExitState`
- Revision: `current` — 편집 후 판(a217 GREEN, HEAD `14e2308b3` + 작업 트리), `source_sha256` 7673c93c0d021fe3…
- AST evidence: `ast.json` — AST branches 0 · returns 1 · calls 3
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.

**역할.** 포지션 하나의 exit 행을 `exitStateSelect` 로 읽음. 엔진 openState 경로(`OpenExitState` · `OpenAdoptedExitState` 끝)가 판정 입력으로 씀.

**a217 편집(반영 — design 근거).** G1: 같은 versioned SELECT · scan 감싸개로 읽어 openState 경로 판정도 version 을 가짐(분기 없음).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `positionID` | 문자열 | 호출자 | scan 오류 반환 |

불변식: 읽기 전용.

## Branches and early returns

Exact AST return positions: 624:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `branchless happy path at 620:1` | 분기 없음 | — | return(L624) | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `scanVersionedExitStateResult` | 기계 열거(post-edit) | 원문 L622 참조 | AST L622 |
| `j.db.QueryRowContext` | 기계 열거(post-edit) | 원문 L622 참조 | AST L622 |
| `strings.TrimSpace` | 기계 열거(post-edit) | 원문 L623 참조 | AST L623 |

## State mutations and fallbacks

- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문 · 호출 표와 소스의 a217 한글 주석이 정본. 편집 전 판은 git 이력(커밋 43ecf88c3).

## Safety conclusion

- Safe edit boundary: SELECT · scan 한 줄.
- High-risk impact: yes(판정 입력 행).
