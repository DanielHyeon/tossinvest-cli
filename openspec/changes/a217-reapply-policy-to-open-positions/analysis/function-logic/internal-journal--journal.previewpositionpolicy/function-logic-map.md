# Function Logic Map: `Journal.PreviewPositionPolicy`

- Source: `internal/journal/position_policy.go` (106-120)
- Qualified: `Journal.PreviewPositionPolicy`
- Revision: `current` — 편집 후 판(a217 GREEN, HEAD `14e2308b3` + 작업 트리), `source_sha256` dfd0215bfd458f99…
- AST evidence: `ast.json` — AST branches 3 · returns 4 · calls 4
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.

**역할.** 쓰기 없는 preview: 요청 검증 → 현재 lifecycle State 읽기 → `previewPositionPolicy` 순수 판정.

**a217 편집(반영 — design 근거).** previewPositionPolicy 뒤 REAPPLY 면 `previewReapply`(새 파일)로 exit 행을 읽어 Preview.Reapply 를 붙이는 갈래 하나.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `req` | `Request.Validate` 통과 | 엔진 서비스 | B1 → ErrInvalidRequest |
| lifecycle State | positionPolicyTx 읽기 | `j.PositionPolicy` | B2 → 오류 |

불변식: 쓰기 없음.

## Branches and early returns

Exact AST return positions: 108:3, 112:3, 116:3, 119:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 107:2` | `if err := req.Validate(); err != nil {` | 원문 참조(편집 후) | return(L108) | taken: `TestA217RefusalsWriteNothing` |
| B2 | `if at 111:2` | `if err != nil {` | 원문 참조(편집 후) | return(L112) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestA217ReapplyKeepsProgressAndProtectionWithoutApproval` |
| B3 | `if at 115:2` | `if err != nil \|\| req.Action != positionpolicy.ActionReapply {` | 원문 참조(편집 후) | return(L116) | taken: `TestPositionPolicyOverrideCASAndAuditAreAtomic`, `TestA217RefusalsWriteNothing` 외 1 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `req.Validate` | 기계 열거(post-edit) | 원문 L107 참조 | AST L107 |
| `j.PositionPolicy` | 기계 열거(post-edit) | 원문 L110 참조 | AST L110 |
| `previewPositionPolicy` | 기계 열거(post-edit) | 원문 L114 참조 | AST L114 |
| `j.previewReapply` | 기계 열거(post-edit) | 원문 L119 참조 | AST L119 |

## State mutations and fallbacks

- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문 · 호출 표와 소스의 a217 한글 주석이 정본. 편집 전 판은 git 이력(커밋 43ecf88c3).

## Safety conclusion

- Safe edit boundary: 마지막 반환 앞 REAPPLY 갈래 하나.
- High-risk impact: yes(보호선 preview — 승인 근거).
