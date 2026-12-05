# a218 issues — 범위 밖 후보(별도 change 결정 대상)

| # | 후보 | 근거 | 성격 |
|---|---|---|---|
| I1 | RATCHET BREAKEVEN · taken 0 에서 r 이 1.0R 을 넘는 주기의 복구 선택 거부 → 격리(OFF 에도 있음, evidence3 N2) | evidence3 §5 N2, 시험 10b(ON = OFF 결과 고정) | 실제 런타임 오류(OFF 결함) — 사용자 결정 ⓒ 로 a218 뒤 별도 change |
| I2 | a150 admitted floor 상향 주기와 LADDER rung 승격이 겹치면 그 rung 익절 발의가 영영 안 나옴(record B5 보류 → 다음 주기 승격 없음) | evidence3 §5 N1, 시험 18 이 지금 동작(보류)을 고정 | 실제 런타임 오류(a150 쪽, 드묾) |
| I3 | US 비용 모형 실측 · US 하한 — 지금 모형상 본전 +2.12% 가 트리거보다 높아 켜자마자 손실 매도 | proposal 「하지 않는 것」 | 기능 확장(데이터 뒤) |
| I4 | 트리거 T · 폭 W 재조정 — 눌림 기록(`exit_giveback_marks`)으로 1.5% 통과를 실측한 뒤 | 사용자 결정 ⓐ, design D5 | 근거 데이터 수집 뒤 결정 |
| I5 | 한 번 튄 고가 · 배당락 갭이 하한 → 전량 청산(여러 관측 확인 · 배당락 · 권리락 조정) | gstack 리뷰 P2-1, design D8 | **폐기(사용자 결정 2026-12-03 「1,2 번은 폐기」)** — 두 번 연속 관측 확인 · 배당락 보정 둘 다 하지 않음. 위험은 design D8 고지로 남음 |
| I6 | 보호선이 왜 올랐는지 이벤트에 남지 않음(`WinningReason = previous` 뿐) — a218 하한 · a150 floor 표기 | r1 P3-2(proposal-freeze), design D8 | 감사 · 재현성 |
| I7 | baseline 이 대체 주문가가 되는 갈래(`exitFallbackLimit` · `sellIntent`)에서 호가 단위가 아닌 보호선 — 생산 경로 미도달 | edit-surface (가), design D1 | 극단 edge(unsupported 로 둠) |
| I8 | 콘솔 표시(하한 · 눌림 기록) | tasks 4.5 | 개발 편의 |
