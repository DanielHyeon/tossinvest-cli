# Branch Test Map: `Console.routes`

- Source: `internal/console/console.go` (761-894) — 편집 뒤 판. AST branches 2.
- RED: `analysis/tdd/red.txt` 는 계산 시험의 RED(구현 없음 컴파일 실패). 이 함수의 분기는 a241 이 바꾸지 않아 분기별 RED 없음.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 764:2` | 원격 · 신뢰망 아님 — 로그인 route 등록 | `TestEveryRouteGoesThroughTheSessionGate` | 해당 없음(a241 이 바꾸지 않은 분기) | PASS(`analysis/tdd/green.txt`) |
| B2 | `if at 890:2` | 원격 — 보안 감싸개 | `TestA241PreTradeScreenNeedsTheSessionGate` | 해당 없음(a241 이 바꾸지 않은 분기) | PASS(`analysis/tdd/green.txt`) |
