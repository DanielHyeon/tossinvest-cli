# Function Logic Map: `TestEveryStateChangingRouteAlsoGoesThroughTheCSRFGate`

- Source: `internal/console/static_test.go` (346-435)
- Qualified: `TestEveryStateChangingRouteAlsoGoesThroughTheCSRFGate`
- Revision: `current`(a241 L3 편집 뒤 판, `source_sha256` 143ff6cc68187e06…). 편집 전 AST 분기 열 `rscccri` = 편집 뒤 `rscccri`(같음).
- AST evidence: `ast.json` — AST branches 7 · returns 0
- Risk scan: `risk-pattern-report.md`

**역할.** 상태 변경 route 는 모두 CSRF 게이트 안, 읽기 route 는 밖임을 등록 표로 잼(시험 함수).

**a241 편집.** a241 L3 편집: 함수 안 `stateChanging` 지도에 `"/buy-check/preview"` · `"/buy-check/confirm"` 두 칸(+ 주석). 분기 7 그대로(rscccri).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `registeredRoutes(t)` | 패키지 전체 HandleFunc | 소스 AST | 기존 그대로 |

불변식: 두 주문 route 는 CSRF 안 — 빠지면 B4 가 실패.

## Branches and early returns

Exact AST return positions: 없음

| Branch | Anchor | Condition | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `range at 419:2` | `for _, r := range registeredRoutes(t) {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — 조건 · 본문 그대로(지도 리터럴의 칸만 더함) |
| B2 | `switch at 421:3` | `switch {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — 조건 · 본문 그대로(지도 리터럴의 칸만 더함) |
| B3 | `case at 422:3` | `case computeOnly[r.Path] && !r.CSRFGated:` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — 조건 · 본문 그대로(지도 리터럴의 칸만 더함) |
| B4 | `case at 424:3` | `case stateChanging[r.Path] && !r.CSRFGated:` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — 조건 · 본문 그대로(지도 리터럴의 칸만 더함) |
| B5 | `case at 426:3` | `case !stateChanging[r.Path] && !computeOnly[r.Path] && r.CSRFGated:` | 없음 | 지적 · 실패 문장 | 두 경로를 넣기 전 「read route behind the CSRF gate」 로 실패했던 갈래 — `TestEveryStateChangingRouteAlsoGoesThroughTheCSRFGate` |
| B6 | `range at 430:2` | `for path := range stateChanging {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — 조건 · 본문 그대로(지도 리터럴의 칸만 더함) |
| B7 | `if at 431:3` | `if !seen[path] {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — 조건 · 본문 그대로(지도 리터럴의 칸만 더함) |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `registeredRoutes` | 등록 표 | 없음 | AST |

## State mutations and fallbacks

- 없음.

## Safety conclusion

- Safe edit boundary: 지도 리터럴 두 칸.
- High-risk impact: no(시험 함수) — 단, 주문 route 가 CSRF 밖으로 나가면 이 시험이 잡음.
