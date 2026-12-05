# Branch Test Map: `renderProfileComparison`

- Source: `tools/a128-jev-shadow-probe/compare_report.go` (25-146) — 편집 전 판(대상 파일 = base `d540d652b` 와 같은 바이트). AST branches 35.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage-pre.json` · `.log`, 편집 전 HEAD).
- a232 새 시험은 2.1 RED 뒤 post 판에서 이 표에 들어감.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `range at 29:2` | `for _, row := range c.Judgments {` | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestCompareReportDistinguishesLabelsAndInvalidRows` 외 2 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B2 | `if at 30:3` | `if row.InputProfile != "current" && row.InputProfile != "initial" {` | 시험 없음(본문 미실행) — 조건만 평가: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestCompareReportDistinguishesLabelsAndInvalidRows` | — | — |
| B3 | `if at 33:3` | `if !validComparisonRow(row) {` | taken: `TestCompareReportDistinguishesLabelsAndInvalidRows`, `TestComparisonRejectsTamperedStoredState` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B4 | `if at 39:3` | `if g == nil {` | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestCompareReportDistinguishesLabelsAndInvalidRows` 외 2 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B5 | `if at 43:3` | `if row.InputProfile == "current" {` | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestCompareReportDistinguishesLabelsAndInvalidRows` 외 1 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B6 | `else at 45:10` | `} else {` | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestCompareReportDistinguishesLabelsAndInvalidRows` 외 2 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B7 | `range at 51:2` | `for _, g := range groups {` | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestCompareReportDistinguishesLabelsAndInvalidRows` 외 2 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B8 | `if at 52:3` | `if len(g.current) > 1 \|\| len(g.initial) > 1 {` | taken: `TestCompareReportRejectsMismatchesAndDuplicates` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B9 | `if at 56:3` | `if len(g.current) != 1 \|\| len(g.initial) != 1 {` | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestCompareReportDistinguishesLabelsAndInvalidRows` 외 1 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B10 | `if at 61:3` | `if g.current[0].QuestionID == screenRedFlagQuestion {` | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestCompareReportDistinguishesLabelsAndInvalidRows` 외 1 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B11 | `if at 65:4` | `if (a >= 0.6) != (b >= 0.6) {` | taken: `TestCompareReportRejectsMismatchesAndDuplicates` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B12 | `range at 73:2` | `for _, r := range c.Judgments {` | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestCompareReportDistinguishesLabelsAndInvalidRows` 외 2 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B13 | `if at 74:3` | `if r.InputProfile != "" {` | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestCompareReportDistinguishesLabelsAndInvalidRows` 외 2 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B14 | `if at 77:4` | `if !ok {` | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestCompareReportDistinguishesLabelsAndInvalidRows` 외 2 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B15 | `else at 79:11` | `} else if label.RealizedReturn == nil {` | taken: `TestCompareReportDistinguishesLabelsAndInvalidRows` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B16 | `if at 79:11` | `} else if label.RealizedReturn == nil {` | taken: `TestCompareReportDistinguishesLabelsAndInvalidRows` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B17 | `else at 81:11` | `} else {` | taken: `TestCompareReportDistinguishesLabelsAndInvalidRows` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B18 | `range at 87:2` | `for _, r := range c.Gaps {` | taken: `TestBothProfileFailuresKeepSourceAndAreCounted`, `TestOneProfileFailureKeepsOtherResult` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B19 | `if at 88:3` | `if r.InputProfile != "" {` | taken: `TestBothProfileFailuresKeepSourceAndAreCounted`, `TestOneProfileFailureKeepsOtherResult` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B20 | `if at 90:4` | `if !validStateDigest(r.SourceStateDigest) {` | 시험 없음(본문 미실행) — 조건만 평가: `TestBothProfileFailuresKeepSourceAndAreCounted`, `TestOneProfileFailureKeepsOtherResult` | — | — |
| B21 | `if at 98:3` | `if cohort == "" \|\| source == "" \|\| (profile != "current" && profile != "initial") {` | 시험 없음(본문 미실행) — 조건만 평가: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestBothProfileFailuresKeepSourceAndAreCounted` | — | — |
| B22 | `if at 103:3` | `if o == nil {` | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestBothProfileFailuresKeepSourceAndAreCounted` 외 3 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B23 | `if at 107:3` | `if failed {` | taken: `TestBothProfileFailuresKeepSourceAndAreCounted`, `TestOneProfileFailureKeepsOtherResult` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B24 | `else at 109:10` | `} else {` | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestCompareReportDistinguishesLabelsAndInvalidRows` 외 2 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B25 | `range at 113:2` | `for _, r := range c.Judgments {` | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestCompareReportDistinguishesLabelsAndInvalidRows` 외 2 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B26 | `if at 114:3` | `if validComparisonRow(r) {` | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestCompareReportDistinguishesLabelsAndInvalidRows` 외 2 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B27 | `range at 118:2` | `for _, r := range c.Gaps {` | taken: `TestBothProfileFailuresKeepSourceAndAreCounted`, `TestOneProfileFailureKeepsOtherResult` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B28 | `if at 119:3` | `if r.Stage == "judgment" {` | taken: `TestBothProfileFailuresKeepSourceAndAreCounted`, `TestOneProfileFailureKeepsOtherResult` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B29 | `range at 124:2` | `for _, o := range observations {` | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestBothProfileFailuresKeepSourceAndAreCounted` 외 3 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B30 | `if at 125:3` | `if o.failed["current"] && o.failed["initial"] {` | taken: `TestBothProfileFailuresKeepSourceAndAreCounted` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B31 | `else at 127:10` | `} else if (o.failed["current"] && o.successful["initial"]) \|\| (o.failed["initial"] && o.successful["current"]) {` | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestCompareReportDistinguishesLabelsAndInvalidRows` 외 2 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B32 | `if at 127:10` | `} else if (o.failed["current"] && o.successful["initial"]) \|\| (o.failed["initial"] && o.successful["current"]) {` | taken: `TestOneProfileFailureKeepsOtherResult` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B33 | `range at 137:2` | `for _, k := range keys {` | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestBothProfileFailuresKeepSourceAndAreCounted` 외 3 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B34 | `if at 140:2` | `if nJ2 > 0 {` | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestCompareReportDistinguishesLabelsAndInvalidRows` 외 1 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B35 | `else at 142:9` | `} else {` | taken: `TestBothProfileFailuresKeepSourceAndAreCounted`, `TestOneProfileFailureKeepsOtherResult` 외 1 | 해당 없음(편집 전) | PASS · taken(커버리지) |
