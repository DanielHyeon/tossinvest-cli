# Function Logic Map: `ExitObserver.submit`

- Source: `internal/app/engine/exitloop.go` (1594-1726)
- Qualified: `ExitObserver.submit`
- Revision: `current` — 편집 후 판(a225 3.1 RED · 3.2 GREEN — freeze `8924b229e` 기준), `source_sha256` 2fb0c7eec46f8a31…
- AST evidence: `ast.json` — AST branches 19 · returns 10 · calls 59
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.

**역할.** 무장된 청산 발의를 브로커에 냄(호출자 `record` L1532 하나 — CodeGraph 1.6.7 「1 caller」). 순서: 지정가 고르기(L1577 `exitLimitPrice`) → RECONCILE 확정 하한(L1578 `applyFloor`, B1 산술 실패면 해제 없이 오류) → 0 주면 해제(B2 L1586, `release(ProposalRefused)` · a129 줄 `confirmed_floor_zero`) → Guardian 발행(B3 L1608 거절이면 critical `exit.proposal_refused` · 해제) → intent 부착(B4) → 주문 의도(B5) → `Place`(L1635, 보호면 Critical 예산 B6) → 보호면 하한가 시도 표시(B7) → 결과 switch(B8): 확정(B9) · 모호(B10 — 무장 유지) · 종목 진행 중(B12 — 지연 · 취소 해제) · 기록 미종결(B13 — 무장 유지 · 오류) · 그 밖(B15 default — `alertProposalRefused` · a197 대기열(B17 `externalBuyOpens`) · 해제).

**a225 편집 결과(3.1 · 3.2).** 3.2: ① `applyFloor` 반환값 넷째(`floorApplies`)를 받고, B1(하한 산술 실패) 뒤 · `line :=` 앞에 `submitQuantity, capped = o.capAtSellable(m, proposal, submitQuantity, capped, floorApplies)` 한 줄(분기 없음 — 상한 · 소비 · 대기열 지움 · warn 은 새 파일 a225_sellable_cap.go). 그래서 `line` · `capped` · Guardian 수량 · 주문 의도 · Place 가 상한 뒤 값을 씀(D6). ② B15 default 안 a197 갈래(B17) 뒤에 새 갈래 `if sellableCapOpens(proposal, out) { o.noteSellableRefusal(m) }`(B18 — 옛 B18 은 B19). B1~B17 조건 무편집.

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

