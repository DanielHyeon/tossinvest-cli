# Branch Test Map: `TestEveryStateChangingRouteAlsoGoesThroughTheCSRFGate`

- Source: `internal/console/static_test.go` (346-435) — a241 L3 편집 뒤 판. AST branches 7.
- RED/GREEN 원문: `analysis/tdd/l3-red-static.txt` · `analysis/tdd/l3-green.txt`.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `range at 419:2` | `for _, r := range registeredRoutes(t) {` — 기존 경로 | 편집 밖 분기 — 조건 · 본문 그대로(지도 리터럴의 칸만 더함) | 해당 없음(a241 이 바꾸지 않은 분기) | 해당 없음 |
| B2 | `switch at 421:3` | `switch {` — 기존 경로 | 편집 밖 분기 — 조건 · 본문 그대로(지도 리터럴의 칸만 더함) | 해당 없음(a241 이 바꾸지 않은 분기) | 해당 없음 |
| B3 | `case at 422:3` | `case computeOnly[r.Path] && !r.CSRFGated:` — 기존 경로 | 편집 밖 분기 — 조건 · 본문 그대로(지도 리터럴의 칸만 더함) | 해당 없음(a241 이 바꾸지 않은 분기) | 해당 없음 |
| B4 | `case at 424:3` | `case stateChanging[r.Path] && !r.CSRFGated:` — 기존 경로 | 편집 밖 분기 — 조건 · 본문 그대로(지도 리터럴의 칸만 더함) | 해당 없음(a241 이 바꾸지 않은 분기) | 해당 없음 |
| B5 | `case at 426:3` | 두 경로를 넣기 전 「read route behind the CSRF gate」 로 실패했던 갈래 | `TestEveryStateChangingRouteAlsoGoesThroughTheCSRFGate` | 예 — 지도에 넣기 전 두 경로가 이 갈래에서 실패(`analysis/tdd/l3-red-static.txt`) | PASS(`analysis/tdd/l3-green.txt`) |
| B6 | `range at 430:2` | `for path := range stateChanging {` — 기존 경로 | 편집 밖 분기 — 조건 · 본문 그대로(지도 리터럴의 칸만 더함) | 해당 없음(a241 이 바꾸지 않은 분기) | 해당 없음 |
| B7 | `if at 431:3` | `if !seen[path] {` — 기존 경로 | 편집 밖 분기 — 조건 · 본문 그대로(지도 리터럴의 칸만 더함) | 해당 없음(a241 이 바꾸지 않은 분기) | 해당 없음 |
