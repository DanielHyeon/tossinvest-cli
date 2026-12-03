# Function Logic Map: `ExitObserver.judgeLadder`

- Source: `internal/app/engine/exitloop.go` (1128-1195)
- Qualified: `ExitObserver.judgeLadder`
- Revision: `current` — 편집 전 판(Go 소스 = base `bad2ba5f5` 와 같은 바이트), `source_sha256` e130c6d92e115669…
- AST evidence: `ast.json` — AST branches 8 · returns 7 · calls 19
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** LADDER 판정: ladderFor → checkLadderPolicyStillFits → snapshotContext → EvaluateLadderSnapshot → ChangedFromState → requiresFullJudgement 로 refresh / record.

**a218 편집 예정(design · edit-surface).** D3: 평가(L1173) · B6(L1174) 뒤 · ChangedFromState(L1180) 앞에서 a218 하한이 섰으면 (a) `snapshot.ExecutableProposal()` 이 비지 않음 또는 (b) `exitpolicy.SelectRecoverySnapshot(저장 line, snapshot)` 오류일 때 a218 이 바꾼 값만 되돌려 같은 관측가로 재평가(또는 두 judgeX 가 부르는 새 헬퍼).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `m.state.Baseline` | overlay 뒤 값 | judge | — |

불변식: 평가 실패는 alertRefused 뒤 nil(다음 주기 재시도).

## Branches and early returns

Exact AST return positions: 1133:3, 1137:3, 1142:3, 1176:3, 1188:3, 1191:3, 1193:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 1131:2` | `if err != nil {` | 원문 참조(편집 전) | return(L1133) | 시험 없음(본문 미실행) — 조건만 평가: `TestARungTableSwappedUnderALivePositionIsRefused`, `TestARungTableShorterThanTheStoredIndexIsRefused` |
| B2 | `if at 1135:2` | `if err := o.checkLadderPolicyStillFits(m, ladder); err != nil {` | 원문 참조(편집 전) | return(L1137) | taken: `TestARungTableSwappedUnderALivePositionIsRefused`, `TestARungTableShorterThanTheStoredIndexIsRefused` |
| B3 | `if at 1140:2` | `if err != nil {` | 원문 참조(편집 전) | return(L1142) | 시험 없음(본문 미실행) — 조건만 평가: `TestA150ExistingExitRemainsManagedWhenLatchFails`, `TestA150StopBreachUsesSellableFloorWhenLatchFails` |
| B4 | `if at 1145:2` | `if m.state.PendingLevel != "" {` | 원문 참조(편집 전) | — | taken: `TestA150RaisedFloorPersistsAcrossRestartAndPendingSell`, `TestA150FloorReconciliationPreservesExistingPendingSell` |
| B5 | `if at 1146:3` | `if idx, err := exitpolicy.RungIndex(m.state.PendingLevel); err == nil {` | 원문 참조(편집 전) | — | taken: `TestA150FloorReconciliationPreservesExistingPendingSell` |
| B6 | `if at 1174:2` | `if err != nil {` | 원문 참조(편집 전) | return(L1176) | 시험 없음(본문 미실행) — 조건만 평가: `TestA150ExistingExitRemainsManagedWhenLatchFails`, `TestA150StopBreachUsesSellableFloorWhenLatchFails` |
| B7 | `if at 1187:2` | `if !o.quoteUsable(quote) {` | 원문 참조(편집 전) | return(L1188) | 시험 없음(본문 미실행) — 조건만 평가: `TestA150ExistingExitRemainsManagedWhenLatchFails`, `TestA150StopBreachUsesSellableFloorWhenLatchFails` |
| B8 | `if at 1190:2` | `if !o.requiresFullJudgement(m, snapshot) {` | 원문 참조(편집 전) | return(L1191) | 시험 없음(본문 미실행) — 조건만 평가: `TestA150ExistingExitRemainsManagedWhenLatchFails`, `TestA150StopBreachUsesSellableFloorWhenLatchFails` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `o.ladderFor` | 기계 열거(pre-edit) | 원문 L1130 참조 | AST L1130 |
| `o.alertRefused` | 기계 열거(pre-edit) | 원문 L1132 참조 | AST L1132 |
| `o.checkLadderPolicyStillFits` | 기계 열거(pre-edit) | 원문 L1135 참조 | AST L1135 |
| `o.snapshotContext` | 기계 열거(pre-edit) | 원문 L1139 참조 | AST L1139 |
| `exitpolicy.RungIndex` | 기계 열거(pre-edit) | 원문 L1146 참조 | AST L1146 |
| `exitpolicy.Action` | 기계 열거(pre-edit) | 원문 L1167 참조 | AST L1167 |
| `exitpolicy.EvaluateLadderSnapshot` | 기계 열거(pre-edit) | 원문 L1173 참조 | AST L1173 |
| `o.clearRefused` | 기계 열거(pre-edit) | 원문 L1178 참조 | AST L1178 |
| `snapshot.ChangedFromState` | 기계 열거(pre-edit) | 원문 L1180 참조 | AST L1180 |
| `exitpolicy.Level` | 기계 열거(pre-edit) | 원문 L1181 참조 | AST L1181 |
| `o.quoteUsable` | 기계 열거(pre-edit) | 원문 L1187 참조 | AST L1187 |
| `o.requiresFullJudgement` | 기계 열거(pre-edit) | 원문 L1190 참조 | AST L1190 |
| `o.refreshObservation` | 기계 열거(pre-edit) | 원문 L1191 참조 | AST L1191 |
| `exitpolicy.NewLadderRecoveryPolicy` | 기계 열거(pre-edit) | 원문 L1191 참조 | AST L1191 |
| `o.record` | 기계 열거(pre-edit) | 원문 L1193 참조 | AST L1193 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a218 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: L1174 와 L1180 사이.
- High-risk impact: yes(LADDER 손절 · 익절 판정).
