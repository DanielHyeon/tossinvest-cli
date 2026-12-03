# Function Logic Map: `Context.Close`

- Source: `internal/app/engine/engine.go` (644-654)
- Qualified: `Context.Close`
- Revision: `current` — 편집 전 판(Go 소스 = base `bad2ba5f5` 와 같은 바이트), `source_sha256` e22abfbdb6d04749…
- AST evidence: `ast.json` — AST branches 2 · returns 3 · calls 1
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** 엔진 Context 의 종료: 저널 핸들을 떼어 내고(c.Journal = nil) 닫음.

**a218 편집 예정(design · edit-surface).** D5: 저널을 닫기 전에 눌림 기록 전용 핸들(토글 참일 때만 열림, Context 필드)을 닫고 nil 로 비우는 갈래 하나. 저널 닫기 갈래는 무편집.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `c` | nil 또는 NewContext 결과 | NewContext | B1 → nil 반환 |

불변식: 여러 번 불러도 안전(필드를 nil 로 비운 뒤 닫음), 저널 닫기 오류만 반환.

## Branches and early returns

Exact AST return positions: 646:3, 651:3, 653:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 645:2` | `if c == nil {` | 원문 참조(편집 전) | return(L646) | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B2 | `if at 650:2` | `if j != nil {` | 원문 참조(편집 전) | return(L651) | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `j.Close` | 기계 열거(pre-edit) | 원문 L651 참조 | AST L651 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a218 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: B1 뒤 · `j := c.Journal` 앞.
- High-risk impact: 간접(종료 순서 — 판정 경로 아님).
