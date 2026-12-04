# a221 design

## 근거 (증거 커밋 a382d79e7)

- `analysis/evidence.md` §2(재현 20 경우 × 토글 2) · §3(AST 호출 사슬) · §5(후보 A · AQ · B 스크래치 실측, `experiments/candidateB.diff`) · §5.1(회귀 넷) · §8(남은 불확실성).
- 운영(2026-12-04 Manager, 읽기 전용 저널 사본, 개수만): Q1 보류된 손절 판정 0 · Q3 0 · Q4 엔진 매도 취소 1 건 δ = 0 s.

## 결정

- D1 재확인 위치 = `clearTheSymbol` 끝. 이 주기에 취소 접수 확정된 매도(`cancelledSells`)가 있고, 그 밖의 원인(조회 실패 · 앞 주기 취소 종결 대기 · 읽을 수 없는 주문 ·
  취소 결정 실패 · 취소 실패)이 하나도 없을 때만 원장을 다시 읽는다: `Journal.LiveOrdersForSymbol` 과 `Submit.UnsettledOnSymbol`(주문 경로와 같은 미종결 판정 함수 — 판정 하나).
  읽기 실패 · 미체결 남음 · 미종결 있음 → 지금처럼 보류. 브로커 호출 0.
- D2 재확인이 치움을 확인해도 **첫 판정은 HEAD 의 보류 갈래를 그대로 지난다**(무장 · 제출 없음, `noteClearFailure` · `orderable=false` · `working_order_not_cleared` ·
  `noteDelay` · 판정 기록 커밋 — 격리 재판정 포지션이면 그 기록 트랜잭션이 격리 해제도 커밋, exit_state.go L566). 후보 A 기각(판정 수량이 취소 전 보유).
  보류 기록이 커밋된 **뒤에** 그 포지션을 이 주기 치움 뒤 재판정 대상으로 표시하고, `ObserveOnce` 의 포지션 루프가 끝난 뒤 · `reportSourceAge` 와
  `settleUnobserved` **앞**(a090 「모든 포지션 판정 뒤」 · a163 순서, r1 P2-1)에서 그 포지션의 상태를 원장에서 새로 읽어 **같은 시세**로 `judge` 를 한 번 더 부른다
  (재판정 안에서는 재확인 표시를 하지 않는다 → 최대 한 번). 표시 신호(오류 값이든 필드든)는 `cycle.Err` 로 새지 않는다(r1 P3-3).
  — r1 BLOCKER-1 처분: 후보 B 는 첫 판정을 기록하지 않아 격리 재판정 기회(L1060 도장)만 쓰고 해제가 커밋되지 않아 그 포지션 손절이 운영자 해제 전까지 멈췄다(실측).
  「보류 기록 먼저」는 그 해제를 HEAD 와 같은 트랜잭션으로 커밋하므로 격리 재판정 포지션도 같은 주기 재판정에서 손절이 난다. 무산 시 부수효과도 HEAD 보류 갈래와
  같아진다(r1 P2-2). 감사: 그 주기 exit_events 는 「보류 행(working_order_not_cleared) → 재판정 행(손절 무장)」 두 행이다(r1 P2-3) — Q1 류 질의는 보류를 세되
  같은 주기 손절 행으로 지연 0 을 가린다.
- D2b 치움 확인은 목록에서 빠짐만으로 하지 않는다: 재확인 뒤 반드시 `ReleaseClearedExitProposal`(주문 번호별 종결 증거 판정, L1815)을 지나야 하며, 소유가 모호해
  `LiveOrdersForSymbol` 에서 빠진 주문은 치움이 아니다(r1 P2-6, fills.go `COUNT(DISTINCT owner.intent_id)=1`).
- D3 다시 읽기는 부수효과가 없어야 한다(spec). 후보 B 의 `workingSet(ctx, &ExitCycle{})` 전체 재호출은 **금지** — 새 cycle 이 `unobservedTally` owner 를 바꿔
  `settleUnobserved` 가 다른 포지션의 미관측 연속(기점 · 연속 id · 적재 · 강화 표시)을 지웠다(r1 P1-1 실측: c2 Unobserved 1→0, records 2→0), 그리고 `markHeld` ·
  `ReconcileStrategyProtection` · `queueStrategyProtectionAlert` · `openState` 를 다시 돌린다(r1 P3-2). 그 포지션만 읽되 자격 판정(격리 · identity · 격리 재판정 ·
  a150 overlay)은 `workingSet` 과 **같은 유도 하나**를 재사용한다(따로 다시 구현 금지, r1 P2-6) — 유도를 함수로 빼면 그 함수와 `workingSet` 둘 다 FLM.
  이 주기 미관측 집계 · 기록 · 위 부수효과는 재판정 전후로 바뀌지 않는다.
- D4 기록: D2 로 확정 — 보류 행이 먼저 커밋되고 재판정이 둘째 행. 새 사유 enum 금지(기존 값만).
- D5 집계: `cycle.Judged` · `noteJudged` · giveback 표식 · `reportSourceAge` · 미관측 집계는 포지션당 한 번만 센다(재판정은 세지 않음).
- D8 용어: 이 change 의 「치움 뒤 재판정」과 a084 「격리 재판정」(선택기 개정 도장)은 다른 것이다 — 코드 · 주석 · 시험 이름에서 섞지 않는다(r1 P3-1).
- D6 a094 D−4.3 의 다른 규칙(종결 증거 없이는 해제 · 제출 없음, 시간 경과 해제 없음, 매수는 취소 접수로 치움)은 불변.
- D7 FLM · 핀: `record` · `clearTheSymbol` · `ObserveOnce` 본문 편집 → 함수마다 FLM 번들(gate ⑤). A163 렌더 핀(`TestA163TheJudgementFunctionsRenderExactlyAsBeforeTheChange`)의
  기대 렌더를 갱신하고 그 갱신이 이 change 의 편집뿐임을 diff 로 보인다. a166 census(`internal/accountbudgetruntime`)가 고정하는 배선 함수 본문은 건드리지 않는다(편집 전 shapes.json rg).

