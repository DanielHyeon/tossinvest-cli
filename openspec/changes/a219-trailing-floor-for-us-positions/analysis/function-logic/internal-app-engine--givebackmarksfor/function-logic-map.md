# Function Logic Map: `givebackMarksFor`

- Source: `internal/app/engine/a218_giveback.go` (35-57)
- Qualified: `givebackMarksFor`
- Revision: `current` — 편집 전 판(Go 소스 = base `2a7fa2cad` 와 같은 바이트), `source_sha256` a551817fded932dc…
- AST evidence: `ast.json` — AST branches 5 · returns 4 · calls 5
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** 포지션 하나의 이번 관측에서 지난 눌림 임계(0.5 · 1.0 · 1.5 · 2.0%)를 냄 — 시장 거름(KR) → 무장 → 임계별 「관측가 ≤ watermark × 배율」.

**a219 편집 예정(design · edit-surface).** D1: B1(L36) 의 `market != clock.MarketKR` 를 「KR 도 US 도 아님」 으로. D2: 시그니처에 `breakEven string` 을 더하고 L39 호출에 `breakEven` · `market` 을 넘김. B2~B5 무편집.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `m.position.Market` | "kr" · "us" | journal positions.market | B1 → nil |
| (새) `breakEven` | US: judge 와 같은 값(recordGivebackMarks 가 계산) · KR: 빈 값(안 읽음) | recordGivebackMarks | US 빈 · 깨진 값 → 무장 안 됨 → nil |
| `quote.Price` | 양의 decimal | givebackCycle.judged | B5 비교 오류 → 그 임계 건너뜀 |

불변식: 순수 함수. 무장 판정은 trailingFloorWatermark 하나.

## Branches and early returns

Exact AST return positions: 37:3, 41:3, 47:4, 56:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 36:2` | `if market, err := clock.ParseMarket(m.position.Market); err != nil \|\| market != clock.MarketKR {` | 원문 참조(편집 전) | return(L37) | taken: `TestA218OnlyAToggledKRJudgementTakesTheFloor` |
| B2 | `if at 40:2` | `if err != nil \|\| !armed {` | 원문 참조(편집 전) | return(L41) | taken: `TestA218GivebackMemoryIsCommittedOnlyAndPruned` |
| B3 | `range at 44:2` | `for _, th := range givebackThresholds {` | 원문 참조(편집 전) | — | taken: `TestA218OnlyAToggledKRJudgementTakesTheFloor`, `TestA218GivebackMemoryIsCommittedOnlyAndPruned` 외 4 |
| B4 | `if at 46:3` | `if err != nil {` | 원문 참조(편집 전) | return(L47) | 시험 없음(본문 미실행) — 조건만 평가: `TestA218OnlyAToggledKRJudgementTakesTheFloor`, `TestA218GivebackMemoryIsCommittedOnlyAndPruned` |
| B5 | `if at 49:3` | `if cmp, err := riskcalc.CompareDecimal(quote.Price, limit); err != nil \|\| cmp > 0 {` | 원문 참조(편집 전) | return(L56) | taken: `TestA218GivebackMarksRecordEachFirstCrossingOnce`, `TestA218GivebackFailureDoesNotTouchTheJudgement` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `clock.ParseMarket` | 기계 열거(pre-edit) | 원문 L36 참조 | AST L36 |
| `trailingFloorWatermark` | 기계 열거(pre-edit) | 원문 L39 참조 | AST L39 |
| `exitpolicy.ScaledPrice` | 기계 열거(pre-edit) | 원문 L45 참조 | AST L45 |
| `riskcalc.CompareDecimal` | 기계 열거(pre-edit) | 원문 L49 참조 | AST L49 |
| `append` | 기계 열거(pre-edit) | 원문 L52 참조 | AST L52 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a219 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: B1 조건식 한 항 + 시그니처 + L39 호출 인자.
- High-risk impact: 간접(정보성 동반 표 — 판정 · 발의에 영향 0).
