# Function Logic Map: `scanExitProgress`

- Source: `internal/journal/exit_state.go` (671-704)
- Qualified: `scanExitProgress`
- Revision: `current` — 편집 전 판(Go 소스 = base `dace86eac` 와 같은 바이트), `source_sha256` e9b375b4fcc50c9a…
- AST evidence: `ast.json` — AST branches 5 · returns 4 · calls 8
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** tx 안에서 exit 진행 값(kind · generation · baseline · high_water · ratchet_level · rung · completed · effective 스냅숏)을 읽음.

**a217 편집 예정(design).** D5 가드용: policy_id · policy_version · policy_digest 를 SELECT 에 더함(편집 — 별도 조회 함수로 피할 수도 있음).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `positionID` | 존재하는 exit 행 | 호출자 | B1 → ErrExitStateNotFound |

불변식: 읽기 전용. effective JSON 이 깨지면 ErrExitSnapshotCorrupt(B5).

## Branches and early returns

Exact AST return positions: 686:3, 689:3, 699:4, 703:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 685:2` | `if errors.Is(err, sql.ErrNoRows) {` | 원문 참조(편집 전) | return(L686) | 시험 없음(본문 미실행) — 조건만 평가: `TestLateOldGenerationJudgementIsQuarantined`, `TestAJudgementAdvancesTheStateAndAppendsAnEvent` |
| B2 | `if at 688:2` | `if err != nil {` | 원문 참조(편집 전) | return(L689) | 시험 없음(본문 미실행) — 조건만 평가: `TestLateOldGenerationJudgementIsQuarantined`, `TestAJudgementAdvancesTheStateAndAppendsAnEvent` |
| B3 | `if at 692:2` | `if rung.Valid {` | 원문 참조(편집 전) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestLateOldGenerationJudgementIsQuarantined`, `TestAJudgementAdvancesTheStateAndAppendsAnEvent` |
| B4 | `if at 696:2` | `if effective.Valid {` | 원문 참조(편집 전) | — | taken: `TestExitSnapshotPersistsWholeRecoveryCandidates`, `TestSavedMonotoneRecoveryCannotArmRecomputedOrder` 외 16 |
| B5 | `if at 698:3` | `if err != nil {` | 원문 참조(편집 전) | return(L699) | 시험 없음(본문 미실행) — 조건만 평가: `TestExitSnapshotPersistsWholeRecoveryCandidates`, `TestSavedMonotoneRecoveryCannotArmRecomputedOrder` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `Scan` | 기계 열거(pre-edit) | 원문 L678 참조 | AST L678 |
| `tx.QueryRowContext` | 기계 열거(pre-edit) | 원문 L678 참조 | AST L678 |
| `errors.Is` | 기계 열거(pre-edit) | 원문 L685 참조 | AST L685 |
| `fmt.Errorf` | 기계 열거(pre-edit) | 원문 L686 참조 | AST L686 |
| `int` | 기계 열거(pre-edit) | 원문 L693 참조 | AST L693 |
| `decodeStoredSnapshot` | 기계 열거(pre-edit) | 원문 L697 참조 | AST L697 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a217 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: SELECT 열과 반환 구조체 필드 추가.
- High-risk impact: yes(판정 기록의 입력).
