# Branch Test Map: `scanExitStateResult`

- Source: `internal/journal/exit_snapshot.go` (586-714) — 편집 전 판(Go 소스 = base `dace86eac` 와 같은 바이트). AST branches 22.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`, 편집 전 HEAD).
- a217 의 새 시험(design §4 의 1~11)은 3.1 RED 에서 이 표에 더함.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 602:2` | `if errors.Is(err, sql.ErrNoRows) {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReleaseRemovesExactGenerationFromWorkingSet`, `TestPositionPolicyReadoptResetsExitStateAtFreshT0` | 해당 없음(편집 전) | — |
| B2 | `if at 605:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReleaseRemovesExactGenerationFromWorkingSet`, `TestPositionPolicyReadoptResetsExitStateAtFreshT0` | 해당 없음(편집 전) | — |
| B3 | `if at 609:2` | `if rung.Valid {` | taken: `TestACancelledRungIsProposableAgain`, `TestTheFirstRungActivationIsRecordedRatherThanQuarantined` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B4 | `if at 613:2` | `if s.LifecycleGeneration < 1 {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReleaseRemovesExactGenerationFromWorkingSet`, `TestPositionPolicyReadoptResetsExitStateAtFreshT0` | 해당 없음(편집 전) | — |
| B5 | `if at 618:2` | `if policyID.Valid {` | taken: `TestPositionPolicyReadoptResetsExitStateAtFreshT0`, `TestPositionPolicyReleaseAndReadoptRequireExternalAdoptionAtJournalBoundary` 외 72 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B6 | `if at 621:2` | `if generation.Valid {` | taken: `TestPositionPolicyReleaseRemovesExactGenerationFromWorkingSet`, `TestPositionPolicyReadoptResetsExitStateAtFreshT0` 외 74 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B7 | `if at 624:2` | `if status.Valid {` | taken: `TestPositionPolicyReleaseRemovesExactGenerationFromWorkingSet`, `TestPositionPolicyReadoptResetsExitStateAtFreshT0` 외 73 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B8 | `range at 637:2` | `for _, present := range v10Evidence {` | taken: `TestPositionPolicyReleaseRemovesExactGenerationFromWorkingSet`, `TestPositionPolicyReadoptResetsExitStateAtFreshT0` 외 74 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B9 | `if at 640:2` | `if !anyV10 {` | taken: `TestKnownLegacyIdentityIsResolvedInMemoryWithoutBackfill` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B10 | `if at 645:3` | `if s.PolicyKind != ExitPolicyLadder \|\| strings.TrimSpace(s.PolicyID) != exitpolicy.CommonLadderRunner {` | taken: `TestKnownLegacyIdentityIsResolvedInMemoryWithoutBackfill` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B11 | `else at 652:10` | `} else {` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | 해당 없음(편집 전) | — |
| B12 | `if at 647:4` | `if identityErr == nil {` | taken: `TestKnownLegacyIdentityIsResolvedInMemoryWithoutBackfill` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B13 | `else at 649:11` | `} else {` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | 해당 없음(편집 전) | — |
| B14 | `if at 657:2` | `if !status.Valid {` | taken: `TestLegacyDetectionRequiresEveryV10ColumnToBeNull`, `TestA111MaxExitObservationCycleIgnoresEveryOutOfScopeEvidenceShape` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B15 | `if at 663:2` | `if !policyID.Valid \|\| !version.Valid \|\| !digest.Valid \|\| !generation.Valid {` | taken: `TestPositionPolicyReleaseRemovesExactGenerationFromWorkingSet`, `TestEvaluatedTupleRequiresEveryNonOptionalFlattenedColumn` 외 1 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B16 | `if at 669:2` | `if err := identity.Validate(); err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReadoptResetsExitStateAtFreshT0`, `TestPositionPolicyReleaseAndReadoptRequireExternalAdoptionAtJournalBoundary` | 해당 없음(편집 전) | — |
| B17 | `if at 675:2` | `if status.String == SnapshotStatusSeed {` | taken: `TestPositionPolicyReadoptResetsExitStateAtFreshT0`, `TestPositionPolicyReleaseAndReadoptRequireExternalAdoptionAtJournalBoundary` 외 72 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B18 | `if at 676:3` | `if snapshotID.Valid \|\| decisionID.Valid \|\| observationID.Valid \|\| nextTarget.Valid \|\|` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReadoptResetsExitStateAtFreshT0`, `TestPositionPolicyReleaseAndReadoptRequireExternalAdoptionAtJournalBoundary` | 해당 없음(편집 전) | — |
| B19 | `else at 681:10` | `} else {` | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReadoptResetsExitStateAtFreshT0`, `TestPositionPolicyReleaseAndReadoptRequireExternalAdoptionAtJournalBoundary` | 해당 없음(편집 전) | — |
| B20 | `if at 689:2` | `if !full {` | taken: `TestEvaluatedTupleRequiresEveryNonOptionalFlattenedColumn` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B21 | `if at 695:2` | `if err != nil {` | taken: `TestExitSnapshotOutputDigestRejectsForgedDerivedLine`, `TestExitSnapshotCorruptionIsPerPositionAndNeverRecomputed` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B22 | `if at 701:2` | `if line.Policy != identity \|\| line.PositionID != s.PositionID \|\| line.PositionGeneration != generation.Int64 \|\|` | 시험 없음(본문 미실행) — 조건만 평가: `TestExitSnapshotPersistsWholeRecoveryCandidates`, `TestSavedMonotoneRecoveryCannotArmRecomputedOrder` | 해당 없음(편집 전) | — |
