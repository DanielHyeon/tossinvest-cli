# Function Logic Map: `ExitObserver.submit`

- Source: `internal/app/engine/exitloop.go` (1574-1700)
- Qualified: `ExitObserver.submit`
- Revision: `current` — 편집 전 판(Go 소스 = base `c95e5c8dc` 와 같은 바이트 — HEAD d0bcd2df7 의 Go 차이는 새 증거 시험 파일 넷뿐), `source_sha256` 6d6d35fe1d9f80d1…
- AST evidence: `ast.json` — AST branches 18 · returns 10 · calls 56
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** 무장된 청산 발의를 브로커에 냄(호출자 `record` L1532 하나 — CodeGraph 1.6.7 「1 caller」). 순서: 지정가 고르기(L1577 `exitLimitPrice`) → RECONCILE 확정 하한(L1578 `applyFloor`, B1 산술 실패면 해제 없이 오류) → 0 주면 해제(B2 L1586, `release(ProposalRefused)` · a129 줄 `confirmed_floor_zero`) → Guardian 발행(B3 L1608 거절이면 critical `exit.proposal_refused` · 해제) → intent 부착(B4) → 주문 의도(B5) → `Place`(L1635, 보호면 Critical 예산 B6) → 보호면 하한가 시도 표시(B7) → 결과 switch(B8): 확정(B9) · 모호(B10 — 무장 유지) · 종목 진행 중(B12 — 지연 · 취소 해제) · 기록 미종결(B13 — 무장 유지 · 오류) · 그 밖(B15 default — `alertProposalRefused` · a197 대기열(B17 `externalBuyOpens`) · 해제).

**a225 편집 예정(design · edit-surface).** D1(design v2): B15(default) 안, a197 대기열(B17) 뒤에 「`isProtective` ∧ `FAILED_CONFIRMED` ∧ `out.Reason == journal.ReasonDispatchRejected` 이면 a225 대기열에 넣기」 한 갈래(판정 경로 — 브로커 호출 · 원장 쓰기 0; `ClassifyBrokerRefusal` 사유 · 반대 미체결 제외). D3 · D5 · D6: B1 블록 끝(L1584) 뒤 · L1585 `exitOrderLineFor` 앞(= `applyFloor` 뒤 · `IssueReduction` 앞)에 상한 한 줄(새 파일 함수 호출) — 보호 손절이면 기억을 소비(한 번 쓰기)하고, 새것(판독 요청 시작 `o.clk` 뒤 5 초 이내 · 같은 세대)이며 `1 ≤ floor(매도가능) < submitQuantity` 일 때만 줄임 — 줄 · Guardian · 주문 의도가 상한 뒤 수량을 씀, 확정 하한과의 min 은 순서 무관. a225 는 0 주 · 억제를 만들지 않으므로 B2(0 주 → 해제) 무편집, 새 release · 새 critical 0. 상한이 걸리면 `capped=true` 로 a129 줄 · 확정 로그에 실음(edit-surface Q1 제안). a087 구조 핀(`exitLimitPrice` < `applyFloor`, `exitOrderLineFor` 6번째 인자 `choice`, `Place` < `markProtectiveAttempt`)을 지킴. a163 렌더 해시 대상 아님(`record` 무편집).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `quantity` | 양의 평문 십진(`snapshot.ProjectedQuantity` = `ProjectWholeShares(보유, 비율)` — 손절은 비율 1 · 내림) | 호출자 `record` L1398(평가기 스냅숏) | B1 산술 실패 → 오류 반환(해제 없음) |
| `proposal` | `exitpolicy.Proposal` — `isProtective` = BASELINE_BREACH_EXIT · LADDER_STOP | `snapshot.ExecutableProposal()`(record L1397) | — |
| `o.opts.Floor` | nil(캡 없음) 또는 FloorSource | ExitObserverOptions.Floor(생산: `exitSideFloor`) | 오류면 `applyFloor` 가 "0" 반환(0 주 · critical a091) |
| `o.opts.Submit.Place` 결과 `out` | `execgw.Outcome`(State · Reason · AttemptID · Detail) | 게이트웨이(분류 `classifyMutation` — 422 = FAILED_CONFIRMED `dispatch_rejected_by_broker`) | B8 switch 갈래별 |
| (a225 새) 포지션별 매도가능 기억 | {세대, floor(매도가능) ≥ 1, 판독 요청 시작 시각(`o.clk`)} | 주기 끝 a225 단계(새 파일) | 없음 · 5 초 초과 · 다른 세대 · 판정 수량 이상이면 상한 없음(D3 · D5) |

