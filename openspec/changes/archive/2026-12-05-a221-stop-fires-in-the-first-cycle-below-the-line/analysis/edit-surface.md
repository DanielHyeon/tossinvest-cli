# a221 편집 표면(tasks 1.3 — design `529e7d7ba` r1 처분 반영)

- 기준: worktree `/home/daniel/tossos-work/a221`, 브랜치 `feat/a221-stop-fires-in-the-first-cycle-below-the-line`, Go 소스 = base `412636f8d` 와 같은 바이트
  (`internal/app/engine/exitloop.go` sha256 `4d7dd7832ada25a3…` — 증거 `ast-evidence/` 와 같음, base 뒤 커밋은 문서뿐).
- 줄 번호는 전부 그 소스. 분기 번호(Bn)는 tools/logic-map 산출물: 편집 대상 넷(`workingSet` 포함 — design D3 개정)은 1.4 번들
  `function-logic/*/ast.json`(같은 logic-map 바이너리, `workingSet` 분기 목록은 1.3 스크래치 추출과 JSON 동일 확인).
- 호출 관계: CodeGraph v1.6.7 `codegraph_explore`(primary checkout 색인 — exitloop.go 같은 바이트) + 현재 HEAD `rg` 로 재검증. 함수 단위 집계와 자리 수가
  다르면 자리 수는 `rg` · AST 값을 씀.
- 표기: **확인함** = AST · rg · 원문 줄로 잰 것. **추정** = 코드 읽기 · 논증뿐이고 시험하지 않은 것. 생산 코드 · 기존 시험 편집 0. 운영 config · 저널 · 콘솔 미접근.

## 결론

