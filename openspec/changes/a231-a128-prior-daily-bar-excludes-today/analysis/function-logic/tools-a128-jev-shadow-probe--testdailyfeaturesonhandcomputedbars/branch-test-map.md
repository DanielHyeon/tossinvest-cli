# Branch Test Map: `TestDailyFeaturesOnHandComputedBars`

- Source: `tools/a128-jev-shadow-probe/features_test.go` (126-150)
- AST branches 2. 

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 130:2` | 직전 봉 수 · 마지막 시각 | `TestDailyFeaturesOnHandComputedBars` | 해당 없음(분기 무변경) | PASS |
| B2 | `if at 147:2` | 봉 없음 | `TestDailyFeaturesOnHandComputedBars` | 해당 없음(분기 무변경) | PASS |
