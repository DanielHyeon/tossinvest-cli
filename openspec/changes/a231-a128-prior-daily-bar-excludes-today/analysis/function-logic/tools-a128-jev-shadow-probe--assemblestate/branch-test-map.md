# Branch Test Map: `assembleState`

- Source: `tools/a128-jev-shadow-probe/state.go` (105-175)
- AST branches 13. 

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 127:2` | 기준가 · 현재가 둘 다 양수 | `TestAssembleStateNamesMissingInputs` | 해당 없음(분기 무변경) | PASS |
| B2 | `if at 131:2` | /stocks 메타 있음 | `TestCycleReadsTheRicherStateWithinItsCallBudget` | 해당 없음(분기 무변경) | PASS |
| B3 | `if at 134:3` | 랭킹 통화 없음 | `TestMarketContextGapDoesNotMaskAMissingStockMeta`(간접) — 직접 단언 없음 | 해당 없음(분기 무변경) | PASS |
| B4 | `if at 138:2` | 호가 있음 | `TestCycleReadsTheRicherStateWithinItsCallBudget` | 해당 없음(분기 무변경) | PASS |
| B5 | `if at 139:3` | 호가 파싱 성공 | `TestCycleReadsTheRicherStateWithinItsCallBudget` | 해당 없음(분기 무변경) | PASS |
| B6 | `else at 141:10` | 호가 파싱 실패 | — (직접 시험 없음, 이 change 무관 분기) | 해당 없음(분기 무변경) | 미관측 |
| B7 | `if at 145:2` | 1분봉 있음 | `TestAssembleStateCarriesEachNewInputOrNamesItsAbsence` | 해당 없음(분기 무변경) | PASS |
| B8 | `if at 148:2` | 일봉 있음 | `TestAssembleStateCarriesEachNewInputOrNamesItsAbsence` | 3.1 새 시험(assembleState 경유 KR · US)에서 관측 예정 | PASS |
| B9 | `if at 151:2` | 경고 읽음 | `TestAssembleStateCarriesEachNewInputOrNamesItsAbsence` | 해당 없음(분기 무변경) | PASS |
| B10 | `range at 153:3` | 경고 1 | `TestAssembleStateCarriesEachNewInputOrNamesItsAbsence` | 해당 없음(분기 무변경) | PASS |
| B11 | `if at 158:2` | 가격제한폭 있음 | `TestAssembleStateCarriesEachNewInputOrNamesItsAbsence` | 해당 없음(분기 무변경) | PASS |
| B12 | `if at 162:2` | 뉴스 있음 | `TestNewsAbsenceIsExplicitInStateAndRow` | 해당 없음(분기 무변경) | PASS |
| B13 | `if at 167:3` | 뉴스 · KR 수급 이름 없음 | `TestAssembleStateCarriesEachNewInputOrNamesItsAbsence` | 해당 없음(분기 무변경) | PASS |
