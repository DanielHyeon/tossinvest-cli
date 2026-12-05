# Branch Test Map: `ExitObserver.judge`

- Source: `internal/app/engine/exitloop.go` (1034-1081) — 편집 후 판(a219 3.2 GREEN). AST branches 9.
- RED observed: 그 분기를 탄(taken) 시험 중 `analysis/tdd/red.txt`((A0)·(B))에서 FAIL 한 것. GREEN: 편집 후 커버리지 실측(`analysis/harness/btm-coverage-post.json` · `.log`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 1036:2` | `if !o.quoteUsable(quote) {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA218AnUnpricedBreakEvenIsRefusedAsBefore`, `TestA218FitCheckComparesThePreFloorValue` | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a219 이전부터 있던 분기 또는 설계상 통과 — red.txt 끝 절) | — |
| B2 | `if at 1043:2` | `if o.noteHeldProposal(ctx, m) {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA218AnUnpricedBreakEvenIsRefusedAsBefore`, `TestA218FitCheckComparesThePreFloorValue` | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a219 이전부터 있던 분기 또는 설계상 통과 — red.txt 끝 절) | — |
| B3 | `if at 1046:2` | `if m.identityErr != nil {` | taken: `TestA090R16AJudgementThatEndsAtOnceStillCountsAsObserved` | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a219 이전부터 있던 분기 또는 설계상 통과 — red.txt 끝 절) | PASS · taken(커버리지) |
| B4 | `if at 1050:2` | `if m.reJudge {` | taken: `TestA090R16AJudgementThatEndsAtOnceStillCountsAsObserved` | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a219 이전부터 있던 분기 또는 설계상 통과 — red.txt 끝 절) | PASS · taken(커버리지) |
| B5 | `if at 1060:3` | `if err := o.opts.Journal.StampExitSnapshotQuarantineSelector(ctx,` | 시험 없음(본문 미실행) — 조건만 평가: `TestA090R16AJudgementThatEndsAtOnceStillCountsAsObserved` | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a219 이전부터 있던 분기 또는 설계상 통과 — red.txt 끝 절) | — |
| B6 | `if at 1068:2` | `if err != nil {` | taken: `TestA218AnUnpricedBreakEvenIsRefusedAsBefore` | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a219 이전부터 있던 분기 또는 설계상 통과 — red.txt 끝 절) | PASS · taken(커버리지) |
| B7 | `switch at 1075:2` | `switch m.state.PolicyKind {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA218FitCheckComparesThePreFloorValue`, `TestA218RevertKeepsTheAdmittedFloorAndItsFence` | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a219 이전부터 있던 분기 또는 설계상 통과 — red.txt 끝 절) | — |
| B8 | `case at 1076:2` | `case journal.ExitPolicyLadder:` | taken: `TestA218FitCheckComparesThePreFloorValue`, `TestA218RevertKeepsTheAdmittedFloorAndItsFence` 외 20 | RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a219 이전부터 있던 분기 또는 설계상 통과 — red.txt 끝 절) | PASS · taken(커버리지) |
| B9 | `case at 1078:2` | `default:` | taken: `TestA218EngineEntryProtectionStaysMatchedAfterTheFloor`, `TestA218FloorCycleMeetsTheFenceWhenTheRowMoved` 외 68 | FAIL(red.txt): `TestA219DeploymentMomentPutsTheFloorJustUnderTheQuote`, `TestA219MixedCycleUsesEachPositionsOwnBreakEven` 외 5 | PASS · taken(커버리지) |
