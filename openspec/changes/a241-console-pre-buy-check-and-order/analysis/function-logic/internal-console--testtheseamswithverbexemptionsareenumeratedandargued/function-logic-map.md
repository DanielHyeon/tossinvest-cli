# Function Logic Map: `TestTheSeamsWithVerbExemptionsAreEnumeratedAndArgued`

- Source: `internal/console/orders_static_test.go` (189-272)
- Qualified: `TestTheSeamsWithVerbExemptionsAreEnumeratedAndArgued`
- Revision: `current`(a241 L3 편집 뒤 판, `source_sha256` 27eb4023fee02c8d…). 편집 전 AST 분기 열 `riiriiririrriirii` = 편집 뒤 `riiriiririrriirii`(같음).
- AST evidence: `ast.json` — AST branches 17 · returns 0
- Risk scan: `risk-pattern-report.md`

**역할.** 계좌 동사 예외를 가진 seam 은 모두 이 시험의 want 지도에 이름 · 철자별로 열거돼야 함을 잼(시험 함수).

**a241 편집.** a241 L3 편집: want 지도에 `"BuyLimit": {BuyLimit, BuyLimitDesk, Submit}` 한 칸(+ 주석). 분기 17 그대로.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `consoleCapabilities` | static_test.go 의 능력 목록 | 시험 소스 | 기존 그대로 |

불변식: BuyLimit seam 의 동사 예외는 세 철자뿐 — 더 생기면 B5 가 실패.

## Branches and early returns

Exact AST return positions: 없음

| Branch | Anchor | Condition | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `range at 212:2` | `for field, cap := range consoleCapabilities {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — 조건 · 본문 그대로(지도 리터럴의 칸만 더함) |
| B2 | `if at 213:3` | `if len(cap.VerbExemptions) == 0 {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — 조건 · 본문 그대로(지도 리터럴의 칸만 더함) |
| B3 | `if at 217:3` | `if !enumerated {` | 없음 | 지적 · 실패 문장 | BuyLimit 을 넣기 전 「carries verb exemptions and is not enumerated here」 로 실패했던 갈래 — `TestTheSeamsWithVerbExemptionsAreEnumeratedAndArgued` |
| B4 | `range at 223:3` | `for name, why := range cap.VerbExemptions {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — 조건 · 본문 그대로(지도 리터럴의 칸만 더함) |
| B5 | `if at 224:4` | `if !names[name] {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — 조건 · 본문 그대로(지도 리터럴의 칸만 더함) |
| B6 | `if at 228:4` | `if strings.TrimSpace(why) == "" {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — 조건 · 본문 그대로(지도 리터럴의 칸만 더함) |
| B7 | `range at 233:3` | `for name := range names {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — 조건 · 본문 그대로(지도 리터럴의 칸만 더함) |
| B8 | `if at 234:4` | `if _, ok := cap.VerbExemptions[name]; !ok {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — 조건 · 본문 그대로(지도 리터럴의 칸만 더함) |
| B9 | `range at 240:2` | `for field := range want {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — 조건 · 본문 그대로(지도 리터럴의 칸만 더함) |
| B10 | `if at 241:3` | `if len(consoleCapabilities[field].VerbExemptions) == 0 {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — 조건 · 본문 그대로(지도 리터럴의 칸만 더함) |
| B11 | `range at 251:2` | `for _, verb := range []string{"order", "conditional"} {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — 조건 · 본문 그대로(지도 리터럴의 칸만 더함) |
| B12 | `range at 253:3` | `for _, v := range mutationVerbs {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — 조건 · 본문 그대로(지도 리터럴의 칸만 더함) |
| B13 | `if at 254:4` | `if v == verb {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — 조건 · 본문 그대로(지도 리터럴의 칸만 더함) |
| B14 | `if at 258:3` | `if !found {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — 조건 · 본문 그대로(지도 리터럴의 칸만 더함) |
| B15 | `range at 264:2` | `for _, v := range accountVerbs {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — 조건 · 본문 그대로(지도 리터럴의 칸만 더함) |
| B16 | `if at 265:3` | `if v == "order" {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — 조건 · 본문 그대로(지도 리터럴의 칸만 더함) |
| B17 | `if at 269:2` | `if !found {` | 기존 그대로 | 기존 그대로 | 편집 밖 분기 — 조건 · 본문 그대로(지도 리터럴의 칸만 더함) |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| (없음) | 시험 함수 — 지도 · 목록만 읽음 | 없음 | AST |

## State mutations and fallbacks

- 없음.

## Safety conclusion

- Safe edit boundary: 지도 리터럴 한 칸.
- High-risk impact: no(시험 함수) — 단, 주문 seam 의 예외 철자가 늘면 이 시험이 잡음.
