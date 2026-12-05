# Branch Test Map: `TestLimitsAndIndexFeatures`

- Source: `tools/a128-jev-shadow-probe/features_test.go` (152-177)
- AST branches 4. 

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 155:2` | 가격제한폭 블록 단언 | `TestLimitsAndIndexFeatures` | 해당 없음(분기 무변경) | PASS |
| B2 | `if at 160:2` | US 모양 null 제한폭 | `TestLimitsAndIndexFeatures` | 해당 없음(분기 무변경) | PASS |
| B3 | `if at 168:2` | 지수 이름 · 현재가 | `TestLimitsAndIndexFeatures` | 해당 없음(분기 무변경) | PASS |
| B4 | `if at 174:2` | 봉 없는 지수 | `TestLimitsAndIndexFeatures` | 해당 없음(분기 무변경) | PASS |
