# Function Logic Map: `ExitObserver.workingSet`

- Source: `internal/app/engine/exitloop.go` (627-781)
- Qualified: `ExitObserver.workingSet`
- Revision: `current` — 편집 뒤 판(a221 3.3 작업 트리 — GREEN ed3696411 + 계약 시험 갱신), `source_sha256` 773dd80d289c48cd…
- AST evidence: `ast.json` — AST branches 29 · returns 3 · calls 38
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** 주기 작업 집합: 원장 Positions · OpenExitStateResults(오류 → return) → 포지션마다: 닫힘 · 수량 0(B5) · 미관리(B6 → Unmanaged · 알림) → markHeld(a090) → 전략 보호 대조(미채택 — 불일치면 진입 차단 래치 · 경보, 상태 없고 정책 없으면 continue) → 상태 없음이면 openState(실패 · 완료 → continue) → 손상(격리 쓰기 · refused) → 활성 격리(읽기 실패 continue · 재판정 대상 아님 → refused · 재판정 대상 → reJudge 표시 · 로그) → 정책 신원(오류 → 격리 쓰기 · refused) → a150 admitted floor 덮어쓰기(L759-769) → out. refused 는 뒤.

**a221 편집(실제 — GREEN · 3.3 diff).** D3-i: a150 admitted floor 덮어쓰기 블록(편집 전 L759-769)을 같은 의미의 `state, floorExpectedState := admittedFloorOverlay(p, state, protection)` 한 줄로 바꿈. continue · markHeld · unmarkHeld 위치 무변(a090 census 통과).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `positions` | 계좌의 저널 포지션 | Journal.Positions | 오류 → return nil, err |
| `stateResults` | 열린 exit 상태(+ Corruption) | Journal.OpenExitStateResults | 오류 → return nil, err |
| `protection` | 전략 보호(a150) 정책 · 위험 · 세대 | Journal.StrategyProtectionForPosition(미채택만) | 오류 · 불일치 → cycle.Err · 래치 · 경보 |
| `q, active` | 활성 격리 · 선택기 개정 | Journal.ActiveExitSnapshotQuarantine | 오류 → cycle.Err · continue |

불변식: exit 대상 포지션은 markHeld 뒤 모든 탈락이 a090 미관측으로 세어짐(a090 census 고정). 격리 행은 판정 행 뒤(경보 지연이 손절을 늦추지 않음). admitted floor 덮어쓰기는 메모리뿐(원장 무변).

## Branches and early returns

