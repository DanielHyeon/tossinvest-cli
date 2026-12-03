# Branch Test Map: `ExitObserver.judge`

- Source: `internal/app/engine/exitloop.go` (1034-1081) — 편집 전 판(Go 소스 = base `2a7fa2cad` 와 같은 바이트). AST branches 9.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`, 편집 전 HEAD).
- a219 의 새 시험(design 「시험」 1~10)은 3.1 RED 에서 이 표에 더함.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 1036:2` | `if !o.quoteUsable(quote) {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA218AnUnpricedBreakEvenIsRefusedAsBefore`, `TestA218FitCheckComparesThePreFloorValue` | 해당 없음(편집 전) | — |
| B2 | `if at 1043:2` | `if o.noteHeldProposal(ctx, m) {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA218AnUnpricedBreakEvenIsRefusedAsBefore`, `TestA218FitCheckComparesThePreFloorValue` | 해당 없음(편집 전) | — |
| B3 | `if at 1046:2` | `if m.identityErr != nil {` | taken: `TestA090R16AJudgementThatEndsAtOnceStillCountsAsObserved` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B4 | `if at 1050:2` | `if m.reJudge {` | taken: `TestA090R16AJudgementThatEndsAtOnceStillCountsAsObserved` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B5 | `if at 1060:3` | `if err := o.opts.Journal.StampExitSnapshotQuarantineSelector(ctx,` | 시험 없음(본문 미실행) — 조건만 평가: `TestA090R16AJudgementThatEndsAtOnceStillCountsAsObserved` | 해당 없음(편집 전) | — |
| B6 | `if at 1068:2` | `if err != nil {` | taken: `TestA218AnUnpricedBreakEvenIsRefusedAsBefore` | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B7 | `switch at 1075:2` | `switch m.state.PolicyKind {` | 시험 없음(본문 미실행) — 조건만 평가: `TestA218FitCheckComparesThePreFloorValue`, `TestA218RevertKeepsTheAdmittedFloorAndItsFence` | 해당 없음(편집 전) | — |
| B8 | `case at 1076:2` | `case journal.ExitPolicyLadder:` | taken: `TestA218FitCheckComparesThePreFloorValue`, `TestA218RevertKeepsTheAdmittedFloorAndItsFence` 외 19 | 해당 없음(편집 전) | PASS · taken(커버리지) |
| B9 | `case at 1078:2` | `default:` | taken: `TestA218EngineEntryProtectionStaysMatchedAfterTheFloor`, `TestA218FloorCycleMeetsTheFenceWhenTheRowMoved` 외 60 | 해당 없음(편집 전) | PASS · taken(커버리지) |
