# Function Logic Map: `selectedCommonPolicy`

- Source: `internal/console/settings_tabs.go` (259-264)
- Qualified: `selectedCommonPolicy`
- Revision: `current`(편집 전 판 — 이 커밋의 워킹트리 = base `4552d55d9` 와 같은 바이트, `source_sha256` 01d5b99fb447ca53…)
- AST evidence: `ast.json` — AST branches 1 · returns 2 · calls 0
- Risk scan: `risk-pattern-report.md`

**역할.** 공통 정책 「현재 선택」 식. 스냅숏 desired 의 `exit.common-policy` 가 비지 않으면 그것, 아니면 config(legacy) 값.

**a216 편집 예정(design).** D4: config 값을 현재 선택으로 하는 한 함수로 바꾸거나(시그니처 변경) 새 함수로 대체 — 삭제 · 교체도 gate ⑤ 가 base 증거를 계속 요구함.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `desired` | 스냅숏 desired 사전(nil 가능) | `Optimization.Read` | nil 사전 조회는 빈 값 |
| `legacy` | config 의 공통 정책 원문 | `ExitPolicies.Load` | — |

불변식(현재): 스냅숏 desired 가 config 를 이김 — 엔진이 읽는 값(config)과 화면이 갈리는 원인(evidence §6 표).

## Branches and early returns

Exact AST return positions: 261:3, 263:2

| Branch | Anchor | Condition | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 260:2` | 스냅숏 desired 가 빈 값이 아님 | — | return(261) desired(아니면 263 legacy) | 시험 없음(호출자 `commonPolicySummary` B7 을 지나는 시험 0) |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| (호출 없음) | — | — | AST calls 0 |

## State mutations and fallbacks

- 상태 변경 없음, 순수 함수.
- fallback: desired 가 비면 legacy.

## Safety conclusion

- Safe edit boundary: 선택 우선순위.
- High-risk impact: 표시 전용. 생산 호출자 1(`commonPolicySummary`, CodeGraph `callers selectedCommonPolicy` — `analysis/codegraph-callers.txt`).
