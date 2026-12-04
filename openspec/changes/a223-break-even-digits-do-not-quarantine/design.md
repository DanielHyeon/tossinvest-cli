# a223 design

## 근거 (증거 커밋 3bd834765)

- `analysis/evidence.md` A-1(본전 값 흐름 표 7 소비자, AST 30 함수) · A-2(X1 잡음 전수) · A-3(X3 배포 순간 두 빌드 · 한 DB) · 질문 B(I5 경로 표).
- Manager 확인: `internal/costs/costs.go` `EstimateTradeCost`(L485-514) 는 commission · tax · fx 모두 `value × rate`, 최소 · 고정 · 반올림 없음 →
  `BreakEvenSellPriceWithFloor`(L552-586) 에서 profit = 0 이면 수량이 약분된다. 운영 저널 사본(2026-12-04 15시대) Q1 = LADDER 1 · Q2 = 0 · Q3 = 0 · Q4 = 닫힌 LADDER 5.

## 결정

- D1 `ExitObserver.breakEven`(exitloop.go L1090-1100): 마지막 줄을 `o.opts.Costs.BreakEvenSellPrice(m.state.EntryPrice, "1", market)` 로. 수량 공백 · 0 거절
  (L1095-1098)은 유지 — 본전이 아니라 「보유가 있는가」 검사이고, 없으면 judge 가 지금처럼 그 포지션을 판정하지 않는다(FLM 으로 확인).
- D2 후보 c2(저장 본전 재사용)는 채택하지 않는다: 운영 Q2 = 0 이라 배포 순간 노출이 없고, c2 는 엔진 본전 경로에 저장 snapshot 읽기라는 새 결합을 만든다.
- D3 개정 상수 · 선택기 · 평가기 불변. 이미 I1 로 격리된 행을 풀 개정 올림은 하지 않는다(운영 Q4 의 미해제 행은 전부 닫힌 LADDER · ambiguous_recovery, I1 무관).
- D4 I5 둘째 층 없음(proposal Non-goals).

## 시험 (RED → GREEN)

1. (RED) 엔진 · 저널: RATCHET · 토글 OFF/ON · BREAKEVEN · taken 0 · r .85, 수량 6 → 7(진입 70000 KR — 본전 끝자리가 오르는 쌍, a220 be-by-quantity) 추가 매수 뒤
   같은 단계 관측 → 격리 행 0 · 경보 0, 다음 관측이 보호선 아래면 같은 주기에 손절 발의(`sell` 전량).
2. (RED) 같은 하네스 US 변형(US 잡음 쌍은 X1 에서 고른다 — 진입가를 증거에서 인용).
3. (RED) 순수 단위: 여러 진입가 × 수량 1..50 에서 `breakEven` 결과가 수량 1 결과와 바이트 동일(엔진 내부 시험 seam 이 없으면 judge 경로의 저장 `RealBreakeven` 으로 관측).
4. 11b 재정의: `TestA220ScaleInBreakEvenRiseIsStillQuarantinedLoudly` → 격리 0 · 이후 손절(이름도 새 규칙으로). 기존 함수 본문 편집 → FLM.
5. (회귀) 수량 0 · 공백 포지션 거절 유지.
6. (회귀 대조) Guardian · 순 RR 본전 값 불변(이미 "1"), LADDER 토글 OFF 바이트 동일.
7. (배포 순간 고정) X3 S1 모양: 옛 빌드식 저장(BE(q) < BE(1))을 새 빌드가 읽으면 1회 `ambiguous_recovery` 격리 + 경보(시끄러운 fail-closed)임을 시험으로 고정 — 배포 전제조건의 근거.

## 변이 원장

- M1 수량 인자를 다시 현재 수량으로 → 시험 1 · 3 · 4 가 잡아야 함.
- M2 수량 공백 · 0 거절 삭제 → 시험 5.
- M3 `"1"` 대신 `"2"`(수학적 동치 · float 잡음만 다름) → 시험 3 이 잡으면 「수량 1 정의」 고정, 못 잡으면 동등 변이로 기록하고 이유를 남긴다.
- 그 밖에 구현자가 찾은 분기.

## 롤백 · 배포

- 롤백 = a220 이미지(schema 38). 배포 전제: 배포 직전 운영 저널 사본 Q2 = 0(아니면 보류 · 보고).
