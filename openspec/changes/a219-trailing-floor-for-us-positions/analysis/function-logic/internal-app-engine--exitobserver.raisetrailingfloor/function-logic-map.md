# Function Logic Map: `ExitObserver.raiseTrailingFloor`

- Source: `internal/app/engine/a218_trailing_floor.go` (73-118)
- Qualified: `ExitObserver.raiseTrailingFloor`
- Revision: `current` — 편집 후 판(a219 3.2 GREEN), `source_sha256` ab119d9b70072c29…
- AST evidence: `ast.json` — AST branches 9 · returns 9 · calls 7
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.

**역할.** 추적 하한 overlay: 토글 · 재판정 생략 → 시장 거름(KR · US) → watermark · 무장(US 는 본전 × 1.007 여유까지) → 하한 = max(본전, watermark × 0.98) → 보호선보다 높고 관측가보다 낮을 때만 판정 입력 보호선을 올리고 울타리를 세움.

**a219 편집 결과(3.2).** D1: B2 의 조건을 `err != nil || (market != clock.MarketKR && market != clock.MarketUS)` 로(ParseMarket 실패 반환 유지, `market` 을 if 밖 지역 변수로). D2: `trailingFloorWatermark(m, quote, breakEven, market)` — 이 함수가 받은 본전과 시장을 넘김. B3 이후 무편집(하한 식 · 적용 조건 a218 그대로).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `m.position.Market` | "kr" · "us"(clock.ParseMarket) | journal positions.market | B2 → m 그대로(OFF 와 같음) |
| `breakEven` | 양의 decimal 문자열(judge 가 계산) | ExitObserver.breakEven(Costs 모형) | US 무장 판정 · B5 ScaledPrice 오류 → m 그대로 |
| `quote.Price` | 양의 decimal | observe 일괄 시세 | B3 · B8 비교 오류 → m 그대로 |

불변식: 하한은 보호선을 올리기만 하고(보호선 비교) 관측가 이상이 되지 않음(관측가 비교). 정책 identity · 진입가 · 초기 손절 · 고점 · rung · 익절 비율 무편집. KR 결과는 a218 과 같음(D3 — TestA219KRArmingIgnoresTheUSMargin · a218 시험 기대값 무수정 통과).

## Branches and early returns

Exact AST return positions: 76:3, 81:3, 85:3, 89:3, 94:3, 98:3, 102:3, 106:3, 117:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 75:2` | `if !o.opts.TrailingFloor \|\| m.reJudge {` | 원문 참조 | return(L76) | taken: `TestA218OnlyAToggledKRJudgementTakesTheFloor`, `TestA218ProtectiveProposalCycleIsJudgedAsOff` 외 71 |
| B2 | `if at 80:2` | `if err != nil \|\| (market != clock.MarketKR && market != clock.MarketUS) {` | 원문 참조 | return(L81) | 시험 없음(본문 미실행) — 조건만 평가: `TestA218FloorStaysBelowTheQuoteAndNeverFalls`, `TestA218OnlyAToggledKRJudgementTakesTheFloor` |
| B3 | `if at 84:2` | `if err != nil \|\| !armed {` | 원문 참조 | return(L85) | taken: `TestA218FloorStaysBelowTheQuoteAndNeverFalls`, `TestA218AdmittedOnlyBreachStillWaitsOneCycle` 외 6 |
| B4 | `if at 88:2` | `if err != nil {` | 원문 참조 | return(L89) | 시험 없음(본문 미실행) — 조건만 평가: `TestA218FloorStaysBelowTheQuoteAndNeverFalls`, `TestA218OnlyAToggledKRJudgementTakesTheFloor` |
| B5 | `if at 93:2` | `if err != nil {` | 원문 참조 | return(L94) | 시험 없음(본문 미실행) — 조건만 평가: `TestA218FloorStaysBelowTheQuoteAndNeverFalls`, `TestA218OnlyAToggledKRJudgementTakesTheFloor` |
| B6 | `if at 97:2` | `if err != nil {` | 원문 참조 | return(L98) | 시험 없음(본문 미실행) — 조건만 평가: `TestA218FloorStaysBelowTheQuoteAndNeverFalls`, `TestA218OnlyAToggledKRJudgementTakesTheFloor` |
| B7 | `if at 101:2` | `if above, err := riskcalc.CompareDecimal(floor, m.state.Baseline); err != nil \|\| above <= 0 {` | 원문 참조 | return(L102) | taken: `TestA218FloorStaysBelowTheQuoteAndNeverFalls`, `TestA218BreachOfTheCommittedFloorSellsInTheSameCycle` 외 5 |
| B8 | `if at 105:2` | `if below, err := riskcalc.CompareDecimal(floor, quote.Price); err != nil \|\| below >= 0 {` | 원문 참조 | return(L106) | taken: `TestA218OnlyAToggledKRJudgementTakesTheFloor`, `TestA218FloorTracksTheStoredHighWater` 외 2 |
| B9 | `if at 109:2` | `if m.floorExpectedState == nil {` | 원문 참조 | return(L117) | taken: `TestA218FloorStaysBelowTheQuoteAndNeverFalls`, `TestA218OnlyAToggledKRJudgementTakesTheFloor` 외 26 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `clock.ParseMarket` | 기계 열거(post-edit) | 원문 L79 참조 | AST L79 |
| `trailingFloorWatermark` | 기계 열거(post-edit) | 원문 L83 참조 | AST L83 |
| `exitpolicy.ScaledPrice` | 기계 열거(post-edit) | 원문 L87 참조 | AST L87 |
| `riskcalc.MaxDecimal` | 기계 열거(post-edit) | 원문 L96 참조 | AST L96 |
| `riskcalc.CompareDecimal` | 기계 열거(post-edit) | 원문 L101 참조 | AST L101 |

## State mutations and fallbacks

- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임(편집 전 판은 git 역사의 1.4 커밋).

## Safety conclusion

- Safe edit boundary: B2 조건식 + trailingFloorWatermark 호출 인자(편집 결과 그대로).
- High-risk impact: yes(손절 판정 입력 보호선 — US 포지션에 새로 닿음, 올리기만).
