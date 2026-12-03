# Function Logic Map: `Context.ExitObserver`

- Source: `internal/app/engine/exitwiring.go` (319-373)
- Qualified: `Context.ExitObserver`
- Revision: `current` — 편집 후 판(a218 GREEN, HEAD `5f7fc848a` + 작업 트리), `source_sha256` 2124394e59bdd9a8…
- AST evidence: `ast.json` — AST branches 6 · returns 4 · calls 8
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.

**역할.** 생산 청산 관측기 조립: 저널 · 시세 · Retrier · 발급기 · 게이트웨이 · 기록 전용 알림기 · 로드된 설정 토글(호출자 값 덮음) · floor 판독기 → NewExitObserver.

**a218 편집(반영 — design 근거).** D6 · D5: `opts.TrailingFloor = c.Config.Engine.ExitTrailingFloor`, `opts.GivebackMarks = c.givebackMarksHandle(opts.TrailingFloor)`(토글 참일 때만 한 번 엶 · 실패면 로그 뒤 nil), `opts.GivebackLog = c.Log` — 호출자 값과 무관하게 덮음(기동 때 bool 사본, 주기 재읽기 없음).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `c.Config` | 기동 때 로드된 설정 | NewContext | — |

불변식: 토글은 로드된 설정에서만 옴(cmd/tossctl a163 census 가 engineRuntime 리터럴의 SourceAgeReport 키 금지 — 새 키도 같은 규칙).

## Branches and early returns

Exact AST return positions: 321:3, 324:3, 328:3, 372:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 320:2` | `if c == nil {` | 원문 참조(편집 후) | return(L321) | 시험 없음(본문 미실행) — 조건만 평가: `TestA163TheAssembledObserverWritesItsLinesToTheDedicatedLogger`, `TestA163TheProductionAssemblyReadsTheLoadedToggle` |
| B2 | `if at 323:2` | `if !c.Automation.RunsExitSide() { // a199: 청산 전용 기동도 손절 · 익절을 관측함` | 원문 참조(편집 후) | return(L324) | 시험 없음(본문 미실행) — 조건만 평가: `TestA163TheAssembledObserverWritesItsLinesToTheDedicatedLogger`, `TestA163TheProductionAssemblyReadsTheLoadedToggle` |
| B3 | `if at 327:2` | `if !ok {` | 원문 참조(편집 후) | return(L328) | 시험 없음(본문 미실행) — 조건만 평가: `TestA163TheAssembledObserverWritesItsLinesToTheDedicatedLogger`, `TestA163TheProductionAssemblyReadsTheLoadedToggle` |
| B4 | `if at 344:2` | `if opts.Names == nil {` | 원문 참조(편집 후) | — | taken: `TestA163TheAssembledObserverWritesItsLinesToTheDedicatedLogger`, `TestA163TheProductionAssemblyReadsTheLoadedToggle` 외 4 |
| B5 | `if at 349:2` | `if c.Notifier != nil {` | 원문 참조(편집 후) | — | taken: `TestA163TheAssembledObserverWritesItsLinesToTheDedicatedLogger`, `TestA163TheProductionAssemblyReadsTheLoadedToggle` 외 4 |
| B6 | `if at 369:2` | `if opts.Floor == nil {` | 원문 참조(편집 후) | return(L372) | taken: `TestA163TheAssembledObserverWritesItsLinesToTheDedicatedLogger`, `TestA163TheProductionAssemblyReadsTheLoadedToggle` 외 4 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `c.Automation.RunsExitSide` | 기계 열거(post-edit) | 원문 L323 참조 | AST L323 |
| `fmt.Errorf` | 기계 열거(post-edit) | 원문 L324 참조 | AST L324 |
| `c.NormalAlertRelay` | 기계 열거(post-edit) | 원문 L333 참조 | AST L333 |
| `exitSideRetrier` | 기계 열거(post-edit) | 원문 L334 참조 | AST L334 |
| `c.givebackMarksHandle` | 기계 열거(post-edit) | 원문 L365 참조 | AST L365 |
| `exitSideFloor` | 기계 열거(post-edit) | 원문 L370 참조 | AST L370 |
| `NewExitObserver` | 기계 열거(post-edit) | 원문 L372 참조 | AST L372 |

## State mutations and fallbacks

- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문 · 호출 표와 소스의 a218 한글 주석이 정본. 편집 전 판은 git 이력(커밋 dc5a1e737).

## Safety conclusion

- Safe edit boundary: 대입 한 줄.
- High-risk impact: 간접(토글 배선).
