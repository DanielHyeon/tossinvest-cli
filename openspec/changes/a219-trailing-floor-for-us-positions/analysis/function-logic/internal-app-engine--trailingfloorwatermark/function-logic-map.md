# Function Logic Map: `trailingFloorWatermark`

- Source: `internal/app/engine/a218_trailing_floor.go` (114-128)
- Qualified: `trailingFloorWatermark`
- Revision: `current` — 편집 전 판(Go 소스 = base `2a7fa2cad` 와 같은 바이트), `source_sha256` a06a005f7ac0cbd0…
- AST evidence: `ast.json` — AST branches 3 · returns 4 · calls 3
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** watermark = max(저장 고점, 관측가) 와 무장 여부(watermark ≥ 진입가 × 1.012)를 냄 — 하한(raiseTrailingFloor)과 눌림 기록(givebackMarksFor)이 같은 함수를 부름.

**a219 편집 예정(design · edit-surface).** D2: 시그니처에 본전 · 시장을 더함(`breakEven string, market clock.Market`). KR 은 지금 식 그대로(바이트 동일), US 는 L127 반환 전에 `watermark ≥ ScaledPrice(breakEven, "1.007")` 를 더 요구(ScaledPrice · CompareDecimal 오류는 지금 B1~B3 처럼 오류 반환 → 호출자가 무장 안 됨으로 처리). 새 상수 `trailingFloorUSBreakEvenMargin` 은 const 블록(함수 범위 밖 — edit-surface (라) 실측).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `m.state.HighWater` | decimal 또는 빈 값 | exit_states.high_water | B1 → 오류 |
| `m.state.EntryPrice` | 양의 decimal | exit_states.entry_price | B2 → 오류 |
| (새) `breakEven` | US 에서만 읽음 — 빈 값이면 ScaledPrice 오류 | 호출자(raiseTrailingFloor 는 judge L1067 값, givebackMarksFor 는 recordGivebackMarks 가 US 에 한해 계산한 값 · KR 은 빈 값) | 오류 → 무장 안 됨(fail-closed) |

불변식: 순수 함수(쓰기 없음). 두 호출자가 같은 무장 판정을 씀(design D2 — 두 사본 금지).

## Branches and early returns

Exact AST return positions: 117:3, 121:3, 125:3, 127:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 116:2` | `if err != nil {` | 원문 참조(편집 전) | return(L117) | 시험 없음(본문 미실행) — 조건만 평가: `TestA218FloorStaysBelowTheQuoteAndNeverFalls`, `TestA218OnlyAToggledKRJudgementTakesTheFloor` |
| B2 | `if at 120:2` | `if err != nil {` | 원문 참조(편집 전) | return(L121) | 시험 없음(본문 미실행) — 조건만 평가: `TestA218FloorStaysBelowTheQuoteAndNeverFalls`, `TestA218OnlyAToggledKRJudgementTakesTheFloor` |
| B3 | `if at 124:2` | `if err != nil {` | 원문 참조(편집 전) | return(L125) | 시험 없음(본문 미실행) — 조건만 평가: `TestA218FloorStaysBelowTheQuoteAndNeverFalls`, `TestA218OnlyAToggledKRJudgementTakesTheFloor` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `riskcalc.MaxDecimal` | 기계 열거(pre-edit) | 원문 L115 참조 | AST L115 |
| `exitpolicy.ScaledPrice` | 기계 열거(pre-edit) | 원문 L119 참조 | AST L119 |
| `riskcalc.CompareDecimal` | 기계 열거(pre-edit) | 원문 L123 참조 | AST L123 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a219 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: 시그니처 + L127 반환 앞 US 갈래.
- High-risk impact: yes(무장 판정 = 하한 · 기록의 문).
