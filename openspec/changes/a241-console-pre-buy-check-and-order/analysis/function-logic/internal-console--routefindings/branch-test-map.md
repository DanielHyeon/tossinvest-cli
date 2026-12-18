# Branch Test Map: `routeFindings`

- Source: `internal/console/static_test.go` (820-875) — a241 L3 편집 뒤 판. AST branches 8.
- RED/GREEN 원문: `analysis/tdd/l3-red-static.txt` · `analysis/tdd/l3-green.txt`.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `range at 822:2` | `for _, path := range consoleStateChanging {` — 기존 경로 | 편집 밖 분기 — 조건 · 본문 그대로. 표 전체는 `TestNoRouteNamesAnAccountMutation` · `TestTheTabsAddNoStateChangingRoute` 가 읽음 | 해당 없음(a241 이 바꾸지 않은 분기) | 해당 없음 |
| B2 | `range at 846:2` | `for _, verb := range accountVerbs {` — 기존 경로 | 편집 밖 분기 — 조건 · 본문 그대로. 표 전체는 `TestNoRouteNamesAnAccountMutation` · `TestTheTabsAddNoStateChangingRoute` 가 읽음 | 해당 없음(a241 이 바꾸지 않은 분기) | 해당 없음 |
| B3 | `if at 847:3` | `if !strings.Contains(lowered, verb) \|\| reads {` — 기존 경로 | 편집 밖 분기 — 조건 · 본문 그대로. 표 전체는 `TestNoRouteNamesAnAccountMutation` · `TestTheTabsAddNoStateChangingRoute` 가 읽음 | 해당 없음(a241 이 바꾸지 않은 분기) | 해당 없음 |
| B4 | `if at 853:3` | `if verb == "gate" && consoleGateWriters[r.Path] {` — 기존 경로 | 편집 밖 분기 — 조건 · 본문 그대로. 표 전체는 `TestNoRouteNamesAnAccountMutation` · `TestTheTabsAddNoStateChangingRoute` 가 읽음 | 해당 없음(a241 이 바꾸지 않은 분기) | 해당 없음 |
| B5 | `if at 857:3` | a241 L3 새 갈래 — 주문 route 두 경로의 「buy」 예외(CSRF 안일 때만) | `TestA241BuyRouteExceptionIsExact`(양성 2 · 음성 7) · `TestNoRouteNamesAnAccountMutation` | 예 — 갈래 넣기 전 `TestNoRouteNamesAnAccountMutation` 이 두 경로에 「names "buy"」 로 실패(`analysis/tdd/l3-red-static.txt`) | PASS(`analysis/tdd/l3-green.txt`) |
| B6 | `if at 864:2` | `if allowed[r.Path] \|\| reads {` — 기존 경로 | 편집 밖 분기 — 조건 · 본문 그대로. 표 전체는 `TestNoRouteNamesAnAccountMutation` · `TestTheTabsAddNoStateChangingRoute` 가 읽음 | 해당 없음(a241 이 바꾸지 않은 분기) | 해당 없음 |
| B7 | `range at 867:2` | `for _, verb := range actVerbs {` — 기존 경로 | 편집 밖 분기 — 조건 · 본문 그대로. 표 전체는 `TestNoRouteNamesAnAccountMutation` · `TestTheTabsAddNoStateChangingRoute` 가 읽음 | 해당 없음(a241 이 바꾸지 않은 분기) | 해당 없음 |
| B8 | `if at 868:3` | `if strings.Contains(lowered, verb) {` — 기존 경로 | 편집 밖 분기 — 조건 · 본문 그대로. 표 전체는 `TestNoRouteNamesAnAccountMutation` · `TestTheTabsAddNoStateChangingRoute` 가 읽음 | 해당 없음(a241 이 바꾸지 않은 분기) | 해당 없음 |
