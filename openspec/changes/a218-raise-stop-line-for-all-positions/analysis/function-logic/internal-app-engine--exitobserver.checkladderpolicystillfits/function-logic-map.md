# Function Logic Map: `ExitObserver.checkLadderPolicyStillFits`

- Source: `internal/app/engine/exitloop.go` (1286-1312)
- Qualified: `ExitObserver.checkLadderPolicyStillFits`
- Revision: `current` — 편집 전 판(Go 소스 = base `bad2ba5f5` 와 같은 바이트), `source_sha256` e130c6d92e115669…
- AST evidence: `ast.json` — AST branches 5 · returns 6 · calls 6
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** 정책 ID 해소 뒤 심층 방어: 저장 rung 이 표에 있고 그 rung 의 lock 이 행 보호선보다 강하지 않은지(표 교체 탐지).

**a218 편집 예정(design · edit-surface).** D2: L1301 의 비교 대상을 a218 하한 전 보호선으로(edit-surface (나) 권고 — design 문구의 `floorExpectedState.Baseline` 은 a150 까지 바꿔 개정 design 의 「a150 은 보고만」 과 충돌, Manager 결정).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `m.state.ActiveRung` | NoRung 또는 표 안 index | exit_states.active_rung | B2 → 오류 |
| `m.state.Baseline` | 판정 입력 보호선(overlay 뒤 값) | workingSet / judge | B5 → 오류(alertRefused, 판정 없음) |

불변식: 순수 판정(쓰기 없음).

## Branches and early returns

Exact AST return positions: 1289:3, 1292:3, 1299:3, 1303:3, 1306:3, 1311:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 1288:2` | `if rung < 0 {` | 원문 참조(편집 전) | return(L1289) | taken: `TestA150ExistingExitRemainsManagedWhenLatchFails`, `TestA150StopBreachUsesSellableFloorWhenLatchFails` 외 7 |
| B2 | `if at 1291:2` | `if rung >= len(ladder.Rungs) {` | 원문 참조(편집 전) | return(L1292) | taken: `TestARungTableShorterThanTheStoredIndexIsRefused` |
| B3 | `if at 1298:2` | `if err != nil {` | 원문 참조(편집 전) | return(L1299) | 시험 없음(본문 미실행) — 조건만 평가: `TestARungTableSwappedUnderALivePositionIsRefused` |
| B4 | `if at 1302:2` | `if err != nil {` | 원문 참조(편집 전) | return(L1303) | 시험 없음(본문 미실행) — 조건만 평가: `TestARungTableSwappedUnderALivePositionIsRefused` |
| B5 | `if at 1305:2` | `if cmp > 0 {` | 원문 참조(편집 전) | return(L1306) | taken: `TestARungTableSwappedUnderALivePositionIsRefused` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `len` | 기계 열거(pre-edit) | 원문 L1291 참조 | AST L1291 |
| `fmt.Errorf` | 기계 열거(pre-edit) | 원문 L1292 참조 | AST L1292 |
| `exitpolicy.LockPrice` | 기계 열거(pre-edit) | 원문 L1297 참조 | AST L1297 |
| `riskcalc.CompareDecimal` | 기계 열거(pre-edit) | 원문 L1301 참조 | AST L1301 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a218 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: L1301 의 비교 대상 값.
- High-risk impact: yes(거절이면 그 포지션 손절 판정 없음).