| 항목 | 판정 |
|---|---|
| 편집할 기존 생산 함수 | `ExitObserver.ObserveOnce` · `ExitObserver.record` · `ExitObserver.clearTheSymbol` · **`ExitObserver.workingSet`**(design D3 개정 `529e7d7ba` — 자격 유도 재사용, §3 권고 D3-i: L759-769 a150 덮어쓰기 블록만 순수 헬퍼로 뺌) 넷(+ `clearResult` · `managed` · `ExitCycle` 타입 필드 — 함수 아님). 새 함수(단일 포지션 읽기 · 덮어쓰기 헬퍼)는 **새 파일**에 둠(같은 파일에 넣으면 unified=0 훅이 이웃 함수에 걸려 FLM 요구가 늘 수 있음 — 기억 「Logic Map은 계획보다 항상 많다」). |
| 호출자 | `ObserveOnce` 생산 2(`Run` exitloop.go:457 · tracer.go:300) · `workingSet` 생산 1(exitloop.go:537) + 직접 부르는 태그 시험 4 파일 · `record` 생산 2(judgeRatchet :1156 · judgeLadder :1230) · `clearTheSymbol` 생산 1(record :1458), 시험 직접 호출 0. CodeGraph 의 `workingSet` 「16 callers」 · `ObserveOnce` 「27 callers」 는 함수 단위 집계(증거 §8-6 과 같은 모양) — 자리 수는 rg. 확인함 |
| **D3 권고** | **D3-i: 그 포지션만 읽는 새 함수 + 자격 유도는 이미 있는 판정 함수와 새 순수 헬퍼(a150 덮어쓰기)를 workingSet 과 함께 씀.** workingSet 편집은 L759-769 블록을 헬퍼 호출로 바꾸는 한 곳 — continue · `markHeld` · `unmarkHeld` 위치 무변이라 a090 census 키 무변(§3.2). workingSet 의 쓰기 · 경보가 있는 갈래(openState · 손상/신원 격리 쓰기 · 보호 대사 · 경보)는 새 읽기에서 전부 「재판정 무산 = 보류」 — 다음 주기 workingSet 이 HEAD 대로 함. 대안 D3-ii(포지션 본문 전체를 판정/행동으로 쪼갬)는 a090 census 11 키가 다른 함수로 옮겨 `TestA090R15…` 둘이 깨지고 High-risk 함수 재구성이 커짐 → 권하지 않음, Manager 결정. 전체 재호출(후보 B)은 설계가 금지(§2.1 W3 · r1 P1-1 실측). 확인함(코드 · AST · census 원문), 시험 미실측 |
| **D2 · D2b 권고** | 첫 판(보류 갈래 그대로)의 재확인은 **읽기만**: `LiveOrdersForSymbol` · `UnsettledOnSymbol` + (발의가 무장돼 있으면) `Journal.ExitIntentAttempts(intent)` 판정을 `ReleaseClearedExitProposal` 과 **같은 허용식**(`releasesUnaccepted() \|\| ORDERS_CLOSED`, exit_proposal_release.go L90-94)으로 봄 → 소유 모호 · 종결 증거 없음은 첫 판에서 재판정 0. 실제 해제는 재판정 판의 `clearTheSymbol` 이 HEAD 경로(B13 뒤 L1807-1820)로 함 — 해제가 보류 행보다 먼저 오는 HEAD 에 없는 조합을 안 만듦(§4). 확인함(코드), 시험 미실측 |
| 깨질 기존 시험 | 확정 4(증거 §5.1, 후보 B 판 engine · exitpolicy · journal 태그 전체 실측): `TestABreachDisplacesAnOutstandingTakeProfit` · `TestA220OneRCrossingKeepsJudging` · `TestA218OffJudgementsMatchTheHeadGolden` · `TestA163TheJudgementFunctionsRenderExactlyAsBeforeTheChange`. **조건부 2**: D3-ii 를 고르면 `TestA090R15WorkingSetExitsAreTheFrozenTenAndTheMarkSitsBeforeThem` · `TestA090R15TheCensusCatchesTheFiveMutations`(a090_workingset_exits_test.go — workingSet 루프 본문을 파싱). D3-i 면 안 깨짐(추정 — 3.3 실측). 그 밖에 새로 찾은 것 0(소스 읽는 census 8 파일 · a166 shapes.json · cmd/tossctl 대조 — §5). D2 확정(보류 먼저 기록)이라 A218 골든 값은 후보 B 판과 다름(`events=` 하나 더 — 골든 재생성 값만, 추정). |
| gate ⑤ 번들 | 생산 4(+ `workingSet`) + 시험 함수 2(`TestABreachDisplaces…` · `TestA220OneRCrossing…` — 본문 편집). A218 골든은 `testdata/a218_off_golden.txt` 데이터, A163 핀은 패키지 변수 `a163JudgementRenderHashes` — 함수 본문 아님 → 번들 불요(check_analysis 는 함수 범위와 겹치는 훅만 셈, `_changed_existing_functions`). |
| a166 census | 대상 아님 — `internal/accountbudgetruntime/testdata/a166-wiring/shapes.json` 90 키 중 exitloop.go · 편집 대상 함수 0(키 열거 확인함). |
| 겹침 | a222 = 같은 `ObserveOnce`(B6 · B7 사이 L573/575 새 갈래) · a223 = `ExitObserver.breakEven` 과 `a220_same_stage_recovery_test.go` 의 다른 시험 함수. 늦게 착지하는 쪽이 번들 재생성(§6). |
| design 과 다른 점 · 결정 필요 | §7 — `529e7d7ba` 로 둘 해소(후보 B 모양 금지 · D4 보류 먼저). 남은 것: (1) 재판정 판에서 해제가 실패하면 둘째 보류 행(재판정 「무산」 이 아니라 「재판정 결과 = 보류」), (2) 발의 없는 매도(withPending=false)의 소유 모호는 `ExitIntentAttempts` 로 못 거름 — HEAD 다음 주기와 같은 사각을 한 주기 앞당김, (3) a150 보호 대조 오류인데 workingSet 이 판정을 계속하는 갈래(B 오류 뒤 L672 조건이 거짓 = `ok \|\| protection.Policy != nil`)를 새 읽기는 보류로 둠. 문서는 고치지 않음 — Manager 결정. |

## §1 호출자와 편집 지점(AST)

| 함수 | 범위 | 분기 | 편집 예정 자리 |
|---|---|---|---|
| `ObserveOnce` | L515-594 | 8(B1 L528 SLO 양보 · B2 L538 workingSet 오류 · B3 L543 빈 목록 · B4 L556 observe 오류 · B5 L565 range · B6 L567 시세 없음 · B7 L575 임대 만료 · B8 L584 judge 오류) | B8 의 반환 처리 + 순회 뒤 · `reportSourceAge`(L590) 앞 |
| `record` | L1375-1518 | 19 | B12 L1462(`!cleared.cleared`) 안 — 지금 L1465 noteDelay · L1466 noteClearFailure · L1467 orderable=false · L1468 working_order_not_cleared |
| `workingSet` | L620-780 | 31(번들 `function-logic/internal-app-engine--exitobserver.workingset/ast.json`) | L759-769 a150 덮어쓰기 블록 → 순수 헬퍼 호출(D3-i). 그 밖 무편집 |
| `clearTheSymbol` | L1722-1824 | 17 | B4 L1738 순회 안 B12 L1802(매도 취소 접수 → L1804) 표시 + B13 L1807 앞 재확인 블록(+ B16/B17 L1816-1820 의 「이미 풀림」 처리) |

