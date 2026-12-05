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
- D2b 첫 판의 재확인은 **읽기 전용**이고 해제 함수와 **같은 허용식 하나**를 쓴다(r2 P2-3 · 구현 1.3 권고): `LiveOrdersForSymbol` · `UnsettledOnSymbol`, 발의가 무장돼
  있으면 `ExitIntentAttempts(intent)` 를 읽어 `releasesUnaccepted() || ORDERS_CLOSED`(exit_proposal_release.go L74 · L90-94)가 참일 때만 표시한다. 이 허용식은 journal 에
  이름 붙인 판정 하나로 빼서 `ReleaseClearedExitProposal` 과 재확인이 함께 부른다(판정 둘 금지 — journal 편집 → FLM). 실제 해제는 재판정 판의 `clearTheSymbol` 이 HEAD 경로
  (L1807-1820)로 한다. 허용식이 막는 실제 모양은 「접수 확정 · 주문 번호 없음」(`broker_order_id=''`, AWAITING_CLOSE — 목록에서 빠지지만 종결 증거 없음) → 허용식 거짓 → 재판정 0(r1 P2-6).
  정정(구현 적대 리뷰 P3-2, 2026-12-04): 소유가 모호한 주문은 목록에서 조용히 빠지지 않는다 — 같은 canonical scope 에서 `guardTrackedFillIdentity`(fills.go L1730-1740)가
  먼저 오류를 내고 재확인은 읽기 오류 → 보류(거짓)로 끝난다(시험 5b 는 AWAITING_CLOSE 모양). 허용식은 발의 intent 만 보며, 발의 아닌 intent 의 취소 매도는
  「목록에서 빠짐」에 기댄다 — 빠지는 다른 원인(주기 안 번호 소거 · 소유 모호)은 운영 불가 · 읽기 오류라 실용상 도달 불가로 판단.
  발의 없는(`withPending=false`) 판정은 엔진 매도를 취소하지 않으므로(clearTheSymbol B8 L1757) 재확인에 들어오지 않는다 — 시험으로 고정, 반례가 나오면 보류(구현 질문 3).
- D2c 재판정 조건(r2 P3-4): 새로 읽은 상태의 PendingAction 또는 보유 수량이 첫 판 판정 입력과 다를 때만 재판정한다 — 같으면 DecisionID 가 같아 `ErrProposalPending` 으로
  말없이 끝나며 그 앞에서 지연 타이머 · 연속 계수를 지우므로, 같으면 재판정하지 않고 보류(HEAD 와 같은 다음 주기 손절).
- D2d 재판정 판에서 치우기가 다시 막히면(r2 P2-4 실측 streak 2): 보류 행은 기록하되(기존 `record` 동작, 구현 질문 2 — 허용) `noteClearFailure` 는 다시 세지 않는다 —
  한 주기 한 포지션의 연속 실패는 1 번. `noteDelay` 는 멱등. 첫 판 보류의 `noteClearFailure` 는 HEAD 그대로라 앞선 두 주기도 실패했으면 그 주기에 연속 경보가 날 수 있다 —
  HEAD 와 같은 정당한 경보이고 같은 주기 재판정 성공이 그 뒤 연속을 끝낸다(구현 질문 6, 시험 기대값에 적음).
- D3 다시 읽기 = **D3-i**(r2 P2-1 · 구현 1.3 권고): `workingSet` 전체 재호출 금지(r1 P1-1). 그 포지션 하나를 `Positions` · `OpenExitStateResults` ·
  `ActiveExitSnapshotQuarantine` · `StrategyProtectionForPosition`(SELECT 만)로 읽고, 자격은 `workingSet` 이 쓰는 **같은 판정 함수들**(`isZeroQuantity` · `ExitEligible` ·
  `strategyProtectionMatchesExit` · `managedPolicyIdentity`)로 판단한다 — 격리는 `NeedsReJudgement` 를 부르지 않고 활성 격리가 있으면 무산한다(첫 판 보류 커밋이 격리 재판정 해제를 이미 커밋하므로 더 보수적이고 같은 결과, gstack P3-2 정정 2026-12-04). 함수 밖에 인라인으로 남은 a150 admitted floor 덮어쓰기(L759-769)만 순수 헬퍼로 빼서
  `workingSet` 과 새 읽기가 함께 부른다. `workingSet` 에서 쓰기 · 경보가 나는 갈래(openState · 손상/신원 격리 쓰기 · 보호 대사 · 미관리 경보 · a150 보호 대조 오류)를 만나면
  새 읽기는 **재판정하지 않고 보류**한다(그 쓰기 · 경보는 다음 주기 `workingSet` 이 지금처럼 한다). `Journal.ExitState(ctx,id)` 는 쓰지 않는다(completed · lifecycle 걸름 없음).
  브로커 호출 · 원장 쓰기 · 알림 · `markHeld` · cycle 접근 0 → 미관측 집계 무변. a090 census(`a090_workingset_exits_test.go` 이탈 11 키 · markHeld/unmarkHeld 자리)는 무변이어야 한다.
