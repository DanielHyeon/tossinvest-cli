# Function Logic Map: `NewContext`

- Source: `internal/app/engine/engine.go` (454-647)
- Qualified: `NewContext`
- Revision: `current` — 편집 후 판(a218 GREEN, HEAD `7a5fc9add` + 작업 트리), `source_sha256` 8fa9190a93194878…
- AST evidence: `ast.json` — AST branches 19 · returns 14 · calls 46
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.

**역할.** 엔진 기동: 주문 경로 · audit 로그 · 게이트 상태 · 알림 해석 → 기동 audit(recordGateSettings + a197 행) → 계좌 · 저널 · 훅 · 게이트웨이 · Guardian · 인터록 → Context.

**a218 편집(반영 — design 근거).** D6: a197 RecordChange 뒤 같은 모양 · 같은 실패 의미(기록 못 하면 기동 거절, 문구는 그 행 이름 — r1 P3-5)의 `engine.exit_trailing_floor` RecordChange 한 갈래. a166 shapes.json 갱신(`analysis/render-hash/newcontext-shape-diff.txt`).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `cfg` | 로드된 설정 | NewOrderPath | audit 실패 → 기동 거절 |

불변식: audit 은 어떤 거절보다 먼저 기록, 기록 실패면 기동 거절.

## Branches and early returns

