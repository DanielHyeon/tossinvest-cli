# Branch Test Map: `ExitObserver.judgeLadder`

- Source: `internal/app/engine/exitloop.go` (1128-1195) — 편집 전 판(Go 소스 = base `bad2ba5f5` 와 같은 바이트). AST branches 8.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`, 편집 전 HEAD).
- a218 의 새 시험(design 「시험」 1~20)은 3.1 RED 에서 이 표에 더함.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 1131:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestARungTableSwappedUnderALivePositionIsRefused`, `TestARungTableShorterThanTheStoredIndexIsRefused` | 해당 없음(편집 전) | — |
| B2 | `if at 1135:2` | `if err := o.checkLadderPolicyStillFits(m, ladder); err != nil {` | taken: `TestARungTableSwappedUnderALivePositionIsRefused`, `TestARungTableShorterThanTheStoredIndexIsRefused` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B3 | `if at 1140:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA150ExistingExitRemainsManagedWhenLatchFails`, `TestA150StopBreachUsesSellableFloorWhenLatchFails` | 해당 없음(편집 전) | — |
| B4 | `if at 1145:2` | `if m.state.PendingLevel != "" {` | taken: `TestA150RaisedFloorPersistsAcrossRestartAndPendingSell`, `TestA150FloorReconciliationPreservesExistingPendingSell` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B5 | `if at 1146:3` | `if idx, err := exitpolicy.RungIndex(m.state.PendingLevel); err == nil {` | taken: `TestA150FloorReconciliationPreservesExistingPendingSell` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B6 | `if at 1174:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA150ExistingExitRemainsManagedWhenLatchFails`, `TestA150StopBreachUsesSellableFloorWhenLatchFails` | 해당 없음(편집 전) | — |
| B7 | `if at 1187:2` | `if !o.quoteUsable(quote) {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA150ExistingExitRemainsManagedWhenLatchFails`, `TestA150StopBreachUsesSellableFloorWhenLatchFails` | 해당 없음(편집 전) | — |
| B8 | `if at 1190:2` | `if !o.requiresFullJudgement(m, snapshot) {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA150ExistingExitRemainsManagedWhenLatchFails`, `TestA150StopBreachUsesSellableFloorWhenLatchFails` | 해당 없음(편집 전) | — |
