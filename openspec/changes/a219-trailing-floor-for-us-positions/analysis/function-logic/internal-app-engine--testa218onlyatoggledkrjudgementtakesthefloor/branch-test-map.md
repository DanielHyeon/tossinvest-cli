# Branch Test Map: `TestA218OnlyAToggledKRJudgementTakesTheFloor`

- Source: `internal/app/engine/a218_trailing_floor_internal_test.go` (96-131) — 편집 전 판(Go 소스 = base `2a7fa2cad` 와 같은 바이트). AST branches 7.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`, 편집 전 HEAD).
- a219 의 새 시험(design 「시험」 1~10)은 3.1 RED 에서 이 표에 더함.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 99:2` | `if out := (&ExitObserver{opts: ExitObserverOptions{TrailingFloor: true}}).raiseTrailingFloor(armed, a218Quote("72030"), be); out.state.Baseline != "70658" {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(편집 전) | 해당 없음(시험 함수) |
| B2 | `if at 104:2` | `if out := (&ExitObserver{opts: ExitObserverOptions{TrailingFloor: true}}).raiseTrailingFloor(armed, a218Quote("70600"), be); !reflect.DeepEqual(out, armed) {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(편집 전) | 해당 없음(시험 함수) |
| B3 | `if at 108:2` | `if out := (&ExitObserver{opts: ExitObserverOptions{TrailingFloor: true}}).raiseTrailingFloor(armed, a218Quote("70658"), be); !reflect.DeepEqual(out, armed) {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(편집 전) | 해당 없음(시험 함수) |
| B4 | `range at 115:2` | `for name, tc := range map[string]struct {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(편집 전) | 해당 없음(시험 함수) |
| B5 | `if at 120:3` | `if out := o.raiseTrailingFloor(tc.m, a218Quote("72030"), be); !reflect.DeepEqual(out, tc.m) {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(편집 전) | 해당 없음(시험 함수) |
| B6 | `if at 125:2` | `if marks := givebackMarksFor(us, a218Quote("70600"), at); len(marks) != 0 {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(편집 전) | 해당 없음(시험 함수) |
| B7 | `if at 128:2` | `if marks := givebackMarksFor(armed, a218Quote("70600"), at); len(marks) != 4 {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(편집 전) | 해당 없음(시험 함수) |
