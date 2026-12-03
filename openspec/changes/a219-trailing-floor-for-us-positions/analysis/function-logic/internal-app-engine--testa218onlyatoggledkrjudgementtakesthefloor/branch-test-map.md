# Branch Test Map: `TestA218OnlyAToggledKRJudgementTakesTheFloor`

- Source: `internal/app/engine/a218_trailing_floor_internal_test.go` (97-141) — 편집 후 판(a219 3.2 GREEN). AST branches 9.
- RED observed: 그 분기를 탄(taken) 시험 중 `analysis/tdd/red.txt`((A0)·(B))에서 FAIL 한 것. GREEN: 편집 후 커버리지 실측(`analysis/harness/btm-coverage-post.json` · `.log`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 100:2` | `if out := (&ExitObserver{opts: ExitObserverOptions{TrailingFloor: true}}).raiseTrailingFloor(armed, a218Quote("72030"), be); out.state.Baseline != "70658" {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 함수 — RED 는 red.txt (B) 에서 이 함수 자체가 FAIL) | 해당 없음(시험 함수) |
| B2 | `if at 105:2` | `if out := (&ExitObserver{opts: ExitObserverOptions{TrailingFloor: true}}).raiseTrailingFloor(armed, a218Quote("70600"), be); !reflect.DeepEqual(out, armed) {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 함수 — RED 는 red.txt (B) 에서 이 함수 자체가 FAIL) | 해당 없음(시험 함수) |
| B3 | `if at 109:2` | `if out := (&ExitObserver{opts: ExitObserverOptions{TrailingFloor: true}}).raiseTrailingFloor(armed, a218Quote("70658"), be); !reflect.DeepEqual(out, armed) {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 함수 — RED 는 red.txt (B) 에서 이 함수 자체가 FAIL) | 해당 없음(시험 함수) |
| B4 | `range at 116:2` | `for name, tc := range map[string]struct {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 함수 — RED 는 red.txt (B) 에서 이 함수 자체가 FAIL) | 해당 없음(시험 함수) |
| B5 | `if at 121:3` | `if out := o.raiseTrailingFloor(tc.m, a218Quote("72030"), be); !reflect.DeepEqual(out, tc.m) {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 함수 — RED 는 red.txt (B) 에서 이 함수 자체가 FAIL) | 해당 없음(시험 함수) |
| B6 | `if at 128:2` | `if usBE != "71486.34984833165" {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 함수 — RED 는 red.txt (B) 에서 이 함수 자체가 FAIL) | 해당 없음(시험 함수) |
| B7 | `if at 131:2` | `if out := (&ExitObserver{opts: ExitObserverOptions{TrailingFloor: true}}).raiseTrailingFloor(us, a218Quote("72030"), usBE); out.state.Baseline != usBE \|\| !out.trailing.raised {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 함수 — RED 는 red.txt (B) 에서 이 함수 자체가 FAIL) | 해당 없음(시험 함수) |
| B8 | `if at 135:2` | `if marks := givebackMarksFor(us, a218Quote("70600"), usBE, at); len(marks) != 4 {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 함수 — RED 는 red.txt (B) 에서 이 함수 자체가 FAIL) | 해당 없음(시험 함수) |
| B9 | `if at 138:2` | `if marks := givebackMarksFor(armed, a218Quote("70600"), "", at); len(marks) != 4 {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 함수 — RED 는 red.txt (B) 에서 이 함수 자체가 FAIL) | 해당 없음(시험 함수) |
