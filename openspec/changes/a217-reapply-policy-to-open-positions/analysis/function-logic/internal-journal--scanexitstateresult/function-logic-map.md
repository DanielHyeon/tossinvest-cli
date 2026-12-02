# Function Logic Map: `scanExitStateResult`

- Source: `internal/journal/exit_snapshot.go` (586-714)
- Qualified: `scanExitStateResult`
- Revision: `current` — 편집 전 판(Go 소스 = base `dace86eac` 와 같은 바이트), `source_sha256` 09af632ae5847ce0…
- AST evidence: `ast.json` — AST branches 22 · returns 12 · calls 17
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** exit_states 한 행을 ExitState 로 읽고 v10 스냅숏 튜플(SEED · EVALUATED)의 완전성 · 평탄 열 일치를 검사함.

**a217 편집 예정(design).** M2: 판정 경로가 lifecycle version 을 들고 가도록 SELECT(`exitStateSelect` 상수) 열 · Scan 인자 · ExitState 필드 추가.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `row` | exitStateSelect 열 | SQL | B1 · B2 → 오류 |

불변식: SEED 면 13 증거 열 전부 NULL(B17 · B18), EVALUATED 면 전부 채워짐(B20) — 어기면 손상.

## Branches and early returns

Exact AST return positions: 603:3, 606:3, 614:3, 655:3, 661:3, 666:3, 672:3, 684:3, 692:3, 698:3, 710:3, 713:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 602:2` | `if errors.Is(err, sql.ErrNoRows) {` | 원문 참조(편집 전) | return(L603) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReleaseRemovesExactGenerationFromWorkingSet`, `TestPositionPolicyReadoptResetsExitStateAtFreshT0` |
| B2 | `if at 605:2` | `if err != nil {` | 원문 참조(편집 전) | return(L606) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReleaseRemovesExactGenerationFromWorkingSet`, `TestPositionPolicyReadoptResetsExitStateAtFreshT0` |
| B3 | `if at 609:2` | `if rung.Valid {` | 원문 참조(편집 전) | — | taken: `TestACancelledRungIsProposableAgain`, `TestTheFirstRungActivationIsRecordedRatherThanQuarantined` |
| B4 | `if at 613:2` | `if s.LifecycleGeneration < 1 {` | 원문 참조(편집 전) | return(L614) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReleaseRemovesExactGenerationFromWorkingSet`, `TestPositionPolicyReadoptResetsExitStateAtFreshT0` |
| B5 | `if at 618:2` | `if policyID.Valid {` | 원문 참조(편집 전) | — | taken: `TestPositionPolicyReadoptResetsExitStateAtFreshT0`, `TestPositionPolicyReleaseAndReadoptRequireExternalAdoptionAtJournalBoundary` 외 72 |
| B6 | `if at 621:2` | `if generation.Valid {` | 원문 참조(편집 전) | — | taken: `TestPositionPolicyReleaseRemovesExactGenerationFromWorkingSet`, `TestPositionPolicyReadoptResetsExitStateAtFreshT0` 외 74 |
| B7 | `if at 624:2` | `if status.Valid {` | 원문 참조(편집 전) | — | taken: `TestPositionPolicyReleaseRemovesExactGenerationFromWorkingSet`, `TestPositionPolicyReadoptResetsExitStateAtFreshT0` 외 73 |
| B8 | `range at 637:2` | `for _, present := range v10Evidence {` | 원문 참조(편집 전) | — | taken: `TestPositionPolicyReleaseRemovesExactGenerationFromWorkingSet`, `TestPositionPolicyReadoptResetsExitStateAtFreshT0` 외 74 |
| B9 | `if at 640:2` | `if !anyV10 {` | 원문 참조(편집 전) | — | taken: `TestKnownLegacyIdentityIsResolvedInMemoryWithoutBackfill` |
| B10 | `if at 645:3` | `if s.PolicyKind != ExitPolicyLadder \|\| strings.TrimSpace(s.PolicyID) != exitpolicy.CommonLadderRunner {` | 원문 참조(편집 전) | — | taken: `TestKnownLegacyIdentityIsResolvedInMemoryWithoutBackfill` |
| B11 | `else at 652:10` | `} else {` | 원문 참조(편집 전) | return(L655) | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B12 | `if at 647:4` | `if identityErr == nil {` | 원문 참조(편집 전) | — | taken: `TestKnownLegacyIdentityIsResolvedInMemoryWithoutBackfill` |
| B13 | `else at 649:11` | `} else {` | 원문 참조(편집 전) | — | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B14 | `if at 657:2` | `if !status.Valid {` | 원문 참조(편집 전) | return(L661) | taken: `TestLegacyDetectionRequiresEveryV10ColumnToBeNull`, `TestA111MaxExitObservationCycleIgnoresEveryOutOfScopeEvidenceShape` |
| B15 | `if at 663:2` | `if !policyID.Valid \|\| !version.Valid \|\| !digest.Valid \|\| !generation.Valid {` | 원문 참조(편집 전) | return(L666) | taken: `TestPositionPolicyReleaseRemovesExactGenerationFromWorkingSet`, `TestEvaluatedTupleRequiresEveryNonOptionalFlattenedColumn` 외 1 |
| B16 | `if at 669:2` | `if err := identity.Validate(); err != nil {` | 원문 참조(편집 전) | return(L672) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReadoptResetsExitStateAtFreshT0`, `TestPositionPolicyReleaseAndReadoptRequireExternalAdoptionAtJournalBoundary` |
| B17 | `if at 675:2` | `if status.String == SnapshotStatusSeed {` | 원문 참조(편집 전) | — | taken: `TestPositionPolicyReadoptResetsExitStateAtFreshT0`, `TestPositionPolicyReleaseAndReadoptRequireExternalAdoptionAtJournalBoundary` 외 72 |
| B18 | `if at 676:3` | `if snapshotID.Valid \|\| decisionID.Valid \|\| observationID.Valid \|\| nextTarget.Valid \|\|` | 원문 참조(편집 전) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReadoptResetsExitStateAtFreshT0`, `TestPositionPolicyReleaseAndReadoptRequireExternalAdoptionAtJournalBoundary` |
| B19 | `else at 681:10` | `} else {` | 원문 참조(편집 전) | return(L684) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReadoptResetsExitStateAtFreshT0`, `TestPositionPolicyReleaseAndReadoptRequireExternalAdoptionAtJournalBoundary` |
| B20 | `if at 689:2` | `if !full {` | 원문 참조(편집 전) | return(L692) | taken: `TestEvaluatedTupleRequiresEveryNonOptionalFlattenedColumn` |
| B21 | `if at 695:2` | `if err != nil {` | 원문 참조(편집 전) | return(L698) | taken: `TestExitSnapshotOutputDigestRejectsForgedDerivedLine`, `TestExitSnapshotCorruptionIsPerPositionAndNeverRecomputed` |
| B22 | `if at 701:2` | `if line.Policy != identity \|\| line.PositionID != s.PositionID \|\| line.PositionGeneration != generation.Int64 \|\|` | 원문 참조(편집 전) | return(L710) | 시험 없음(본문 미실행) — 조건만 평가: `TestExitSnapshotPersistsWholeRecoveryCandidates`, `TestSavedMonotoneRecoveryCannotArmRecomputedOrder` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `row.Scan` | 기계 열거(pre-edit) | 원문 L596 참조 | AST L596 |
| `errors.Is` | 기계 열거(pre-edit) | 원문 L602 참조 | AST L602 |
| `fmt.Errorf` | 기계 열거(pre-edit) | 원문 L606 참조 | AST L606 |
| `int` | 기계 열거(pre-edit) | 원문 L610 참조 | AST L610 |
| `strings.TrimSpace` | 기계 열거(pre-edit) | 원문 L645 참조 | AST L645 |
| `legacyPolicyIdentity` | 기계 열거(pre-edit) | 원문 L646 참조 | AST L646 |
| `identity.Validate` | 기계 열거(pre-edit) | 원문 L669 참조 | AST L669 |
| `decodeStoredSnapshot` | 기계 열거(pre-edit) | 원문 L694 참조 | AST L694 |
| `string` | 기계 열거(pre-edit) | 원문 L705 참조 | AST L705 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a217 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: Scan 인자 · 필드 추가만, 튜플 판정 갈래 무편집.
- High-risk impact: yes(판정 입력 행).
