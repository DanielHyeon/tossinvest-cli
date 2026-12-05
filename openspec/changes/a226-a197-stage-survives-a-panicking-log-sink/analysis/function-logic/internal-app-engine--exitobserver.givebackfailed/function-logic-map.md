# Function Logic Map: `ExitObserver.givebackFailed`

- Source: `internal/app/engine/a218_giveback.go` (142-156)
- Qualified: `ExitObserver.givebackFailed`
- Revision: `current` — 편집 후 판(a226 3.1 RED · 3.2 GREEN — freeze `5d8cf023d` 기준), `source_sha256` 5adc4566bb0844b4…
- AST evidence: `ast.json` — AST branches 2 · returns 1 · calls 4
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-post.json`(분기별 커버리지 실측, `harness/btm_coverage.py post`). 손으로 고른 대응 0.

**역할.** a218 눌림 기록 실패 줄을 `GivebackLog`(엔진 로거, nil-safe)에 씀. 호출 자리 2(AST — `recordGivebackMarks` 처리기 L79 · 본문 L121). 종류가 바뀌면(B1 L143) 래치(class · repeats 0 · loggedAt)를 쓰기 앞에서 갱신하고 첫 줄(L145); 같은 종류면 repeats++ 뒤 간격 `givebackRepeatEvery`(10 분)를 넘겼을 때(B2 L150) 반복 줄(L151) → 쓰기 시도 뒤 L153 에서 repeats · loggedAt 초기화. 편집 전에는 recover 가 없어 싱크 패닉이 `recordGivebackMarks` 의 recover(L77)로 가고, 처리기 L79 가 같은 함수로 다시 써(B1) 재패닉 → `ObserveOnce` 의 마지막 defer 밖(probe (c)).

**a226 편집 결과(3.1 · 3.2).** 3.2: L145 · L151 의 `o.opts.GivebackLog.Warn(obs.EventExitGivebackMarkFailed, …)` 두 호출을 새 파일 `a226_log_write_recover.go` 의 `o.givebackWarn(…)`(그 쓰기만 감싼 recover) 로 바꿈 — 인자 · 문구 그대로. L153 초기화는 헬퍼 호출 뒤 그대로. 분기 · 반환 · 래치 무편집.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `class` | busy · check · io · panic · canceled(`journal.GivebackFailureClass` 또는 처리기의 "panic") | 호출자 L79 · L121 | — |
| `o.givebackFailClass` · `o.givebackFailRepeats` · `o.givebackFailLoggedAt` | 래치(같은 goroutine) | 이 함수 · 성공 시 recordGivebackMarks L123 | — |
| `o.opts.GivebackLog` | nil(버림 — obs.Logger nil-safe) 또는 `*obs.Logger` | ExitObserverOptions(생산 배선 Context.ExitObserver — 엔진 로거) | — |
| `o.clk` | 관측기 시계 | ExitObserverOptions.Clock | — |

불변식: 싱크가 정상이면 줄 · 래치가 편집 전과 바이트 같음. 회수된 쓰기 뒤의 래치는 정상 쓰기 뒤와 같음(다음 반복 줄은 회수 시점부터 10 분 뒤, repeats 는 회수 시점부터 셈). `GivebackMarks.Record` 의 패닉은 종전대로 `recordGivebackMarks` 의 recover(L77)가 회수.

## Branches and early returns

Exact AST return positions: 148:3

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 144:2` | `if class != o.givebackFailClass {` | 원문 참조 | return(L148) | taken: `TestA218GivebackFailureDoesNotTouchTheJudgement`, `TestA218GivebackMemoryIsCommittedOnlyAndPruned` 외 6 |
| B2 | `if at 151:2` | `if now.Sub(o.givebackFailLoggedAt) >= givebackRepeatEvery {` | 원문 참조 | — | taken: `TestA218GivebackFailureLinesAreClassedAndBounded`, `TestA226TheGivebackRepeatLineSurvivesAPanickingSink` 외 1 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `o.clk.Now` | 기계 열거(post-edit) | 원문 L143 참조 | AST L143 |
| `o.givebackWarn` | 기계 열거(post-edit) | 원문 L146 참조 | AST L146 |
| `now.Sub` | 기계 열거(post-edit) | 원문 L151 참조 | AST L151 |

## State mutations and fallbacks

- 상태 변경은 위 분기 원문과 호출 표가 전부임. 편집 전 판은 git 역사의 1.4 커밋.

## Safety conclusion

- Safe edit boundary: 두 쓰기 호출의 받는 쪽만(헬퍼). 래치 대입 · 분기 · 반환 무편집.
- High-risk impact: 간접(청산 관측 루프 생존). 판정 · 발의 무관(기록은 ObserveOnce 의 맨 마지막 defer).
