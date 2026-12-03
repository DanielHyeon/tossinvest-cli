# Function Logic Map: `ExitObserver.judgeRatchet`

- Source: `internal/app/engine/exitloop.go` (1093-1150)
- Qualified: `ExitObserver.judgeRatchet`
- Revision: `current` — 편집 후 판(a218 GREEN, HEAD `5f7fc848a` + 작업 트리), `source_sha256` b3a010efb14a844d…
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

Exact AST return positions: 1104:3, 1109:3, 1129:3, 1134:3, 1141:3, 1144:3, 1147:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 1096:2` | `if err != nil \|\| !samePolicyIdentity(m.policyIdentity, activeIdentity) {` | 원문 참조(편집 후) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` |
| B2 | `if at 1097:3` | `if err == nil {` | 원문 참조(편집 후) | return(L1104) | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B3 | `if at 1107:2` | `if err != nil {` | 원문 참조(편집 후) | return(L1109) | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` |
| B4 | `if at 1127:2` | `if err != nil {` | 원문 참조(편집 후) | return(L1129) | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` |
| B5 | `if at 1133:2` | `if o.trailingFloorMustYield(m, snapshot) {` | 원문 참조(편집 후) | return(L1134) | taken: `TestA218RatchetBreakevenStageCommitsWithoutTheFloor`, `TestA218RatchetPartialCrossingMatchesOff` 외 1 |
| B6 | `if at 1140:2` | `if !o.quoteUsable(quote) {` | 원문 참조(편집 후) | return(L1141) | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` |
| B7 | `if at 1143:2` | `if !o.requiresFullJudgement(m, snapshot) {` | 원문 참조(편집 후) | return(L1144) | taken: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASustainedOutageBlocksEntriesAndAlertsOnce` 외 14 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `exitpolicy.RatchetPolicyIdentity` | 기계 열거(post-edit) | 원문 L1095 참조 | AST L1095 |
| `samePolicyIdentity` | 기계 열거(post-edit) | 원문 L1096 참조 | AST L1096 |
| `fmt.Errorf` | 기계 열거(post-edit) | 원문 L1098 참조 | AST L1098 |
| `o.alertRefused` | 기계 열거(post-edit) | 원문 L1103 참조 | AST L1103 |
| `o.snapshotContext` | 기계 열거(post-edit) | 원문 L1106 참조 | AST L1106 |
| `exitpolicy.Level` | 기계 열거(post-edit) | 원문 L1121 참조 | AST L1121 |
| `exitpolicy.Action` | 기계 열거(post-edit) | 원문 L1122 참조 | AST L1122 |
| `exitpolicy.EvaluateRatchetSnapshot` | 기계 열거(post-edit) | 원문 L1126 참조 | AST L1126 |
| `o.trailingFloorMustYield` | 기계 열거(post-edit) | 원문 L1133 참조 | AST L1133 |
| `o.judgeRatchet` | 기계 열거(post-edit) | 원문 L1134 참조 | AST L1134 |
| `m.withoutTrailingFloor` | 기계 열거(post-edit) | 원문 L1134 참조 | AST L1134 |
| `o.clearRefused` | 기계 열거(post-edit) | 원문 L1136 참조 | AST L1136 |
| `snapshot.ChangedFromState` | 기계 열거(post-edit) | 원문 L1138 참조 | AST L1138 |
| `o.quoteUsable` | 기계 열거(post-edit) | 원문 L1140 참조 | AST L1140 |
| `o.requiresFullJudgement` | 기계 열거(post-edit) | 원문 L1143 참조 | AST L1143 |
| `o.refreshObservation` | 기계 열거(post-edit) | 원문 L1144 참조 | AST L1144 |
| `exitpolicy.NewRatchetRecoveryPolicy` | 기계 열거(post-edit) | 원문 L1144 참조 | AST L1144 |
| `o.record` | 기계 열거(post-edit) | 원문 L1147 참조 | AST L1147 |

## State mutations and fallbacks

- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문 · 호출 표와 소스의 a218 한글 주석이 정본. 편집 전 판은 git 이력(커밋 dc5a1e737).

## Safety conclusion

- Safe edit boundary: L1108 와 L1114 사이.
- High-risk impact: yes(RATCHET 손절 · 익절 판정).
