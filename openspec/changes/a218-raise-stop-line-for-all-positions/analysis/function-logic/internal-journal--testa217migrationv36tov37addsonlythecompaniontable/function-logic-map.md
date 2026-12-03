# Function Logic Map: `TestA217MigrationV36ToV37AddsOnlyTheCompanionTable`

- Source: `internal/journal/a217_reapply_test.go` (620-660)
- Qualified: `TestA217MigrationV36ToV37AddsOnlyTheCompanionTable`
- Revision: `current` — 편집 전 판(Go 소스 = base `bad2ba5f5` 와 같은 바이트), `source_sha256` 4551217c37ce9bc2…
- AST evidence: `ast.json` — AST branches 8 · returns 1 · calls 29
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** v36 → v37 마이그레이션이 동반 표만 더하고 기존 표 정의 · 행을 보존함을 고정. L644 가 상수 `SchemaVersion != 37` 도 단언함.

**a218 편집 예정(design · edit-surface).** D5(v38): L644 의 상수 단언 `SchemaVersion != 37` 이 v38 에서 깨짐 → 그 항을 빼거나 `openJournalAtSchema(…, 37)` 의 버전 단언만 남김(마이그레이션 의미 무변).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| v36 저널 | openJournalAtSchema(36) | 시험 픽스처 | — |

불변식: 시험 함수.

## Branches and early returns

Exact AST return positions: 636:3

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 624:2` | `if _, err := old.db.Exec('INSERT INTO positions (id, account_ref, market, symbol, instance_seq, state, quantity, avg_price)` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B2 | `if at 633:3` | `if err := j.db.QueryRow('SELECT sql FROM sqlite_master WHERE type='table' AND name=?', table).Scan(&sqlText); err != nil {` | 원문 참조(편집 전) | return(L636) | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B3 | `if at 639:2` | `if err := old.Close(); err != nil {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B4 | `if at 644:2` | `if version, err := j.SchemaVersion(ctx); err != nil \|\| version != 37 \|\| SchemaVersion != 37 {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B5 | `if at 647:2` | `if definition(j, "position_policy_events") != oldEvents \|\| definition(j, "position_policy_lifecycles") != oldLifecycles {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B6 | `if at 651:2` | `if err := j.db.QueryRow('SELECT count(*) FROM position_policy_events').Scan(&events); err != nil \|\| events != 1 {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B7 | `if at 654:2` | `if err := j.db.QueryRow('SELECT count(*) FROM position_policy_reapply_events').Scan(&reapply); err != nil \|\| reapply != 0 {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B8 | `if at 657:2` | `if !strings.Contains(definition(j, "position_policy_reapply_events"), "REFERENCES position_policy_lifecycles") {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `context.Background` | 기계 열거(pre-edit) | 원문 L621 참조 | AST L621 |
| `filepath.Join` | 기계 열거(pre-edit) | 원문 L622 참조 | AST L622 |
| `t.TempDir` | 기계 열거(pre-edit) | 원문 L622 참조 | AST L622 |
| `openJournalAtSchema` | 기계 열거(pre-edit) | 원문 L623 참조 | AST L623 |
| `old.db.Exec` | 기계 열거(pre-edit) | 원문 L624 참조 | AST L624 |
| `t.Fatal` | 기계 열거(pre-edit) | 원문 L629 참조 | AST L629 |
| `Scan` | 기계 열거(pre-edit) | 원문 L633 참조 | AST L633 |
| `j.db.QueryRow` | 기계 열거(pre-edit) | 원문 L633 참조 | AST L633 |
| `t.Fatalf` | 기계 열거(pre-edit) | 원문 L634 참조 | AST L634 |
| `definition` | 기계 열거(pre-edit) | 원문 L638 참조 | AST L638 |
| `old.Close` | 기계 열거(pre-edit) | 원문 L639 참조 | AST L639 |
| `j.Close` | 기계 열거(pre-edit) | 원문 L643 참조 | AST L643 |
| `j.SchemaVersion` | 기계 열거(pre-edit) | 원문 L644 참조 | AST L644 |
| `strings.Contains` | 기계 열거(pre-edit) | 원문 L657 참조 | AST L657 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a218 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: L644 상수 단언 한 항.
- High-risk impact: no.
