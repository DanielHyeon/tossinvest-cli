# Branch Test Map: `indexFeatures`

- Source: `tools/a128-jev-shadow-probe/features.go` (265-290)
- AST branches 5. 

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `range at 269:2` | 지수 일봉 2 | `TestLimitsAndIndexFeatures` | 해당 없음(분기 무변경) | PASS |
| B2 | `if at 271:3` | 파싱 성공 ∧ 경계 앞 ∧ 더 늦음 — **결함 자리** | `TestLimitsAndIndexFeatures`(09:00 표기 — 자정 표기는 시험 없음) | 3.1 새 시험에서 관측 예정 | PASS |
| B3 | `range at 279:2` | 지수 1분봉 2 | `TestLimitsAndIndexFeatures` | 해당 없음(분기 무변경) | PASS |
| B4 | `if at 281:3` | 파싱 실패 · 개장 전 · 창 밖 | `TestLimitsAndIndexFeatures` | 해당 없음(분기 무변경) | PASS |
| B5 | `if at 284:3` | 창 안 더 늦은 봉 | `TestLimitsAndIndexFeatures` | 해당 없음(분기 무변경) | PASS |
