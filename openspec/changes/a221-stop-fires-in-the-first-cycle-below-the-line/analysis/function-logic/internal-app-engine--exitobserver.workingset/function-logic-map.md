# Function Logic Map: `ExitObserver.workingSet`

- Source: `internal/app/engine/exitloop.go` (620-780)
- Qualified: `ExitObserver.workingSet`
- Revision: `current` — 편집 전 판(Go 소스 = base `412636f8d` 와 같은 바이트), `source_sha256` 4d7dd7832ada25a3…
- AST evidence: `ast.json` — AST branches 31 · returns 3 · calls 38
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** 주기 작업 집합: 원장 Positions · OpenExitStateResults(오류 → return) → 포지션마다: 닫힘 · 수량 0(B5) · 미관리(B6 → Unmanaged · 알림) → markHeld(a090) → 전략 보호 대조(미채택 — 불일치면 진입 차단 래치 · 경보, 상태 없고 정책 없으면 continue) → 상태 없음이면 openState(실패 · 완료 → continue) → 손상(격리 쓰기 · refused) → 활성 격리(읽기 실패 continue · 재판정 대상 아님 → refused · 재판정 대상 → reJudge 표시 · 로그) → 정책 신원(오류 → 격리 쓰기 · refused) → a150 admitted floor 덮어쓰기(L759-769) → out. refused 는 뒤.

**a221 편집 예정(design · edit-surface).** design D3(529e7d7ba): 전체 재호출 금지, 그 포지션만 읽되 자격 유도는 같은 것을 재사용. edit-surface §3 권고 D3-i: 부수효과 없는 a150 덮어쓰기 블록(L759-769)만 순수 헬퍼로 빼서 workingSet 과 새 단일 포지션 읽기가 함께 부름 — workingSet 편집은 그 블록 한 곳(continue · markHeld · unmarkHeld 위치 무변 → a090 census 키 무변). 나머지 자격 판정은 이미 함수(isZeroQuantity · ExitEligible · strategyProtectionMatchesExit · NeedsReJudgement · managedPolicyIdentity)라 그대로 재사용. Manager 가 D3-ii(포지션 본문 전체 판정/행동 분리)를 고르면 이 번들의 편집 범위가 루프 전체로 커지고 a090 census 가 깨짐(edit-surface §3).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `positions` | 계좌의 저널 포지션 | Journal.Positions | 오류 → return nil, err |
| `stateResults` | 열린 exit 상태(+ Corruption) | Journal.OpenExitStateResults | 오류 → return nil, err |
| `protection` | 전략 보호(a150) 정책 · 위험 · 세대 | Journal.StrategyProtectionForPosition(미채택만) | 오류 · 불일치 → cycle.Err · 래치 · 경보 |
| `q, active` | 활성 격리 · 선택기 개정 | Journal.ActiveExitSnapshotQuarantine | 오류 → cycle.Err · continue |

불변식: exit 대상 포지션은 markHeld 뒤 모든 탈락이 a090 미관측으로 세어짐(a090 census 고정). 격리 행은 판정 행 뒤(경보 지연이 손절을 늦추지 않음). admitted floor 덮어쓰기는 메모리뿐(원장 무변).

## Branches and early returns

