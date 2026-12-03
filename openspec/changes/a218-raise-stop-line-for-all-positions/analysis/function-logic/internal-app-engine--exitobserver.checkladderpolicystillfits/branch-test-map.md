# Branch Test Map: `ExitObserver.checkLadderPolicyStillFits`

- Source: `internal/app/engine/exitloop.go` (1319-1346) — 편집 후 판(a218 GREEN, HEAD `11c1df0c7` + 작업 트리). AST branches 5.
- RED observed: 그 분기를 타는 시험 중 `analysis/tdd/red.txt` 에 FAIL 로 적힌 a218 시험이 있으면 그 이름, 없으면 기존 동작(RED 대상 아님). GREEN 은 편집 후 커버리지 실측(`analysis/harness/btm-coverage-post.json` · `.log`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 1321:2` | `if rung < 0 {` | taken: `TestA150ExistingExitRemainsManagedWhenLatchFails`, `TestA150StopBreachUsesSellableFloorWhenLatchFails` 외 17 | FAIL(red.txt): `TestA218BreachedStoredStopIsArmedInTheAdmittedFloorCycle` 외 4 | PASS · taken(커버리지) |
| B2 | `if at 1324:2` | `if rung >= len(ladder.Rungs) {` | taken: `TestARungTableShorterThanTheStoredIndexIsRefused` | —(기존 동작 · RED 대상 아님) | PASS · taken(커버리지) |
| B3 | `if at 1331:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestARungTableSwappedUnderALivePositionIsRefused`, `TestA218FitCheckKeepsTheAdmittedValueWhenTheFloorIsDropped` | —(기존 동작 · RED 대상 아님) | — |
| B4 | `if at 1336:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestARungTableSwappedUnderALivePositionIsRefused`, `TestA218FitCheckKeepsTheAdmittedValueWhenTheFloorIsDropped` | —(기존 동작 · RED 대상 아님) | — |
| B5 | `if at 1339:2` | `if cmp > 0 {` | taken: `TestARungTableSwappedUnderALivePositionIsRefused`, `TestA218FitCheckComparesThePreFloorValue` | —(기존 동작 · RED 대상 아님) | PASS · taken(커버리지) |
