## ADDED Requirements

### Requirement: 열린 편입 포지션의 정책은 진행 상태를 유지한 채 다시 적용된다
시스템은 외부 편입 · MANAGED · LADDER 포지션의 exit state 정책 identity 를 운영자 REAPPLY 명령으로 등록 공통 정책 하나 또는 편입 보호선 사본(익절 없음)으로 바꿀 수 있어야 한다 (SHALL). lifecycle · exit state · exit 이벤트 · 감사는 한 트랜잭션에 기록되고 (SHALL) 해제 단계를 거치지 않는다 (MUST NOT). 진입가 · 초기 손절 · high-water · 부분익절 비율 · generation 은 바뀌지 않으며 (MUST NOT), 편입 기록의 정책 ID 도 바꾸지 않는다 (MUST NOT) — 열린 포지션의 정본은 exit state 정책이다, high-water 가 이미 지난 새 rung 은 도달로 기록하되 그 부분익절을 소급하지 않는다 (MUST NOT).

#### Scenario: 진행 상태 유지
- **WHEN** 진입가 10000, BALANCED rung2 도달, 부분익절 0.4375 인 편입 포지션을 HYBRID_50 으로 REAPPLY 한다
- **THEN** 정책은 HYBRID_50 이 되고 진입가 · 초기 손절 · high-water · 부분익절 비율 · generation 은 그대로이며 소급 매도는 없다

#### Scenario: 보호 공백 없음
- **WHEN** REAPPLY 가 커밋된다
- **THEN** 그 포지션은 어느 순간에도 exit 관측 대상에서 빠지지 않고 다음 관측 주기에 새 정책 표로 판정된다

#### Scenario: preview 뒤 상태 변화
- **WHEN** preview 뒤 exit 판정이 보호선 · rung · high-water 중 하나를 바꾼 다음 apply 한다
- **THEN** 거부하고 아무것도 쓰지 않는다

#### Scenario: 옛 정책으로 계산한 늦은 판정
- **WHEN** REAPPLY 커밋 전 옛 정책으로 계산된 판정이 커밋 뒤에 기록되려 한다
- **THEN** 그 판정은 거부되고 다음 주기에 새 정책으로 다시 계산된다

### Requirement: 재적용의 보호선은 명시 승인 없이 내려가지 않는다
REAPPLY 뒤 보호선은 현재 값과 새 정책으로 계산한 값 중 큰 값이어야 한다 (SHALL). 새 값이 더 낮을 때는 운영자가 그 preview 에서 위험 확인(체크박스와 3 초 대기, 문구 입력 없음)을 한 경우에만 낮출 수 있고 (MAY), 승인 여부는 감사에 남아야 한다 (SHALL). 이 승인된 하향은 재편입(READOPT)과 같이 자동 경로의 기준선 단조 요구 밖의 명시적 사람 행위다.

#### Scenario: 하향 미승인
- **WHEN** 보호선 10200 인 포지션의 새 정책 보호선이 10120 이고 하향 승인이 없다
- **THEN** 보호선은 10200 을 유지한다

#### Scenario: 승인된 하향
- **WHEN** 같은 포지션을 위험 확인과 함께 하향 승인으로 REAPPLY 한다
- **THEN** 보호선은 10120 이 되고 감사에 하향 승인이 기록된다

### Requirement: 재적용할 수 없는 포지션은 아무것도 쓰지 않고 거부된다
엔진 진입 포지션, RATCHET 포지션, 편입 보호선 사본 포지션을 편입 해소 결과에 부분익절 rung 이 있거나 최종 전량 익절이 있는 정책으로 바꾸려는 경우(floor_only_exit 토글은 읽지 않는다), 같은 position generation 에 활성 exit snapshot 격리가 있는 포지션, RELEASED · 미체결 exit · CLOSING · 완료 포지션, 현재와 같은 정책, 등록 밖 정책, 그리고 대상 정책이 최종 전량 익절을 갖고 high-water 가 그 최종 rung 트리거 이상인 경우의 REAPPLY 는 lifecycle · exit state · 감사를 쓰지 않고 거부해야 한다 (SHALL).

#### Scenario: 엔진 진입 포지션
- **WHEN** 엔진이 진입한 포지션에 REAPPLY 를 요청한다
- **THEN** 거부하고 아무것도 쓰지 않는다

#### Scenario: 격리된 포지션
- **WHEN** 활성 exit snapshot 격리가 있는 편입 포지션에 REAPPLY 를 요청한다
- **THEN** 거부하고 아무것도 쓰지 않으며 격리는 그대로다

#### Scenario: 최종 전량 익절을 이미 지난 포지션
- **WHEN** 진입가 10000, 고점 10700 인 편입 포지션을 최종 rung 트리거 +6% 에서 전량 익절하는 BALANCED 로 REAPPLY 한다
- **THEN** 거부하고 아무것도 쓰지 않으며, 같은 포지션의 HYBRID_50 REAPPLY 는 허용된다

#### Scenario: 사본 행의 대상
- **WHEN** 편입 보호선 사본으로 관리되는 포지션을 HYBRID_50 또는 BALANCED 로 REAPPLY 한다
- **THEN** 거부하고 아무것도 쓰지 않으며, 같은 포지션의 RUNNER REAPPLY 는 허용된다

#### Scenario: 미체결 청산
- **WHEN** 미체결 exit 가 있는 편입 포지션에 REAPPLY 를 요청한다
- **THEN** 거부하고 아무것도 쓰지 않는다
