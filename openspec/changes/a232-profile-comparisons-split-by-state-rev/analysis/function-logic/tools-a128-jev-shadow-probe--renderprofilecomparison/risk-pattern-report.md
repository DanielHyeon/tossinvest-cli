# Risk Pattern Report: `tools/a128-jev-shadow-probe/compare_report.go`

| Rule | Location | Message |
|---|---|---|
| go-float64-cast | `tools/a128-jev-shadow-probe/compare_report.go:141` | float64 conversion in money or quantity paths needs precision evidence. |

> Findings are review candidates, not automatic defect verdicts.

분류(a232 1.2, 기계): 보고 1 건 중 대상 함수 범위(25-146) 안 1 건(줄 141) — J2 평균의 float64 나눗셈(돈 · 수량 아님, 보고서 수치), 범위 밖 0 건은 이 번들에 not-applicable.
