# Branch Test Map: `TestSchemaTablesAndColumns`

- Source: `internal/journal/schema_test.go` (78-410) — 편집 후 판(a218 GREEN, HEAD `11c1df0c7` + 작업 트리). AST branches 7.
- RED observed: 그 분기를 타는 시험 중 `analysis/tdd/red.txt` 에 FAIL 로 적힌 a218 시험이 있으면 그 이름, 없으면 기존 동작(RED 대상 아님). GREEN 은 편집 후 커버리지 실측(`analysis/harness/btm-coverage-post.json` · `.log`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 178:2` | `if err != nil {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 함수) | 해당 없음(시험 함수) |
| B2 | `for at 182:2` | `for rows.Next() {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 함수) | 해당 없음(시험 함수) |
| B3 | `if at 184:3` | `if err := rows.Scan(&name); err != nil {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 함수) | 해당 없음(시험 함수) |
| B4 | `if at 189:2` | `if err := rows.Err(); err != nil {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 함수) | 해당 없음(시험 함수) |
| B5 | `if at 193:2` | `if strings.Join(gotTables, ",") != strings.Join(wantTables, ",") {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 함수) | 해당 없음(시험 함수) |
| B6 | `range at 403:2` | `for table, want := range wantColumns {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 함수) | 해당 없음(시험 함수) |
| B7 | `if at 406:3` | `if strings.Join(got, ",") != strings.Join(want, ",") {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 함수) | 해당 없음(시험 함수) |
