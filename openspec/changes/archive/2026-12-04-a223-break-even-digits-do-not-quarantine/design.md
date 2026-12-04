# a223 design

## 근거 (증거 커밋 3bd834765)

- `analysis/evidence.md` A-1(본전 값 흐름 표 7 소비자, AST 30 함수) · A-2(X1 잡음 전수) · A-3(X3 배포 순간 두 빌드 · 한 DB) · 질문 B(I5 경로 표).
- Manager 확인: `internal/costs/costs.go` `EstimateTradeCost`(L485-514) 는 commission · tax · fx 모두 `value × rate`, 최소 · 고정 · 반올림 없음 →
  `BreakEvenSellPriceWithFloor`(L552-586) 에서 profit = 0 이면 수량이 약분된다. 운영 저널 사본(2026-12-04 15시대) Q1 = LADDER 1 · Q2 = 0 · Q3 = 0 · Q4 = 닫힌 LADDER 5.
- 동결 리뷰 r1(`review.md`): BLOCKER 0 · P1 0 · P2 4 · P3 4, 처분 반영.

## 결정

- D1 `ExitObserver.breakEven`(exitloop.go L1090-1100): 마지막 줄을 `o.opts.Costs.BreakEvenSellPrice(m.state.EntryPrice, "1", market)` 로. 수량 공백 · 0 거절
  (L1095-1098)은 유지 — 「보유가 있는가」 검사이며, 생산 판정 경로에서는 `workingSet`(L636 `isZeroQuantity`)이 공백 · 해석 불가 · ≤0 수량을 먼저 거르므로
  `ObserveOnce` 로는 닿지 않는 이중 방어다(r1 P2-2). 해석 불가 · 음수 수량의 fail-closed 범위는 `isZeroQuantity` 가 같은 집합을 잡아 줄지 않는다.
  doc 주석 L1083-1089 와 `a218_giveback.go` L98 주석을 새 정의로 고친다(r1 P3-2). L98 이 함수 본문 안이면 그 함수도 FLM 번들 대상(gate ⑤).
- D2 후보 c2(저장 본전 재사용)는 채택하지 않는다: 운영 Q2 = 0 이라 배포 순간 노출이 없고, c2 는 엔진 본전 경로에 저장 snapshot 읽기라는 새 결합을 만든다.
- D3 개정 상수 · 선택기 · 평가기 불변. 이미 I1 로 격리된 행을 풀 개정 올림은 하지 않는다(운영 Q4 의 미해제 행은 전부 닫힌 LADDER · ambiguous_recovery, I1 무관).
  결과: 배포 · 롤백 순간 S1 모양 격리는 운영자 해제 전까지 이어진다 → 배포 전제를 엔진 정지 뒤 · 기동 전 Q2 = 0 으로 좁힌다(r1 P2-4).
- D4 I5 둘째 층 없음(proposal Non-goals).
- D5 호가 격자 방향(r1 P2-3): KR 에서 한 호가 늦은 손절 35 쌍을 받아들인다 — 정확한 본전 · 엄격 `<` 근거, 사용자 결정 「a223 1」(2026-12-04). Pre-Edit 2.1 에 불변식 6 근거 문장으로 남긴다.
- D6 비용 비례 전제(r1 P3-1): 런타임 가드는 두지 않는다(새 가드 아님). costs 패키지에 **시험 하나**로 전제를 못 박는다 —
  `BreakEvenSellPrice(entry, q, market)` 와 `(entry, "1", market)` 의 상대 차 ≤ 1e-12(KR · US 진입가 표본 × q ∈ {2,3,7,50,999}). 최소 · 고정 수수료나 반올림이 들어오면 이 시험이
  깨져 엔진 본전 정의를 다시 보게 한다. 시험 이름 · 실패 메시지에 `exitloop breakEven` 의존을 적는다.

## 시험 (RED → GREEN)

