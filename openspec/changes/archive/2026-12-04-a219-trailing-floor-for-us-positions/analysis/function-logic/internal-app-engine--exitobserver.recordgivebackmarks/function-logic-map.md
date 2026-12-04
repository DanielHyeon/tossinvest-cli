# Function Logic Map: `ExitObserver.recordGivebackMarks`

- Source: `internal/app/engine/a218_giveback.go` (73-128)
- Qualified: `ExitObserver.recordGivebackMarks`
- Revision: `current` — 편집 후 판(a219 3.2 GREEN), `source_sha256` 7d7066d7dab2ac9b…
- AST evidence: `ast.json` — AST branches 15 · returns 3 · calls 17
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.

**역할.** ObserveOnce 맨 마지막 defer: 토글 · 핸들 확인 → recover → 이번 주기 관리 목록 중 판정에 들어갔고 거절되지 않은 포지션마다 (US 면 본전 계산) givebackMarksFor → 기억 안 한 임계만 전용 핸들로 한 tx → 커밋 뒤에만 기억.

**a219 편집 결과(3.2).** D2(r1 P2-1 처분): 관측 시각 뒤 · givebackMarksFor 앞에 새 갈래 둘 — `ParseMarket` 이 US 면 `o.breakEven(m)`(Costs 모형 순수 계산 — 브로커 호출 0, judge 와 같은 입력), 실패하면 그 포지션 `continue`. KR(과 시장 파싱 실패)은 본전을 계산하지 않고 빈 값을 넘김. givebackMarksFor 호출에 본전 인자. judged 타입 · 시그니처 무변.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `g.judged[id]` | 판정이 쓴 시세 | ObserveOnce L582 | → 건너뜀 |
| `o.refused[id]` | 이번(또는 앞) 판정 거절 래치 | alertRefused(exitloop.go:1954) | → 건너뜀 |
| 본전(US 만) | judge 와 같은 값 | o.breakEven(m) | 실패 → 그 포지션 기록 없음 · 다른 포지션 무영향(TestA219GivebackComputesEachUSBreakEvenOnly) |

불변식: 판정 · 발의 뒤(맨 마지막 defer), 실패 · 패닉은 이 함수 안에서 거둠, 메모리는 커밋 뒤에만. KR 은 본전을 계산하지 않음(수량 "" KR 도 4 행 — 시험 8).

## Branches and early returns

