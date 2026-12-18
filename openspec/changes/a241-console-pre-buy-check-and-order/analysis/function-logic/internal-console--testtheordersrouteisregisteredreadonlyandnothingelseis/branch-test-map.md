# Branch Test Map: `TestTheOrdersRouteIsRegisteredReadOnlyAndNothingElseIs`

- Source: `internal/console/orders_static_test.go` (135-166) — a241 L3 편집 뒤 판. AST branches 8.
- RED/GREEN 원문: `analysis/tdd/l3-red-static.txt` · `analysis/tdd/l3-green.txt`.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `range at 141:2` | `for _, r := range registeredRoutes(t) {` — 기존 경로 | 편집 밖 분기 — L3 에서 조건 · 본문 그대로 | 해당 없음(L3 가 바꾸지 않은 분기) | 해당 없음 |
| B2 | `if at 142:3` | `if _, tradingView := found[r.Path]; tradingView {` — 기존 경로 | 편집 밖 분기 — L3 에서 조건 · 본문 그대로 | 해당 없음(L3 가 바꾸지 않은 분기) | 해당 없음 |
| B3 | `if at 144:4` | `if !r.ReadOnly {` — 기존 경로 | 편집 밖 분기 — L3 에서 조건 · 본문 그대로 | 해당 없음(L3 가 바꾸지 않은 분기) | 해당 없음 |
| B4 | `if at 147:4` | `if r.CSRFGated {` — 기존 경로 | 편집 밖 분기 — L3 에서 조건 · 본문 그대로 | 해당 없음(L3 가 바꾸지 않은 분기) | 해당 없음 |
| B5 | `if at 150:4` | `if !r.Session {` — 기존 경로 | 편집 밖 분기 — L3 에서 조건 · 본문 그대로 | 해당 없음(L3 가 바꾸지 않은 분기) | 해당 없음 |
| B6 | `if at 155:3` | `if r.ReadOnly {` — 기존 경로 | 편집 밖 분기 — L3 에서 조건 · 본문 그대로 | 해당 없음(L3 가 바꾸지 않은 분기) | 해당 없음 |
| B7 | `range at 161:2` | `for path, registered := range found {` — 기존 경로 | 편집 밖 분기 — L3 에서 조건 · 본문 그대로 | 해당 없음(L3 가 바꾸지 않은 분기) | 해당 없음 |
| B8 | `if at 162:3` | `if !registered {` — 기존 경로 | 편집 밖 분기 — L3 에서 조건 · 본문 그대로 | 해당 없음(L3 가 바꾸지 않은 분기) | 해당 없음 |