Exact AST return positions: 1603:3, 1615:3, 1634:3, 1643:3, 1651:3, 1678:3, 1688:3, 1693:3, 1702:3, 1724:3

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `if at 1599:2` | `if err != nil {` | 원문 참조 | return(L1603) | taken: `TestA129DEveryOtherOutcomeLeavesOneLineAfterItsRelease` |
| B2 | `if at 1608:2` | `if isZeroQuantity(submitQuantity) {` | 원문 참조 | return(L1615) | taken: `TestAZeroFloorSubmitsNothingAndLeavesTheLevelProposable`, `TestAFloorThatCannotBeComputedSellsNothing` 외 17 |
| B3 | `if at 1630:2` | `if err != nil {` | 원문 참조 | return(L1634) | taken: `TestA129DEveryOtherOutcomeLeavesOneLineAfterItsRelease`, `TestA129OAFailedReleaseStillSurfaces` |
| B4 | `if at 1641:2` | `if err := o.opts.Journal.AttachExitIntent(ctx, m.position.ID, intentID); err != nil {` | 원문 참조 | return(L1643) | taken: `TestA129DEveryOtherOutcomeLeavesOneLineAfterItsRelease` |
| B5 | `if at 1647:2` | `if err != nil {` | 원문 참조 | return(L1651) | 시험 없음(본문 미실행) — 조건만 평가: `TestAFailedObservationHoldsTheJudgement`, `TestABaselineBreachProposesTheWholePosition` |
| B6 | `if at 1654:2` | `if isProtective(proposal) {` | 원문 참조 | — | taken: `TestABaselineBreachProposesTheWholePosition`, `TestABreachDisplacesAnOutstandingTakeProfit` 외 112 |
| B7 | `if at 1663:2` | `if isProtective(proposal) {` | 원문 참조 | — | taken: `TestABaselineBreachProposesTheWholePosition`, `TestABreachDisplacesAnOutstandingTakeProfit` 외 111 |
| B8 | `switch at 1668:2` | `switch {` | 원문 참조 | — | 시험 없음(본문 미실행) — 조건만 평가: `TestAFailedObservationHoldsTheJudgement`, `TestABaselineBreachProposesTheWholePosition` |
| B9 | `case at 1669:2` | `case out.State == journal.StateConfirmed:` | 원문 참조 | return(L1678) | taken: `TestAFailedObservationHoldsTheJudgement`, `TestABaselineBreachProposesTheWholePosition` 외 85 |
| B10 | `case at 1679:2` | `case out.State == journal.StateInDoubt \|\| out.State == journal.StateUnresolvedInDoubt:` | 원문 참조 | — | taken: `TestAnInDoubtSubmissionKeepsTheProposalArmed`, `TestA129DEveryOtherOutcomeLeavesOneLineAfterItsRelease` 외 12 |
| B11 | `if at 1684:3` | `if out.State == journal.StateUnresolvedInDoubt {` | 원문 참조 | return(L1688) | taken: `TestA129DEveryOtherOutcomeLeavesOneLineAfterItsRelease` |
| B12 | `case at 1689:2` | `case out.Reason == execgw.ReasonSymbolInFlight:` | 원문 참조 | return(L1693) | taken: `TestA129DEveryOtherOutcomeLeavesOneLineAfterItsRelease`, `TestA129OAFailedReleaseStillSurfaces` |
| B13 | `case at 1694:2` | `case out.AttemptID != "" && out.State != journal.StateNotDispatched && out.State != journal.StateFailedConfirmed:` | 원문 참조 | — | taken: `TestA129DEveryOtherOutcomeLeavesOneLineAfterItsRelease`, `TestA094AnUnrecordedOutcomeKeepsTheProposalArmed` |
| B14 | `if at 1698:3` | `if err == nil {` | 원문 참조 | return(L1702) | taken: `TestA129DEveryOtherOutcomeLeavesOneLineAfterItsRelease` |
| B15 | `case at 1704:2` | `default:` | 원문 참조 | — | taken: `TestARefusedProposalReleasesTheLevelAndAlerts`, `TestA129DEveryOtherOutcomeLeavesOneLineAfterItsRelease` 외 53 |
| B16 | `if at 1706:3` | `if detail == "" && err != nil {` | 원문 참조 | — | 시험 없음(본문 미실행) — 조건만 평가: `TestARefusedProposalReleasesTheLevelAndAlerts`, `TestA129DEveryOtherOutcomeLeavesOneLineAfterItsRelease` |
| B17 | `if at 1711:3` | `if externalBuyOpens(proposal, out) {` | 원문 참조 | — | taken: `TestA197AnExternalBuyIsCancelledAtTheCycleEndAndTheStopFollows`, `TestA197TheToggleOffReadsAndCancelsNothing` 외 24 |
| B18 | `if at 1715:3` | `if sellableCapOpens(proposal, out) {` | 원문 참조 | — | taken: `TestA225ALedgerSellRefusalGoesOutWithinSellableNextCycle`, `TestA225EvidenceOpsQueries` 외 14 |
| B19 | `if at 1719:3` | `if out.State == journal.StateFailedConfirmed {` | 원문 참조 | return(L1724) | taken: `TestARefusedProposalReleasesTheLevelAndAlerts`, `TestA129DEveryOtherOutcomeLeavesOneLineAfterItsRelease` 외 53 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `exitLimitPrice` | 기계 열거(post-edit) | 원문 L1597 참조 | AST L1597 |
| `o.clk.Now` | 기계 열거(post-edit) | 원문 L1597 참조 | AST L1597 |
| `o.applyFloor` | 기계 열거(post-edit) | 원문 L1598 참조 | AST L1598 |
| `isProtective` | 기계 열거(post-edit) | 원문 L1598 참조 | AST L1598 |
| `o.noteExitOrder` | 기계 열거(post-edit) | 원문 L1601 참조 | AST L1601 |
| `because` | 기계 열거(post-edit) | 원문 L1602 참조 | AST L1602 |
| `exitOrderLineFor` | 기계 열거(post-edit) | 원문 L1602 참조 | AST L1602 |
| `o.capAtSellable` | 기계 열거(post-edit) | 원문 L1606 참조 | AST L1606 |
| `isZeroQuantity` | 기계 열거(post-edit) | 원문 L1608 참조 | AST L1608 |
| `o.release` | 기계 열거(post-edit) | 원문 L1613 참조 | AST L1613 |
| `line.because` | 기계 열거(post-edit) | 원문 L1614 참조 | AST L1614 |
| `o.opts.Issuer.IssueReduction` | 기계 열거(post-edit) | 원문 L1618 참조 | AST L1618 |
| `costs.Market` | 기계 열거(post-edit) | 원문 L1621 참조 | AST L1621 |
| `strings.ToLower` | 기계 열거(post-edit) | 원문 L1621 참조 | AST L1621 |
| `strings.TrimSpace` | 기계 열거(post-edit) | 원문 L1621 참조 | AST L1621 |
| `fmt.Sprintf` | 기계 열거(post-edit) | 원문 L1627 참조 | AST L1627 |
| `o.alertProposalRefused` | 기계 열거(post-edit) | 원문 L1631 참조 | AST L1631 |
| `err.Error` | 기계 열거(post-edit) | 원문 L1631 참조 | AST L1631 |
| `o.opts.Journal.AttachExitIntent` | 기계 열거(post-edit) | 원문 L1641 참조 | AST L1641 |
| `fmt.Errorf` | 기계 열거(post-edit) | 원문 L1643 참조 | AST L1643 |
| `o.sellIntent` | 기계 열거(post-edit) | 원문 L1646 참조 | AST L1646 |
| `o.alertRefused` | 기계 열거(post-edit) | 원문 L1648 참조 | AST L1648 |
| `accountbudget.WithPriority` | 기계 열거(post-edit) | 원문 L1653 참조 | AST L1653 |
| `o.opts.Submit.Place` | 기계 열거(post-edit) | 원문 L1657 참조 | AST L1657 |
| `o.opts.lowerLimitBoard.markProtectiveAttempt` | 기계 열거(post-edit) | 원문 L1664 참조 | AST L1664 |
| `line.placed` | 기계 열거(post-edit) | 원문 L1667 참조 | AST L1667 |
| `o.log` | 기계 열거(post-edit) | 원문 L1670 참조 | AST L1670 |
| `string` | 기계 열거(post-edit) | 원문 L1673 참조 | AST L1673 |
| `o.noteUnblocked` | 기계 열거(post-edit) | 원문 L1677 참조 | AST L1677 |
| `o.noteDelay` | 기계 열거(post-edit) | 원문 L1690 참조 | AST L1690 |
| `externalBuyOpens` | 기계 열거(post-edit) | 원문 L1711 참조 | AST L1711 |
| `o.noteExternalBuyBlock` | 기계 열거(post-edit) | 원문 L1712 참조 | AST L1712 |
| `sellableCapOpens` | 기계 열거(post-edit) | 원문 L1715 참조 | AST L1715 |
| `o.noteSellableRefusal` | 기계 열거(post-edit) | 원문 L1716 참조 | AST L1716 |

## State mutations and fallbacks

- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임(편집 전 판은 git 역사의 1.4 커밋 06ad0d814 · 2.1 커밋 1c64bc1e3).

## Safety conclusion

- Safe edit boundary: L1584 뒤 · L1585 앞 상한 한 줄 · B15 안 대기열 넣기 한 갈래. B1~B14 · B16~B18 조건 무편집.
- High-risk impact: yes(보호 손절의 제출 수량 · 제출 여부).
