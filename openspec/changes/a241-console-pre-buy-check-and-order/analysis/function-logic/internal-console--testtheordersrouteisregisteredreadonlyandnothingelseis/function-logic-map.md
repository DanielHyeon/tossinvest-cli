# Function Logic Map: `TestTheOrdersRouteIsRegisteredReadOnlyAndNothingElseIs`

- Source: `internal/console/orders_static_test.go` (135-166)
- Qualified: `TestTheOrdersRouteIsRegisteredReadOnlyAndNothingElseIs`
- Revision: `current`(편집 뒤 판, `source_sha256` fa2b2ce6c26e9a82…). 편집 전 판은 base `7bb567c90` — 분기 8 · 종류 열 `riiiiiri` 동일.
- AST evidence: `ast.json` — AST branches 8 · returns 0
- Risk scan: `risk-pattern-report.md`

**역할.** `readOnly` 감싸개를 쓰는 route 가 정확히 허용 목록(`found`)뿐인지, 목록의 route 가 모두 readOnly · CSRF 밖 · 세션 안인지 검사함.

**a241 편집.** 함수 안 지역 맵 `found` 에 `"/buy-check": false` 한 항목(+ 주석). 경로에 계좌 동사 「buy」 가 있어 `consoleAccountReads` 예외를 받으려면
readOnly 가 전제이고(`routeReadsTheAccountRecord`), 이 시험은 readOnly 를 쓰는 route 를 열거로 고정하므로 같은 목록에 들어가야 함.
분기 · 판정식은 그대로 — 허용 목록이 하나 늘었을 뿐 「목록 밖 readOnly 는 실패」 는 그대로임.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `registeredRoutes(t)` | 패키지 소스의 등록 표 | go/parser | 기존 그대로 |
| `found` | 허용 목록 5개(a241 뒤) | 이 함수 | 목록 밖 readOnly · 목록 안 미등록 = 실패 |

## Branches and early returns

| Branch | Anchor | Condition | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `range at 141:2` | `for _, r := range registeredRoutes(t) {` | 기존 그대로 | t.Errorf | 이 함수 자신(`TestTheOrdersRouteIsRegisteredReadOnlyAndNothingElseIs`) |
| B2 | `if at 142:3` | `if _, tradingView := found[r.Path]; tradingView {` | 기존 그대로 | t.Errorf | 이 함수 자신(`TestTheOrdersRouteIsRegisteredReadOnlyAndNothingElseIs`) |
| B3 | `if at 144:4` | `if !r.ReadOnly {` | 기존 그대로 | t.Errorf | 이 함수 자신(`TestTheOrdersRouteIsRegisteredReadOnlyAndNothingElseIs`) |
| B4 | `if at 147:4` | `if r.CSRFGated {` | 기존 그대로 | t.Errorf | 이 함수 자신(`TestTheOrdersRouteIsRegisteredReadOnlyAndNothingElseIs`) |
| B5 | `if at 150:4` | `if !r.Session {` | 기존 그대로 | t.Errorf | 이 함수 자신(`TestTheOrdersRouteIsRegisteredReadOnlyAndNothingElseIs`) |
| B6 | `if at 155:3` | `if r.ReadOnly {` | 기존 그대로 | t.Errorf | 이 함수 자신(`TestTheOrdersRouteIsRegisteredReadOnlyAndNothingElseIs`) |
| B7 | `range at 161:2` | `for path, registered := range found {` | 기존 그대로 | t.Errorf | 이 함수 자신(`TestTheOrdersRouteIsRegisteredReadOnlyAndNothingElseIs`) |
| B8 | `if at 162:3` | `if !registered {` | 기존 그대로 | t.Errorf | 이 함수 자신(`TestTheOrdersRouteIsRegisteredReadOnlyAndNothingElseIs`) |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `registeredRoutes` | 등록 표 읽기 | 읽기 실패 = t.Fatal(기존) | AST |

## State mutations and fallbacks

- 없음(시험).

## Safety conclusion

- Safe edit boundary: 허용 목록 항목 하나. 판정 식 그대로.
- High-risk impact: no — 정적 검사의 목록. 같은 커밋에 spec 문장(console-pre-buy-order 「사기 전 확인 화면의 route 는 읽기 전용 GET 하나다」).
