# Branch Test Map: `compareRecoveryStage`

- Source: `internal/exitpolicy/recovery.go` (284-316) — 편집 전 판(Go 소스 = base `8faf9fbd6` 와 같은 바이트). AST branches 12.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`, 편집 전 HEAD).
- a220 의 새 시험(design 「시험」 1~13)은 3.1 RED 에서 이 표에 더함.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 285:2` | `if a.ActiveRung != NoRung \|\| b.ActiveRung != NoRung {` | taken: `TestFirstRungActivationIsAForwardMove`, `TestARecomputationThatLostItsRungKeepsTheSavedCandidate` 외 3 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B2 | `switch at 286:3` | `switch {` | 시험 없음(본문 미실행) — 조건만 평가: `TestFirstRungActivationIsAForwardMove`, `TestARecomputationThatLostItsRungKeepsTheSavedCandidate` | 해당 없음(편집 전) | — |
| B3 | `case at 287:3` | `case a.ActiveRung < b.ActiveRung:` | taken: `TestARecomputationThatLostItsRungKeepsTheSavedCandidate` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B4 | `case at 289:3` | `case a.ActiveRung > b.ActiveRung:` | taken: `TestFirstRungActivationIsAForwardMove`, `TestCrossedAxesAcrossRungsAreStillRefused` 외 1 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B5 | `case at 291:3` | `default:` | taken: `TestEqualStageWithDifferentDerivedLinesIsStillRefused` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B6 | `range at 296:3` | `for i, candidate := range []Level{LevelNone, LevelHalfRisk, LevelBreakeven, LevelPartialLock, LevelProfitLock} {` | taken: `TestRecoverySelectsOneWholeCoherentSnapshot`, `TestRecoveryRefusesCrossedAxesAndPolicyDrift` 외 3 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B7 | `if at 297:4` | `if level == candidate {` | taken: `TestRecoverySelectsOneWholeCoherentSnapshot`, `TestRecoveryRefusesCrossedAxesAndPolicyDrift` 외 3 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B8 | `if at 305:2` | `if !aok \|\| !bok {` | 시험 없음(본문 미실행) — 조건만 평가: `TestRecoverySelectsOneWholeCoherentSnapshot`, `TestRecoveryRefusesCrossedAxesAndPolicyDrift` | 해당 없음(편집 전) | — |
| B9 | `switch at 308:2` | `switch {` | 시험 없음(본문 미실행) — 조건만 평가: `TestRecoverySelectsOneWholeCoherentSnapshot`, `TestRecoveryRefusesCrossedAxesAndPolicyDrift` | 해당 없음(편집 전) | — |
| B10 | `case at 309:2` | `case ar < br:` | taken: `TestRecoverySelectsOneWholeCoherentSnapshot`, `TestRatchetLevelRankingIsUnchanged` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B11 | `case at 311:2` | `case ar > br:` | taken: `TestRecoverySelectsOneWholeCoherentSnapshot`, `TestRecoveryRefusesCrossedAxesAndPolicyDrift` 외 1 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B12 | `case at 313:2` | `default:` | taken: `TestRecoveryRefusesCrossedAxesAndPolicyDrift`, `TestExitSnapshotPersistsWholeRecoveryCandidates` 외 1 | 해당 없음(편집 전) | PASS · taken(커버리지) |
