# Function Logic Map: `Journal.ApplyPositionPolicy`

- Source: `internal/journal/position_policy.go` (125-213)
- Qualified: `Journal.ApplyPositionPolicy`
- Revision: `current` — 편집 후 판(a217 GREEN, HEAD `2608df408` + 작업 트리), `source_sha256` dfd0215bfd458f99…
- AST evidence: `ast.json` — AST branches 21 · returns 17 · calls 28
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.

**역할.** 정책 명령 하나를 한 쓰기 tx 로 적용: 요청 검증 → lifecycle 행 읽기 → generation/version CAS → `previewPositionPolicy` 재평가 → READOPT 면 exit state 재설정 + 새 generation INSERT, 첫 명령이면 INSERT, 아니면 version CAS UPDATE → 감사 INSERT → commit.

**a217 편집(반영 — design 근거).** lifecycle 쓰기 · `position_policy_after_state` hook 뒤 `if req.Action == ActionReapply` 조기 반환 한 갈래 → `finishReapplyTx`(새 파일 a217_reapply.go: exit 행 재확인 · 기대값 비교 · 계획 · exit UPDATE · REAPPLIED · 동반 감사 · commit). 기존 갈래 무편집.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `req` | `Request.Validate` 통과 | 콘솔 token → 엔진 서비스 | B1 → ErrInvalidRequest, 쓰기 없음 |
| lifecycle 행 | generation/version 이 요청과 같음 | `positionPolicyTx` | B4 → ErrVersionMismatch |
| exit_states 행 | READOPT 만 다시 씀 | `resetExitStateForReadoptTx` | B8 → 오류, 롤백 |

불변식: lifecycle · exit state · 감사 행은 한 tx(B20 commit 하나). 실패 경로는 전부 `defer tx.Rollback()`. generation 은 READOPT 만 +1.

## Branches and early returns

