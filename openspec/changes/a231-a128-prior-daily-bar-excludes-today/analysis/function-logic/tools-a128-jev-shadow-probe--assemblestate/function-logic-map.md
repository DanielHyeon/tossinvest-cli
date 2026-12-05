# Function Logic Map: `assembleState`
- Source: `tools/a128-jev-shadow-probe/state.go` (105-175)
- Qualified function: `assembleState`
- Revision: `current` (편집 전 = base 6bd2f0e5e 의 소스, `source_sha256` 970b28eb42d3841a…)
- AST evidence: `ast.json` — AST branches 13, 반환 1
- Risk scan: `risk-pattern-report.md`
- 편집: (계획) B8 블록에서 `dailyFeatures` 에 넘기는 둘째 인자를 `in.Session.Open` 에서 `localDayStart(in.Session.Open, marketLocation(in.Market))` 로. 시간대를 못 얻으면 daily 블록을 만들지 않고 `daily_bars:` 결손으로 이름을 남김(새 분기 하나).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `in.Market` | KR · US | 사이클 인자 | (계획) 시간대 없음 → `daily_bars:` 결손 |
| `in.Session.Open` | 오늘 정규장 개장(달력 또는 수동 창) | `resolveSession` | — |
| `in.DailyBars` | nil = 못 읽음 | `readSymbolContext` | nil → 블록 생략(이름은 수집 단계가 남김) |

불변식: 있는 입력은 블록으로, 없는 입력은 missing_inputs 이름으로 — 침묵 생략 없음.

Exact AST return positions: 174:2

## Branches and early returns

| Branch | Condition | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|
| B1 | `if at 127:2` `if in.Rank.BasePrice > 0 && in.Rank.LastPrice > 0 {` | ChangePctVsReference | 없음 | `TestAssembleStateNamesMissingInputs` |
| B2 | `if at 131:2` `if in.Meta != nil {` | Name · ListingMarket | 없음 | `TestCycleReadsTheRicherStateWithinItsCallBudget` |
| B3 | `if at 134:3` `if state.Currency == "" {` | Currency 보충 | 없음 | `TestMarketContextGapDoesNotMaskAMissingStockMeta`(간접) — 직접 단언 없음 |
| B4 | `if at 138:2` `if in.Book != nil {` | — | 없음 | `TestCycleReadsTheRicherStateWithinItsCallBudget` |
| B5 | `if at 139:3` `if top, ok := topOfBookState(*in.Book, in.ObservedAt); ok {` | TopOfBook | 없음 | `TestCycleReadsTheRicherStateWithinItsCallBudget` |
| B6 | `else at 141:10` `} else {` | `top_of_book: decimal not parseable` 이름 | 없음 | — (직접 시험 없음, 이 change 무관 분기) |
| B7 | `if at 145:2` `if in.MinuteBars != nil {` | Intraday | 없음 | `TestAssembleStateCarriesEachNewInputOrNamesItsAbsence` |
| B8 | `if at 148:2` `if in.DailyBars != nil {` | Daily = dailyFeatures(…, `in.Session.Open`, …) — **편집 자리** | 없음 | `TestAssembleStateCarriesEachNewInputOrNamesItsAbsence` |
| B9 | `if at 151:2` `if in.Warnings != nil {` | WarningTypes(빈 목록 명시) | 없음 | `TestAssembleStateCarriesEachNewInputOrNamesItsAbsence` |
| B10 | `range at 153:3` `for _, warning := range in.Warnings.Warnings {` | 경고 유형 수집 | 없음 | `TestAssembleStateCarriesEachNewInputOrNamesItsAbsence` |
| B11 | `if at 158:2` `if in.Limits != nil {` | PriceLimits | 없음 | `TestAssembleStateCarriesEachNewInputOrNamesItsAbsence` |
| B12 | `if at 162:2` `if in.News != nil {` | News = present | 없음 | `TestNewsAbsenceIsExplicitInStateAndRow` |
| B13 | `if at 167:3` `if absent && !hasGapPrefix(state.MissingInputs, prefix) {` | 결손 이름 추가 | 없음 | `TestAssembleStateCarriesEachNewInputOrNamesItsAbsence` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `intradayFeatures` · `dailyFeatures` · `priceLimitFeatures` · `topOfBookState` | 블록 계산 | 순수(오류 없음) | AST |
| `hasGapPrefix` · `nameIfAbsent` · `sort.Strings` · `append` | 결손 이름 | 순수 | AST |
| `in.ObservedAt.*` · `in.Session.Close.Sub` · `round` · `int` · `Format` | 시각 · 비율 | 순수 | AST |

## State mutations and fallbacks

- 반환하는 `state` 만 채움. 외부 상태 없음.

## Safety conclusion

- Safe edit boundary: B8 블록 안의 인자 계산만 — 다른 블록 불변.
- High-risk impact: no — 오프라인 측정 프로브. 주문 · 엔진 경로 아님.
