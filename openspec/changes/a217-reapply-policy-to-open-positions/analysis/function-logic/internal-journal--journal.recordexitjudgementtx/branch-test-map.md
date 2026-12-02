# Branch Test Map: `Journal.recordExitJudgementTx`

- Source: `internal/journal/exit_state.go` (397-655) — 편집 전 판(Go 소스 = base `dace86eac` 와 같은 바이트). AST branches 59.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`, 편집 전 HEAD).
- a217 의 새 시험(design §4 의 1~11)은 3.1 RED 에서 이 표에 더함.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 400:2` | `if id == "" {` | 시험 없음(본문 미실행) — 조건만 평가: `TestLateOldGenerationJudgementIsQuarantined`, `TestAJudgementAdvancesTheStateAndAppendsAnEvent` | 해당 없음(편집 전) | — |
| B2 | `if at 403:2` | `if err := judgement.Provenance.validate(); err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestLateOldGenerationJudgementIsQuarantined`, `TestAJudgementAdvancesTheStateAndAppendsAnEvent` | 해당 없음(편집 전) | — |
| B3 | `if at 406:2` | `if judgement.Provenance.zero() && strings.TrimSpace(judgement.ArmSuppressedReason) != "" {` | taken: `TestLegacyJudgementRejectsEveryArmSuppressionReason` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B4 | `if at 409:2` | `if judgement.Proposal != nil {` | taken: `TestArmingRecordsTheProposalBeforeItIsSubmitted`, `TestASecondProposalIsRefusedWhileOneIsOutstanding` 외 15 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B5 | `if at 410:3` | `if err := validateProposal(*judgement.Proposal); err != nil {` | taken: `TestAStateOnlyPromotionCannotBeArmed` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B6 | `if at 413:3` | `if err := judgement.Proposal.Provenance.validate(); err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestArmingRecordsTheProposalBeforeItIsSubmitted`, `TestASecondProposalIsRefusedWhileOneIsOutstanding` | 해당 없음(편집 전) | — |
| B7 | `if at 416:3` | `if judgement.Provenance.zero() != judgement.Proposal.Provenance.zero() \|\|` | 시험 없음(본문 미실행) — 조건만 평가: `TestArmingRecordsTheProposalBeforeItIsSubmitted`, `TestASecondProposalIsRefusedWhileOneIsOutstanding` | 해당 없음(편집 전) | — |
| B8 | `if at 423:2` | `if !judgement.Provenance.zero() {` | taken: `TestExitSnapshotPersistsWholeRecoveryCandidates`, `TestSavedMonotoneRecoveryCannotArmRecomputedOrder` 외 28 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B9 | `if at 427:3` | `if err := validateJudgementSnapshot(id, judgement, candidate); err != nil {` | taken: `TestOrderableSnapshotMustArmItsExactProposal`, `TestAGenuinelyAmbiguousJudgementIsStillQuarantined` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B10 | `if at 435:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestLateOldGenerationJudgementIsQuarantined`, `TestAJudgementAdvancesTheStateAndAppendsAnEvent` | 해당 없음(편집 전) | — |
| B11 | `if at 441:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestLateOldGenerationJudgementIsQuarantined`, `TestAJudgementAdvancesTheStateAndAppendsAnEvent` | 해당 없음(편집 전) | — |
| B12 | `if at 444:2` | `if expected := judgement.ExpectedFloorState; expected != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestLateOldGenerationJudgementIsQuarantined`, `TestAJudgementAdvancesTheStateAndAppendsAnEvent` | 해당 없음(편집 전) | — |
| B13 | `if at 446:3` | `if current.Effective != nil {` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | 해당 없음(편집 전) | — |
| B14 | `if at 449:3` | `if expected.Snapshot.Snapshot != nil {` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | 해당 없음(편집 전) | — |
| B15 | `if at 453:3` | `if err != nil {` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | 해당 없음(편집 전) | — |
| B16 | `if at 457:3` | `if err := tx.QueryRowContext(ctx, 'SELECT quantity FROM positions WHERE id=?', id).Scan(&quantity); err != nil {` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | 해당 없음(편집 전) | — |
| B17 | `if at 460:3` | `if currentID != expectedID \|\| current.Baseline != expected.Baseline \|\| current.HighWater != expected.HighWater \|\| current.RatchetLevel != expected.RatchetLevel \|\| current.ActiveRung != expected.ActiveRung \|\| quantity != judgement.ExpectedFloorQuantity \|\| floorState.TakenRatioTotal != expected.TakenRatioTotal \|\| floorState.PendingAction != expected.PendingAction \|\| floorState.PendingLevel != expected.PendingLevel \|\| floorState.PendingIntentID != expected.PendingIntentID {` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | 해당 없음(편집 전) | — |
| B18 | `if at 464:2` | `if current.Completed {` | 시험 없음(본문 미실행) — 조건만 평가: `TestLateOldGenerationJudgementIsQuarantined`, `TestAJudgementAdvancesTheStateAndAppendsAnEvent` | 해당 없음(편집 전) | — |
| B19 | `if at 468:2` | `if expectedLifecycle == 0 {` | taken: `TestAJudgementAdvancesTheStateAndAppendsAnEvent`, `TestADescendingBaselineIsRefusedByTheLedgerToo` 외 25 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B20 | `if at 471:2` | `if expectedLifecycle != current.LifecycleGeneration {` | taken: `TestLateOldGenerationJudgementIsQuarantined` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B21 | `if at 480:2` | `if errors.Is(err, sql.ErrNoRows) {` | taken: `TestAJudgementAdvancesTheStateAndAppendsAnEvent`, `TestADescendingBaselineIsRefusedByTheLedgerToo` 외 41 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B22 | `else at 482:9` | `} else if err != nil {` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | 해당 없음(편집 전) | — |
| B23 | `if at 482:9` | `} else if err != nil {` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | 해당 없음(편집 전) | — |
| B24 | `if at 485:2` | `if lifecycleStatus != positionpolicy.StatusManaged \|\| lifecycleGeneration != expectedLifecycle {` | 시험 없음(본문 미실행) — 조건만 평가: `TestAJudgementAdvancesTheStateAndAppendsAnEvent`, `TestADescendingBaselineIsRefusedByTheLedgerToo` | 해당 없음(편집 전) | — |
| B25 | `if at 489:2` | `if recomputed != nil && recomputed.Line.PositionGeneration != current.PositionGeneration {` | 시험 없음(본문 미실행) — 조건만 평가: `TestAJudgementAdvancesTheStateAndAppendsAnEvent`, `TestADescendingBaselineIsRefusedByTheLedgerToo` | 해당 없음(편집 전) | — |
| B26 | `if at 493:2` | `if recomputed != nil {` | taken: `TestExitSnapshotPersistsWholeRecoveryCandidates`, `TestSavedMonotoneRecoveryCannotArmRecomputedOrder` 외 27 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B27 | `if at 497:3` | `if err == nil {` | taken: `TestExitSnapshotDuplicateDecisionIsNotRearmed` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B28 | `if at 504:3` | `if !errors.Is(err, sql.ErrNoRows) {` | 시험 없음(본문 미실행) — 조건만 평가: `TestExitSnapshotPersistsWholeRecoveryCandidates`, `TestSavedMonotoneRecoveryCannotArmRecomputedOrder` | 해당 없음(편집 전) | — |
| B29 | `if at 512:2` | `if recomputed == nil {` | taken: `TestAJudgementAdvancesTheStateAndAppendsAnEvent`, `TestADescendingBaselineIsRefusedByTheLedgerToo` 외 13 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B30 | `if at 513:3` | `if err := notBelow("high water", id, judgement.HighWater, current.HighWater); err != nil {` | taken: `TestADescendingWatermarkIsRefused` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B31 | `if at 516:3` | `if err := notBelow("baseline", id, judgement.Baseline, current.Baseline); err != nil {` | taken: `TestADescendingBaselineIsRefusedByTheLedgerToo` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B32 | `if at 521:2` | `if level == "" {` | 시험 없음(본문 미실행) — 조건만 평가: `TestAJudgementAdvancesTheStateAndAppendsAnEvent`, `TestADescendingBaselineIsRefusedByTheLedgerToo` | 해당 없음(편집 전) | — |
| B33 | `if at 527:2` | `if current.Effective != nil {` | taken: `TestExitSnapshotPersistsWholeRecoveryCandidates`, `TestSavedMonotoneRecoveryCannotArmRecomputedOrder` 외 3 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B34 | `if at 531:2` | `if recomputed != nil {` | taken: `TestExitSnapshotPersistsWholeRecoveryCandidates`, `TestSavedMonotoneRecoveryCannotArmRecomputedOrder` 외 27 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B35 | `if at 533:3` | `if saved != nil {` | taken: `TestExitSnapshotPersistsWholeRecoveryCandidates`, `TestSavedMonotoneRecoveryCannotArmRecomputedOrder` 외 2 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B36 | `if at 538:3` | `if selectErr != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestExitSnapshotPersistsWholeRecoveryCandidates`, `TestSavedMonotoneRecoveryCannotArmRecomputedOrder` | 해당 없음(편집 전) | — |
| B37 | `if at 539:4` | `if judgement.ExpectedFloorState != nil {` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | 해당 없음(편집 전) | — |
| B38 | `if at 542:4` | `if _, qerr := quarantineExitSnapshotTx(ctx, tx, id, recomputed.Line.PositionGeneration,` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | 해당 없음(편집 전) | — |
| B39 | `if at 546:4` | `if err := tx.Commit(); err != nil {` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | 해당 없음(편집 전) | — |
| B40 | `if at 555:3` | `if err := releaseReJudgedQuarantineTx(ctx, tx, judgement.ReJudgingVersion, id,` | 시험 없음(본문 미실행) — 조건만 평가: `TestExitSnapshotPersistsWholeRecoveryCandidates`, `TestSavedMonotoneRecoveryCannotArmRecomputedOrder` | 해당 없음(편집 전) | — |
| B41 | `if at 559:3` | `if source == exitpolicy.RecoverySavedMonotone {` | taken: `TestExitSnapshotPersistsWholeRecoveryCandidates`, `TestSavedMonotoneRecoveryCannotArmRecomputedOrder` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B42 | `else at 562:10` | `} else {` | 시험 없음(본문 미실행) — 조건만 평가: `TestExitSnapshotPersistsWholeRecoveryCandidates`, `TestSavedMonotoneRecoveryCannotArmRecomputedOrder` | 해당 없음(편집 전) | — |
| B43 | `if at 572:3` | `if effectiveSource == EffectiveSourceSaved {` | taken: `TestExitSnapshotPersistsWholeRecoveryCandidates`, `TestSavedMonotoneRecoveryCannotArmRecomputedOrder` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B44 | `if at 585:2` | `if effective != nil {` | taken: `TestExitSnapshotPersistsWholeRecoveryCandidates`, `TestSavedMonotoneRecoveryCannotArmRecomputedOrder` 외 27 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B45 | `if at 587:3` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestExitSnapshotPersistsWholeRecoveryCandidates`, `TestSavedMonotoneRecoveryCannotArmRecomputedOrder` | 해당 없음(편집 전) | — |
| B46 | `if at 603:2` | `if _, err := tx.ExecContext(ctx, updateSQL, args...); err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestAJudgementAdvancesTheStateAndAppendsAnEvent`, `TestADescendingBaselineIsRefusedByTheLedgerToo` | 해당 없음(편집 전) | — |
| B47 | `if at 606:2` | `if err := j.runExitWriteHook("after_state"); err != nil {` | taken: `TestExitSnapshotWriteStagesRollbackAsOneTransaction` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B48 | `if at 612:2` | `if judgement.Proposal != nil {` | taken: `TestArmingRecordsTheProposalBeforeItIsSubmitted`, `TestASecondProposalIsRefusedWhileOneIsOutstanding` 외 12 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B49 | `if at 614:3` | `if err := armExitProposalTx(ctx, tx, id, *judgement.Proposal, now); err != nil {` | taken: `TestASecondProposalIsRefusedWhileOneIsOutstanding`, `TestAnArmedProposalSurvivesARestart` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B50 | `if at 617:3` | `if err := j.runExitWriteHook("after_arm"); err != nil {` | taken: `TestExitSnapshotWriteStagesRollbackAsOneTransaction` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B51 | `if at 628:2` | `if recomputed != nil && effective != nil {` | taken: `TestExitSnapshotPersistsWholeRecoveryCandidates`, `TestSavedMonotoneRecoveryCannotArmRecomputedOrder` 외 27 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B52 | `if at 631:2` | `if err := appendExitEventTx(ctx, tx, event); err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestAJudgementAdvancesTheStateAndAppendsAnEvent`, `TestADescendingBaselineIsRefusedByTheLedgerToo` | 해당 없음(편집 전) | — |
| B53 | `if at 634:2` | `if err := j.runExitWriteHook("after_event"); err != nil {` | taken: `TestExitSnapshotWriteStagesRollbackAsOneTransaction` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B54 | `if at 637:2` | `if err := tx.Commit(); err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestAJudgementAdvancesTheStateAndAppendsAnEvent`, `TestADescendingBaselineIsRefusedByTheLedgerToo` | 해당 없음(편집 전) | — |
| B55 | `switch at 641:2` | `switch {` | 시험 없음(본문 미실행) — 조건만 평가: `TestAJudgementAdvancesTheStateAndAppendsAnEvent`, `TestADescendingBaselineIsRefusedByTheLedgerToo` | 해당 없음(편집 전) | — |
| B56 | `case at 642:2` | `case effectiveSource == EffectiveSourceSaved:` | taken: `TestExitSnapshotPersistsWholeRecoveryCandidates`, `TestSavedMonotoneRecoveryCannotArmRecomputedOrder` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B57 | `case at 644:2` | `case judgement.Proposal != nil:` | taken: `TestArmingRecordsTheProposalBeforeItIsSubmitted`, `TestASecondProposalIsRefusedWhileOneIsOutstanding` 외 11 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B58 | `case at 648:2` | `case judgement.ArmSuppressedReason == ArmSuppressedFloorReconciliation:` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | 해당 없음(편집 전) | — |
| B59 | `case at 650:2` | `case judgement.ArmSuppressedReason == ArmSuppressedWorkingOrder,` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | 해당 없음(편집 전) | — |
