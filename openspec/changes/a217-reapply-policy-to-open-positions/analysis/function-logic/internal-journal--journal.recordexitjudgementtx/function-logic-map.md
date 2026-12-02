# Function Logic Map: `Journal.recordExitJudgementTx`

- Source: `internal/journal/exit_state.go` (397-655)
- Qualified: `Journal.recordExitJudgementTx`
- Revision: `current` — 편집 전 판(Go 소스 = base `dace86eac` 와 같은 바이트), `source_sha256` e9b375b4fcc50c9a…
- AST evidence: `ast.json` — AST branches 59 · returns 35 · calls 77
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** 엔진 판정 하나를 한 tx 로 기록: 입력 검증 → 행 읽기 → floor 비교(floor 후보만) → 완료 · generation · lifecycle 확인 → 중복 decision → (스냅숏 경로) 회복 선택 · (legacy) 단조 → exit_states UPDATE(스냅숏 경로는 policy 열까지) → 무장 → 이벤트 → commit.

**a217 편집 예정(design).** D5: 판정의 정책 identity ≠ 현재 행 identity 면 거부하는 갈래(edit-surface (나) — 실험에서 기존 가드 없음, 늦은 판정이 정책을 되돌리고 보호선을 70700→70000 으로 내림).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `judgement.Provenance.Policy` | 판정 스냅숏의 정책 identity | 엔진 `ExitObserver.record` | 현재 행과 비교 안 함(편집 전) |
| `judgement.LifecycleGeneration` | 현재 exit · lifecycle generation | 엔진 | B20 · B24 → ErrExitLifecycleStale |
| exit_states 행 | `scanExitProgress`(policy identity 열 없음) | tx 안 읽기 | B11 → 오류 |

불변식: 쓰기는 한 tx. 스냅숏 경로는 `SelectRecoverySnapshot` 이 고른 후보를 통째로 씀(B44, policy 열 포함). legacy 경로만 notBelow(B29-B31).

## Branches and early returns

