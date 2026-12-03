# Branch Test Map: `ExitObserver.judgeLadder`

- Source: `internal/app/engine/exitloop.go` (1161-1232) — 편집 후 판(a218 GREEN, HEAD `7a5fc9add` + 작업 트리). AST branches 9.
- RED observed: 그 분기를 타는 시험 중 `analysis/tdd/red.txt` 에 FAIL 로 적힌 a218 시험이 있으면 그 이름, 없으면 기존 동작(RED 대상 아님). GREEN 은 편집 후 커버리지 실측(`analysis/harness/btm-coverage-post.json` · `.log`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 1164:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestARungTableSwappedUnderALivePositionIsRefused`, `TestARungTableShorterThanTheStoredIndexIsRefused` | —(기존 동작 · RED 대상 아님) | — |
| B2 | `if at 1168:2` | `if err := o.checkLadderPolicyStillFits(m, ladder); err != nil {` | taken: `TestARungTableSwappedUnderALivePositionIsRefused`, `TestARungTableShorterThanTheStoredIndexIsRefused` 외 1 | —(기존 동작 · RED 대상 아님) | PASS · taken(커버리지) |
| B3 | `if at 1173:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA150ExistingExitRemainsManagedWhenLatchFails`, `TestA150StopBreachUsesSellableFloorWhenLatchFails` | —(기존 동작 · RED 대상 아님) | — |
| B4 | `if at 1178:2` | `if m.state.PendingLevel != "" {` | taken: `TestA150RaisedFloorPersistsAcrossRestartAndPendingSell`, `TestA150FloorReconciliationPreservesExistingPendingSell` 외 3 | FAIL(red.txt): `TestA218BreachedStoredStopClearsThePendingProposalInTheSameCycle` 외 1 | PASS · taken(커버리지) |
| B5 | `if at 1179:3` | `if idx, err := exitpolicy.RungIndex(m.state.PendingLevel); err == nil {` | taken: `TestA150FloorReconciliationPreservesExistingPendingSell`, `TestA218BreachedStoredStopClearsThePendingProposalInTheSameCycle` 외 2 | FAIL(red.txt): `TestA218BreachedStoredStopClearsThePendingProposalInTheSameCycle` 외 1 | PASS · taken(커버리지) |
| B6 | `if at 1207:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA150ExistingExitRemainsManagedWhenLatchFails`, `TestA150StopBreachUsesSellableFloorWhenLatchFails` | —(기존 동작 · RED 대상 아님) | — |
| B7 | `if at 1212:2` | `if o.trailingFloorMustYield(m, snapshot) {` | taken: `TestA218FitCheckComparesThePreFloorValue`, `TestA218RevertKeepsTheAdmittedFloorAndItsFence` 외 2 | FAIL(red.txt): `TestA218RungPromotionArmsWithoutTheFloorThenTheFloorCommits` | PASS · taken(커버리지) |
| B8 | `if at 1224:2` | `if !o.quoteUsable(quote) {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA150ExistingExitRemainsManagedWhenLatchFails`, `TestA150StopBreachUsesSellableFloorWhenLatchFails` | —(기존 동작 · RED 대상 아님) | — |
| B9 | `if at 1227:2` | `if !o.requiresFullJudgement(m, snapshot) {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA150ExistingExitRemainsManagedWhenLatchFails`, `TestA150StopBreachUsesSellableFloorWhenLatchFails` | —(기존 동작 · RED 대상 아님) | — |
