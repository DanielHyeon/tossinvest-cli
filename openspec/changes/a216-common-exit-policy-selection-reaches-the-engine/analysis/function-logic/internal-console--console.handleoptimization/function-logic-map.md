# Function Logic Map: `Console.handleOptimization`

- Source: `internal/console/optimization.go` (65-119)
- Qualified: `Console.handleOptimization`
- Revision: `current`(편집 뒤 판, `source_sha256` 6765f7804818dcd7…). 편집 전 판은 이 번들의 git 이력(커밋 3a84d9cd0 · 06fba27bc · cb92585fe)
- AST evidence: `ast.json` — AST branches 12 · returns 1 · calls 31
- Risk scan: `risk-pattern-report.md`

**역할.** `GET /optimization` 화면 조립: 카테고리 → config 원문 읽기(`ExitPolicies.Load`) → 이력 스냅숏(`Optimization.Read`) → 공통 정책 세 값 채우기(`fillCommonPolicy`) → 보호 상태 → 렌더. 읽기 전용.

**a216 편집.** 편집함(D3): 인라인 선택 식(옛 B10 · B11 — 이력 desired 우선)을 지우고 `c.fillCommonPolicy(r.Context(), &page)` 한 줄로 — 타일 선택 = config, 버튼 비활성 = 이력 desired, 필드 행의 다음 기동 값 · 엔진 값, 쌍 단위 안내, floor-only 한 줄.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `r.Method` | GET · HEAD | HTTP | B1 → 405 |
| `category` | 등록 카테고리 또는 빈 값 | 질의 | B3 → 개요 + 경고 |
| `c.opts.ExitPolicies` | nil 또는 seam | Options | nil → fillCommonPolicy 가 「알 수 없음 — config seam 미배선」 |
| `c.opts.Optimization` | nil 또는 commander | Options | Read 오류 → `LifecycleErr`, 이력 desired 모름 |
| `c.opts.PositionPolicies` | nil 또는 commander(Runtime 만 씀) | Options | nil → 엔진 값 「알 수 없음」 |

불변식: 쓰기 seam 호출 0. 선택 표시의 출처는 config 하나(`selectedCommonPolicy`), 이력 desired 는 버튼 비활성에만.

## Branches and early returns

Exact AST return positions: 70:3

| Branch | Anchor | Condition | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 66:2` | GET·HEAD 아님 | Allow 헤더 | return(70) 405 | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/internal-console--console.handleoptimization.json`) |
| B2 | `if at 73:2` | category 빈 값 | known=true | — | `TestOptimizationCategoryOrderMobileTouchFocusAndCSP` · `TestOptimizationDOMHasNoArbitraryInputAndSubmitsOnlyOwnerOptions` 외 3 |
| B3 | `if at 80:2` | 모르는 카테고리 | Warning | — | `TestOptimizationUnknownCategoryFallsBackToOverviewWithoutMutation` |
| B4 | `if at 86:2` | ExitPolicies 배선됨 | Load | — | `TestA216ApplySavesTheConfigExactlyOnce` · `TestA216NoticesFollowThePairwiseTruthTable` 외 8 |
| B5 | `if at 88:3` | Load 오류 | LegacyLoadErr | — | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/internal-console--console.handleoptimization.json`) |
| B6 | `else at 90:10` | Load 성공 | LegacyCurrent | — | `TestA216TilesSelectTheConfigAndDisableTheHistoryChoice`(else 갈래 — 커버리지 블록 경계상 다음 문장으로 셈, 손으로 정정) |
| B7 | `if at 94:2` | Optimization 배선됨 | Read | — | `TestA216ApplySavesTheConfigExactlyOnce` · `TestA216NoticesFollowThePairwiseTruthTable` 외 26 |
| B8 | `if at 96:3` | Read 오류 | LifecycleErr | — | `TestOptimizationCategorySummaryFailsClosedForUnavailableLifecycle` · `TestOptimizationLoadingModelIsServerBlockingAndReadFailureIsFailClosed` |
| B9 | `else at 98:10` | Read 성공 | Snapshot · Fields … | — | `TestA216TilesSelectTheConfigAndDisableTheHistoryChoice`(else 갈래 — 손으로 정정) |
| B10 | `if at 109:2` | Protections 배선됨 | List | — | `TestExitProtectionCurrentRowUsesOnlyOpaqueActionAndCheckbox` · `TestExitProtectionWeakeningPreviewRequiresCheckboxAndThreeSeconds` |
| B11 | `if at 112:3` | List 오류 | ProtectionLoadErr | — | 시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/internal-console--console.handleoptimization.json`) |
| B12 | `else at 114:10` | List 성공 | Protections | — | `TestExitProtectionCurrentRowUsesOnlyOpaqueActionAndCheckbox`(else 갈래 — 손으로 정정) |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `c.opts.ExitPolicies.Load` | config 원문(trim 은 fillCommonPolicy) | 오류 = LegacyLoadErr | AST 87 |
| `c.opts.Optimization.Read` | 이력 | 오류 = LifecycleErr | AST 95 |
| `c.fillCommonPolicy` | a216 세 값 · 타일 · 안내(엔진 Runtime 읽기 포함) | 모름은 「알 수 없음」 문구 | AST 108 |
| `c.opts.Protections.List` | 보호 행 | 오류 = ProtectionLoadErr | AST 111 |

## State mutations and fallbacks

- 상태 변경 없음(읽기). 엔진 Runtime 읽기는 DB 무접촉(a081 캐시 문서).

## Safety conclusion

- 경계: 선택 식 한 곳만 교체.
- High-risk impact: 표시(운영자가 엔진 값으로 오인하던 이력 desired 를 config · 엔진 값과 구분).
