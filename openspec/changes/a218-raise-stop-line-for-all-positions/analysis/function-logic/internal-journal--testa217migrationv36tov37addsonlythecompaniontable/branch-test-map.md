# Branch Test Map: `TestA217MigrationV36ToV37AddsOnlyTheCompanionTable`

- Source: `internal/journal/a217_reapply_test.go` (620-661) — 편집 후 판(a218 GREEN, HEAD `11c1df0c7` + 작업 트리). AST branches 8.
- RED observed: 그 분기를 타는 시험 중 `analysis/tdd/red.txt` 에 FAIL 로 적힌 a218 시험이 있으면 그 이름, 없으면 기존 동작(RED 대상 아님). GREEN 은 편집 후 커버리지 실측(`analysis/harness/btm-coverage-post.json` · `.log`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 624:2` | `if _, err := old.db.Exec('INSERT INTO positions (id, account_ref, market, symbol, instance_seq, state, quantity, avg_price)` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 함수) | 해당 없음(시험 함수) |
| B2 | `if at 633:3` | `if err := j.db.QueryRow('SELECT sql FROM sqlite_master WHERE type='table' AND name=?', table).Scan(&sqlText); err != nil {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 함수) | 해당 없음(시험 함수) |
| B3 | `if at 639:2` | `if err := old.Close(); err != nil {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 함수) | 해당 없음(시험 함수) |
| B4 | `if at 645:2` | `if version, err := j.SchemaVersion(ctx); err != nil \|\| version != 37 {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 함수) | 해당 없음(시험 함수) |
| B5 | `if at 648:2` | `if definition(j, "position_policy_events") != oldEvents \|\| definition(j, "position_policy_lifecycles") != oldLifecycles {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 함수) | 해당 없음(시험 함수) |
| B6 | `if at 652:2` | `if err := j.db.QueryRow('SELECT count(*) FROM position_policy_events').Scan(&events); err != nil \|\| events != 1 {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 함수) | 해당 없음(시험 함수) |
| B7 | `if at 655:2` | `if err := j.db.QueryRow('SELECT count(*) FROM position_policy_reapply_events').Scan(&reapply); err != nil \|\| reapply != 0 {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 함수) | 해당 없음(시험 함수) |
| B8 | `if at 658:2` | `if !strings.Contains(definition(j, "position_policy_reapply_events"), "REFERENCES position_policy_lifecycles") {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 함수) | 해당 없음(시험 함수) |
