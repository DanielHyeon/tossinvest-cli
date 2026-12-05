# Function Logic Map: `probe.readMarketContext`

- Source: `tools/a128-jev-shadow-probe/collect.go` (703-783)
- Qualified function: `probe.readMarketContext` (메서드 `(*probe).readMarketContext`)
- Revision: `current` (편집 뒤 = a231 GREEN 워킹트리(편집 전 AST 는 `analysis/ast-evidence/base/` · 커밋 e019faa09), `source_sha256` dd8a0cc0183e174b…)
- AST evidence: `ast.json` — AST branches 15, 반환 12
- Risk scan: `risk-pattern-report.md`
- 편집: 759행 `indexFeatures` 호출에 `localDayStart(sess.Open, loc)` 를 넘김(`loc` 은 729행이 이미 얻음). 분기 15 · 반환 12 좌표 불변.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `market` | KR(지수 카탈로그) · US(지수 없음 → 결손) | 사이클 인자 | 시간대 없음 → withMajor 결손(B5) |
| `sess` | 오늘 세션 | `resolveSession` | — |
| `at` | 판단 시각 | 사이클 | — |

불변식: 읽기 실패는 결손 이름이지 판단 중단이 아님.

Exact AST return positions: 711:4, 713:3, 717:3, 720:3, 723:3, 731:3, 744:5, 746:4, 753:4, 764:4, 765:5, 782:2

## Branches and early returns

| Branch | Condition | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|
| B1 | `if at 710:3` `if major == nil {` | — | WTS 주요 지수 없이 반환 | `TestCycleReadsTheRicherStateWithinItsCallBudget`(US) |
| B2 | `if at 716:2` `if len(symbols) == 0 {` | — | US: 지수 없음 결손 | `TestCycleReadsTheRicherStateWithinItsCallBudget`(US) |
| B3 | `if at 722:2` `if err != nil {` | — | index prices 결손 | `TestReadFailuresBecomeMissingInputsNotGaps` |
| B4 | `range at 726:2` `for _, indicator := range prices.Indicators {` | lastBySymbol | 없음 | `TestCycleReadsTheRicherStateWithinItsCallBudget` |
| B5 | `if at 730:2` `if err != nil {` | — | 시간대 결손 | — (KR · US 외 시장은 호출 안 됨) |
| B6 | `range at 735:2` `for _, symbol := range symbols {` | 지수별 처리 | 없음 | `TestCycleReadsTheRicherStateWithinItsCallBudget` · `TestCycleUsesYesterdaysCloseWhenTodaysBarIsStampedAtLocalMidnight` |
| B7 | `if at 737:3` `if last <= 0 {` | 결손 이름 | continue | — (직접 시험 없음) |
| B8 | `if at 742:3` `if candles, err := dayCached(ctx, p, market+"\|"+day+"\|index-daily\|"+symbol, func() ([]domain.MarketIndic…` | 결손 이름 | 없음 | — (직접 시험 없음) |
| B9 | `else at 749:10` `} else {` | `daily = candles` | 없음 | `TestCycleReadsTheRicherStateWithinItsCallBudget` |
| B10 | `if at 752:3` `if page, err := withRateLimitRetry(ctx, p, groupMarketIndicatorChart, func(ctx context.Context) (domain.Mar…` | 결손 이름 | 없음 | — (직접 시험 없음) |
| B11 | `else at 756:10` `} else {` | `minute = page.Candles` | 없음 | `TestCycleReadsTheRicherStateWithinItsCallBudget` |
| B12 | `switch at 768:3` `switch {` | 투자자 매매 분기 | 없음 | `TestCycleReadsTheRicherStateWithinItsCallBudget` |
| B13 | `case at 769:3` `case err != nil:` | 결손 이름 | 없음 | — (직접 시험 없음) |
| B14 | `case at 771:3` `case len(flow.Records) == 0:` | 결손 이름 | 없음 | — (직접 시험 없음) |
| B15 | `case at 773:3` `default:` | InvestorFlows 추가 | 없음 | `TestCycleReadsTheRicherStateWithinItsCallBudget` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `p.readMajorIndices` · `withMajor` | WTS 주요 지수 | 실패는 결손 이름 | AST |
| `p.src.MarketIndicatorPrices` · `p.src.MarketIndicatorCandles` · `p.src.MarketInvestorTrading` (`withRateLimitRetry` · `dayCached`) | 공식 지수 읽기 | rate-limit 재시도 후 실패 → 결손 이름 | AST |
| `marketLocation` · `at.In` · `Format` | 현지 날짜 캐시 열쇠 | 시간대 실패 → 결손 | AST |
| `indexFeatures` · `localDayStart` | 지수 특징 — 직전 종가 경계 = 세션 날짜 현지 00:00 | 순수 | AST |
| `reasonOf` · `append` · `len` | 결손 문구 | 순수 | AST |

## State mutations and fallbacks

- 하루 캐시(`dayCached`)에 지수 일봉 · 투자자 매매를 넣음(기존). 원장 쓰기 없음.

## Safety conclusion

- Safe edit boundary: 759행 호출 인자 하나 — 분기 · 반환 · 캐시 열쇠 불변.
- High-risk impact: no — 오프라인 측정 프로브. 주문 · 엔진 경로 아님.