호출 사슬(증거 §3 재확인): `ObserveOnce` B8 L584 → `judge` → `judgeRatchet` L1156 / `judgeLadder` L1230 → `record` → B9 else → `clearTheSymbol` L1458.

## §2 부수효과 전수

### 2.1 `workingSet`(L620-780, AST 분기 31 · 호출 38) — 재호출하면 무엇이 다시 일어나나

| # | 자리(AST 호출 줄) | 종류 | 새 `&ExitCycle{}` 로 재호출(후보 B) | 진짜 `&cycle` 로 재호출 |
|---|---|---|---|---|
| W1 | L621 `Journal.Positions` · L625 `OpenExitStateResults` | 원장 읽기 | 읽기 2 회 더(브로커 0) | 같음 |
| W2 | B6 L639 → L644 `cycle.Unmanaged++` · L645 `alertUnmanaged` | 집계 · 알림 | 집계는 버려지는 cycle 에(무해) · 알림은 `o.unmanaged` 래치(L1930)로 중복 0 | **`cycle.Unmanaged` 중복 계수** · 알림 래치로 중복 0 |
| W3 | L649 `markHeld(cycle, p)` | a090 메모리 집계 | **`unobservedTally`(exit_unobserved.go L93-103)가 owner 다른 cycle 을 보고 `o.cycleUnobserved` 를 새로 만들어 이 주기 집계(held · causes · judged)를 버림 → `settleUnobserved(&cycle)`(L142-151)가 owner 불일치로 tally=nil → `o.unobserved = nil`: 모든 포지션의 미관측 기점 · 연속 기록 삭제, 이 주기 미관측(시세 없음 · 만료) 포지션 계수 0** | `held[p.ID]` 재설정(같은 값) · 기존 기록 있으면 기점 불변 — 무해 |
| W4 | L655 `StrategyProtectionForPosition` | 원장 읽기(SELECT 만, strategy_protection_read.go L105-) | 읽기 더 | 같음 |
| W5 | L663 `ReconcileStrategyProtection` | 원장 쓰기(진입 차단 래치) | 불일치 포지션에서 다시 호출 — 명령 키 `protection-<gen>` 로 멱등(strategy_protection_reconcile.go L36-38) | 같음 |
| W6 | L668-669 `cycle.Err` | 집계 | 버려짐 | 첫 오류 보존이라 무해 |
| W7 | L671 `queueStrategyProtectionAlert` | 메모리 대기열 `o.protectionAlerts` 추가 + `logErr` | **같은 key 사건이 대기열에 둘** → 주기 끝 `flushStrategyProtectionAlerts`(strategy_protection.go L29-38)가 `RecordCritical` 두 번 · 오류 로그 두 줄 | 같음 |
| W8 | L680 `openState` · L695 `cycle.Opened++` | 원장 쓰기(상태 열기) | 첫 호출이 열었으면 재호출은 `ok`(상태 있음)라 안 닿음 | 같음 |
| W9 | L689 `unmarkHeld` | a090 집계 | W3 과 같은 버려지는 tally | 무해 |
| W10 | L699 · L746 `QuarantineExitSnapshot` + L709 · L756 `announceQuarantine` | 원장 쓰기 + 알림 | 활성 격리가 있으면 그것을 돌려줌(exit_snapshot.go `quarantineExitSnapshotTx` L554-565 — 멱등), 알림은 `quarantineAnnounced` 래치(exit_quarantine_announce.go L61-70) | 같음 |
| W11 | L712 `ActiveExitSnapshotQuarantine` | 원장 읽기(ReadOnly tx) | 읽기 더 | 같음 |
| W12 | L735 `o.log(EventExitSnapshotQuarantined …「re-judged once」)` | 로그 | **재판정 대상 포지션마다 로그 한 줄 더**(「한 번 재판정」 문장이 한 주기에 두 번) | 같음 |
| W13 | L764 `riskcalc.CompareDecimal` · L767 `state.Baseline = admitted` | 순수 · 지역 | — | — |

판정: (b) 「재호출에 부수효과 없음」 은 **거짓**(W3 · W7 · W12, 진짜 cycle 이면 W2 도). 후보 B 실측(`experiments/candidateB.diff` L39 `o.workingSet(ctx, &ExitCycle{})`)은 W3 경로를 탔다 — 증거 §8-2 의 「시험하지 않음」 이 이것. 확인함(코드 · AST 위치), 시험 미실측.

