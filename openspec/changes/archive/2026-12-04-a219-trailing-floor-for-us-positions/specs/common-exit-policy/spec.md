## MODIFIED Requirements

### Requirement: 활성 포지션은 정책을 스냅샷한다
시스템은 exit 관리 시작 시 선택된 policy kind와 policy ID를 포지션의 exit state에 영속하고, 공통값 변경만으로 활성 포지션을 다른 정책으로 재해석해서는 안 된다 (SHALL NOT). 정책을 바꾸지 않고 보호선만 올리는 엔진 하한(admitted floor, KR · US 추적 하한)은 이 재해석이 아니며, 열린 포지션에 적용될 수 있다 (MAY).

#### Scenario: 공통값 변경 전 열린 포지션
- **WHEN** 활성 포지션이 BALANCED snapshot을 가진 상태에서 공통값을 HYBRID_50으로 변경한다
- **THEN** 그 포지션은 BALANCED를 계속 사용하고 새로 열리는 exit state만 HYBRID_50을 사용한다

#### Scenario: legacy ladder row
- **WHEN** migration 전 LADDER row의 policy ID가 NULL이다
- **THEN** 시스템은 historical row를 rewrite하지 않고 그 row만 기존 `default_v1` BALANCED 의미로 읽는다

#### Scenario: 보호선만 올리는 하한
- **WHEN** 추적 하한이 BALANCED snapshot 을 가진 열린 KR 또는 US 포지션의 보호선을 올린다
- **THEN** 그 포지션의 policy ID 는 BALANCED 로 남는다

