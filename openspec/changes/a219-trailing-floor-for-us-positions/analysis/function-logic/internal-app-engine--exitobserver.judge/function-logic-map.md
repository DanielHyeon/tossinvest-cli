# Function Logic Map: `ExitObserver.judge`

- Source: `internal/app/engine/exitloop.go` (1034-1081)
- Qualified: `ExitObserver.judge`
- Revision: `current` — 편집 전 판(Go 소스 = base `2a7fa2cad` 와 같은 바이트), `source_sha256` 98101ac0c7c18488…
- AST evidence: `ast.json` — AST branches 9 · returns 7 · calls 10
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** 포지션 하나의 판정 진입: 시세 사용 가능 → 보류 발의 정리 → 신원 오류 거절 → 재판정 스탬프 → a150 하한 빼기(D4) → 비용 포함 본전 → 추적 하한 → 정책 kind 분기.

**a219 편집 예정(design · edit-surface).** design 개정판(Manager 미커밋, 2026-12-04 03:30 관측 — r1 P3-6): 본문 안 주석 L1072 의 「KR 추적 하한」 을 「KR · US」 로 고침 — 코드 무편집(a163 렌더 해시 무변, 주석 미적재 렌더)이지만 gate ⑤ 가 주석 줄도 judge 로 셈(edit-surface (라) 실측). 본전 전달은 judge 가 아니라 recordGivebackMarks 가 함(r1 P2-1 처분).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `quote` | quoteUsable 참 | observe 일괄 시세 | B1 → 판정 없음 |
| `breakEven` | 양의 decimal | o.breakEven(Costs 모형) | B6 → alertRefused, 판정 없음 |

불변식: overlay 는 본전이 계산된 뒤에만(B6 통과). B2(보류 발의 정리) · B3(신원 오류)에서 반환한 주기는 본전을 계산하지 않음.

## Branches and early returns

Exact AST return positions: 1037:3, 1044:3, 1048:3, 1062:4, 1070:3, 1077:3, 1079:3

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 1036:2` | `if !o.quoteUsable(quote) {` | 원문 참조(편집 전) | return(L1037) | 시험 없음(본문 미실행) — 조건만 평가: `TestA218AnUnpricedBreakEvenIsRefusedAsBefore`, `TestA218FitCheckComparesThePreFloorValue` |
| B2 | `if at 1043:2` | `if o.noteHeldProposal(ctx, m) {` | 원문 참조(편집 전) | return(L1044) | 시험 없음(본문 미실행) — 조건만 평가: `TestA218AnUnpricedBreakEvenIsRefusedAsBefore`, `TestA218FitCheckComparesThePreFloorValue` |
| B3 | `if at 1046:2` | `if m.identityErr != nil {` | 원문 참조(편집 전) | return(L1048) | taken: `TestA090R16AJudgementThatEndsAtOnceStillCountsAsObserved` |
| B4 | `if at 1050:2` | `if m.reJudge {` | 원문 참조(편집 전) | — | taken: `TestA090R16AJudgementThatEndsAtOnceStillCountsAsObserved` |
| B5 | `if at 1060:3` | `if err := o.opts.Journal.StampExitSnapshotQuarantineSelector(ctx,` | 원문 참조(편집 전) | return(L1062) | 시험 없음(본문 미실행) — 조건만 평가: `TestA090R16AJudgementThatEndsAtOnceStillCountsAsObserved` |
| B6 | `if at 1068:2` | `if err != nil {` | 원문 참조(편집 전) | return(L1070) | taken: `TestA218AnUnpricedBreakEvenIsRefusedAsBefore` |
| B7 | `switch at 1075:2` | `switch m.state.PolicyKind {` | 원문 참조(편집 전) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestA218FitCheckComparesThePreFloorValue`, `TestA218RevertKeepsTheAdmittedFloorAndItsFence` |
| B8 | `case at 1076:2` | `case journal.ExitPolicyLadder:` | 원문 참조(편집 전) | return(L1077) | taken: `TestA218FitCheckComparesThePreFloorValue`, `TestA218RevertKeepsTheAdmittedFloorAndItsFence` 외 19 |
| B9 | `case at 1078:2` | `default:` | 원문 참조(편집 전) | return(L1079) | taken: `TestA218EngineEntryProtectionStaysMatchedAfterTheFloor`, `TestA218FloorCycleMeetsTheFenceWhenTheRowMoved` 외 60 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `o.quoteUsable` | 기계 열거(pre-edit) | 원문 L1036 참조 | AST L1036 |
| `o.noteHeldProposal` | 기계 열거(pre-edit) | 원문 L1043 참조 | AST L1043 |
| `o.alertRefused` | 기계 열거(pre-edit) | 원문 L1047 참조 | AST L1047 |
| `o.opts.Journal.StampExitSnapshotQuarantineSelector` | 기계 열거(pre-edit) | 원문 L1060 참조 | AST L1060 |
| `dropBreachedAdmittedFloor` | 기계 열거(pre-edit) | 원문 L1066 참조 | AST L1066 |
| `o.breakEven` | 기계 열거(pre-edit) | 원문 L1067 참조 | AST L1067 |
| `o.raiseTrailingFloor` | 기계 열거(pre-edit) | 원문 L1073 참조 | AST L1073 |
| `o.judgeLadder` | 기계 열거(pre-edit) | 원문 L1077 참조 | AST L1077 |
| `o.judgeRatchet` | 기계 열거(pre-edit) | 원문 L1079 참조 | AST L1079 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a219 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: L1072 주석 한 줄(코드 무편집).
- High-risk impact: no(주석 — 렌더 해시 무변, 판정 경로 무편집).