Exact AST return positions: 127:3, 131:3, 137:3, 140:3, 145:3, 152:4, 174:5, 180:4, 182:3, 185:3, 189:3, 194:3, 198:3, 204:3, 207:3, 210:3, 212:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 126:2` | `if err := req.Validate(); err != nil {` | 원문 참조(편집 후) | return(L127) | taken: `TestPositionPolicyRejectsFreeActorReasonAndUnknownState`, `TestA217RefusalsWriteNothing` |
| B2 | `if at 130:2` | `if err != nil {` | 원문 참조(편집 후) | return(L131) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation` |
| B3 | `if at 136:2` | `if err != nil {` | 원문 참조(편집 후) | return(L137) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation` |
| B4 | `if at 139:2` | `if current.AdoptionGeneration != req.ExpectedGeneration \|\| current.Version != req.ExpectedVersion {` | 원문 참조(편집 후) | return(L140) | taken: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` 외 1 |
| B5 | `if at 144:2` | `if err != nil {` | 원문 참조(편집 후) | return(L145) | taken: `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation`, `TestPositionPolicyReleaseAndReadoptRequireExternalAdoptionAtJournalBoundary` 외 3 |
| B6 | `if at 149:2` | `if req.Action == positionpolicy.ActionReadopt {` | 원문 참조(편집 후) | — | taken: `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration`, `TestPositionPolicyReadoptResetsExitStateAtFreshT0` 외 3 |
| B7 | `else at 158:9` | `} else if current.Version == 0 {` | 원문 참조(편집 후) | — | taken: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` 외 26 |
| B8 | `if at 150:3` | `if err := resetExitStateForReadoptTx(ctx, tx, req.PositionID, after.AdoptionGeneration,` | 원문 참조(편집 후) | return(L152) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration`, `TestPositionPolicyReadoptResetsExitStateAtFreshT0` |
| B9 | `if at 158:9` | `} else if current.Version == 0 {` | 원문 참조(편집 후) | — | taken: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` 외 26 |
| B10 | `else at 163:9` | `} else {` | 원문 참조(편집 후) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestA217LateJudgementFromBeforeTheReapplyIsRefused`, `TestA217HybridToTheFloorOnlyCopyKeepsRungAndProtection` |
| B11 | `if at 170:3` | `if err == nil {` | 원문 참조(편집 후) | — | taken: `TestA217LateJudgementFromBeforeTheReapplyIsRefused`, `TestA217HybridToTheFloorOnlyCopyKeepsRungAndProtection` |
| B12 | `if at 173:4` | `if err == nil && affected != 1 {` | 원문 참조(편집 후) | return(L174) | 시험 없음(본문 미실행) — 조건만 평가: `TestA217LateJudgementFromBeforeTheReapplyIsRefused`, `TestA217HybridToTheFloorOnlyCopyKeepsRungAndProtection` |
| B13 | `if at 178:2` | `if err != nil {` | 원문 참조(편집 후) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` |
| B14 | `if at 179:3` | `if isUniqueViolation(err) {` | 원문 참조(편집 후) | return(L180) | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B15 | `if at 184:2` | `if err := j.runExitWriteHook("position_policy_after_state"); err != nil {` | 원문 참조(편집 후) | return(L185) | taken: `TestPositionPolicyLifecycleAndAuditRollbackTogetherOnInjectedCrashPoint`, `TestA217ReapplyRollsBackTogetherAtEveryInjectedCrashPoint` |
| B16 | `if at 187:2` | `if req.Action == positionpolicy.ActionReapply {` | 원문 참조(편집 후) | return(L189) | taken: `TestA217ReapplyKeepsProgressAndProtectionWithoutApproval`, `TestA217ApprovedLoweringWritesTheNewProtectionAndAuditsIt` 외 13 |
| B17 | `if at 193:2` | `if err != nil {` | 원문 참조(편집 후) | return(L194) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` |
| B18 | `if at 197:2` | `if err != nil {` | 원문 참조(편집 후) | return(L198) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` |
| B19 | `if at 200:2` | `if _, err := tx.ExecContext(ctx, 'INSERT INTO position_policy_events` | 원문 참조(편집 후) | return(L204) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` |
| B20 | `if at 206:2` | `if err := j.runExitWriteHook("position_policy_after_audit"); err != nil {` | 원문 참조(편집 후) | return(L207) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` |
| B21 | `if at 209:2` | `if err := tx.Commit(); err != nil {` | 원문 참조(편집 후) | return(L210) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestPositionPolicyReleaseAndReadoptCreateFreshGeneration` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `req.Validate` | 기계 열거(post-edit) | 원문 L126 참조 | AST L126 |
| `j.db.BeginTx` | 기계 열거(post-edit) | 원문 L129 참조 | AST L129 |
| `fmt.Errorf` | 기계 열거(post-edit) | 원문 L131 참조 | AST L131 |
| `tx.Rollback` | 기계 열거(post-edit) | 원문 L133 참조 | AST L133 |
| `positionPolicyTx` | 기계 열거(post-edit) | 원문 L135 참조 | AST L135 |
| `previewPositionPolicy` | 기계 열거(post-edit) | 원문 L143 참조 | AST L143 |
| `resetExitStateForReadoptTx` | 기계 열거(post-edit) | 원문 L150 참조 | AST L150 |
| `tx.ExecContext` | 기계 열거(post-edit) | 원문 L154 참조 | AST L154 |
| `nullableString` | 기계 열거(post-edit) | 원문 L157 참조 | AST L157 |
| `result.RowsAffected` | 기계 열거(post-edit) | 원문 L172 참조 | AST L172 |
| `isUniqueViolation` | 기계 열거(post-edit) | 원문 L179 참조 | AST L179 |
| `j.runExitWriteHook` | 기계 열거(post-edit) | 원문 L184 참조 | AST L184 |
| `j.finishReapplyTx` | 기계 열거(post-edit) | 원문 L189 참조 | AST L189 |
| `json.Marshal` | 기계 열거(post-edit) | 원문 L192 참조 | AST L192 |
| `string` | 기계 열거(post-edit) | 원문 L203 참조 | AST L203 |
| `tx.Commit` | 기계 열거(post-edit) | 원문 L209 참조 | AST L209 |

## State mutations and fallbacks

- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문 · 호출 표와 소스의 a217 한글 주석이 정본. 편집 전 판은 git 이력(커밋 43ecf88c3).

## Safety conclusion

- Safe edit boundary: B6 옆 새 REAPPLY 갈래 하나. B7-B14 · 감사 · commit 무편집.
- High-risk impact: yes(원장 · 손절 보호선 경로).
