# Function Logic Map: `ExitObserver.judgeRatchet`

- Source: `internal/app/engine/exitloop.go` (1102-1159)
- Qualified: `ExitObserver.judgeRatchet`
- Revision: `current` — 편집 후 판(a218 GREEN, HEAD `7a5fc9add` + 작업 트리), `source_sha256` 98101ac0c7c18488…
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

Exact AST return positions: 1113:3, 1118:3, 1138:3, 1143:3, 1150:3, 1153:3, 1156:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 1105:2` | `if err != nil \|\| !samePolicyIdentity(m.policyIdentity, activeIdentity) {` | 원문 참조(편집 후) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` |
| B2 | `if at 1106:3` | `if err == nil {` | 원문 참조(편집 후) | return(L1113) | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B3 | `if at 1116:2` | `if err != nil {` | 원문 참조(편집 후) | return(L1118) | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` |
| B4 | `if at 1136:2` | `if err != nil {` | 원문 참조(편집 후) | return(L1138) | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` |
| B5 | `if at 1142:2` | `if o.trailingFloorMustYield(m, snapshot) {` | 원문 참조(편집 후) | return(L1143) | taken: `TestA218RatchetBreakevenStageCommitsWithoutTheFloor`, `TestA218RatchetPartialCrossingMatchesOff` 외 1 |
| B6 | `if at 1149:2` | `if !o.quoteUsable(quote) {` | 원문 참조(편집 후) | return(L1150) | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` |
| B7 | `if at 1152:2` | `if !o.requiresFullJudgement(m, snapshot) {` | 원문 참조(편집 후) | return(L1153) | taken: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASustainedOutageBlocksEntriesAndAlertsOnce` 외 14 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `exitpolicy.RatchetPolicyIdentity` | 기계 열거(post-edit) | 원문 L1104 참조 | AST L1104 |
| `samePolicyIdentity` | 기계 열거(post-edit) | 원문 L1105 참조 | AST L1105 |
| `fmt.Errorf` | 기계 열거(post-edit) | 원문 L1107 참조 | AST L1107 |
| `o.alertRefused` | 기계 열거(post-edit) | 원문 L1112 참조 | AST L1112 |
| `o.snapshotContext` | 기계 열거(post-edit) | 원문 L1115 참조 | AST L1115 |
| `exitpolicy.Level` | 기계 열거(post-edit) | 원문 L1130 참조 | AST L1130 |
| `exitpolicy.Action` | 기계 열거(post-edit) | 원문 L1131 참조 | AST L1131 |
| `exitpolicy.EvaluateRatchetSnapshot` | 기계 열거(post-edit) | 원문 L1135 참조 | AST L1135 |
| `o.trailingFloorMustYield` | 기계 열거(post-edit) | 원문 L1142 참조 | AST L1142 |
| `o.judgeRatchet` | 기계 열거(post-edit) | 원문 L1143 참조 | AST L1143 |
| `m.withoutTrailingFloor` | 기계 열거(post-edit) | 원문 L1143 참조 | AST L1143 |
| `o.clearRefused` | 기계 열거(post-edit) | 원문 L1145 참조 | AST L1145 |
| `snapshot.ChangedFromState` | 기계 열거(post-edit) | 원문 L1147 참조 | AST L1147 |
| `o.quoteUsable` | 기계 열거(post-edit) | 원문 L1149 참조 | AST L1149 |
| `o.requiresFullJudgement` | 기계 열거(post-edit) | 원문 L1152 참조 | AST L1152 |
| `o.refreshObservation` | 기계 열거(post-edit) | 원문 L1153 참조 | AST L1153 |
| `exitpolicy.NewRatchetRecoveryPolicy` | 기계 열거(post-edit) | 원문 L1153 참조 | AST L1153 |
| `o.record` | 기계 열거(post-edit) | 원문 L1156 참조 | AST L1156 |

## State mutations and fallbacks

- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문 · 호출 표와 소스의 a218 한글 주석이 정본. 편집 전 판은 git 이력(커밋 dc5a1e737).

## Safety conclusion

- Safe edit boundary: L1108 와 L1114 사이.
- High-risk impact: yes(RATCHET 손절 · 익절 판정).
