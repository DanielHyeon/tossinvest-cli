## ADDED Requirements

### Requirement: 최적화 화면의 정책 적용은 같은 트랜잭션에서 config 에 저장된다

운영자가 최적화 화면에서 공통 익절·보호 정책을 적용하면, 시스템은 만료·확인·버전 검사를 모두 통과하고 최적화 이력에 쓴 뒤 그 이력을 확정하기 직전에 결과 공통 정책 값을 config 의 `engine.exit_policy.common_policy` 에 기존 설정 seam(잠금·원자 교체·audit)으로 정확히 한 번 저장해야 한다(SHALL). 그 저장이 실패하면 적용 전체가 실패해야 하며 최적화 이력은 바뀌지 않아야 한다(SHALL). 이미 적용된 요청의 재전송, 만료되었거나 확인되지 않았거나 버전이 어긋난 요청은 config 와 audit 를 바꾸어서는 안 된다(SHALL NOT). 효과는 다음 엔진 기동부터 신규 관리 포지션이다. config seam 이 배선되지 않은 조립(생산에서는 기본 경로 해석 실패 때뿐)에서는 적용 결과가 엔진에 닿지 않았음을 안내해야 한다(SHALL).

#### Scenario: 적용이 config 에 닿는다
- **WHEN** 인증된 운영자가 HYBRID_50 preview 를 확인하고 적용한다
- **THEN** config 의 공통 정책이 HYBRID_50 으로 한 번 저장되고 변경 전후 값이 audit 에 남으며, 다음 엔진 기동의 공통 정책이 HYBRID_50 이다

#### Scenario: 확인되지 않았거나 만료된 적용
- **WHEN** 확인 체크가 없거나 capability 가 만료된 적용 요청이 도착한다
- **THEN** config 와 audit 는 바뀌지 않는다

#### Scenario: 이미 적용된 요청의 재전송
- **WHEN** HYBRID_50 적용이 성공한 뒤 운영자가 되돌리기를 적용했고, 그 뒤 처음 HYBRID_50 적용 요청이 다시 전송된다
- **THEN** config 는 되돌린 값 그대로이고 audit 에 새 줄이 생기지 않는다

#### Scenario: config 저장 실패
- **WHEN** 적용의 config 저장이 실패한다
- **THEN** 적용은 실패로 안내되고 최적화 이력의 버전은 바뀌지 않는다

#### Scenario: 되돌리기 적용
- **WHEN** 운영자가 공통 정책이 없던 버전으로 되돌리기를 적용한다
- **THEN** config 의 공통 정책이 빈 값으로 한 번 저장되고 다음 기동부터 기존 RATCHET 동작이다

### Requirement: 최적화 화면의 현재 공통 정책은 config 값이다

최적화 화면의 정책 선택 표시와 설정 요약은 같은 한 함수로 config 의 공통 정책 값(앞뒤 공백 제거)을 현재 선택으로 보여 주어야 한다(SHALL). 최적화 이력의 desired 값을 config 보다 앞세워 현재 선택으로 보여서는 안 된다(SHALL NOT). 적용 버튼을 막는 기준은 최적화 이력의 desired 값이며 현재 선택 표시와 분리되어야 한다(SHALL) — 그래서 이력과 config 가 다를 때 config 값의 정책을 적용해 둘을 맞출 수 있다.

#### Scenario: 이력과 config 가 다르다
- **WHEN** 최적화 이력의 desired 는 BALANCED 이고 config 는 HYBRID_50 이다
- **THEN** 정책 타일과 설정 요약은 HYBRID_50 을 현재 선택으로 표시하고, HYBRID_50 적용 버튼은 누를 수 있으며 BALANCED 적용 버튼은 막혀 있고 그 이유(이미 콘솔 선택)와 BALANCED 를 엔진에 넣는 경로(먼저 HYBRID_50 을 적용해 맞춘 뒤 BALANCED 적용)를 표시한다
