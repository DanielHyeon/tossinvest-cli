# a221 review

## Proposal-freeze 적대 리뷰 r1 (2026-12-04, HEAD 9943966ac) — BLOCKER 1 · P1 2 · P2 6 · P3 4

| ID | 요지 | 처분 (Manager) |
|---|---|---|
| BLOCKER-1 | 후보 B 는 첫 판정을 기록하지 않아 격리 재판정 포지션에서 도장만 찍히고 해제가 커밋되지 않음 → 운영자 해제 전까지 손절 없음(실측) | 수용 — 리뷰 제안 (나): 첫 판정은 HEAD 보류 갈래 그대로 커밋(해제 포함) 뒤 재판정(design D2). 시험 12 · M5 |
| P1-1 | `workingSet` 새 cycle 재호출이 다른 포지션 미관측 연속을 지움(실측) | 수용 — 전체 재호출 금지, 그 포지션만 · 같은 자격 유도 재사용(D3). spec 「바꾸지 않는다」, 시험 8 에 시세 없는 둘째 포지션, M6 |
| P1-2 | 시험 5 · M7 공허 통과(가짜 unsettled nil, 첫 읽기 미종결은 취소 전 반환), 실제 Gateway 갈래 미시험 | 수용 — 고정물 명시 · 갈래 도달 단언, 시험 1v(실제 execgw.Gateway) |
| P2-1 | 재판정이 `reportSourceAge` · `settleUnobserved` 앞이어야 | 수용 — D2 · 시험 14 · M9 |
| P2-2 | 무산 시 지연 타이머 · 연속 실패 계수 빠짐 | D2 로 해소(보류 갈래 그대로), 시험 6 이 확인 |
| P2-3 | 감사 SHALL 시험 없음 · Q1 의미 | D2 · proposal: 보류 행 → 재판정 행 두 행, 시험 1 · 8 |
| P2-4 | 값 불변 SHALL 시험 없음 | 시험 13(HEAD 다음 주기 판정과 동치) |
| P2-5 | 시험 7 고정물 미정 · M4 동등 변이 위험 | 시험 7 주입 방법, M4 재정의 |
| P2-6 | 목록에서 빠짐 ≠ 종결 증거(소유 모호) | D2b · 시험 5b · M8, 자격 유도 재사용 |
| P3-1 | 「재판정」 용어 충돌 | D8, spec 「격리 재판정 도장」 |
| P3-2 | 재호출 부수효과(전략 보호 대사 · 알림 · openState) | D3 로 금지, 시험 8 |
| P3-3 | 표시 신호가 cycle.Err 로 샘 | D2 · 시험 15 |
| P3-4 | 토글 OFF 근거(불변식 3) | proposal 한 줄 |

리뷰 종료 시 worktree 의 미추적 `analysis/harness/` 는 병행 구현자 것(Manager 확인).
BLOCKER 처분이 설계를 바꿨으므로 r2(최종) 동결 리뷰를 D2 · D3 한정으로 돌린다.

---

## 부록: r1 리뷰 원문

# a221 proposal-freeze 적대 리뷰 (대상 HEAD 9943966ac)

**판정: BLOCKER 1 · P1 2 · P2 6 · P3 4.** 측정된 수리 모양(후보 B)은 그대로 구현하면 안 된다. 다만 사람이 정할 일은 아니다. design 문구를 고치고 시험 고정물을 정확히 적으면 풀린다.

실측은 스크래치 사본 두 벌(HEAD 사본과 `candidateB.diff` 를 적용한 사본)에서 했다. 시험 파일은 `/tmp/claude-1000/-mnt-D-Axipient-workspace-TossOS/301659bc-5238-4fe8-bdaf-873fdfb91f01/scratchpad/a221-review/tests/zz_review_a221_test.go` 이고, 원문 출력은 같은 폴더의 `out-head.txt` · `out-src.txt` 다. 합성 값만 썼다.

---

## BLOCKER-1 — 격리 재판정 포지션에서 손절이 영구히 평가되지 않음 (실측)

**기전 (AST 근거):**
1. `judge` 가 시작할 때 격리 재판정 기회를 먼저 써 버린다. `StampExitSnapshotQuarantineSelector` 호출 자리가 L1060 이다(`engine--ExitObserver_judge.ast.json` B5).
2. `record` 의 B8(L1431)은 `m.reJudge && !isProtective` 일 때만 막는다. 그래서 손절은 `clearTheSymbol`(L1458)까지 간다.
3. 격리 해제는 판정 기록 트랜잭션 안에서만 일어난다. `ReJudgingVersion` 을 L1388 에서 실어 보내고, 해제는 `releaseReJudgedQuarantineTx`(exit_state.go L566)가 한다.
4. 후보 B 는 첫 판정을 기록하지 않고 `errA221JudgeAgain` 을 돌려준다. 그 결과 개정 도장만 찍히고 해제는 일어나지 않는다.
5. 다시 읽을 때 `NeedsReJudgement()` 는 false 다(exit_snapshot.go L783-785). 그 포지션은 거절 목록으로 가서 `alertRefused` 만 받는다.
6. main spec L443-457 은 「해제와 판정 기록은 하나의 원자적 단위」이고 「같은 개정은 두 번 시도하지 않는다」고 정한다. 그래서 운영자가 풀 때까지 그 포지션의 손절은 평가되지 않는다.

**실측** (selector_revision=2 격리 + 익절 x4 작업 중 + 69000 세 주기):

| 판 | c2 | c3 | c4 |
|---|---|---|---|
| HEAD | 취소 1, 격리 해제 | sell x10 | — |
| 후보 B | 격리 활성 · rev 3 · 주문 0 | 주문 0 | 주문 0 |

