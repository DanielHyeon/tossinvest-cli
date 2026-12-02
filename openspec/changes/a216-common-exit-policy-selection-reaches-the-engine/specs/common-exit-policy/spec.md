## ADDED Requirements

### Requirement: 최적화 화면의 정책 적용은 config 에 저장된다

운영자가 최적화 화면에서 공통 익절·보호 정책을 적용해 그 선택 값이 바뀌면, 시스템은 확인·capability·버전 검사를 통과한 적용이 성공한 뒤에만 그 값을 config 의 `engine.exit_policy.common_policy` 에 기존 설정 seam(잠금·원자 교체·audit)으로 정확히 한 번 저장해야 한다(SHALL). 최적화 이력 저장소에만 기록하고 config 에 닿지 않는 적용은 허용되지 않는다(SHALL NOT — 엔진은 config 만 읽는다). config 가 이미 같은 값이면 다시 저장하지 않는다(SHALL NOT). 효과는 다음 엔진 기동부터 신규 관리 포지션이다.

#### Scenario: 적용이 config 에 닿는다
- **WHEN** 인증된 운영자가 HYBRID_50 preview 를 확인하고 적용한다
- **THEN** config 의 공통 정책이 HYBRID_50 으로 한 번 저장되고 변경 전후 값이 audit 에 남으며, 다음 엔진 기동의 공통 정책이 HYBRID_50 이다

#### Scenario: 확인되지 않은 적용
- **WHEN** 확인 체크가 없거나 capability 가 만료된 적용 요청이 도착한다
- **THEN** config 와 audit 는 바뀌지 않는다

#### Scenario: 되돌리기 적용
- **WHEN** 운영자가 공통 정책이 없던 버전으로 되돌리기를 적용한다
- **THEN** config 의 공통 정책이 빈 값으로 한 번 저장되고 다음 기동부터 기존 RATCHET 동작이다

### Requirement: 최적화 화면의 현재 공통 정책은 config 값이다

최적화 화면의 정책 선택 표시와 설정 요약은 같은 한 함수로 config 의 공통 정책 값을 현재 선택으로 보여 주어야 한다(SHALL). 최적화 이력 저장소의 desired 값을 config 보다 앞세워 현재 선택으로 보여서는 안 된다(SHALL NOT — 엔진이 다음 기동에 읽는 값과 화면이 달라진다).

#### Scenario: 이력과 config 가 다르다
- **WHEN** 이력 저장소의 desired 는 BALANCED 이고 config 는 HYBRID_50 이다
- **THEN** 정책 타일과 설정 요약은 HYBRID_50 을 현재 선택으로 표시한다
