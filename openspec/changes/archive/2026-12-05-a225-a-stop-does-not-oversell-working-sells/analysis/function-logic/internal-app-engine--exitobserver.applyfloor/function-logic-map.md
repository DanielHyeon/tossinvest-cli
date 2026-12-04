# Function Logic Map: `ExitObserver.applyFloor`

- Source: `internal/app/engine/exitloop.go` (1890-1942)
- Qualified: `ExitObserver.applyFloor`
- Revision: `current` — 편집 후 판(a225 3.1 RED · 3.2 GREEN — freeze `8924b229e` 기준), `source_sha256` 74a7d712cbd43445…
- AST evidence: `ast.json` — AST branches 7 · returns 8 · calls 14
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.

**역할.** RECONCILE 확정 하한으로 청산 수량을 줄임(호출자 `submit` L1578 하나 — rg 실측). Floor nil 이면 그대로(B1) → `ConfirmedFloor` 오류면 "0" · capped(B2, a091 0 주 보고) → 하한이 적용되지 않으면 그대로(B3) → 비교 산술 실패(B4) → 하한 ≥ 수량이면 그대로(B5) → 잔여 산술 실패(B6) → 하한 0 이면 0 주 보고(B7) → 부분 캡 경보(normal `exit.proposal_capped`) 후 하한.

**a225 편집 결과(3.1 · 3.2).** 3.2: 반환값에 `applies bool`(넷째)을 더함 — return 8 곳의 값만: Floor nil · 적용 안 됨 → false, ConfirmedFloor 오류 · 적용 이후 갈래 → true. 분기 · 조건 · 경보 · 0 주 보고 무편집. 호출자 submit 하나.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `quantity` | 판정 수량(평문 십진) | submit 인자 | — |
| `o.opts.Floor` | nil 또는 FloorSource | ExitObserverOptions.Floor(생산: `exitSideFloor`) | nil 이면 applies=false |

불변식: 반환 수량 · capped · 경보 · 0 주 보고는 편집 전과 같음(a091 「applyFloor 의 반환값은 이 파일이 생기기 전과 같음」 문장과 같은 규칙). 새 반환값은 판독만.

## Branches and early returns

Exact AST return positions: 1892:3, 1902:3, 1905:3, 1909:3, 1912:3, 1916:3, 1923:3, 1941:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 1891:2` | `if o.opts.Floor == nil {` | 원문 참조 | return(L1892) | taken: `TestNoFloorSourceCapsNothing`, `TestA197AnExternalBuyIsCancelledAtTheCycleEndAndTheStopFollows` 외 28 |
| B2 | `if at 1895:2` | `if err != nil {` | 원문 참조 | return(L1902) | taken: `TestAFloorThatCannotBeComputedSellsNothing`, `TestA091AFloorThatCannotBeComputedIsTheSameReport` 외 12 |
| B3 | `if at 1904:2` | `if !applies {` | 원문 참조 | return(L1905) | taken: `TestAFailedObservationHoldsTheJudgement`, `TestABaselineBreachProposesTheWholePosition` 외 101 |
| B4 | `if at 1908:2` | `if err != nil {` | 원문 참조 | return(L1909) | taken: `TestA129DEveryOtherOutcomeLeavesOneLineAfterItsRelease` |
| B5 | `if at 1911:2` | `if cmp >= 0 {` | 원문 참조 | return(L1912) | taken: `TestA225TheConfirmedFloorWinsOverTheSellableCap` |
| B6 | `if at 1915:2` | `if err != nil {` | 원문 참조 | return(L1916) | 시험 없음(본문 미실행) — 조건만 평가: `TestTheConfirmedFloorCapsTheLiquidation`, `TestAZeroFloorSubmitsNothingAndLeavesTheLevelProposable` |
| B7 | `if at 1918:2` | `if isZeroQuantity(floor.Quantity) {` | 원문 참조 | return(L1923) | taken: `TestAZeroFloorSubmitsNothingAndLeavesTheLevelProposable`, `TestA129DEveryOtherOutcomeLeavesOneLineAfterItsRelease` 외 9 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `o.opts.Floor.ConfirmedFloor` | 기계 열거(post-edit) | 원문 L1894 참조 | AST L1894 |
| `o.reportZeroFloor` | 기계 열거(post-edit) | 원문 L1899 참조 | AST L1899 |
| `classifyZero` | 기계 열거(post-edit) | 원문 L1900 참조 | AST L1900 |
| `riskcalc.CompareDecimal` | 기계 열거(post-edit) | 원문 L1907 참조 | AST L1907 |
| `fmt.Errorf` | 기계 열거(post-edit) | 원문 L1909 참조 | AST L1909 |
| `riskcalc.SubDecimal` | 기계 열거(post-edit) | 원문 L1914 참조 | AST L1914 |
| `isZeroQuantity` | 기계 열거(post-edit) | 원문 L1918 참조 | AST L1918 |
| `o.alert` | 기계 열거(post-edit) | 원문 L1925 참조 | AST L1925 |
| `string` | 기계 열거(post-edit) | 원문 L1927 참조 | AST L1927 |
| `o.label` | 기계 열거(post-edit) | 원문 L1928 참조 | AST L1928 |
| `fmt.Sprintf` | 기계 열거(post-edit) | 원문 L1929 참조 | AST L1929 |

## State mutations and fallbacks

- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임(편집 전 판은 git 역사의 1.4 커밋 06ad0d814 · 2.1 커밋 1c64bc1e3).

## Safety conclusion

- Safe edit boundary: 시그니처의 반환값 하나 · return 문장 8 곳의 값 하나. 분기 조건 무편집.
- High-risk impact: 간접(a225 상한을 쓸지 가르는 신호).
