# Branch Test Map: `probe.readMarketContext`

- Source: `tools/a128-jev-shadow-probe/collect.go` (703-783)
- AST branches 15. 

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 710:3` | major 없음 | `TestCycleReadsTheRicherStateWithinItsCallBudget`(US) | 해당 없음(분기 무변경) | PASS |
| B2 | `if at 716:2` | 지수 카탈로그 없음 | `TestCycleReadsTheRicherStateWithinItsCallBudget`(US) | 해당 없음(분기 무변경) | PASS |
| B3 | `if at 722:2` | 지수 시세 실패 | `TestReadFailuresBecomeMissingInputsNotGaps` | 해당 없음(분기 무변경) | PASS |
| B4 | `range at 726:2` | 지수 시세 순회 | `TestCycleReadsTheRicherStateWithinItsCallBudget` | 해당 없음(분기 무변경) | PASS |
| B5 | `if at 730:2` | marketLocation 실패 | — (KR · US 외 시장은 호출 안 됨) | 해당 없음(분기 무변경) | 미관측 |
| B6 | `range at 735:2` | KOSPI · KOSDAQ | `TestCycleReadsTheRicherStateWithinItsCallBudget` · `TestCycleUsesYesterdaysCloseWhenTodaysBarIsStampedAtLocalMidnight` | 해당 없음(분기 무변경) | PASS |
| B7 | `if at 737:3` | 지수 현재가 없음 | — (직접 시험 없음) | 해당 없음(분기 무변경) | 미관측 |
| B8 | `if at 742:3` | 지수 일봉 실패 | — (직접 시험 없음) | 해당 없음(분기 무변경) | 미관측 |
| B9 | `else at 749:10` | 지수 일봉 읽음 | `TestCycleReadsTheRicherStateWithinItsCallBudget` | 해당 없음(분기 무변경) | PASS |
| B10 | `if at 752:3` | 지수 1분봉 실패 | — (직접 시험 없음) | 해당 없음(분기 무변경) | 미관측 |
| B11 | `else at 756:10` | 지수 1분봉 읽음 | `TestCycleReadsTheRicherStateWithinItsCallBudget` | 해당 없음(분기 무변경) | PASS |
| B12 | `switch at 768:3` | switch | `TestCycleReadsTheRicherStateWithinItsCallBudget` | 해당 없음(분기 무변경) | PASS |
| B13 | `case at 769:3` | 투자자 매매 실패 | — (직접 시험 없음) | 해당 없음(분기 무변경) | 미관측 |
| B14 | `case at 771:3` | 기록 0 | — (직접 시험 없음) | 해당 없음(분기 무변경) | 미관측 |
| B15 | `case at 773:3` | 기록 있음 | `TestCycleReadsTheRicherStateWithinItsCallBudget` | 해당 없음(분기 무변경) | PASS |
