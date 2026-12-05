# Function Logic Map: `givebackMarksFor`

- Source: `internal/app/engine/a218_giveback.go` (36-59)
- Qualified: `givebackMarksFor`
- Revision: `current` — 편집 후 판(a219 3.2 GREEN), `source_sha256` 7d7066d7dab2ac9b…
- AST evidence: `ast.json` — AST branches 5 · returns 4 · calls 5
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.

**역할.** 포지션 하나의 이번 관측에서 지난 눌림 임계(0.5 · 1.0 · 1.5 · 2.0%)를 냄 — 시장 거름(KR · US) → 무장(하한과 같은 함수) → 임계별 「관측가 ≤ watermark × 배율」.

**a219 편집 결과(3.2).** D1: B1 조건을 `err != nil || (market != clock.MarketKR && market != clock.MarketUS)` 로. D2: 시그니처에 `breakEven string`(at 앞), `trailingFloorWatermark(m, quote, breakEven, market)` 호출. 임계 순회 무편집.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `m.position.Market` | "kr" · "us" | journal positions.market | B1 → nil |
| `breakEven` | US: judge 와 같은 값(recordGivebackMarks 가 계산) · KR: 빈 값(안 읽음) | recordGivebackMarks | US 빈 · 깨진 값 → 무장 안 됨 → nil |
| `quote.Price` | 양의 decimal | givebackCycle.judged | 비교 오류 → 그 임계 건너뜀 |

불변식: 순수 함수. 무장 판정은 trailingFloorWatermark 하나.

## Branches and early returns

Exact AST return positions: 39:3, 43:3, 49:4, 58:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 38:2` | `if err != nil \|\| (market != clock.MarketKR && market != clock.MarketUS) {` | 원문 참조 | return(L39) | 시험 없음(본문 미실행) — 조건만 평가: `TestA218OnlyAToggledKRJudgementTakesTheFloor`, `TestA218GivebackMemoryIsCommittedOnlyAndPruned` |
| B2 | `if at 42:2` | `if err != nil \|\| !armed {` | 원문 참조 | return(L43) | taken: `TestA218GivebackMemoryIsCommittedOnlyAndPruned`, `TestA219USArmsOnlyFromTheBreakEvenMargin` 외 5 |
| B3 | `range at 46:2` | `for _, th := range givebackThresholds {` | 원문 참조 | — | taken: `TestA218OnlyAToggledKRJudgementTakesTheFloor`, `TestA218GivebackMemoryIsCommittedOnlyAndPruned` 외 9 |
| B4 | `if at 48:3` | `if err != nil {` | 원문 참조 | return(L49) | 시험 없음(본문 미실행) — 조건만 평가: `TestA218OnlyAToggledKRJudgementTakesTheFloor`, `TestA218GivebackMemoryIsCommittedOnlyAndPruned` |
| B5 | `if at 51:3` | `if cmp, err := riskcalc.CompareDecimal(quote.Price, limit); err != nil \|\| cmp > 0 {` | 원문 참조 | return(L58) | taken: `TestA218GivebackMarksRecordEachFirstCrossingOnce`, `TestA218GivebackFailureDoesNotTouchTheJudgement` 외 5 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `clock.ParseMarket` | 기계 열거(post-edit) | 원문 L37 참조 | AST L37 |
| `trailingFloorWatermark` | 기계 열거(post-edit) | 원문 L41 참조 | AST L41 |
| `exitpolicy.ScaledPrice` | 기계 열거(post-edit) | 원문 L47 참조 | AST L47 |
| `riskcalc.CompareDecimal` | 기계 열거(post-edit) | 원문 L51 참조 | AST L51 |
| `append` | 기계 열거(post-edit) | 원문 L54 참조 | AST L54 |

## State mutations and fallbacks

- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임(편집 전 판은 git 역사의 1.4 커밋).

## Safety conclusion

- Safe edit boundary: B1 조건식 + 시그니처 + 호출 인자.
- High-risk impact: 간접(정보성 동반 표 — 판정 · 발의에 영향 0).
