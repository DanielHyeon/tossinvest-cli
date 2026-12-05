# Branch Test Map: `selectionRuleFor`

편집 뒤 본문은 분기가 없음(`ast.json` branches 0) — B1 은 return 한 줄의 기본 경로임.

| Branch | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|
| B1 | 기본 순위 (10,30)·(10,45) → `top100`, 급상승 (10,30)·(10,45) → `gainers100` | `TestA188SelectionRuleNames`, `TestA188GainersCycleIsASeparateLot`, `TestA188DefaultCycleWithPool45KeepsTheA184Name`, `TestSelectionSeedReproduces` | yes(`red-2.1.txt`: 급상승 두 경우가 `top100` 을 냄) | yes(`green-2.2.txt`) |