**실패 시나리오:** 선택기 개정을 올린 빌드를 배포한 직후(a220 이 2→3 으로 올렸다), 격리돼 있던 포지션에 작업 중 익절 매도가 있고 가격이 보호선 아래로 내려간다. 같은 주기에 종결 증거가 들어오면(운영에서 잰 δ = 0 s 가 바로 이 모양) 그 포지션은 무보호가 된다. 손절 즉시성이 약해지는 것이고, 안전 불변식 4 위반이다.

**design 이 놓친 곳:**
- D4 는 후보 B 의 「첫 판정 미기록」을 허용한다.
- D3 와 시험 8 은 「재판정 도장」을 **중복 횟수**로만 잰다. 도장 횟수는 B 에서도 1 이라 시험 8 이 그냥 통과한다.

**제안:** 아래 둘 중 하나를 design 에 의무로 적는다.
- (가) `m.reJudge` 포지션에서는 a221 재확인을 하지 않는다. HEAD 동작으로 떨어진다(KISS, 권장).
- (나) 첫 판정을 보류로 반드시 기록하고(격리 해제가 같이 커밋됨) 그다음 재판정한다.

어느 쪽이든 RED 시험을 하나 더한다. 위 시나리오에서 격리가 해제되고 두 주기 안에 손절이 나가야 한다. 변이 「reJudge 에서도 재확인」이 이 시험에 잡혀야 한다.

---

## P1-1 — 작업 집합 전체를 다시 읽으면 미관측 집계가 통째로 지워짐 (실측). 시험 8 은 이것을 못 잡음

**기전:**
1. `workingSet` 은 `markHeld` 를 L649 에서 부른다(AST).
2. `unobservedTally(cycle)` 는 owner 가 다르면 집계를 새로 만든다(exit_unobserved.go L93-100).
3. 후보 B 는 `workingSet(ctx, &ExitCycle{})` 로 다시 읽는다. 그래서 `settleUnobserved` 가 `tally.owner != cycle` 을 보고 `o.unobserved = nil` 로 반환한다.
4. 결과적으로 **다른 포지션**의 미관측 연속(기점 · 연속 id · 적재 표시 · 강화 표시)이 지워진다.

**실측** (2 포지션, 000660 은 시세 없음):

| 판 | c2 Unobserved | c2 records |
|---|---|---|
| HEAD | 1 | 2 |
| 후보 B | 0 | 0 |

**결과:**
- 60 s 미관측 critical 경보가 재판정이 일어날 때마다 다시 처음부터 센다.
- 연속 id 가 새로 만들어지므로, 사람이 완화한 뒤에 같은 연속에서 다시 강화될 수 있다(main spec L512 SHALL NOT 위반).

spec 은 「중복 금지」라고만 쓰는데, 실제 실패는 **삭제**다.

**제안:**
- spec 과 design 에 「다시 읽기는 이 주기 미관측 집계 · 기록을 바꾸지 않는다」를 적는다.
- 시험 8 고정물에 시세 없는 두 번째 포지션을 의무로 넣는다. `cycle.Unobserved` 와 `UnobservedRecordsForTest()` 가 재판정 없는 주기와 같아야 한다.
- 변이 원장 M6 에 「다시 읽기에 새 cycle」을 더한다.

## P1-2 — 시험 5 와 M7 은 그대로 쓰면 공허하게 통과함

- 하네스의 `fakeSubmitter.UnsettledOnSymbol` 은 기본값이 nil 이다(exitloop_test.go L88-93).
- 첫 읽기에 미종결이 있으면 `clearTheSymbol` 이 L1732 에서 취소 전에 반환한다. 그러면 cancelledSells 가 생기지 않고 재확인 갈래에 닿지 않는다.
- 따라서 「다른 미종결 attempt」 하위 경우는 **첫 읽기 뒤 · 재확인 전**에만 나타나도록 주입하지 않으면 M7(UnsettledOnSymbol 재확인 삭제)이 살아남는다.
- 가짜 Cancel 은 CANCEL attempt 를 쓰지 않는다(L110-120, evidence §8-4). 그래서 실제 `Gateway.UnsettledOnSymbol` 과 `ConfirmedCancelOf` 갈래는 어떤 시험에서도 돌지 않는다.

**제안:**
- 시험 5 의 하위 경우마다 「같은 주기에 성공한 매도 취소 + 다른 원인」 고정물을 명시한다(작업 중 주문 2개 이상, 또는 호출 횟수별 응답을 주는 unsettled 함수).
- 그 고정물이 재확인 갈래에 **닿는지**를 먼저 단언한다.
- 시험 1 의 변형 하나는 실제 execgw.Gateway(가짜 전송)를 지나게 한다.

---

## P2