Exact AST return positions: 623:3, 627:3, 779:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 622:2` | `if err != nil {` | 원문 참조(편집 전) | return(L623) | 시험 없음(본문 미실행) — 조건만 평가: `TestRunReportsAFailedCycle`, `TestRunSaysNothingAboutASuccessfulCycle` |
| B2 | `if at 626:2` | `if err != nil {` | 원문 참조(편집 전) | return(L627) | 시험 없음(본문 미실행) — 조건만 평가: `TestRunReportsAFailedCycle`, `TestRunSaysNothingAboutASuccessfulCycle` |
| B3 | `range at 630:2` | `for _, result := range stateResults {` | 원문 참조(편집 전) | — | taken: `TestRunReportsAFailedCycle`, `TestRunSaysNothingAboutASuccessfulCycle` 외 209 |
| B4 | `range at 635:2` | `for _, p := range positions {` | 원문 참조(편집 전) | — | taken: `TestRunReportsAFailedCycle`, `TestRunSaysNothingAboutASuccessfulCycle` 외 267 |
| B5 | `if at 636:3` | `if p.State == journal.PositionClosed \|\| isZeroQuantity(p.Quantity) {` | 원문 참조(편집 전) | — | taken: `TestA163AClosedPositionLeavesTheLatch`, `TestTheWholeExitPathEndToEnd` |
| B6 | `if at 639:3` | `if !p.ExitEligible() {` | 원문 참조(편집 전) | — | taken: `TestAPositionWithNoEntryDecisionIsSkippedAndAlertedOnce` |
| B7 | `if at 653:3` | `if !p.Adopted() {` | 원문 참조(편집 전) | — | taken: `TestRunReportsAFailedCycle`, `TestRunSaysNothingAboutASuccessfulCycle` 외 250 |
| B8 | `if at 656:4` | `if err == nil && !protection.Legacy && ok && result.Corruption == nil && !strategyProtectionMatchesExit(protection, p, state) {` | 원문 참조(편집 전) | — | taken: `TestA150ExistingExitRemainsManagedWhenLatchFails`, `TestA150StopBreachUsesSellableFloorWhenLatchFails` 외 13 |
| B9 | `if at 659:4` | `if err != nil {` | 원문 참조(편집 전) | — | taken: `TestA150ForeignGenerationDoesNotSeedButExistingExitSurvives`, `TestA150ExistingExitRemainsManagedWhenLatchFails` 외 16 |
| B10 | `if at 662:5` | `if campaign != "" {` | 원문 참조(편집 전) | — | taken: `TestA150ForeignGenerationDoesNotSeedButExistingExitSurvives`, `TestA150ExistingExitRemainsManagedWhenLatchFails` 외 16 |
| B11 | `if at 663:6` | `if latchErr := o.opts.Journal.ReconcileStrategyProtection(ctx, campaign, p); latchErr != nil {` | 원문 참조(편집 전) | — | taken: `TestA150ExistingExitRemainsManagedWhenLatchFails`, `TestA150StopBreachUsesSellableFloorWhenLatchFails` 외 1 |
| B12 | `if at 668:5` | `if cycle.Err == nil {` | 원문 참조(편집 전) | — | taken: `TestA150ForeignGenerationDoesNotSeedButExistingExitSurvives`, `TestA150ExistingExitRemainsManagedWhenLatchFails` 외 16 |
| B13 | `if at 672:5` | `if !ok && protection.Policy == nil {` | 원문 참조(편집 전) | — | taken: `TestA150ForeignGenerationDoesNotSeedButExistingExitSurvives`, `TestA150UnrecoverablePositionIsCountedAndWarned` |
| B14 | `if at 679:3` | `if !ok {` | 원문 참조(편집 전) | — | taken: `TestA087EligibleLowerLimitReachesPlaceIntentAsLimit`, `TestA087DormantBoardKeepsLegacyPlaceIntent` 외 188 |
| B15 | `if at 681:4` | `if err != nil {` | 원문 참조(편집 전) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestA087EligibleLowerLimitReachesPlaceIntentAsLimit`, `TestA087DormantBoardKeepsLegacyPlaceIntent` |
| B16 | `if at 682:5` | `if cycle.Err == nil {` | 원문 참조(편집 전) | — | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B17 | `if at 687:4` | `if opened.PositionID == "" {` | 원문 참조(편집 전) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestA087EligibleLowerLimitReachesPlaceIntentAsLimit`, `TestA087DormantBoardKeepsLegacyPlaceIntent` |
| B18 | `if at 698:3` | `if result.Corruption != nil {` | 원문 참조(편집 전) | — | taken: `TestACorruptSnapshotQuarantineIsAnnouncedWhenItIsCreated`, `TestCorruptPositionAlertCannotDelayAnotherEmergencyExit` |
| B19 | `if at 701:4` | `if qerr != nil {` | 원문 참조(편집 전) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestACorruptSnapshotQuarantineIsAnnouncedWhenItIsCreated`, `TestCorruptPositionAlertCannotDelayAnotherEmergencyExit` |
| B20 | `if at 702:5` | `if cycle.Err == nil {` | 원문 참조(편집 전) | — | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B21 | `if at 712:3` | `if q, active, qerr := o.opts.Journal.ActiveExitSnapshotQuarantine(ctx, p.ID, p.InstanceSeq); qerr != nil {` | 원문 참조(편집 전) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestRunReportsAFailedCycle`, `TestRunSaysNothingAboutASuccessfulCycle` |
| B22 | `else at 717:10` | `} else if active && !q.NeedsReJudgement() {` | 원문 참조(편집 전) | — | taken: `TestAnAlreadyActiveQuarantineIsNotAnnouncedAgain`, `TestAQuarantineIsAnnouncedOnceAcrossBothPaths` 외 2 |
| B23 | `if at 713:4` | `if cycle.Err == nil {` | 원문 참조(편집 전) | — | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B24 | `if at 717:10` | `} else if active && !q.NeedsReJudgement() {` | 원문 참조(편집 전) | — | taken: `TestAnAlreadyActiveQuarantineIsNotAnnouncedAgain`, `TestAQuarantineIsAnnouncedOnceAcrossBothPaths` 외 2 |
| B25 | `else at 721:10` | `} else if active {` | 원문 참조(편집 전) | — | taken: `TestASupersededQuarantineIsReJudgedAndReleased`, `TestTheReJudgementRetryIsSpentByTheAttempt` 외 4 |
| B26 | `if at 721:10` | `} else if active {` | 원문 참조(편집 전) | — | taken: `TestASupersededQuarantineIsReJudgedAndReleased`, `TestTheReJudgementRetryIsSpentByTheAttempt` 외 4 |
| B27 | `if at 745:3` | `if identityErr != nil {` | 원문 참조(편집 전) | — | taken: `TestALegacyIdentityQuarantineIsAnnouncedWhenItIsCreated`, `TestAQuarantineAnnouncementCarriesItsIdentity` 외 3 |
| B28 | `if at 748:4` | `if qerr != nil {` | 원문 참조(편집 전) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestALegacyIdentityQuarantineIsAnnouncedWhenItIsCreated`, `TestAQuarantineAnnouncementCarriesItsIdentity` |
| B29 | `if at 749:5` | `if cycle.Err == nil {` | 원문 참조(편집 전) | — | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B30 | `if at 763:3` | `if protection.Policy != nil && protection.PositionGeneration == p.InstanceSeq {` | 원문 참조(편집 전) | — | taken: `TestA150ExitSeedsAdmittedPolicyAfterConfigurationChange`, `TestA150RestartAfterLatchSeedsAdmittedExit` 외 19 |
| B31 | `if at 764:4` | `if cmp, compareErr := riskcalc.CompareDecimal(protection.Risk.StopPrice, state.Baseline); compareErr == nil && cmp > 0 {` | 원문 참조(편집 전) | return(L779) | taken: `TestA150MismatchedStopCannotWeakenAdmittedProtection`, `TestA150RaisedFloorPersistsAcrossRestartAndPendingSell` 외 10 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `o.opts.Journal.Positions` | 기계 열거(pre-edit) | 원문 L621 참조 | AST L621 |
| `o.opts.Journal.OpenExitStateResults` | 기계 열거(pre-edit) | 원문 L625 참조 | AST L625 |
| `make` | 기계 열거(pre-edit) | 원문 L629 참조 | AST L629 |
| `len` | 기계 열거(pre-edit) | 원문 L629 참조 | AST L629 |
| `isZeroQuantity` | 기계 열거(pre-edit) | 원문 L636 참조 | AST L636 |
| `p.ExitEligible` | 기계 열거(pre-edit) | 원문 L639 참조 | AST L639 |
| `o.alertUnmanaged` | 기계 열거(pre-edit) | 원문 L645 참조 | AST L645 |
| `o.markHeld` | 기계 열거(pre-edit) | 원문 L649 참조 | AST L649 |
| `p.Adopted` | 기계 열거(pre-edit) | 원문 L653 참조 | AST L653 |
| `o.opts.Journal.StrategyProtectionForPosition` | 기계 열거(pre-edit) | 원문 L655 참조 | AST L655 |
| `strategyProtectionMatchesExit` | 기계 열거(pre-edit) | 원문 L656 참조 | AST L656 |
| `errors.New` | 기계 열거(pre-edit) | 원문 L657 참조 | AST L657 |
| `o.opts.Journal.ReconcileStrategyProtection` | 기계 열거(pre-edit) | 원문 L663 참조 | AST L663 |
| `fmt.Errorf` | 기계 열거(pre-edit) | 원문 L665 참조 | AST L665 |
| `o.queueStrategyProtectionAlert` | 기계 열거(pre-edit) | 원문 L671 참조 | AST L671 |
| `int64` | 기계 열거(pre-edit) | 원문 L678 참조 | AST L678 |
| `o.openState` | 기계 열거(pre-edit) | 원문 L680 참조 | AST L680 |
| `o.unmarkHeld` | 기계 열거(pre-edit) | 원문 L689 참조 | AST L689 |
| `o.opts.Journal.QuarantineExitSnapshot` | 기계 열거(pre-edit) | 원문 L699 참조 | AST L699 |
| `result.Corruption.Error` | 기계 열거(pre-edit) | 원문 L700 참조 | AST L700 |
| `append` | 기계 열거(pre-edit) | 원문 L707 참조 | AST L707 |
| `o.announceQuarantine` | 기계 열거(pre-edit) | 원문 L709 참조 | AST L709 |
| `o.opts.Journal.ActiveExitSnapshotQuarantine` | 기계 열거(pre-edit) | 원문 L712 참조 | AST L712 |
| `q.NeedsReJudgement` | 기계 열거(pre-edit) | 원문 L717 참조 | AST L717 |
| `o.log` | 기계 열거(pre-edit) | 원문 L735 참조 | AST L735 |
| `managedPolicyIdentity` | 기계 열거(pre-edit) | 원문 L744 참조 | AST L744 |
| `identityErr.Error` | 기계 열거(pre-edit) | 원문 L747 참조 | AST L747 |
| `riskcalc.CompareDecimal` | 기계 열거(pre-edit) | 원문 L764 참조 | AST L764 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a221 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: L759-769 덮어쓰기 블록을 같은 의미의 헬퍼 호출로 바꾸는 것만(D3-i).
- High-risk impact: yes(손절 판정 입력 — 보호선 baseline).
