# Function Logic Map: `ExitObserver.applyFloor`

- Source: `internal/app/engine/exitloop.go` (1853-1905)
- Qualified: `ExitObserver.applyFloor`
- Revision: `current` — 편집 전 판(Go 소스 = base `c95e5c8dc` 와 같은 바이트 — HEAD d0bcd2df7 의 Go 차이는 새 증거 시험 파일 넷뿐), `source_sha256` 6d6d35fe1d9f80d1…
- AST evidence: `ast.json` — AST branches 7 · returns 8 · calls 14
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** RECONCILE 확정 하한으로 청산 수량을 줄임(호출자 `submit` L1578 하나 — rg 실측). Floor nil 이면 그대로(B1) → `ConfirmedFloor` 오류면 "0" · capped(B2, a091 0 주 보고) → 하한이 적용되지 않으면 그대로(B3) → 비교 산술 실패(B4) → 하한 ≥ 수량이면 그대로(B5) → 잔여 산술 실패(B6) → 하한 0 이면 0 주 보고(B7) → 부분 캡 경보(normal `exit.proposal_capped`) 후 하한.

**a225 편집 예정(design · edit-surface).** Manager r2 Q1(b) · design D6: 「확정 하한이 적용된(`applies`) 제출에서는 a225 상한을 쓰지 않고 기억만 지운다」 — 지금 반환값 (수량, capped, err) 로는 「적용됐지만 하한 ≥ 수량」(B5 갈래)을 「적용 안 됨」(B1 · B3)과 가를 수 없음. 그래서 반환값에 `applies bool` 하나를 더함(반환 문장만 바꿈 — 분기 · 조건 · 부작용 무편집). applies = ConfirmedFloor 가 적용을 말했거나 오류였음(B2 — 하한을 세우지 못한 RECONCILE 도 적용으로 봄, 「0」 을 돌려주므로 a225 와 무관).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `quantity` | 판정 수량(평문 십진) | submit 인자 | — |
| `o.opts.Floor` | nil 또는 FloorSource | ExitObserverOptions.Floor(생산: `exitSideFloor`) | nil 이면 applies=false |

불변식: 반환 수량 · capped · 경보 · 0 주 보고는 편집 전과 같음(a091 「applyFloor 의 반환값은 이 파일이 생기기 전과 같음」 문장과 같은 규칙). 새 반환값은 판독만.

## Branches and early returns

Exact AST return positions: 1855:3, 1865:3, 1868:3, 1872:3, 1875:3, 1879:3, 1886:3, 1904:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 1854:2` | `if o.opts.Floor == nil {` | 원문 참조(편집 전) | return(L1855) | taken: `TestNoFloorSourceCapsNothing`, `TestA197AnExternalBuyIsCancelledAtTheCycleEndAndTheStopFollows` 외 28 |
| B2 | `if at 1858:2` | `if err != nil {` | 원문 참조(편집 전) | return(L1865) | taken: `TestAFloorThatCannotBeComputedSellsNothing`, `TestA091AFloorThatCannotBeComputedIsTheSameReport` 외 12 |
| B3 | `if at 1867:2` | `if !applies {` | 원문 참조(편집 전) | return(L1868) | taken: `TestAFailedObservationHoldsTheJudgement`, `TestABaselineBreachProposesTheWholePosition` 외 65 |
| B4 | `if at 1871:2` | `if err != nil {` | 원문 참조(편집 전) | return(L1872) | taken: `TestA129DEveryOtherOutcomeLeavesOneLineAfterItsRelease` |
| B5 | `if at 1874:2` | `if cmp >= 0 {` | 원문 참조(편집 전) | return(L1875) | 시험 없음(본문 미실행) — 조건만 평가: `TestTheConfirmedFloorCapsTheLiquidation`, `TestAZeroFloorSubmitsNothingAndLeavesTheLevelProposable` |
| B6 | `if at 1878:2` | `if err != nil {` | 원문 참조(편집 전) | return(L1879) | 시험 없음(본문 미실행) — 조건만 평가: `TestTheConfirmedFloorCapsTheLiquidation`, `TestAZeroFloorSubmitsNothingAndLeavesTheLevelProposable` |
| B7 | `if at 1881:2` | `if isZeroQuantity(floor.Quantity) {` | 원문 참조(편집 전) | return(L1886) | taken: `TestAZeroFloorSubmitsNothingAndLeavesTheLevelProposable`, `TestA129DEveryOtherOutcomeLeavesOneLineAfterItsRelease` 외 9 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `o.opts.Floor.ConfirmedFloor` | 기계 열거(pre-edit) | 원문 L1857 참조 | AST L1857 |
| `o.reportZeroFloor` | 기계 열거(pre-edit) | 원문 L1862 참조 | AST L1862 |
| `classifyZero` | 기계 열거(pre-edit) | 원문 L1863 참조 | AST L1863 |
| `riskcalc.CompareDecimal` | 기계 열거(pre-edit) | 원문 L1870 참조 | AST L1870 |
| `fmt.Errorf` | 기계 열거(pre-edit) | 원문 L1872 참조 | AST L1872 |
| `riskcalc.SubDecimal` | 기계 열거(pre-edit) | 원문 L1877 참조 | AST L1877 |
| `isZeroQuantity` | 기계 열거(pre-edit) | 원문 L1881 참조 | AST L1881 |
| `o.alert` | 기계 열거(pre-edit) | 원문 L1888 참조 | AST L1888 |
| `string` | 기계 열거(pre-edit) | 원문 L1890 참조 | AST L1890 |
| `o.label` | 기계 열거(pre-edit) | 원문 L1891 참조 | AST L1891 |
| `fmt.Sprintf` | 기계 열거(pre-edit) | 원문 L1892 참조 | AST L1892 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a225 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: 시그니처의 반환값 하나 · return 문장 8 곳의 값 하나. 분기 조건 무편집.
- High-risk impact: 간접(a225 상한을 쓸지 가르는 신호).
