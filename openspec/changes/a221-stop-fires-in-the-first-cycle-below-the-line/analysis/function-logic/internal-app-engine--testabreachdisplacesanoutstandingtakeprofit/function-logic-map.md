# Function Logic Map: `TestABreachDisplacesAnOutstandingTakeProfit`

- Source: `internal/app/engine/exitloop_test.go` (842-874)
- Qualified: `TestABreachDisplacesAnOutstandingTakeProfit`
- Revision: `current` — 편집 전 판(Go 소스 = base `412636f8d` 와 같은 바이트), `source_sha256` f09993a5df74088e…
- AST evidence: `ast.json` — AST branches 7 · returns 0 · calls 21
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** §0-3 계약 시험: 부분익절 무장 · 제출(72000) → 보호선 아래(68500) 주기에 익절 취소가 나가고(B2 L853), 그 주기 places 1(B3 L858 — 지금 계약: 취소 주기 손절 없음, 가짜 제출자는 취소와 함께 종결 스냅숏 기록), 다음 주기 places 2(B5) · 발의 = 손절(B6) · intent 일치(B7).

**a221 편집 예정(design · edit-surface).** design 11 · proposal: B3(L858) 「취소 주기 places == 1」 → 새 규칙(같은 주기 종결 증거 → 같은 주기 재판정 손절)으로 취소 주기 places 2 · 다음 주기 추가 제출 없음으로 재정의. 정확한 새 기대값은 3.3 에서 GREEN 실측으로 정함(후보 B 실측: 취소 주기 places 2 — 증거 §5.1). 주석 L855-856 의 a094 D−4.3 문장도 갱신. B1 · B2 · B6 · B7 의 의미 무편집.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `newExitHarness` | 실제 저널 · 가짜 시세 · 가짜 제출(취소 시 종결 스냅숏 동시 기록) | exitloop_test.go 하네스 | — |

불변식: 시험 함수 — 생산 상태 · 외부 호출 없음(가짜 전송).

## Branches and early returns

Exact AST return positions: 

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 850:2` | `if cycle.Err != nil {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B2 | `if at 853:2` | `if len(h.submit.cancels) == 0 {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B3 | `if at 858:2` | `if len(h.submit.places) != 1 {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B4 | `if at 861:2` | `if cycle := h.observe(); cycle.Err != nil {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B5 | `if at 864:2` | `if len(h.submit.places) != 2 {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B6 | `if at 868:2` | `if state.PendingAction != string(exitpolicy.ActionBaselineBreach) {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B7 | `if at 871:2` | `if state.PendingIntentID != h.submit.places[1].IntentID {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `newExitHarness` | 기계 열거(pre-edit) | 원문 L843 참조 | AST L843 |
| `h.entry` | 기계 열거(pre-edit) | 원문 L844 참조 | AST L844 |
| `h.quote` | 기계 열거(pre-edit) | 원문 L845 참조 | AST L845 |
| `h.observe` | 기계 열거(pre-edit) | 원문 L846 참조 | AST L846 |
| `t.Fatalf` | 기계 열거(pre-edit) | 원문 L851 참조 | AST L851 |
| `len` | 기계 열거(pre-edit) | 원문 L853 참조 | AST L853 |
| `t.Fatal` | 기계 열거(pre-edit) | 원문 L854 참조 | AST L854 |
| `h.state` | 기계 열거(pre-edit) | 원문 L867 참조 | AST L867 |
| `string` | 기계 열거(pre-edit) | 원문 L868 참조 | AST L868 |
| `t.Errorf` | 기계 열거(pre-edit) | 원문 L869 참조 | AST L869 |
| `t.Error` | 기계 열거(pre-edit) | 원문 L872 참조 | AST L872 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a221 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: B3 · B5 의 기대 수와 주석.
- High-risk impact: 간접(손절 즉시성 계약 고정 시험).
