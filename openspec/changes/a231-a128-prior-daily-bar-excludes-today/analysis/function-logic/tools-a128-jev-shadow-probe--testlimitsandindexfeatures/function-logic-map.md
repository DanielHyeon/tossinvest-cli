# Function Logic Map: `TestLimitsAndIndexFeatures`

- Source: `tools/a128-jev-shadow-probe/features_test.go` (152-177)
- Qualified function: `TestLimitsAndIndexFeatures` (시험 함수)
- Revision: `current` (편집 뒤 = a231 GREEN 워킹트리(편집 전 AST 는 `analysis/ast-evidence/base/` · 커밋 e019faa09), `source_sha256` 33e059ee41b7f839…)
- AST evidence: `ast.json` — AST branches 4, 반환 0
- Risk scan: `risk-pattern-report.md`
- 편집: 두 `indexFeatures` 호출에 새 인자 `localDayStart(at(9, 0), kst)` 를 넘김. 기대값 불변(09:00 표기 픽스처는 두 경계에서 같은 답).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| 픽스처 | 지수 일봉 09:00 KST 2 · 1분봉 2 | 이 시험 | 단언 실패 → t.Fatal/Errorf |

불변식: 가격제한폭 · 지수 특징의 손 계산 기대값.

## Branches and early returns

| Branch | Condition | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|
| B1 | `if at 155:2` `if limits == nil \|\| limits.UpperLimit != 130 \|\| limits.LowerLimit != 70 {` | t.Fatalf | 없음 | `TestLimitsAndIndexFeatures` |
| B2 | `if at 160:2` `if priceLimitFeatures(domain.PriceLimits{}, 100) != nil {` | t.Fatal | 없음 | `TestLimitsAndIndexFeatures` |
| B3 | `if at 168:2` `if index.Symbol != "KOSPI" \|\| index.Last != 2600 {` | t.Fatalf | 없음 | `TestLimitsAndIndexFeatures` |
| B4 | `if at 174:2` `if bare.ChangeTodayPct != nil \|\| bare.Change30mPct != nil {` | t.Fatalf | 없음 | `TestLimitsAndIndexFeatures` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `indexFeatures` · `priceLimitFeatures` | 대상 | 순수 | AST |
| `sameFloat` · `fp` · `at` · `t.*` | 단언 · 픽스처 | — | AST |

## State mutations and fallbacks

- 없음(시험).

## Safety conclusion

- Safe edit boundary: 호출 인자만 — 단언 불변.
- High-risk impact: no — 시험.
