# Branch Test Map: `dailyFeatures`

- Source: `tools/a128-jev-shadow-probe/features.go` (217-249)
- AST branches 6. 

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `range at 219:2` | 봉 22+1 순회 | `TestDailyFeaturesOnHandComputedBars` | 해당 없음(분기 무변경) | PASS |
| B2 | `if at 220:3` | 시각 있음 ∧ dayStart 앞 — 오늘 00:00 현지 봉 제외(KR · US 월요일 → 금요일) | `TestPriorDailyBarExcludesTodaysLocalMidnightBar` · `TestCycleUsesYesterdaysCloseWhenTodaysBarIsStampedAtLocalMidnight` · `TestDailyFeaturesOnHandComputedBars` | 편집 전 KR last prior 2026-10-18T15:00:00Z · prior 6, US 2026-10-19T04:00:00Z · prior 6(`analysis/red.out.txt`) | PASS |
| B3 | `if at 227:2` | 직전 봉 0 | `TestDailyFeaturesOnHandComputedBars`(empty) | 해당 없음(분기 무변경) | PASS |
| B4 | `if at 232:3` | n < sessions | `TestDailyFeaturesOnHandComputedBars`(short: return_20d nil) | 해당 없음(분기 무변경) | PASS |
| B5 | `if at 238:2` | n ≥ 20 | `TestDailyFeaturesOnHandComputedBars` | 해당 없음(분기 무변경) | PASS |
| B6 | `range at 240:3` | 직전 20 봉 순회 | `TestDailyFeaturesOnHandComputedBars` | 해당 없음(분기 무변경) | PASS |