1. **재판정의 순서:** D2 는 「포지션 루프 뒤」라고만 적었다. a090(L512 「모든 포지션 판정 뒤」)과 a163 은 재판정이 `reportSourceAge` · `settleUnobserved` **앞**이어야 한다(후보 B 는 앞에 있음). design 에 이 순서를 못 박고 시험이나 변이를 하나 단다.
2. **무산 경로:** spec 은 「종전 보류 기록」만 요구한다. 그런데 후보 B 는 첫 판정이 `noteDelay` · `noteClearFailure` 보다 먼저 반환한다(L1462-1468 앞). 무산되면 지연 타이머 시작과 연속 실패 계수가 빠진다. 「무산 = HEAD 의 보류 갈래와 같은 부수효과」로 적고 시험 6 에서 확인한다.
3. **감사 추적 SHALL 에 시험이 없음:** 「취소와 재판정 결과를 감사로 추적」을 고정하는 시험이 없다. 또 성공한 재판정 주기에는 `working_order_not_cleared` 행이 남지 않을 수 있다. 그러면 Manager 의 Q1 · Q2 질의 의미가 바뀐다. 기대 exit_events 행 모양을 적는다.
4. **값 동일성 SHALL 에 시험이 없음:** 「손절선 · 사이징 · 익절 값 불변」을 직접 재는 시험이 없다. 같은 주기 재판정의 action · level · 수량 · 지정가가 HEAD 의 다음 주기 판정과 같다는 동치 시험을 권한다.
5. **시험 7 · M4:** 고정물이 정해지지 않았다. 재판정 중에 새 엔진 주문이 나타나도록 주입하는 방법을 적어야 한다. 구현이 루프가 아니면 M4(「횟수 제한 삭제」)는 동등 변이가 될 수 있다. 「재판정 안에서 재확인 표시 삭제」로 다시 정의한다.
6. **spec 의 「종결 증거로 빠졌고」:** `LiveOrdersForSymbol` 은 소유가 모호한 주문도 목록에서 뺀다(fills.go `COUNT(DISTINCT owner.intent_id)=1`). 그래서 목록에 없다는 것만으로는 종결 증거가 아니다. 지금 안전한 이유는 후보 B 가 그 뒤에 반드시 `ReleaseClearedExitProposal`(주문 번호별 판정, L1815)을 거치기 때문이다. design 에 그 경로를 지나는 것을 의무로 적고, 「소유 모호 → 재판정 0」 시험을 추가한다. 함께 적을 것: D3 (a) 「그 포지션만 읽는 함수」를 고르면 workingSet 의 자격 판정(격리 · identity · reJudge · a150 overlay)을 따로 다시 구현하지 말고 하나의 유도를 재사용해야 한다.

## P3

1. 용어 충돌: 「재판정」이 a084 격리 재판정과 a221 같은 주기 재판정 두 뜻으로 쓰인다(delta 의 「재판정 도장」). 이름을 나눈다.
2. 작업 집합 전체를 다시 읽으면 `ReconcileStrategyProtection`(멱등)과 `queueStrategyProtectionAlert` 가 두 번 돌고, `openState` 가 주기 중간에 새 포지션 상태를 열 수 있다. spec 의 부수효과 목록에 빠져 있다.
3. 후보 B 의 두 번째 judge 루프는 `errA221JudgeAgain` 을 거르지 않는다. 그 오류가 cycle.Err(주기 실패 로그)로 샐 수 있다.
4. 토글 OFF 동작을 바꾸는 근거(안전 불변식 3 — exit 루프는 upstream 에 없음, 토글 무관 결함 수리)를 proposal 에 한 줄로 적는다.

---

## 괜찮다고 확인한 것

- **과매도 경쟁 없음:** 종결 스냅숏 · 포지션 · exit 상태는 한 트랜잭션으로 커밋된다(fills.go L541-543). 재판정은 재확인 **뒤**에 포지션을 읽으므로 수량은 최신 쪽으로만 움직인다.
- **같은 관측 ID 로 다시 기록해도 중복 거절에 안 걸림:** decision_id 중복 거절(exit_state.go L504-517)은 걸리지 않는다. 입력 다이제스트에 PendingAction 이 들어 있기 때문이다(snapshot.go L287 · L305).
- **복구 선택이 같은 값이면 재계산이 이김:** recovery.go L177.
- **알림 · 격리 중복 방지가 이미 있음:** `QuarantineExitSnapshot` 은 멱등이다(exit_snapshot.go L806-811). `announceQuarantine` · `alertUnmanaged` 는 메모리 래치가 있다. giveback 기록은 첫 순회의 states 만 써서 중복이 없다.
- **외부 매수 치우기 순서:** 그 단계는 defer(`endExitOrderCycle`)에서 돌므로 재판정 뒤다.
- **취소 대상:** withPending=false 이면 엔진 매도는 취소하지 않는다(L1757). 그래서 cancelledSells 는 언제나 발의 해제 경로와 짝이다.
- **MODIFIED 요구 둘의 사본:** main spec 과 diff 했고, 의도한 줄(6판 메모, 시나리오 두 문장)만 다르다.
- **증거 줄 번호 일치:** L1802 · L1804, L1462 · L1467 · L1468, L565 · L584, ApplyExitFill L1014 · L1016, 2 s(L101) · 30 s(L121) · PollInterval 3 s(detect.go L130) 모두 현재 코드와 맞는다.
- **a166 census:** `internal/accountbudgetruntime/testdata/a166-wiring/shapes.json` 에서 편집 대상 함수가 0 건이다.
- **실계좌:** 실계좌 주문 · 운영 데이터 접근은 하지 않았다.

## 확인하지 않은 것

- 전체 회귀 스위트, 그리고 BLOCKER-1 · P1-1 의 LADDER 변형.
- 운영 δ 측정값과 Manager 질의 결과(운영 접근 없음).
- 실제 Gateway 를 지나는 취소 경로.
- AQ · R4.
- design 시험 1~4 와 9~10 을 실제로 돌려 보기.

## worktree 상태 (`git -C /home/daniel/tossos-work/a221 status --short`)

```
?? openspec/changes/a221-stop-fires-in-the-first-cycle-below-the-line/analysis/harness/
```

이 폴더는 병행 구현자의 것이다. 그쪽 HEAD 는 이미 `4d918587e` 로 앞서 있다. 내가 만든 파일은 전부 scratchpad 아래(`/tmp/claude-1000/-mnt-D-Axipient-workspace-TossOS/301659bc-5238-4fe8-bdaf-873fdfb91f01/scratchpad/a221-review/`)에만 있다.

