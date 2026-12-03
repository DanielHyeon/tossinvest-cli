# Branch Test Map: `ExitObserver.checkLadderPolicyStillFits`

- Source: `internal/app/engine/exitloop.go` (1286-1312) — 편집 전 판(Go 소스 = base `bad2ba5f5` 와 같은 바이트). AST branches 5.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`, 편집 전 HEAD).
- a218 의 새 시험(design 「시험」 1~20)은 3.1 RED 에서 이 표에 더함.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 1288:2` | `if rung < 0 {` | taken: `TestA150ExistingExitRemainsManagedWhenLatchFails`, `TestA150StopBreachUsesSellableFloorWhenLatchFails` 외 7 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B2 | `if at 1291:2` | `if rung >= len(ladder.Rungs) {` | taken: `TestARungTableShorterThanTheStoredIndexIsRefused` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B3 | `if at 1298:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestARungTableSwappedUnderALivePositionIsRefused` | 해당 없음(편집 전) | — |
| B4 | `if at 1302:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestARungTableSwappedUnderALivePositionIsRefused` | 해당 없음(편집 전) | — |
| B5 | `if at 1305:2` | `if cmp > 0 {` | taken: `TestARungTableSwappedUnderALivePositionIsRefused` | 해당 없음(편집 전) | PASS · taken(커버리지) |
