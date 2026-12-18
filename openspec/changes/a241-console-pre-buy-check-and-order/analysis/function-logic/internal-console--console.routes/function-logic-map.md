# Function Logic Map: `Console.routes`

- Source: `internal/console/console.go` (767-900)
- Qualified: `Console.routes`
- Revision: `current`(a241 L3 편집 뒤 판, `source_sha256` c48a12aed5bd7e2b…). 편집 전후 분기 열 동일 — 이 번들은 같은 파일의 다른 편집으로 파일 해시만 바뀜.
- AST evidence: `ast.json` — AST branches 2 · returns 2
- Risk scan: `risk-pattern-report.md`

**역할.** 콘솔의 route 표 조립. 화면별 등록 함수(`registerOverview` · `registerOrders` · `registerSignals` · `registerPreTrade`)를 부르고 원격 모드면 보안 감싸개를 씌움.

**a241 편집.** a241 L1 편집: `c.registerPreTrade(mux)` 한 줄. L3 는 이 함수를 고치지 않음 — 확인 · 확정 route 는 `registerPreTrade` 안의 `c.registerBuyLimit(mux)`(a241 이 만든 함수)가 등록함. 이 번들의 AST 를 다시 뽑은 이유는 같은 파일(`internal/console/console.go`)의 `Options` · `Console` 구조체에 칸이 더해져 파일 해시가 바뀌었기 때문임(함수 본문 · 분기 같음).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `c.remote` | nil 또는 원격 설정 | `New` | 기존 그대로 |

불변식: 모든 route 는 같은 원격 보안 감싸개 안. L3 두 route 는 `session0(mutating(…))` — 정적 검사 `TestEveryStateChangingRouteAlsoGoesThroughTheCSRFGate`.

## Branches and early returns

Exact AST return positions: 897:3, 899:2

| Branch | Anchor | Condition | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 770:2` | `if c.remote != nil && !c.remote.trustedNetwork {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — 조건 · 본문 그대로(L1 · L3 둘 다) |
| B2 | `if at 896:2` | `if c.remote != nil {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — 조건 · 본문 그대로(L1 · L3 둘 다) |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `c.registerPreTrade(mux)`(a241) | `/buy-check` GET + L3 확인 · 확정 POST 등록 | 오류 없음 | `TestA241BuyLimitIsReachedFromOneHandlerOnly` |

## State mutations and fallbacks

- 없음.

## Safety conclusion

- Safe edit boundary: L1 의 한 줄 그대로. L3 편집 0.
- High-risk impact: no(이 함수) — 주문 route 는 a241 새 함수가 등록하고 정적 검사가 게이트 사슬을 고정함.
