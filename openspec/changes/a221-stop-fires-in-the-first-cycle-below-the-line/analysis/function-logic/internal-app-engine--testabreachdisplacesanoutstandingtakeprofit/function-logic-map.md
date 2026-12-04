# Function Logic Map: `TestABreachDisplacesAnOutstandingTakeProfit`

- Source: `internal/app/engine/exitloop_test.go` (842-875)
- Qualified: `TestABreachDisplacesAnOutstandingTakeProfit`
- Revision: `current` — 편집 뒤 판(a221 3.3 작업 트리 — GREEN ed3696411 + 계약 시험 갱신), `source_sha256` 23fbe1b8296473aa…
- AST evidence: `ast.json` — AST branches 7 · returns 0 · calls 21
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** §0-3 계약 시험: 부분익절 무장 · 제출(72000) → 보호선 아래(68500) 주기에 익절 취소가 나가고(B2 L853), 그 주기 places 1(B3 L858 — 지금 계약: 취소 주기 손절 없음, 가짜 제출자는 취소와 함께 종결 스냅숏 기록), 다음 주기 places 2(B5) · 발의 = 손절(B6) · intent 일치(B7).

**a221 편집(실제 — GREEN · 3.3 diff).** design 11: 취소 주기 places 1 → 2(같은 주기 손절), 다음 주기는 places 2 그대로(두 번째 손절 없음). 주석의 a094 D−4.3 문장에 a221 갱신 이유 한 가지를 더함.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `newExitHarness` | 실제 저널 · 가짜 시세 · 가짜 제출(취소 시 종결 스냅숏 동시 기록) | exitloop_test.go 하네스 | — |

불변식: 시험 함수 — 생산 상태 · 외부 호출 없음(가짜 전송).

## Branches and early returns

Exact AST return positions: 

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 850:2` | `if cycle.Err != nil {` | 원문 참조 | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B2 | `if at 853:2` | `if len(h.submit.cancels) == 0 {` | 원문 참조 | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B3 | `if at 859:2` | `if len(h.submit.places) != 2 {` | 원문 참조 | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B4 | `if at 862:2` | `if cycle := h.observe(); cycle.Err != nil {` | 원문 참조 | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B5 | `if at 865:2` | `if len(h.submit.places) != 2 {` | 원문 참조 | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B6 | `if at 869:2` | `if state.PendingAction != string(exitpolicy.ActionBaselineBreach) {` | 원문 참조 | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B7 | `if at 872:2` | `if state.PendingIntentID != h.submit.places[1].IntentID {` | 원문 참조 | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `newExitHarness` | 기계 열거(post-edit) | 원문 L843 참조 | AST L843 |
| `h.entry` | 기계 열거(post-edit) | 원문 L844 참조 | AST L844 |
| `h.quote` | 기계 열거(post-edit) | 원문 L845 참조 | AST L845 |
| `h.observe` | 기계 열거(post-edit) | 원문 L846 참조 | AST L846 |
| `t.Fatalf` | 기계 열거(post-edit) | 원문 L851 참조 | AST L851 |
| `len` | 기계 열거(post-edit) | 원문 L853 참조 | AST L853 |
| `t.Fatal` | 기계 열거(post-edit) | 원문 L854 참조 | AST L854 |
| `h.state` | 기계 열거(post-edit) | 원문 L868 참조 | AST L868 |
| `string` | 기계 열거(post-edit) | 원문 L869 참조 | AST L869 |
| `t.Errorf` | 기계 열거(post-edit) | 원문 L870 참조 | AST L870 |
| `t.Error` | 기계 열거(post-edit) | 원문 L873 참조 | AST L873 |

## State mutations and fallbacks

- 이 번들은 편집 뒤 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a221 이 더한 것은 위 「a221 편집(실제)」 문단.

## Safety conclusion

- Safe edit boundary: B3 · B5 의 기대 수와 주석.
- High-risk impact: 간접(손절 즉시성 계약 고정 시험).
