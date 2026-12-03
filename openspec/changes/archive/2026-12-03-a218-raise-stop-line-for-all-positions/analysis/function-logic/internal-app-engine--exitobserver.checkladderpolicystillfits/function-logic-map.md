# Function Logic Map: `ExitObserver.checkLadderPolicyStillFits`

- Source: `internal/app/engine/exitloop.go` (1323-1350)
- Qualified: `ExitObserver.checkLadderPolicyStillFits`
- Revision: `current` — 편집 후 판(a218 GREEN, HEAD `7a5fc9add` + 작업 트리), `source_sha256` 98101ac0c7c18488…
- AST evidence: `ast.json` — AST branches 5 · returns 6 · calls 8
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.

**역할.** 정책 ID 해소 뒤 심층 방어: 저장 rung 이 표에 있고 그 rung 의 lock 이 행 보호선보다 강하지 않은지(표 교체 탐지).

**a218 편집(반영 — design 근거).** D2: 비교값 · 오류 문구의 보호선을 `m.ladderFitBaseline()` 으로 — a218 하한 전 값(a150 이 올렸으면 그 값, D4 로 a150 을 뺀 주기에도 a150 값), 비면 m.state.Baseline(편집 전과 같음). 시험 15 (가)(나)(다).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `m.state.ActiveRung` | NoRung 또는 표 안 index | exit_states.active_rung | B2 → 오류 |
| `m.state.Baseline` | 판정 입력 보호선(overlay 뒤 값) | workingSet / judge | B5 → 오류(alertRefused, 판정 없음) |

불변식: 순수 판정(쓰기 없음).

## Branches and early returns

Exact AST return positions: 1326:3, 1329:3, 1336:3, 1341:3, 1344:3, 1349:2

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 1325:2` | `if rung < 0 {` | 원문 참조(편집 후) | return(L1326) | taken: `TestA150ExistingExitRemainsManagedWhenLatchFails`, `TestA150StopBreachUsesSellableFloorWhenLatchFails` 외 17 |
| B2 | `if at 1328:2` | `if rung >= len(ladder.Rungs) {` | 원문 참조(편집 후) | return(L1329) | taken: `TestARungTableShorterThanTheStoredIndexIsRefused` |
| B3 | `if at 1335:2` | `if err != nil {` | 원문 참조(편집 후) | return(L1336) | 시험 없음(본문 미실행) — 조건만 평가: `TestARungTableSwappedUnderALivePositionIsRefused`, `TestA218FitCheckKeepsTheAdmittedValueWhenTheFloorIsDropped` |
| B4 | `if at 1340:2` | `if err != nil {` | 원문 참조(편집 후) | return(L1341) | 시험 없음(본문 미실행) — 조건만 평가: `TestARungTableSwappedUnderALivePositionIsRefused`, `TestA218FitCheckKeepsTheAdmittedValueWhenTheFloorIsDropped` |
| B5 | `if at 1343:2` | `if cmp > 0 {` | 원문 참조(편집 후) | return(L1344) | taken: `TestARungTableSwappedUnderALivePositionIsRefused`, `TestA218FitCheckComparesThePreFloorValue` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `len` | 기계 열거(post-edit) | 원문 L1328 참조 | AST L1328 |
| `fmt.Errorf` | 기계 열거(post-edit) | 원문 L1329 참조 | AST L1329 |
| `exitpolicy.LockPrice` | 기계 열거(post-edit) | 원문 L1334 참조 | AST L1334 |
| `riskcalc.CompareDecimal` | 기계 열거(post-edit) | 원문 L1339 참조 | AST L1339 |
| `m.ladderFitBaseline` | 기계 열거(post-edit) | 원문 L1339 참조 | AST L1339 |

## State mutations and fallbacks

- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문 · 호출 표와 소스의 a218 한글 주석이 정본. 편집 전 판은 git 이력(커밋 dc5a1e737).

## Safety conclusion

- Safe edit boundary: L1301 의 비교 대상 값.
- High-risk impact: yes(거절이면 그 포지션 손절 판정 없음).
