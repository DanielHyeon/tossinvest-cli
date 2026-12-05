# Branch Test Map: `compareRecoveryStage`

- Source: `internal/exitpolicy/recovery.go` (296-344) — 편집 후 판(a220 3.2 GREEN `d734beead` + 4.3 처분 doc 주석 · 시험 보강). AST branches 16.
- RED observed: 그 분기를 탄(taken) 시험 중 `analysis/tdd/red.txt` 에서 FAIL 한 것. GREEN: 편집 후 커버리지 실측(`analysis/harness/btm-coverage-post.json` · `.log`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 297:2` | `if a.ActiveRung != NoRung \|\| b.ActiveRung != NoRung {` | taken: `TestFirstRungActivationIsAForwardMove`, `TestARecomputationThatLostItsRungKeepsTheSavedCandidate` 외 4 | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a220 이전부터 있던 분기 또는 설계상 통과 — red.txt 머리 분류) | PASS · taken(커버리지) |
| B2 | `switch at 298:3` | `switch {` | 시험 없음(본문 미실행) — 조건만 평가: `TestFirstRungActivationIsAForwardMove`, `TestARecomputationThatLostItsRungKeepsTheSavedCandidate` | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a220 이전부터 있던 분기 또는 설계상 통과 — red.txt 머리 분류) | — |
| B3 | `case at 299:3` | `case a.ActiveRung < b.ActiveRung:` | taken: `TestARecomputationThatLostItsRungKeepsTheSavedCandidate` | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a220 이전부터 있던 분기 또는 설계상 통과 — red.txt 머리 분류) | PASS · taken(커버리지) |
| B4 | `case at 301:3` | `case a.ActiveRung > b.ActiveRung:` | taken: `TestFirstRungActivationIsAForwardMove`, `TestCrossedAxesAcrossRungsAreStillRefused` 외 2 | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a220 이전부터 있던 분기 또는 설계상 통과 — red.txt 머리 분류) | PASS · taken(커버리지) |
| B5 | `case at 303:3` | `default:` | taken: `TestEqualStageWithDifferentDerivedLinesIsStillRefused`, `TestA220LevelNoneAndRungPairsKeepRefusingDifferentNextLines` | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a220 이전부터 있던 분기 또는 설계상 통과 — red.txt 머리 분류) | PASS · taken(커버리지) |
| B6 | `range at 308:3` | `for i, candidate := range []Level{LevelNone, LevelHalfRisk, LevelBreakeven, LevelPartialLock, LevelProfitLock} {` | taken: `TestRecoverySelectsOneWholeCoherentSnapshot`, `TestRecoveryRefusesCrossedAxesAndPolicyDrift` 외 15 | FAIL(red.txt): `TestA220EmptyNextTargetIsTheLastLine`, `TestA220HalfRiskBreakEvenDigitsDoNotQuarantine` 외 7 | PASS · taken(커버리지) |
| B7 | `if at 309:4` | `if level == candidate {` | taken: `TestRecoverySelectsOneWholeCoherentSnapshot`, `TestRecoveryRefusesCrossedAxesAndPolicyDrift` 외 15 | FAIL(red.txt): `TestA220EmptyNextTargetIsTheLastLine`, `TestA220HalfRiskBreakEvenDigitsDoNotQuarantine` 외 7 | PASS · taken(커버리지) |
| B8 | `if at 317:2` | `if !aok \|\| !bok {` | 시험 없음(본문 미실행) — 조건만 평가: `TestRecoverySelectsOneWholeCoherentSnapshot`, `TestRecoveryRefusesCrossedAxesAndPolicyDrift` | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a220 이전부터 있던 분기 또는 설계상 통과 — red.txt 머리 분류) | — |
| B9 | `switch at 320:2` | `switch {` | 시험 없음(본문 미실행) — 조건만 평가: `TestRecoverySelectsOneWholeCoherentSnapshot`, `TestRecoveryRefusesCrossedAxesAndPolicyDrift` | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a220 이전부터 있던 분기 또는 설계상 통과 — red.txt 머리 분류) | — |
| B10 | `case at 321:2` | `case ar < br:` | taken: `TestRecoverySelectsOneWholeCoherentSnapshot`, `TestRatchetLevelRankingIsUnchanged` | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a220 이전부터 있던 분기 또는 설계상 통과 — red.txt 머리 분류) | PASS · taken(커버리지) |
| B11 | `case at 323:2` | `case ar > br:` | taken: `TestRecoverySelectsOneWholeCoherentSnapshot`, `TestRecoveryRefusesCrossedAxesAndPolicyDrift` 외 1 | FAIL(red.txt): `TestRecoveryRefusesCrossedAxesAndPolicyDrift` | PASS · taken(커버리지) |
| B12 | `if at 329:2` | `if a.RatchetLevel == LevelNone {` | taken: `TestA220LevelNoneAndRungPairsKeepRefusingDifferentNextLines`, `TestExitSnapshotPersistsWholeRecoveryCandidates` 외 1 | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a220 이전부터 있던 분기 또는 설계상 통과 — red.txt 머리 분류) | PASS · taken(커버리지) |
| B13 | `switch at 333:2` | `switch {` | 시험 없음(본문 미실행) — 조건만 평가: `TestRecoveryRefusesCrossedAxesAndPolicyDrift`, `TestA220SameStageForwardTargetIsAForwardMove` | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a220 이전부터 있던 분기 또는 설계상 통과 — red.txt 머리 분류) | — |
| B14 | `case at 334:2` | `case at == bt:` | taken: `TestRecoveryRefusesCrossedAxesAndPolicyDrift`, `TestA220HalfRiskBreakEvenDigitsDoNotQuarantine` 외 6 | FAIL(red.txt): `TestA220HalfRiskBreakEvenDigitsDoNotQuarantine`, `TestA220ManualSellsInTheSameStageKeepJudging` 외 3 | PASS · taken(커버리지) |
| B15 | `case at 336:2` | `case at == "":` | taken: `TestA220EmptyNextTargetIsTheLastLine` | FAIL(red.txt): `TestA220EmptyNextTargetIsTheLastLine` | PASS · taken(커버리지) |
| B16 | `case at 339:2` | `case bt == "":` | taken: `TestA220EmptyNextTargetIsTheLastLine` | FAIL(red.txt): `TestA220EmptyNextTargetIsTheLastLine` | PASS · taken(커버리지) |