- D4 기록: D2 로 확정 — 보류 행이 먼저 커밋되고 재판정이 둘째 행. 새 사유 enum 금지(기존 값만).
- D5 집계: `cycle.Judged` · `noteJudged` · giveback 표식 · `reportSourceAge` · 미관측 집계는 포지션당 한 번만 센다(재판정은 세지 않음).
- D8 용어: 이 change 의 「치움 뒤 재판정」과 a084 「격리 재판정」(선택기 개정 도장)은 다른 것이다 — 코드 · 주석 · 시험 이름에서 섞지 않는다(r1 P3-1).
- D6 a094 D−4.3 의 다른 규칙(종결 증거 없이는 해제 · 제출 없음, 시간 경과 해제 없음, 매수는 취소 접수로 치움)은 불변.
- D7 FLM · 핀: `ObserveOnce` · `record` · `clearTheSymbol` · `workingSet`(헬퍼 추출) · journal 허용식 추출 대상(`ReleaseClearedExitProposal` 쪽 함수) 본문 편집 → 함수마다 FLM 번들(gate ⑤).
  A163 렌더 핀은 재판정 표시를 observer 필드로 두면 `record` 만 바뀐다(r2 P3-5) — 기대 렌더 갱신이 이 편집뿐임을 diff 로 보인다. a166 census 대상 아님(구현 1.3 · r1 확인).

## 시험 (RED → GREEN)

엔진 · 저널 하네스(evidence `experiments/engine_zz_a221_probe_test.go.txt` 의 a218 하네스 재사용, 실제 저널 · Guardian, 가짜 시세 · 전송), 토글 OFF · ON 둘 다.
각 고정물은 먼저 **재확인 갈래에 닿는지** 단언한다(닿지 않는 고정물은 변이를 공허하게 통과시킨다, r1 P1-2).

1. (RED) RATCHET C6: 72100 · 69000 — 익절 매도 x4 작업 중, 종결 스냅숏(체결 0)이 취소와 같은 주기에 기록 → 첫 아래 주기에 `sell x10`, exit_events 는 보류 행 → 손절 행.
   1v. 같은 모양을 실제 `execgw.Gateway`(가짜 전송)로 — CANCEL attempt · `ConfirmedCancelOf` · `Gateway.UnsettledOnSymbol` 갈래를 지나게(r1 P1-2).
2. (RED) RATCHET 취소 전 절반 체결 → 첫 주기 `sell x8`(새 보유) — x10 이면 실패.
3. (RED) LADDER H50 · BAL 같은 모양 → 첫 주기(H50 절반 체결 x9).
4. (회귀) 종결 증거 늦음 → 첫 주기 보류(`working_order_not_cleared`) · 증거 다음 주기 손절(지금과 같음).
5. (회귀) 다른 원인 동반 — 하위 경우마다 「같은 주기에 성공한 매도 취소 + 다른 원인」 고정물(작업 중 주문 2 개 이상, 또는 호출 횟수별 응답을 주는 unsettled 함수):
   취소 실패 · 조회 실패 · 앞 주기 취소 대기 · **첫 읽기 뒤 · 재확인 전에만 나타나는** 다른 미종결 attempt → 재판정 수 0 · 보류, 그리고 브로커 Cancel 호출 수가 HEAD 와 같음(r2 P3-2).