남은 위험: BLOCKER-1 을 고치지 않고 후보 B 모양 그대로 구현하면, 선택기 개정을 올린 배포 직후 손절이 평가되지 않는 포지션이 생길 수 있다.
---

## 구현 1.2~1.4 질문 처분 (Manager, 2026-12-04)

| # | 질문 | 처분 |
|---|---|---|
| 1 | D3-i(a150 덮어쓰기만 헬퍼) vs D3-ii(본문 분리) | D3-i — design D3 |
| 2 | 재판정 판 해제 실패 시 둘째 보류 행 | 허용(기존 record 동작) — 단 연속 계수는 한 번(D2d) |
| 3 | 발의 없는 매도의 소유 모호 | 발의 없으면 엔진 매도 취소 없음(L1757) → 재확인 0, 시험 5e 로 고정, 반례면 보류 |
| 4 | a150 보호 대조 오류 갈래 | 새 읽기는 보류(HEAD 와 같은 한 주기) — D3 |
| 5 | 허용식 위치 | journal 에 이름 붙인 판정 하나, 해제 · 재확인 공유(D2b) |
| 6 | 같은 주기 연속 실패 경보 | 앞선 실패가 있을 때만 나는 HEAD 와 같은 정당한 경보 — 시험 기대값에 적음(D2d) |

## Proposal-freeze 적대 리뷰 r2 (최종, HEAD 529e7d7ba~4499ad06e) — BLOCKER 0 · P1 0 · P2 4 · P3 5

D2 스크래치 구현 실측: RATCHET · LADDER · 부분 체결 · 격리 재판정 모양 전부 같은 주기 손절(수량 새 보유), 값은 HEAD 다음 주기와 같음, 미관측 집계 HEAD 와 같음 → r1 BLOCKER-1 · P1-1 해소 확인.

| ID | 요지 | 처분 |
|---|---|---|
| P2-1 | D3 문구(유도 하나 재사용)는 루프 재작성 · a090 census 파손, Impact · D7 에 workingSet 누락 | D3-i 로 고쳐 씀, 쓰기 · 경보 갈래 → 재판정 0(시험 5c · M12), census 무변, Impact · D7 보강 |
| P2-2 | 시험 12 가 HEAD 에서도 통과(두 주기 안) | c2 같은 주기 단언 |
| P2-3 | D2b 자리 미정 → 5b · M8 공허 | 첫 판 읽기 전용 허용식(journal 판정 하나 공유), M8 재정의 |
| P2-4 | 재판정 판 치우기 재실패 시 연속 계수 2 번(실측) | 재판정 판은 noteClearFailure 생략(D2d), 시험 7 streak · 행 수 단언, M11 |
| P3-1 | M4 동등 변이 위험 | 주기 끝 표시 비었음 단언 / AST 구조 시험 |
| P3-2 | 시험 5 · M3 보강 | 재판정 수 0 · Cancel 호출 수 = HEAD |
| P3-3 | spec 「원장만」이 손절 Place 와 충돌 | 재확인 · 다시 읽기만 원장, 재판정은 종전 경로로 문구 분리 |
| P3-4 | DecisionID 중복으로 말없이 끝나는 경로 | D2c — 새 상태가 같으면 재판정 0, 시험 5d · M10 |
| P3-5 | 문서 동기화 · A163 범위 | Impact · tasks 3.3 · D7(표시는 observer 필드 → record 만) |

r2 가 최종 회차. 처분이 문구 · 조건 정밀화 · 시험 추가뿐이라 Manager freeze(1.6).
r2 원문: `/tmp/claude-1000/-mnt-D-Axipient-workspace-TossOS/301659bc-5238-4fe8-bdaf-873fdfb91f01/scratchpad/a221-review-r2/`(실측 원문) — 리뷰 보고 요지는 위 표.

## Pre-Edit 선언 (tasks 2.1, 2026-12-04, freeze `9051e4beb` 기준)

- **편집 함수(생산)** — 함수마다 편집 전 FLM/BTM 번들(`analysis/function-logic/`):
  - `ExitObserver.ObserveOnce`: 주기 시작에서 치움 뒤 재판정 표시를 비우고, 포지션 순회 뒤 · `reportSourceAge` · `settleUnobserved` 앞에서 새 함수(재판정 블록)를 한 번 부름(D2 · D5).
  - `ExitObserver.record`: B12(치움 아님) 갈래에서 재판정 판이면 `noteClearFailure` 생략(D2d), 첫 판의 재확인 결과를 받아 `RecordExitJudgementResult` 커밋 성공 **뒤에만** 표시(D2).
  - `ExitObserver.clearTheSymbol`: 이 주기 취소 접수 확정 매도의 「치움 아님」 을 순회 뒤로 미뤄 「그 밖의 원인 없음」 을 `res.cleared` 로 판정, 첫 판이고 그 밖의 원인이 없을 때만 읽기 전용 재확인(새 함수)을 부르고 결과를 `clearResult` 새 필드로 실음(D1 · D2b). 해제(L1807-1820)는 무편집 — 재판정 판이 HEAD 경로로 지남.
  - `ExitObserver.workingSet`: L759-769 a150 덮어쓰기 블록을 같은 의미의 순수 헬퍼 호출 한 문장으로(D3-i). continue · `markHeld` · `unmarkHeld` 무변(a090 census 무변).
  - `Journal.ReleaseClearedExitProposal`: 익명 허용식을 이름 붙인 판정(`ExitIntentVerdict` 메서드, 새 파일)의 메서드 값으로(D2b — 판정 하나).
