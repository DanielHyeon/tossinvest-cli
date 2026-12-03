# position-exit-policy-management Specification

## Purpose
TBD - created by archiving change a044-manage-position-exit-policies. Update Purpose after archive.

## Requirements

### Requirement: 종목별 정책 변경은 preview와 CAS 승인을 사용한다
시스템은 account·market·symbol·generation 범위의 정책 변경을 preview한 뒤 일치하는 version과 운영자 승인으로만 적용해야 한다 (SHALL).

#### Scenario: 정상 override
- **WHEN** 운영자가 current version을 가진 preview를 승인한다
- **THEN** 새 policy snapshot과 before/after/actor/server-defined reason audit가 한 transaction에 기록된다

#### Scenario: stale version
- **WHEN** 다른 write 뒤 오래된 version을 담은 opaque console preview token 또는 API `If-Match`로 적용한다
- **THEN** 412 version mismatch를 반환하고 정책과 audit effective state를 바꾸지 않는다

### Requirement: release와 re-adopt는 lifecycle을 분리한다
release는 active 보호·미체결 청산과 충돌하지 않을 때만 허용해야 하며 (SHALL), re-adopt는 새 generation과 새 관측 t0를 만들어야 한다 (MUST).

#### Scenario: 안전한 release
- **WHEN** 미체결 exit가 없고 운영자가 현재 version으로 release를 승인한다
- **THEN** 현재 lifecycle을 닫고 이후 자동 exit 관리를 중지한다

#### Scenario: re-adopt
- **WHEN** release된 외부 보유를 다시 편입한다
- **THEN** 과거 high-water/rung을 재사용하지 않고 새 generation으로 시작한다

### Requirement: 판정 격리 해제는 lifecycle을 바꾸지 않는다

시스템은 exit snapshot 격리의 해제를 운영자 승인으로만 수행해야 하며 (SHALL), 그 해제는 adoption generation·진입가·초기 손절·high-water·rung을 바꿔서는 안 된다 (MUST NOT).
해제는 운영자에게 제시된 바로 그 quarantine version에 대한 compare-and-swap이어야 하고 (SHALL), version이 어긋나면 아무것도 쓰지 않고 거부해야 한다 (SHALL). 해제 기록에는 주체·사유·증거가 남아야 하며 (SHALL), 그 증거 문자열은 서버가 조립해야 한다 (SHALL — 운영자에게 확인 문구를 타이핑시켜서는 안 된다(SHALL NOT)).

해제는 판정을 **다시 시도하게 할 뿐** 판정을 느슨하게 해서는 안 된다 (MUST NOT). 해제 뒤 다음 관측에서 같은 격리 조건이 다시 성립하면 시스템은 그 포지션을 다시 격리해야 한다 (SHALL). 사람이 아닌 어떤 경로도 격리를 자동으로 해제해서는 안 된다 (MUST NOT).

#### Scenario: 정상 해제
- **WHEN** 운영자가 격리된 포지션의 현재 quarantine version을 담은 preview를 3초 지연 뒤 확인과 함께 승인한다
- **THEN** 해당 격리 행만 released 표시되고, 주체·사유·서버가 조립한 증거가 함께 기록되며, 저장된 exit snapshot과 adoption generation은 그대로다

#### Scenario: 다음 관측에서 판정 재개
- **WHEN** 격리가 해제된 포지션이 다음 exit 관측 주기에 들어온다
- **THEN** 그 포지션은 판정 대상 집합에 돌아오고 저장된 기준선으로 손절 평가가 재개된다

#### Scenario: 원인이 남아 있는 해제
- **WHEN** 해제된 포지션의 다음 판정이 여전히 하나의 검증된 후보를 고를 수 없다
- **THEN** 새 quarantine version으로 다시 격리되고 판정은 다시 거부된다

#### Scenario: stale quarantine version
- **WHEN** 운영자가 본 뒤 다른 write가 있었고 오래된 quarantine version으로 해제를 적용한다
- **THEN** 거부하고 격리 상태와 저장된 snapshot을 바꾸지 않는다

#### Scenario: 확인 없는 적용
- **WHEN** 위험 확인 없이 또는 3초 지연 전에 해제를 적용한다
- **THEN** 거부하고 아무것도 변경하지 않으며 승인 권한을 소비하지 않는다

#### Scenario: 격리가 없는 포지션
- **WHEN** 활성 격리가 없는 포지션에 해제를 요청한다
- **THEN** 거부하고 아무것도 쓰지 않는다

#### Scenario: 기준선 보존
- **WHEN** 격리 해제가 적용된다
- **THEN** exit state의 진입가·초기 손절·high-water·활성 rung과 adoption generation이 해제 전과 동일하다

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
