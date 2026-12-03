# Branch Test Map: `TestA217MigrationV36ToV37AddsOnlyTheCompanionTable`

- Source: `internal/journal/a217_reapply_test.go` (620-660) — 편집 전 판(Go 소스 = base `bad2ba5f5` 와 같은 바이트). AST branches 8.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`, 편집 전 HEAD).
- a218 의 새 시험(design 「시험」 1~20)은 3.1 RED 에서 이 표에 더함.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 624:2` | `if _, err := old.db.Exec('INSERT INTO positions (id, account_ref, market, symbol, instance_seq, state, quantity, avg_price)` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(편집 전) | 해당 없음(시험 함수) |
| B2 | `if at 633:3` | `if err := j.db.QueryRow('SELECT sql FROM sqlite_master WHERE type='table' AND name=?', table).Scan(&sqlText); err != nil {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(편집 전) | 해당 없음(시험 함수) |
| B3 | `if at 639:2` | `if err := old.Close(); err != nil {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(편집 전) | 해당 없음(시험 함수) |
| B4 | `if at 644:2` | `if version, err := j.SchemaVersion(ctx); err != nil \|\| version != 37 \|\| SchemaVersion != 37 {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(편집 전) | 해당 없음(시험 함수) |
| B5 | `if at 647:2` | `if definition(j, "position_policy_events") != oldEvents \|\| definition(j, "position_policy_lifecycles") != oldLifecycles {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(편집 전) | 해당 없음(시험 함수) |
| B6 | `if at 651:2` | `if err := j.db.QueryRow('SELECT count(*) FROM position_policy_events').Scan(&events); err != nil \|\| events != 1 {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(편집 전) | 해당 없음(시험 함수) |
| B7 | `if at 654:2` | `if err := j.db.QueryRow('SELECT count(*) FROM position_policy_reapply_events').Scan(&reapply); err != nil \|\| reapply != 0 {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(편집 전) | 해당 없음(시험 함수) |
| B8 | `if at 657:2` | `if !strings.Contains(definition(j, "position_policy_reapply_events"), "REFERENCES position_policy_lifecycles") {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(편집 전) | 해당 없음(시험 함수) |
