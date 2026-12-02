# Function Logic Map: `Console.handlePositionPolicyPreview`

- Source: `internal/console/position_policy.go` (361-390)
- Qualified: `Console.handlePositionPolicyPreview`
- Revision: `current` — 편집 전 판(Go 소스 = base `dace86eac` 와 같은 바이트), `source_sha256` 287825beeac9e85d…
- AST evidence: `ast.json` — AST branches 5 · returns 4 · calls 14
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** 선택 token 검증 → 엔진 Preview → capability 확인 → preview 화면(위험 명령이면 3 초 · 체크박스).

**a217 편집 예정(design).** D4 · D7: 하향 REAPPLY 를 위험(danger) 갈래로, REAPPLY preview 정보(현재/새 정책 · 보호선 · rung · 경고) 전달.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `action_token` | 서명된 선택 token | 화면 | B2 → 403 |

불변식: 자유 입력 없음.

## Branches and early returns

Exact AST return positions: 364:3, 369:3, 375:3, 379:3

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 362:2` | `if c.opts.PositionPolicies == nil {` | 원문 참조(편집 전) | return(L364) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyTokenTamperAndCSRFFailBeforeCommander`, `TestPositionPolicyReleaseCarriesEngineCapabilityAndCheckbox` |
| B2 | `if at 367:2` | `if err != nil {` | 원문 참조(편집 전) | return(L369) | taken: `TestPositionPolicyTokenTamperAndCSRFFailBeforeCommander` |
| B3 | `if at 373:2` | `if err != nil {` | 원문 참조(편집 전) | return(L375) | taken: `TestPositionPolicyActiveExitConflictIs409` |
| B4 | `if at 377:2` | `if strings.TrimSpace(preview.Capability) == "" {` | 원문 참조(편집 전) | return(L379) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyReleaseCarriesEngineCapabilityAndCheckbox`, `TestPositionPolicyPreviewExplainsReleaseAndFreshReadoptSemantics` |
| B5 | `if at 383:2` | `if danger {` | 원문 참조(편집 전) | — | taken: `TestPositionPolicyReleaseCarriesEngineCapabilityAndCheckbox`, `TestPositionPolicyPreviewExplainsReleaseAndFreshReadoptSemantics` 외 1 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `c.refuse` | 기계 열거(pre-edit) | 원문 L363 참조 | AST L363 |
| `c.verifyPositionPolicyToken` | 기계 열거(pre-edit) | 원문 L366 참조 | AST L366 |
| `r.PostFormValue` | 기계 열거(pre-edit) | 원문 L366 참조 | AST L366 |
| `err.Error` | 기계 열거(pre-edit) | 원문 L368 참조 | AST L368 |
| `payload.request` | 기계 열거(pre-edit) | 원문 L371 참조 | AST L371 |
| `c.now` | 기계 열거(pre-edit) | 원문 L371 참조 | AST L371 |
| `c.opts.PositionPolicies.Preview` | 기계 열거(pre-edit) | 원문 L372 참조 | AST L372 |
| `r.Context` | 기계 열거(pre-edit) | 원문 L372 참조 | AST L372 |
| `c.writePositionPolicyError` | 기계 열거(pre-edit) | 원문 L374 참조 | AST L374 |
| `strings.TrimSpace` | 기계 열거(pre-edit) | 원문 L377 참조 | AST L377 |
| `c.render` | 기계 열거(pre-edit) | 원문 L386 참조 | AST L386 |
| `c.chromeOnRequest` | 기계 열거(pre-edit) | 원문 L387 참조 | AST L387 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a217 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: danger 식(L381) · page 필드.
- High-risk impact: 간접.
