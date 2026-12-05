# Function Logic Map: `ExitObserver.externalBuyLog`

- Source: `internal/app/engine/a197_external_opposite_buy.go` (440-454)
- Qualified: `ExitObserver.externalBuyLog`
- Revision: `current` — 편집 후 판(a226 3.1 RED · 3.2 GREEN — freeze `5d8cf023d` 기준), `source_sha256` 3bc2ae004b57c487…
- AST evidence: `ast.json` — AST branches 2 · returns 2 · calls 4
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-post.json`(분기별 커버리지 실측, `harness/btm_coverage.py post`). 손으로 고른 대응 0.

**역할.** a197 외부 반대 매수 치우기 단계의 결과 줄을 전용 청산 로거 `ExitOrderLog` 에 씀. 호출 자리 9(AST — `runExternalBuyStage` 처리기 L114, `handleExternalBuy` L141 · L151 · L155 · L163 · L168 · L172 · L214, `recordExternalBuyCritical` L430). 로거 nil 이면 반환(B1), warn 이면 `Warn`(B2 L446) 아니면 `Event`(L449). 편집 전에는 recover 가 없어 싱크 패닉이 호출자로 올라가고, 처리기 L114 가 같은 함수로 다시 써 재패닉 → `endExitOrderCycle` → `ObserveOnce` 밖(probe (a)(b)).

**a226 편집 결과(3.1 · 3.2).** 3.2: B1 반환 뒤 · 인자 조립 앞에 `defer func() { _ = recover() }()` 한 줄 + 한글 주석(a129 규칙 · 처리기 재패닉 사슬). 분기 B1 · B2 · 반환 · 인자 · 문구 무편집, 호출 자리 9 무편집.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `o.opts.ExitOrderLog` | nil 또는 `*obs.Logger` | ExitObserverOptions(생산 배선 engineRuntime — 같은 생산 싱크) | nil 이면 B1 return(쓰기 0) |
| `item` | `externalBuyItem`(positionID · symbol — 계좌 필드 없음) | 주기 대기열(noteExternalBuyBlock) | — |
| `warn` · `detail` | 호출 자리의 고정 문구(처리기 L114 · L430 은 알림 제목) | 호출자 | — |

불변식: 싱크가 정상이면 줄의 문구 · 필드 · 갈래(Warn/Event)가 편집 전과 바이트 같음. 회수는 이 함수의 쓰기에만 — 판독기 · 취소 · 원장 패닉은 종전대로 `runExternalBuyStage` 처리기가 회수(그 처리기 줄도 이 함수를 지나 회수). 회수 안에서 같은 줄을 다시 쓰지 않음(D3).

## Branches and early returns

Exact AST return positions: 442:3, 451:3

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 441:2` | `if o.opts.ExitOrderLog == nil {` | 원문 참조 | return(L442) | taken: `TestA197TheStageRunsWithoutTheDedicatedLogger` |
| B2 | `if at 449:2` | `if warn {` | 원문 참조 | return(L451) | taken: `TestA197AnUnreadableRowStopsEveryCancel`, `TestA197AnIncompleteReadCancelsNothing` 외 6 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `<call: 함수 리터럴>` | 기계 열거(post-edit) | 원문 L447 참조 | AST L447 |
| `recover` | 기계 열거(post-edit) | 원문 L447 참조 | AST L447 |
| `o.opts.ExitOrderLog.Warn` | 기계 열거(post-edit) | 원문 L450 참조 | AST L450 |
| `o.opts.ExitOrderLog.Event` | 기계 열거(post-edit) | 원문 L453 참조 | AST L453 |

## State mutations and fallbacks

- 상태 변경은 위 분기 원문과 호출 표가 전부임. 편집 전 판은 git 역사의 1.4 커밋.

## Safety conclusion

- Safe edit boundary: B1 반환 뒤 회수 한 줄. 분기 · 반환 · 호출 자리 무편집.
- High-risk impact: 간접(청산 관측 루프 생존 — 싱크 패닉이 손절 루프를 내리지 않음). 브로커 호출 · 대기 0.
