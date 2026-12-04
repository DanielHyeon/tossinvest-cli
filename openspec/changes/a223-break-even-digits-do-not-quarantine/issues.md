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
