# Function Logic Map: `ExitObserver.externalBuyLog`

- Source: `internal/app/engine/a197_external_opposite_buy.go` (440-450)
- Qualified: `ExitObserver.externalBuyLog`
- Revision: `current` — 편집 전 판(Go 소스 = base `c7fec3694` 와 같은 바이트 — HEAD 의 Go 차이는 증거 탐침 시험 파일 하나뿐), `source_sha256` 3c2ca81b82547798…
- AST evidence: `ast.json` — AST branches 2 · returns 2 · calls 2
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-pre.json`(분기별 커버리지 실측, `harness/btm_coverage.py pre`). 손으로 고른 대응 0.

**역할.** a197 외부 반대 매수 치우기 단계의 결과 줄을 전용 청산 로거 `ExitOrderLog` 에 씀. 호출 자리 9(AST — `runExternalBuyStage` 처리기 L114, `handleExternalBuy` L141 · L151 · L155 · L163 · L168 · L172 · L214, `recordExternalBuyCritical` L430). 로거 nil 이면 반환(B1), warn 이면 `Warn`(B2 L446) 아니면 `Event`(L449). 편집 전에는 recover 가 없어 싱크 패닉이 호출자로 올라가고, 처리기 L114 가 같은 함수로 다시 써 재패닉 → `endExitOrderCycle` → `ObserveOnce` 밖(probe (a)(b)).

**a226 편집 예정(design).** D1: 로거 nil 반환(B1) 뒤에 그 쓰기만 감싼 회수 한 줄(`defer func() { _ = recover() }()` — 선례 `writeExitOrder` · `writeSellableLine` 과 같은 모양) — 두 갈래(Warn · Event) 모두 회수 안. 함수 본문이 인자 조립과 쓰기뿐이라 함수 전체 defer 와 쓰기 헬퍼의 행동이 같음(design D1 r1 P3-3). 호출 자리 9 · 처리기(L112-116) · 호출자 본문 무편집(넓히면 판독기 · 취소 패닉을 삼킴 — M7). 분기 · 반환 · 인자 무편집.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `o.opts.ExitOrderLog` | nil 또는 `*obs.Logger` | ExitObserverOptions(생산 배선 engineRuntime — 같은 생산 싱크) | nil 이면 B1 return(쓰기 0) |
| `item` | `externalBuyItem`(positionID · symbol — 계좌 필드 없음) | 주기 대기열(noteExternalBuyBlock) | — |
| `warn` · `detail` | 호출 자리의 고정 문구(처리기 L114 · L430 은 알림 제목) | 호출자 | — |

불변식: 싱크가 정상이면 줄의 문구 · 필드 · 갈래(Warn/Event)가 편집 전과 바이트 같음. 회수는 이 함수의 쓰기에만 — 판독기 · 취소 · 원장 패닉은 종전대로 `runExternalBuyStage` 처리기가 회수(그 처리기 줄도 이 함수를 지나 회수). 회수 안에서 같은 줄을 다시 쓰지 않음(D3).

## Branches and early returns

Exact AST return positions: 442:3, 447:3

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 441:2` | `if o.opts.ExitOrderLog == nil {` | 원문 참조 | return(L442) | taken: `TestA197TheStageRunsWithoutTheDedicatedLogger` |
| B2 | `if at 445:2` | `if warn {` | 원문 참조 | return(L447) | taken: `TestA197AnUnreadableRowStopsEveryCancel`, `TestA197AnIncompleteReadCancelsNothing` 외 2 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `o.opts.ExitOrderLog.Warn` | 기계 열거(pre-edit) | 원문 L446 참조 | AST L446 |
| `o.opts.ExitOrderLog.Event` | 기계 열거(pre-edit) | 원문 L449 참조 | AST L449 |

## State mutations and fallbacks

- 상태 변경은 위 분기 원문과 호출 표가 전부임. a226 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: B1 반환 뒤 회수 한 줄. 분기 · 반환 · 호출 자리 무편집.
- High-risk impact: 간접(청산 관측 루프 생존 — 싱크 패닉이 손절 루프를 내리지 않음). 브로커 호출 · 대기 0.
