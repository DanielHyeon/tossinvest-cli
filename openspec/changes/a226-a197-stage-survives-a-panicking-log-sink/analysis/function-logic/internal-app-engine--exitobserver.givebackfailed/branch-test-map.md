# Branch Test Map: `ExitObserver.givebackFailed`

- Source: `internal/app/engine/a218_giveback.go` (141-155) — 편집 전 판(Go 소스 = base `c7fec3694` 와 같은 바이트 — HEAD 의 Go 차이는 증거 탐침 시험 파일 하나뿐). AST branches 2.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage-pre.json` · `.log`, 편집 전 HEAD).
- a226 의 새 시험(design 「시험」 1~8)은 3.1 RED 뒤 post 판에서 이 표에 들어감.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 143:2` | `if class != o.givebackFailClass {` | taken: `TestA218GivebackFailureDoesNotTouchTheJudgement`, `TestA218GivebackMemoryIsCommittedOnlyAndPruned` 외 2 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B2 | `if at 150:2` | `if now.Sub(o.givebackFailLoggedAt) >= givebackRepeatEvery {` | taken: `TestA218GivebackFailureLinesAreClassedAndBounded` | 해당 없음(편집 전) | PASS · taken(커버리지) |
