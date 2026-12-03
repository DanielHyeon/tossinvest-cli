# Function Logic Map: `Journal.recordExitJudgementTx`

- Source: `internal/journal/exit_state.go` (401-666)
- Qualified: `Journal.recordExitJudgementTx`
- Revision: `current` — 편집 후 판(a217 GREEN, HEAD `2608df408` + 작업 트리), `source_sha256` 95e8789d74f8f295…
- AST evidence: `ast.json` — AST branches 60 · returns 36 · calls 78
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.

**역할.** 엔진 판정 하나를 한 tx 로 기록: 입력 검증 → 행 읽기 → floor 비교(floor 후보만) → 완료 · generation · lifecycle 확인 → 중복 decision → (스냅숏 경로) 회복 선택 · (legacy) 단조 → exit_states UPDATE(스냅숏 경로는 policy 열까지) → 무장 → 이벤트 → commit.

**a217 편집(반영 — design 근거).** M2: lifecycle SELECT 에 version 을 더하고(행 없음 = 0), generation 검사 바로 뒤에 `judgement.LifecycleVersion != nil && *… != 현재` 면 ErrExitLifecycleStale 로 거부하는 갈래 하나.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `judgement.Provenance.Policy` | 판정 스냅숏의 정책 identity | 엔진 `ExitObserver.record` | 현재 행과 비교 안 함(편집 전) |
| `judgement.LifecycleGeneration` | 현재 exit · lifecycle generation | 엔진 | B20 · B24 → ErrExitLifecycleStale |
| exit_states 행 | `scanExitProgress`(policy identity 열 없음) | tx 안 읽기 | B11 → 오류 |

불변식: 쓰기는 한 tx. 스냅숏 경로는 `SelectRecoverySnapshot` 이 고른 후보를 통째로 씀(B44, policy 열 포함). legacy 경로만 notBelow(B29-B31).

## Branches and early returns

