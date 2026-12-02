# Function Logic Map: `TestSchemaTablesAndColumns`

- Source: `internal/journal/schema_test.go` (78-408)
- Qualified: `TestSchemaTablesAndColumns`
- Revision: `current` — 편집 후 판(a217 GREEN, HEAD `14e2308b3` + 작업 트리), `source_sha256` 9873d8ba553a3467…
- AST evidence: `ast.json` — AST branches 7 · returns 0 · calls 19
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.

**역할.** 저널의 모든 표 이름 · 주요 열을 고정하는 schema census 시험.

**a217 편집(반영 — design 근거).** 표 목록에 `position_policy_reapply_events` 한 줄.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| 새 저널 | 현재 SchemaVersion | openTestJournal | — |

불변식: 시험 함수.

## Branches and early returns

Exact AST return positions: 

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 176:2` | `if err != nil {` | 원문 참조(편집 후) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B2 | `for at 180:2` | `for rows.Next() {` | 원문 참조(편집 후) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B3 | `if at 182:3` | `if err := rows.Scan(&name); err != nil {` | 원문 참조(편집 후) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B4 | `if at 187:2` | `if err := rows.Err(); err != nil {` | 원문 참조(편집 후) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B5 | `if at 191:2` | `if strings.Join(gotTables, ",") != strings.Join(wantTables, ",") {` | 원문 참조(편집 후) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B6 | `range at 401:2` | `for table, want := range wantColumns {` | 원문 참조(편집 후) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B7 | `if at 404:3` | `if strings.Join(got, ",") != strings.Join(want, ",") {` | 원문 참조(편집 후) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `openTestJournal` | 기계 열거(post-edit) | 원문 L79 참조 | AST L79 |
| `context.Background` | 기계 열거(post-edit) | 원문 L80 참조 | AST L80 |
| `j.db.QueryContext` | 기계 열거(post-edit) | 원문 L174 참조 | AST L174 |
| `t.Fatal` | 기계 열거(post-edit) | 원문 L177 참조 | AST L177 |
| `rows.Next` | 기계 열거(post-edit) | 원문 L180 참조 | AST L180 |
| `rows.Scan` | 기계 열거(post-edit) | 원문 L182 참조 | AST L182 |
| `append` | 기계 열거(post-edit) | 원문 L185 참조 | AST L185 |
| `rows.Err` | 기계 열거(post-edit) | 원문 L187 참조 | AST L187 |
| `rows.Close` | 기계 열거(post-edit) | 원문 L190 참조 | AST L190 |
| `strings.Join` | 기계 열거(post-edit) | 원문 L191 참조 | AST L191 |
| `t.Fatalf` | 기계 열거(post-edit) | 원문 L192 참조 | AST L192 |
| `tableColumns` | 기계 열거(post-edit) | 원문 L402 참조 | AST L402 |
| `sort.Strings` | 기계 열거(post-edit) | 원문 L403 참조 | AST L403 |
| `t.Errorf` | 기계 열거(post-edit) | 원문 L405 참조 | AST L405 |

## State mutations and fallbacks

- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문 · 호출 표와 소스의 a217 한글 주석이 정본. 편집 전 판은 git 이력(커밋 43ecf88c3).

## Safety conclusion

- Safe edit boundary: 표 이름 목록.
- High-risk impact: no.
