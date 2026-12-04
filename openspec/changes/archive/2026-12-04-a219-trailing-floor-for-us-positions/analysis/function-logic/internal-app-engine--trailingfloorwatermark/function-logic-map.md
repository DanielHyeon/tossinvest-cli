# Function Logic Map: `trailingFloorWatermark`

- Source: `internal/app/engine/a218_trailing_floor.go` (124-150)
- Qualified: `trailingFloorWatermark`
- Revision: `current` — 편집 후 판(a219 3.2 GREEN), `source_sha256` 2854ca039a2bd3b2…
- AST evidence: `ast.json` — AST branches 6 · returns 7 · calls 5
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.

**역할.** watermark = max(저장 고점, 관측가) 와 무장 여부(watermark ≥ 진입가 × 1.012, US 는 그에 더해 ≥ 본전 × 1.007)를 냄 — 하한(raiseTrailingFloor)과 눌림 기록(givebackMarksFor)이 같은 함수를 부름.

**a219 편집 결과(3.2).** D2: 시그니처 `(m managed, quote observedQuote, breakEven string, market clock.Market)`. 진입 배율 비교 뒤 새 갈래 `market != clock.MarketUS || cmp < 0` 이면 a218 과 같은 반환(KR 무장 식 그대로), US 이고 진입 배율을 넘었으면 `ScaledPrice(breakEven, trailingFloorUSBreakEvenMargin)` 과 비교(경계 포함). 본전 · 비교 오류는 오류 반환 → 두 호출자 모두 「무장 안 됨」. 상수 `trailingFloorUSBreakEvenMargin = "1.007"` 은 const 블록(함수 범위 밖).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `m.state.HighWater` | decimal 또는 빈 값 | exit_states.high_water | MaxDecimal 오류 → 오류 |
| `m.state.EntryPrice` | 양의 decimal | exit_states.entry_price | ScaledPrice 오류 → 오류 |
| `breakEven` | US 에서만 읽음 — 빈 · 깨진 값이면 ScaledPrice 오류 | raiseTrailingFloor 는 judge 값, givebackMarksFor 는 recordGivebackMarks 가 US 에 한해 계산한 값 · KR 은 빈 값 | 오류 → 무장 안 됨(fail-closed) |
| `market` | KR · US(호출자가 ParseMarket 으로 거른 값) | 호출자 | US 아니면 여유 갈래 안 탐 |

불변식: 순수 함수(쓰기 없음). 두 호출자가 같은 무장 판정을 씀(design D2 — 두 사본 없음). KR 은 본전을 읽지 않음.

## Branches and early returns

Exact AST return positions: 127:3, 131:3, 135:3, 139:3, 143:3, 147:3, 149:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 126:2` | `if err != nil {` | 원문 참조 | return(L127) | 시험 없음(본문 미실행) — 조건만 평가: `TestA218FloorStaysBelowTheQuoteAndNeverFalls`, `TestA218OnlyAToggledKRJudgementTakesTheFloor` |
| B2 | `if at 130:2` | `if err != nil {` | 원문 참조 | return(L131) | 시험 없음(본문 미실행) — 조건만 평가: `TestA218FloorStaysBelowTheQuoteAndNeverFalls`, `TestA218OnlyAToggledKRJudgementTakesTheFloor` |
| B3 | `if at 134:2` | `if err != nil {` | 원문 참조 | return(L135) | 시험 없음(본문 미실행) — 조건만 평가: `TestA218FloorStaysBelowTheQuoteAndNeverFalls`, `TestA218OnlyAToggledKRJudgementTakesTheFloor` |
| B4 | `if at 138:2` | `if market != clock.MarketUS \|\| cmp < 0 {` | 원문 참조 | return(L139) | taken: `TestA218FloorStaysBelowTheQuoteAndNeverFalls`, `TestA218OnlyAToggledKRJudgementTakesTheFloor` 외 23 |
| B5 | `if at 142:2` | `if err != nil {` | 원문 참조 | return(L143) | taken: `TestA219USStillNeedsTheEntryTrigger` |
| B6 | `if at 146:2` | `if err != nil {` | 원문 참조 | return(L147) | 시험 없음(본문 미실행) — 조건만 평가: `TestA218OnlyAToggledKRJudgementTakesTheFloor`, `TestA219USArmsOnlyFromTheBreakEvenMargin` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `riskcalc.MaxDecimal` | 기계 열거(post-edit) | 원문 L125 참조 | AST L125 |
| `exitpolicy.ScaledPrice` | 기계 열거(post-edit) | 원문 L129 참조 | AST L129 |
| `riskcalc.CompareDecimal` | 기계 열거(post-edit) | 원문 L133 참조 | AST L133 |

## State mutations and fallbacks

- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임(편집 전 판은 git 역사의 1.4 커밋).

## Safety conclusion

- Safe edit boundary: 시그니처 + 진입 배율 비교 뒤 US 갈래.
- High-risk impact: yes(무장 판정 = 하한 · 기록의 문).
