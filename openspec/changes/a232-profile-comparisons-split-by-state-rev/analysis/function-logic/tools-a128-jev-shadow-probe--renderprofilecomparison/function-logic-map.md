# Function Logic Map: `renderProfileComparison`

- Source: `tools/a128-jev-shadow-probe/compare_report.go` (25-146)
- Qualified: `renderProfileComparison`
- Revision: `current` — 편집 전 판(대상 파일 = base `d540d652b` 와 같은 바이트), `source_sha256` 6ffe3b0a679aaec1…
- AST evidence: `ast.json` — AST branches 35 · returns 2 · calls 22
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-pre.json`(분기별 커버리지 실측, `harness/flm.py coverage`). 손으로 고른 대응 0.

**역할.** 프로브 `report --compare`(및 기본 원장 report 끝)의 「입력 프로필 비교」 절을 만듦. current ↔ initial 판단을 같은 조건 열쇠(L37 fmt.Sprintf — 12 필드, `StateRev` 없음: initial 행은 `initial-fields-v1` 이므로 넣으면 짝이 안 됨)로 묶고, 정확히 한 쌍인 묶음만 paired · J2 delta · 0.6 crossings 로 셈. 행 계수(프로필별 judgments · realized · label gaps · pending · failed) · 관측 실패(both · one)는 짝과 따로 셈. 호출 자리 2(main.go reportCommand L278 · L285 — rg), 둘 다 `verifyComparisonStates` 를 거친 원장.

**a232 편집 예정(design).** design D1 · D2: 짝 열쇠는 그대로 두고, 짝이 된 묶음을 current 행의 `StateRev` 로 나눠 세는 집계를 새 파일의 새 함수로 뺌. 판본(paired 묶음의 current StateRev)이 하나 이하면 머리 줄 · J2 줄을 지금과 바이트 같게, 둘 이상이면 판본 이름 순 블록(합계 없음). 행 계수 · 관측 실패 · invalid 계수 루프 무편집.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `c.Judgments` | 판단 행(InputProfile current · initial · 빈 값) | readLedger → verifyComparisonStates(digest 불일치면 StateDigest 비움) | 프로필 밖 행은 짝 루프에서 continue, 잘못된 행은 invalid++ |
| `row.StateRev` | current: 프로브 stateRev(a128-s3 · 재빌드 뒤 a128-s5) · 옛 행 빈 값 / initial: `initial-fields-v1` | collect.go L562 · L566 | 짝 열쇠에 없음 — 묶음 열쇠(post) |
| `c.Labels` · `c.Gaps` | 라벨 · 수집 실패 행 | readLedger | — |

불변식: 짝 판정(열쇠 · 정확히 한 쌍)은 판본과 무관함. paired 묶음의 current StateRev 가 하나 이하이면 출력 바이트가 편집 전과 같음(실 compare 원장 sha 대조 — analysis/harness/invariance.py). 둘 이상이면 paired · J2 수치를 판본마다 따로만 냄(합계 줄 없음).

## Branches and early returns

Exact AST return positions: 99:4, 145:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `range at 29:2` | `for _, row := range c.Judgments {` | 원문 참조 | — | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestCompareReportDistinguishesLabelsAndInvalidRows` 외 2 |
| B2 | `if at 30:3` | `if row.InputProfile != "current" && row.InputProfile != "initial" {` | 원문 참조 | — | 시험 없음(본문 미실행) — 조건만 평가: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestCompareReportDistinguishesLabelsAndInvalidRows` |
| B3 | `if at 33:3` | `if !validComparisonRow(row) {` | 원문 참조 | — | taken: `TestCompareReportDistinguishesLabelsAndInvalidRows`, `TestComparisonRejectsTamperedStoredState` |
| B4 | `if at 39:3` | `if g == nil {` | 원문 참조 | — | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestCompareReportDistinguishesLabelsAndInvalidRows` 외 2 |
| B5 | `if at 43:3` | `if row.InputProfile == "current" {` | 원문 참조 | — | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestCompareReportDistinguishesLabelsAndInvalidRows` 외 1 |
| B6 | `else at 45:10` | `} else {` | 원문 참조 | — | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestCompareReportDistinguishesLabelsAndInvalidRows` 외 2 |
| B7 | `range at 51:2` | `for _, g := range groups {` | 원문 참조 | — | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestCompareReportDistinguishesLabelsAndInvalidRows` 외 2 |
| B8 | `if at 52:3` | `if len(g.current) > 1 \|\| len(g.initial) > 1 {` | 원문 참조 | — | taken: `TestCompareReportRejectsMismatchesAndDuplicates` |
| B9 | `if at 56:3` | `if len(g.current) != 1 \|\| len(g.initial) != 1 {` | 원문 참조 | — | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestCompareReportDistinguishesLabelsAndInvalidRows` 외 1 |
| B10 | `if at 61:3` | `if g.current[0].QuestionID == screenRedFlagQuestion {` | 원문 참조 | — | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestCompareReportDistinguishesLabelsAndInvalidRows` 외 1 |
| B11 | `if at 65:4` | `if (a >= 0.6) != (b >= 0.6) {` | 원문 참조 | — | taken: `TestCompareReportRejectsMismatchesAndDuplicates` |
| B12 | `range at 73:2` | `for _, r := range c.Judgments {` | 원문 참조 | — | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestCompareReportDistinguishesLabelsAndInvalidRows` 외 2 |
| B13 | `if at 74:3` | `if r.InputProfile != "" {` | 원문 참조 | — | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestCompareReportDistinguishesLabelsAndInvalidRows` 외 2 |
| B14 | `if at 77:4` | `if !ok {` | 원문 참조 | — | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestCompareReportDistinguishesLabelsAndInvalidRows` 외 2 |
| B15 | `else at 79:11` | `} else if label.RealizedReturn == nil {` | 원문 참조 | — | taken: `TestCompareReportDistinguishesLabelsAndInvalidRows` |
| B16 | `if at 79:11` | `} else if label.RealizedReturn == nil {` | 원문 참조 | — | taken: `TestCompareReportDistinguishesLabelsAndInvalidRows` |
| B17 | `else at 81:11` | `} else {` | 원문 참조 | — | taken: `TestCompareReportDistinguishesLabelsAndInvalidRows` |
| B18 | `range at 87:2` | `for _, r := range c.Gaps {` | 원문 참조 | — | taken: `TestBothProfileFailuresKeepSourceAndAreCounted`, `TestOneProfileFailureKeepsOtherResult` |
| B19 | `if at 88:3` | `if r.InputProfile != "" {` | 원문 참조 | — | taken: `TestBothProfileFailuresKeepSourceAndAreCounted`, `TestOneProfileFailureKeepsOtherResult` |
| B20 | `if at 90:4` | `if !validStateDigest(r.SourceStateDigest) {` | 원문 참조 | — | 시험 없음(본문 미실행) — 조건만 평가: `TestBothProfileFailuresKeepSourceAndAreCounted`, `TestOneProfileFailureKeepsOtherResult` |
| B21 | `if at 98:3` | `if cohort == "" \|\| source == "" \|\| (profile != "current" && profile != "initial") {` | 원문 참조 | return(L99) | 시험 없음(본문 미실행) — 조건만 평가: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestBothProfileFailuresKeepSourceAndAreCounted` |
| B22 | `if at 103:3` | `if o == nil {` | 원문 참조 | — | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestBothProfileFailuresKeepSourceAndAreCounted` 외 3 |
| B23 | `if at 107:3` | `if failed {` | 원문 참조 | — | taken: `TestBothProfileFailuresKeepSourceAndAreCounted`, `TestOneProfileFailureKeepsOtherResult` |
| B24 | `else at 109:10` | `} else {` | 원문 참조 | — | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestCompareReportDistinguishesLabelsAndInvalidRows` 외 2 |
| B25 | `range at 113:2` | `for _, r := range c.Judgments {` | 원문 참조 | — | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestCompareReportDistinguishesLabelsAndInvalidRows` 외 2 |
| B26 | `if at 114:3` | `if validComparisonRow(r) {` | 원문 참조 | — | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestCompareReportDistinguishesLabelsAndInvalidRows` 외 2 |
| B27 | `range at 118:2` | `for _, r := range c.Gaps {` | 원문 참조 | — | taken: `TestBothProfileFailuresKeepSourceAndAreCounted`, `TestOneProfileFailureKeepsOtherResult` |
| B28 | `if at 119:3` | `if r.Stage == "judgment" {` | 원문 참조 | — | taken: `TestBothProfileFailuresKeepSourceAndAreCounted`, `TestOneProfileFailureKeepsOtherResult` |
| B29 | `range at 124:2` | `for _, o := range observations {` | 원문 참조 | — | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestBothProfileFailuresKeepSourceAndAreCounted` 외 3 |
| B30 | `if at 125:3` | `if o.failed["current"] && o.failed["initial"] {` | 원문 참조 | — | taken: `TestBothProfileFailuresKeepSourceAndAreCounted` |
| B31 | `else at 127:10` | `} else if (o.failed["current"] && o.successful["initial"]) \|\| (o.failed["initial"] && o.successful["current"]) {` | 원문 참조 | — | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestCompareReportDistinguishesLabelsAndInvalidRows` 외 2 |
| B32 | `if at 127:10` | `} else if (o.failed["current"] && o.successful["initial"]) \|\| (o.failed["initial"] && o.successful["current"]) {` | 원문 참조 | — | taken: `TestOneProfileFailureKeepsOtherResult` |
| B33 | `range at 137:2` | `for _, k := range keys {` | 원문 참조 | — | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestBothProfileFailuresKeepSourceAndAreCounted` 외 3 |
| B34 | `if at 140:2` | `if nJ2 > 0 {` | 원문 참조 | — | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestCompareReportDistinguishesLabelsAndInvalidRows` 외 1 |
| B35 | `else at 142:9` | `} else {` | 원문 참조 | return(L145) | taken: `TestBothProfileFailuresKeepSourceAndAreCounted`, `TestOneProfileFailureKeepsOtherResult` 외 1 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `validComparisonRow` | 기계 열거(pre-edit) | 원문 L33 참조 | AST L33 |
| `fmt.Sprintf` | 기계 열거(pre-edit) | 원문 L37 참조 | AST L37 |
| `append` | 기계 열거(pre-edit) | 원문 L44 참조 | AST L44 |
| `len` | 기계 열거(pre-edit) | 원문 L52 참조 | AST L52 |
| `validStateDigest` | 기계 열거(pre-edit) | 원문 L90 참조 | AST L90 |
| `add` | 기계 열거(pre-edit) | 원문 L115 참조 | AST L115 |
| `sort.Strings` | 기계 열거(pre-edit) | 원문 L132 참조 | AST L132 |
| `fmt.Fprintf` | 기계 열거(pre-edit) | 원문 L134 참조 | AST L134 |
| `float64` | 기계 열거(pre-edit) | 원문 L141 참조 | AST L141 |
| `fmt.Fprintln` | 기계 열거(pre-edit) | 원문 L143 참조 | AST L143 |
| `b.String` | 기계 열거(pre-edit) | 원문 L145 참조 | AST L145 |

## State mutations and fallbacks

- 상태 변경은 위 분기 원문과 호출 표가 전부임(지역 맵 · 문자열 빌더만, 원장 · 파일 쓰기 0). a232 편집 뒤(2.2) 다시 만듦.

## Safety conclusion

- Safe edit boundary: paired 누적과 그 출력 두 줄만. 짝 열쇠 · duplicate/unpaired 분기 · 행 계수 · 관측 실패 무편집.
- High-risk impact: no — 오프라인 측정 도구의 보고서 출력(주문 · 엔진 · internal/ 무관).
