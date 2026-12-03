# Branch Test Map: `TestSchemaTablesAndColumns`

- Source: `internal/journal/schema_test.go` (78-408) — 편집 후 판(a217 GREEN, HEAD `2608df408` + 작업 트리). AST branches 7.
- RED observed: 그 분기를 타는 시험 중 `analysis/tdd/red.txt` · `red-r1.txt`(구현 리뷰 r1 처분) 에 FAIL 로 적힌 a217 시험이 있으면 그 이름, 없으면 기존 동작(RED 대상 아님). GREEN 은 편집 후 커버리지 실측(`analysis/harness/btm-coverage-post.json` · `.log`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 176:2` | `if err != nil {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 함수) | 해당 없음(시험 함수) |
| B2 | `for at 180:2` | `for rows.Next() {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 함수) | 해당 없음(시험 함수) |
| B3 | `if at 182:3` | `if err := rows.Scan(&name); err != nil {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 함수) | 해당 없음(시험 함수) |
| B4 | `if at 187:2` | `if err := rows.Err(); err != nil {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 함수) | 해당 없음(시험 함수) |
| B5 | `if at 191:2` | `if strings.Join(gotTables, ",") != strings.Join(wantTables, ",") {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 함수) | 해당 없음(시험 함수) |
| B6 | `range at 401:2` | `for table, want := range wantColumns {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 함수) | 해당 없음(시험 함수) |
| B7 | `if at 404:3` | `if strings.Join(got, ",") != strings.Join(want, ",") {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 함수) | 해당 없음(시험 함수) |
