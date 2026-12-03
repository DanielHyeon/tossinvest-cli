# Function Logic Map: `ExitObserver.judgeRatchet`

- Source: `internal/app/engine/exitloop.go` (1098-1155)
- Qualified: `ExitObserver.judgeRatchet`
- Revision: `current` — 편집 후 판(a218 GREEN, HEAD `11c1df0c7` + 작업 트리), `source_sha256` 6524cf8cc25cb0c0…
- AST evidence: `ast.json` — AST branches 7 · returns 7 · calls 22
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.

**역할.** RATCHET 판정: 정책 identity 확인 → snapshotContext → EvaluateRatchetSnapshot → ChangedFromState → requiresFullJudgement 로 refresh / record.

**a218 편집(반영 — design 근거).** D3: judgeLadder 와 같은 갈래 하나(평가 실패 뒤 · clearRefused 앞, 재귀 깊이 1).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `m.state.Baseline` | overlay 뒤 값 | judge | — |

불변식: 평가 실패는 alertRefused 뒤 nil.

## Branches and early returns

Exact AST return positions: 1109:3, 1114:3, 1134:3, 1139:3, 1146:3, 1149:3, 1152:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 1101:2` | `if err != nil \|\| !samePolicyIdentity(m.policyIdentity, activeIdentity) {` | 원문 참조(편집 후) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` |
| B2 | `if at 1102:3` | `if err == nil {` | 원문 참조(편집 후) | return(L1109) | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B3 | `if at 1112:2` | `if err != nil {` | 원문 참조(편집 후) | return(L1114) | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` |
| B4 | `if at 1132:2` | `if err != nil {` | 원문 참조(편집 후) | return(L1134) | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` |
| B5 | `if at 1138:2` | `if o.trailingFloorMustYield(m, snapshot) {` | 원문 참조(편집 후) | return(L1139) | taken: `TestA218RatchetBreakevenStageCommitsWithoutTheFloor`, `TestA218RatchetPartialCrossingMatchesOff` 외 1 |
| B6 | `if at 1145:2` | `if !o.quoteUsable(quote) {` | 원문 참조(편집 후) | return(L1146) | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` |
| B7 | `if at 1148:2` | `if !o.requiresFullJudgement(m, snapshot) {` | 원문 참조(편집 후) | return(L1149) | taken: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASustainedOutageBlocksEntriesAndAlertsOnce` 외 14 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `exitpolicy.RatchetPolicyIdentity` | 기계 열거(post-edit) | 원문 L1100 참조 | AST L1100 |
| `samePolicyIdentity` | 기계 열거(post-edit) | 원문 L1101 참조 | AST L1101 |
| `fmt.Errorf` | 기계 열거(post-edit) | 원문 L1103 참조 | AST L1103 |
| `o.alertRefused` | 기계 열거(post-edit) | 원문 L1108 참조 | AST L1108 |
| `o.snapshotContext` | 기계 열거(post-edit) | 원문 L1111 참조 | AST L1111 |
| `exitpolicy.Level` | 기계 열거(post-edit) | 원문 L1126 참조 | AST L1126 |
| `exitpolicy.Action` | 기계 열거(post-edit) | 원문 L1127 참조 | AST L1127 |
| `exitpolicy.EvaluateRatchetSnapshot` | 기계 열거(post-edit) | 원문 L1131 참조 | AST L1131 |
| `o.trailingFloorMustYield` | 기계 열거(post-edit) | 원문 L1138 참조 | AST L1138 |
| `o.judgeRatchet` | 기계 열거(post-edit) | 원문 L1139 참조 | AST L1139 |
| `m.withoutTrailingFloor` | 기계 열거(post-edit) | 원문 L1139 참조 | AST L1139 |
| `o.clearRefused` | 기계 열거(post-edit) | 원문 L1141 참조 | AST L1141 |
| `snapshot.ChangedFromState` | 기계 열거(post-edit) | 원문 L1143 참조 | AST L1143 |
| `o.quoteUsable` | 기계 열거(post-edit) | 원문 L1145 참조 | AST L1145 |
| `o.requiresFullJudgement` | 기계 열거(post-edit) | 원문 L1148 참조 | AST L1148 |
| `o.refreshObservation` | 기계 열거(post-edit) | 원문 L1149 참조 | AST L1149 |
| `exitpolicy.NewRatchetRecoveryPolicy` | 기계 열거(post-edit) | 원문 L1149 참조 | AST L1149 |
| `o.record` | 기계 열거(post-edit) | 원문 L1152 참조 | AST L1152 |

## State mutations and fallbacks

- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문 · 호출 표와 소스의 a218 한글 주석이 정본. 편집 전 판은 git 이력(커밋 dc5a1e737).

## Safety conclusion

- Safe edit boundary: L1108 와 L1114 사이.
- High-risk impact: yes(RATCHET 손절 · 익절 판정).