### 2.2 재판정 판에서 `judge` 이하가 다시 하는 일(편집 전 코드)

| 자리 | 첫 판정 뒤 새로 읽은 상태로 다시 부를 때 |
|---|---|
| `judge` L1043 `noteHeldProposal` | 발의가 풀렸으면 `!Pending()` 즉시 false(exit_held_proposal.go L127) — 부수효과 0. 안 풀렸으면 park · 종결 대기 기록(각자 래치) |
| `judge` L1050-1064 재판정 도장 `StampExitSnapshotQuarantineSelector` | **새로 읽은 m 의 `reJudge` 가 참일 때만**. 도장은 `selector_revision` 을 현재 값으로 써서 `NeedsReJudgement` 를 거짓으로 만듦(exit_snapshot.go L783-786 · L949-) |
| `judge` L1047 · L1069 · judgeRatchet/Ladder `alertRefused` · L1145/L1215 `clearRefused` | `o.refused` 래치(L1951) — 중복 알림 0 |
| `raiseTrailingFloor` · `dropBreachedAdmittedFloor` · `trailingFloorMustYield` | 판정 입력 계산(메모리) — 새 상태 · 같은 시세로 다시 계산 |
| `record` → `clearTheSymbol` | 원장 읽기(LiveOrdersForSymbol · UnsettledOnSymbol · 남은 주문의 ConfirmedCancelOf). 작업 중 주문이 남아 있으면 취소가 다시 나갈 수 있음(mutation — 조회 아님) |
| `record` L1490 `RecordExitJudgementResult` | 판정 행 기록(감사 추적) · 무장 |
| `record` L1515 `cycle.Proposed++` · `submit` | 무장됐을 때만 한 번 |
| `ObserveOnce` 의 `cycle.Judged` · `noteJudged` · `giveback.judged` · `reportSourceAge(states)` | 순회 안 · 뒤에서 한 번 — 재판정 블록이 다시 부르지 않으면 중복 0(D5) |
| `recordGivebackMarks`(defer) | `giveback.states`(첫 읽기의 m)로 계산 — US 본전에 첫 읽기 수량을 씀(a218_giveback.go L100-103). a223 뒤엔 본전이 수량 무관 |

### 2.3 `record` · `clearTheSymbol` 의 메모리 장부

- `record` B12 L1465 `noteDelay`: 첫 호출은 시각만 적음(L2014-2016, 알림 0). L1466 `noteClearFailure`: `countable` 이면 연속 실패 +1, `DefaultCriticalAttempts` 에 닿으면 critical(exit_held_proposal.go L275-293). B13 L1470-1471 `clearDelay` · `endClearStreak` 가 둘 다 지움.
- `clearTheSymbol` L1801 `noteClearCancelConfirmed` = `o.clearCancelLogged` 의 키 삭제뿐(a198_clear_cancel_log.go L120-122) — **원장 기록 아님**. 취소의 원장 흔적은 게이트웨이 `Submit.Cancel` 이 쓰는 CANCEL attempt(추정 — 증거 §8-4).

## §3 D3 — 권고 D3-i 와 근거(design `529e7d7ba` 기준)

design D3 개정: 전체 재호출 금지, 그 포지션만 읽되 자격 판정(격리 · identity · 격리 재판정 · a150 overlay)은 `workingSet` 과 같은 유도를 재사용.
이 절은 그 「같은 유도」 를 어디까지 함수로 뺄지의 권고다. 처음 판(§3 무편집 권고)은 이 개정으로 대체됨.

### 3.1 workingSet 의 자격 유도는 이미 대부분 함수다

| 자격 판정 | workingSet 자리(AST) | 이미 함수인가 | 새 단일 포지션 읽기에서 |
|---|---|---|---|
| 보유 아님 | B5 L636 `p.State == PositionClosed \|\| isZeroQuantity(p.Quantity)` | 예(`isZeroQuantity`) | 같은 식 → 무산 |
| 미관리 | B6 L639 `!p.ExitEligible()` | 예 | → 무산(알림 · `Unmanaged` 없음) |
| a150 보호 대조 | L653-676 `StrategyProtectionForPosition` · `strategyProtectionMatchesExit` | 예(둘 다) | 읽기 오류 · 불일치 → 무산(래치 `ReconcileStrategyProtection` · 경보 없음) |
| 상태 없음 | L679 `!ok` → `openState`(쓰기) | — | → 무산(첫 판 기록 뒤라 상태가 있어야 함 — 없으면 이상) |
| 손상 | L698 `result.Corruption != nil` → 격리 쓰기 | — | → 무산(격리 쓰기 · 알림 없음) |
| 활성 격리 | L712-743 `ActiveExitSnapshotQuarantine` · `q.NeedsReJudgement()` | 예 | 활성이면 무산(첫 판의 보류 기록이 격리 재판정 해제를 같은 tx 로 커밋했으면 비활성 — design D2) |
| 정책 신원 | L744 `managedPolicyIdentity(state, p.Adopted())` | 예(순수) | 오류 → 무산(격리 쓰기 없음) |
| a150 admitted floor 덮어쓰기 | L759-769(분기 2: `protection.Policy != nil && PositionGeneration == InstanceSeq` · `CompareDecimal … cmp > 0`) | **아니오 — 인라인** | **같은 헬퍼로**(D3-i) |

