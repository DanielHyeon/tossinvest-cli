# Branch Test Map: `assembleState`

- Source: `tools/a128-jev-shadow-probe/state.go` (105-180)
- AST branches 15. 

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 127:2` | 기준가 · 현재가 둘 다 양수 | `TestAssembleStateNamesMissingInputs` | 해당 없음(분기 무변경) | PASS |
| B2 | `if at 131:2` | /stocks 메타 있음 | `TestCycleReadsTheRicherStateWithinItsCallBudget` | 해당 없음(분기 무변경) | PASS |
| B3 | `if at 134:3` | 랭킹 통화 없음 | `TestMarketContextGapDoesNotMaskAMissingStockMeta`(간접) — 직접 단언 없음 | 해당 없음(분기 무변경) | PASS |
| B4 | `if at 138:2` | 호가 있음 | `TestCycleReadsTheRicherStateWithinItsCallBudget` | 해당 없음(분기 무변경) | PASS |
| B5 | `if at 139:3` | 호가 파싱 성공 | `TestCycleReadsTheRicherStateWithinItsCallBudget` | 해당 없음(분기 무변경) | PASS |
| B6 | `else at 141:10` | 호가 파싱 실패 | — (직접 시험 없음, 이 change 무관 분기) | 해당 없음(분기 무변경) | 미관측 |
| B7 | `if at 145:2` | 1분봉 있음 | `TestAssembleStateCarriesEachNewInputOrNamesItsAbsence` | 해당 없음(분기 무변경) | PASS |
| B8 | `if at 148:2` | 일봉 있음 | `TestAssembleStateCarriesEachNewInputOrNamesItsAbsence` · `TestPriorDailyBarExcludesTodaysLocalMidnightBar` | 해당 없음(분기 무변경) | PASS |
| B9 | `if at 150:3` | 시장 시간대 모름(XX) — 운영에선 readSymbolContext 가 먼저 막음 | `TestAssembleStateNamesAnUnplaceableDailyBoundary` | 편집 전 Daily 가 개장 경계로 계산되고 이름 없음(`analysis/red.out.txt`) | PASS |
| B10 | `else at 152:10` | KR · US 시간대로 오늘 00:00 경계(개장은 UTC 표기로 넘김) | `TestPriorDailyBarExcludesTodaysLocalMidnightBar` · `TestCycleUsesYesterdaysCloseWhenTodaysBarIsStampedAtLocalMidnight` | 편집 전 KR · US 오늘 봉이 직전 봉(`analysis/red.out.txt`) | PASS |
| B11 | `if at 156:2` | 경고 읽음 | `TestAssembleStateCarriesEachNewInputOrNamesItsAbsence` | 해당 없음(분기 무변경) | PASS |
| B12 | `range at 158:3` | 경고 1 | `TestAssembleStateCarriesEachNewInputOrNamesItsAbsence` | 해당 없음(분기 무변경) | PASS |
| B13 | `if at 163:2` | 가격제한폭 있음 | `TestAssembleStateCarriesEachNewInputOrNamesItsAbsence` | 해당 없음(분기 무변경) | PASS |
| B14 | `if at 167:2` | 뉴스 있음 | `TestNewsAbsenceIsExplicitInStateAndRow` | 해당 없음(분기 무변경) | PASS |
| B15 | `if at 172:3` | 뉴스 · KR 수급 이름 없음 | `TestAssembleStateCarriesEachNewInputOrNamesItsAbsence` | 해당 없음(분기 무변경) | PASS |
