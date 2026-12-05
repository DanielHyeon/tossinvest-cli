# Branch Test Map: `indexFeatures`

- Source: `tools/a128-jev-shadow-probe/features.go` (266-291)
- AST branches 5. 

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `range at 270:2` | 지수 일봉 2 | `TestLimitsAndIndexFeatures` | 해당 없음(분기 무변경) | PASS |
| B2 | `if at 272:3` | 파싱 성공 ∧ dayStart 앞 ∧ 더 늦음 — 오늘 00:00 KST 봉 제외 | `TestCycleUsesYesterdaysCloseWhenTodaysBarIsStampedAtLocalMidnight` · `TestLimitsAndIndexFeatures` | 편집 전 KOSPI 0.3861 · KOSDAQ 1.2658(want 4 · 25, `analysis/red.out.txt`) | PASS |
| B3 | `range at 280:2` | 지수 1분봉 2 | `TestLimitsAndIndexFeatures` | 해당 없음(분기 무변경) | PASS |
| B4 | `if at 282:3` | 파싱 실패 · 개장 전 · 창 밖 | `TestLimitsAndIndexFeatures` | 해당 없음(분기 무변경) | PASS |
| B5 | `if at 285:3` | 창 안 더 늦은 봉 | `TestLimitsAndIndexFeatures` | 해당 없음(분기 무변경) | PASS |