따라서 「따로 다시 구현」 될 수 있는 것은 덮어쓰기 블록뿐이다. 나머지는 같은 함수를 같은 순서로 부르는 것이고, 쓰기 · 경보가 붙은 갈래는 새 읽기에서 전부
「재판정 무산 = 보류」 로 접는다(그 포지션의 보류 행은 이미 커밋돼 있음 — design D2). 그 갈래의 쓰기 · 경보는 다음 주기 workingSet 이 HEAD 대로 한다.

### 3.2 권고 D3-i — 덮어쓰기 블록만 순수 헬퍼로

- workingSet 편집: L762-769 를 `state, floorExpectedState := <헬퍼>(p, state, protection)` 한 문장으로(같은 의미). 새 읽기도 같은 헬퍼를 부름.
- a090 census(a090_workingset_exits_test.go): `a090Exits` 는 포지션 루프 본문의 continue · return · panic 과 그 조건 경로만 세고(L78-), 구조 검사는 `markHeld` 가
  B6 블록 바로 뒤(L191) · `unmarkHeld` 가 `opened.PositionID == ""` 블록 첫 문장(L206)인지만 봄. 변이 시험의 바늘(`markHeld` 줄 · `unmarkHeld` 줄 · b6Tail · b8Continue ·
  b5Tail)도 덮어쓰기 블록 밖. 덮어쓰기 블록에는 이탈이 없으므로 **census 키 11 개 · 구조 검사 둘 다 무변**(추정 — 3.3 에서 실행으로 확인).
- workingSet 을 소스로 읽는 다른 시험: `rg '"workingSet"|Name == "workingSet"'` → a090 하나뿐(확인함). A163 렌더 핀 목록 밖 · a166 shapes.json 밖.
- workingSet 을 직접 부르는 태그 시험(a150_exit_protection_test.go 13 자리 · a218_admitted_floor_breach_test.go)은 `floorExpectedState` · `state.Baseline` 결과를 단언 —
  같은 의미의 헬퍼면 통과해야 함(이 시험들이 헬퍼의 행동 시험이 됨). 1.4 BTM 커버리지 후보에 이 파일들을 넣음.
- 편집 대상이 되므로 1.4 에 `ExitObserver.workingSet` 번들을 만듦(design D3 「둘 다 FLM」).

### 3.3 대안 D3-ii 와 기각 사유(Manager 결정)

포지션 본문 전체를 「판정(순수) → 행동(쓰기 · 경보)」 으로 쪼개 두 호출자가 판정을 공유하는 모양. 유도 공유는 완전해지지만:
(1) 11 개 이탈의 조건 경로가 다른 함수로 옮겨 a090 census 가 깨지고(`TestA090R15WorkingSetExitsAreTheFrozenTenAndTheMarkSitsBeforeThem` ·
`TestA090R15TheCensusCatchesTheFiveMutations`), census 를 새 함수에 맞춰 다시 세워야 함. (2) High-risk 함수(31 분기)의 재구성 — 격리 행 순서 · `cycle.Err` 첫 오류 보존 ·
`markHeld` 위치 같은 불변식을 전부 다시 증명해야 함. a221 의 결함 수리 범위를 넘음(YAGNI).

### 3.4 남는 차이(전부 보류 쪽 — HEAD 와 같은 한 주기 지연)

