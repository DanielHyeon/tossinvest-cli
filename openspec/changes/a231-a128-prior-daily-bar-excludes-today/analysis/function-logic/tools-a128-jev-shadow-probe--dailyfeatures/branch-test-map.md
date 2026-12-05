# Branch Test Map: `dailyFeatures`

- Source: `tools/a128-jev-shadow-probe/features.go` (217-249)
- AST branches 6. 

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `range at 219:2` | 봉 22+1 순회 | `TestDailyFeaturesOnHandComputedBars` | 해당 없음(분기 무변경) | PASS |
| B2 | `if at 220:3` | 시각 있음 ∧ 경계 앞 — **결함 자리**(자정 표기 오늘 봉이 통과) | `TestDailyFeaturesOnHandComputedBars`(09:00 표기 픽스처 — 자정 표기는 시험 없음) | 3.1 새 시험에서 관측 예정 | PASS |
| B3 | `if at 227:2` | 직전 봉 0 | `TestDailyFeaturesOnHandComputedBars`(empty) | 해당 없음(분기 무변경) | PASS |
| B4 | `if at 232:3` | n < sessions | `TestDailyFeaturesOnHandComputedBars`(short: return_20d nil) | 해당 없음(분기 무변경) | PASS |
| B5 | `if at 238:2` | n ≥ 20 | `TestDailyFeaturesOnHandComputedBars` | 해당 없음(분기 무변경) | PASS |
| B6 | `range at 240:3` | 직전 20 봉 순회 | `TestDailyFeaturesOnHandComputedBars` | 해당 없음(분기 무변경) | PASS |
