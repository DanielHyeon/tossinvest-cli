# Function Logic Map: `Context.ExitObserver`

- Source: `internal/app/engine/exitwiring.go` (319-373)
- Qualified: `Context.ExitObserver`
- Revision: `current` — 편집 전 판(Go 소스 = base `2a7fa2cad` 와 같은 바이트), `source_sha256` 2124394e59bdd9a8…
- AST evidence: `ast.json` — AST branches 6 · returns 4 · calls 8
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** 생산 청산 관측기 조립: 저널 · 시세 · Retrier · 발급기 · 게이트웨이 · 기록 전용 알림기 · 로드된 설정 토글(호출자 값 덮음 — a163 · a197 · a218) · 눌림 전용 핸들 · floor 판독기 → NewExitObserver.

**a219 편집 예정(design · edit-surface).** design 개정판(r1 P3-6): 본문 안 주석 L362 의 「KR 추적 하한 토글」 을 「KR · US」 로 고침 — 코드 무편집(대입 L364-366 그대로). 주석 줄도 gate ⑤ 가 이 함수로 셈(edit-surface (라) 실측).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `c.Config.Engine.ExitTrailingFloor` | bool, 기동 때 로드 | config.json engine.exit_trailing_floor | — |

불변식: 토글은 로드된 설정에서만 옴(호출자 값 덮음), 전용 핸들은 토글 참일 때만 열림.

## Branches and early returns

Exact AST return positions: 321:3, 324:3, 328:3, 372:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 320:2` | `if c == nil {` | 원문 참조(편집 전) | return(L321) | 시험 없음(본문 미실행) — 조건만 평가: `TestA218TheProductionAssemblyReadsTheLoadedToggleAndOwnsTheHandle`, `TestA090R17TheEngineAssemblyPassesTheDedicatedLoggerThrough` |
| B2 | `if at 323:2` | `if !c.Automation.RunsExitSide() { // a199: 청산 전용 기동도 손절 · 익절을 관측함` | 원문 참조(편집 전) | return(L324) | 시험 없음(본문 미실행) — 조건만 평가: `TestA218TheProductionAssemblyReadsTheLoadedToggleAndOwnsTheHandle`, `TestA090R17TheEngineAssemblyPassesTheDedicatedLoggerThrough` |
| B3 | `if at 327:2` | `if !ok {` | 원문 참조(편집 전) | return(L328) | 시험 없음(본문 미실행) — 조건만 평가: `TestA218TheProductionAssemblyReadsTheLoadedToggleAndOwnsTheHandle`, `TestA090R17TheEngineAssemblyPassesTheDedicatedLoggerThrough` |
| B4 | `if at 344:2` | `if opts.Names == nil {` | 원문 참조(편집 전) | — | taken: `TestA218TheProductionAssemblyReadsTheLoadedToggleAndOwnsTheHandle`, `TestA090R17TheEngineAssemblyPassesTheDedicatedLoggerThrough` 외 3 |
| B5 | `if at 349:2` | `if c.Notifier != nil {` | 원문 참조(편집 전) | — | taken: `TestA218TheProductionAssemblyReadsTheLoadedToggleAndOwnsTheHandle`, `TestA090R17TheEngineAssemblyPassesTheDedicatedLoggerThrough` 외 3 |
| B6 | `if at 369:2` | `if opts.Floor == nil {` | 원문 참조(편집 전) | return(L372) | taken: `TestA218TheProductionAssemblyReadsTheLoadedToggleAndOwnsTheHandle`, `TestA090R17TheEngineAssemblyPassesTheDedicatedLoggerThrough` 외 3 |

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

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a219 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: L362 주석 한 줄.
- High-risk impact: no(주석 — 배선 무변).
