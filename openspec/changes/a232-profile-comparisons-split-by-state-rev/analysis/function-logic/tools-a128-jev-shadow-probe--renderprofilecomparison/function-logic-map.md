# Function Logic Map: `renderProfileComparison`

- Source: `tools/a128-jev-shadow-probe/compare_report.go` (25-143)
- Qualified: `renderProfileComparison`
- Revision: `current` — 편집 후 판(a232 2.1 RED · 2.2 GREEN), `source_sha256` 281d01adb593aa18…
- AST evidence: `ast.json` — AST branches 35 · returns 2 · calls 24
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-post.json`(분기별 커버리지 실측, `harness/flm.py coverage`). 손으로 고른 대응 0.

**역할.** 프로브 `report --compare`(및 기본 원장 report 끝)의 「입력 프로필 비교」 절을 만듦. current ↔ initial 판단을 같은 조건 열쇠(L37 fmt.Sprintf — 12 필드, `StateRev` 없음: initial 행은 `initial-fields-v1` 이므로 넣으면 짝이 안 됨)로 묶고, 정확히 한 쌍인 묶음만 paired · J2 delta · 0.6 crossings 로 셈. 행 계수(프로필별 judgments · realized · label gaps · pending · failed) · 관측 실패(both · one)는 짝과 따로 셈. 호출 자리 2(main.go reportCommand L278 · L285 — rg), 둘 다 `verifyComparisonStates` 를 거친 원장.

**a232 편집 결과(2.1 · 2.2).** 2.2: paired 루프(L51-69)의 paired · delta · nJ2 · crossings 누적을 `byRev.add(current, initial)`(새 파일 `a232_state_rev_split.go` 의 `pairedByStateRev`)로 바꾸고, 머리 줄의 paired 와 J2 줄을 `byRev.single()` · `writePairedByStateRev` 로 냄. 묶음 열쇠는 (current, initial) state_rev 짝(적대 리뷰 1차 F1 — 새 파일만 바뀜, 이 함수 무편집). gstack 리뷰 #3 · #4: 나눈 머리 줄 문구를 「split by state_rev combination (current, initial)」 로, L50 주석을 판본 짝으로(분기 · 계산 무편집). 판본 짝 하나 이하면 형식 문자열 · 숫자 그대로. duplicate · unpaired 분기 · 행 계수 · 관측 실패 루프 무편집.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `c.Judgments` | 판단 행(InputProfile current · initial · 빈 값) | readLedger → verifyComparisonStates(digest 불일치면 StateDigest 비움) | 프로필 밖 행은 짝 루프에서 continue, 잘못된 행은 invalid++ |
| `row.StateRev` | current: 프로브 stateRev(a128-s3 · 재빌드 뒤 a128-s5) · 옛 행 빈 값 / initial: `initial-fields-v1` | collect.go L562 · L566 | 짝 열쇠에 없음 — (current, initial) 짝이 묶음 열쇠(post) |
| `c.Labels` · `c.Gaps` | 라벨 · 수집 실패 행 | readLedger | — |

불변식: 짝 판정(열쇠 · 정확히 한 쌍)은 판본과 무관함. paired 묶음의 (current, initial) StateRev 짝이 하나 이하이면 출력 바이트가 편집 전과 같음(실 compare 원장 sha 대조 — analysis/harness/invariance.py). 둘 이상이면 paired · J2 수치를 판본마다 따로만 냄(합계 줄 없음).

## Branches and early returns

Exact AST return positions: 91:4, 142:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `range at 29:2` | `for _, row := range c.Judgments {` | 원문 참조 | — | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestCompareReportDistinguishesLabelsAndInvalidRows` 외 6 |
| B2 | `if at 30:3` | `if row.InputProfile != "current" && row.InputProfile != "initial" {` | 원문 참조 | — | 시험 없음(본문 미실행) — 조건만 평가: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestCompareReportDistinguishesLabelsAndInvalidRows` |
| B3 | `if at 33:3` | `if !validComparisonRow(row) {` | 원문 참조 | — | taken: `TestCompareReportDistinguishesLabelsAndInvalidRows`, `TestComparisonRejectsTamperedStoredState` 외 4 |
| B4 | `if at 39:3` | `if g == nil {` | 원문 참조 | — | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestCompareReportDistinguishesLabelsAndInvalidRows` 외 6 |
| B5 | `if at 43:3` | `if row.InputProfile == "current" {` | 원문 참조 | — | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestCompareReportDistinguishesLabelsAndInvalidRows` 외 5 |
| B6 | `else at 45:10` | `} else {` | 원문 참조 | — | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestCompareReportDistinguishesLabelsAndInvalidRows` 외 6 |
| B7 | `range at 51:2` | `for _, g := range groups {` | 원문 참조 | — | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestCompareReportDistinguishesLabelsAndInvalidRows` 외 6 |
| B8 | `if at 52:3` | `if len(g.current) > 1 \|\| len(g.initial) > 1 {` | 원문 참조 | — | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestA232SingleStateRevOutputIsUnchanged` 외 3 |
| B9 | `if at 56:3` | `if len(g.current) != 1 \|\| len(g.initial) != 1 {` | 원문 참조 | — | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestCompareReportDistinguishesLabelsAndInvalidRows` 외 5 |
| B10 | `range at 65:2` | `for _, r := range c.Judgments {` | 원문 참조 | — | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestCompareReportDistinguishesLabelsAndInvalidRows` 외 6 |
| B11 | `if at 66:3` | `if r.InputProfile != "" {` | 원문 참조 | — | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestCompareReportDistinguishesLabelsAndInvalidRows` 외 6 |
| B12 | `if at 69:4` | `if !ok {` | 원문 참조 | — | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestCompareReportDistinguishesLabelsAndInvalidRows` 외 6 |
| B13 | `else at 71:11` | `} else if label.RealizedReturn == nil {` | 원문 참조 | — | taken: `TestCompareReportDistinguishesLabelsAndInvalidRows`, `TestA232SingleStateRevOutputIsUnchanged` 외 2 |
| B14 | `if at 71:11` | `} else if label.RealizedReturn == nil {` | 원문 참조 | — | taken: `TestCompareReportDistinguishesLabelsAndInvalidRows`, `TestA232SingleStateRevOutputIsUnchanged` 외 2 |
| B15 | `else at 73:11` | `} else {` | 원문 참조 | — | taken: `TestCompareReportDistinguishesLabelsAndInvalidRows`, `TestA232SingleStateRevOutputIsUnchanged` 외 2 |
| B16 | `range at 79:2` | `for _, r := range c.Gaps {` | 원문 참조 | — | taken: `TestBothProfileFailuresKeepSourceAndAreCounted`, `TestOneProfileFailureKeepsOtherResult` |
| B17 | `if at 80:3` | `if r.InputProfile != "" {` | 원문 참조 | — | taken: `TestBothProfileFailuresKeepSourceAndAreCounted`, `TestOneProfileFailureKeepsOtherResult` |
| B18 | `if at 82:4` | `if !validStateDigest(r.SourceStateDigest) {` | 원문 참조 | — | 시험 없음(본문 미실행) — 조건만 평가: `TestBothProfileFailuresKeepSourceAndAreCounted`, `TestOneProfileFailureKeepsOtherResult` |
| B19 | `if at 90:3` | `if cohort == "" \|\| source == "" \|\| (profile != "current" && profile != "initial") {` | 원문 참조 | return(L91) | 시험 없음(본문 미실행) — 조건만 평가: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestBothProfileFailuresKeepSourceAndAreCounted` |
| B20 | `if at 95:3` | `if o == nil {` | 원문 참조 | — | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestBothProfileFailuresKeepSourceAndAreCounted` 외 7 |
| B21 | `if at 99:3` | `if failed {` | 원문 참조 | — | taken: `TestBothProfileFailuresKeepSourceAndAreCounted`, `TestOneProfileFailureKeepsOtherResult` |
| B22 | `else at 101:10` | `} else {` | 원문 참조 | — | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestCompareReportDistinguishesLabelsAndInvalidRows` 외 6 |
| B23 | `range at 105:2` | `for _, r := range c.Judgments {` | 원문 참조 | — | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestCompareReportDistinguishesLabelsAndInvalidRows` 외 6 |
| B24 | `if at 106:3` | `if validComparisonRow(r) {` | 원문 참조 | — | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestCompareReportDistinguishesLabelsAndInvalidRows` 외 6 |
| B25 | `range at 110:2` | `for _, r := range c.Gaps {` | 원문 참조 | — | taken: `TestBothProfileFailuresKeepSourceAndAreCounted`, `TestOneProfileFailureKeepsOtherResult` |
| B26 | `if at 111:3` | `if r.Stage == "judgment" {` | 원문 참조 | — | taken: `TestBothProfileFailuresKeepSourceAndAreCounted`, `TestOneProfileFailureKeepsOtherResult` |
| B27 | `range at 116:2` | `for _, o := range observations {` | 원문 참조 | — | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestBothProfileFailuresKeepSourceAndAreCounted` 외 7 |
| B28 | `if at 117:3` | `if o.failed["current"] && o.failed["initial"] {` | 원문 참조 | — | taken: `TestBothProfileFailuresKeepSourceAndAreCounted` |
| B29 | `else at 119:10` | `} else if (o.failed["current"] && o.successful["initial"]) \|\| (o.failed["initial"] && o.successful["current"]) {` | 원문 참조 | — | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestCompareReportDistinguishesLabelsAndInvalidRows` 외 6 |
| B30 | `if at 119:10` | `} else if (o.failed["current"] && o.successful["initial"]) \|\| (o.failed["initial"] && o.successful["current"]) {` | 원문 참조 | — | taken: `TestOneProfileFailureKeepsOtherResult` |
| B31 | `if at 127:2` | `if single {` | 원문 참조 | — | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestBothProfileFailuresKeepSourceAndAreCounted` 외 5 |
| B32 | `else at 129:9` | `} else {` | 원문 참조 | — | taken: `TestA232ProfileComparisonSplitsByStateRev`, `TestA232ProfileComparisonSplitsByInitialStateRev` |
| B33 | `range at 134:2` | `for _, k := range keys {` | 원문 참조 | — | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestBothProfileFailuresKeepSourceAndAreCounted` 외 7 |
| B34 | `if at 137:2` | `if single {` | 원문 참조 | — | taken: `TestCompareReportRejectsMismatchesAndDuplicates`, `TestBothProfileFailuresKeepSourceAndAreCounted` 외 5 |
| B35 | `else at 139:9` | `} else {` | 원문 참조 | return(L142) | taken: `TestA232ProfileComparisonSplitsByStateRev`, `TestA232ProfileComparisonSplitsByInitialStateRev` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `validComparisonRow` | 기계 열거(post-edit) | 원문 L33 참조 | AST L33 |
| `fmt.Sprintf` | 기계 열거(post-edit) | 원문 L37 참조 | AST L37 |
| `append` | 기계 열거(post-edit) | 원문 L44 참조 | AST L44 |
| `len` | 기계 열거(post-edit) | 원문 L52 참조 | AST L52 |
| `byRev.add` | 기계 열거(post-edit) | 원문 L60 참조 | AST L60 |
| `validStateDigest` | 기계 열거(post-edit) | 원문 L82 참조 | AST L82 |
| `add` | 기계 열거(post-edit) | 원문 L107 참조 | AST L107 |
| `sort.Strings` | 기계 열거(post-edit) | 원문 L124 참조 | AST L124 |
| `byRev.single` | 기계 열거(post-edit) | 원문 L126 참조 | AST L126 |
| `fmt.Fprintf` | 기계 열거(post-edit) | 원문 L128 참조 | AST L128 |
| `writeJ2Line` | 기계 열거(post-edit) | 원문 L138 참조 | AST L138 |
| `writePairedByStateRev` | 기계 열거(post-edit) | 원문 L140 참조 | AST L140 |
| `b.String` | 기계 열거(post-edit) | 원문 L142 참조 | AST L142 |

## State mutations and fallbacks

- 상태 변경은 위 분기 원문과 호출 표가 전부임(지역 맵 · 문자열 빌더만, 원장 · 파일 쓰기 0). 편집 전 판은 git 역사의 1.2 커밋.

## Safety conclusion

- Safe edit boundary: paired 누적과 그 출력 두 줄만. 짝 열쇠 · duplicate/unpaired 분기 · 행 계수 · 관측 실패 무편집.
- High-risk impact: no — 오프라인 측정 도구의 보고서 출력(주문 · 엔진 · internal/ 무관).
