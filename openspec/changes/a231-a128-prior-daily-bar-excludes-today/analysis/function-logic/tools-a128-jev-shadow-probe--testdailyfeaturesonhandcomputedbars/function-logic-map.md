# Function Logic Map: `TestDailyFeaturesOnHandComputedBars`

- Source: `tools/a128-jev-shadow-probe/features_test.go` (126-150)
- Qualified function: `TestDailyFeaturesOnHandComputedBars` (시험 함수)
- Revision: `current` (편집 뒤 = 적대 리뷰 r1 N3 반영 워킹트리(편집 전 AST 는 `analysis/ast-evidence/base/` — 편집 직전 생성, 함수 본문은 base 와 같음), `source_sha256` 33e059ee41b7f839…)
- AST evidence: `ast.json` — AST branches 2, 반환 0
- Risk scan: `risk-pattern-report.md`
- 편집: 세 `dailyFeatures` 호출의 둘째 인자를 `at(9, 0)` → `localDayStart(at(9, 0), kst)`(새 의미 = 오늘 현지 00:00)로, 주석 한 줄. 기대값 불변 — 픽스처의 오늘 봉 09:00 KST 는 00:00 경계보다 늦어 빠지고 앞날 09:00 봉은 들어감.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `dailyFixture()` | 직전 21 거래일 09:00 KST + 오늘 09:00 + 시각 없는 봉 | 이 시험 | 단언 실패 → t.Fatalf · sameFloat |

불변식: 손 계산 기대값(21 봉, 마지막 10-06, 수익률 · 고저 · 거래량).

## Branches and early returns

| Branch | Condition | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|
| B1 | `if at 130:2` `if got.PriorBars != 21 \|\| got.LastPriorBarAt != "2026-10-06T00:00:00Z" {` | t.Fatalf | 없음 | `TestDailyFeaturesOnHandComputedBars` |
| B2 | `if at 147:2` `if empty.PriorBars != 0 \|\| empty.Return1dPct != nil \|\| empty.High20d != nil {` | t.Fatalf | 없음 | `TestDailyFeaturesOnHandComputedBars` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `dailyFeatures` · `localDayStart` | 대상 · 경계 | 순수 | AST |
| `dailyFixture` · `sameFloat` · `fp` · `at` · `t.*` | 픽스처 · 단언 | — | AST |

## State mutations and fallbacks

- 없음(시험).

## Safety conclusion

- Safe edit boundary: 호출 인자만 — 단언 불변.
- High-risk impact: no — 시험.