Exact AST return positions: 405:3, 408:3, 411:3, 415:4, 418:4, 423:4, 432:4, 440:3, 446:3, 458:4, 462:4, 465:4, 469:3, 476:3, 488:3, 491:3, 497:3, 501:3, 513:4, 516:4, 525:4, 528:4, 551:5, 555:5, 558:5, 560:4, 568:4, 599:4, 615:3, 618:3, 626:4, 629:4, 643:3, 646:3, 649:3, 665:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 404:2` | `if id == "" {` | 원문 참조(편집 후) | return(L405) | 시험 없음(본문 미실행) — 조건만 평가: `TestLateOldGenerationJudgementIsQuarantined`, `TestAJudgementAdvancesTheStateAndAppendsAnEvent` |
| B2 | `if at 407:2` | `if err := judgement.Provenance.validate(); err != nil {` | 원문 참조(편집 후) | return(L408) | 시험 없음(본문 미실행) — 조건만 평가: `TestLateOldGenerationJudgementIsQuarantined`, `TestAJudgementAdvancesTheStateAndAppendsAnEvent` |
| B3 | `if at 410:2` | `if judgement.Provenance.zero() && strings.TrimSpace(judgement.ArmSuppressedReason) != "" {` | 원문 참조(편집 후) | return(L411) | taken: `TestLegacyJudgementRejectsEveryArmSuppressionReason` |
| B4 | `if at 413:2` | `if judgement.Proposal != nil {` | 원문 참조(편집 후) | — | taken: `TestArmingRecordsTheProposalBeforeItIsSubmitted`, `TestASecondProposalIsRefusedWhileOneIsOutstanding` 외 15 |
| B5 | `if at 414:3` | `if err := validateProposal(*judgement.Proposal); err != nil {` | 원문 참조(편집 후) | return(L415) | taken: `TestAStateOnlyPromotionCannotBeArmed` |
| B6 | `if at 417:3` | `if err := judgement.Proposal.Provenance.validate(); err != nil {` | 원문 참조(편집 후) | return(L418) | 시험 없음(본문 미실행) — 조건만 평가: `TestArmingRecordsTheProposalBeforeItIsSubmitted`, `TestASecondProposalIsRefusedWhileOneIsOutstanding` |
| B7 | `if at 420:3` | `if judgement.Provenance.zero() != judgement.Proposal.Provenance.zero() \|\|` | 원문 참조(편집 후) | return(L423) | 시험 없음(본문 미실행) — 조건만 평가: `TestArmingRecordsTheProposalBeforeItIsSubmitted`, `TestASecondProposalIsRefusedWhileOneIsOutstanding` |
| B8 | `if at 427:2` | `if !judgement.Provenance.zero() {` | 원문 참조(편집 후) | — | taken: `TestExitSnapshotPersistsWholeRecoveryCandidates`, `TestSavedMonotoneRecoveryCannotArmRecomputedOrder` 외 31 |
| B9 | `if at 431:3` | `if err := validateJudgementSnapshot(id, judgement, candidate); err != nil {` | 원문 참조(편집 후) | return(L432) | taken: `TestOrderableSnapshotMustArmItsExactProposal`, `TestAGenuinelyAmbiguousJudgementIsStillQuarantined` |
| B10 | `if at 439:2` | `if err != nil {` | 원문 참조(편집 후) | return(L440) | 시험 없음(본문 미실행) — 조건만 평가: `TestLateOldGenerationJudgementIsQuarantined`, `TestAJudgementAdvancesTheStateAndAppendsAnEvent` |
| B11 | `if at 445:2` | `if err != nil {` | 원문 참조(편집 후) | return(L446) | 시험 없음(본문 미실행) — 조건만 평가: `TestLateOldGenerationJudgementIsQuarantined`, `TestAJudgementAdvancesTheStateAndAppendsAnEvent` |
| B12 | `if at 448:2` | `if expected := judgement.ExpectedFloorState; expected != nil {` | 원문 참조(편집 후) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestLateOldGenerationJudgementIsQuarantined`, `TestAJudgementAdvancesTheStateAndAppendsAnEvent` |
| B13 | `if at 450:3` | `if current.Effective != nil {` | 원문 참조(편집 후) | — | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B14 | `if at 453:3` | `if expected.Snapshot.Snapshot != nil {` | 원문 참조(편집 후) | — | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B15 | `if at 457:3` | `if err != nil {` | 원문 참조(편집 후) | return(L458) | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B16 | `if at 461:3` | `if err := tx.QueryRowContext(ctx, 'SELECT quantity FROM positions WHERE id=?', id).Scan(&quantity); err != nil {` | 원문 참조(편집 후) | return(L462) | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B17 | `if at 464:3` | `if currentID != expectedID \|\| current.Baseline != expected.Baseline \|\| current.HighWater != expected.HighWater \|\| current.RatchetLevel != expected.RatchetLevel \|\| current.ActiveRung != expected.ActiveRung \|\| quantity != judgement.ExpectedFloorQuantity \|\| floorState.TakenRatioTotal != expected.TakenRatioTotal \|\| floorState.PendingAction != expected.PendingAction \|\| floorState.PendingLevel != expected.PendingLevel \|\| floorState.PendingIntentID != expected.PendingIntentID {` | 원문 참조(편집 후) | return(L465) | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B18 | `if at 468:2` | `if current.Completed {` | 원문 참조(편집 후) | return(L469) | 시험 없음(본문 미실행) — 조건만 평가: `TestLateOldGenerationJudgementIsQuarantined`, `TestAJudgementAdvancesTheStateAndAppendsAnEvent` |
| B19 | `if at 472:2` | `if expectedLifecycle == 0 {` | 원문 참조(편집 후) | — | taken: `TestAJudgementAdvancesTheStateAndAppendsAnEvent`, `TestADescendingBaselineIsRefusedByTheLedgerToo` 외 25 |
| B20 | `if at 475:2` | `if expectedLifecycle != current.LifecycleGeneration {` | 원문 참조(편집 후) | return(L476) | taken: `TestLateOldGenerationJudgementIsQuarantined` |
| B21 | `if at 484:2` | `if errors.Is(err, sql.ErrNoRows) {` | 원문 참조(편집 후) | — | taken: `TestAJudgementAdvancesTheStateAndAppendsAnEvent`, `TestADescendingBaselineIsRefusedByTheLedgerToo` 외 44 |
| B22 | `else at 487:9` | `} else if err != nil {` | 원문 참조(편집 후) | return(L488) | 시험 없음(본문 미실행) — 조건만 평가: `TestA217LateJudgementFromBeforeTheReapplyIsRefused` |
| B23 | `if at 487:9` | `} else if err != nil {` | 원문 참조(편집 후) | return(L488) | 시험 없음(본문 미실행) — 조건만 평가: `TestA217LateJudgementFromBeforeTheReapplyIsRefused` |
| B24 | `if at 490:2` | `if lifecycleStatus != positionpolicy.StatusManaged \|\| lifecycleGeneration != expectedLifecycle {` | 원문 참조(편집 후) | return(L491) | 시험 없음(본문 미실행) — 조건만 평가: `TestAJudgementAdvancesTheStateAndAppendsAnEvent`, `TestADescendingBaselineIsRefusedByTheLedgerToo` |
| B25 | `if at 496:2` | `if judgement.LifecycleVersion != nil && *judgement.LifecycleVersion != lifecycleVersion {` | 원문 참조(편집 후) | return(L497) | taken: `TestA217LateJudgementFromBeforeTheReapplyIsRefused` |
| B26 | `if at 500:2` | `if recomputed != nil && recomputed.Line.PositionGeneration != current.PositionGeneration {` | 원문 참조(편집 후) | return(L501) | 시험 없음(본문 미실행) — 조건만 평가: `TestAJudgementAdvancesTheStateAndAppendsAnEvent`, `TestADescendingBaselineIsRefusedByTheLedgerToo` |
| B27 | `if at 504:2` | `if recomputed != nil {` | 원문 참조(편집 후) | — | taken: `TestExitSnapshotPersistsWholeRecoveryCandidates`, `TestSavedMonotoneRecoveryCannotArmRecomputedOrder` 외 30 |
| B28 | `if at 508:3` | `if err == nil {` | 원문 참조(편집 후) | return(L513) | taken: `TestExitSnapshotDuplicateDecisionIsNotRearmed` |
| B29 | `if at 515:3` | `if !errors.Is(err, sql.ErrNoRows) {` | 원문 참조(편집 후) | return(L516) | 시험 없음(본문 미실행) — 조건만 평가: `TestExitSnapshotPersistsWholeRecoveryCandidates`, `TestSavedMonotoneRecoveryCannotArmRecomputedOrder` |
| B30 | `if at 523:2` | `if recomputed == nil {` | 원문 참조(편집 후) | — | taken: `TestAJudgementAdvancesTheStateAndAppendsAnEvent`, `TestADescendingBaselineIsRefusedByTheLedgerToo` 외 13 |
| B31 | `if at 524:3` | `if err := notBelow("high water", id, judgement.HighWater, current.HighWater); err != nil {` | 원문 참조(편집 후) | return(L525) | taken: `TestADescendingWatermarkIsRefused` |
| B32 | `if at 527:3` | `if err := notBelow("baseline", id, judgement.Baseline, current.Baseline); err != nil {` | 원문 참조(편집 후) | return(L528) | taken: `TestADescendingBaselineIsRefusedByTheLedgerToo` |
| B33 | `if at 532:2` | `if level == "" {` | 원문 참조(편집 후) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestAJudgementAdvancesTheStateAndAppendsAnEvent`, `TestADescendingBaselineIsRefusedByTheLedgerToo` |
| B34 | `if at 538:2` | `if current.Effective != nil {` | 원문 참조(편집 후) | — | taken: `TestExitSnapshotPersistsWholeRecoveryCandidates`, `TestSavedMonotoneRecoveryCannotArmRecomputedOrder` 외 3 |
| B35 | `if at 542:2` | `if recomputed != nil {` | 원문 참조(편집 후) | — | taken: `TestExitSnapshotPersistsWholeRecoveryCandidates`, `TestSavedMonotoneRecoveryCannotArmRecomputedOrder` 외 30 |
| B36 | `if at 544:3` | `if saved != nil {` | 원문 참조(편집 후) | — | taken: `TestExitSnapshotPersistsWholeRecoveryCandidates`, `TestSavedMonotoneRecoveryCannotArmRecomputedOrder` 외 2 |
| B37 | `if at 549:3` | `if selectErr != nil {` | 원문 참조(편집 후) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestExitSnapshotPersistsWholeRecoveryCandidates`, `TestSavedMonotoneRecoveryCannotArmRecomputedOrder` |
| B38 | `if at 550:4` | `if judgement.ExpectedFloorState != nil {` | 원문 참조(편집 후) | return(L551) | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B39 | `if at 553:4` | `if _, qerr := quarantineExitSnapshotTx(ctx, tx, id, recomputed.Line.PositionGeneration,` | 원문 참조(편집 후) | return(L555) | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B40 | `if at 557:4` | `if err := tx.Commit(); err != nil {` | 원문 참조(편집 후) | return(L558) | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B41 | `if at 566:3` | `if err := releaseReJudgedQuarantineTx(ctx, tx, judgement.ReJudgingVersion, id,` | 원문 참조(편집 후) | return(L568) | 시험 없음(본문 미실행) — 조건만 평가: `TestExitSnapshotPersistsWholeRecoveryCandidates`, `TestSavedMonotoneRecoveryCannotArmRecomputedOrder` |
| B42 | `if at 570:3` | `if source == exitpolicy.RecoverySavedMonotone {` | 원문 참조(편집 후) | — | taken: `TestExitSnapshotPersistsWholeRecoveryCandidates`, `TestSavedMonotoneRecoveryCannotArmRecomputedOrder` |
| B43 | `else at 573:10` | `} else {` | 원문 참조(편집 후) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestExitSnapshotPersistsWholeRecoveryCandidates`, `TestSavedMonotoneRecoveryCannotArmRecomputedOrder` |
| B44 | `if at 583:3` | `if effectiveSource == EffectiveSourceSaved {` | 원문 참조(편집 후) | — | taken: `TestExitSnapshotPersistsWholeRecoveryCandidates`, `TestSavedMonotoneRecoveryCannotArmRecomputedOrder` |
| B45 | `if at 596:2` | `if effective != nil {` | 원문 참조(편집 후) | — | taken: `TestExitSnapshotPersistsWholeRecoveryCandidates`, `TestSavedMonotoneRecoveryCannotArmRecomputedOrder` 외 30 |
| B46 | `if at 598:3` | `if err != nil {` | 원문 참조(편집 후) | return(L599) | 시험 없음(본문 미실행) — 조건만 평가: `TestExitSnapshotPersistsWholeRecoveryCandidates`, `TestSavedMonotoneRecoveryCannotArmRecomputedOrder` |
| B47 | `if at 614:2` | `if _, err := tx.ExecContext(ctx, updateSQL, args...); err != nil {` | 원문 참조(편집 후) | return(L615) | 시험 없음(본문 미실행) — 조건만 평가: `TestAJudgementAdvancesTheStateAndAppendsAnEvent`, `TestADescendingBaselineIsRefusedByTheLedgerToo` |
| B48 | `if at 617:2` | `if err := j.runExitWriteHook("after_state"); err != nil {` | 원문 참조(편집 후) | return(L618) | taken: `TestExitSnapshotWriteStagesRollbackAsOneTransaction` |
| B49 | `if at 623:2` | `if judgement.Proposal != nil {` | 원문 참조(편집 후) | — | taken: `TestArmingRecordsTheProposalBeforeItIsSubmitted`, `TestASecondProposalIsRefusedWhileOneIsOutstanding` 외 12 |
| B50 | `if at 625:3` | `if err := armExitProposalTx(ctx, tx, id, *judgement.Proposal, now); err != nil {` | 원문 참조(편집 후) | return(L626) | taken: `TestASecondProposalIsRefusedWhileOneIsOutstanding`, `TestAnArmedProposalSurvivesARestart` |
| B51 | `if at 628:3` | `if err := j.runExitWriteHook("after_arm"); err != nil {` | 원문 참조(편집 후) | return(L629) | taken: `TestExitSnapshotWriteStagesRollbackAsOneTransaction` |
| B52 | `if at 639:2` | `if recomputed != nil && effective != nil {` | 원문 참조(편집 후) | — | taken: `TestExitSnapshotPersistsWholeRecoveryCandidates`, `TestSavedMonotoneRecoveryCannotArmRecomputedOrder` 외 30 |
| B53 | `if at 642:2` | `if err := appendExitEventTx(ctx, tx, event); err != nil {` | 원문 참조(편집 후) | return(L643) | 시험 없음(본문 미실행) — 조건만 평가: `TestAJudgementAdvancesTheStateAndAppendsAnEvent`, `TestADescendingBaselineIsRefusedByTheLedgerToo` |
| B54 | `if at 645:2` | `if err := j.runExitWriteHook("after_event"); err != nil {` | 원문 참조(편집 후) | return(L646) | taken: `TestExitSnapshotWriteStagesRollbackAsOneTransaction` |
| B55 | `if at 648:2` | `if err := tx.Commit(); err != nil {` | 원문 참조(편집 후) | return(L649) | 시험 없음(본문 미실행) — 조건만 평가: `TestAJudgementAdvancesTheStateAndAppendsAnEvent`, `TestADescendingBaselineIsRefusedByTheLedgerToo` |
| B56 | `switch at 652:2` | `switch {` | 원문 참조(편집 후) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestAJudgementAdvancesTheStateAndAppendsAnEvent`, `TestADescendingBaselineIsRefusedByTheLedgerToo` |
| B57 | `case at 653:2` | `case effectiveSource == EffectiveSourceSaved:` | 원문 참조(편집 후) | — | taken: `TestExitSnapshotPersistsWholeRecoveryCandidates`, `TestSavedMonotoneRecoveryCannotArmRecomputedOrder` |
| B58 | `case at 655:2` | `case judgement.Proposal != nil:` | 원문 참조(편집 후) | — | taken: `TestArmingRecordsTheProposalBeforeItIsSubmitted`, `TestASecondProposalIsRefusedWhileOneIsOutstanding` 외 11 |
| B59 | `case at 659:2` | `case judgement.ArmSuppressedReason == ArmSuppressedFloorReconciliation:` | 원문 참조(편집 후) | — | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B60 | `case at 661:2` | `case judgement.ArmSuppressedReason == ArmSuppressedWorkingOrder,` | 원문 참조(편집 후) | return(L665) | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `strings.TrimSpace` | 기계 열거(post-edit) | 원문 L403 참조 | AST L403 |
| `fmt.Errorf` | 기계 열거(post-edit) | 원문 L405 참조 | AST L405 |
| `judgement.Provenance.validate` | 기계 열거(post-edit) | 원문 L407 참조 | AST L407 |
| `judgement.Provenance.zero` | 기계 열거(post-edit) | 원문 L410 참조 | AST L410 |
| `validateProposal` | 기계 열거(post-edit) | 원문 L414 참조 | AST L414 |
| `judgement.Proposal.Provenance.validate` | 기계 열거(post-edit) | 원문 L417 참조 | AST L417 |
| `judgement.Proposal.Provenance.zero` | 기계 열거(post-edit) | 원문 L420 참조 | AST L420 |
| `sameExitDecisionProvenance` | 기계 열거(post-edit) | 원문 L422 참조 | AST L422 |
| `Format` | 기계 열거(post-edit) | 원문 L430 참조 | AST L430 |
| `judgement.ObservedAt.UTC` | 기계 열거(post-edit) | 원문 L430 참조 | AST L430 |
| `validateJudgementSnapshot` | 기계 열거(post-edit) | 원문 L431 참조 | AST L431 |
| `j.nowString` | 기계 열거(post-edit) | 원문 L437 참조 | AST L437 |
| `j.db.BeginTx` | 기계 열거(post-edit) | 원문 L438 참조 | AST L438 |
| `tx.Rollback` | 기계 열거(post-edit) | 원문 L442 참조 | AST L442 |
| `scanExitProgress` | 기계 열거(post-edit) | 원문 L444 참조 | AST L444 |
| `scanExitState` | 기계 열거(post-edit) | 원문 L456 참조 | AST L456 |
| `tx.QueryRowContext` | 기계 열거(post-edit) | 원문 L456 참조 | AST L456 |
| `Scan` | 기계 열거(post-edit) | 원문 L461 참조 | AST L461 |
| `errors.Is` | 기계 열거(post-edit) | 원문 L484 참조 | AST L484 |
| `notBelow` | 기계 열거(post-edit) | 원문 L524 참조 | AST L524 |
| `exitpolicy.SelectRecoverySnapshot` | 기계 열거(post-edit) | 원문 L548 참조 | AST L548 |
| `quarantineExitSnapshotTx` | 기계 열거(post-edit) | 원문 L553 참조 | AST L553 |
| `selectErr.Error` | 기계 열거(post-edit) | 원문 L554 참조 | AST L554 |
| `tx.Commit` | 기계 열거(post-edit) | 원문 L557 참조 | AST L557 |
| `releaseReJudgedQuarantineTx` | 기계 열거(post-edit) | 원문 L566 참조 | AST L566 |
| `string` | 기계 열거(post-edit) | 원문 L581 참조 | AST L581 |
| `nullableRung` | 기계 열거(post-edit) | 원문 L595 참조 | AST L595 |
| `encodeStoredSnapshot` | 기계 열거(post-edit) | 원문 L597 참조 | AST L597 |
| `nullableString` | 기계 열거(post-edit) | 원문 L609 참조 | AST L609 |
| `boolInt` | 기계 열거(post-edit) | 원문 L612 참조 | AST L612 |
| `tx.ExecContext` | 기계 열거(post-edit) | 원문 L614 참조 | AST L614 |
| `j.runExitWriteHook` | 기계 열거(post-edit) | 원문 L617 참조 | AST L617 |
| `armExitProposalTx` | 기계 열거(post-edit) | 원문 L625 참조 | AST L625 |
| `levelAfter` | 기계 열거(post-edit) | 원문 L635 참조 | AST L635 |
| `evaluationForEvent` | 기계 열거(post-edit) | 원문 L640 참조 | AST L640 |
| `appendExitEventTx` | 기계 열거(post-edit) | 원문 L642 참조 | AST L642 |

## State mutations and fallbacks

- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문 · 호출 표와 소스의 a217 한글 주석이 정본. 편집 전 판은 git 이력(커밋 43ecf88c3).

## Safety conclusion

- Safe edit boundary: B11 뒤 · B44 앞에 identity 비교 갈래 하나. 회복 선택 · floor · 무장 갈래 무편집.
- High-risk impact: yes(손절 보호선 · 판정 기록).