5b. (RED) 소유 모호 — 재확인에서 목록에서 빠졌지만 주문 번호로 종결 증거가 없음 → 첫 판 허용식 거짓 → 재판정 수 0, 보류(r1 P2-6 · r2 P2-3).
5c. (RED) D3-i 무산: 새 읽기가 쓰기 · 경보 갈래(예: 그 사이 exit 상태 손상 · 보호 대사 필요)를 만나면 재판정 0 · 보류, 그 주기 원장 쓰기 · 알림 0 추가. a090 census 시험 통과(r2 P2-1).
5d. (RED) D2c: 새 상태의 PendingAction · 수량이 첫 판과 같으면 재판정 0 · 지연 타이머 · 연속 계수 유지(r2 P3-4).
5e. (대조) 발의 없는 판정에서 엔진 매도는 취소되지 않아 재확인 0(구현 질문 3).
6. (RED) 재판정 무산: 새로 읽은 상태에서 판정 대상 아님(보유 0 · 닫힘) 또는 시세 사용 불가 → 주문 0, 보류 행 1, 지연 타이머 · 연속 실패 계수가 HEAD 와 같음(r1 P2-2).
7. (RED) 재판정 한 번: 재판정 중 새 엔진 매도 · 미종결이 나타나도록 주입(예: 세 번째 `UnsettledOnSymbol` 호출에서만 미종결) → 그 주기 judge 호출 포지션당 최대 2, 주문 0,
   보류 행 2 · 연속 계수 +1 만(r2 P2-4 — HEAD streak 1, D2 원형 streak 2 실측), 주기 끝에 재판정 표시가 비었음(r2 P3-1).
8. (RED) 부수효과 0: **시세 없는 둘째 포지션**을 둔 고정물에서 재판정 주기의 `cycle.Unobserved` · `UnobservedRecordsForTest()` · 격리 경보 · a084 도장 · `cycle.Judged` ·
   전략 보호 대사 · 알림 횟수가 재판정 없는 대조 주기와 같다(r1 P1-1 · P3-2).
9. (RED) 브로커 호출 0 추가: 가짜 전송기 조회 · 취소 호출 수 계수.
10. (대조) 익절 체결 뒤 · 발의 없음 포지션 → 지금과 같음(첫 주기). a150 띠(R4) 결과 바이트 동일.
11. 계약 시험 넷 갱신(proposal 목록) — 각 갱신이 「취소 주기 손절」 한 가지 이유뿐임을 review 에 표로.
12. (RED) 격리 재판정 포지션(r1 BLOCKER-1): selector_revision 낮은 `ambiguous_recovery` 격리 + 익절 x4 작업 중 + 보호선 아래 · 같은 주기 종결 → **c2 같은 주기에**
    격리 해제 커밋과 손절이 함께(HEAD 는 c3 — RED, r2 P2-2). 격리 포지션을 재확인에서 빼는 구현도 실패해야 한다.
13. (RED) 값 동치: 같은 주기 재판정의 action · level · 수량 · 지정가가 HEAD 에서 다음 주기에 나던 판정과 같다(r1 P2-4).
14. 순서: 재판정이 `reportSourceAge` · `settleUnobserved` 앞임을 시험 또는 AST 구조 시험으로 고정(r1 P2-1).
15. `errA221`류 표시 신호가 `cycle.Err` 로 새지 않음(r1 P3-3).

## 변이 원장

- M1 재확인 삭제(L1804 그대로) → 시험 1 · 2 · 3.
- M2 재판정 대신 첫 판정 수량으로 무장(후보 A) → 시험 2(과매도 x10).
- M3 「그 밖의 원인 없음」 조건 삭제 → 시험 5.
- M4 재판정 안에서 재확인 표시 억제 삭제 → 시험 7(주기 끝 표시 비었음 단언 또는 AST 구조 시험 — 단일 순회 소비로 동등 변이가 되지 않게, r2 P3-1).
- M5 첫 판정 보류 기록 생략(후보 B 모양) → 시험 6 · 12.
- M6 다시 읽기에 새 cycle / `workingSet` 전체 재호출 → 시험 8.
- M7 `UnsettledOnSymbol` 재확인 삭제 → 시험 5(재확인 전에만 나타나는 미종결).
- M8 첫 판 재확인에서 허용식 판정 삭제(목록에서 빠짐만으로 표시) → 시험 5b(r2 P2-3).
- M10 D2c 조건 삭제 → 시험 5d. M11 재판정 판 `noteClearFailure` 생략 삭제 → 시험 7. M12 D3-i 무산 갈래 삭제(쓰기 갈래에서도 재판정) → 시험 5c.
- M9 재판정을 `settleUnobserved` 뒤로 → 시험 14 · 8.
- 그 밖에 구현자가 FLM 에서 찾은 분기.

## 롤백 · 배포

- 롤백 = 배포 직전 이미지(schema 38 같음). 상태 이전 없음, 배포 전제 질의 없음(격리 · 저장 snapshot 해석 무변).