- **새 함수(새 파일만)**: `internal/journal` — 허용식 메서드. `internal/app/engine` — a150 덮어쓰기 헬퍼 · 첫 판 읽기 전용 재확인 · 그 포지션 하나 다시 읽기(D3-i, 쓰기 · 경보 갈래 → 무산) · 재판정 블록(D2c 비교 포함). 타입 필드: `clearResult`(재확인 결과) · `ExitObserver`(표시 집합 · 재판정 판 표지 · 재판정 횟수).
- **편집 함수(시험)**: `TestABreachDisplacesAnOutstandingTakeProfit` · `TestA220OneRCrossingKeepsJudging`(번들 있음). 데이터 · 변수만: `testdata/a218_off_golden.txt`(A218 골든), `a163JudgementRenderHashes`(A163 핀 — `record` 만). 새 시험은 새 파일(`a221_*_test.go`, 시험용 접근자는 `a221_export_test.go`).
- **불변식**: 매도 취소 접수만으로는 치움 아님(종결 증거 · 허용식 참일 때만, D−4.3); 브로커 조회 호출 0 추가; 재판정은 포지션당 주기 최대 한 번(재판정 판에서 재확인 없음); 첫 판은 HEAD 보류 갈래 그대로 커밋(격리 재판정 해제 같은 tx); 다시 읽기는 원장 쓰기 · 알림 · `markHeld` · cycle 집계 0; 재판정은 `cycle.Judged` · `noteJudged` · giveback · `reportSourceAge` 를 다시 세지 않음; 표시 신호는 `cycle.Err` 로 새지 않음; 손절선 · 사이징 · 익절 값 무변.
- **D2c**: 새로 읽은 `PendingAction` 과 보유 수량이 첫 판 입력과 같으면 재판정 0(수량 비교 오류도 「같음」 = 보류 쪽).
- **D2d**: 재판정 판의 치우기 재실패는 보류 행을 기록(기존 `record`)하되 `noteClearFailure` 는 다시 세지 않음. `noteDelay` 는 멱등이라 그대로.
- **토글 무관 동작 변화**: 작업 중 엔진 익절 매도를 취소한 주기에 종결 증거가 이미 있으면 그 주기 손절(토글 OFF · ON 모두). 그 주기 exit_events 는 보류 행 → 재판정 행 둘.
- **스키마 · config · 저널 형식**: 무변(schema 38).
- **롤백**: 배포 직전 이미지 핀(schema 38 같음) — 백업 복원 · 상태 이전 불필요. a221 이 남긴 「보류 행 + 같은 주기 손절 행」 은 옛 빌드에서도 읽히는 기존 형식(새 enum 0).
- **금지 유지**: 실계좌 주문 자동 시험 0, 합성 값만, 운영 config · 저널 · 콘솔 접근 0, 설계 밖 새 가드 0.

## 구현 기록 3.2 · 3.3 (2026-12-04)

- **GREEN `ed3696411`**: 생산 편집 함수 5(Pre-Edit 목록 그대로) + 새 파일 2(`internal/app/engine/exit_after_clear.go` — `admittedFloorOverlay` ·
  `closedOnReread` · `markAfterClear` · `judgeAfterClear` · `rereadMoved` · `rereadAfterClear`, `internal/journal/exit_proposal_clears.go` —
  `ExitIntentVerdict.ClearsTheProposal`). 타입 필드: `clearResult.closedOnReread`, `ExitObserver.afterClearMarks` · `judgingAfterClear`.
- **Pre-Edit 과 다른 점(작게)**: ① 표시는 주기 시작에서 비우지 않고 `judgeAfterClear` 가 꺼내 쓰면서 비움(표시는 순회 안 `record` 에서만
  생기고 순회 뒤 `judgeAfterClear` 는 무조건 불리므로 주기를 넘지 않음 — 시험 7 · 7b 가 주기 끝 표시 0 을 잼). ② 「재판정 횟수」 필드는
  만들지 않음 — 재판정 판 표지(`judgingAfterClear`)가 재확인 · 표시를 막아 포지션당 최대 한 번이 구조로 성립(M4 가 시험 7b 에 잡힘).
- **계약 시험 넷 갱신 — 이유는 모두 「취소 주기 손절」 하나**(가짜 제출자가 취소와 함께 종결 스냅숏을 기록하므로 치움 뒤 재판정이 같은
  주기에 손절):

  | 시험 | 이전 기대 | 새 기대 | 근거 |
  |---|---|---|---|
  | `TestABreachDisplacesAnOutstandingTakeProfit` | 취소 주기 places 1 → 다음 주기 2 | 취소 주기 places 2 → 다음 주기 2(두 번째 손절 없음) | 발의 = BASELINE_BREACH · intent 일치 단언 무변 |
  | `TestA220OneRCrossingKeepsJudging` | N2 c4 [] · c5 sell x10, C6 c2 [] · c3 sell x10 | N2 c4 sell x10 · c5 [], C6 c2 sell x10 · c3 [] | 발의 확인 색인 cycles[4]→[3] · [2]→[1] |
  | `TestA218OffJudgementsMatchTheHeadGolden` | S1-ladder c5 보류(working_order_not_cleared, proposed 0, events 7) | c5 STOP_LOSS_LADDER 10@70600(proposed 1, events 8) | `A218_WRITE_GOLDEN=1` 재작성 diff 는 그 한 줄뿐(나머지 12 줄 바이트 동일) |
  | `TestA163TheJudgementFunctionsRenderExactlyAsBeforeTheChange` | `record` f7077b2d… | `record` b30ec012… | `analysis/render-hash/record-diff.txt` — afterClear 세 묶음뿐, 나머지 아홉 렌더 무변 |

  S3-adopted c4 는 지금도 보류(이 하네스의 편입 경로는 취소 종결 스냅숏을 같은 주기에 남기지 않음 — HEAD 와 같은 줄).
