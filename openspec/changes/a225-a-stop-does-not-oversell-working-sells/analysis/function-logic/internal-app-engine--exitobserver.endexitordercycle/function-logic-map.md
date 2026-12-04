# Function Logic Map: `ExitObserver.endExitOrderCycle`

- Source: `internal/app/engine/exit_order_log.go` (235-259)
- Qualified: `ExitObserver.endExitOrderCycle`
- Revision: `current` — 편집 전 판(Go 소스 = base `c95e5c8dc` 와 같은 바이트 — HEAD d0bcd2df7 의 Go 차이는 새 증거 시험 파일 넷뿐), `source_sha256` 4de225c5bc26ecbf…
- AST evidence: `ast.json` — AST branches 4 · returns 1 · calls 8
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** ObserveOnce 의 defer(L524, 호출자 하나) — 모든 return 경로에서 그 주기의 판정 · 제출 뒤에 돎. 순서: a197 외부 매수 단계(L237) → a207 해소 알림(L239) → 전용 로거 없으면 반환(B1 L240) → a129 줄 쓰기(B2) · a198 취소 실패 줄 → 거절 래치 정리(B3 · B4) → 체결 따라가기(시한 `exitFillReadBudget`).

**a225 편집 예정(design · edit-surface).** D2: L237 `o.runExternalBuyStage(ctx)` 바로 뒤(L239 앞)에 a225 단계 호출 한 줄(`B1` 조기 반환 앞 — 전용 로거 유무와 무관, a197 · a207 과 같은 규칙). a197 먼저(D2). 그 주기에 a197 단계가 브로커 판독을 했으면 a225 는 건너뜀(D2) — 판별은 edit-surface Q2((가) a197 호출 전 대기열 길이를 읽는 한 줄 권고). 주기당 한 포지션 · 포지션당 10 초 이상 간격 · 판독 직전 원장 재확인. 분기 · 반환 무편집. 판독 시한 1.5 초만큼 다음 주기 시작이 밀릴 수 있음(design D8 공시).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `o.externalBuyQueue` 등 주기 대기열 | 이 주기에 판정 경로가 넣은 것 | submit(같은 goroutine) | 단계가 비움 |
| `o.opts.ExitOrderLog` | nil 또는 로거 | ExitObserverOptions(생산 배선 engineRuntime) | nil 이면 B1 return — a197 · a207 · (a225) 단계는 그 앞 |

불변식: 판정 · 제출 뒤에만 돎(같은 주기 판정을 늦추지 않음). 반환값 없음 — 주기 결과(cycle)를 바꾸지 않음.

## Branches and early returns

Exact AST return positions: 241:3

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 240:2` | `if o.opts.ExitOrderLog == nil {` | 원문 참조(편집 전) | return(L241) | taken: `TestTheLoopOpensTheExitStateOfANewlyHeldPosition`, `TestAPositionWithNoEntryDecisionIsSkippedAndAlertedOnce` 외 90 |
| B2 | `range at 245:2` | `for _, q := range queue {` | 원문 참조(편집 전) | — | taken: `TestA129AConfirmedStopAndItsFillsEachLeaveALine`, `TestA129BTheFillFollowRunsAfterTheJudgementOfTheSameCycle` 외 40 |
| B3 | `range at 250:2` | `for id := range o.exitOrderRefused {` | 원문 참조(편집 전) | — | taken: `TestA129DEveryOtherOutcomeLeavesOneLineAfterItsRelease`, `TestA129ENoLineCarriesTheAccount` 외 26 |
| B4 | `if at 251:3` | `if !o.exitOrderRefusedNow[id] {` | 원문 참조(편집 전) | — | taken: `TestA129MTheRefusalLatchDoesNotOutliveItsEpisode`, `TestA198AConfirmedCancelClearsTheFailureMark` |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `o.runExternalBuyStage` | 기계 열거(pre-edit) | 원문 L237 참조 | AST L237 |
| `o.flushUnblockNotices` | 기계 열거(pre-edit) | 원문 L239 참조 | AST L239 |
| `o.writeExitOrder` | 기계 열거(pre-edit) | 원문 L246 참조 | AST L246 |
| `o.flushClearCancelFailures` | 기계 열거(pre-edit) | 원문 L248 참조 | AST L248 |
| `delete` | 기계 열거(pre-edit) | 원문 L252 참조 | AST L252 |
| `context.WithTimeout` | 기계 열거(pre-edit) | 원문 L256 참조 | AST L256 |
| `cancel` | 기계 열거(pre-edit) | 원문 L257 참조 | AST L257 |
| `o.followExitFills` | 기계 열거(pre-edit) | 원문 L258 참조 | AST L258 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a225 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: L237 과 L239 사이 단계 호출 한 줄(+ Q2 (가)면 L237 앞 판별 한 줄).
- High-risk impact: 간접(손절 경로의 브로커 판독 시점 · 다음 주기 시작 지연).
