# Function Logic Map: `TestSchemaTablesAndColumns`

- Source: `internal/journal/schema_test.go` (78-406)
- Qualified: `TestSchemaTablesAndColumns`
- Revision: `current` — 편집 전 판(Go 소스 = base `dace86eac` 와 같은 바이트), `source_sha256` c02f8d21546ec7c1…
- AST evidence: `ast.json` — AST branches 7 · returns 0 · calls 19
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** 저널의 모든 표 이름 · 주요 열을 고정하는 schema census 시험.

**a217 편집 예정(design).** M4 (c): 표 목록에 `position_policy_reapply_events` 추가.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| 새 저널 | 현재 SchemaVersion | openTestJournal | — |

불변식: 시험 함수.

## Branches and early returns

Exact AST return positions: 

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 174:2` | `if err != nil {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B2 | `for at 178:2` | `for rows.Next() {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B3 | `if at 180:3` | `if err := rows.Scan(&name); err != nil {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B4 | `if at 185:2` | `if err := rows.Err(); err != nil {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B5 | `if at 189:2` | `if strings.Join(gotTables, ",") != strings.Join(wantTables, ",") {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B6 | `range at 399:2` | `for table, want := range wantColumns {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B7 | `if at 402:3` | `if strings.Join(got, ",") != strings.Join(want, ",") {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `openTestJournal` | 기계 열거(pre-edit) | 원문 L79 참조 | AST L79 |
| `context.Background` | 기계 열거(pre-edit) | 원문 L80 참조 | AST L80 |
| `j.db.QueryContext` | 기계 열거(pre-edit) | 원문 L172 참조 | AST L172 |
| `t.Fatal` | 기계 열거(pre-edit) | 원문 L175 참조 | AST L175 |
| `rows.Next` | 기계 열거(pre-edit) | 원문 L178 참조 | AST L178 |
| `rows.Scan` | 기계 열거(pre-edit) | 원문 L180 참조 | AST L180 |
| `append` | 기계 열거(pre-edit) | 원문 L183 참조 | AST L183 |
| `rows.Err` | 기계 열거(pre-edit) | 원문 L185 참조 | AST L185 |
| `rows.Close` | 기계 열거(pre-edit) | 원문 L188 참조 | AST L188 |
| `strings.Join` | 기계 열거(pre-edit) | 원문 L189 참조 | AST L189 |
| `t.Fatalf` | 기계 열거(pre-edit) | 원문 L190 참조 | AST L190 |
| `tableColumns` | 기계 열거(pre-edit) | 원문 L400 참조 | AST L400 |
| `sort.Strings` | 기계 열거(pre-edit) | 원문 L401 참조 | AST L401 |
| `t.Errorf` | 기계 열거(pre-edit) | 원문 L403 참조 | AST L403 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a217 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: 표 이름 목록.
- High-risk impact: no.