Exact AST return positions: 75:3, 118:3, 122:3

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 74:2` | `if !o.opts.TrailingFloor \|\| o.opts.GivebackMarks == nil \|\| g == nil \|\| g.states == nil {` | 원문 참조 | return(L75) | taken: `TestA218TriggerBoundaryRaisesToTheBreakEven`, `TestA218FloorTracksTheStoredHighWater` 외 74 |
| B2 | `if at 78:3` | `if recover() != nil {` | 원문 참조 | — | taken: `TestA218GivebackFailureLinesAreClassedAndBounded`, `TestA218GivebackFailureDoesNotTouchTheJudgement` |
| B3 | `if at 82:2` | `if o.givebackMarked == nil {` | 원문 참조 | — | taken: `TestA218GivebackMemoryIsCommittedOnlyAndPruned`, `TestA218GivebackMarksOnlyWhatWasJudged` 외 7 |
| B4 | `range at 87:2` | `for _, m := range g.states {` | 원문 참조 | — | taken: `TestA218GivebackMemoryIsCommittedOnlyAndPruned`, `TestA218GivebackMarksOnlyWhatWasJudged` 외 7 |
| B5 | `if at 91:3` | `if !judged \|\| m.identityErr != nil \|\| o.refused[m.position.ID] {` | 원문 참조 | — | taken: `TestA218GivebackMarksOnlyWhatWasJudged` |
| B6 | `if at 95:3` | `if observedAt.IsZero() {` | 원문 참조 | — | taken: `TestA218GivebackMemoryIsCommittedOnlyAndPruned`, `TestA218GivebackMarksOnlyWhatWasJudged` 외 2 |
| B7 | `if at 101:3` | `if market, err := clock.ParseMarket(m.position.Market); err == nil && market == clock.MarketUS {` | 원문 참조 | — | taken: `TestA219GivebackComputesEachUSBreakEvenOnly`, `TestA219USGivebackMarksStartOnlyAfterArming` 외 2 |
| B8 | `if at 102:4` | `if breakEven, err = o.breakEven(m); err != nil {` | 원문 참조 | — | taken: `TestA219GivebackComputesEachUSBreakEvenOnly` |
| B9 | `range at 106:3` | `for _, mark := range givebackMarksFor(m, quote, breakEven, observedAt) {` | 원문 참조 | — | taken: `TestA218GivebackMemoryIsCommittedOnlyAndPruned`, `TestA218GivebackMarksOnlyWhatWasJudged` 외 7 |
| B10 | `if at 107:4` | `if !o.givebackMarked[givebackKeyOf(mark)] {` | 원문 참조 | — | taken: `TestA218GivebackMemoryIsCommittedOnlyAndPruned`, `TestA218GivebackMarksOnlyWhatWasJudged` 외 7 |
| B11 | `range at 112:2` | `for key := range o.givebackMarked {` | 원문 참조 | — | taken: `TestA218GivebackMemoryIsCommittedOnlyAndPruned`, `TestA218GivebackMarksRecordEachFirstCrossingOnce` 외 1 |
| B12 | `if at 113:3` | `if !managedNow[key.position] {` | 원문 참조 | — | taken: `TestA218GivebackMemoryIsCommittedOnlyAndPruned` |
| B13 | `if at 117:2` | `if len(fresh) == 0 {` | 원문 참조 | return(L118) | taken: `TestA218GivebackMemoryIsCommittedOnlyAndPruned`, `TestA218GivebackMarksOnlyWhatWasJudged` 외 4 |
| B14 | `if at 120:2` | `if err := o.opts.GivebackMarks.Record(ctx, fresh); err != nil {` | 원문 참조 | return(L122) | taken: `TestA218GivebackMemoryIsCommittedOnlyAndPruned`, `TestA218GivebackMarksOnlyWhatWasJudged` 외 2 |
| B15 | `range at 125:2` | `for _, mark := range fresh {` | 원문 참조 | — | taken: `TestA218GivebackMemoryIsCommittedOnlyAndPruned`, `TestA218GivebackMarksRecordEachFirstCrossingOnce` 외 4 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `<call: 함수 리터럴>` | 기계 열거(post-edit) | 원문 L77 참조 | AST L77 |
| `recover` | 기계 열거(post-edit) | 원문 L78 참조 | AST L78 |
| `o.givebackFailed` | 기계 열거(post-edit) | 원문 L79 참조 | AST L79 |
| `make` | 기계 열거(post-edit) | 원문 L85 참조 | AST L85 |
| `len` | 기계 열거(post-edit) | 원문 L85 참조 | AST L85 |
| `observedAt.IsZero` | 기계 열거(post-edit) | 원문 L95 참조 | AST L95 |
| `clock.ParseMarket` | 기계 열거(post-edit) | 원문 L101 참조 | AST L101 |
| `o.breakEven` | 기계 열거(post-edit) | 원문 L102 참조 | AST L102 |
| `givebackMarksFor` | 기계 열거(post-edit) | 원문 L106 참조 | AST L106 |
| `givebackKeyOf` | 기계 열거(post-edit) | 원문 L107 참조 | AST L107 |
| `append` | 기계 열거(post-edit) | 원문 L108 참조 | AST L108 |
| `delete` | 기계 열거(post-edit) | 원문 L114 참조 | AST L114 |
| `o.opts.GivebackMarks.Record` | 기계 열거(post-edit) | 원문 L120 참조 | AST L120 |
| `journal.GivebackFailureClass` | 기계 열거(post-edit) | 원문 L121 참조 | AST L121 |

## State mutations and fallbacks

- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임(편집 전 판은 git 역사의 1.4 커밋).

## Safety conclusion

- Safe edit boundary: 관측 시각 뒤 · givebackMarksFor 앞의 본전 갈래와 호출 인자.
- High-risk impact: 간접(판정 tx 밖 정보성 기록).