불변식: 보호 손절의 첫 제출 앞 브로커 조회 0(main spec exit-policy 「보호 손절의 첫 제출 앞에 브로커 조회를 더해서는 안 된다」) — a225 상한은 메모리만 읽음. 모호(B10) · 미종결(B13)은 발의 무장 유지(이중 매도 금지), 그 밖 비수용은 해제(재발의). 제출 수량 ≤ 판정 수량(applyFloor · a225 상한 모두 줄이는 쪽만).

## Branches and early returns

Exact AST return positions: 1583:3, 1593:3, 1612:3, 1621:3, 1629:3, 1656:3, 1666:3, 1671:3, 1680:3, 1698:3

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 1579:2` | `if err != nil {` | 원문 참조(편집 전) | return(L1583) | taken: `TestA129DEveryOtherOutcomeLeavesOneLineAfterItsRelease` |
| B2 | `if at 1586:2` | `if isZeroQuantity(submitQuantity) {` | 원문 참조(편집 전) | return(L1593) | taken: `TestAZeroFloorSubmitsNothingAndLeavesTheLevelProposable`, `TestAFloorThatCannotBeComputedSellsNothing` 외 17 |
| B3 | `if at 1608:2` | `if err != nil {` | 원문 참조(편집 전) | return(L1612) | taken: `TestA129DEveryOtherOutcomeLeavesOneLineAfterItsRelease`, `TestA129OAFailedReleaseStillSurfaces` |
| B4 | `if at 1619:2` | `if err := o.opts.Journal.AttachExitIntent(ctx, m.position.ID, intentID); err != nil {` | 원문 참조(편집 전) | return(L1621) | taken: `TestA129DEveryOtherOutcomeLeavesOneLineAfterItsRelease` |
| B5 | `if at 1625:2` | `if err != nil {` | 원문 참조(편집 전) | return(L1629) | 시험 없음(본문 미실행) — 조건만 평가: `TestAFailedObservationHoldsTheJudgement`, `TestABaselineBreachProposesTheWholePosition` |
| B6 | `if at 1632:2` | `if isProtective(proposal) {` | 원문 참조(편집 전) | — | taken: `TestABaselineBreachProposesTheWholePosition`, `TestABreachDisplacesAnOutstandingTakeProfit` 외 85 |
| B7 | `if at 1641:2` | `if isProtective(proposal) {` | 원문 참조(편집 전) | — | taken: `TestABaselineBreachProposesTheWholePosition`, `TestABreachDisplacesAnOutstandingTakeProfit` 외 84 |
| B8 | `switch at 1646:2` | `switch {` | 원문 참조(편집 전) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestAFailedObservationHoldsTheJudgement`, `TestABaselineBreachProposesTheWholePosition` |
| B9 | `case at 1647:2` | `case out.State == journal.StateConfirmed:` | 원문 참조(편집 전) | return(L1656) | taken: `TestAFailedObservationHoldsTheJudgement`, `TestABaselineBreachProposesTheWholePosition` 외 59 |
| B10 | `case at 1657:2` | `case out.State == journal.StateInDoubt \|\| out.State == journal.StateUnresolvedInDoubt:` | 원문 참조(편집 전) | — | taken: `TestAnInDoubtSubmissionKeepsTheProposalArmed`, `TestA129DEveryOtherOutcomeLeavesOneLineAfterItsRelease` 외 11 |
| B11 | `if at 1662:3` | `if out.State == journal.StateUnresolvedInDoubt {` | 원문 참조(편집 전) | return(L1666) | taken: `TestA129DEveryOtherOutcomeLeavesOneLineAfterItsRelease` |
| B12 | `case at 1667:2` | `case out.Reason == execgw.ReasonSymbolInFlight:` | 원문 참조(편집 전) | return(L1671) | taken: `TestA129DEveryOtherOutcomeLeavesOneLineAfterItsRelease`, `TestA129OAFailedReleaseStillSurfaces` |
| B13 | `case at 1672:2` | `case out.AttemptID != "" && out.State != journal.StateNotDispatched && out.State != journal.StateFailedConfirmed:` | 원문 참조(편집 전) | — | taken: `TestA129DEveryOtherOutcomeLeavesOneLineAfterItsRelease`, `TestA094AnUnrecordedOutcomeKeepsTheProposalArmed` |
| B14 | `if at 1676:3` | `if err == nil {` | 원문 참조(편집 전) | return(L1680) | taken: `TestA129DEveryOtherOutcomeLeavesOneLineAfterItsRelease` |
| B15 | `case at 1682:2` | `default:` | 원문 참조(편집 전) | — | taken: `TestARefusedProposalReleasesTheLevelAndAlerts`, `TestA129DEveryOtherOutcomeLeavesOneLineAfterItsRelease` 외 40 |
| B16 | `if at 1684:3` | `if detail == "" && err != nil {` | 원문 참조(편집 전) | — | 시험 없음(본문 미실행) — 조건만 평가: `TestARefusedProposalReleasesTheLevelAndAlerts`, `TestA129DEveryOtherOutcomeLeavesOneLineAfterItsRelease` |
| B17 | `if at 1689:3` | `if externalBuyOpens(proposal, out) {` | 원문 참조(편집 전) | — | taken: `TestA197AnExternalBuyIsCancelledAtTheCycleEndAndTheStopFollows`, `TestA197TheToggleOffReadsAndCancelsNothing` 외 22 |
| B18 | `if at 1693:3` | `if out.State == journal.StateFailedConfirmed {` | 원문 참조(편집 전) | return(L1698) | taken: `TestARefusedProposalReleasesTheLevelAndAlerts`, `TestA129DEveryOtherOutcomeLeavesOneLineAfterItsRelease` 외 40 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `exitLimitPrice` | 기계 열거(pre-edit) | 원문 L1577 참조 | AST L1577 |
| `o.clk.Now` | 기계 열거(pre-edit) | 원문 L1577 참조 | AST L1577 |
| `o.applyFloor` | 기계 열거(pre-edit) | 원문 L1578 참조 | AST L1578 |
| `isProtective` | 기계 열거(pre-edit) | 원문 L1578 참조 | AST L1578 |
| `o.noteExitOrder` | 기계 열거(pre-edit) | 원문 L1581 참조 | AST L1581 |
| `because` | 기계 열거(pre-edit) | 원문 L1582 참조 | AST L1582 |
| `exitOrderLineFor` | 기계 열거(pre-edit) | 원문 L1582 참조 | AST L1582 |
| `isZeroQuantity` | 기계 열거(pre-edit) | 원문 L1586 참조 | AST L1586 |
| `o.release` | 기계 열거(pre-edit) | 원문 L1591 참조 | AST L1591 |
| `line.because` | 기계 열거(pre-edit) | 원문 L1592 참조 | AST L1592 |
| `o.opts.Issuer.IssueReduction` | 기계 열거(pre-edit) | 원문 L1596 참조 | AST L1596 |
| `costs.Market` | 기계 열거(pre-edit) | 원문 L1599 참조 | AST L1599 |
| `strings.ToLower` | 기계 열거(pre-edit) | 원문 L1599 참조 | AST L1599 |
| `strings.TrimSpace` | 기계 열거(pre-edit) | 원문 L1599 참조 | AST L1599 |
| `fmt.Sprintf` | 기계 열거(pre-edit) | 원문 L1605 참조 | AST L1605 |
| `o.alertProposalRefused` | 기계 열거(pre-edit) | 원문 L1609 참조 | AST L1609 |
| `err.Error` | 기계 열거(pre-edit) | 원문 L1609 참조 | AST L1609 |
| `o.opts.Journal.AttachExitIntent` | 기계 열거(pre-edit) | 원문 L1619 참조 | AST L1619 |
| `fmt.Errorf` | 기계 열거(pre-edit) | 원문 L1621 참조 | AST L1621 |
| `o.sellIntent` | 기계 열거(pre-edit) | 원문 L1624 참조 | AST L1624 |
| `o.alertRefused` | 기계 열거(pre-edit) | 원문 L1626 참조 | AST L1626 |
| `accountbudget.WithPriority` | 기계 열거(pre-edit) | 원문 L1631 참조 | AST L1631 |
| `o.opts.Submit.Place` | 기계 열거(pre-edit) | 원문 L1635 참조 | AST L1635 |
| `o.opts.lowerLimitBoard.markProtectiveAttempt` | 기계 열거(pre-edit) | 원문 L1642 참조 | AST L1642 |
| `line.placed` | 기계 열거(pre-edit) | 원문 L1645 참조 | AST L1645 |
| `o.log` | 기계 열거(pre-edit) | 원문 L1648 참조 | AST L1648 |
| `string` | 기계 열거(pre-edit) | 원문 L1651 참조 | AST L1651 |
| `o.noteUnblocked` | 기계 열거(pre-edit) | 원문 L1655 참조 | AST L1655 |
| `o.noteDelay` | 기계 열거(pre-edit) | 원문 L1668 참조 | AST L1668 |
| `externalBuyOpens` | 기계 열거(pre-edit) | 원문 L1689 참조 | AST L1689 |
| `o.noteExternalBuyBlock` | 기계 열거(pre-edit) | 원문 L1690 참조 | AST L1690 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a225 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: L1584 뒤 · L1585 앞 상한 한 줄 · B15 안 대기열 넣기 한 갈래. B1~B14 · B16~B18 조건 무편집.
- High-risk impact: yes(보호 손절의 제출 수량 · 제출 여부).
