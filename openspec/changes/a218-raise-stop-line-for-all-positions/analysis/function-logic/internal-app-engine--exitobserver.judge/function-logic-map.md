# Function Logic Map: `ExitObserver.judge`

- Source: `internal/app/engine/exitloop.go` (1030-1077)
- Qualified: `ExitObserver.judge`
- Revision: `current` — 편집 후 판(a218 GREEN, HEAD `11c1df0c7` + 작업 트리), `source_sha256` 6524cf8cc25cb0c0…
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

Exact AST return positions: 1033:3, 1040:3, 1044:3, 1058:4, 1066:3, 1073:3, 1075:3

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 1032:2` | `if !o.quoteUsable(quote) {` | 원문 참조(편집 후) | return(L1033) | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` |
| B2 | `if at 1039:2` | `if o.noteHeldProposal(ctx, m) {` | 원문 참조(편집 후) | return(L1040) | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` |
| B3 | `if at 1042:2` | `if m.identityErr != nil {` | 원문 참조(편집 후) | return(L1044) | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` |
| B4 | `if at 1046:2` | `if m.reJudge {` | 원문 참조(편집 후) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` |
| B5 | `if at 1056:3` | `if err := o.opts.Journal.StampExitSnapshotQuarantineSelector(ctx,` | 원문 참조(편집 후) | return(L1058) | 시험 없음(후보 시험 중 이 분기에 닿는 것 0) |
| B6 | `if at 1064:2` | `if err != nil {` | 원문 참조(편집 후) | return(L1066) | taken: `TestA218AnUnpricedBreakEvenIsRefusedAsBefore` |
| B7 | `switch at 1071:2` | `switch m.state.PolicyKind {` | 원문 참조(편집 후) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` |
| B8 | `case at 1072:2` | `case journal.ExitPolicyLadder:` | 원문 참조(편집 후) | return(L1073) | taken: `TestARungTableSwappedUnderALivePositionIsRefused`, `TestARungTableShorterThanTheStoredIndexIsRefused` 외 21 |
| B9 | `case at 1074:2` | `default:` | 원문 참조(편집 후) | return(L1075) | taken: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestASuccessfulObservationStampsThePriceFreshness` 외 45 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `o.quoteUsable` | 기계 열거(post-edit) | 원문 L1032 참조 | AST L1032 |
| `o.noteHeldProposal` | 기계 열거(post-edit) | 원문 L1039 참조 | AST L1039 |
| `o.alertRefused` | 기계 열거(post-edit) | 원문 L1043 참조 | AST L1043 |
| `o.opts.Journal.StampExitSnapshotQuarantineSelector` | 기계 열거(post-edit) | 원문 L1056 참조 | AST L1056 |
| `dropBreachedAdmittedFloor` | 기계 열거(post-edit) | 원문 L1062 참조 | AST L1062 |
| `o.breakEven` | 기계 열거(post-edit) | 원문 L1063 참조 | AST L1063 |
| `o.raiseTrailingFloor` | 기계 열거(post-edit) | 원문 L1069 참조 | AST L1069 |
| `o.judgeLadder` | 기계 열거(post-edit) | 원문 L1073 참조 | AST L1073 |
| `o.judgeRatchet` | 기계 열거(post-edit) | 원문 L1075 참조 | AST L1075 |

## State mutations and fallbacks

- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문 · 호출 표와 소스의 a218 한글 주석이 정본. 편집 전 판은 git 이력(커밋 dc5a1e737).

## Safety conclusion

- Safe edit boundary: B6 와 B7 사이 한 줄(+ D3 (ii) 면 switch 반환값 처리).
- High-risk impact: yes(손절 판정 입력 보호선).
