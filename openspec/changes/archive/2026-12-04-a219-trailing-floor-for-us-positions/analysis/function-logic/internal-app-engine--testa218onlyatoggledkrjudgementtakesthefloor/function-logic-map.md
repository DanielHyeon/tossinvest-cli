# Function Logic Map: `TestA218OnlyAToggledKRJudgementTakesTheFloor`

- Source: `internal/app/engine/a218_trailing_floor_internal_test.go` (97-141)
- Qualified: `TestA218OnlyAToggledKRJudgementTakesTheFloor`
- Revision: `current` — 편집 후 판(a219 3.2 GREEN), `source_sha256` 1d6afd40fc2eb4f6…
- AST evidence: `ast.json` — AST branches 9 · returns 0 · calls 31
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.

**역할.** a218 시험 1(구조) · 16 · 17 + a219 시험 10: 토글 거짓 · 재판정 주기면 판정 입력 불변, 양성 대조군(KR · 토글 참은 오름) · 하한 ≥ 관측가 경계, US 는 자기 본전으로 하한 · 눌림 4 행, KR 눌림 4 행.

**a219 편집 결과(3.2).** design 시험 10: 표에서 `"us position"` 경우를 빼고 새 단언으로 뒤집음 — US 본전 71486.34984833165(독립 계산 리터럴과 대조)로 하한 = 본전 · raised, `givebackMarksFor(us, …, usBE, at)` 4 행. KR 호출은 본전 자리에 빈 값(`""`). 토글 거짓 · 재판정 경우와 양성 대조군 · 경계 단언 유지(a218 변이 M03 · M04 · M16 · M20 을 잡는 단언). 이름 유지(gate ⑤ 키).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `be` | KR 본전(70000 × 10) | a218BreakEven | — |
| `usBE` | US 본전(70000 × 10) = 71486.34984833165 | a218BreakEven(…, MarketUS) | 리터럴과 다르면 Fatal |
| `us` | armed 의 Market 만 "us" | 시험 픽스처 | — |

불변식: 시험 함수. a218 변이 원장 M03 · M04 · M16 · M20 단언 유지, a218 M07(KR 조건 제거)의 방향은 a219 수정 자체라 이제 이 시험의 US 단언이 「KR 로 되돌림」 변이를 잡음(4.1).

## Branches and early returns

Exact AST return positions: 

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 100:2` | `if out := (&ExitObserver{opts: ExitObserverOptions{TrailingFloor: true}}).raiseTrailingFloor(armed, a218Quote("72030"), be); out.state.Baseline != "70658" {` | 원문 참조 | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B2 | `if at 105:2` | `if out := (&ExitObserver{opts: ExitObserverOptions{TrailingFloor: true}}).raiseTrailingFloor(armed, a218Quote("70600"), be); !reflect.DeepEqual(out, armed) {` | 원문 참조 | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B3 | `if at 109:2` | `if out := (&ExitObserver{opts: ExitObserverOptions{TrailingFloor: true}}).raiseTrailingFloor(armed, a218Quote("70658"), be); !reflect.DeepEqual(out, armed) {` | 원문 참조 | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B4 | `range at 116:2` | `for name, tc := range map[string]struct {` | 원문 참조 | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B5 | `if at 121:3` | `if out := o.raiseTrailingFloor(tc.m, a218Quote("72030"), be); !reflect.DeepEqual(out, tc.m) {` | 원문 참조 | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B6 | `if at 128:2` | `if usBE != "71486.34984833165" {` | 원문 참조 | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B7 | `if at 131:2` | `if out := (&ExitObserver{opts: ExitObserverOptions{TrailingFloor: true}}).raiseTrailingFloor(us, a218Quote("72030"), usBE); out.state.Baseline != usBE \|\| !out.trailing.raised {` | 원문 참조 | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B8 | `if at 135:2` | `if marks := givebackMarksFor(us, a218Quote("70600"), usBE, at); len(marks) != 4 {` | 원문 참조 | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B9 | `if at 138:2` | `if marks := givebackMarksFor(armed, a218Quote("70600"), "", at); len(marks) != 4 {` | 원문 참조 | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `a218BreakEven` | 기계 열거(post-edit) | 원문 L98 참조 | AST L98 |
| `a218Managed` | 기계 열거(post-edit) | 원문 L99 참조 | AST L99 |
| `raiseTrailingFloor` | 기계 열거(post-edit) | 원문 L100 참조 | AST L100 |
| `a218Quote` | 기계 열거(post-edit) | 원문 L100 참조 | AST L100 |
| `t.Fatalf` | 기계 열거(post-edit) | 원문 L101 참조 | AST L101 |
| `reflect.DeepEqual` | 기계 열거(post-edit) | 원문 L105 참조 | AST L105 |
| `o.raiseTrailingFloor` | 기계 열거(post-edit) | 원문 L121 참조 | AST L121 |
| `t.Errorf` | 기계 열거(post-edit) | 원문 L122 참조 | AST L122 |
| `time.Date` | 기계 열거(post-edit) | 원문 L134 참조 | AST L134 |
| `givebackMarksFor` | 기계 열거(post-edit) | 원문 L135 참조 | AST L135 |
| `len` | 기계 열거(post-edit) | 원문 L135 참조 | AST L135 |

## State mutations and fallbacks

- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임(편집 전 판은 git 역사의 1.4 커밋).

## Safety conclusion

- Safe edit boundary: US 경우 · givebackMarksFor 두 호출.
- High-risk impact: no(시험).
