# Function Logic Map: `ExitObserver.judgeRatchet`

- Source: `internal/app/engine/exitloop.go` (1074-1126)
- Qualified: `ExitObserver.judgeRatchet`
- Revision: `current` — 편집 전 판(Go 소스 = base `bad2ba5f5` 와 같은 바이트), `source_sha256` e130c6d92e115669…
- AST evidence: `ast.json` — AST branches 6 · returns 6 · calls 19
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** RATCHET 판정: 정책 identity 확인 → snapshotContext → EvaluateRatchetSnapshot → ChangedFromState → requiresFullJudgement 로 refresh / record.

**a218 편집 예정(design · edit-surface).** D3: 평가(L1107) · B4(L1108) 뒤 · ChangedFromState(L1114) 앞에서 judgeLadder 와 같은 (a) · (b) 판정과 되돌림 · 재평가.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `m.state.Baseline` | overlay 뒤 값 | judge | — |

불변식: 평가 실패는 alertRefused 뒤 nil.

## Branches and early returns

Exact AST return positions: 1085:3, 1090:3, 1110:3, 1117:3, 1120:3, 1123:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 1077:2` | `if err != nil \|\| !samePolicyIdentity(m.policyIdentity, activeIdentity) {` | 원문 참조(편집 전) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` |
| B2 | `if at 1078:3` | `if err == nil {` | 원문 참조(편집 전) | return(L1085) | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B3 | `if at 1088:2` | `if err != nil {` | 원문 참조(편집 전) | return(L1090) | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` |
| B4 | `if at 1108:2` | `if err != nil {` | 원문 참조(편집 전) | return(L1110) | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` |
| B5 | `if at 1116:2` | `if !o.quoteUsable(quote) {` | 원문 참조(편집 전) | return(L1117) | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` |
| B6 | `if at 1119:2` | `if !o.requiresFullJudgement(m, snapshot) {` | 원문 참조(편집 전) | return(L1120) | taken: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASustainedOutageBlocksEntriesAndAlertsOnce` 외 9 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `exitpolicy.RatchetPolicyIdentity` | 기계 열거(pre-edit) | 원문 L1076 참조 | AST L1076 |
| `samePolicyIdentity` | 기계 열거(pre-edit) | 원문 L1077 참조 | AST L1077 |
| `fmt.Errorf` | 기계 열거(pre-edit) | 원문 L1079 참조 | AST L1079 |
| `o.alertRefused` | 기계 열거(pre-edit) | 원문 L1084 참조 | AST L1084 |
| `o.snapshotContext` | 기계 열거(pre-edit) | 원문 L1087 참조 | AST L1087 |
| `exitpolicy.Level` | 기계 열거(pre-edit) | 원문 L1102 참조 | AST L1102 |
| `exitpolicy.Action` | 기계 열거(pre-edit) | 원문 L1103 참조 | AST L1103 |
| `exitpolicy.EvaluateRatchetSnapshot` | 기계 열거(pre-edit) | 원문 L1107 참조 | AST L1107 |
| `o.clearRefused` | 기계 열거(pre-edit) | 원문 L1112 참조 | AST L1112 |
| `snapshot.ChangedFromState` | 기계 열거(pre-edit) | 원문 L1114 참조 | AST L1114 |
| `o.quoteUsable` | 기계 열거(pre-edit) | 원문 L1116 참조 | AST L1116 |
| `o.requiresFullJudgement` | 기계 열거(pre-edit) | 원문 L1119 참조 | AST L1119 |
| `o.refreshObservation` | 기계 열거(pre-edit) | 원문 L1120 참조 | AST L1120 |
| `exitpolicy.NewRatchetRecoveryPolicy` | 기계 열거(pre-edit) | 원문 L1120 참조 | AST L1120 |
| `o.record` | 기계 열거(pre-edit) | 원문 L1123 참조 | AST L1123 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a218 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: L1108 와 L1114 사이.
- High-risk impact: yes(RATCHET 손절 · 익절 판정).