1. (RED) 엔진 · 저널: RATCHET · 토글 OFF/ON · BREAKEVEN · taken 0 · r .85, 수량 6 → 7(진입 70000 KR — 본전 끝자리가 오르는 쌍, a220 be-by-quantity) 추가 매수 뒤
   같은 단계 관측 → 격리 행 0 · 경보 0, 다음 관측이 보호선 아래면 같은 주기에 손절 발의(`sell` 전량).
   1b. (RED) 같은 하네스 수량 **감소** 변형(엔진 밖 매도, taken 0 유지 — 생산 경로는 사람이 앱에서 판 수량을 대사가 반영하는 `ApplyPositionAdjustment`(MANUAL); 저널이 아는 매도 체결은 `ApplyExitFill → TakenAfterFill` 로 taken 을 올려 이 모양이 아님, 구현 3.1 확인) — q2 < q1 이면서 BE(q2) > BE(q1) 인 쌍을 X1 에서 골라 인용(r1 P3-3a).
2. (RED) 같은 하네스 US 변형(US 잡음 쌍은 X1 에서 고른다 — 진입가를 증거에서 인용).
3. (RED) 순수 단위: 여러 진입가 × 수량 1..50 에서 `breakEven` 결과가 수량 1 결과와 바이트 동일. 기대값은 시험 안에서
   `costs.DefaultModel().BreakEvenSellPrice(entry, "1", market)` 로 **독립적으로** 구한다(엔진 출력끼리 비교 금지, r1 P3-3c). 진입가 표본에는 q=3 에서 BE(1) 과
   다른 KR 진입가를 반드시 넣는다(M3 이 잡히게, r1 P2-1).
4. 11b 재정의: `TestA220ScaleInBreakEvenRiseIsStillQuarantinedLoudly` → 격리 0 · 이후 손절(이름도 새 규칙으로). 기존 함수 본문 편집 → FLM.
5. (회귀) 수량 0 · 공백 · 해석 불가 거절 유지 — 엔진 내부 시험으로 `o.breakEven` 을 직접 불러 오류를 단언한다(생산 경로에서는 workingSet 이 먼저 거르므로 종단 시험 불가, r1 P2-2).
6. (회귀 대조) Guardian · 순 RR 본전 값 불변(이미 "1"), LADDER 토글 OFF 바이트 동일.
7. (배포 순간 고정) X3 S1 모양: 옛 빌드식 저장(BE(q) < BE(1))을 새 빌드가 읽으면 `ambiguous_recovery` 격리 + 경보(시끄러운 fail-closed)이고 다음 주기에도 주문 0(해제 전까지)임을 고정.
   저장 행은 JSON 문자열 편집이 아니라 옛 `RealBreakeven` 을 넣은 `RatchetSnapshotInput` 을 **평가기로 돌려** snapshot · 평탄화 열 · digest 를 일관되게 만든다
   (a220 시험 10 의 재봉인 방식 + 평가기 출력, r1 P3-3b) — 안 그러면 `stored_snapshot_corrupt` 로 가 다른 결론을 고정한다.
8. (전제 고정) D6 costs 비례 시험.

## 변이 원장

- M1 수량 인자를 다시 현재 수량으로 → 시험 1 · 1b · 3 · 4 가 잡아야 함.
- M2 수량 공백 · 0 거절 삭제 → 시험 5(내부 직접 호출).
- M3 `"1"` 대신 `"3"` → 시험 3 이 잡아야 함(`"2"` 등 2 의 거듭제곱은 IEEE 에서 비트 동치라 쓰지 않는다, r1 P2-1 실측 pow2Diff = 0).
- M4 costs 에 최소 수수료 1 원을 넣는 변이 → 시험 8 이 잡아야 함.
- 그 밖에 구현자가 찾은 분기.

## 롤백 · 배포

- 롤백 = a220 이미지(schema 38). 배포 · 롤백 모두 전제: 엔진 정지 뒤 · 새(또는 옛) 엔진 기동 전, 정지된 운영 저널 사본으로 Q2 = 0(아니면 보류 · 보고).
