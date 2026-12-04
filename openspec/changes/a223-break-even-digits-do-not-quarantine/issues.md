# a223 issues

## I1 — `internal/exitpolicy/recovery.go:170` 주석이 a223 뒤로 낡음 (구현 리뷰 P3-1, 미수리 · 기록만)

- 자리: `SelectRecoverySnapshot` 함수 본문 안(함수 L141-184), a220 D2 주석 둘째 줄
  「같은 목표의 다른 다음 보호선(Breakeven 후보의 보호선 = 비용 포함 본전, 수량에 따라 float 끝자리만 움직임)」.
- 낡은 이유: a223 D1 뒤로 엔진 본전은 수량 1 기준이라 수량이 바뀌어도 끝자리가 안 움직임. 지금 D2 가 실제로 받는 모양은
  「배포 · 롤백 순간처럼 옛 빌드 행과 새 빌드 재계산의 다음 보호선 문자열만 다른 HALF_RISK 쌍」 이다
  (엔진 수준 고정: `TestA223OldBuildHalfRiskRowIsRecomputedAtDeploy`, 변이 원장 M6).
- 안 고친 이유: 함수 본문 안의 주석이라 고치면 gate ⑤ 가 `SelectRecoverySnapshot` 의 FLM 번들을 요구함 —
  Manager 처분(4.3)대로 번들을 늘리지 않고 여기 기록함. 동작 · 판정에는 영향 없음(주석).
- 다음: 이 함수 본문을 고치는 다음 change 가 이 줄을 위 문장으로 바꿀 것.

## I2 — a218 · a219 시험 기대값 헬퍼가 옛 정의(현재 수량)로 본전을 계산함 (gstack 리뷰 2차 P3-2, 미수리 · 기록만)

- 자리: `a218KRBreakEven`(`internal/app/engine/a218_trailing_floor_test.go:71`, 호출 L92 · 172 · 223 · 257),
  `a218BreakEven`(`a218_trailing_floor_internal_test.go:40`), `a219USBreakEven`(`a219_us_trailing_floor_test.go:97`, 호출 예 L220).
- 지금 초록인 이유: 고정물 쌍이 우연히 수량 1 값과 같은 본전 문자열을 냄. 고정물 수량을 바꾸면 엉뚱한 이유로 깨지고,
  그때 기대값을 수량별로 「고쳐」 옛 정의로 되돌릴 위험이 있음. 회귀 자체는 a223 시험(1 · 1b · 2 · 3 · 6 · 7, 변이 M1)이 단독으로 잡음.
- 안 고친 이유: 기존 시험 함수 본문 편집이라 gate ⑤ 가 FLM 번들 3 개 이상을 요구함. 고정력에는 영향 없음.
- 다음: 이 파일들을 고치는 change 가 헬퍼에 수량 `"1"` 을 넘길 것.

## I3 — US 호가 격자 방향은 KR 과 다름, 사용자 결정의 근거는 KR 만 (gstack 리뷰 2차 P3-4, 기록만)

- proposal 의 US 0.01 격자 측정: 새 빌드가 늦게 손절하는 쌍 500 · 이르게 손절하는 쌍 861(KR 35 쌍은 전부 늦음).
- 사용자 결정 「a223 1」 의 기록(review P2-3 · design D5)은 KR 35 쌍을 근거로 함.
- US 0.0001 격자 · 1 달러 미만 가격은 미측정(r1 미확인과 같음).
- 처분: Manager 가 배포 승인 요청 때 사용자에게 US 범위를 명시해 확인받음. 이 change 범위에서는 기록만.

## I4 — 비용 요율을 바꾼 릴리스를 배포하면 같은 모양으로 격리됨 (기존 동작)

- 운영 요율 override 는 생산에 배선돼 있지 않음(`costs.DefaultModel()` 만, r1 P3-4) — 요율 변경은 릴리스 배포로만 일어남.
- 그 배포 순간 BREAKEVEN · taken 0 행의 다음 보호선이 바뀌어 S1 모양 격리가 날 수 있음. a223 으로 바뀌지 않음(proposal Non-goals).
  요율을 바꾸는 change 는 배포 전제(엔진 정지 뒤 · 기동 전 Q2 = 0)를 같이 걸 것.

## I5 — 후보 b · c2 를 쓰지 않은 이유

- 후보 b(선택기 수치 허용오차): proposal Non-goals 「본전 계산의 정확한 십진 산술화(후보 a) · 선택기 수치 허용오차(후보 b)」 — 범위 밖.
- 후보 c2(저장 본전 재사용): design D2 「운영 Q2 = 0 이라 배포 순간 노출이 없고, c2 는 엔진 본전 경로에 저장 snapshot 읽기라는 새 결합을 만든다」.

## I6 — 엔진 본전은 첫 진입가(`m.state.EntryPrice`)로 계산함 (기존, 미검증 advisory)

- 더 비싼 값에 추가 매수한 뒤에는 BREAKEVEN 보호선이 혼합 원가 기준 본전보다 낮을 수 있음. a223 전후 같음(수량 인자만 바뀜).
- 확인한 것: 합성 하네스에서 추가 매수가 `exit_states.entry_price` 를 바꾸지 않음 — a223 시험 1(진입 70000, 71750 에 추가 매수 1)에서
  추가 매수 전후 판정 본전이 바이트 동일하고 독립 계산한 BE(1)(진입 70000)과 같음. 하네스 추가 매수는 `a220ScaleIn`(결정 · 주문 · 체결 기록) 경로임.
- 확인 안 한 것: 운영 저널에서의 실제 값, 그리고 혼합 원가 본전을 써야 하는지(정책 판단) — 이 change 범위 밖.

## 잔여 위험

- 비용 비례 전제(본전 식에서 수량이 약분됨)는 costs a223 시험(`TestA223BreakEvenIsQuantityFreeBecauseExitloopBreakEvenPricesOneShare`)과
  변이 M4 로만 지킴 — 최소 · 고정 수수료를 들이면 그 시험이 깨지며 exitloop `breakEven` 의 의존을 짚음.
