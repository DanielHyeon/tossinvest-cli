# Function Logic Map: `TestA218OnlyAToggledKRJudgementTakesTheFloor`

- Source: `internal/app/engine/a218_trailing_floor_internal_test.go` (96-131)
- Qualified: `TestA218OnlyAToggledKRJudgementTakesTheFloor`
- Revision: `current` — 편집 전 판(Go 소스 = base `2a7fa2cad` 와 같은 바이트), `source_sha256` a68de173b6b9b90a…
- AST evidence: `ast.json` — AST branches 7 · returns 0 · calls 26
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** a218 시험 1(구조) · 16 · 17: 토글 거짓 · US · 재판정 주기면 판정 입력 불변, 양성 대조군(KR · 토글 참은 오름) · 하한 ≥ 관측가 경계 · US 눌림 0 행 · KR 눌림 4 행.

**a219 편집 예정(design · edit-surface).** design 시험 10: 표의 `"us position"` 경우(L119)를 새 동작으로 뒤집고(US 본전으로 기대값 재계산 — design 개정판이 인용한 r1 탐침 값, 뒤집힘을 review 에 기록), L125 · L128 의 `givebackMarksFor` 호출에 본전 인자를 더함(시그니처 변경 — 컴파일). 토글 거짓 · 재판정 경우와 양성 대조군 · 경계 단언은 유지(a218 변이 M03 · M04 · M16 · M20 을 잡는 단언).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `be` | KR 본전(70000 × 10) | a218BreakEven | — |
| `us` | armed 의 Market 만 "us" | 시험 픽스처 | — |

불변식: 시험 함수. a218 변이 원장 M03 · M04 · M07 · M16 · M20 을 이 시험이 잡았음 — 고친 뒤에도 M03 · M04 · M16 · M20 단언은 남아야 함(M07 은 a219 수정 그 자체).

## Branches and early returns

Exact AST return positions: 

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 99:2` | `if out := (&ExitObserver{opts: ExitObserverOptions{TrailingFloor: true}}).raiseTrailingFloor(armed, a218Quote("72030"), be); out.state.Baseline != "70658" {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B2 | `if at 104:2` | `if out := (&ExitObserver{opts: ExitObserverOptions{TrailingFloor: true}}).raiseTrailingFloor(armed, a218Quote("70600"), be); !reflect.DeepEqual(out, armed) {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B3 | `if at 108:2` | `if out := (&ExitObserver{opts: ExitObserverOptions{TrailingFloor: true}}).raiseTrailingFloor(armed, a218Quote("70658"), be); !reflect.DeepEqual(out, armed) {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B4 | `range at 115:2` | `for name, tc := range map[string]struct {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B5 | `if at 120:3` | `if out := o.raiseTrailingFloor(tc.m, a218Quote("72030"), be); !reflect.DeepEqual(out, tc.m) {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B6 | `if at 125:2` | `if marks := givebackMarksFor(us, a218Quote("70600"), at); len(marks) != 0 {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B7 | `if at 128:2` | `if marks := givebackMarksFor(armed, a218Quote("70600"), at); len(marks) != 4 {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `a218BreakEven` | 기계 열거(pre-edit) | 원문 L97 참조 | AST L97 |
| `a218Managed` | 기계 열거(pre-edit) | 원문 L98 참조 | AST L98 |
| `raiseTrailingFloor` | 기계 열거(pre-edit) | 원문 L99 참조 | AST L99 |
| `a218Quote` | 기계 열거(pre-edit) | 원문 L99 참조 | AST L99 |
| `t.Fatalf` | 기계 열거(pre-edit) | 원문 L100 참조 | AST L100 |
| `reflect.DeepEqual` | 기계 열거(pre-edit) | 원문 L104 참조 | AST L104 |
| `o.raiseTrailingFloor` | 기계 열거(pre-edit) | 원문 L120 참조 | AST L120 |
| `t.Errorf` | 기계 열거(pre-edit) | 원문 L121 참조 | AST L121 |
| `time.Date` | 기계 열거(pre-edit) | 원문 L124 참조 | AST L124 |
| `givebackMarksFor` | 기계 열거(pre-edit) | 원문 L125 참조 | AST L125 |
| `len` | 기계 열거(pre-edit) | 원문 L125 참조 | AST L125 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a219 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: L112-L127 의 US 경우 · givebackMarksFor 두 호출.
- High-risk impact: no(시험).
