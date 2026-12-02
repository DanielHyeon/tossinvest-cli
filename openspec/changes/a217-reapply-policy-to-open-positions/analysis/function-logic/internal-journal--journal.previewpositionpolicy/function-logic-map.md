# Function Logic Map: `Journal.PreviewPositionPolicy`

- Source: `internal/journal/position_policy.go` (106-115)
- Qualified: `Journal.PreviewPositionPolicy`
- Revision: `current` — 편집 전 판(Go 소스 = base `dace86eac` 와 같은 바이트), `source_sha256` d50e9063ddde4571…
- AST evidence: `ast.json` — AST branches 2 · returns 3 · calls 3
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** 쓰기 없는 preview: 요청 검증 → 현재 lifecycle State 읽기 → `previewPositionPolicy` 순수 판정.

**a217 편집 예정(design).** D4 · D7 · M3: REAPPLY 면 exit 행을 읽어 현재/새 보호선 · 새 rung · 하향 가능 여부 · 관측가 경고 · exit 진행 기대값을 Preview 에 붙임(새 함수 호출 한 갈래).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `req` | `Request.Validate` 통과 | 엔진 서비스 | B1 → ErrInvalidRequest |
| lifecycle State | positionPolicyTx 읽기 | `j.PositionPolicy` | B2 → 오류 |

불변식: 쓰기 없음.

## Branches and early returns

Exact AST return positions: 108:3, 112:3, 114:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 107:2` | `if err := req.Validate(); err != nil {` | 원문 참조(편집 전) | return(L108) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic` |
| B2 | `if at 111:2` | `if err != nil {` | 원문 참조(편집 전) | return(L112) | 시험 없음(본문 미실행) — 조건만 평가: `TestPositionPolicyOverrideCASAndAuditAreAtomic` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `req.Validate` | 기계 열거(pre-edit) | 원문 L107 참조 | AST L107 |
| `j.PositionPolicy` | 기계 열거(pre-edit) | 원문 L110 참조 | AST L110 |
| `previewPositionPolicy` | 기계 열거(pre-edit) | 원문 L114 참조 | AST L114 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a217 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: 마지막 반환 앞 REAPPLY 갈래 하나.
- High-risk impact: yes(보호선 preview — 승인 근거).
