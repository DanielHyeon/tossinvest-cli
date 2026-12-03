# Branch Test Map: `ExitObserver.judgeRatchet`

- Source: `internal/app/engine/exitloop.go` (1093-1150) — 편집 후 판(a218 GREEN, HEAD `5f7fc848a` + 작업 트리). AST branches 7.
- RED observed: 그 분기를 타는 시험 중 `analysis/tdd/red.txt` 에 FAIL 로 적힌 a218 시험이 있으면 그 이름, 없으면 기존 동작(RED 대상 아님). GREEN 은 편집 후 커버리지 실측(`analysis/harness/btm-coverage-post.json` · `.log`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 1096:2` | `if err != nil \|\| !samePolicyIdentity(m.policyIdentity, activeIdentity) {` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` | —(기존 동작 · RED 대상 아님) | — |
| B2 | `if at 1097:3` | `if err == nil {` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | —(기존 동작 · RED 대상 아님) | — |
| B3 | `if at 1107:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` | —(기존 동작 · RED 대상 아님) | — |
| B4 | `if at 1127:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` | —(기존 동작 · RED 대상 아님) | — |
| B5 | `if at 1133:2` | `if o.trailingFloorMustYield(m, snapshot) {` | taken: `TestA218RatchetBreakevenStageCommitsWithoutTheFloor`, `TestA218RatchetPartialCrossingMatchesOff` 외 1 | FAIL(red.txt): `TestA218RatchetHalfRiskAndPartialLockTakeTheFloor` | PASS · taken(커버리지) |
| B6 | `if at 1140:2` | `if !o.quoteUsable(quote) {` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` | —(기존 동작 · RED 대상 아님) | — |
| B7 | `if at 1143:2` | `if !o.requiresFullJudgement(m, snapshot) {` | taken: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASustainedOutageBlocksEntriesAndAlertsOnce` 외 14 | FAIL(red.txt): `TestA218GivebackMarksRecordEachFirstCrossingOnce` 외 2 | PASS · taken(커버리지) |
