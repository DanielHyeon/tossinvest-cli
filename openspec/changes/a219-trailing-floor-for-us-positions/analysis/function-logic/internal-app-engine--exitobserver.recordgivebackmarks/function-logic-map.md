# Function Logic Map: `ExitObserver.recordGivebackMarks`

- Source: `internal/app/engine/a218_giveback.go` (71-118)
- Qualified: `ExitObserver.recordGivebackMarks`
- Revision: `current` — 편집 전 판(Go 소스 = base `2a7fa2cad` 와 같은 바이트), `source_sha256` a551817fded932dc…
- AST evidence: `ast.json` — AST branches 13 · returns 3 · calls 15
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** ObserveOnce 맨 마지막 defer: 토글 · 핸들 확인 → recover → 이번 주기 관리 목록 중 판정에 들어갔고 거절되지 않은 포지션마다 givebackMarksFor → 기억 안 한 임계만 전용 핸들로 한 tx → 커밋 뒤에만 기억.

**a219 편집 예정(design · edit-surface).** design 개정판 D2(r1 P2-1 처분 — edit-surface (가) 의 (다) 안 변형): B5(L89) 통과 뒤 · B7(L96) 앞에서 **US 포지션에 한해** `o.breakEven(m)`(Costs 모형 순수 계산 — 브로커 호출 0, judge 와 같은 입력 Market · Quantity · EntryPrice)을 구하고, 실패하면 그 포지션을 기록하지 않음(continue). KR 은 본전을 계산하지 않고 빈 값을 넘김(KR 바이트 동일). L96 `givebackMarksFor` 호출에 본전 인자.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `g.judged[id]` | 판정이 쓴 시세 | ObserveOnce L582 | B5 → 건너뜀 |
| `o.refused[id]` | 이번(또는 앞) 판정 거절 래치 | alertRefused(exitloop.go:1954) | B5 → 건너뜀 |
| (새) 본전(US 만) | judge L1067 과 같은 값 | o.breakEven(m) | 실패 → 그 포지션 기록 없음 · 다른 포지션 무영향 |

불변식: 판정 · 발의 뒤(맨 마지막 defer), 실패 · 패닉은 이 함수 안에서 거둠(B2), 메모리는 커밋 뒤에만(B13).

## Branches and early returns

Exact AST return positions: 73:3, 108:3, 112:3

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 72:2` | `if !o.opts.TrailingFloor \|\| o.opts.GivebackMarks == nil \|\| g == nil \|\| g.states == nil {` | 원문 참조(편집 전) | return(L73) | taken: `TestA218TriggerBoundaryRaisesToTheBreakEven`, `TestA218FloorTracksTheStoredHighWater` 외 66 |
| B2 | `if at 76:3` | `if recover() != nil {` | 원문 참조(편집 전) | — | taken: `TestA218GivebackFailureLinesAreClassedAndBounded`, `TestA218GivebackFailureDoesNotTouchTheJudgement` |
| B3 | `if at 80:2` | `if o.givebackMarked == nil {` | 원문 참조(편집 전) | — | taken: `TestA218GivebackMemoryIsCommittedOnlyAndPruned`, `TestA218GivebackMarksOnlyWhatWasJudged` 외 3 |
| B4 | `range at 85:2` | `for _, m := range g.states {` | 원문 참조(편집 전) | — | taken: `TestA218GivebackMemoryIsCommittedOnlyAndPruned`, `TestA218GivebackMarksOnlyWhatWasJudged` 외 3 |
| B5 | `if at 89:3` | `if !judged \|\| m.identityErr != nil \|\| o.refused[m.position.ID] {` | 원문 참조(편집 전) | — | taken: `TestA218GivebackMarksOnlyWhatWasJudged` |
| B6 | `if at 93:3` | `if observedAt.IsZero() {` | 원문 참조(편집 전) | — | taken: `TestA218GivebackMemoryIsCommittedOnlyAndPruned`, `TestA218GivebackMarksOnlyWhatWasJudged` 외 1 |
| B7 | `range at 96:3` | `for _, mark := range givebackMarksFor(m, quote, observedAt) {` | 원문 참조(편집 전) | — | taken: `TestA218GivebackMemoryIsCommittedOnlyAndPruned`, `TestA218GivebackMarksOnlyWhatWasJudged` 외 3 |
| B8 | `if at 97:4` | `if !o.givebackMarked[givebackKeyOf(mark)] {` | 원문 참조(편집 전) | — | taken: `TestA218GivebackMemoryIsCommittedOnlyAndPruned`, `TestA218GivebackMarksOnlyWhatWasJudged` 외 3 |
| B9 | `range at 102:2` | `for key := range o.givebackMarked {` | 원문 참조(편집 전) | — | taken: `TestA218GivebackMemoryIsCommittedOnlyAndPruned`, `TestA218GivebackMarksRecordEachFirstCrossingOnce` |
| B10 | `if at 103:3` | `if !managedNow[key.position] {` | 원문 참조(편집 전) | — | taken: `TestA218GivebackMemoryIsCommittedOnlyAndPruned` |
| B11 | `if at 107:2` | `if len(fresh) == 0 {` | 원문 참조(편집 전) | return(L108) | taken: `TestA218GivebackMemoryIsCommittedOnlyAndPruned`, `TestA218GivebackMarksOnlyWhatWasJudged` 외 2 |
| B12 | `if at 110:2` | `if err := o.opts.GivebackMarks.Record(ctx, fresh); err != nil {` | 원문 참조(편집 전) | return(L112) | taken: `TestA218GivebackMemoryIsCommittedOnlyAndPruned`, `TestA218GivebackMarksOnlyWhatWasJudged` 외 2 |
| B13 | `range at 115:2` | `for _, mark := range fresh {` | 원문 참조(편집 전) | — | taken: `TestA218GivebackMemoryIsCommittedOnlyAndPruned`, `TestA218GivebackMarksRecordEachFirstCrossingOnce` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `<call: 함수 리터럴>` | 기계 열거(pre-edit) | 원문 L75 참조 | AST L75 |
| `recover` | 기계 열거(pre-edit) | 원문 L76 참조 | AST L76 |
| `o.givebackFailed` | 기계 열거(pre-edit) | 원문 L77 참조 | AST L77 |
| `make` | 기계 열거(pre-edit) | 원문 L83 참조 | AST L83 |
| `len` | 기계 열거(pre-edit) | 원문 L83 참조 | AST L83 |
| `observedAt.IsZero` | 기계 열거(pre-edit) | 원문 L93 참조 | AST L93 |
| `givebackMarksFor` | 기계 열거(pre-edit) | 원문 L96 참조 | AST L96 |
| `givebackKeyOf` | 기계 열거(pre-edit) | 원문 L97 참조 | AST L97 |
| `append` | 기계 열거(pre-edit) | 원문 L98 참조 | AST L98 |
| `delete` | 기계 열거(pre-edit) | 원문 L104 참조 | AST L104 |
| `o.opts.GivebackMarks.Record` | 기계 열거(pre-edit) | 원문 L110 참조 | AST L110 |
| `journal.GivebackFailureClass` | 기계 열거(pre-edit) | 원문 L111 참조 | AST L111 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a219 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: B5 뒤 · B7 앞 대입 한 줄과 L96 호출 인자.
- High-risk impact: 간접(판정 tx 밖 정보성 기록).
