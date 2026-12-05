# Function Logic Map: `ExitObserver.recordGivebackMarks`

- Source: `internal/app/engine/a218_giveback.go` (73-128)
- Qualified: `ExitObserver.recordGivebackMarks`
- Revision: `current` — 편집 후 판(a223 3.2 GREEN `3d6ec4725`), `source_sha256` 08f06f2ab7f5c15d…
- AST evidence: `ast.json` — AST branches 15 · returns 3 · calls 17
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.

**역할.** a218 눌림 기록(ObserveOnce 의 마지막 defer): 토글 거짓 · 핸들 없음 · 작업 집합 없음이면 쓰기 0(B1), 주기 안 판정된 포지션마다 판정 안 됨 · 신원 오류 · refused 래치면 건너뜀, US 면 `o.breakEven(m)` 으로 본전을 다시 계산해 무장 여유(본전 × 1.007)를 `givebackMarksFor` 에 넘김(실패면 그 포지션 건너뜀), 새 눌림 첫 통과만 모아 한 번에 `GivebackMarks.Record`, 성공 뒤에만 메모리에 더함.

**a223 편집 결과(3.2).** r1 P3-2: 본문 안 주석 한 줄에서 「수량」 을 빼고 「시장 · 진입가, 수량 1 기준 — a223 D1」 로 고침. 실행문 · 분기 · 호출 무편집(분기 15 · 반환 · 호출 좌표 편집 전과 같음). 본전 값 정의 변화의 효과(US 무장 여유가 수량과 무관해짐)는 `breakEven` 번들 몫.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `g.states` · `g.judged` | 이번 주기 작업 집합 · 판정한 시세 | ObserveOnce(같은 주기) | nil 이면 B1 return |
| `m.position.Market` | `kr` · `us` | journal.Position | 해석 실패 · KR → 본전 계산 안 함(빈 문자열) |
| `o.breakEven(m)` 결과 | 양의 십진 문자열(수량 1 기준) | ExitObserver.breakEven(같은 패키지) | 오류 → 그 포지션 continue |

불변식: 토글 거짓이면 쓰기 0(a218 이전 동작). 기록 실패 · panic 은 판정 · 주문 경로에 닿지 않음(전용 핸들 · recover).

## Branches and early returns

Exact AST return positions: 75:3, 118:3, 122:3

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 74:2` | `if !o.opts.TrailingFloor \|\| o.opts.GivebackMarks == nil \|\| g == nil \|\| g.states == nil {` | 원문 참조 | return(L75) | taken: `TestA220OneRCrossingKeepsJudging`, `TestA220ManualSellsInTheSameStageKeepJudging` 외 25 |
| B2 | `if at 78:3` | `if recover() != nil {` | 원문 참조 | — | taken: `TestA218GivebackFailureDoesNotTouchTheJudgement`, `TestA218GivebackFailureLinesAreClassedAndBounded` |
| B3 | `if at 82:2` | `if o.givebackMarked == nil {` | 원문 참조 | — | taken: `TestA218GivebackMarksRecordEachFirstCrossingOnce`, `TestA218GivebackFailureDoesNotTouchTheJudgement` 외 7 |
| B4 | `range at 87:2` | `for _, m := range g.states {` | 원문 참조 | — | taken: `TestA218GivebackMarksRecordEachFirstCrossingOnce`, `TestA218GivebackFailureDoesNotTouchTheJudgement` 외 7 |
| B5 | `if at 91:3` | `if !judged \|\| m.identityErr != nil \|\| o.refused[m.position.ID] {` | 원문 참조 | — | taken: `TestA218GivebackMarksOnlyWhatWasJudged` |
| B6 | `if at 95:3` | `if observedAt.IsZero() {` | 원문 참조 | — | taken: `TestA218GivebackMemoryIsCommittedOnlyAndPruned`, `TestA218GivebackMarksOnlyWhatWasJudged` 외 2 |
| B7 | `if at 101:3` | `if market, err := clock.ParseMarket(m.position.Market); err == nil && market == clock.MarketUS {` | 원문 참조 | — | taken: `TestA219USGivebackMarksStartOnlyAfterArming`, `TestA219OffLeavesUSPositionsAlone` 외 2 |
| B8 | `if at 102:4` | `if breakEven, err = o.breakEven(m); err != nil {` | 원문 참조 | — | taken: `TestA219GivebackComputesEachUSBreakEvenOnly` |
| B9 | `range at 106:3` | `for _, mark := range givebackMarksFor(m, quote, breakEven, observedAt) {` | 원문 참조 | — | taken: `TestA218GivebackMarksRecordEachFirstCrossingOnce`, `TestA218GivebackFailureDoesNotTouchTheJudgement` 외 7 |
| B10 | `if at 107:4` | `if !o.givebackMarked[givebackKeyOf(mark)] {` | 원문 참조 | — | taken: `TestA218GivebackMarksRecordEachFirstCrossingOnce`, `TestA218GivebackFailureDoesNotTouchTheJudgement` 외 7 |
| B11 | `range at 112:2` | `for key := range o.givebackMarked {` | 원문 참조 | — | taken: `TestA218GivebackMarksRecordEachFirstCrossingOnce`, `TestA219USGivebackMarksStartOnlyAfterArming` 외 1 |
| B12 | `if at 113:3` | `if !managedNow[key.position] {` | 원문 참조 | — | taken: `TestA218GivebackMemoryIsCommittedOnlyAndPruned` |
| B13 | `if at 117:2` | `if len(fresh) == 0 {` | 원문 참조 | return(L118) | taken: `TestA218GivebackMarksRecordEachFirstCrossingOnce`, `TestA218GivebackFailureDoesNotTouchTheJudgement` 외 4 |
| B14 | `if at 120:2` | `if err := o.opts.GivebackMarks.Record(ctx, fresh); err != nil {` | 원문 참조 | return(L122) | taken: `TestA218GivebackFailureDoesNotTouchTheJudgement`, `TestA218GivebackMemoryIsCommittedOnlyAndPruned` 외 2 |
| B15 | `range at 125:2` | `for _, mark := range fresh {` | 원문 참조 | — | taken: `TestA218GivebackMarksRecordEachFirstCrossingOnce`, `TestA219USGivebackMarksStartOnlyAfterArming` 외 4 |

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

- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임(편집 전 판은 git 역사의 1.4 · 2.1 커밋 a748e8ef0 · 075c05284).

## Safety conclusion

- Safe edit boundary: 주석 한 줄(실행문 무편집).
- High-risk impact: 없음(주석) — 본전 값 변화는 `breakEven` 번들이 다룸.
