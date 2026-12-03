# Function Logic Map: `ExitObserver.judge`

- Source: `internal/app/engine/exitloop.go` (1010-1053)
- Qualified: `ExitObserver.judge`
- Revision: `current` — 편집 전 판(Go 소스 = base `bad2ba5f5` 와 같은 바이트), `source_sha256` e130c6d92e115669…
- AST evidence: `ast.json` — AST branches 9 · returns 7 · calls 8
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** 포지션 하나의 판정 진입: 시세 사용 가능 확인 → 보류 발의 정리(noteHeldProposal) → 신원 오류 거절 → 재판정 표지 스탬프 → 비용 포함 본전 계산 → 정책 kind 로 judgeLadder / judgeRatchet 분기.

**a218 편집 예정(design · edit-surface).** B6(L1042) 뒤 · B7 switch(L1047) 앞: D4 — `floorExpectedState != nil ∧ quote < floorExpectedState.Baseline` 이면 a150 하한을 뺌(`m.state = *floorExpectedState`, 울타리 nil — 토글 무관); D1 — 그 뒤 KR 추적 하한 overlay 호출 한 줄(새 파일 `a218_trailing_floor.go`, 토글 거짓 · `m.reJudge`(B4 L1026) 이면 첫 줄 반환 — D3 reJudge 제외).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `quote` | quoteUsable 참 | observe 일괄 시세 | B1 → 판정 없음 |
| `m.state` | workingSet 이 읽은 행(a150 floor 가 이미 올렸을 수 있음) | journal OpenExitStateResults | B3 → alertRefused |
| `breakEven` | 양의 decimal | o.breakEven(Costs 모형) | B6 → alertRefused, 판정 없음 |

불변식: overlay 는 본전이 계산된 뒤에만(B6 통과), 정책 identity · 진입가 · 초기 손절 · 고점 · rung · 익절 비율 · generation 무편집.

## Branches and early returns

Exact AST return positions: 1013:3, 1020:3, 1024:3, 1038:4, 1044:3, 1049:3, 1051:3

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 1012:2` | `if !o.quoteUsable(quote) {` | 원문 참조(편집 전) | return(L1013) | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` |
| B2 | `if at 1019:2` | `if o.noteHeldProposal(ctx, m) {` | 원문 참조(편집 전) | return(L1020) | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` |
| B3 | `if at 1022:2` | `if m.identityErr != nil {` | 원문 참조(편집 전) | return(L1024) | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` |
| B4 | `if at 1026:2` | `if m.reJudge {` | 원문 참조(편집 전) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` |
| B5 | `if at 1036:3` | `if err := o.opts.Journal.StampExitSnapshotQuarantineSelector(ctx,` | 원문 참조(편집 전) | return(L1038) | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B6 | `if at 1042:2` | `if err != nil {` | 원문 참조(편집 전) | return(L1044) | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` |
| B7 | `switch at 1047:2` | `switch m.state.PolicyKind {` | 원문 참조(편집 전) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` |
| B8 | `case at 1048:2` | `case journal.ExitPolicyLadder:` | 원문 참조(편집 전) | return(L1049) | taken: `TestARungTableSwappedUnderALivePositionIsRefused`, `TestARungTableShorterThanTheStoredIndexIsRefused` 외 9 |
| B9 | `case at 1050:2` | `default:` | 원문 참조(편집 전) | return(L1051) | taken: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` 외 34 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `o.quoteUsable` | 기계 열거(pre-edit) | 원문 L1012 참조 | AST L1012 |
| `o.noteHeldProposal` | 기계 열거(pre-edit) | 원문 L1019 참조 | AST L1019 |
| `o.alertRefused` | 기계 열거(pre-edit) | 원문 L1023 참조 | AST L1023 |
| `o.opts.Journal.StampExitSnapshotQuarantineSelector` | 기계 열거(pre-edit) | 원문 L1036 참조 | AST L1036 |
| `o.breakEven` | 기계 열거(pre-edit) | 원문 L1041 참조 | AST L1041 |
| `o.judgeLadder` | 기계 열거(pre-edit) | 원문 L1049 참조 | AST L1049 |
| `o.judgeRatchet` | 기계 열거(pre-edit) | 원문 L1051 참조 | AST L1051 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a218 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: B6 와 B7 사이 한 줄(+ D3 (ii) 면 switch 반환값 처리).
- High-risk impact: yes(손절 판정 입력 보호선).
