# Function Logic Map: `PositionPolicyCommandService.Runtime`

- Source: `internal/app/engine/position_policy_command.go` (121-139)
- Qualified: `PositionPolicyCommandService.Runtime`
- Revision: `current`(편집 전 판 — 이 커밋의 워킹트리 = base `4552d55d9` 와 같은 바이트, `source_sha256` 71f48c7736ef79fc…)
- AST evidence: `ast.json` — AST branches 2 · returns 2 · calls 6
- Risk scan: `risk-pattern-report.md`

**역할.** 엔진의 읽기 전용 runtime RPC(`/v1/runtime`, `StartPositionPolicyRuntimeServer` — cmd/tossctl/engine.go:318)가 돌려주는 값. 기동 때 고정된 adoption 설정과 reconcile 차단 목록 projection 을 `ManagementRuntime` 으로.

**a216 편집 예정(design).** D6: `ManagementRuntime` 에 공통 정책 필드를 더하고 이미 가진 `s.commonPolicy`(기동 config 값, position_policy_command.go:107)를 채움.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `s.adoption` | 기동 config 의 adoption 블록 | `NewPositionPolicyCommandService`(:105) | — |
| `s.blocks` | nil 또는 reconcile tracker | `ectx.Reconcile`(:106) | nil → 빈 Blocks(B1) |
| `s.commonPolicy` | 기동 config 의 공통 정책(trim) | `NewPositionPolicyCommandService`(:107) | 현재 노출 안 함 — a216 D6 |

불변식: 계좌 식별자 · 해제 capability 를 싣지 않음(주석 :117-120 — `NewReconcileBlock` 인자에 `block.Account` 없음, AST 134-136). 값은 엔진 인스턴스 수명 동안 불변(adoption · commonPolicy).

## Branches and early returns

Exact AST return positions: 131:3, 138:2

| Branch | Anchor | Condition | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 130:2` | `s.blocks` nil | — | return(131) 빈 Blocks | 시험 없음(서비스 직접 시험은 blocks 를 늘 줌) |
| B2 | `range at 133:2` | 차단 목록 순회 | `Blocks` 에 sanitize 된 행 추가(계좌 제외) | return(138) | `TestPositionPolicyRuntimeReturnsStartupEffectiveAndSanitizedBlocks` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `positionpolicy.NewAdoptionSettings` | adoption 설정 정규화(심볼 정렬 · 사유 sanitize) | 오류 없음 | AST 123 |
| `s.blocks.Blocks` | reconcile 차단 목록 사본 | 오류 없음 | AST 133 |
| `positionpolicy.NewReconcileBlock` | 행 sanitize | 오류 없음 | AST 134 |

## State mutations and fallbacks

- 상태 변경 없음(읽기). 반환 값만 조립.
- fallback: blocks nil → 빈 목록.

## Safety conclusion

- Safe edit boundary: 반환 struct 에 필드 하나 채우기. 판정 · 주문 · 손절 경로 무접촉(이 함수는 RPC 읽기 전용).
- High-risk impact: 낮음(엔진 쪽은 읽기 노출만). 단 콘솔 디코더(`positionpolicyrpc/runtime.go:147`)는 모르는 필드를 허용하고 빠진 필드를 영값으로 둠 → 옛 엔진 + 새 콘솔이면 필드가 빈 값 = RATCHET 과 구분 불가(edit-surface §5 보고).