- **a090 census**(`TestA090R15WorkingSetExitsAreTheFrozenTenAndTheMarkSitsBeforeThem` · `TestA090R15TheCensusCatchesTheFiveMutations`) 무편집 통과 — D3-i.
- **시험 쪽 정정(생산 판정 무관)**: 시험 8 고정물 단언 `records` 1→2(그 접근자는 판정된 포지션도 셈). 시험 7b 추가(M4).
- **번들**: 편집 뒤 판으로 재생성(`analysis/harness/gen_flm_postedit.py` · `btm_coverage.py` 재측정). 분기 수 clearTheSymbol 17→18 · record 19→21 ·
  workingSet 31→29(a150 if 둘이 헬퍼로) · 나머지 무변, ReleaseClearedExitProposal return 2→1(익명 함수의 return 이 빠짐).

## 변이 원장 4.1 (2026-12-04)

하네스 `analysis/harness/mutation_ledger.py`(a220 이식 — 사본 하나 · 변이마다 원본 바이트 복원 sha 확인 · 무변이 대조 GREEN 먼저 · 실제 worktree
sha 시작 = 끝 단언, 태그 `tossos_testseams`). 선택 시험 `^(TestA221|TestABreachDisplaces…|TestA220OneRCrossing…|TestA218Off…|TestA163|TestA090|TestA094|TestA084|TestA198)`,
engine · journal.

| id | 변이 | 1판(rev 3c53342c0) | 2판(rev cc5031ce7) | 잡은 시험(대표) |
|---|---|---|---|---|
| M1 | 재확인 삭제 | CAUGHT | — | 시험 1 · 1v · 12 · 13 · 계약 넷 |
| M2 | 후보 A(첫 판 수량으로 무장) | CAUGHT | — | 시험 1(절반 체결 x8 · x9) · 5d · 13 |
| M3 | 「그 밖의 원인 없음」 삭제 | CAUGHT | — | 시험 5 |
| M4 | 재판정 판 재확인 억제 삭제 | CAUGHT | — | 시험 7b(주기 끝 표시 1) |
| M5 | 첫 판 보류 기록 생략 | CAUGHT | — | 시험 6 · 12 · 5c · A163 |
| M6 | workingSet 전체 재호출 | CAUGHT | — | 시험 5c |
| M7 | 재확인 UnsettledOnSymbol 삭제 | CAUGHT | — | 시험 5 |
| M8 | 재확인 허용식 삭제 | CAUGHT | — | 시험 5b(재확인 창) |
| M9 | 재판정을 settleUnobserved 뒤로 | CAUGHT | — | 시험 14(AST 순서) |
| M10 | D2c 삭제 | CAUGHT | — | 시험 5d |
| M11 | D2d 삭제 | CAUGHT | — | 시험 7 · A163 |
| M12 | D3-i 손상 무산 삭제 | CAUGHT | — | 시험 5c |
| M13 | 다시 읽기의 세대 비교 삭제 | SURVIVED | SURVIVED | **동등** — `PositionID(account, market, symbol, seq)` 가 세대를 해시에 담음(journal/position_projection.go L446-452, 새 세대는 새 ID — position_adjustments.go L287-290). ID 로 찾은 행의 세대는 항상 같음; 비교는 방어로 남김 |
| M14 | 재확인 「취소한 매도가 아직 목록에」 삭제 | SURVIVED | CAUGHT | `TestA221ACancelledSellStillWorkingKeepsTheHold`(새) |
| M15 | 재확인 「첫 읽기에 없던 주문」 삭제 | SURVIVED | CAUGHT | `TestA221AnOrderAfterTheFirstReadKeepsTheHold`(새) |
| M16 | 다시 읽기의 활성 격리 무산 삭제 | SURVIVED | CAUGHT | `TestA221AQuarantineAfterTheHoldStopsTheReJudgement`(새) |
| M17 | 허용식에서 ORDERS_CLOSED 삭제(journal 공유) | CAUGHT | — | journal `TestA094TheClearReleasesAProposalWhoseOrdersClosedFirst` + engine 시험 1 |
| M18 | 재판정 오류를 주기 오류로 안 올림 | SURVIVED | CAUGHT | `TestA221AReJudgementErrorIsTheCycleError`(새) |

1판 생존 넷(M14 · M15 · M16 · M18)은 설계 시험 번호 밖, FLM 에서 찾은 갈래 — 새 파일 `a221_reread_guards_test.go` 의 시험 넷으로 못 박음.
2판에서 각 변이가 낸 관측(`analysis/mutation/ledger-r2.json` evidence):
- M14: 재판정 판이 이미 취소 접수한 그 매도에 취소를 한 번 더 보냄(cancels 2 — 가짜 제출자는 CANCEL attempt 를 원장에 안 남겨 ConfirmedCancelOf 가 「접수됨」 을 모름). 손절 0.
- M15: **같은 주기에 손절 x10 이 첫 읽기 뒤 나타난 엔진 매도 1 주 위에 나감**(작업 중 매도 합 11 > 보유 10). 발의가 풀린 뒤 HEAD 다음 주기도
  `!buy && !withPending` 로 그 매도를 건너뛰므로 같은 결과지만, a221 이 그것을 한 주기 앞당기지 않게 하는 갈래임 — 남은 위험 참조.
- M16: **격리된 포지션에 손절 x10 이 나감**(재판정 대상 아닌 격리 — workingSet 이면 refused 로 판정 안 함). 다시 읽기의 격리 무산이 유일한 막이었음.
- M18: 재판정 판의 작업 중 목록 읽기 실패가 주기 오류에서 사라짐(손절 0 은 같음).