1. a150 보호 대조가 오류인데 workingSet 은 판정을 계속하는 갈래(오류 뒤 L672 조건 거짓 = `ok || protection.Policy != nil`) — 새 읽기는 무산. 손절 지연은 HEAD 와 같은 한 주기.
2. 새로 읽은 `p.InstanceSeq` 가 첫 판 m 과 다르면 무산(세대가 바뀌면 같은 시세 재판정의 전제가 깨짐).
3. 읽기는 `Journal.Positions` · `OpenExitStateResults`(workingSet 과 같은 함수 — `Journal.ExitState(ctx, id)` 는 completed · lifecycle 걸름이 없고 `Corruption` 을 버림,
   apply_hook.go L620-625 vs exit_snapshot.go L725-727) · `ActiveExitSnapshotQuarantine` · `StrategyProtectionForPosition`(SELECT 만). 브로커 0 · 원장 쓰기 0 · 알림 0 ·
   `markHeld`/`unmarkHeld` · `cycle` 접근 0 → 미관측 집계(W3) 무변(spec 「바꾸지 않는다」, 변이 M6).

## §4 D2 · D2b — 첫 판 재확인은 읽기만, 해제는 재판정 판에서

design D2(보류 먼저 기록 · 그 뒤 재판정 표시)와 D4(두 행)는 `529e7d7ba` 로 확정 — 처음 판의 §4 권고와 같은 결론(후보 B 의 첫 판 미기록이 격리 재판정 포지션 손절을
멈춘다는 §4.1 결함은 Manager r1 BLOCKER-1 실측과 같음).

### 4.1 재확인을 어디서 · 무엇으로

- 첫 판 `clearTheSymbol` 의 재확인(이 주기 매도 취소만이 원인일 때): `LiveOrdersForSymbol` · `UnsettledOnSymbol`, 그리고 발의가 무장돼 있고 `withPending` 이면
  `Journal.ExitIntentAttempts(ctx, m.state.PendingIntentID)`(exit_proposal_release.go L74 — 원장만, 해제 tx 안의 같은 `exitIntentAttemptsQ`)의 `Verdict` 를
  `ReleaseClearedExitProposal` 의 허용식 `v.releasesUnaccepted() || v == ExitIntentOrdersClosed`(L90-94)로 봄. 허용식을 옮겨 적지 말고 journal 쪽에 이름 붙인 판정 하나로
  두는 것을 권함(기억 「옮겨 적은 코드는 양쪽을 다 못 박아야 한다」 — journal 편집이 생기므로 Pre-Edit 결정).
- 결과는 첫 판에서 **해제하지 않음**. HEAD 의 보류 갈래는 해제 없이 보류를 기록함(B13 `!res.cleared` → return, 해제는 그 뒤 L1807-1820 — 치움일 때만). 첫 판에서 해제하면
  「해제 → 보류 행」 이라는 HEAD 에 없는 조합이 생김.
- 재판정 판: 새로 읽은 상태로 `judge` → `record` → `clearTheSymbol` 이 HEAD 경로 그대로 — 종결된 매도는 `LiveOrdersForSymbol` 에서 빠졌고 미종결 0 이면 `res.cleared` →
  발의가 아직 무장돼 있으면 `ReleaseClearedExitProposal`(D2b 의무 통과), 종결 적용 훅이 이미 풀었으면 새 상태가 `!Pending()` 이라 해제 호출 없이 치움.
  후보 B 의 「released=false · ORDERS_CLOSED 면 `ExitState` 로 다시 봄」 땜질(candidateB.diff L141-145)은 새 상태를 읽으면 불요.

### 4.2 남는 결정(Manager)

1. 재판정 판에서 해제가 실패하면(두 읽기 사이 원장이 바뀜 — 종결 증거는 단조라 이론상 드묾) 재판정 `record` 가 다시 보류 행을 씀 → 그 주기 보류 행 둘.
   spec 「재판정 무산 → 종전 보류 기록」 과 모양이 다름(무산이 아니라 재판정 결과가 보류). 허용할지, 재판정 판의 보류는 기록하지 않을지.
2. 발의 없는 매도(withPending=false, D−4.3-1)는 `ExitIntentAttempts` 대상이 없음 — 소유가 모호해 `LiveOrdersForSymbol` 에서 빠진 주문(fills.go `COUNT(DISTINCT owner.intent_id)=1`)을
   이 재확인은 못 거름. HEAD 도 다음 주기에 같은 목록으로 치움을 판정하므로 새 사각은 아니고 한 주기 앞당김. 주문 번호별 종결 증거 읽기를 더할지.
3. 보류 판의 `noteDelay` · `noteClearFailure` 는 D2 로 그대로 돎 — 앞 주기 연속 실패가 `DefaultCriticalAttempts − 1` 이면 손절이 나가는 같은 주기에 「연속으로 치우지 못했다」
   critical 이 한 번 나갈 수 있음(재판정 성공 판의 L1470-1471 이 지움). 시험 기대값에 적을 것.
