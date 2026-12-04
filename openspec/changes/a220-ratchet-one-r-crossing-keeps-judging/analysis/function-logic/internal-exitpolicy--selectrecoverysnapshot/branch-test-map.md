# Branch Test Map: `SelectRecoverySnapshot`

- Source: `internal/exitpolicy/recovery.go` (134-172) — 편집 전 판(Go 소스 = base `8faf9fbd6` 와 같은 바이트). AST branches 10.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`, 편집 전 HEAD).
- a220 의 새 시험(design 「시험」 1~13)은 3.1 RED 에서 이 표에 더함.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 135:2` | `if err := validateRecoverySnapshot(recomputed); err != nil {` | taken: `TestRecoveryRefusesCrossedAxesAndPolicyDrift`, `TestAnUnrankedRatchetLevelIsStillRefused` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B2 | `if at 138:2` | `if saved == nil {` | taken: `TestTheFirstRungActivationIsRecordedRatherThanQuarantined`, `TestAGenuinelyAmbiguousJudgementIsStillQuarantined` 외 12 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B3 | `if at 141:2` | `if err := validateRecoverySnapshot(*saved); err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestRecoverySelectsOneWholeCoherentSnapshot`, `TestRecoveryRefusesCrossedAxesAndPolicyDrift` | 해당 없음(편집 전) | — |
| B4 | `if at 144:2` | `if saved.PositionID != recomputed.PositionID \|\| saved.PositionGeneration != recomputed.PositionGeneration \|\|` | taken: `TestRecoveryRefusesCrossedAxesAndPolicyDrift`, `TestIdentityDriftIsStillRefusedAcrossRungs` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B5 | `if at 151:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestRecoverySelectsOneWholeCoherentSnapshot`, `TestRecoveryRefusesCrossedAxesAndPolicyDrift` | 해당 없음(편집 전) | — |
| B6 | `if at 155:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestRecoverySelectsOneWholeCoherentSnapshot`, `TestRecoveryRefusesCrossedAxesAndPolicyDrift` | 해당 없음(편집 전) | — |
| B7 | `if at 159:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestRecoverySelectsOneWholeCoherentSnapshot`, `TestRecoveryRefusesCrossedAxesAndPolicyDrift` | 해당 없음(편집 전) | — |
| B8 | `if at 162:2` | `if stage == 0 && (saved.NextTarget != recomputed.NextTarget \|\| saved.NextProtection != recomputed.NextProtection) {` | taken: `TestRecoveryRefusesCrossedAxesAndPolicyDrift`, `TestEqualStageWithDifferentDerivedLinesIsStillRefused` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B9 | `if at 165:2` | `if protection >= 0 && high >= 0 && stage >= 0 {` | taken: `TestRecoverySelectsOneWholeCoherentSnapshot`, `TestFirstRungActivationIsAForwardMove` 외 2 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B10 | `if at 168:2` | `if protection <= 0 && high <= 0 && stage <= 0 {` | taken: `TestRecoverySelectsOneWholeCoherentSnapshot`, `TestARecomputationThatLostItsRungKeepsTheSavedCandidate` 외 3 | 해당 없음(편집 전) | PASS · taken(커버리지) |
