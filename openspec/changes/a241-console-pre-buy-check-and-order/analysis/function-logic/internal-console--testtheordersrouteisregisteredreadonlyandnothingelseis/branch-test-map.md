# Branch Test Map: `TestTheOrdersRouteIsRegisteredReadOnlyAndNothingElseIs`

- Source: `internal/console/orders_static_test.go` (135-166) — 편집 뒤 판. AST branches 8.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `range at 141:2` | `for _, r := range registeredRoutes(t) {` | `TestTheOrdersRouteIsRegisteredReadOnlyAndNothingElseIs` | 예 — `/buy-check` 를 목록에 넣기 전 이 시험이 실패함(`analysis/tdd/red-static.txt`) | PASS(`analysis/tdd/green.txt`) |
| B2 | `if at 142:3` | `if _, tradingView := found[r.Path]; tradingView {` | `TestTheOrdersRouteIsRegisteredReadOnlyAndNothingElseIs` | 예 — `/buy-check` 를 목록에 넣기 전 이 시험이 실패함(`analysis/tdd/red-static.txt`) | PASS(`analysis/tdd/green.txt`) |
| B3 | `if at 144:4` | `if !r.ReadOnly {` | `TestTheOrdersRouteIsRegisteredReadOnlyAndNothingElseIs` | 예 — `/buy-check` 를 목록에 넣기 전 이 시험이 실패함(`analysis/tdd/red-static.txt`) | PASS(`analysis/tdd/green.txt`) |
| B4 | `if at 147:4` | `if r.CSRFGated {` | `TestTheOrdersRouteIsRegisteredReadOnlyAndNothingElseIs` | 예 — `/buy-check` 를 목록에 넣기 전 이 시험이 실패함(`analysis/tdd/red-static.txt`) | PASS(`analysis/tdd/green.txt`) |
| B5 | `if at 150:4` | `if !r.Session {` | `TestTheOrdersRouteIsRegisteredReadOnlyAndNothingElseIs` | 예 — `/buy-check` 를 목록에 넣기 전 이 시험이 실패함(`analysis/tdd/red-static.txt`) | PASS(`analysis/tdd/green.txt`) |
| B6 | `if at 155:3` | `if r.ReadOnly {` | `TestTheOrdersRouteIsRegisteredReadOnlyAndNothingElseIs` | 예 — `/buy-check` 를 목록에 넣기 전 이 시험이 실패함(`analysis/tdd/red-static.txt`) | PASS(`analysis/tdd/green.txt`) |
| B7 | `range at 161:2` | `for path, registered := range found {` | `TestTheOrdersRouteIsRegisteredReadOnlyAndNothingElseIs` | 예 — `/buy-check` 를 목록에 넣기 전 이 시험이 실패함(`analysis/tdd/red-static.txt`) | PASS(`analysis/tdd/green.txt`) |
| B8 | `if at 162:3` | `if !registered {` | `TestTheOrdersRouteIsRegisteredReadOnlyAndNothingElseIs` | 예 — `/buy-check` 를 목록에 넣기 전 이 시험이 실패함(`analysis/tdd/red-static.txt`) | PASS(`analysis/tdd/green.txt`) |