4. `DecisionID` 충돌 없음: `SnapshotID`(InputDigest 포함, exitpolicy/snapshot.go L253-256)에 `PendingAction` 이 들어가(L287 래더 · L305 래칫) 재판정은 다른 DecisionID →
   `ErrProposalPending`(exit_state.go L504-513)에 안 걸림. 발의가 안 풀린 채면 재판정 판도 치우기에서 보류로 감(fail-closed). 추정.

## §5 깨질 기존 시험

### 5.1 확정(증거 §5.1 실측 — 후보 B 판, `go test -tags tossos_testseams ./internal/app/engine ./internal/exitpolicy ./internal/journal`)

| 시험 | 파일 | 기대값이 사는 곳 | gate ⑤ |
|---|---|---|---|
| `TestABreachDisplacesAnOutstandingTakeProfit` | engine/exitloop_test.go L842-874 | 함수 본문 B3 L858 · B5 L864 | 번들(1.4) |
| `TestA220OneRCrossingKeepsJudging` | engine/a220_same_stage_recovery_test.go L131-157 | 함수 본문(`placedAt` 주기 · 목록, pending 색인 L140 · L153) | 번들(1.4) |
| `TestA218OffJudgementsMatchTheHeadGolden` | engine/a218_off_golden_test.go L90 | **데이터** `testdata/a218_off_golden.txt`(S1-ladder c5 줄 — `proposed=` · `events=` · `last=` · `places=` 포함) | 함수 무편집 → 번들 불요. 골든 머리의 「편집 전 HEAD 실행에서만 씀」 규칙을 이 change 가 의도적으로 넘음 — review 에 표로 |
| `TestA163TheJudgementFunctionsRenderExactlyAsBeforeTheChange` | engine/a163_judgement_pin_test.go L88 | **패키지 변수** `a163JudgementRenderHashes`(L52-63) — 편집 대상 중 `record` 만 핀됨(`ObserveOnce` · `clearTheSymbol` · `workingSet` 은 핀 목록 밖) | 함수 무편집 → 번들 불요. 갱신 주석 관례(L34-48 「aNNN 갱신 — 이유」)를 따름 |

D4 가 보류 먼저 기록으로 확정돼(`529e7d7ba`) 후보 B 판과 골든 값이 다름(S1-ladder c5 `events=` 가 하나 더 · `proposed=1`) — 깨지는 시험 집합은 같다고 추정(다른 시험은 취소 주기 판정 행 수를 세지 않음: `ExitEvents` 를 읽는 engine 시험 13 파일 중 취소 + 같은 주기 종결 모양은 위 골든뿐 — rg `len(events)|ExitEvents(` 후 눈으로 대조, 미실측).

### 5.2 소스를 읽는 census · 구조 시험(exitloop.go 를 파싱) — 영향 판정

| 시험 파일 | 보는 것 | a221 영향 |
|---|---|---|
| a163_judgement_pin_test.go | 렌더 핀 10 함수 · `SourceTimestamp` · `SourceAgeReport` 출현 census | `record` 핀만(위). 새 코드에 두 식별자를 쓰지 말 것 |
| a094_exit_clear_test.go L590 · L897 | `clearTheSymbol` 이 `UnsettledOnSymbol` 을 부름 · `RecoverPending` 참조 0 | 재확인이 `UnsettledOnSymbol` 을 더 부르면 그대로 통과 |
| a087_submit_structure_test.go | `submit` 순서 · `Run` 의 ObserveOnce → cycleComplete → Sleep 순서 | 무관 |
| a111_flat_exit_observation_test.go L1001 · L1170 | `observe` · `quoteUsable` 임대 배선, `ObserveOnce` 안 `MaxExitObservationCycle` 0 | 재판정 블록이 그 호출을 쓰지 않으면 무관 |
| a090_workingset_exits_test.go L46-60 · L150 | workingSet 의 포지션 순회 본문(이탈 11 키 · `markHeld`/`unmarkHeld` 위치 · 변이 바늘) | **D3-i 는 무영향(추정, §3.2), D3-ii 면 시험 둘 깨짐** |
| a071_readiness_assembly_test.go · a163_source_age_report_test.go · internal/position/eligibility_drift_test.go | 파일 목록 · 주석 줄 참조 · 진입 경로 | 무관 |

### 5.3 a166 census · 다른 패키지

