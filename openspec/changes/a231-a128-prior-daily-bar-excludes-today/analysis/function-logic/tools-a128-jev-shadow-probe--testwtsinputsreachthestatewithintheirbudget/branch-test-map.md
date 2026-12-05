# Branch Test Map: `TestWTSInputsReachTheStateWithinTheirBudget`

- Source: `tools/a128-jev-shadow-probe/wts_test.go` (178-271)
- AST branches 26. 

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 182:2` | 첫 사이클 실패 | `TestWTSInputsReachTheStateWithinTheirBudget` | 해당 없음(분기 무변경) | PASS |
| B2 | `if at 186:2` | 요청 수 | `TestWTSInputsReachTheStateWithinTheirBudget` | 해당 없음(분기 무변경) | PASS |
| B3 | `if at 190:2` | 뉴스 범위 | `TestWTSInputsReachTheStateWithinTheirBudget` | 해당 없음(분기 무변경) | PASS |
| B4 | `range at 193:2` | 판단 행 | `TestWTSInputsReachTheStateWithinTheirBudget` | 해당 없음(분기 무변경) | PASS |
| B5 | `if at 194:3` | state_rev = 현재 stateRev | `TestWTSInputsReachTheStateWithinTheirBudget` | 해당 없음(시험 편집 — 하드코딩을 고치지 않으면 stateRev 를 올린 뒤 실패) | PASS |
| B6 | `range at 197:3` | 결손 접두 | `TestWTSInputsReachTheStateWithinTheirBudget` | 해당 없음(분기 무변경) | PASS |
| B7 | `if at 198:4` | 뉴스 · 수급 결손 이름 없음 | `TestWTSInputsReachTheStateWithinTheirBudget` | 해당 없음(분기 무변경) | PASS |
| B8 | `range at 204:3` | market_context 결손 | `TestWTSInputsReachTheStateWithinTheirBudget` | 해당 없음(분기 무변경) | PASS |
| B9 | `if at 205:4` | 접두 일치 | `TestWTSInputsReachTheStateWithinTheirBudget` | 해당 없음(분기 무변경) | PASS |
| B10 | `if at 209:3` | 결손 문구 | `TestWTSInputsReachTheStateWithinTheirBudget` | 해당 없음(분기 무변경) | PASS |
| B11 | `range at 213:2` | 보낸 state | `TestWTSInputsReachTheStateWithinTheirBudget` | 해당 없음(분기 무변경) | PASS |
| B12 | `if at 214:3` | 뉴스 있음 | `TestWTSInputsReachTheStateWithinTheirBudget` | 해당 없음(분기 무변경) | PASS |
| B13 | `range at 218:3` | 종목 기사 | `TestWTSInputsReachTheStateWithinTheirBudget` | 해당 없음(분기 무변경) | PASS |
| B14 | `range at 221:3` | 시장 기사 | `TestWTSInputsReachTheStateWithinTheirBudget` | 해당 없음(분기 무변경) | PASS |
| B15 | `if at 223:4` | 시장 기사 요약 없음 | `TestWTSInputsReachTheStateWithinTheirBudget` | 해당 없음(분기 무변경) | PASS |
| B16 | `if at 229:3` | 005930 | `TestWTSInputsReachTheStateWithinTheirBudget` | 해당 없음(분기 무변경) | PASS |
| B17 | `else at 231:10` | 000660 | `TestWTSInputsReachTheStateWithinTheirBudget` | 해당 없음(분기 무변경) | PASS |
| B18 | `if at 234:3` | 제목 대조 | `TestWTSInputsReachTheStateWithinTheirBudget` | 해당 없음(분기 무변경) | PASS |
| B19 | `if at 237:3` | 005930 요약 | `TestWTSInputsReachTheStateWithinTheirBudget` | 해당 없음(분기 무변경) | PASS |
| B20 | `if at 239:4` | 요약 · 시각 · 출처 | `TestWTSInputsReachTheStateWithinTheirBudget` | 해당 없음(분기 무변경) | PASS |
| B21 | `if at 243:3` | 수급 일수 | `TestWTSInputsReachTheStateWithinTheirBudget` | 해당 없음(분기 무변경) | PASS |
| B22 | `if at 247:3` | 수급 첫 행 | `TestWTSInputsReachTheStateWithinTheirBudget` | 해당 없음(분기 무변경) | PASS |
| B23 | `if at 252:3` | 주요 지수 | `TestWTSInputsReachTheStateWithinTheirBudget` | 해당 없음(분기 무변경) | PASS |
| B24 | `if at 256:3` | 공식 지수 2 | `TestWTSInputsReachTheStateWithinTheirBudget` | 해당 없음(분기 무변경) | PASS |
| B25 | `if at 262:2` | 둘째 사이클 실패 | `TestWTSInputsReachTheStateWithinTheirBudget` | 해당 없음(분기 무변경) | PASS |
| B26 | `if at 267:2` | 둘째 사이클 캐시 | `TestWTSInputsReachTheStateWithinTheirBudget` | 해당 없음(분기 무변경) | PASS |
