# Branch Test Map: `Console.routes`

- Source: `internal/console/console.go` (767-900) — a241 L3 편집 뒤 판. AST branches 2.
- RED/GREEN 원문: `analysis/tdd/l3-red-static.txt` · `analysis/tdd/l3-green.txt`.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 770:2` | `if c.remote != nil && !c.remote.trustedNetwork {` — 기존 경로 | 편집 밖 분기 — 조건 · 본문 그대로(L1 · L3 둘 다) | 해당 없음(a241 이 바꾸지 않은 분기) | 해당 없음 |
| B2 | `if at 896:2` | `if c.remote != nil {` — 기존 경로 | 편집 밖 분기 — 조건 · 본문 그대로(L1 · L3 둘 다) | 해당 없음(a241 이 바꾸지 않은 분기) | 해당 없음 |
