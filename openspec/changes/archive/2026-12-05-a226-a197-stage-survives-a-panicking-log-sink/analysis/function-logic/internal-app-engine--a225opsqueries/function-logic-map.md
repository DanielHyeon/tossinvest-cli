# Function Logic Map: `a225OpsQueries`

- Source: `internal/app/engine/a225_evidence_probe_test.go` (246-288)
- Qualified: `a225OpsQueries`
- Revision: `current` — 편집 후 판(a226 3.1 RED · 3.2 GREEN — freeze `5d8cf023d` 기준), `source_sha256` 3e11e9080205e901…
- AST evidence: `ast.json` — AST branches 8 · returns 1 · calls 22
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-post.json`(분기별 커버리지 실측, `harness/btm_coverage.py post`). 손으로 고른 대응 0.

**역할.** a225 증거 시험 `TestA225EvidenceOpsQueries`(호출 자리 L307 하나 — rg)의 헬퍼: a225 change 의 `analysis/ops-queries.sql` 을 읽어 「-- Qn:」 머리 단위로 나눔. 편집 전에는 활성 change 경로 하나만 읽어, a225 archive(`8c7b20451`)가 파일을 `openspec/changes/archive/2026-12-05-a225-…/` 로 옮긴 뒤 base `c7fec3694` 에서 「no such file or directory」 로 FAIL(a225 게이트는 archive 전에 돌아 못 봄).

**a226 편집 결과(3.1 · 3.2).** 3.x(Manager 추가): 읽기 앞에 두 패턴 glob 루프 + 「일치 정확히 하나」 검사(0 · 2 이상이면 t.Fatalf) — a087 선례와 같은 모양. 나누기 루프 무편집.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| ops-queries.sql 위치 | 활성 change 또는 archive 아래 정확히 하나 | openspec/changes(작업 트리, 시험 cwd = 패키지 디렉터리) | 0 · 2 이상이면 t.Fatalf(post) |

불변식: 생산 코드 무관(시험 헬퍼). 나눈 질의 · 라벨은 파일 내용이 같으면 편집 전과 같음.

## Branches and early returns

Exact AST return positions: 287:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `range at 252:2` | `for _, pattern := range []string{` | 원문 참조 | — | 호출 시험: `TestA225EvidenceOpsQueries`(호출 자리 base L307 · 편집 뒤 L323 — rg; 시험 파일은 커버리지 계측 밖이라 분기별 커버리지 없음) |
| B2 | `if at 257:3` | `if err != nil {` | 원문 참조 | — | 호출 시험: `TestA225EvidenceOpsQueries`(호출 자리 base L307 · 편집 뒤 L323 — rg; 시험 파일은 커버리지 계측 밖이라 분기별 커버리지 없음) |
| B3 | `if at 262:2` | `if len(found) != 1 {` | 원문 참조 | — | 호출 시험: `TestA225EvidenceOpsQueries`(호출 자리 base L307 · 편집 뒤 L323 — rg; 시험 파일은 커버리지 계측 밖이라 분기별 커버리지 없음) |
| B4 | `if at 266:2` | `if err != nil {` | 원문 참조 | — | 호출 시험: `TestA225EvidenceOpsQueries`(호출 자리 base L307 · 편집 뒤 L323 — rg; 시험 파일은 커버리지 계측 밖이라 분기별 커버리지 없음) |
| B5 | `range at 271:2` | `for _, line := range strings.Split(string(raw), "\n") {` | 원문 참조 | — | 호출 시험: `TestA225EvidenceOpsQueries`(호출 자리 base L307 · 편집 뒤 L323 — rg; 시험 파일은 커버리지 계측 밖이라 분기별 커버리지 없음) |
| B6 | `if at 273:3` | `if strings.HasPrefix(trimmed, "-- Q") {` | 원문 참조 | — | 호출 시험: `TestA225EvidenceOpsQueries`(호출 자리 base L307 · 편집 뒤 L323 — rg; 시험 파일은 커버리지 계측 밖이라 분기별 커버리지 없음) |
| B7 | `if at 277:3` | `if strings.HasPrefix(trimmed, "--") \|\| trimmed == "" \|\| label == "" {` | 원문 참조 | — | 호출 시험: `TestA225EvidenceOpsQueries`(호출 자리 base L307 · 편집 뒤 L323 — rg; 시험 파일은 커버리지 계측 밖이라 분기별 커버리지 없음) |
| B8 | `if at 281:3` | `if strings.HasSuffix(trimmed, ";") {` | 원문 참조 | return(L287) | 호출 시험: `TestA225EvidenceOpsQueries`(호출 자리 base L307 · 편집 뒤 L323 — rg; 시험 파일은 커버리지 계측 밖이라 분기별 커버리지 없음) |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `t.Helper` | 기계 열거(post-edit) | 원문 L247 참조 | AST L247 |
| `filepath.Join` | 기계 열거(post-edit) | 원문 L253 참조 | AST L253 |
| `filepath.Glob` | 기계 열거(post-edit) | 원문 L256 참조 | AST L256 |
| `t.Fatal` | 기계 열거(post-edit) | 원문 L258 참조 | AST L258 |
| `append` | 기계 열거(post-edit) | 원문 L260 참조 | AST L260 |
| `len` | 기계 열거(post-edit) | 원문 L262 참조 | AST L262 |
| `t.Fatalf` | 기계 열거(post-edit) | 원문 L263 참조 | AST L263 |
| `os.ReadFile` | 기계 열거(post-edit) | 원문 L265 참조 | AST L265 |
| `strings.Split` | 기계 열거(post-edit) | 원문 L271 참조 | AST L271 |
| `string` | 기계 열거(post-edit) | 원문 L271 참조 | AST L271 |
| `strings.TrimSpace` | 기계 열거(post-edit) | 원문 L272 참조 | AST L272 |
| `strings.HasPrefix` | 기계 열거(post-edit) | 원문 L273 참조 | AST L273 |
| `strings.TrimSuffix` | 기계 열거(post-edit) | 원문 L274 참조 | AST L274 |
| `strings.Fields` | 기계 열거(post-edit) | 원문 L274 참조 | AST L274 |
| `strings.TrimPrefix` | 기계 열거(post-edit) | 원문 L274 참조 | AST L274 |
| `strings.HasSuffix` | 기계 열거(post-edit) | 원문 L281 참조 | AST L281 |
| `strings.Join` | 기계 열거(post-edit) | 원문 L283 참조 | AST L283 |

## State mutations and fallbacks

- 상태 변경은 위 분기 원문과 호출 표가 전부임. 편집 전 판은 git 역사의 1.4 커밋.

## Safety conclusion

- Safe edit boundary: 파일을 찾는 앞부분만. 나누기 분기 무편집.
- High-risk impact: 없음(시험 헬퍼 — gate ⑤ 대상이라 번들).
