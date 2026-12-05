# Function Logic Map: `PositionPolicyCommandService.Runtime`

- Source: `internal/app/engine/position_policy_command.go` (121-141)
- Qualified: `PositionPolicyCommandService.Runtime`
- Revision: `current`(편집 뒤 판, `source_sha256` 211e06d12ddddb93…). 편집 전 판은 이 번들의 git 이력(커밋 3a84d9cd0 · 06fba27bc · cb92585fe)
- AST evidence: `ast.json` — AST branches 2 · returns 2 · calls 6
- Risk scan: `risk-pattern-report.md`

**역할.** 엔진 읽기 RPC `/v1/runtime` 의 값: 기동 adoption 설정 · 차단 목록 · (a216) 기동 공통 정책.

**a216 편집.** 편집함(D5): 반환 리터럴에 `CommonPolicy: s.commonPolicy, CommonPolicyKnown: true` 두 필드.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `s.commonPolicy` | 기동 config 의 공통 정책(trim) | `NewPositionPolicyCommandService` | 빈 값 = RATCHET, Known 은 늘 참 |
| `s.blocks` | nil 또는 tracker | `ectx.Reconcile` | nil → 빈 목록 |

불변식: 계좌 식별자 · capability 미노출. 값은 엔진 인스턴스 수명 동안 불변.

## Branches and early returns

Exact AST return positions: 133:3, 140:2

| Branch | Anchor | Condition | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 132:2` | blocks nil | — | return(133) | `TestA216RuntimeReportsTheStartupCommonPolicyAsKnown` |
| B2 | `range at 135:2` | 차단 목록 순회 | sanitize 행 | return(140) | `TestPositionPolicyRuntimeReturnsStartupEffectiveAndSanitizedBlocks` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `positionpolicy.NewAdoptionSettings` | 정규화 | — | AST 123 |
| `s.blocks.Blocks` | 목록 사본 | — | AST 135 |

## State mutations and fallbacks

- 상태 변경 없음.

## Safety conclusion

- 읽기 노출만, 판정 · 주문 · 손절 경로 무접촉.
