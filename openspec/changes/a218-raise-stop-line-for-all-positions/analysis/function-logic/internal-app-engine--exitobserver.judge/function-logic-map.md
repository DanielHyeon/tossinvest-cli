# Function Logic Map: `ExitObserver.judge`

- Source: `internal/app/engine/exitloop.go` (1025-1072)
- Qualified: `ExitObserver.judge`
- Revision: `current` — 편집 후 판(a218 GREEN, HEAD `5f7fc848a` + 작업 트리), `source_sha256` b3a010efb14a844d…
- AST evidence: `ast.json` — AST branches 9 · returns 7 · calls 10
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.

**역할.** 포지션 하나의 판정 진입: 시세 사용 가능 확인 → 보류 발의 정리(noteHeldProposal) → 신원 오류 거절 → 재판정 표지 스탬프 → 비용 포함 본전 계산 → 정책 kind 로 judgeLadder / judgeRatchet 분기.

**a218 편집(반영 — design 근거).** B6 본전 계산 앞에 D4 `m = dropBreachedAdmittedFloor(m, quote)`(토글 무관 — 울타리 있고 관측가 < 저장 보호선이면 a150 하한 · 울타리를 빼고 표 교체 방어 비교값은 a150 값으로 남김), 본전 뒤 · switch 앞에 D1 `m = o.raiseTrailingFloor(m, quote, breakEven)`(a218_trailing_floor.go — 토글 거짓 · reJudge · KR 아님 · 무장 전 · 하한 ≤ 보호선 · 하한 ≥ 관측가면 무동작). 그 밖 갈래 무편집 — 렌더 diff `analysis/render-hash/judge-diff.txt`.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `quote` | quoteUsable 참 | observe 일괄 시세 | B1 → 판정 없음 |
| `m.state` | workingSet 이 읽은 행(a150 floor 가 이미 올렸을 수 있음) | journal OpenExitStateResults | B3 → alertRefused |
| `breakEven` | 양의 decimal | o.breakEven(Costs 모형) | B6 → alertRefused, 판정 없음 |

불변식: overlay 는 본전이 계산된 뒤에만(B6 통과), 정책 identity · 진입가 · 초기 손절 · 고점 · rung · 익절 비율 · generation 무편집.

## Branches and early returns

Exact AST return positions: 1028:3, 1035:3, 1039:3, 1053:4, 1061:3, 1068:3, 1070:3

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 1027:2` | `if !o.quoteUsable(quote) {` | 원문 참조(편집 후) | return(L1028) | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` |
| B2 | `if at 1034:2` | `if o.noteHeldProposal(ctx, m) {` | 원문 참조(편집 후) | return(L1035) | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` |
| B3 | `if at 1037:2` | `if m.identityErr != nil {` | 원문 참조(편집 후) | return(L1039) | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` |
| B4 | `if at 1041:2` | `if m.reJudge {` | 원문 참조(편집 후) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` |
| B5 | `if at 1051:3` | `if err := o.opts.Journal.StampExitSnapshotQuarantineSelector(ctx,` | 원문 참조(편집 후) | return(L1053) | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B6 | `if at 1059:2` | `if err != nil {` | 원문 참조(편집 후) | return(L1061) | taken: `TestA218AnUnpricedBreakEvenIsRefusedAsBefore` |
| B7 | `switch at 1066:2` | `switch m.state.PolicyKind {` | 원문 참조(편집 후) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` |
| B8 | `case at 1067:2` | `case journal.ExitPolicyLadder:` | 원문 참조(편집 후) | return(L1068) | taken: `TestARungTableSwappedUnderALivePositionIsRefused`, `TestARungTableShorterThanTheStoredIndexIsRefused` 외 20 |
| B9 | `case at 1069:2` | `default:` | 원문 참조(편집 후) | return(L1070) | taken: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` 외 45 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `o.quoteUsable` | 기계 열거(post-edit) | 원문 L1027 참조 | AST L1027 |
| `o.noteHeldProposal` | 기계 열거(post-edit) | 원문 L1034 참조 | AST L1034 |
| `o.alertRefused` | 기계 열거(post-edit) | 원문 L1038 참조 | AST L1038 |
| `o.opts.Journal.StampExitSnapshotQuarantineSelector` | 기계 열거(post-edit) | 원문 L1051 참조 | AST L1051 |
| `dropBreachedAdmittedFloor` | 기계 열거(post-edit) | 원문 L1057 참조 | AST L1057 |
| `o.breakEven` | 기계 열거(post-edit) | 원문 L1058 참조 | AST L1058 |
| `o.raiseTrailingFloor` | 기계 열거(post-edit) | 원문 L1064 참조 | AST L1064 |
| `o.judgeLadder` | 기계 열거(post-edit) | 원문 L1068 참조 | AST L1068 |
| `o.judgeRatchet` | 기계 열거(post-edit) | 원문 L1070 참조 | AST L1070 |

## State mutations and fallbacks

- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문 · 호출 표와 소스의 a218 한글 주석이 정본. 편집 전 판은 git 이력(커밋 dc5a1e737).

## Safety conclusion

- Safe edit boundary: B6 와 B7 사이 한 줄(+ D3 (ii) 면 switch 반환값 처리).
- High-risk impact: yes(손절 판정 입력 보호선).
