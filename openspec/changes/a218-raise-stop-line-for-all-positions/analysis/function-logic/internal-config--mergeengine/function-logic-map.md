# Function Logic Map: `mergeEngine`

- Source: `internal/config/engine.go` (349-393)
- Qualified: `mergeEngine`
- Revision: `current` — 편집 전 판(Go 소스 = base `bad2ba5f5` 와 같은 바이트), `source_sha256` 7e9f4deaa6592e5a…
- AST evidence: `ast.json` — AST branches 7 · returns 2 · calls 5
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** 설정 파일의 engine 블록(raw 포인터)을 기본값 위에 병합: autostart · adoption · exit_policy · notifications · a163/a197 토글 → automation_gate 조기 반환 → 게이트 값.

**a218 편집 예정(design · edit-surface).** D6: a197 토글 병합(L374-376) 뒤 · automation_gate 조기 반환(L377) 앞에 `raw.ExitTrailingFloor != nil` 갈래 하나(a163 · a197 과 같은 모양).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `raw` | nil 또는 파싱된 engine 블록 | config.json | B1 → 기본값 그대로 |

불변식: 조기 반환 앞의 키는 automation_gate 없는 파일에서도 병합됨.

## Branches and early returns

Exact AST return positions: 351:3, 378:3

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 350:2` | `if raw == nil {` | 원문 참조(편집 전) | return(L351) | taken: `TestA163TheSourceAgeReportToggleDefaultsOff`, `TestA163AnOffToggleLeavesConfigShowByteIdentical` 외 3 |
| B2 | `if at 353:2` | `if raw.Autostart != nil {` | 원문 참조(편집 전) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestA163TheSourceAgeReportToggleDefaultsOff`, `TestA163AnOffToggleLeavesConfigShowByteIdentical` |
| B3 | `if at 357:2` | `if raw.ExitPolicy != nil {` | 원문 참조(편집 전) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestA163TheSourceAgeReportToggleDefaultsOff`, `TestA163AnOffToggleLeavesConfigShowByteIdentical` |
| B4 | `if at 370:2` | `if raw.ExitSourceAgeReport != nil {` | 원문 참조(편집 전) | — | taken: `TestA163TheSourceAgeReportToggleDefaultsOff`, `TestA163AnOffToggleLeavesConfigShowByteIdentical` |
| B5 | `if at 374:2` | `if raw.CancelExternalOppositeBuy != nil {` | 원문 참조(편집 전) | — | taken: `TestA197TheExternalBuyToggleDefaultsOff` |
| B6 | `if at 377:2` | `if raw.AutomationGate == nil {` | 원문 참조(편집 전) | return(L378) | taken: `TestA163TheSourceAgeReportToggleDefaultsOff`, `TestA163AnOffToggleLeavesConfigShowByteIdentical` 외 6 |
| B7 | `if at 381:2` | `if gate.Enabled != nil {` | 원문 참조(편집 전) | — | taken: `TestA163TheSourceAgeReportToggleDefaultsOff`, `TestA197TheExternalBuyToggleDefaultsOff` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `mergeAdoption` | 기계 열거(pre-edit) | 원문 L356 참조 | AST L356 |
| `strings.TrimSpace` | 기계 열거(pre-edit) | 원문 L358 참조 | AST L358 |
| `next.validate` | 기계 열거(pre-edit) | 원문 L359 참조 | AST L359 |
| `cfg.Adoption.floorOnlyIgnoredReason` | 기계 열거(pre-edit) | 원문 L363 참조 | AST L363 |
| `mergeNotifications` | 기계 열거(pre-edit) | 원문 L368 참조 | AST L368 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a218 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: L376 와 L377 사이 if 하나.
- High-risk impact: 간접(토글 값 해석).