**남은 위험(보고 — 새 가드 아님)**: 발의가 풀린 뒤 판정은 다른 intent 의 작업 중 엔진 매도를 치우지 않고 손절을 냄(exitloop.go clearTheSymbol
`if !buy && !withPending { continue }`, HEAD 동작). a221 은 이 갈래를 바꾸지 않았고, 재확인의 「첫 읽기에 없던 주문」 무산(M15)으로 a221 이 그 상황을
같은 주기로 앞당기지는 않음. HEAD 동작 자체의 과매도 가능성은 a221 범위 밖 — Manager 판단 사항.
실측(임시 탐침 시험, 커밋 안 함 — GREEN cc5031ce7 작업 트리, M15 시험과 같은 고정물에 c3 한 주기 더): `c2 placed=[] rows=[hold] cancels=1 |
c3 placed=[005930 SELL x10] rows=[stop] cancels=0 pending="BASELINE_BREACH_EXIT"` — 다음 주기에 1 주 엔진 매도가 작업 중인 채 손절 10 주가 나감.

## 검증 4.2 (2026-12-04)

- `make lint` rc 0(gofmt · `go vet ./...` · `go vet -tags tossos_testseams ./...`).
- `openspec validate a221-stop-fires-in-the-first-cycle-below-the-line --strict` rc 0.
- `python3 tools/logic-map/check_analysis.py --change a221-…` rc 0(required 7 · evidence complete).
- `go test -tags tossos_testseams`: 3.3 에서 journal 추이 의존 22 + exitpolicy 전부 ok(`analysis/verify/pkg-tagged-3.3.txt`), 4.1 시험 추가 뒤 engine · journal · exitpolicy 재실행(`analysis/verify/seams-4.2.txt`).
- 실행 안 함(범위 밖): 전체 `make test-seams`(./... 전부) · 무태그 `go test ./...` · `make gate` · `-race`. 4.3 리뷰 · 종결 · archive 는 지시대로 안 함.

## 구현 적대 리뷰 · 처분 (4.3, Manager 처분 2026-12-04) — BLOCKER 0 · P1 0 · P2 0 · P3 4

| 항목 | 처분 | 결과 |
|---|---|---|
| P3-1 다시 읽기의 쓰기 · 경보 갈래 중 전략 보호 불일치가 시험으로 고정되지 않음 | 시험 + 원장 R1 | `a221_reread_protection_internal_test.go`(태그) `TestA221AProtectionMismatchOnTheRereadHolds` 추가. 고정물: a150 전략 진입 포지션(보호와 일치하는 RATCHET exit), 일치 대조로 다시 읽기 성공 확인 → 원장 `exit_states.initial_stop` 을 바꿔 불일치(손상 아님 확인) → `rereadAfterClear` 무산 · 보호 경보 0 · 캠페인 래치(entry_blocked · version) 무변. R1 은 원장 3판 참조 |
| P3-2 design D2b 전제(소유 모호 주문이 목록에서 조용히 빠짐) | Manager design 정정 `5d7c72f9e` | 시험 5b 근거와 일치 |
| P3-3 `TestA221NoProposalCancelsNoSell` 이 HEAD 위험 동작을 가림 | 단언 + 주석 | 「이 주기 sell x10」 단언과 「HEAD 동작(a221 무관) — 후속 수리가 뒤집어야 함, issues I-A」 주석. check_analysis rc 0, required 7 그대로(5e 는 a221 이 더한 파일이라 FLM 대상 아님) |
| P3-4 RECONCILE 하한 종목의 취소 직후 매도가능 | issues I-B | 관측 항목, 코드 수리 권하지 않음 |
| 항목 2 발의 없는 보호 손절이 다른 intent 매도를 안 치움(HEAD) | issues I-A(사람 결정) | a221 범위 밖, 별도 change 후보 ①② |

- **P3-1 고정물의 한계**: 전략 진입 포지션 + 익절 무장 · 같은 주기 종결 취소를 함께 갖춘 end-to-end 주기 고정물은 만들지 않음.
  a150 고정물의 제출자(`a150Submitter`)는 취소를 접수 확정하지 않으므로 그 위에서는 첫 판 재확인까지 갈 수 없음.
  그래서 무산을 판정하는 함수(`rereadAfterClear` — `judgeAfterClear` 가 거짓이면 재판정 0 · 첫 판 보류 행만 남음)를 직접 잼.
- **Pre-Edit 과 다른 두 점**(표시를 `judgeAfterClear` 가 비움, 재판정 횟수 필드 없음)은 리뷰에서 문제없음으로 확인됨.
- **원장 3판**(rev `4e1ed9aec`, `analysis/mutation/ledger-r3.json`):
  - R1 은 CAUGHT 여야 함.
  - R7(다시 읽기의 admittedFloorOverlay 생략)은 **동등** — 첫 판이 clearTheSymbol 에 닿았다면 overlay 가 없었거나 dropBreachedAdmittedFloor 로 버려졌고,
    baseline 은 오르기만 하며, 같은 시세면 다시 버려짐(gstack 2차 정정 문구). R10(ExitEligible 검사 삭제)은 **동등 — 주기 안에서 바뀔 수 없는 입력**(Manager 처분).
  - 실행 결과: 무변이 대조 GREEN 뒤 **R1 CAUGHT**(`TestA221AProtectionMismatchOnTheRereadHolds`), R7 · R10 SURVIVED(위 처분대로 동등).
    첫 실행은 세션 종료로 중간에 끊겨 원장 파일이 없었고(실제 worktree `internal/` 은 HEAD 와 같음 확인), 남은 사본을 지우고 같은 rev 로 다시 돌림.