## 시험 (RED → GREEN)

엔진 · 저널 하네스(evidence `experiments/engine_zz_a221_probe_test.go.txt` 의 a218 하네스 재사용, 실제 저널 · Guardian, 가짜 시세 · 전송), 토글 OFF · ON 둘 다.
각 고정물은 먼저 **재확인 갈래에 닿는지** 단언한다(닿지 않는 고정물은 변이를 공허하게 통과시킨다, r1 P1-2).

1. (RED) RATCHET C6: 72100 · 69000 — 익절 매도 x4 작업 중, 종결 스냅숏(체결 0)이 취소와 같은 주기에 기록 → 첫 아래 주기에 `sell x10`, exit_events 는 보류 행 → 손절 행.
   1v. 같은 모양을 실제 `execgw.Gateway`(가짜 전송)로 — CANCEL attempt · `ConfirmedCancelOf` · `Gateway.UnsettledOnSymbol` 갈래를 지나게(r1 P1-2).
2. (RED) RATCHET 취소 전 절반 체결 → 첫 주기 `sell x8`(새 보유) — x10 이면 실패.
3. (RED) LADDER H50 · BAL 같은 모양 → 첫 주기(H50 절반 체결 x9).
4. (회귀) 종결 증거 늦음 → 첫 주기 보류(`working_order_not_cleared`) · 증거 다음 주기 손절(지금과 같음).
5. (회귀) 다른 원인 동반 — 하위 경우마다 「같은 주기에 성공한 매도 취소 + 다른 원인」 고정물(작업 중 주문 2 개 이상, 또는 호출 횟수별 응답을 주는 unsettled 함수):
   취소 실패 · 조회 실패 · 앞 주기 취소 대기 · **첫 읽기 뒤 · 재확인 전에만 나타나는** 다른 미종결 attempt → 재판정 0, 보류.
5b. (RED) 소유 모호 — 재확인에서 목록에서 빠졌지만 주문 번호로 종결 증거가 없음 → 재판정 0, 보류(r1 P2-6).
6. (RED) 재판정 무산: 새로 읽은 상태에서 판정 대상 아님(보유 0 · 닫힘) 또는 시세 사용 불가 → 주문 0, 보류 행 1, 지연 타이머 · 연속 실패 계수가 HEAD 와 같음(r1 P2-2).
7. (RED) 재판정 한 번: 재판정 중 새 엔진 매도가 나타나도록 주입(가짜 원장 · 전송이 둘째 판정에서 작업 중 주문을 돌려줌) → 그 주기 judge 호출 포지션당 최대 2, 주문 0.
8. (RED) 부수효과 0: **시세 없는 둘째 포지션**을 둔 고정물에서 재판정 주기의 `cycle.Unobserved` · `UnobservedRecordsForTest()` · 격리 경보 · a084 도장 · `cycle.Judged` ·
   전략 보호 대사 · 알림 횟수가 재판정 없는 대조 주기와 같다(r1 P1-1 · P3-2).
9. (RED) 브로커 호출 0 추가: 가짜 전송기 조회 · 취소 호출 수 계수.
10. (대조) 익절 체결 뒤 · 발의 없음 포지션 → 지금과 같음(첫 주기). a150 띠(R4) 결과 바이트 동일.
11. 계약 시험 넷 갱신(proposal 목록) — 각 갱신이 「취소 주기 손절」 한 가지 이유뿐임을 review 에 표로.
12. (RED) 격리 재판정 포지션(r1 BLOCKER-1): selector_revision 낮은 `ambiguous_recovery` 격리 + 익절 x4 작업 중 + 보호선 아래 · 같은 주기 종결 → 격리 해제 커밋, 손절이
    같은 주기(늦어도 두 주기 안)에 나감. 후보 B 모양(첫 판정 미기록)이면 실패해야 한다.
13. (RED) 값 동치: 같은 주기 재판정의 action · level · 수량 · 지정가가 HEAD 에서 다음 주기에 나던 판정과 같다(r1 P2-4).
14. 순서: 재판정이 `reportSourceAge` · `settleUnobserved` 앞임을 시험 또는 AST 구조 시험으로 고정(r1 P2-1).
15. `errA221`류 표시 신호가 `cycle.Err` 로 새지 않음(r1 P3-3).

## 변이 원장

- M1 재확인 삭제(L1804 그대로) → 시험 1 · 2 · 3.
- M2 재판정 대신 첫 판정 수량으로 무장(후보 A) → 시험 2(과매도 x10).
- M3 「그 밖의 원인 없음」 조건 삭제 → 시험 5.
- M4 재판정 안에서 재확인 표시 억제 삭제 → 시험 7.
- M5 첫 판정 보류 기록 생략(후보 B 모양) → 시험 6 · 12.
- M6 다시 읽기에 새 cycle / `workingSet` 전체 재호출 → 시험 8.
- M7 `UnsettledOnSymbol` 재확인 삭제 → 시험 5(재확인 전에만 나타나는 미종결).
- M8 `ReleaseClearedExitProposal` 우회(목록에서 빠짐만으로 치움) → 시험 5b.
- M9 재판정을 `settleUnobserved` 뒤로 → 시험 14 · 8.
- 그 밖에 구현자가 FLM 에서 찾은 분기.

## 롤백 · 배포

- 롤백 = 배포 직전 이미지(schema 38 같음). 상태 이전 없음, 배포 전제 질의 없음(격리 · 저장 snapshot 해석 무변).
