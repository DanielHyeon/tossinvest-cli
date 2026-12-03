# Function Logic Map: `ExitObserver.raiseTrailingFloor`

- Source: `internal/app/engine/a218_trailing_floor.go` (68-111)
- Qualified: `ExitObserver.raiseTrailingFloor`
- Revision: `current` — 편집 전 판(Go 소스 = base `2a7fa2cad` 와 같은 바이트), `source_sha256` a06a005f7ac0cbd0…
- AST evidence: `ast.json` — AST branches 9 · returns 9 · calls 7
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** a218 추적 하한 overlay: 토글 · 재판정 생략 → 시장 거름(KR) → watermark · 무장 → 하한 = max(본전, watermark × 0.98) → 보호선보다 높고 관측가보다 낮을 때만 판정 입력 보호선을 올리고 울타리를 세움.

**a219 편집 예정(design · edit-surface).** D1: B2(L73) 의 `market != clock.MarketKR` 를 「KR 도 US 도 아님」 으로(ParseMarket 실패 반환은 유지). D2: L76 `trailingFloorWatermark(m, quote)` 호출에 이 함수가 받은 `breakEven` 과 B2 의 `market` 을 넘김(시그니처 변경). B3~B9 무편집 — 무장 뒤 하한 식 · 적용 조건은 a218 그대로.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `m.position.Market` | "kr" · "us"(clock.ParseMarket) | journal positions.market | B2 → m 그대로(OFF 와 같음) |
| `breakEven` | 양의 decimal 문자열(judge 가 계산) | ExitObserver.breakEven(Costs 모형) | B5 ScaledPrice 오류 → m 그대로 |
| `quote.Price` | 양의 decimal | observe 일괄 시세 | B3 · B8 비교 오류 → m 그대로 |

불변식: 하한은 보호선을 올리기만 하고(B7) 관측가 이상이 되지 않음(B8). 정책 identity · 진입가 · 초기 손절 · 고점 · rung · 익절 비율 무편집. KR 결과는 a218 과 바이트 동일(D3).

## Branches and early returns

Exact AST return positions: 71:3, 74:3, 78:3, 82:3, 87:3, 91:3, 95:3, 99:3, 110:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 70:2` | `if !o.opts.TrailingFloor \|\| m.reJudge {` | 원문 참조(편집 전) | return(L71) | taken: `TestA218OnlyAToggledKRJudgementTakesTheFloor`, `TestA218ProtectiveProposalCycleIsJudgedAsOff` 외 67 |
| B2 | `if at 73:2` | `if market, err := clock.ParseMarket(m.position.Market); err != nil \|\| market != clock.MarketKR {` | 원문 참조(편집 전) | return(L74) | taken: `TestA218OnlyAToggledKRJudgementTakesTheFloor` |
| B3 | `if at 77:2` | `if err != nil \|\| !armed {` | 원문 참조(편집 전) | return(L78) | taken: `TestA218FloorStaysBelowTheQuoteAndNeverFalls`, `TestA218AdmittedOnlyBreachStillWaitsOneCycle` 외 2 |
| B4 | `if at 81:2` | `if err != nil {` | 원문 참조(편집 전) | return(L82) | 시험 없음(본문 미실행) — 조건만 평가: `TestA218FloorStaysBelowTheQuoteAndNeverFalls`, `TestA218OnlyAToggledKRJudgementTakesTheFloor` |
| B5 | `if at 86:2` | `if err != nil {` | 원문 참조(편집 전) | return(L87) | 시험 없음(본문 미실행) — 조건만 평가: `TestA218FloorStaysBelowTheQuoteAndNeverFalls`, `TestA218OnlyAToggledKRJudgementTakesTheFloor` |
| B6 | `if at 90:2` | `if err != nil {` | 원문 참조(편집 전) | return(L91) | 시험 없음(본문 미실행) — 조건만 평가: `TestA218FloorStaysBelowTheQuoteAndNeverFalls`, `TestA218OnlyAToggledKRJudgementTakesTheFloor` |
| B7 | `if at 94:2` | `if above, err := riskcalc.CompareDecimal(floor, m.state.Baseline); err != nil \|\| above <= 0 {` | 원문 참조(편집 전) | return(L95) | taken: `TestA218FloorStaysBelowTheQuoteAndNeverFalls`, `TestA218BreachOfTheCommittedFloorSellsInTheSameCycle` 외 3 |
| B8 | `if at 98:2` | `if below, err := riskcalc.CompareDecimal(floor, quote.Price); err != nil \|\| below >= 0 {` | 원문 참조(편집 전) | return(L99) | taken: `TestA218OnlyAToggledKRJudgementTakesTheFloor`, `TestA218FloorTracksTheStoredHighWater` |
| B9 | `if at 102:2` | `if m.floorExpectedState == nil {` | 원문 참조(편집 전) | return(L110) | taken: `TestA218FloorStaysBelowTheQuoteAndNeverFalls`, `TestA218OnlyAToggledKRJudgementTakesTheFloor` 외 14 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `clock.ParseMarket` | 기계 열거(pre-edit) | 원문 L73 참조 | AST L73 |
| `trailingFloorWatermark` | 기계 열거(pre-edit) | 원문 L76 참조 | AST L76 |
| `exitpolicy.ScaledPrice` | 기계 열거(pre-edit) | 원문 L80 참조 | AST L80 |
| `riskcalc.MaxDecimal` | 기계 열거(pre-edit) | 원문 L89 참조 | AST L89 |
| `riskcalc.CompareDecimal` | 기계 열거(pre-edit) | 원문 L94 참조 | AST L94 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a219 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: B2 조건식 한 항 + L76 호출 인자.
- High-risk impact: yes(손절 판정 입력 보호선 — US 포지션에 새로 닿음).
