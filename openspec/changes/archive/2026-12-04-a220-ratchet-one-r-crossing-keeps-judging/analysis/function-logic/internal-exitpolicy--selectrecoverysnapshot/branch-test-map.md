# Branch Test Map: `SelectRecoverySnapshot`

- Source: `internal/exitpolicy/recovery.go` (141-184) — 편집 후 판(a220 3.2 GREEN `d734beead` + 4.3 처분 doc 주석 · 시험 보강). AST branches 10.
- RED observed: 그 분기를 탄(taken) 시험 중 `analysis/tdd/red.txt` 에서 FAIL 한 것. GREEN: 편집 후 커버리지 실측(`analysis/harness/btm-coverage-post.json` · `.log`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 142:2` | `if err := validateRecoverySnapshot(recomputed); err != nil {` | taken: `TestRecoveryRefusesCrossedAxesAndPolicyDrift`, `TestAnUnrankedRatchetLevelIsStillRefused` 외 1 | FAIL(red.txt): `TestRecoveryRefusesCrossedAxesAndPolicyDrift` | PASS · taken(커버리지) |
| B2 | `if at 145:2` | `if saved == nil {` | taken: `TestTheFirstRungActivationIsRecordedRatherThanQuarantined`, `TestAGenuinelyAmbiguousJudgementIsStillQuarantined` 외 18 | FAIL(red.txt): `TestA220ManualSellsInTheSameStageKeepJudging`, `TestA220OneRCrossingKeepsJudging` 외 1 | PASS · taken(커버리지) |
| B3 | `if at 148:2` | `if err := validateRecoverySnapshot(*saved); err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestRecoverySelectsOneWholeCoherentSnapshot`, `TestRecoveryRefusesCrossedAxesAndPolicyDrift` | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a220 이전부터 있던 분기 또는 설계상 통과 — red.txt 머리 분류) | — |
| B4 | `if at 151:2` | `if saved.PositionID != recomputed.PositionID \|\| saved.PositionGeneration != recomputed.PositionGeneration \|\|` | taken: `TestRecoveryRefusesCrossedAxesAndPolicyDrift`, `TestIdentityDriftIsStillRefusedAcrossRungs` 외 1 | FAIL(red.txt): `TestRecoveryRefusesCrossedAxesAndPolicyDrift` | PASS · taken(커버리지) |
| B5 | `if at 158:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestRecoverySelectsOneWholeCoherentSnapshot`, `TestRecoveryRefusesCrossedAxesAndPolicyDrift` | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a220 이전부터 있던 분기 또는 설계상 통과 — red.txt 머리 분류) | — |
| B6 | `if at 162:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestRecoverySelectsOneWholeCoherentSnapshot`, `TestRecoveryRefusesCrossedAxesAndPolicyDrift` | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a220 이전부터 있던 분기 또는 설계상 통과 — red.txt 머리 분류) | — |
| B7 | `if at 166:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestRecoverySelectsOneWholeCoherentSnapshot`, `TestRecoveryRefusesCrossedAxesAndPolicyDrift` | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a220 이전부터 있던 분기 또는 설계상 통과 — red.txt 머리 분류) | — |
| B8 | `if at 173:2` | `if stage == 0 && (saved.NextTarget != recomputed.NextTarget \|\|` | taken: `TestRecoveryRefusesCrossedAxesAndPolicyDrift`, `TestEqualStageWithDifferentDerivedLinesIsStillRefused` 외 5 | FAIL(red.txt): `TestA220ManualSellsInTheSameStageKeepJudging`, `TestA220OneRCrossingKeepsJudging` 외 1 | PASS · taken(커버리지) |
| B9 | `if at 177:2` | `if protection >= 0 && high >= 0 && stage >= 0 {` | taken: `TestRecoverySelectsOneWholeCoherentSnapshot`, `TestRecoveryRefusesCrossedAxesAndPolicyDrift` 외 11 | FAIL(red.txt): `TestA220EmptyNextTargetIsTheLastLine`, `TestA220HalfRiskBreakEvenDigitsDoNotQuarantine` 외 5 | PASS · taken(커버리지) |
| B10 | `if at 180:2` | `if protection <= 0 && high <= 0 && stage <= 0 {` | taken: `TestRecoverySelectsOneWholeCoherentSnapshot`, `TestARecomputationThatLostItsRungKeepsTheSavedCandidate` 외 5 | FAIL(red.txt): `TestA220EmptyNextTargetIsTheLastLine`, `TestA220SameStageRetreatingTargetAloneKeepsTheSavedCandidate` | PASS · taken(커버리지) |