Exact AST return positions: 401:3, 404:3, 407:3, 411:4, 414:4, 419:4, 428:4, 436:3, 442:3, 454:4, 458:4, 461:4, 465:3, 472:3, 483:3, 486:3, 490:3, 502:4, 505:4, 514:4, 517:4, 540:5, 544:5, 547:5, 549:4, 557:4, 588:4, 604:3, 607:3, 615:4, 618:4, 632:3, 635:3, 638:3, 654:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 400:2` | `if id == "" {` | 원문 참조(편집 전) | return(L401) | 시험 없음(본문 미실행) — 조건만 평가: `TestLateOldGenerationJudgementIsQuarantined`, `TestAJudgementAdvancesTheStateAndAppendsAnEvent` |
| B2 | `if at 403:2` | `if err := judgement.Provenance.validate(); err != nil {` | 원문 참조(편집 전) | return(L404) | 시험 없음(본문 미실행) — 조건만 평가: `TestLateOldGenerationJudgementIsQuarantined`, `TestAJudgementAdvancesTheStateAndAppendsAnEvent` |
| B3 | `if at 406:2` | `if judgement.Provenance.zero() && strings.TrimSpace(judgement.ArmSuppressedReason) != "" {` | 원문 참조(편집 전) | return(L407) | taken: `TestLegacyJudgementRejectsEveryArmSuppressionReason` |
| B4 | `if at 409:2` | `if judgement.Proposal != nil {` | 원문 참조(편집 전) | — | taken: `TestArmingRecordsTheProposalBeforeItIsSubmitted`, `TestASecondProposalIsRefusedWhileOneIsOutstanding` 외 15 |
| B5 | `if at 410:3` | `if err := validateProposal(*judgement.Proposal); err != nil {` | 원문 참조(편집 전) | return(L411) | taken: `TestAStateOnlyPromotionCannotBeArmed` |
| B6 | `if at 413:3` | `if err := judgement.Proposal.Provenance.validate(); err != nil {` | 원문 참조(편집 전) | return(L414) | 시험 없음(본문 미실행) — 조건만 평가: `TestArmingRecordsTheProposalBeforeItIsSubmitted`, `TestASecondProposalIsRefusedWhileOneIsOutstanding` |
| B7 | `if at 416:3` | `if judgement.Provenance.zero() != judgement.Proposal.Provenance.zero() \|\|` | 원문 참조(편집 전) | return(L419) | 시험 없음(본문 미실행) — 조건만 평가: `TestArmingRecordsTheProposalBeforeItIsSubmitted`, `TestASecondProposalIsRefusedWhileOneIsOutstanding` |
| B8 | `if at 423:2` | `if !judgement.Provenance.zero() {` | 원문 참조(편집 전) | — | taken: `TestExitSnapshotPersistsWholeRecoveryCandidates`, `TestSavedMonotoneRecoveryCannotArmRecomputedOrder` 외 28 |
| B9 | `if at 427:3` | `if err := validateJudgementSnapshot(id, judgement, candidate); err != nil {` | 원문 참조(편집 전) | return(L428) | taken: `TestOrderableSnapshotMustArmItsExactProposal`, `TestAGenuinelyAmbiguousJudgementIsStillQuarantined` |
| B10 | `if at 435:2` | `if err != nil {` | 원문 참조(편집 전) | return(L436) | 시험 없음(본문 미실행) — 조건만 평가: `TestLateOldGenerationJudgementIsQuarantined`, `TestAJudgementAdvancesTheStateAndAppendsAnEvent` |
| B11 | `if at 441:2` | `if err != nil {` | 원문 참조(편집 전) | return(L442) | 시험 없음(본문 미실행) — 조건만 평가: `TestLateOldGenerationJudgementIsQuarantined`, `TestAJudgementAdvancesTheStateAndAppendsAnEvent` |
| B12 | `if at 444:2` | `if expected := judgement.ExpectedFloorState; expected != nil {` | 원문 참조(편집 전) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestLateOldGenerationJudgementIsQuarantined`, `TestAJudgementAdvancesTheStateAndAppendsAnEvent` |
| B13 | `if at 446:3` | `if current.Effective != nil {` | 원문 참조(편집 전) | — | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B14 | `if at 449:3` | `if expected.Snapshot.Snapshot != nil {` | 원문 참조(편집 전) | — | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B15 | `if at 453:3` | `if err != nil {` | 원문 참조(편집 전) | return(L454) | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B16 | `if at 457:3` | `if err := tx.QueryRowContext(ctx, 'SELECT quantity FROM positions WHERE id=?', id).Scan(&quantity); err != nil {` | 원문 참조(편집 전) | return(L458) | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B17 | `if at 460:3` | `if currentID != expectedID \|\| current.Baseline != expected.Baseline \|\| current.HighWater != expected.HighWater \|\| current.RatchetLevel != expected.RatchetLevel \|\| current.ActiveRung != expected.ActiveRung \|\| quantity != judgement.ExpectedFloorQuantity \|\| floorState.TakenRatioTotal != expected.TakenRatioTotal \|\| floorState.PendingAction != expected.PendingAction \|\| floorState.PendingLevel != expected.PendingLevel \|\| floorState.PendingIntentID != expected.PendingIntentID {` | 원문 참조(편집 전) | return(L461) | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B18 | `if at 464:2` | `if current.Completed {` | 원문 참조(편집 전) | return(L465) | 시험 없음(본문 미실행) — 조건만 평가: `TestLateOldGenerationJudgementIsQuarantined`, `TestAJudgementAdvancesTheStateAndAppendsAnEvent` |
| B19 | `if at 468:2` | `if expectedLifecycle == 0 {` | 원문 참조(편집 전) | — | taken: `TestAJudgementAdvancesTheStateAndAppendsAnEvent`, `TestADescendingBaselineIsRefusedByTheLedgerToo` 외 25 |
| B20 | `if at 471:2` | `if expectedLifecycle != current.LifecycleGeneration {` | 원문 참조(편집 전) | return(L472) | taken: `TestLateOldGenerationJudgementIsQuarantined` |
| B21 | `if at 480:2` | `if errors.Is(err, sql.ErrNoRows) {` | 원문 참조(편집 전) | — | taken: `TestAJudgementAdvancesTheStateAndAppendsAnEvent`, `TestADescendingBaselineIsRefusedByTheLedgerToo` 외 41 |
| B22 | `else at 482:9` | `} else if err != nil {` | 원문 참조(편집 전) | return(L483) | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B23 | `if at 482:9` | `} else if err != nil {` | 원문 참조(편집 전) | return(L483) | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B24 | `if at 485:2` | `if lifecycleStatus != positionpolicy.StatusManaged \|\| lifecycleGeneration != expectedLifecycle {` | 원문 참조(편집 전) | return(L486) | 시험 없음(본문 미실행) — 조건만 평가: `TestAJudgementAdvancesTheStateAndAppendsAnEvent`, `TestADescendingBaselineIsRefusedByTheLedgerToo` |
| B25 | `if at 489:2` | `if recomputed != nil && recomputed.Line.PositionGeneration != current.PositionGeneration {` | 원문 참조(편집 전) | return(L490) | 시험 없음(본문 미실행) — 조건만 평가: `TestAJudgementAdvancesTheStateAndAppendsAnEvent`, `TestADescendingBaselineIsRefusedByTheLedgerToo` |
| B26 | `if at 493:2` | `if recomputed != nil {` | 원문 참조(편집 전) | — | taken: `TestExitSnapshotPersistsWholeRecoveryCandidates`, `TestSavedMonotoneRecoveryCannotArmRecomputedOrder` 외 27 |
| B27 | `if at 497:3` | `if err == nil {` | 원문 참조(편집 전) | return(L502) | taken: `TestExitSnapshotDuplicateDecisionIsNotRearmed` |
| B28 | `if at 504:3` | `if !errors.Is(err, sql.ErrNoRows) {` | 원문 참조(편집 전) | return(L505) | 시험 없음(본문 미실행) — 조건만 평가: `TestExitSnapshotPersistsWholeRecoveryCandidates`, `TestSavedMonotoneRecoveryCannotArmRecomputedOrder` |
| B29 | `if at 512:2` | `if recomputed == nil {` | 원문 참조(편집 전) | — | taken: `TestAJudgementAdvancesTheStateAndAppendsAnEvent`, `TestADescendingBaselineIsRefusedByTheLedgerToo` 외 13 |
| B30 | `if at 513:3` | `if err := notBelow("high water", id, judgement.HighWater, current.HighWater); err != nil {` | 원문 참조(편집 전) | return(L514) | taken: `TestADescendingWatermarkIsRefused` |
| B31 | `if at 516:3` | `if err := notBelow("baseline", id, judgement.Baseline, current.Baseline); err != nil {` | 원문 참조(편집 전) | return(L517) | taken: `TestADescendingBaselineIsRefusedByTheLedgerToo` |
| B32 | `if at 521:2` | `if level == "" {` | 원문 참조(편집 전) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestAJudgementAdvancesTheStateAndAppendsAnEvent`, `TestADescendingBaselineIsRefusedByTheLedgerToo` |
| B33 | `if at 527:2` | `if current.Effective != nil {` | 원문 참조(편집 전) | — | taken: `TestExitSnapshotPersistsWholeRecoveryCandidates`, `TestSavedMonotoneRecoveryCannotArmRecomputedOrder` 외 3 |
| B34 | `if at 531:2` | `if recomputed != nil {` | 원문 참조(편집 전) | — | taken: `TestExitSnapshotPersistsWholeRecoveryCandidates`, `TestSavedMonotoneRecoveryCannotArmRecomputedOrder` 외 27 |
| B35 | `if at 533:3` | `if saved != nil {` | 원문 참조(편집 전) | — | taken: `TestExitSnapshotPersistsWholeRecoveryCandidates`, `TestSavedMonotoneRecoveryCannotArmRecomputedOrder` 외 2 |
| B36 | `if at 538:3` | `if selectErr != nil {` | 원문 참조(편집 전) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestExitSnapshotPersistsWholeRecoveryCandidates`, `TestSavedMonotoneRecoveryCannotArmRecomputedOrder` |
| B37 | `if at 539:4` | `if judgement.ExpectedFloorState != nil {` | 원문 참조(편집 전) | return(L540) | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B38 | `if at 542:4` | `if _, qerr := quarantineExitSnapshotTx(ctx, tx, id, recomputed.Line.PositionGeneration,` | 원문 참조(편집 전) | return(L544) | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B39 | `if at 546:4` | `if err := tx.Commit(); err != nil {` | 원문 참조(편집 전) | return(L547) | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B40 | `if at 555:3` | `if err := releaseReJudgedQuarantineTx(ctx, tx, judgement.ReJudgingVersion, id,` | 원문 참조(편집 전) | return(L557) | 시험 없음(본문 미실행) — 조건만 평가: `TestExitSnapshotPersistsWholeRecoveryCandidates`, `TestSavedMonotoneRecoveryCannotArmRecomputedOrder` |
| B41 | `if at 559:3` | `if source == exitpolicy.RecoverySavedMonotone {` | 원문 참조(편집 전) | — | taken: `TestExitSnapshotPersistsWholeRecoveryCandidates`, `TestSavedMonotoneRecoveryCannotArmRecomputedOrder` |
| B42 | `else at 562:10` | `} else {` | 원문 참조(편집 전) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestExitSnapshotPersistsWholeRecoveryCandidates`, `TestSavedMonotoneRecoveryCannotArmRecomputedOrder` |
| B43 | `if at 572:3` | `if effectiveSource == EffectiveSourceSaved {` | 원문 참조(편집 전) | — | taken: `TestExitSnapshotPersistsWholeRecoveryCandidates`, `TestSavedMonotoneRecoveryCannotArmRecomputedOrder` |
| B44 | `if at 585:2` | `if effective != nil {` | 원문 참조(편집 전) | — | taken: `TestExitSnapshotPersistsWholeRecoveryCandidates`, `TestSavedMonotoneRecoveryCannotArmRecomputedOrder` 외 27 |
| B45 | `if at 587:3` | `if err != nil {` | 원문 참조(편집 전) | return(L588) | 시험 없음(본문 미실행) — 조건만 평가: `TestExitSnapshotPersistsWholeRecoveryCandidates`, `TestSavedMonotoneRecoveryCannotArmRecomputedOrder` |
| B46 | `if at 603:2` | `if _, err := tx.ExecContext(ctx, updateSQL, args...); err != nil {` | 원문 참조(편집 전) | return(L604) | 시험 없음(본문 미실행) — 조건만 평가: `TestAJudgementAdvancesTheStateAndAppendsAnEvent`, `TestADescendingBaselineIsRefusedByTheLedgerToo` |
| B47 | `if at 606:2` | `if err := j.runExitWriteHook("after_state"); err != nil {` | 원문 참조(편집 전) | return(L607) | taken: `TestExitSnapshotWriteStagesRollbackAsOneTransaction` |
| B48 | `if at 612:2` | `if judgement.Proposal != nil {` | 원문 참조(편집 전) | — | taken: `TestArmingRecordsTheProposalBeforeItIsSubmitted`, `TestASecondProposalIsRefusedWhileOneIsOutstanding` 외 12 |
| B49 | `if at 614:3` | `if err := armExitProposalTx(ctx, tx, id, *judgement.Proposal, now); err != nil {` | 원문 참조(편집 전) | return(L615) | taken: `TestASecondProposalIsRefusedWhileOneIsOutstanding`, `TestAnArmedProposalSurvivesARestart` |
| B50 | `if at 617:3` | `if err := j.runExitWriteHook("after_arm"); err != nil {` | 원문 참조(편집 전) | return(L618) | taken: `TestExitSnapshotWriteStagesRollbackAsOneTransaction` |
| B51 | `if at 628:2` | `if recomputed != nil && effective != nil {` | 원문 참조(편집 전) | — | taken: `TestExitSnapshotPersistsWholeRecoveryCandidates`, `TestSavedMonotoneRecoveryCannotArmRecomputedOrder` 외 27 |
| B52 | `if at 631:2` | `if err := appendExitEventTx(ctx, tx, event); err != nil {` | 원문 참조(편집 전) | return(L632) | 시험 없음(본문 미실행) — 조건만 평가: `TestAJudgementAdvancesTheStateAndAppendsAnEvent`, `TestADescendingBaselineIsRefusedByTheLedgerToo` |
| B53 | `if at 634:2` | `if err := j.runExitWriteHook("after_event"); err != nil {` | 원문 참조(편집 전) | return(L635) | taken: `TestExitSnapshotWriteStagesRollbackAsOneTransaction` |
| B54 | `if at 637:2` | `if err := tx.Commit(); err != nil {` | 원문 참조(편집 전) | return(L638) | 시험 없음(본문 미실행) — 조건만 평가: `TestAJudgementAdvancesTheStateAndAppendsAnEvent`, `TestADescendingBaselineIsRefusedByTheLedgerToo` |
| B55 | `switch at 641:2` | `switch {` | 원문 참조(편집 전) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestAJudgementAdvancesTheStateAndAppendsAnEvent`, `TestADescendingBaselineIsRefusedByTheLedgerToo` |
| B56 | `case at 642:2` | `case effectiveSource == EffectiveSourceSaved:` | 원문 참조(편집 전) | — | taken: `TestExitSnapshotPersistsWholeRecoveryCandidates`, `TestSavedMonotoneRecoveryCannotArmRecomputedOrder` |
| B57 | `case at 644:2` | `case judgement.Proposal != nil:` | 원문 참조(편집 전) | — | taken: `TestArmingRecordsTheProposalBeforeItIsSubmitted`, `TestASecondProposalIsRefusedWhileOneIsOutstanding` 외 11 |
| B58 | `case at 648:2` | `case judgement.ArmSuppressedReason == ArmSuppressedFloorReconciliation:` | 원문 참조(편집 전) | — | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B59 | `case at 650:2` | `case judgement.ArmSuppressedReason == ArmSuppressedWorkingOrder,` | 원문 참조(편집 전) | return(L654) | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `strings.TrimSpace` | 기계 열거(pre-edit) | 원문 L399 참조 | AST L399 |
| `fmt.Errorf` | 기계 열거(pre-edit) | 원문 L401 참조 | AST L401 |
| `judgement.Provenance.validate` | 기계 열거(pre-edit) | 원문 L403 참조 | AST L403 |
| `judgement.Provenance.zero` | 기계 열거(pre-edit) | 원문 L406 참조 | AST L406 |
| `validateProposal` | 기계 열거(pre-edit) | 원문 L410 참조 | AST L410 |
| `judgement.Proposal.Provenance.validate` | 기계 열거(pre-edit) | 원문 L413 참조 | AST L413 |
| `judgement.Proposal.Provenance.zero` | 기계 열거(pre-edit) | 원문 L416 참조 | AST L416 |
| `sameExitDecisionProvenance` | 기계 열거(pre-edit) | 원문 L418 참조 | AST L418 |
| `Format` | 기계 열거(pre-edit) | 원문 L426 참조 | AST L426 |
| `judgement.ObservedAt.UTC` | 기계 열거(pre-edit) | 원문 L426 참조 | AST L426 |
| `validateJudgementSnapshot` | 기계 열거(pre-edit) | 원문 L427 참조 | AST L427 |
| `j.nowString` | 기계 열거(pre-edit) | 원문 L433 참조 | AST L433 |
| `j.db.BeginTx` | 기계 열거(pre-edit) | 원문 L434 참조 | AST L434 |
| `tx.Rollback` | 기계 열거(pre-edit) | 원문 L438 참조 | AST L438 |
| `scanExitProgress` | 기계 열거(pre-edit) | 원문 L440 참조 | AST L440 |
| `scanExitState` | 기계 열거(pre-edit) | 원문 L452 참조 | AST L452 |
| `tx.QueryRowContext` | 기계 열거(pre-edit) | 원문 L452 참조 | AST L452 |
| `Scan` | 기계 열거(pre-edit) | 원문 L457 참조 | AST L457 |
| `errors.Is` | 기계 열거(pre-edit) | 원문 L480 참조 | AST L480 |
| `notBelow` | 기계 열거(pre-edit) | 원문 L513 참조 | AST L513 |
| `exitpolicy.SelectRecoverySnapshot` | 기계 열거(pre-edit) | 원문 L537 참조 | AST L537 |
| `quarantineExitSnapshotTx` | 기계 열거(pre-edit) | 원문 L542 참조 | AST L542 |
| `selectErr.Error` | 기계 열거(pre-edit) | 원문 L543 참조 | AST L543 |
| `tx.Commit` | 기계 열거(pre-edit) | 원문 L546 참조 | AST L546 |
| `releaseReJudgedQuarantineTx` | 기계 열거(pre-edit) | 원문 L555 참조 | AST L555 |
| `string` | 기계 열거(pre-edit) | 원문 L570 참조 | AST L570 |
| `nullableRung` | 기계 열거(pre-edit) | 원문 L584 참조 | AST L584 |
| `encodeStoredSnapshot` | 기계 열거(pre-edit) | 원문 L586 참조 | AST L586 |
| `nullableString` | 기계 열거(pre-edit) | 원문 L598 참조 | AST L598 |
| `boolInt` | 기계 열거(pre-edit) | 원문 L601 참조 | AST L601 |
| `tx.ExecContext` | 기계 열거(pre-edit) | 원문 L603 참조 | AST L603 |
| `j.runExitWriteHook` | 기계 열거(pre-edit) | 원문 L606 참조 | AST L606 |
| `armExitProposalTx` | 기계 열거(pre-edit) | 원문 L614 참조 | AST L614 |
| `levelAfter` | 기계 열거(pre-edit) | 원문 L624 참조 | AST L624 |
| `evaluationForEvent` | 기계 열거(pre-edit) | 원문 L629 참조 | AST L629 |
| `appendExitEventTx` | 기계 열거(pre-edit) | 원문 L631 참조 | AST L631 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a217 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: B11 뒤 · B44 앞에 identity 비교 갈래 하나. 회복 선택 · floor · 무장 갈래 무편집.
- High-risk impact: yes(손절 보호선 · 판정 기록).
