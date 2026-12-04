# Function Logic Map: `TestA220OneRCrossingKeepsJudging`

- Source: `internal/app/engine/a220_same_stage_recovery_test.go` (131-157)
- Qualified: `TestA220OneRCrossingKeepsJudging`
- Revision: `current` — 편집 전 판(Go 소스 = base `412636f8d` 와 같은 바이트), `source_sha256` e7714bffaf64aaad…
- AST evidence: `ast.json` — AST branches 4 · returns 0 · calls 14
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** a220 시험 9: N2(71700 · 71800 · 72100 · 69000 · 69000)에서 격리 0 · 3 주기 sell x4 · 4 주기 빈 목록(C6 와 같은 한 주기 지연) · 5 주기 sell x10 · 발의 = 손절, 대조 C6(72100 · 69000 · 69000)에서 1 주기 sell x4 · 2 주기 빈 목록 · 3 주기 sell x10 — 토글 OFF · ON.

**a221 편집 예정(design · edit-surface).** design 11 · proposal: N2 c4 · C6 c2 의 「빈 목록(한 주기 지연)」 을 새 규칙(같은 주기 손절 sell x10)으로, N2 c5 · C6 c3 은 추가 제출 없음으로 재정의. 발의 확인(pending == BASELINE_BREACH_EXIT)의 주기 색인도 함께 옮김. 정확한 값은 3.3 GREEN 실측(후보 B: N2 c4 sell x10 — 증거 §5.1). 주석의 「한 주기 지연」 문장 갱신. a223 이 같은 파일의 다른 시험(TestA220ScaleInBreakEvenRise…)을 바꿈 — 같은 파일 · 다른 함수(edit-surface §6).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `a220Run` | 합성 RATCHET 10 주 · 진입 70000 · 초기 손절 68000 | 같은 파일 하네스 | — |

불변식: 시험 함수 — 생산 상태 · 외부 호출 없음(가짜 전송).

## Branches and early returns

Exact AST return positions: 

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `range at 133:2` | `for _, on := range []bool{false, true} {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B2 | `if at 140:3` | `if got := r.cycles[4].pending; got != "BASELINE_BREACH_EXIT" {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B3 | `range at 146:2` | `for _, on := range []bool{false, true} {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B4 | `if at 153:3` | `if got := c6.cycles[2].pending; got != "BASELINE_BREACH_EXIT" {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `fmt.Sprintf` | 기계 열거(pre-edit) | 원문 L134 참조 | AST L134 |
| `a220Run` | 기계 열거(pre-edit) | 원문 L135 참조 | AST L135 |
| `r.noQuarantine` | 기계 열거(pre-edit) | 원문 L136 참조 | AST L136 |
| `r.placedAt` | 기계 열거(pre-edit) | 원문 L137 참조 | AST L137 |
| `t.Fatalf` | 기계 열거(pre-edit) | 원문 L141 참조 | AST L141 |
| `c6.noQuarantine` | 기계 열거(pre-edit) | 원문 L149 참조 | AST L149 |
| `c6.placedAt` | 기계 열거(pre-edit) | 원문 L150 참조 | AST L150 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a221 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: placedAt 의 주기 · 기대 목록과 pending 확인 색인, 주석.
- High-risk impact: 간접(손절 시점 계약 고정 시험).
