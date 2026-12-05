# Function Logic Map: `dailyFeatures`

- Source: `tools/a128-jev-shadow-probe/features.go` (217-249)
- Qualified function: `dailyFeatures`
- Revision: `current` (편집 뒤 = a231 GREEN 워킹트리(편집 전 AST 는 `analysis/ast-evidence/base/` · 커밋 e019faa09), `source_sha256` ef9f22dc4b9fd595…)
- AST evidence: `ast.json` — AST branches 6, 반환 5
- Risk scan: `risk-pattern-report.md`
- 편집: 둘째 인자 `open` → `dayStart`(오늘 세션 날짜의 시장 현지 00:00 — 호출자 `assembleState` 가 `localDayStart` 로 계산). B2 의 비교 대상만 바뀜, 분기 6 · 반환 5 구조 불변(편집 전 AST 와 같은 좌표).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `candles` | 공식 /candles 1d(수정주가) — 최신이 앞, 시각 없는 봉 포함 가능 | `readSymbolContext` 하루 캐시 | nil/빈 → PriorBars 0 블록 |
| `dayStart` | 오늘 세션 날짜의 시장 현지 00:00 | `localDayStart(in.Session.Open, marketLocation(in.Market))` | — |
| `base` | 판단 시각 현재가 > 0 | `in.LastPrice` | pctChange 가 0 이하 분모를 거름 |

불변식: 직전 봉 = 오늘 세션 날짜 현지 00:00 보다 앞선 봉. 일봉이 자기 거래일 현지 자정으로 찍히므로(openapi 1d, 영수증 KR 7,406 · US 6,150) 오늘 봉은 `Before(dayStart)` 가 거짓 → 빠짐, 어제 봉(어제 00:00)은 들어감.

Exact AST return positions: 224:42, 228:3, 233:4, 235:3, 248:2

## Branches and early returns

| Branch | Condition | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|
| B1 | `range at 219:2` `for _, candle := range candles {` | 봉 순회 | 없음 | `TestDailyFeaturesOnHandComputedBars` |
| B2 | `if at 220:3` `if !candle.Time.IsZero() && candle.Time.Before(dayStart) {` | `prior` 에 추가 | 없음 | `TestPriorDailyBarExcludesTodaysLocalMidnightBar` · `TestCycleUsesYesterdaysCloseWhenTodaysBarIsStampedAtLocalMidnight` · `TestDailyFeaturesOnHandComputedBars` |
| B3 | `if at 227:2` `if n == 0 {` | — | `return out`(PriorBars 0) | `TestDailyFeaturesOnHandComputedBars`(empty) |
| B4 | `if at 232:3` `if n < sessions {` | — | `return nil`(봉 부족) | `TestDailyFeaturesOnHandComputedBars`(short: return_20d nil) |
| B5 | `if at 238:2` `if n >= 20 {` | 20 일 고저 · 평균 거래량 채움 | 없음 | `TestDailyFeaturesOnHandComputedBars` |
| B6 | `range at 240:3` `for _, candle := range prior[n-20:] {` | 고저 · 거래량 누적 | 없음 | `TestDailyFeaturesOnHandComputedBars` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `candle.Time.IsZero` · `candle.Time.Before` | 직전 봉 거름(B2) | 순수 | AST |
| `sort.Slice` · `prior.Time.Before` | 시각 오름차순 | 순수 | AST |
| `pctChange` · `ptr` · `round` · `math.*` · `back` | 특징 계산 | 순수 | AST |
| `prior.Time.UTC` · `Format` | `last_prior_bar_at` 표기 | 순수 | AST |

## State mutations and fallbacks

- 반환 블록 `out` 만 채움. 외부 상태 · 원장 · 네트워크 없음.
- fallback: 직전 봉 0 이면 PriorBars 0 블록(생략 아님).

## Safety conclusion

- Safe edit boundary: B2 의 비교 기준값(인자 의미)만 바뀜 — 나머지 분기 · 계산 불변.
- High-risk impact: no — 오프라인 측정 프로브(Jev 입력 state). 주문 · 엔진 경로 아님.
