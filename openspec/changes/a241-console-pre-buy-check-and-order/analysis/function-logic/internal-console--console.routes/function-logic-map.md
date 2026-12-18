# Function Logic Map: `Console.routes`

- Source: `internal/console/console.go` (761-894)
- Qualified: `Console.routes`
- Revision: `current`(편집 뒤 판, `source_sha256` 664d51fdd5d19b3b…). 편집 전 판은 base `7bb567c90` — 분기 2 · return 2 동일.
- AST evidence: `ast.json` — AST branches 2 · returns 2
- Risk scan: `risk-pattern-report.md`

**역할.** 콘솔의 route 표 조립. 화면별 등록 함수(`registerOverview` · `registerOrders` · `registerSignals`)를 부르고, 원격 모드면 보안 감싸개를 씌움.

**a241 편집.** `c.registerSignals(mux)` 다음에 `c.registerPreTrade(mux)` 한 줄(+ 주석 1줄). `registerPreTrade` 는 `mux.HandleFunc("/buy-check", c.session0(c.readOnly(c.handlePreTrade)))` 하나 —
GET · HEAD 만, CSRF 밖, 세션 게이트 안. route 정적 검사가 이 등록을 읽음(`static_test.go` 의 `registeredRoutes` 는 패키지 모든 파일을 봄).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `c.remote` | nil 또는 원격 설정 | `New` | 기존 그대로 |

불변식: 상태를 바꾸는 route 목록(`consoleStateChanging`)은 그대로 — `/buy-check` 는 읽기 route.

## Branches and early returns

Exact AST return positions: 891:3, 893:2

| Branch | Anchor | Condition | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 764:2` | `c.remote != nil && !c.remote.trustedNetwork` | `/login` · `/logout` 등록 | — | 편집 밖 분기(조건 · 본문 그대로). 등록 표 전체는 `TestEveryRouteGoesThroughTheSessionGate` · `TestEveryStateChangingRouteAlsoGoesThroughTheCSRFGate` 가 읽음 |
| B2 | `if at 890:2` | `c.remote != nil` | — | return(891) `c.remote.security(mux)` | 편집 밖 분기. a241 등록은 이 분기 앞이라 원격 · 로컬 두 갈래 모두 같은 보안 감싸개 안 — `TestA241PreTradeScreenNeedsTheSessionGate`(로컬) |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `c.registerPreTrade` (a241 새 함수) | `/buy-check` 등록 | 오류 없음 | `TestA241PreTradeScreenIsAReadOnlyGET` · `TestTheOrdersRouteIsRegisteredReadOnlyAndNothingElseIs` |

## State mutations and fallbacks

- mux 에 route 하나 더함. 그 밖 없음.

## Safety conclusion

- Safe edit boundary: 등록 함수 호출 한 줄, 원격 보안 감싸개(B2) 앞.
- High-risk impact: no — 읽기 화면 등록. 주문 · 손절 · 원장 경로 무접촉.
