# Function Logic Map: `TestTheOrdersRouteIsRegisteredReadOnlyAndNothingElseIs`

- Source: `internal/console/orders_static_test.go` (135-166)
- Qualified: `TestTheOrdersRouteIsRegisteredReadOnlyAndNothingElseIs`
- Revision: `current`(a241 L3 편집 뒤 판, `source_sha256` 27eb4023fee02c8d…). 편집 전후 분기 열 동일 — 이 번들은 같은 파일의 다른 편집으로 파일 해시만 바뀜.
- AST evidence: `ast.json` — AST branches 8 · returns 0
- Risk scan: `risk-pattern-report.md`

**역할.** `/orders` · `/buy-check` 가 읽기 전용(readOnly · CSRF 밖 · 세션 안)으로 등록됨을 잼(시험 함수).

**a241 편집.** a241 L1 편집(`/buy-check` 를 found 에 넣음). L3 는 이 함수를 고치지 않음 — 같은 파일(`orders_static_test.go`)의 다른 시험 함수를 고쳐 파일 해시가 바뀌어 AST 를 다시 뽑음.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `registeredRoutes(t)` | 패키지 전체 HandleFunc | 소스 AST | 기존 그대로 |

불변식: L3 의 두 POST route 는 이 함수의 found 에 없음 — 읽기 전용 예외는 GET `/buy-check` 하나.

## Branches and early returns

Exact AST return positions: 없음

| Branch | Anchor | Condition | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `range at 141:2` | `for _, r := range registeredRoutes(t) {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — L3 에서 조건 · 본문 그대로 |
| B2 | `if at 142:3` | `if _, tradingView := found[r.Path]; tradingView {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — L3 에서 조건 · 본문 그대로 |
| B3 | `if at 144:4` | `if !r.ReadOnly {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — L3 에서 조건 · 본문 그대로 |
| B4 | `if at 147:4` | `if r.CSRFGated {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — L3 에서 조건 · 본문 그대로 |
| B5 | `if at 150:4` | `if !r.Session {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — L3 에서 조건 · 본문 그대로 |
| B6 | `if at 155:3` | `if r.ReadOnly {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — L3 에서 조건 · 본문 그대로 |
| B7 | `range at 161:2` | `for path, registered := range found {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — L3 에서 조건 · 본문 그대로 |
| B8 | `if at 162:3` | `if !registered {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — L3 에서 조건 · 본문 그대로 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `registeredRoutes` | 등록 표 | 없음 | AST |

## State mutations and fallbacks

- 없음.

## Safety conclusion

- Safe edit boundary: L3 편집 0.
- High-risk impact: no(시험 함수).