Exact AST return positions: 457:3, 464:3, 494:3, 500:3, 505:3, 516:3, 523:3, 533:3, 542:4, 561:3, 584:4, 606:3, 615:3, 617:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 456:2` | `if err != nil {` | 원문 참조(편집 후) | return(L457) | taken: `TestNewRefusesWithoutCredentials`, `TestNewRefusesIncompleteCredentials` 외 1 |
| B2 | `if at 463:2` | `if err != nil {` | 원문 참조(편집 후) | return(L464) | 시험 없음(본문 미실행) — 조건만 평가: `TestTheWholeExitPathEndToEnd`, `TestACrashBetweenArmingAndFillingResumesWithoutASecondOrder` |
| B3 | `if at 467:2` | `if clk == nil {` | 원문 참조(편집 후) | — | taken: `TestNewIgnoresOpenAPIConfigToggles`, `TestNewResolvesPathsFromConfigDir` 외 11 |
| B4 | `if at 481:2` | `if opts.Publisher != nil {` | 원문 참조(편집 후) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestTheWholeExitPathEndToEnd`, `TestACrashBetweenArmingAndFillingResumesWithoutASecondOrder` |
| B5 | `if at 489:2` | `if err := recordGateSettings(auditLog, gate, cfg.Engine.Adoption, notifications,` | 원문 참조(편집 후) | return(L494) | 시험 없음(본문 미실행) — 조건만 평가: `TestTheWholeExitPathEndToEnd`, `TestACrashBetweenArmingAndFillingResumesWithoutASecondOrder` |
| B6 | `if at 498:2` | `if _, err := auditLog.RecordChange(audit.ActionExternalOppositeBuyCancel, "engine.cancel_external_opposite_buy",` | 원문 참조(편집 후) | return(L500) | 시험 없음(본문 미실행) — 조건만 평가: `TestTheWholeExitPathEndToEnd`, `TestACrashBetweenArmingAndFillingResumesWithoutASecondOrder` |
| B7 | `if at 503:2` | `if _, err := auditLog.RecordChange(audit.ActionExitTrailingFloor, "engine.exit_trailing_floor",` | 원문 참조(편집 후) | return(L505) | 시험 없음(본문 미실행) — 조건만 평가: `TestTheWholeExitPathEndToEnd`, `TestACrashBetweenArmingAndFillingResumesWithoutASecondOrder` |
| B8 | `if at 515:2` | `if err != nil {` | 원문 참조(편집 후) | return(L516) | taken: `TestStartupRefusesWhenTheAccountCannotBeResolved` |
| B9 | `if at 522:2` | `if err != nil {` | 원문 참조(편집 후) | return(L523) | taken: `TestStartupRefusesOnADisallowedFilesystem` |
| B10 | `if at 531:2` | `if err := bindApplyHooks(jrn, tradeOutcomeRefusalSink(opts.Logger)); err != nil {` | 원문 참조(편집 후) | return(L533) | 시험 없음(본문 미실행) — 조건만 평가: `TestTheWholeExitPathEndToEnd`, `TestACrashBetweenArmingAndFillingResumesWithoutASecondOrder` |
| B11 | `if at 538:2` | `if opts.BudgetFactory != nil {` | 원문 참조(편집 후) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestTheWholeExitPathEndToEnd`, `TestACrashBetweenArmingAndFillingResumesWithoutASecondOrder` |
| B12 | `if at 540:3` | `if err != nil {` | 원문 참조(편집 후) | return(L542) | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B13 | `if at 559:2` | `if err != nil {` | 원문 참조(편집 후) | return(L561) | 시험 없음(본문 미실행) — 조건만 평가: `TestTheWholeExitPathEndToEnd`, `TestACrashBetweenArmingAndFillingResumesWithoutASecondOrder` |
| B14 | `if at 574:2` | `if gate.Enabled && guardian == nil && !opts.disableProductionGuardian {` | 원문 참조(편집 후) | — | taken: `TestA163TheAssembledObserverWritesItsLinesToTheDedicatedLogger`, `TestA163TheProductionAssemblyReadsTheLoadedToggle` 외 9 |
| B15 | `if at 576:3` | `if factory == nil {` | 원문 참조(편집 후) | — | taken: `TestA163TheAssembledObserverWritesItsLinesToTheDedicatedLogger`, `TestA163TheProductionAssemblyReadsTheLoadedToggle` 외 9 |
| B16 | `if at 582:3` | `if err != nil {` | 원문 참조(편집 후) | return(L584) | 시험 없음(본문 미실행) — 조건만 평가: `TestA163TheAssembledObserverWritesItsLinesToTheDedicatedLogger`, `TestA163TheProductionAssemblyReadsTheLoadedToggle` |
| B17 | `if at 604:2` | `if err != nil {` | 원문 참조(편집 후) | return(L606) | 시험 없음(본문 미실행) — 조건만 평가: `TestTheWholeExitPathEndToEnd`, `TestACrashBetweenArmingAndFillingResumesWithoutASecondOrder` |
| B18 | `if at 608:2` | `if !automation.RunsExitSide() { // a199: 청산 전용 기동도 Guardian 을 둠 — exit 관측이 그 위험 감소 발급을 씀` | 원문 참조(편집 후) | — | taken: `TestTheWholeExitPathEndToEnd`, `TestACrashBetweenArmingAndFillingResumesWithoutASecondOrder` 외 13 |
| B19 | `if at 613:2` | `if err != nil {` | 원문 참조(편집 후) | return(L615) | 시험 없음(본문 미실행) — 조건만 평가: `TestTheWholeExitPathEndToEnd`, `TestACrashBetweenArmingAndFillingResumesWithoutASecondOrder` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `NewOrderPath` | 기계 열거(post-edit) | 원문 L455 참조 | AST L455 |
| `openAuditLog` | 기계 열거(post-edit) | 원문 L462 참조 | AST L462 |
| `clock.System` | 기계 열거(post-edit) | 원문 L468 참조 | AST L468 |
| `newAutomationStatus` | 기계 열거(post-edit) | 원문 L472 참조 | AST L472 |
| `opts.protectionReadiness` | 기계 열거(post-edit) | 원문 L472 참조 | AST L472 |
| `resolveNotificationPublisher` | 기계 열거(post-edit) | 원문 L480 참조 | AST L480 |
| `recordGateSettings` | 기계 열거(post-edit) | 원문 L489 참조 | AST L489 |
| `fmt.Errorf` | 기계 열거(post-edit) | 원문 L494 참조 | AST L494 |
| `auditLog.RecordChange` | 기계 열거(post-edit) | 원문 L498 참조 | AST L498 |
| `strconv.FormatBool` | 기계 열거(post-edit) | 원문 L499 참조 | AST L499 |
| `resolveAccountRef` | 기계 열거(post-edit) | 원문 L514 참조 | AST L514 |
| `refuseStartup` | 기계 열거(post-edit) | 원문 L516 참조 | AST L516 |
| `openEngineJournal` | 기계 열거(post-edit) | 원문 L521 참조 | AST L521 |
| `bindApplyHooks` | 기계 열거(post-edit) | 원문 L531 참조 | AST L531 |
| `tradeOutcomeRefusalSink` | 기계 열거(post-edit) | 원문 L531 참조 | AST L531 |
| `jrn.Close` | 기계 열거(post-edit) | 원문 L532 참조 | AST L532 |
| `opts.BudgetFactory.Budget` | 기계 열거(post-edit) | 원문 L539 참조 | AST L539 |
| `buildGateway` | 기계 열거(post-edit) | 원문 L545 참조 | AST L545 |
| `protectionManifestPin` | 기계 열거(post-edit) | 원문 L553 참조 | AST L553 |
| `factory` | 기계 열거(post-edit) | 원문 L579 참조 | AST L579 |
| `runInterlock` | 기계 열거(post-edit) | 원문 L595 참조 | AST L595 |
| `engineOrderProof` | 기계 열거(post-edit) | 원문 L601 참조 | AST L601 |
| `clk.Now` | 기계 열거(post-edit) | 원문 L602 참조 | AST L602 |
| `automation.RunsExitSide` | 기계 열거(post-edit) | 원문 L608 참조 | AST L608 |
| `strategyprojection.NewStore` | 기계 열거(post-edit) | 원문 L612 참조 | AST L612 |
| `strategyprojection.DormantSnapshot` | 기계 열거(post-edit) | 원문 L612 참조 | AST L612 |
| `UTC` | 기계 열거(post-edit) | 원문 L612 참조 | AST L612 |
| `newExitLowerLimitBoard` | 기계 열거(post-edit) | 원문 L634 참조 | AST L634 |

## State mutations and fallbacks

- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문 · 호출 표와 소스의 a218 한글 주석이 정본. 편집 전 판은 git 이력(커밋 dc5a1e737).

## Safety conclusion

- Safe edit boundary: L499 와 계좌 해석(L507) 사이.
- High-risk impact: 간접(기동 audit).
