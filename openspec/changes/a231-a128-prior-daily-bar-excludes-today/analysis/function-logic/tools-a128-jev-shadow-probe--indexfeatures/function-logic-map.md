# Function Logic Map: `indexFeatures`

- Source: `tools/a128-jev-shadow-probe/features.go` (266-291)
- Qualified function: `indexFeatures`
- Revision: `current` (편집 뒤 = a231 GREEN 워킹트리(편집 전 AST 는 `analysis/ast-evidence/base/` · 커밋 e019faa09), `source_sha256` ef9f22dc4b9fd595…)
- AST evidence: `ast.json` — AST branches 5, 반환 1
- Risk scan: `risk-pattern-report.md`
- 편집: 새 인자 `dayStart`(open 앞) — 일봉 직전 종가 경계(B2)만 `dayStart` 로. 1분봉 창(B4 의 `open`)은 그대로. 분기 5 · 반환 1 불변.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `daily` | 지수 1d 봉 3 개(하루 캐시) | `readMarketContext` | 없음/파싱 실패 → change_today_pct 생략 |
| `minute` | 지수 1m 봉 40 | `readMarketContext` | 없음 → change_30m 생략 |
| `open`, `at` | 세션 개장 · 판단 시각 | `sess.Open`, 사이클 시각 | — |
| `last` | 지수 현재가 > 0 | MarketIndicatorPrices | 호출자가 0 이하를 거름 |
| `dayStart` | 오늘 세션 날짜의 시장 현지 00:00 | `localDayStart(sess.Open, loc)`(`readMarketContext`) | — |

불변식: 직전 종가 = dayStart 보다 앞선 가장 늦은 일봉 종가. 영수증 KR 2026-10-19 09:57 에 change_today_pct 가 정확히 0(각 30 state) — 오늘 지수 봉이 개장 전 시각으로 찍혀 직전 종가로 쓰였던 것을 막음.

Exact AST return positions: 290:2

## Branches and early returns

| Branch | Condition | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|
| B1 | `range at 270:2` `for _, candle := range daily {` | 일봉 순회 | 없음 | `TestLimitsAndIndexFeatures` |
| B2 | `if at 272:3` `if err == nil && stamp.Before(dayStart) && stamp.After(priorAt) {` | `priorAt`, `priorClose` 갱신 | 없음 | `TestCycleUsesYesterdaysCloseWhenTodaysBarIsStampedAtLocalMidnight` · `TestLimitsAndIndexFeatures` |
| B3 | `range at 280:2` `for _, candle := range minute {` | 1분봉 순회 | 없음 | `TestLimitsAndIndexFeatures` |
| B4 | `if at 282:3` `if err != nil \|\| !stamp.After(open) \|\| stamp.After(target) \|\| stamp.Before(target.Add(-lookbackTolera…` | — | continue | `TestLimitsAndIndexFeatures` |
| B5 | `if at 285:3` `if stamp.After(pickAt) {` | `pickAt`, `pickClose` 갱신 | 없음 | `TestLimitsAndIndexFeatures` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `time.Parse` | 봉 시각 파싱 | 오류 → 그 봉 건너뜀 | AST |
| `stamp.Before` · `stamp.After` · `target.Add` · `at.Add` | 경계 · 창 비교 | 순수 | AST |
| `pctChange` | 등락률 | 분모 0 이하 → nil | AST |

## State mutations and fallbacks

- 반환 값 `out` 만. 외부 상태 없음.

## Safety conclusion

- Safe edit boundary: B2 의 경계 값 하나만 바꿈 — 1분봉 창(B3~B5) 불변.
- High-risk impact: no — 오프라인 측정 프로브. 주문 · 엔진 경로 아님.
