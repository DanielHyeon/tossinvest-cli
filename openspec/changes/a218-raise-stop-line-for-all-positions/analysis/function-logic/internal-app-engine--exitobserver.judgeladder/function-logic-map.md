# Function Logic Map: `ExitObserver.judgeLadder`

- Source: `internal/app/engine/exitloop.go` (1157-1228)
- Qualified: `ExitObserver.judgeLadder`
- Revision: `current` — 편집 후 판(a218 GREEN, HEAD `11c1df0c7` + 작업 트리), `source_sha256` 6524cf8cc25cb0c0…
- AST evidence: `ast.json` — AST branches 9 · returns 8 · calls 22
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.

**역할.** LADDER 판정: ladderFor → checkLadderPolicyStillFits → snapshotContext → EvaluateLadderSnapshot → ChangedFromState → requiresFullJudgement 로 refresh / record.

**a218 편집(반영 — design 근거).** D3: 평가 실패 갈래 뒤 · clearRefused 앞에 `if o.trailingFloorMustYield(m, snapshot) { return o.judgeLadder(ctx, m.withoutTrailingFloor(), …) }` — 하한을 넣은 평가에 (a) 실행 가능한 발의 또는 (b) SelectRecoverySnapshot(저장 line, 평가) 거부면 a218 이 바꾼 것만 되돌린 m 으로 처음부터 다시 판정(평가 입력 · 복구 정책을 새로 만듦, 되돌린 m 은 a218 표지가 없어 재귀 깊이 1).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `m.state.Baseline` | overlay 뒤 값 | judge | — |

불변식: 평가 실패는 alertRefused 뒤 nil(다음 주기 재시도).

## Branches and early returns

Exact AST return positions: 1162:3, 1166:3, 1171:3, 1205:3, 1209:3, 1221:3, 1224:3, 1226:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 1160:2` | `if err != nil {` | 원문 참조(편집 후) | return(L1162) | 시험 없음(본문 미실행) — 조건만 평가: `TestARungTableSwappedUnderALivePositionIsRefused`, `TestARungTableShorterThanTheStoredIndexIsRefused` |
| B2 | `if at 1164:2` | `if err := o.checkLadderPolicyStillFits(m, ladder); err != nil {` | 원문 참조(편집 후) | return(L1166) | taken: `TestARungTableSwappedUnderALivePositionIsRefused`, `TestARungTableShorterThanTheStoredIndexIsRefused` 외 1 |
| B3 | `if at 1169:2` | `if err != nil {` | 원문 참조(편집 후) | return(L1171) | 시험 없음(본문 미실행) — 조건만 평가: `TestA150ExistingExitRemainsManagedWhenLatchFails`, `TestA150StopBreachUsesSellableFloorWhenLatchFails` |
| B4 | `if at 1174:2` | `if m.state.PendingLevel != "" {` | 원문 참조(편집 후) | — | taken: `TestA150RaisedFloorPersistsAcrossRestartAndPendingSell`, `TestA150FloorReconciliationPreservesExistingPendingSell` 외 3 |
| B5 | `if at 1175:3` | `if idx, err := exitpolicy.RungIndex(m.state.PendingLevel); err == nil {` | 원문 참조(편집 후) | — | taken: `TestA150FloorReconciliationPreservesExistingPendingSell`, `TestA218BreachedStoredStopClearsThePendingProposalInTheSameCycle` 외 2 |
| B6 | `if at 1203:2` | `if err != nil {` | 원문 참조(편집 후) | return(L1205) | 시험 없음(본문 미실행) — 조건만 평가: `TestA150ExistingExitRemainsManagedWhenLatchFails`, `TestA150StopBreachUsesSellableFloorWhenLatchFails` |
| B7 | `if at 1208:2` | `if o.trailingFloorMustYield(m, snapshot) {` | 원문 참조(편집 후) | return(L1209) | taken: `TestA218FitCheckComparesThePreFloorValue`, `TestA218RevertKeepsTheAdmittedFloorAndItsFence` 외 2 |
| B8 | `if at 1220:2` | `if !o.quoteUsable(quote) {` | 원문 참조(편집 후) | return(L1221) | 시험 없음(본문 미실행) — 조건만 평가: `TestA150ExistingExitRemainsManagedWhenLatchFails`, `TestA150StopBreachUsesSellableFloorWhenLatchFails` |
| B9 | `if at 1223:2` | `if !o.requiresFullJudgement(m, snapshot) {` | 원문 참조(편집 후) | return(L1224) | 시험 없음(본문 미실행) — 조건만 평가: `TestA150ExistingExitRemainsManagedWhenLatchFails`, `TestA150StopBreachUsesSellableFloorWhenLatchFails` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `o.ladderFor` | 기계 열거(post-edit) | 원문 L1159 참조 | AST L1159 |
| `o.alertRefused` | 기계 열거(post-edit) | 원문 L1161 참조 | AST L1161 |
| `o.checkLadderPolicyStillFits` | 기계 열거(post-edit) | 원문 L1164 참조 | AST L1164 |
| `o.snapshotContext` | 기계 열거(post-edit) | 원문 L1168 참조 | AST L1168 |
| `exitpolicy.RungIndex` | 기계 열거(post-edit) | 원문 L1175 참조 | AST L1175 |
| `exitpolicy.Action` | 기계 열거(post-edit) | 원문 L1196 참조 | AST L1196 |
| `exitpolicy.EvaluateLadderSnapshot` | 기계 열거(post-edit) | 원문 L1202 참조 | AST L1202 |
| `o.trailingFloorMustYield` | 기계 열거(post-edit) | 원문 L1208 참조 | AST L1208 |
| `o.judgeLadder` | 기계 열거(post-edit) | 원문 L1209 참조 | AST L1209 |
| `m.withoutTrailingFloor` | 기계 열거(post-edit) | 원문 L1209 참조 | AST L1209 |
| `o.clearRefused` | 기계 열거(post-edit) | 원문 L1211 참조 | AST L1211 |
| `snapshot.ChangedFromState` | 기계 열거(post-edit) | 원문 L1213 참조 | AST L1213 |
| `exitpolicy.Level` | 기계 열거(post-edit) | 원문 L1214 참조 | AST L1214 |
| `o.quoteUsable` | 기계 열거(post-edit) | 원문 L1220 참조 | AST L1220 |
| `o.requiresFullJudgement` | 기계 열거(post-edit) | 원문 L1223 참조 | AST L1223 |
| `o.refreshObservation` | 기계 열거(post-edit) | 원문 L1224 참조 | AST L1224 |
| `exitpolicy.NewLadderRecoveryPolicy` | 기계 열거(post-edit) | 원문 L1224 참조 | AST L1224 |
| `o.record` | 기계 열거(post-edit) | 원문 L1226 참조 | AST L1226 |

## State mutations and fallbacks

- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문 · 호출 표와 소스의 a218 한글 주석이 정본. 편집 전 판은 git 이력(커밋 dc5a1e737).

## Safety conclusion

- Safe edit boundary: L1174 와 L1180 사이.
- High-risk impact: yes(LADDER 손절 · 익절 판정).
