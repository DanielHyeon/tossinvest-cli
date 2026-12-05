# Function Logic Map: `selectionRuleFor`

- Source: `tools/a128-jev-shadow-probe/selection.go`(229~231행, base 13af6c2e2)
- AST evidence: `ast.json`(편집 뒤 본문). 편집 전 사본 `../../pre-edit-ast/selectionrulefor.ast.json` 은 base 에서 다시 뽑은 것과 바이트 동일(`cmp`).
- Risk scan: `risk-pattern-report.md`(일치 0건)
- 작성 시점: 편집 전(tasks 1.2).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `k` | `--top`(1..pool) | `validateRunFlags` | 검사 없음 — 그대로 문자열에 들어감 |
| `pool` | `--pool`(top..100) | `validateRunFlags` | 같음 |
| 패키지 `rankingFetch` | 100(상수) | selection.go:43 | — |
| 패키지 `rankingType`(편집 뒤 읽음) | `MARKET_TRADING_AMOUNT` 또는 `TOP_GAINERS` | 기동 때 `runCommandWithOptions` 가 한 번 대입(D1) | 허용값만 대입되므로 낱말 표에 항상 있음 |
| 불변식 | 기본 순위의 이름은 편집 전과 같음(a184 `ledger.go:40` 이 random45 이름을 대조) | D3 | — |

## Branches and early returns (편집 전 AST)

| Branch | Condition | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|
| B1(기본 경로, 231행 return) | 분기 없음(`branches: null`) | 없음 | `jev_screen%d_of_random%d_of_top%d_le_order_cap` | `TestSelectionSeedReproduces`(selection_test.go 185~187행) |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `fmt.Sprintf` | 규칙 id 조립 | 없음 | AST calls 1 |

호출자: `probe.cycle`(collect.go:375, 원장 `selection.rule`), `runCommandWithOptions`(main.go:211, 기동 로그), 시험 selection_test.go:185-187.

## State mutations and fallbacks

- 상태 변경 없음, 대체 경로 없음.

## 편집 계획 (design D1·D3)

- 고정 낱말 `top` 을 순위 표의 낱말 `rankings[rankingType].word` 로 바꿈: `MARKET_TRADING_AMOUNT` → `top`(기존 이름 그대로), `TOP_GAINERS` → `gainers`. 분기를 더하지 않음(표 조회 하나). 같은 표가 `--ranking` 허용값 목록을 겸함(새 함수 `setRanking`).

## Safety conclusion

- Safe edit boundary: 형식 문자열의 낱말 하나. 숫자 자리와 나머지 글자는 그대로.
- High-risk impact: no. 기본 이름 불변은 `TestA188SelectionRuleNames`·`TestA188DefaultCycleBytesUnchanged` 가 고정.

## 편집 뒤 (tasks 2.3)

- `ast.json` 은 편집 뒤 본문(230~232행)으로 다시 뽑음: 분기 0, return 1, call 1(`fmt.Sprintf`). 형식 문자열의 낱말 `top` 이 `%s` + `rankings[rankingType].word` 로 바뀜(순위 표 조회, 분기 아님 — r1 처분에서 표가 `{낱말, 기간}` 으로 넓어짐).
- 기본 순위 결과는 편집 전과 같음: (10,30)·(10,45) → `…_of_top100_…`(`TestA188SelectionRuleNames`, `TestSelectionSeedReproduces`, `TestA188DefaultCycleBytesUnchanged`).
- 표에 없는 `rankingType` 이면 빈 낱말(`…_of_100_…`)이 되나, 대입은 `setRanking` 통과 값만 하므로 생산 경로에서는 생기지 않음.
