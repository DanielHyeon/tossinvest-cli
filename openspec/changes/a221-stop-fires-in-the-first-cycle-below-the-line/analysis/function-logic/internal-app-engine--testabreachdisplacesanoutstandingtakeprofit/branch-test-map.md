# Branch Test Map: `TestABreachDisplacesAnOutstandingTakeProfit`

- Source: `internal/app/engine/exitloop_test.go` (842-875) — 편집 뒤 판(a221 3.3 작업 트리 — GREEN ed3696411 + 계약 시험 갱신). AST branches 7.
- RED observed: 분기 단위 RED 없음 — a221 의 RED 는 시험 단위(`analysis/tdd/red.txt`), GREEN 은 `analysis/tdd/green.txt`. 아래 GREEN 열은 편집 뒤 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 850:2` | `if cycle.Err != nil {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 단위 red.txt) | 해당 없음(시험 함수) |
| B2 | `if at 853:2` | `if len(h.submit.cancels) == 0 {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 단위 red.txt) | 해당 없음(시험 함수) |
| B3 | `if at 859:2` | `if len(h.submit.places) != 2 {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 단위 red.txt) | 해당 없음(시험 함수) |
| B4 | `if at 862:2` | `if cycle := h.observe(); cycle.Err != nil {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 단위 red.txt) | 해당 없음(시험 함수) |
| B5 | `if at 865:2` | `if len(h.submit.places) != 2 {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 단위 red.txt) | 해당 없음(시험 함수) |
| B6 | `if at 869:2` | `if state.PendingAction != string(exitpolicy.ActionBaselineBreach) {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 단위 red.txt) | 해당 없음(시험 함수) |
| B7 | `if at 872:2` | `if state.PendingIntentID != h.submit.places[1].IntentID {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 단위 red.txt) | 해당 없음(시험 함수) |
