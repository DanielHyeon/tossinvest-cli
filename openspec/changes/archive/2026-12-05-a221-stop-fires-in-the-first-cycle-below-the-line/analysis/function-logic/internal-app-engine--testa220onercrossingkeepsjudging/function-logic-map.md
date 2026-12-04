# Function Logic Map: `TestA220OneRCrossingKeepsJudging`

- Source: `internal/app/engine/a220_same_stage_recovery_test.go` (133-159)
- Qualified: `TestA220OneRCrossingKeepsJudging`
- Revision: `current` — 편집 뒤 판(a221 3.3 작업 트리 — GREEN ed3696411 + 계약 시험 갱신), `source_sha256` 35f0de09c3e703d1…
- AST evidence: `ast.json` — AST branches 4 · returns 0 · calls 14
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** a220 시험 9: N2(71700 · 71800 · 72100 · 69000 · 69000)에서 격리 0 · 3 주기 sell x4 · 4 주기 빈 목록(C6 와 같은 한 주기 지연) · 5 주기 sell x10 · 발의 = 손절, 대조 C6(72100 · 69000 · 69000)에서 1 주기 sell x4 · 2 주기 빈 목록 · 3 주기 sell x10 — 토글 OFF · ON.

**a221 편집(실제 — GREEN · 3.3 diff).** design 11: N2 4 주기 빈 목록 → sell x10, 5 주기 sell x10 → 빈 목록, 발의 확인 색인 cycles[4] → cycles[3]; C6 2 주기 빈 목록 → sell x10, 3 주기 → 빈 목록, cycles[2] → cycles[1]. 주석 · 실패 문구의 「두 번째 69000」 → 「첫 69000」.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `a220Run` | 합성 RATCHET 10 주 · 진입 70000 · 초기 손절 68000 | 같은 파일 하네스 | — |

불변식: 시험 함수 — 생산 상태 · 외부 호출 없음(가짜 전송).

## Branches and early returns

Exact AST return positions: 

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `range at 135:2` | `for _, on := range []bool{false, true} {` | 원문 참조 | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B2 | `if at 142:3` | `if got := r.cycles[3].pending; got != "BASELINE_BREACH_EXIT" {` | 원문 참조 | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B3 | `range at 148:2` | `for _, on := range []bool{false, true} {` | 원문 참조 | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B4 | `if at 155:3` | `if got := c6.cycles[1].pending; got != "BASELINE_BREACH_EXIT" {` | 원문 참조 | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `fmt.Sprintf` | 기계 열거(post-edit) | 원문 L136 참조 | AST L136 |
| `a220Run` | 기계 열거(post-edit) | 원문 L137 참조 | AST L137 |
| `r.noQuarantine` | 기계 열거(post-edit) | 원문 L138 참조 | AST L138 |
| `r.placedAt` | 기계 열거(post-edit) | 원문 L139 참조 | AST L139 |
| `t.Fatalf` | 기계 열거(post-edit) | 원문 L143 참조 | AST L143 |
| `c6.noQuarantine` | 기계 열거(post-edit) | 원문 L151 참조 | AST L151 |
| `c6.placedAt` | 기계 열거(post-edit) | 원문 L152 참조 | AST L152 |

## State mutations and fallbacks

- 이 번들은 편집 뒤 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a221 이 더한 것은 위 「a221 편집(실제)」 문단.

## Safety conclusion

- Safe edit boundary: placedAt 의 주기 · 기대 목록과 pending 확인 색인, 주석.
- High-risk impact: 간접(손절 시점 계약 고정 시험).
