# Function Logic Map: `ExitObserver.breakEven`

- Source: `internal/app/engine/exitloop.go` (1090-1100)
- Qualified: `ExitObserver.breakEven`
- Revision: `current` — 편집 전 판(Go 소스 = base `412636f8d` 와 같은 바이트), `source_sha256` 4d7dd7832ada25a3…
- AST evidence: `ast.json` — AST branches 2 · returns 3 · calls 5
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** 포지션의 비용 포함 본전 매도가(BREAKEVEN 후보 · 추적 하한 · US 무장 여유의 입력)를 냄: 시장 해석 실패면 오류(B1), 보유 수량이 공백 · 해석 불가 · 0 이하면 오류(B2, `isZeroQuantity`), 아니면 `Costs.BreakEvenSellPrice(진입가, 현재 수량, 시장)`(L1099). 호출자 둘: `judge` L1067(오류 → `alertRefused` · return nil, 그 주기 판정 없음) · `recordGivebackMarks` L102(US 만, 오류 → 그 포지션 눌림 기록 건너뜀).

**a223 편집 예정(design · edit-surface).** D1: L1099 의 수량 인자를 `"1"` 로 — `BreakEvenSellPrice(m.state.EntryPrice, "1", market)`(Guardian · 순 RR · 진입 관측과 같은 정의). 함수 doc 주석(L1083-1089 「*current* quantity」)을 새 정의로 고침(한글). B1 · B2 무편집(수량 공백 · 0 거절 유지 — 본전이 아니라 「보유가 있는가」 검사). D1 뒤 `quantity` 는 B2 검사에만 쓰임. 비용 층의 수량 거절(float 범위 밖 수량: 401 자리 정수 → 「not a decimal」, 1e-401 → 「must be positive」)은 수량을 더 넘기지 않으므로 사라짐(edit-surface §4).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `m.position.Market` | `kr` · `us`(clock.ParseMarket 이 받는 값) | journal.Position(positions.market) | B1 → 오류 반환 → judge B6 거절 |
| `m.position.Quantity` | 양의 평문 십진(riskcalc 문법: 부호 · 숫자 · 점 하나) | journal.Position(positions.quantity) | B2(공백 · 해석 불가 · ≤ 0) → 오류 반환 |
| `m.state.EntryPrice` | 양의 십진(ParseFloat 유한) | journal.ExitState(exit_states 진입가 — 진입 시 동결) | costs parsePositive 실패 → 오류 반환(L1099) |
| `o.opts.Costs` | costs.Model(요율만 — 최소 · 고정 수수료 · 반올림 없음, `EstimateTradeCost` L485-514) | ExitObserverOptions.Costs(엔진 기동 시 설정) | 매도 측 요율 ≥ 1 → 오류(costs L581-584) |

불변식: 순수 계산(쓰기 · 외부 호출 없음). 비용이 금액 비례라 본전 식 `(price·q + cost(price·q)) / (q·(1 − sell_rate))` 에서 q 는 수학적으로 약분되고, q 에 따른 차이는 float 잡음뿐(증거 A-2: KR ≤ 2.0e-10 · US ≤ 2.0e-13). 결과 문자열은 소비자가 big.Rat/riskcalc 로 정확히 읽음.

## Branches and early returns

Exact AST return positions: 1093:3, 1097:3, 1099:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 1092:2` | `if err != nil {` | 원문 참조(편집 전) | return(L1093) | 시험 없음(본문 미실행) — 조건만 평가: `TestA220OneRCrossingKeepsJudging`, `TestA220ManualSellsInTheSameStageKeepJudging` |
| B2 | `if at 1096:2` | `if quantity == "" \|\| isZeroQuantity(quantity) {` | 원문 참조(편집 전) | return(L1097) | taken: `TestA218AnUnpricedBreakEvenIsRefusedAsBefore`, `TestA219GivebackComputesEachUSBreakEvenOnly` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `clock.ParseMarket` | 기계 열거(pre-edit) | 원문 L1091 참조 | AST L1091 |
| `strings.TrimSpace` | 기계 열거(pre-edit) | 원문 L1095 참조 | AST L1095 |
| `isZeroQuantity` | 기계 열거(pre-edit) | 원문 L1096 참조 | AST L1096 |
| `fmt.Errorf` | 기계 열거(pre-edit) | 원문 L1097 참조 | AST L1097 |
| `o.opts.Costs.BreakEvenSellPrice` | 기계 열거(pre-edit) | 원문 L1099 참조 | AST L1099 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a223 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: L1099 의 수량 인자 하나 + 함수 doc 주석. B1 · B2 · 시그니처 · 호출자 무편집.
- High-risk impact: yes(본전 → RATCHET 다음 보호선 · 추적 하한 → 복구 선택 격리 여부 → 손절 판정 정지 여부).
