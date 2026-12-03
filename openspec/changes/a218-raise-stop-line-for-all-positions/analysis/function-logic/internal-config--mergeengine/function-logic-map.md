# Function Logic Map: `mergeEngine`

- Source: `internal/config/engine.go` (355-403)
- Qualified: `mergeEngine`
- Revision: `current` — 편집 후 판(a218 GREEN, HEAD `5f7fc848a` + 작업 트리), `source_sha256` 630defb9b528ed4f…
- AST evidence: `ast.json` — AST branches 8 · returns 2 · calls 5
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.

**역할.** 설정 파일의 engine 블록(raw 포인터)을 기본값 위에 병합: autostart · adoption · exit_policy · notifications · a163/a197 토글 → automation_gate 조기 반환 → 게이트 값.

**a218 편집(반영 — design 근거).** D6: a197 갈래 뒤 · automation_gate 조기 반환 앞에 `raw.ExitTrailingFloor != nil` 갈래 하나(a163 · a197 과 같은 모양).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `raw` | nil 또는 파싱된 engine 블록 | config.json | B1 → 기본값 그대로 |

불변식: 조기 반환 앞의 키는 automation_gate 없는 파일에서도 병합됨.

## Branches and early returns

Exact AST return positions: 357:3, 388:3

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 356:2` | `if raw == nil {` | 원문 참조(편집 후) | return(L357) | taken: `TestA163TheSourceAgeReportToggleDefaultsOff`, `TestA163AnOffToggleLeavesConfigShowByteIdentical` 외 5 |
| B2 | `if at 359:2` | `if raw.Autostart != nil {` | 원문 참조(편집 후) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestA163TheSourceAgeReportToggleDefaultsOff`, `TestA163AnOffToggleLeavesConfigShowByteIdentical` |
| B3 | `if at 363:2` | `if raw.ExitPolicy != nil {` | 원문 참조(편집 후) | — | taken: `TestA218SavingTheCommonExitPolicyKeepsTheToggle` |
| B4 | `if at 376:2` | `if raw.ExitSourceAgeReport != nil {` | 원문 참조(편집 후) | — | taken: `TestA163TheSourceAgeReportToggleDefaultsOff`, `TestA163AnOffToggleLeavesConfigShowByteIdentical` |
| B5 | `if at 380:2` | `if raw.CancelExternalOppositeBuy != nil {` | 원문 참조(편집 후) | — | taken: `TestA197TheExternalBuyToggleDefaultsOff` |
| B6 | `if at 384:2` | `if raw.ExitTrailingFloor != nil {` | 원문 참조(편집 후) | — | taken: `TestA218TheTrailingFloorToggleDefaultsOff`, `TestA218SavingTheCommonExitPolicyKeepsTheToggle` |
| B7 | `if at 387:2` | `if raw.AutomationGate == nil {` | 원문 참조(편집 후) | return(L388) | taken: `TestA163TheSourceAgeReportToggleDefaultsOff`, `TestA163AnOffToggleLeavesConfigShowByteIdentical` 외 7 |
| B8 | `if at 391:2` | `if gate.Enabled != nil {` | 원문 참조(편집 후) | — | taken: `TestA163TheSourceAgeReportToggleDefaultsOff`, `TestA197TheExternalBuyToggleDefaultsOff` 외 2 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `mergeAdoption` | 기계 열거(post-edit) | 원문 L362 참조 | AST L362 |
| `strings.TrimSpace` | 기계 열거(post-edit) | 원문 L364 참조 | AST L364 |
| `next.validate` | 기계 열거(post-edit) | 원문 L365 참조 | AST L365 |
| `cfg.Adoption.floorOnlyIgnoredReason` | 기계 열거(post-edit) | 원문 L369 참조 | AST L369 |
| `mergeNotifications` | 기계 열거(post-edit) | 원문 L374 참조 | AST L374 |

## State mutations and fallbacks

- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문 · 호출 표와 소스의 a218 한글 주석이 정본. 편집 전 판은 git 이력(커밋 dc5a1e737).

## Safety conclusion

- Safe edit boundary: L376 와 L377 사이 if 하나.
- High-risk impact: 간접(토글 값 해석).
