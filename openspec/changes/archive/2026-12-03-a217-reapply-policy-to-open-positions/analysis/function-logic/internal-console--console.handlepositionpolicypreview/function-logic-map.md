# Function Logic Map: `Console.handlePositionPolicyPreview`

- Source: `internal/console/position_policy.go` (365-399)
- Qualified: `Console.handlePositionPolicyPreview`
- Revision: `current` — 편집 후 판(a217 GREEN, HEAD `2608df408` + 작업 트리), `source_sha256` 82c80ccf5268af02…
- AST evidence: `ast.json` — AST branches 6 · returns 4 · calls 16
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.

**역할.** 선택 token 검증 → 엔진 Preview → capability 확인 → preview 화면(위험 명령이면 3 초 · 체크박스).

**a217 편집(반영 — design 근거).** page 를 변수로 만들고 REAPPLY 면 `c.withReapplyLowerChoice`(새 파일)로 하향 capability 를 별도 preview 로 받아 붙임.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `action_token` | 서명된 선택 token | 화면 | B2 → 403 |

불변식: 자유 입력 없음.

## Branches and early returns

Exact AST return positions: 368:3, 373:3, 379:3, 383:3

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 366:2` | `if c.opts.PositionPolicies == nil {` | 원문 참조(편집 후) | return(L368) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyTokenTamperAndCSRFFailBeforeCommander`, `TestPositionPolicyReleaseCarriesEngineCapabilityAndCheckbox` |
| B2 | `if at 371:2` | `if err != nil {` | 원문 참조(편집 후) | return(L373) | taken: `TestPositionPolicyTokenTamperAndCSRFFailBeforeCommander` |
| B3 | `if at 377:2` | `if err != nil {` | 원문 참조(편집 후) | return(L379) | taken: `TestPositionPolicyActiveExitConflictIs409` |
| B4 | `if at 381:2` | `if strings.TrimSpace(preview.Capability) == "" {` | 원문 참조(편집 후) | return(L383) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReleaseCarriesEngineCapabilityAndCheckbox`, `TestPositionPolicyPreviewExplainsReleaseAndFreshReadoptSemantics` |
| B5 | `if at 387:2` | `if danger {` | 원문 참조(편집 후) | — | taken: `TestPositionPolicyReleaseCarriesEngineCapabilityAndCheckbox`, `TestPositionPolicyPreviewExplainsReleaseAndFreshReadoptSemantics` 외 1 |
| B6 | `if at 394:2` | `if payload.Action == positionpolicy.ActionReapply {` | 원문 참조(편집 후) | — | taken: `TestPositionPolicyStaleReturns412AndNeverRetries`, `TestPositionPolicyBrowserCarriesOnlyOpaqueEngineCapabilityAtApply` 외 2 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `c.refuse` | 기계 열거(post-edit) | 원문 L367 참조 | AST L367 |
| `c.verifyPositionPolicyToken` | 기계 열거(post-edit) | 원문 L370 참조 | AST L370 |
| `r.PostFormValue` | 기계 열거(post-edit) | 원문 L370 참조 | AST L370 |
| `err.Error` | 기계 열거(post-edit) | 원문 L372 참조 | AST L372 |
| `payload.request` | 기계 열거(post-edit) | 원문 L375 참조 | AST L375 |
| `c.now` | 기계 열거(post-edit) | 원문 L375 참조 | AST L375 |
| `c.opts.PositionPolicies.Preview` | 기계 열거(post-edit) | 원문 L376 참조 | AST L376 |
| `r.Context` | 기계 열거(post-edit) | 원문 L376 참조 | AST L376 |
| `c.writePositionPolicyError` | 기계 열거(post-edit) | 원문 L378 참조 | AST L378 |
| `strings.TrimSpace` | 기계 열거(post-edit) | 원문 L381 참조 | AST L381 |
| `c.chromeOnRequest` | 기계 열거(post-edit) | 원문 L391 참조 | AST L391 |
| `c.withReapplyLowerChoice` | 기계 열거(post-edit) | 원문 L396 참조 | AST L396 |
| `c.render` | 기계 열거(post-edit) | 원문 L398 참조 | AST L398 |

## State mutations and fallbacks

- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문 · 호출 표와 소스의 a217 한글 주석이 정본. 편집 전 판은 git 이력(커밋 43ecf88c3).

## Safety conclusion

- Safe edit boundary: danger 식(L381) · page 필드.
- High-risk impact: 간접.
