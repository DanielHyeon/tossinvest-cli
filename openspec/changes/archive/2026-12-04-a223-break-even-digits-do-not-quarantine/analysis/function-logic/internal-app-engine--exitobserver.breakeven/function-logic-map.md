# Function Logic Map: `ExitObserver.breakEven`

- Source: `internal/app/engine/exitloop.go` (1090-1100)
- Qualified: `ExitObserver.breakEven`
- Revision: `current` — 편집 후 판(a223 3.2 GREEN `3d6ec4725`), `source_sha256` e7b40272561c487b…
- AST evidence: `ast.json` — AST branches 2 · returns 3 · calls 5
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.

**역할.** 포지션의 비용 포함 본전 매도가(BREAKEVEN 후보 · 추적 하한 · US 무장 여유의 입력)를 냄: 시장 해석 실패면 오류(B1), 보유 수량이 공백 · 해석 불가 · 0 이하면 오류(B2, `isZeroQuantity`), 아니면 `Costs.BreakEvenSellPrice(진입가, "1", 시장)`. 호출자 둘: `judge`(오류 → `alertRefused` · return nil, 그 주기 판정 없음) · `recordGivebackMarks`(US 만, 오류 → 그 포지션 눌림 기록 건너뜀).

**a223 편집 결과(3.2).** D1: 마지막 return 의 수량 인자를 현재 수량에서 `"1"` 로 — Guardian(`risk/contract.go` checkStopContract) · 순 RR(`risk.NetBreakEven`) · 진입 관측과 같은 정의. B1 · B2 · 시그니처 · 호출자 무편집(수량 검사는 「보유가 있는가」 확인으로만 남음 — 생산 경로에서는 workingSet 의 isZeroQuantity 가 먼저 거름). 함수 doc 주석(함수 범위 밖)을 한글 새 정의로 고침. 결과: 같은 진입가 · 시장 · 모형이면 본전 문자열이 수량과 무관하게 바이트 동일(시험 3). 비용 층의 float 범위 밖 수량 거절은 수량을 더 넘기지 않아 사라짐(edit-surface §4 — 현실 수량에서 닿지 않음).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `m.position.Market` | `kr` · `us`(clock.ParseMarket 이 받는 값) | journal.Position(positions.market) | B1 → 오류 반환 → judge B6 거절 |
| `m.position.Quantity` | 양의 평문 십진(riskcalc 문법) — 값은 더 안 쓰고 존재 검사에만 씀 | journal.Position(positions.quantity) | B2(공백 · 해석 불가 · ≤ 0) → 오류 반환 |
| `m.state.EntryPrice` | 양의 십진(ParseFloat 유한) | journal.ExitState(exit_states 진입가 — 진입 시 동결) | costs parsePositive 실패 → 오류 반환 |
| `o.opts.Costs` | costs.Model(요율만 — 최소 · 고정 수수료 · 반올림 없음) | ExitObserverOptions.Costs(생산은 costs.DefaultModel()) | 매도 측 요율 ≥ 1 → 오류 |

불변식: 순수 계산(쓰기 · 외부 호출 없음). 본전은 진입가 · 시장 · 비용 모형만의 함수(spec 「청산 판정의 본전은 보유 수량에 따라 달라지지 않는다」). 그 근거인 비용 비례 전제는 `internal/costs/a223_break_even_quantity_free_test.go`(시험 8)가 고정.

## Branches and early returns

Exact AST return positions: 1093:3, 1097:3, 1099:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 1092:2` | `if err != nil {` | 원문 참조 | return(L1093) | 시험 없음(본문 미실행) — 조건만 평가: `TestA220OneRCrossingKeepsJudging`, `TestA220ManualSellsInTheSameStageKeepJudging` |
| B2 | `if at 1096:2` | `if quantity == "" \|\| isZeroQuantity(quantity) {` | 원문 참조 | return(L1097) | taken: `TestA218AnUnpricedBreakEvenIsRefusedAsBefore`, `TestA219GivebackComputesEachUSBreakEvenOnly` 외 1 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `clock.ParseMarket` | 기계 열거(post-edit) | 원문 L1091 참조 | AST L1091 |
| `strings.TrimSpace` | 기계 열거(post-edit) | 원문 L1095 참조 | AST L1095 |
| `isZeroQuantity` | 기계 열거(post-edit) | 원문 L1096 참조 | AST L1096 |
| `fmt.Errorf` | 기계 열거(post-edit) | 원문 L1097 참조 | AST L1097 |
| `o.opts.Costs.BreakEvenSellPrice` | 기계 열거(post-edit) | 원문 L1099 참조 | AST L1099 |

## State mutations and fallbacks

- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임(편집 전 판은 git 역사의 1.4 · 2.1 커밋 a748e8ef0 · 075c05284).

## Safety conclusion

- Safe edit boundary: 마지막 return 의 수량 인자 하나 + 함수 doc 주석. B1 · B2 · 시그니처 · 호출자 무편집.
- High-risk impact: yes(본전 → RATCHET 다음 보호선 · 추적 하한 → 복구 선택 격리 여부 → 손절 판정 정지 여부). 방향: 격리 감소(손절 판정 지속). KR 호가 격자 35 쌍은 한 호가 늦은 손절 — 정확한 본전 · 엄격 `<` 근거, 사용자 결정 「a223 1」(review.md Pre-Edit).
