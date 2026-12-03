# Branch Test Map: `ExitObserver.judge`

- Source: `internal/app/engine/exitloop.go` (1034-1081) — 편집 후 판(a218 GREEN, HEAD `7a5fc9add` + 작업 트리). AST branches 9.
- RED observed: 그 분기를 타는 시험 중 `analysis/tdd/red.txt` 에 FAIL 로 적힌 a218 시험이 있으면 그 이름, 없으면 기존 동작(RED 대상 아님). GREEN 은 편집 후 커버리지 실측(`analysis/harness/btm-coverage-post.json` · `.log`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 1036:2` | `if !o.quoteUsable(quote) {` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` | —(기존 동작 · RED 대상 아님) | — |
| B2 | `if at 1043:2` | `if o.noteHeldProposal(ctx, m) {` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` | —(기존 동작 · RED 대상 아님) | — |
| B3 | `if at 1046:2` | `if m.identityErr != nil {` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` | —(기존 동작 · RED 대상 아님) | — |
| B4 | `if at 1050:2` | `if m.reJudge {` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` | —(기존 동작 · RED 대상 아님) | — |
| B5 | `if at 1060:3` | `if err := o.opts.Journal.StampExitSnapshotQuarantineSelector(ctx,` | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) | —(기존 동작 · RED 대상 아님) | — |
| B6 | `if at 1068:2` | `if err != nil {` | taken: `TestA218AnUnpricedBreakEvenIsRefusedAsBefore` | —(기존 동작 · RED 대상 아님) | PASS · taken(커버리지) |
| B7 | `switch at 1075:2` | `switch m.state.PolicyKind {` | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` | —(기존 동작 · RED 대상 아님) | — |
| B8 | `case at 1076:2` | `case journal.ExitPolicyLadder:` | taken: `TestARungTableSwappedUnderALivePositionIsRefused`, `TestARungTableShorterThanTheStoredIndexIsRefused` 외 21 | FAIL(red.txt): `TestA218BreachedStoredStopIsArmedInTheAdmittedFloorCycle` 외 5 | PASS · taken(커버리지) |
| B9 | `case at 1078:2` | `default:` | taken: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` 외 45 | FAIL(red.txt): `TestA218EngineEntryProtectionStaysMatchedAfterTheFloor` 외 7 | PASS · taken(커버리지) |