Exact AST return positions: 630:3, 634:3, 780:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 629:2` | `if err != nil {` | 원문 참조 | return(L630) | 시험 없음(본문 미실행) — 조건만 평가: `TestRunReportsAFailedCycle`, `TestRunSaysNothingAboutASuccessfulCycle` |
| B2 | `if at 633:2` | `if err != nil {` | 원문 참조 | return(L634) | 시험 없음(본문 미실행) — 조건만 평가: `TestRunReportsAFailedCycle`, `TestRunSaysNothingAboutASuccessfulCycle` |
| B3 | `range at 637:2` | `for _, result := range stateResults {` | 원문 참조 | — | taken: `TestRunReportsAFailedCycle`, `TestRunSaysNothingAboutASuccessfulCycle` 외 224 |
| B4 | `range at 642:2` | `for _, p := range positions {` | 원문 참조 | — | taken: `TestRunReportsAFailedCycle`, `TestRunSaysNothingAboutASuccessfulCycle` 외 282 |
| B5 | `if at 643:3` | `if p.State == journal.PositionClosed \|\| isZeroQuantity(p.Quantity) {` | 원문 참조 | — | taken: `TestA163AClosedPositionLeavesTheLatch`, `TestTheWholeExitPathEndToEnd` |
| B6 | `if at 646:3` | `if !p.ExitEligible() {` | 원문 참조 | — | taken: `TestAPositionWithNoEntryDecisionIsSkippedAndAlertedOnce` |
| B7 | `if at 660:3` | `if !p.Adopted() {` | 원문 참조 | — | taken: `TestRunReportsAFailedCycle`, `TestRunSaysNothingAboutASuccessfulCycle` 외 265 |
| B8 | `if at 663:4` | `if err == nil && !protection.Legacy && ok && result.Corruption == nil && !strategyProtectionMatchesExit(protection, p, state) {` | 원문 참조 | — | taken: `TestA150ExistingExitRemainsManagedWhenLatchFails`, `TestA150StopBreachUsesSellableFloorWhenLatchFails` 외 13 |
| B9 | `if at 666:4` | `if err != nil {` | 원문 참조 | — | taken: `TestA150ForeignGenerationDoesNotSeedButExistingExitSurvives`, `TestA150ExistingExitRemainsManagedWhenLatchFails` 외 16 |
| B10 | `if at 669:5` | `if campaign != "" {` | 원문 참조 | — | taken: `TestA150ForeignGenerationDoesNotSeedButExistingExitSurvives`, `TestA150ExistingExitRemainsManagedWhenLatchFails` 외 16 |
| B11 | `if at 670:6` | `if latchErr := o.opts.Journal.ReconcileStrategyProtection(ctx, campaign, p); latchErr != nil {` | 원문 참조 | — | taken: `TestA150ExistingExitRemainsManagedWhenLatchFails`, `TestA150StopBreachUsesSellableFloorWhenLatchFails` 외 1 |
| B12 | `if at 675:5` | `if cycle.Err == nil {` | 원문 참조 | — | taken: `TestA150ForeignGenerationDoesNotSeedButExistingExitSurvives`, `TestA150ExistingExitRemainsManagedWhenLatchFails` 외 16 |
| B13 | `if at 679:5` | `if !ok && protection.Policy == nil {` | 원문 참조 | — | taken: `TestA150ForeignGenerationDoesNotSeedButExistingExitSurvives`, `TestA150UnrecoverablePositionIsCountedAndWarned` |
| B14 | `if at 686:3` | `if !ok {` | 원문 참조 | — | taken: `TestA087EligibleLowerLimitReachesPlaceIntentAsLimit`, `TestA087DormantBoardKeepsLegacyPlaceIntent` 외 203 |
| B15 | `if at 688:4` | `if err != nil {` | 원문 참조 | — | 시험 없음(본문 미실행) — 조건만 평가: `TestA087EligibleLowerLimitReachesPlaceIntentAsLimit`, `TestA087DormantBoardKeepsLegacyPlaceIntent` |
| B16 | `if at 689:5` | `if cycle.Err == nil {` | 원문 참조 | — | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B17 | `if at 694:4` | `if opened.PositionID == "" {` | 원문 참조 | — | 시험 없음(본문 미실행) — 조건만 평가: `TestA087EligibleLowerLimitReachesPlaceIntentAsLimit`, `TestA087DormantBoardKeepsLegacyPlaceIntent` |
| B18 | `if at 705:3` | `if result.Corruption != nil {` | 원문 참조 | — | taken: `TestACorruptSnapshotQuarantineIsAnnouncedWhenItIsCreated`, `TestCorruptPositionAlertCannotDelayAnotherEmergencyExit` |
| B19 | `if at 708:4` | `if qerr != nil {` | 원문 참조 | — | 시험 없음(본문 미실행) — 조건만 평가: `TestACorruptSnapshotQuarantineIsAnnouncedWhenItIsCreated`, `TestCorruptPositionAlertCannotDelayAnotherEmergencyExit` |
| B20 | `if at 709:5` | `if cycle.Err == nil {` | 원문 참조 | — | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B21 | `if at 719:3` | `if q, active, qerr := o.opts.Journal.ActiveExitSnapshotQuarantine(ctx, p.ID, p.InstanceSeq); qerr != nil {` | 원문 참조 | — | 시험 없음(본문 미실행) — 조건만 평가: `TestRunReportsAFailedCycle`, `TestRunSaysNothingAboutASuccessfulCycle` |
| B22 | `else at 724:10` | `} else if active && !q.NeedsReJudgement() {` | 원문 참조 | — | taken: `TestAnAlreadyActiveQuarantineIsNotAnnouncedAgain`, `TestAQuarantineIsAnnouncedOnceAcrossBothPaths` 외 2 |
| B23 | `if at 720:4` | `if cycle.Err == nil {` | 원문 참조 | — | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B24 | `if at 724:10` | `} else if active && !q.NeedsReJudgement() {` | 원문 참조 | — | taken: `TestAnAlreadyActiveQuarantineIsNotAnnouncedAgain`, `TestAQuarantineIsAnnouncedOnceAcrossBothPaths` 외 2 |
| B25 | `else at 728:10` | `} else if active {` | 원문 참조 | — | taken: `TestASupersededQuarantineIsReJudgedAndReleased`, `TestTheReJudgementRetryIsSpentByTheAttempt` 외 5 |
| B26 | `if at 728:10` | `} else if active {` | 원문 참조 | — | taken: `TestASupersededQuarantineIsReJudgedAndReleased`, `TestTheReJudgementRetryIsSpentByTheAttempt` 외 5 |
| B27 | `if at 752:3` | `if identityErr != nil {` | 원문 참조 | — | taken: `TestALegacyIdentityQuarantineIsAnnouncedWhenItIsCreated`, `TestAQuarantineAnnouncementCarriesItsIdentity` 외 3 |
| B28 | `if at 755:4` | `if qerr != nil {` | 원문 참조 | — | 시험 없음(본문 미실행) — 조건만 평가: `TestALegacyIdentityQuarantineIsAnnouncedWhenItIsCreated`, `TestAQuarantineAnnouncementCarriesItsIdentity` |
| B29 | `if at 756:5` | `if cycle.Err == nil {` | 원문 참조 | return(L780) | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `o.opts.Journal.Positions` | 기계 열거(post-edit) | 원문 L628 참조 | AST L628 |
| `o.opts.Journal.OpenExitStateResults` | 기계 열거(post-edit) | 원문 L632 참조 | AST L632 |
| `make` | 기계 열거(post-edit) | 원문 L636 참조 | AST L636 |
| `len` | 기계 열거(post-edit) | 원문 L636 참조 | AST L636 |
| `isZeroQuantity` | 기계 열거(post-edit) | 원문 L643 참조 | AST L643 |
| `p.ExitEligible` | 기계 열거(post-edit) | 원문 L646 참조 | AST L646 |
| `o.alertUnmanaged` | 기계 열거(post-edit) | 원문 L652 참조 | AST L652 |
| `o.markHeld` | 기계 열거(post-edit) | 원문 L656 참조 | AST L656 |
| `p.Adopted` | 기계 열거(post-edit) | 원문 L660 참조 | AST L660 |
| `o.opts.Journal.StrategyProtectionForPosition` | 기계 열거(post-edit) | 원문 L662 참조 | AST L662 |
| `strategyProtectionMatchesExit` | 기계 열거(post-edit) | 원문 L663 참조 | AST L663 |
| `errors.New` | 기계 열거(post-edit) | 원문 L664 참조 | AST L664 |
| `o.opts.Journal.ReconcileStrategyProtection` | 기계 열거(post-edit) | 원문 L670 참조 | AST L670 |
| `fmt.Errorf` | 기계 열거(post-edit) | 원문 L672 참조 | AST L672 |
| `o.queueStrategyProtectionAlert` | 기계 열거(post-edit) | 원문 L678 참조 | AST L678 |
| `int64` | 기계 열거(post-edit) | 원문 L685 참조 | AST L685 |
| `o.openState` | 기계 열거(post-edit) | 원문 L687 참조 | AST L687 |
| `o.unmarkHeld` | 기계 열거(post-edit) | 원문 L696 참조 | AST L696 |
| `o.opts.Journal.QuarantineExitSnapshot` | 기계 열거(post-edit) | 원문 L706 참조 | AST L706 |
| `result.Corruption.Error` | 기계 열거(post-edit) | 원문 L707 참조 | AST L707 |
| `append` | 기계 열거(post-edit) | 원문 L714 참조 | AST L714 |
| `o.announceQuarantine` | 기계 열거(post-edit) | 원문 L716 참조 | AST L716 |
| `o.opts.Journal.ActiveExitSnapshotQuarantine` | 기계 열거(post-edit) | 원문 L719 참조 | AST L719 |
| `q.NeedsReJudgement` | 기계 열거(post-edit) | 원문 L724 참조 | AST L724 |
| `o.log` | 기계 열거(post-edit) | 원문 L742 참조 | AST L742 |
| `managedPolicyIdentity` | 기계 열거(post-edit) | 원문 L751 참조 | AST L751 |
| `identityErr.Error` | 기계 열거(post-edit) | 원문 L754 참조 | AST L754 |
| `admittedFloorOverlay` | 기계 열거(post-edit) | 원문 L770 참조 | AST L770 |

## State mutations and fallbacks

- 이 번들은 편집 뒤 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a221 이 더한 것은 위 「a221 편집(실제)」 문단.

## Safety conclusion

- Safe edit boundary: L759-769 덮어쓰기 블록을 같은 의미의 헬퍼 호출로 바꾸는 것만(D3-i).
- High-risk impact: yes(손절 판정 입력 — 보호선 baseline).
