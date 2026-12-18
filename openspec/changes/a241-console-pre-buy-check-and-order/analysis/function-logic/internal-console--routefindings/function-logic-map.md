# Function Logic Map: `routeFindings`

- Source: `internal/console/static_test.go` (820-875)
- Qualified: `routeFindings`
- Revision: `current`(a241 L3 편집 뒤 판, `source_sha256` 143ff6cc68187e06…). 편집 전 AST 분기 열 `rriiiri` → 편집 뒤 `rriiiiri`(a241 이 갈래를 더함 — 아래 표의 a241 행).
- AST evidence: `ast.json` — AST branches 8 · returns 2
- Risk scan: `risk-pattern-report.md`

**역할.** route 하나의 계좌 동사 판정(시험 도우미, 순수 함수). 계좌 동사가 이름에 있으면 지적하고, 상태 변경 목록 밖에서 행위 동사가 있으면 지적함.

**a241 편집.** a241 L3 편집: 첫 고리에 `if verb == "buy" && consoleBuyLimitRoutes[r.Path] && r.CSRFGated { continue }` 한 갈래(B5)를 더함 — consoleGateWriters 와 같은 모양으로 두 경로 byte 단위 · 낱말 하나 · CSRF 안에서만 예외. 편집 전 분기 7(rriiiri) → 편집 뒤 8(rriiiiri).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `r` | route 기록(Path · Session · CSRFGated · ReadOnly) | `registeredRoutes` 또는 시험의 지어낸 route | 지적 목록을 돌려줌 |

불변식: 예외는 `/buy-check/preview` · `/buy-check/confirm` 두 경로가 CSRF 안일 때 「buy」 한 낱말에만 섬. 다른 동사(sell · cancel · order …) · 다른 철자 · 끝 슬래시 · CSRF 밖은 그대로 지적.

## Branches and early returns

Exact AST return positions: 865:3, 874:2

| Branch | Anchor | Condition | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `range at 822:2` | `for _, path := range consoleStateChanging {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — 조건 · 본문 그대로. 표 전체는 `TestNoRouteNamesAnAccountMutation` · `TestTheTabsAddNoStateChangingRoute` 가 읽음 |
| B2 | `range at 846:2` | `for _, verb := range accountVerbs {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — 조건 · 본문 그대로. 표 전체는 `TestNoRouteNamesAnAccountMutation` · `TestTheTabsAddNoStateChangingRoute` 가 읽음 |
| B3 | `if at 847:3` | `if !strings.Contains(lowered, verb) \|\| reads {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — 조건 · 본문 그대로. 표 전체는 `TestNoRouteNamesAnAccountMutation` · `TestTheTabsAddNoStateChangingRoute` 가 읽음 |
| B4 | `if at 853:3` | `if verb == "gate" && consoleGateWriters[r.Path] {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — 조건 · 본문 그대로. 표 전체는 `TestNoRouteNamesAnAccountMutation` · `TestTheTabsAddNoStateChangingRoute` 가 읽음 |
| B5 | `if at 857:3` | `if verb == "buy" && consoleBuyLimitRoutes[r.Path] && r.CSRFGated {` | 없음 | 지적 · 실패 문장 | a241 L3 새 갈래 — 주문 route 두 경로의 「buy」 예외(CSRF 안일 때만) — `TestA241BuyRouteExceptionIsExact`(양성 2 · 음성 7) · `TestNoRouteNamesAnAccountMutation` |
| B6 | `if at 864:2` | `if allowed[r.Path] \|\| reads {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — 조건 · 본문 그대로. 표 전체는 `TestNoRouteNamesAnAccountMutation` · `TestTheTabsAddNoStateChangingRoute` 가 읽음 |
| B7 | `range at 867:2` | `for _, verb := range actVerbs {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — 조건 · 본문 그대로. 표 전체는 `TestNoRouteNamesAnAccountMutation` · `TestTheTabsAddNoStateChangingRoute` 가 읽음 |
| B8 | `if at 868:3` | `if strings.Contains(lowered, verb) {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — 조건 · 본문 그대로. 표 전체는 `TestNoRouteNamesAnAccountMutation` · `TestTheTabsAddNoStateChangingRoute` 가 읽음 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `strings.Contains` · `strings.ToLower` | 낱말 판정 | 없음 | AST |

## State mutations and fallbacks

- 없음(순수).

## Safety conclusion

- Safe edit boundary: B5 한 갈래 추가. 다른 갈래 · 동사 목록 그대로.
- High-risk impact: yes(간접) — 주문 route 의 존재를 허용하는 정적 검사 예외. 넓어지면 다른 주문 route 가 통과하므로 음성 시험 `TestA241BuyRouteExceptionIsExact` 로 7 모양을 고정.
