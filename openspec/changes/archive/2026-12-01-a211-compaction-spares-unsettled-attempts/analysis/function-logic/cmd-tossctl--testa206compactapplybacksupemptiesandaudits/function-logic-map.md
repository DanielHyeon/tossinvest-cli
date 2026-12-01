# Function Logic Map: `TestA206CompactApplyBacksUpEmptiesAndAudits`

- Source: `cmd/tossctl/a206_exit_evidence_compact_test.go` (178-209, 편집 뒤 — base 178-208)
- Qualified function: `TestA206CompactApplyBacksUpEmptiesAndAudits` (시험 함수)
- Revision: `current` (편집 뒤, `source_sha256` daeba47cf0f392e0…; base 파일 996ee4503ce91524…)
- AST evidence: `ast.json` — AST branches 7, 반환 0
- Risk scan: `risk-pattern-report.md`
- 편집(design D4): audit 단언을 `len(entries) != 1` · `entries[0]` 에서 `len(entries) != 2` · `entries[1]`(끝 줄)로, 실패 문구와 근거 주석 한 줄.
  시작 줄 모양 전체는 `TestA211ApplyWritesAStartAndAnEndAuditLine` 이 봄.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| 임시 디렉터리의 시드 저널 | 닫힌 포지션 하나 · 증거 행 하나(`a206SeedJournal`) | 시험 픽스처 | `t.Fatal` |
| audit 줄 | 2(시작 · 끝) | a211 D3 | `t.Fatalf` |

## Branches and early returns

| Branch | Condition | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|
| B1 | `if at 182:2` 적용 오류 | `t.Fatalf` | — | 이 시험 자체 |
| B2 | `if at 185:2` 출력에 `emptied=1` 없음 | `t.Fatalf` | — | 이 시험 |
| B3 | `if at 189:2` 백업 수 ≠ 1 | `t.Fatalf` | — | 이 시험 |
| B4 | `if at 193:2` audit.Open 오류 | `t.Fatal` | — | 이 시험 |
| B5 | `if at 197:2` Entries 오류 | `t.Fatal` | — | 이 시험 |
| B6 | `if at 201:2` audit 줄 수 ≠ 2 또는 끝 줄(action · 운영자 · 승인 · 백업) 불일치 | `t.Fatalf` | — | 이 시험(base 판 단언을 a211 코드에 돌리면 FAIL 관측: 「audit = [시작 줄, 끝 줄] … want one compaction line」, 2026-12-01) |
| B7 | `if at 206:2` 두 번째 적용이 0 행이 아님 | `t.Fatalf` | — | 이 시험 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `a206SeedJournal` · `a206Run` | 시드 · 명령 실행(생산 deps + 가짜 시계) | 시험 헬퍼 | AST 180 · 181 · 206 |
| `audit.Open` · `log.Entries` | audit 줄 읽기 | 오류 = `t.Fatal` | AST 192 · 196 |

## State mutations and fallbacks

- 임시 디렉터리만(시험).

## Safety conclusion

- Safe edit boundary: 단언의 줄 수 · 색인만 바뀜 — 적용 · 백업 · 두 번째 실행 0 행 단언은 그대로.
- High-risk impact: no(시험). 생산 audit 계약 변경(D3)을 반영.
