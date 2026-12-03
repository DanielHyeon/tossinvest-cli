# Function Logic Map: `NewContext`

- Source: `internal/app/engine/engine.go` (452-640)
- Qualified: `NewContext`
- Revision: `current` — 편집 전 판(Go 소스 = base `bad2ba5f5` 와 같은 바이트), `source_sha256` e22abfbdb6d04749…
- AST evidence: `ast.json` — AST branches 18 · returns 13 · calls 43
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** 엔진 기동: 주문 경로 · audit 로그 · 게이트 상태 · 알림 해석 → 기동 audit(recordGateSettings + a197 행) → 계좌 · 저널 · 훅 · 게이트웨이 · Guardian · 인터록 → Context.

**a218 편집 예정(design · edit-surface).** D6(개정 — a197 선례): a197 RecordChange(L496-499) 뒤에 같은 모양 · 같은 실패 의미(기록 못 하면 기동 거절)의 `engine.exit_trailing_floor` RecordChange 한 갈래. a166 shapes.json 의 NewContext 값 갱신 필요.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `cfg` | 로드된 설정 | NewOrderPath | audit 실패 → 기동 거절 |

불변식: audit 은 어떤 거절보다 먼저 기록, 기록 실패면 기동 거절.

## Branches and early returns

Exact AST return positions: 455:3, 462:3, 492:3, 498:3, 509:3, 516:3, 526:3, 535:4, 554:3, 577:4, 599:3, 608:3, 610:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 454:2` | `if err != nil {` | 원문 참조(편집 전) | return(L455) | taken: `TestNewRefusesWithoutCredentials`, `TestNewRefusesIncompleteCredentials` 외 1 |
| B2 | `if at 461:2` | `if err != nil {` | 원문 참조(편집 전) | return(L462) | 시험 없음(본문 미실행) — 조건만 평가: `TestTheWholeExitPathEndToEnd`, `TestACrashBetweenArmingAndFillingResumesWithoutASecondOrder` |
| B3 | `if at 465:2` | `if clk == nil {` | 원문 참조(편집 전) | — | taken: `TestNewIgnoresOpenAPIConfigToggles`, `TestNewResolvesPathsFromConfigDir` 외 11 |
| B4 | `if at 479:2` | `if opts.Publisher != nil {` | 원문 참조(편집 전) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestTheWholeExitPathEndToEnd`, `TestACrashBetweenArmingAndFillingResumesWithoutASecondOrder` |
| B5 | `if at 487:2` | `if err := recordGateSettings(auditLog, gate, cfg.Engine.Adoption, notifications,` | 원문 참조(편집 전) | return(L492) | 시험 없음(본문 미실행) — 조건만 평가: `TestTheWholeExitPathEndToEnd`, `TestACrashBetweenArmingAndFillingResumesWithoutASecondOrder` |
| B6 | `if at 496:2` | `if _, err := auditLog.RecordChange(audit.ActionExternalOppositeBuyCancel, "engine.cancel_external_opposite_buy",` | 원문 참조(편집 전) | return(L498) | 시험 없음(본문 미실행) — 조건만 평가: `TestTheWholeExitPathEndToEnd`, `TestACrashBetweenArmingAndFillingResumesWithoutASecondOrder` |
| B7 | `if at 508:2` | `if err != nil {` | 원문 참조(편집 전) | return(L509) | taken: `TestStartupRefusesWhenTheAccountCannotBeResolved` |
| B8 | `if at 515:2` | `if err != nil {` | 원문 참조(편집 전) | return(L516) | taken: `TestStartupRefusesOnADisallowedFilesystem` |
| B9 | `if at 524:2` | `if err := bindApplyHooks(jrn, tradeOutcomeRefusalSink(opts.Logger)); err != nil {` | 원문 참조(편집 전) | return(L526) | 시험 없음(본문 미실행) — 조건만 평가: `TestTheWholeExitPathEndToEnd`, `TestACrashBetweenArmingAndFillingResumesWithoutASecondOrder` |
| B10 | `if at 531:2` | `if opts.BudgetFactory != nil {` | 원문 참조(편집 전) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestTheWholeExitPathEndToEnd`, `TestACrashBetweenArmingAndFillingResumesWithoutASecondOrder` |
| B11 | `if at 533:3` | `if err != nil {` | 원문 참조(편집 전) | return(L535) | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B12 | `if at 552:2` | `if err != nil {` | 원문 참조(편집 전) | return(L554) | 시험 없음(본문 미실행) — 조건만 평가: `TestTheWholeExitPathEndToEnd`, `TestACrashBetweenArmingAndFillingResumesWithoutASecondOrder` |
| B13 | `if at 567:2` | `if gate.Enabled && guardian == nil && !opts.disableProductionGuardian {` | 원문 참조(편집 전) | — | taken: `TestA163TheAssembledObserverWritesItsLinesToTheDedicatedLogger`, `TestA163TheProductionAssemblyReadsTheLoadedToggle` 외 7 |
| B14 | `if at 569:3` | `if factory == nil {` | 원문 참조(편집 전) | — | taken: `TestA163TheAssembledObserverWritesItsLinesToTheDedicatedLogger`, `TestA163TheProductionAssemblyReadsTheLoadedToggle` 외 7 |
| B15 | `if at 575:3` | `if err != nil {` | 원문 참조(편집 전) | return(L577) | 시험 없음(본문 미실행) — 조건만 평가: `TestA163TheAssembledObserverWritesItsLinesToTheDedicatedLogger`, `TestA163TheProductionAssemblyReadsTheLoadedToggle` |
| B16 | `if at 597:2` | `if err != nil {` | 원문 참조(편집 전) | return(L599) | 시험 없음(본문 미실행) — 조건만 평가: `TestTheWholeExitPathEndToEnd`, `TestACrashBetweenArmingAndFillingResumesWithoutASecondOrder` |
| B17 | `if at 601:2` | `if !automation.RunsExitSide() { // a199: 청산 전용 기동도 Guardian 을 둠 — exit 관측이 그 위험 감소 발급을 씀` | 원문 참조(편집 전) | — | taken: `TestTheWholeExitPathEndToEnd`, `TestACrashBetweenArmingAndFillingResumesWithoutASecondOrder` 외 13 |
| B18 | `if at 606:2` | `if err != nil {` | 원문 참조(편집 전) | return(L608) | 시험 없음(본문 미실행) — 조건만 평가: `TestTheWholeExitPathEndToEnd`, `TestACrashBetweenArmingAndFillingResumesWithoutASecondOrder` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `NewOrderPath` | 기계 열거(pre-edit) | 원문 L453 참조 | AST L453 |
| `openAuditLog` | 기계 열거(pre-edit) | 원문 L460 참조 | AST L460 |
| `clock.System` | 기계 열거(pre-edit) | 원문 L466 참조 | AST L466 |
| `newAutomationStatus` | 기계 열거(pre-edit) | 원문 L470 참조 | AST L470 |
| `opts.protectionReadiness` | 기계 열거(pre-edit) | 원문 L470 참조 | AST L470 |
| `resolveNotificationPublisher` | 기계 열거(pre-edit) | 원문 L478 참조 | AST L478 |
| `recordGateSettings` | 기계 열거(pre-edit) | 원문 L487 참조 | AST L487 |
| `fmt.Errorf` | 기계 열거(pre-edit) | 원문 L492 참조 | AST L492 |
| `auditLog.RecordChange` | 기계 열거(pre-edit) | 원문 L496 참조 | AST L496 |
| `strconv.FormatBool` | 기계 열거(pre-edit) | 원문 L497 참조 | AST L497 |
| `resolveAccountRef` | 기계 열거(pre-edit) | 원문 L507 참조 | AST L507 |
| `refuseStartup` | 기계 열거(pre-edit) | 원문 L509 참조 | AST L509 |
| `openEngineJournal` | 기계 열거(pre-edit) | 원문 L514 참조 | AST L514 |
| `bindApplyHooks` | 기계 열거(pre-edit) | 원문 L524 참조 | AST L524 |
| `tradeOutcomeRefusalSink` | 기계 열거(pre-edit) | 원문 L524 참조 | AST L524 |
| `jrn.Close` | 기계 열거(pre-edit) | 원문 L525 참조 | AST L525 |
| `opts.BudgetFactory.Budget` | 기계 열거(pre-edit) | 원문 L532 참조 | AST L532 |
| `buildGateway` | 기계 열거(pre-edit) | 원문 L538 참조 | AST L538 |
| `protectionManifestPin` | 기계 열거(pre-edit) | 원문 L546 참조 | AST L546 |
| `factory` | 기계 열거(pre-edit) | 원문 L572 참조 | AST L572 |
| `runInterlock` | 기계 열거(pre-edit) | 원문 L588 참조 | AST L588 |
| `engineOrderProof` | 기계 열거(pre-edit) | 원문 L594 참조 | AST L594 |
| `clk.Now` | 기계 열거(pre-edit) | 원문 L595 참조 | AST L595 |
| `automation.RunsExitSide` | 기계 열거(pre-edit) | 원문 L601 참조 | AST L601 |
| `strategyprojection.NewStore` | 기계 열거(pre-edit) | 원문 L605 참조 | AST L605 |
| `strategyprojection.DormantSnapshot` | 기계 열거(pre-edit) | 원문 L605 참조 | AST L605 |
| `UTC` | 기계 열거(pre-edit) | 원문 L605 참조 | AST L605 |
| `newExitLowerLimitBoard` | 기계 열거(pre-edit) | 원문 L627 참조 | AST L627 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a218 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: L499 와 계좌 해석(L507) 사이.
- High-risk impact: 간접(기동 audit).
