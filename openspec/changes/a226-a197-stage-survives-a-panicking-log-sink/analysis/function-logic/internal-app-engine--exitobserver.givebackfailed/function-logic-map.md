# Function Logic Map: `ExitObserver.givebackFailed`

- Source: `internal/app/engine/a218_giveback.go` (141-155)
- Qualified: `ExitObserver.givebackFailed`
- Revision: `current` — 편집 전 판(Go 소스 = base `c7fec3694` 와 같은 바이트 — HEAD 의 Go 차이는 증거 탐침 시험 파일 하나뿐), `source_sha256` 08f06f2ab7f5c15d…
- AST evidence: `ast.json` — AST branches 2 · returns 1 · calls 4
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-pre.json`(분기별 커버리지 실측, `harness/btm_coverage.py pre`). 손으로 고른 대응 0.

**역할.** a218 눌림 기록 실패 줄을 `GivebackLog`(엔진 로거, nil-safe)에 씀. 호출 자리 2(AST — `recordGivebackMarks` 처리기 L79 · 본문 L121). 종류가 바뀌면(B1 L143) 래치(class · repeats 0 · loggedAt)를 쓰기 앞에서 갱신하고 첫 줄(L145); 같은 종류면 repeats++ 뒤 간격 `givebackRepeatEvery`(10 분)를 넘겼을 때(B2 L150) 반복 줄(L151) → 쓰기 시도 뒤 L153 에서 repeats · loggedAt 초기화. 편집 전에는 recover 가 없어 싱크 패닉이 `recordGivebackMarks` 의 recover(L77)로 가고, 처리기 L79 가 같은 함수로 다시 써(B1) 재패닉 → `ObserveOnce` 의 마지막 defer 밖(probe (c)).

**a226 편집 예정(design).** D2: 두 쓰기(L145 · L151)를 각각 그 쓰기만 감싼 회수 헬퍼(새 파일의 새 함수 — gate ⑤ 범위를 늘리지 않음)로 바꿈. 래치 갱신 순서 · 값 무편집 — B1 은 쓰기 앞 갱신, B2 는 헬퍼가 돌아온 뒤 L153 초기화(회수돼도 돎). 함수 전체 defer 금지(M5′ — L153 을 건너뜀), 초기화를 쓰기 앞으로 옮기기 금지(반복 줄의 repeats 가 0 이 됨). 분기 · 반환 무편집.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `class` | busy · check · io · panic · canceled(`journal.GivebackFailureClass` 또는 처리기의 "panic") | 호출자 L79 · L121 | — |
| `o.givebackFailClass` · `o.givebackFailRepeats` · `o.givebackFailLoggedAt` | 래치(같은 goroutine) | 이 함수 · 성공 시 recordGivebackMarks L123 | — |
| `o.opts.GivebackLog` | nil(버림 — obs.Logger nil-safe) 또는 `*obs.Logger` | ExitObserverOptions(생산 배선 Context.ExitObserver — 엔진 로거) | — |
| `o.clk` | 관측기 시계 | ExitObserverOptions.Clock | — |

불변식: 싱크가 정상이면 줄 · 래치가 편집 전과 바이트 같음. 회수된 쓰기 뒤의 래치는 정상 쓰기 뒤와 같음(다음 반복 줄은 회수 시점부터 10 분 뒤, repeats 는 회수 시점부터 셈). `GivebackMarks.Record` 의 패닉은 종전대로 `recordGivebackMarks` 의 recover(L77)가 회수.

## Branches and early returns

Exact AST return positions: 147:3

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 143:2` | `if class != o.givebackFailClass {` | 원문 참조 | return(L147) | taken: `TestA218GivebackFailureDoesNotTouchTheJudgement`, `TestA218GivebackMemoryIsCommittedOnlyAndPruned` 외 2 |
| B2 | `if at 150:2` | `if now.Sub(o.givebackFailLoggedAt) >= givebackRepeatEvery {` | 원문 참조 | — | taken: `TestA218GivebackFailureLinesAreClassedAndBounded` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `o.clk.Now` | 기계 열거(pre-edit) | 원문 L142 참조 | AST L142 |
| `o.opts.GivebackLog.Warn` | 기계 열거(pre-edit) | 원문 L145 참조 | AST L145 |
| `now.Sub` | 기계 열거(pre-edit) | 원문 L150 참조 | AST L150 |

## State mutations and fallbacks

- 상태 변경은 위 분기 원문과 호출 표가 전부임. a226 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: 두 쓰기 호출의 받는 쪽만(헬퍼). 래치 대입 · 분기 · 반환 무편집.
- High-risk impact: 간접(청산 관측 루프 생존). 판정 · 발의 무관(기록은 ObserveOnce 의 맨 마지막 defer).
