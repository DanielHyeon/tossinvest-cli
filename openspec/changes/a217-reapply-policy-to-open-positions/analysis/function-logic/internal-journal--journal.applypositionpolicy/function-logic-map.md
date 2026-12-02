# Function Logic Map: `Journal.ApplyPositionPolicy`

- Source: `internal/journal/position_policy.go` (120-204)
- Qualified: `Journal.ApplyPositionPolicy`
- Revision: `current` — 편집 전 판(Go 소스 = base `dace86eac` 와 같은 바이트), `source_sha256` d50e9063ddde4571…
- AST evidence: `ast.json` — AST branches 20 · returns 16 · calls 27
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** 정책 명령 하나를 한 쓰기 tx 로 적용: 요청 검증 → lifecycle 행 읽기 → generation/version CAS → `previewPositionPolicy` 재평가 → READOPT 면 exit state 재설정 + 새 generation INSERT, 첫 명령이면 INSERT, 아니면 version CAS UPDATE → 감사 INSERT → commit.

**a217 편집 예정(design).** D2: REAPPLY 갈래 하나 추가(새 함수 · 새 파일로 exit state UPDATE + `REAPPLIED` 이벤트를 같은 tx 에서), 기존 갈래 무편집이 목표. D5: 쓰기 tx 안에서 preview 때 본 exit 진행 값과 현재 행 비교(edit-surface §8-2 결정 대기).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `req` | `Request.Validate` 통과 | 콘솔 token → 엔진 서비스 | B1 → ErrInvalidRequest, 쓰기 없음 |
| lifecycle 행 | generation/version 이 요청과 같음 | `positionPolicyTx` | B4 → ErrVersionMismatch |
| exit_states 행 | READOPT 만 다시 씀 | `resetExitStateForReadoptTx` | B8 → 오류, 롤백 |

불변식: lifecycle · exit state · 감사 행은 한 tx(B20 commit 하나). 실패 경로는 전부 `defer tx.Rollback()`. generation 은 READOPT 만 +1.

## Branches and early returns

Exact AST return positions: 122:3, 126:3, 132:3, 135:3, 140:3, 147:4, 169:5, 175:4, 177:3, 180:3, 185:3, 189:3, 195:3, 198:3, 201:3, 203:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 121:2` | `if err := req.Validate(); err != nil {` | 원문 참조(편집 전) | return(L122) | taken: `TestPositionPolicyRejectsFreeActorReasonAndUnknownState` |
| B2 | `if at 125:2` | `if err != nil {` | 원문 참조(편집 전) | return(L126) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation` |
| B3 | `if at 131:2` | `if err != nil {` | 원문 참조(편집 전) | return(L132) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation` |
| B4 | `if at 134:2` | `if current.AdoptionGeneration != req.ExpectedGeneration \|\| current.Version != req.ExpectedVersion {` | 원문 참조(편집 전) | return(L135) | taken: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` 외 1 |
| B5 | `if at 139:2` | `if err != nil {` | 원문 참조(편집 전) | return(L140) | taken: `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation`, `TestPositionPolicyReleaseAndReadoptRequireExternalAdoptionAtJournalBoundary` 외 2 |
| B6 | `if at 144:2` | `if req.Action == positionpolicy.ActionReadopt {` | 원문 참조(편집 전) | — | taken: `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration`, `TestPositionPolicyReadoptResetsExitStateAtFreshT0` 외 3 |
| B7 | `else at 153:9` | `} else if current.Version == 0 {` | 원문 참조(편집 전) | — | taken: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` 외 10 |
| B8 | `if at 145:3` | `if err := resetExitStateForReadoptTx(ctx, tx, req.PositionID, after.AdoptionGeneration,` | 원문 참조(편집 전) | return(L147) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration`, `TestPositionPolicyReadoptResetsExitStateAtFreshT0` |
| B9 | `if at 153:9` | `} else if current.Version == 0 {` | 원문 참조(편집 전) | — | taken: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` 외 10 |
| B10 | `else at 158:9` | `} else {` | 원문 참조(편집 전) | — | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B11 | `if at 165:3` | `if err == nil {` | 원문 참조(편집 전) | — | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B12 | `if at 168:4` | `if err == nil && affected != 1 {` | 원문 참조(편집 전) | return(L169) | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B13 | `if at 173:2` | `if err != nil {` | 원문 참조(편집 전) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` |
| B14 | `if at 174:3` | `if isUniqueViolation(err) {` | 원문 참조(편집 전) | return(L175) | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B15 | `if at 179:2` | `if err := j.runExitWriteHook("position_policy_after_state"); err != nil {` | 원문 참조(편집 전) | return(L180) | taken: `TestPositionPolicyLifecycleAndAuditRollbackTogetherOnInjectedCrashPoint` |
| B16 | `if at 184:2` | `if err != nil {` | 원문 참조(편집 전) | return(L185) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` |
| B17 | `if at 188:2` | `if err != nil {` | 원문 참조(편집 전) | return(L189) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` |
| B18 | `if at 191:2` | `if _, err := tx.ExecContext(ctx, 'INSERT INTO position_policy_events` | 원문 참조(편집 전) | return(L195) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` |
| B19 | `if at 197:2` | `if err := j.runExitWriteHook("position_policy_after_audit"); err != nil {` | 원문 참조(편집 전) | return(L198) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` |
| B20 | `if at 200:2` | `if err := tx.Commit(); err != nil {` | 원문 참조(편집 전) | return(L201) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `req.Validate` | 기계 열거(pre-edit) | 원문 L121 참조 | AST L121 |
| `j.db.BeginTx` | 기계 열거(pre-edit) | 원문 L124 참조 | AST L124 |
| `fmt.Errorf` | 기계 열거(pre-edit) | 원문 L126 참조 | AST L126 |
| `tx.Rollback` | 기계 열거(pre-edit) | 원문 L128 참조 | AST L128 |
| `positionPolicyTx` | 기계 열거(pre-edit) | 원문 L130 참조 | AST L130 |
| `previewPositionPolicy` | 기계 열거(pre-edit) | 원문 L138 참조 | AST L138 |
| `resetExitStateForReadoptTx` | 기계 열거(pre-edit) | 원문 L145 참조 | AST L145 |
| `tx.ExecContext` | 기계 열거(pre-edit) | 원문 L149 참조 | AST L149 |
| `nullableString` | 기계 열거(pre-edit) | 원문 L152 참조 | AST L152 |
| `result.RowsAffected` | 기계 열거(pre-edit) | 원문 L167 참조 | AST L167 |
| `isUniqueViolation` | 기계 열거(pre-edit) | 원문 L174 참조 | AST L174 |
| `j.runExitWriteHook` | 기계 열거(pre-edit) | 원문 L179 참조 | AST L179 |
| `json.Marshal` | 기계 열거(pre-edit) | 원문 L183 참조 | AST L183 |
| `string` | 기계 열거(pre-edit) | 원문 L194 참조 | AST L194 |
| `tx.Commit` | 기계 열거(pre-edit) | 원문 L200 참조 | AST L200 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a217 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: B6 옆 새 REAPPLY 갈래 하나. B7-B14 · 감사 · commit 무편집.
- High-risk impact: yes(원장 · 손절 보호선 경로).