- **검증**(HEAD `4e1ed9aec` + 이 문서 · issues.md 미커밋):
  - engine `-run '^(TestA221|TestABreachDisplacesAnOutstandingTakeProfit|TestA220OneRCrossingKeepsJudging|TestA218Off|TestA163|TestA090R15)'` `-timeout 45m`
    무태그 rc 0(PASS 51) · `-tags tossos_testseams` rc 0(PASS 53, 태그 시험 `TestA221AProtectionMismatchOnTheRereadHolds` 포함)(`analysis/verify/review-4.3.txt`).
  - `make lint` · `openspec validate --strict` · `check_analysis` 모두 rc 0(required 7 · evidence complete).
- tasks 4.3 은 gstack review 가 남아 체크하지 않음.

## gstack 리뷰(2차, HEAD 505ae724d) — 통과: BLOCKER 0 · P1 0 · P2 0 · P3 3 · ADVISORY 4

| 항목 | 처분 |
|---|---|
| P3-1 spec 재판정 무산 조건에 D2c 없음 | Manager 정정 `629afceab` |
| P3-2 design D3 격리 문구(NeedsReJudgement) | Manager 정정 `629afceab` |
| P3-3 proposal 운영 효과 과장 | Manager 정정 `629afceab` + issues I-D(배포 뒤 보류 → 손절 행 쌍 수 측정) |
| ADV-1 rereadAfterClear 가 workingSet 자격 판정을 손으로 옮겨 적음(짝 강제 없음) | issues I-E — 다음에 workingSet 탈락 갈래를 바꾸는 change 가 대조 구조 시험을 넣을 것 |
| ADV-2 `judgingAfterClear` 를 defer 로 | 불채택 — 패닉은 recover 가 없어 프로세스 종료라 표지가 남은 채 다음 주기에 닿을 수 없음. issues 한 줄 |
| ADV-3 M8 CAUGHT 는 seam 시험(재확인 접근자) 하나뿐, 주기 수준 단독 증인 없음 | 원장 표기 유지 · issues 한 줄 |
| ADV-4 재판정 순서 · 시세 임대 만료 시 HEAD 동작(다음 주기 손절)으로 복귀 | 관찰 |
| R7 동등 근거 문구 | 정정(위 「구현 적대 리뷰 · 처분」 의 R7 줄) |
| 게이트 · 계약 편집(계약 시험 넷 · A218 골든 · A163 핀) | 유지 — 정당(리뷰어가 한 가지 이유 「취소 주기 손절」 로만 뒤집혔음을 확인) |

## origin/main 병합 · 재정렬 (2026-12-04, 병합 `1924faaf4` = origin/main `c95e5c8dc` — a222 · a223 · a224 착지)

- **선행**: `--record-landing` → `landed-commit.txt` = `4e1ed9aec`(커밋 `ae86012fb`), 그 뒤 `git merge --no-ff origin/main`.
- **충돌 · 해소**:
  - `exitloop.go` ObserveOnce 끝 — a221 `judgeAfterClear` 와 a222 `pruneQuoteCurrencyWarned` 가 같은 자리. 둘 다 보존, 순서 순회 → judgeAfterClear →
    pruneQuoteCurrencyWarned → reportSourceAge → settleUnobserved. 근거: 재판정 판은 markHeld 를 안 부르고 quoteCurrencyWarned 를 안 쓰므로 prune 이 읽는
    held 집합은 두 순서에서 같음 → a221 「순회 바로 뒤」 · a222 「settleUnobserved 앞」 · a163 순서 셋을 모두 충족. judgeAfterClear 는 첫 판에서 a222
    통화 대조를 통과한 같은 시세를 재사용함(통화 대조를 다시 돌리지 않음 — 같은 바이트라 판정 같음).
  - PM yaml(`_registry.yaml` · `FEAT-TOS-009.yaml`) a221 · a222 · a223 · a224 Story 모두 보존, `docs/pm/generated/*` 는 생성기로 재생성(`--check` 통과).
  - 그 밖(a218_giveback.go · exit_unobserved.go · exitloop_test.go · a220 시험 · obs/event.go)은 자동 병합.
- **번들**: `check_analysis` rc 0 — base `412636f8d` → landed `4e1ed9aec` 창으로 required 7 · evidence complete. 착지 기록이 창을 a221 편집으로 묶으므로
  병합으로 들어온 a222 의 ObserveOnce 분기는 a221 창 밖 → 번들 · BTM 재생성 불필요(재번호 0).
- **원장 4판**(rev `1924faaf4`, `analysis/mutation/ledger-r4.json`): 전 변이 원문을 병합 트리에서 다시 셈 — M9 만 0회(a222 prune 두 줄이 호출과 a163 주석
  사이에 들어옴), 나머지 원문 전부 1회. M9 첫 원문을 호출 줄만으로 바꿔(병합 전 rev `ae86012fb` 에서도 1회 · 같은 변이 결과 확인) 다시 돌림:
  무변이 대조 GREEN → **M9 CAUGHT**(`TestA221TheReJudgementSitsBeforeTheCycleBooks`), 실제 worktree sha 시작 = 끝.
- **검증**(`analysis/verify/merge-r4.txt`): engine `^(TestA221|TestA222|TestA223|TestABreachDisplacesAnOutstandingTakeProfit|TestA220OneRCrossingKeepsJudging|TestA218Off|TestA163|TestA090)`
  `-timeout 45m` 무태그 rc 0(PASS 104 · FAIL 0) · 태그 rc 0(PASS 106 · FAIL 0); journal `TestA094|ClearsTheProposal|ReleaseCleared` 무태그 · 태그 rc 0(9개);
  `make lint` rc 0 · `openspec validate --strict` valid · `check_analysis` rc 0.
