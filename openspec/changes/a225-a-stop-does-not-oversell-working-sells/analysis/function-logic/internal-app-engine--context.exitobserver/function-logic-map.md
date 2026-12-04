# Function Logic Map: `Context.ExitObserver`

- Source: `internal/app/engine/exitwiring.go` (319-373)
- Qualified: `Context.ExitObserver`
- Revision: `current` — 편집 전 판(Go 소스 = base `c95e5c8dc` 와 같은 바이트 — HEAD d0bcd2df7 의 Go 차이는 새 증거 시험 파일 넷뿐), `source_sha256` 54b2313c09c44479…
- AST evidence: `ast.json` — AST branches 6 · returns 4 · calls 8
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** 생산 exit 관측기 조립: 자동화 게이트(B2) · Guardian 발행 가능(B3) 검사 → 기록 전용 알림기 · exit Retrier → 판독기 · 토글을 로드된 설정으로 호출자 값과 무관하게 덮음 (a091 · a163 · a197 · a218 줄) → Floor 가 비면 `exitSideFloor(c.exitFloor, exitRetrier)`(B6) → `NewExitObserver`.

**a225 편집 예정(design · edit-surface).** design v2 시험 10: L361 근처에 매도가능 판독기 배선 한 줄 `opts.<새 필드> = c.Official`(호출자 값과 무관하게 덮음 — a197 `OpenOrders` 와 같은 규칙). 판독은 이미 무조건 덮는 기록 전용 `opts.Retrier`(L338)의 `Query(ctx 1.5 s, QueryHoldings, …)` 로 감쌈(D2) — 새 retrier 배선 없음. 분기 무편집.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `c.Automation` · `c.Guardian` | 검증된 게이트 · ReductionIssuer | 엔진 조립(NewContext) | B1~B3 → `ErrExitObserverUnavailable` |
| `c.exitFloor` | `*reconcileFloor`(생산: gateway.go L383 — official · tracker · journal · retrier) | engineWiring.floor | nil 이면 typed-nil 포인터(ConfirmedFloor 가 nil 수신자 처리) |
| `opts` | 호출자 값(engineRuntime 리터럴) | cmd/tossctl engine.go L677 | 판독기 · 토글 · 알림 필드는 덮어씀 |

불변식: 알림 경로는 기록 전용(a092 C1), 브로커 판독의 401 은 exit Retrier(기록 전용 통지)를 탐(a092 k3 과 같은 원칙).

## Branches and early returns

Exact AST return positions: 321:3, 324:3, 328:3, 372:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 320:2` | `if c == nil {` | 원문 참조(편집 전) | return(L321) | 시험 없음(본문 미실행) — 조건만 평가: `TestA129TheEngineAssemblyPassesTheExitOrderLoggerThrough`, `TestA091TheProductionAssemblyReadsTheLoadedSwitch` |
| B2 | `if at 323:2` | `if !c.Automation.RunsExitSide() { // a199: 청산 전용 기동도 손절 · 익절을 관측함` | 원문 참조(편집 전) | return(L324) | taken: `TestTheExitObserverIsUnavailableWithoutAVerifiedGate` |
| B3 | `if at 327:2` | `if !ok {` | 원문 참조(편집 전) | return(L328) | 시험 없음(본문 미실행) — 조건만 평가: `TestA129TheEngineAssemblyPassesTheExitOrderLoggerThrough`, `TestA091TheProductionAssemblyReadsTheLoadedSwitch` |
| B4 | `if at 344:2` | `if opts.Names == nil {` | 원문 참조(편집 전) | — | taken: `TestA129TheEngineAssemblyPassesTheExitOrderLoggerThrough`, `TestA091TheProductionAssemblyReadsTheLoadedSwitch` 외 9 |
| B5 | `if at 349:2` | `if c.Notifier != nil {` | 원문 참조(편집 전) | — | taken: `TestA129TheEngineAssemblyPassesTheExitOrderLoggerThrough`, `TestA091TheProductionAssemblyReadsTheLoadedSwitch` 외 9 |
| B6 | `if at 369:2` | `if opts.Floor == nil {` | 원문 참조(편집 전) | return(L372) | taken: `TestA129TheEngineAssemblyPassesTheExitOrderLoggerThrough`, `TestA091TheProductionAssemblyReadsTheLoadedSwitch` 외 9 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `c.Automation.RunsExitSide` | 기계 열거(pre-edit) | 원문 L323 참조 | AST L323 |
| `fmt.Errorf` | 기계 열거(pre-edit) | 원문 L324 참조 | AST L324 |
| `c.NormalAlertRelay` | 기계 열거(pre-edit) | 원문 L333 참조 | AST L333 |
| `exitSideRetrier` | 기계 열거(pre-edit) | 원문 L334 참조 | AST L334 |
| `c.givebackMarksHandle` | 기계 열거(pre-edit) | 원문 L365 참조 | AST L365 |
| `exitSideFloor` | 기계 열거(pre-edit) | 원문 L370 참조 | AST L370 |
| `NewExitObserver` | 기계 열거(pre-edit) | 원문 L372 참조 | AST L372 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a225 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: 배선 한 줄. 분기 · 반환 무편집.
- High-risk impact: 간접(손절 경로 판독기의 유무 — nil 이면 a225 상한 없음 = 종전 동작).