- a166 `shapes.json` 90 키에 exitloop.go · exit_held_proposal.go 함수 0(키 열거). engine 쪽 키는 `engine.go` NewContext · NewOrderPath, `gateway.go` buildGateway · newGatewayReplay 뿐 — 편집 대상 아님. 확인함
- engine 을 추이 의존하는 패키지(`go list -deps -test ./...`): `cmd/tossctl` 하나뿐. 그 시험 중 관측기를 모는 7 파일에 주문 취소 모양 0(rg `cancel` — 문맥 취소뿐). 미실행 → 0 건 추정. 3.3 에서 `go test ./cmd/tossctl` 포함 권함.

## §6 다른 change 와 겹치는 훅

| change | 같은 함수 · 파일 | 겹침 | 늦게 착지하는 쪽이 할 일 |
|---|---|---|---|
| a222(`feat/a222-exit-observation-checks-quote-currency`) | `ExitObserver.ObserveOnce` 포지션 순회 — a222 는 B6 `continue` 뒤 · B7 앞(L573/575)에 새 갈래, a221 은 B8 L584 반환 처리 + 순회 뒤 블록 | **같은 함수 · 인접 훅**(다른 줄). 텍스트 충돌은 작을 것으로 추정, 그러나 번들(`ast.json` source_sha256 · 분기 번호)은 서로를 낡게 함 | 병합 뒤 `ExitObserver.ObserveOnce` 번들 재생성 · 분기 번호 재정렬(기억 「분기 번호는 위치다」). 의미상: a221 재판정은 순회에서 judge 에 닿은 포지션만 대상이고 같은 시세를 쓰므로 a222 거름을 우회하지 않음 — 재판정 블록에서 시세를 다시 거르지 않아도 됨(추정) |
| a223(`feat/a223-break-even-digits-do-not-quarantine`) | `ExitObserver.breakEven`(L1090-1100) · `a220_same_stage_recovery_test.go` 의 `TestA220ScaleInBreakEvenRise…` | a221 은 `breakEven` 무편집, 같은 시험 파일의 **다른 함수**(`TestA220OneRCrossingKeepsJudging`) | 같은 파일 병합 시 함수 단위로 갈림 — 번들은 함수별이라 재생성 불요(source_sha256 은 파일 단위라 **sha 는 낡음** → 착지 기록 전 재생성). a223 뒤 giveback 의 US 본전이 수량 무관해져 §2.2 마지막 줄 주의 소멸 |
| 공통 | `exitloop.go` 파일 sha | 셋 다 같은 파일 → 어느 쪽이 먼저 착지해도 나머지의 `exitloop.go` 번들 sha 가 낡음 | 늦은 쪽은 main 병합 뒤 자기 번들 전부 재추출(기억 「main 병합의 진짜 비용」) |

## §7 design 전제와 다른 점(문서 무편집 — Manager 결정)

`529e7d7ba`(r1 처분) 뒤 상태:

1. **해소** — D3 의 후보 B 모양(`workingSet(ctx, &ExitCycle{})`)이 a090 미관측 기록을 지움(§2.1 W3): design 이 전체 재호출을 금지함(r1 P1-1 실측과 같음).
2. **해소** — 후보 B 의 첫 판 미기록이 격리 재판정 포지션 손절을 멈춤: design D2 · D4 가 보류 먼저 기록으로 확정(r1 BLOCKER-1).
3. **남음(문장)** — D4 옛 문장의 「`noteClearCancelConfirmed` 기록」: 메모리 로그 중복 키 삭제뿐(a198_clear_cancel_log.go L120-122), 원장 기록 아님. 취소의 감사 흔적은
   게이트웨이 CANCEL attempt(추정). 개정 D4 는 이 문장을 뺐으므로 결정 영향 없음.
4. **남음(결정)** — §3.4-1 a150 보호 대조 오류 갈래 보류, §4.2-1 재판정 판 해제 실패 시 둘째 보류 행, §4.2-2 발의 없는 매도의 소유 모호, §4.1 허용식을 journal 에
   이름 붙인 판정으로 둘지(journal 편집 발생).
5. **남음(a150 floor)** — 처음 판 §7-3 의 「a150 admitted floor 포지션은 보류」 권고는 D3-i(같은 헬퍼로 덮어쓰기 재현)로 대체. 재판정 판의 `record` B5 L1425 울타리 ·
   `judge` L1066 `dropBreachedAdmittedFloor` 는 첫 판과 같은 입력(같은 시세 · 같은 덮어쓰기)이라 같은 갈래를 탐(추정 — design 시험 「a150 띠는 지금과 같다」 로 확인).
6. (참고) 재판정은 순회에서 `judge` 에 닿은 포지션만 · 같은 시세라 a222 의 시세 거름(B6 · B7 사이)을 우회하지 않음(§6, 추정).
