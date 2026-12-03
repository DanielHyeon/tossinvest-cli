# Branch Test Map: `ExitObserver.judgeRatchet`

- Source: `internal/app/engine/exitloop.go` (1102-1159) — 편집 후 판(a218 GREEN, HEAD `7a5fc9add` + 작업 트리). AST branches 7.
- RED observed: 그 분기를 타는 시험 중 `analysis/tdd/red.txt` 에 FAIL 로 적힌 a218 시험이 있으면 그 이름, 없으면 기존 동작(RED 대상 아님). GREEN 은 편집 후 커버리지 실측(`analysis/harness/btm-coverage-post.json` · `.log`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 1105:2` | `if err != nil \|\| !samePolicyIdentity(m.policyIdentity, activeIdentity) {` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` | —(기존 동작 · RED 대상 아님) | — |
| B2 | `if at 1106:3` | `if err == nil {` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | —(기존 동작 · RED 대상 아님) | — |
| B3 | `if at 1116:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` | —(기존 동작 · RED 대상 아님) | — |
| B4 | `if at 1136:2` | `if err != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` | —(기존 동작 · RED 대상 아님) | — |
| B5 | `if at 1142:2` | `if o.trailingFloorMustYield(m, snapshot) {` | taken: `TestA218RatchetBreakevenStageCommitsWithoutTheFloor`, `TestA218RatchetPartialCrossingMatchesOff` 외 1 | FAIL(red.txt): `TestA218RatchetHalfRiskAndPartialLockTakeTheFloor` | PASS · taken(커버리지) |
| B6 | `if at 1149:2` | `if !o.quoteUsable(quote) {` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` | —(기존 동작 · RED 대상 아님) | — |
| B7 | `if at 1152:2` | `if !o.requiresFullJudgement(m, snapshot) {` | taken: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASustainedOutageBlocksEntriesAndAlertsOnce` 외 14 | FAIL(red.txt): `TestA218GivebackMarksRecordEachFirstCrossingOnce` 외 2 | PASS · taken(커버리지) |
