# Branch Test Map: `scanExitProgress`

- Source: `internal/journal/exit_state.go` (671-704) — 편집 전 판(Go 소스 = base `dace86eac` 와 같은 바이트). AST branches 5.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`, 편집 전 HEAD).
- a217 의 새 시험(design §4 의 1~11)은 3.1 RED 에서 이 표에 더함.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 685:2` | `if errors.Is(err, sql.ErrNoRows) {` | 시험 없음(본문 미실행) — 조건만 평가: `TestLateOldGenerationJudgementIsQuarantined`, `TestAJudgementAdvancesTheStateAndAppendsAnEvent` | 해당 없음(편집 전) | — |
| B2 | `if at 688:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestLateOldGenerationJudgementIsQuarantined`, `TestAJudgementAdvancesTheStateAndAppendsAnEvent` | 해당 없음(편집 전) | — |
| B3 | `if at 692:2` | `if rung.Valid {` | 시험 없음(본문 미실행) — 조건만 평가: `TestLateOldGenerationJudgementIsQuarantined`, `TestAJudgementAdvancesTheStateAndAppendsAnEvent` | 해당 없음(편집 전) | — |
| B4 | `if at 696:2` | `if effective.Valid {` | taken: `TestExitSnapshotPersistsWholeRecoveryCandidates`, `TestSavedMonotoneRecoveryCannotArmRecomputedOrder` 외 16 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B5 | `if at 698:3` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestExitSnapshotPersistsWholeRecoveryCandidates`, `TestSavedMonotoneRecoveryCannotArmRecomputedOrder` | 해당 없음(편집 전) | — |
