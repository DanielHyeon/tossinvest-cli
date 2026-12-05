# Function Logic Map: `a225OpsQueries`

- Source: `internal/app/engine/a225_evidence_probe_test.go` (246-272)
- Qualified: `a225OpsQueries`
- Revision: `current` — 편집 전 판(대상 파일 = base `c7fec3694` 와 같은 바이트), `source_sha256` 33d53d6bdc598999…
- AST evidence: `ast.json` — AST branches 5 · returns 1 · calls 16
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-pre.json`(분기별 커버리지 실측, `harness/btm_coverage.py pre`). 손으로 고른 대응 0.

**역할.** a225 증거 시험 `TestA225EvidenceOpsQueries`(호출 자리 L307 하나 — rg)의 헬퍼: a225 change 의 `analysis/ops-queries.sql` 을 읽어 「-- Qn:」 머리 단위로 나눔. 편집 전에는 활성 change 경로 하나만 읽어, a225 archive(`8c7b20451`)가 파일을 `openspec/changes/archive/2026-12-05-a225-…/` 로 옮긴 뒤 base `c7fec3694` 에서 「no such file or directory」 로 FAIL(a225 게이트는 archive 전에 돌아 못 봄).

**a226 편집 예정(design).** Manager 결정: 읽기 앞에 활성 경로 · archive glob(`openspec/changes/archive/*-a225-…/analysis/ops-queries.sql`) 두 패턴으로 찾고 일치가 정확히 하나가 아니면 `t.Fatalf`(선례 `internal/journal/a087_exit_slippage_query_test.go:22`). 나누기 루프 무편집.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| ops-queries.sql 위치 | 활성 change 또는 archive 아래 정확히 하나 | openspec/changes(작업 트리, 시험 cwd = 패키지 디렉터리) | 0 · 2 이상이면 t.Fatalf(post) |

불변식: 생산 코드 무관(시험 헬퍼). 나눈 질의 · 라벨은 파일 내용이 같으면 편집 전과 같음.

## Branches and early returns

Exact AST return positions: 271:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 250:2` | `if err != nil {` | 원문 참조 | — | 호출 시험: `TestA225EvidenceOpsQueries`(호출 자리 L307 — rg; 시험 파일은 커버리지 계측 밖이라 분기별 커버리지 없음) |
| B2 | `range at 255:2` | `for _, line := range strings.Split(string(raw), "\n") {` | 원문 참조 | — | 호출 시험: `TestA225EvidenceOpsQueries`(호출 자리 L307 — rg; 시험 파일은 커버리지 계측 밖이라 분기별 커버리지 없음) |
| B3 | `if at 257:3` | `if strings.HasPrefix(trimmed, "-- Q") {` | 원문 참조 | — | 호출 시험: `TestA225EvidenceOpsQueries`(호출 자리 L307 — rg; 시험 파일은 커버리지 계측 밖이라 분기별 커버리지 없음) |
| B4 | `if at 261:3` | `if strings.HasPrefix(trimmed, "--") \|\| trimmed == "" \|\| label == "" {` | 원문 참조 | — | 호출 시험: `TestA225EvidenceOpsQueries`(호출 자리 L307 — rg; 시험 파일은 커버리지 계측 밖이라 분기별 커버리지 없음) |
| B5 | `if at 265:3` | `if strings.HasSuffix(trimmed, ";") {` | 원문 참조 | return(L271) | 호출 시험: `TestA225EvidenceOpsQueries`(호출 자리 L307 — rg; 시험 파일은 커버리지 계측 밖이라 분기별 커버리지 없음) |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `t.Helper` | 기계 열거(pre-edit) | 원문 L247 참조 | AST L247 |
| `os.ReadFile` | 기계 열거(pre-edit) | 원문 L248 참조 | AST L248 |
| `filepath.Join` | 기계 열거(pre-edit) | 원문 L248 참조 | AST L248 |
| `t.Fatalf` | 기계 열거(pre-edit) | 원문 L251 참조 | AST L251 |
| `strings.Split` | 기계 열거(pre-edit) | 원문 L255 참조 | AST L255 |
| `string` | 기계 열거(pre-edit) | 원문 L255 참조 | AST L255 |
| `strings.TrimSpace` | 기계 열거(pre-edit) | 원문 L256 참조 | AST L256 |
| `strings.HasPrefix` | 기계 열거(pre-edit) | 원문 L257 참조 | AST L257 |
| `strings.TrimSuffix` | 기계 열거(pre-edit) | 원문 L258 참조 | AST L258 |
| `strings.Fields` | 기계 열거(pre-edit) | 원문 L258 참조 | AST L258 |
| `strings.TrimPrefix` | 기계 열거(pre-edit) | 원문 L258 참조 | AST L258 |
| `append` | 기계 열거(pre-edit) | 원문 L264 참조 | AST L264 |
| `strings.HasSuffix` | 기계 열거(pre-edit) | 원문 L265 참조 | AST L265 |
| `strings.Join` | 기계 열거(pre-edit) | 원문 L267 참조 | AST L267 |

## State mutations and fallbacks

- 상태 변경은 위 분기 원문과 호출 표가 전부임. a226 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: 파일을 찾는 앞부분만. 나누기 분기 무편집.
- High-risk impact: 없음(시험 헬퍼 — gate ⑤ 대상이라 번들).
