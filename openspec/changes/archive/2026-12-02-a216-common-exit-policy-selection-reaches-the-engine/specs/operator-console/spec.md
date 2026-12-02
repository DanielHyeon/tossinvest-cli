## MODIFIED Requirements

### Requirement: 정책 변경은 세션과 CSRF를 통과한 사람의 POST다
최적화 정책 저장 route는 기존 `session0(mutating(...))` 체인을 사용하고 GET, 무세션, 잘못된 CSRF 요청을 거부해야 한다 (SHALL).

#### Scenario: 정상 저장
- **WHEN** 유효 세션과 CSRF를 가진 운영자가 등록 policy ID의 preview를 확인하고 적용을 POST한다
- **THEN** 적용이 새로 이루어질 때(이미 적용된 요청의 재전송 제외) config seam을 정확히 한 번 호출하고 `/optimization`으로 결과 안내와 함께 redirect한다. preview POST는 config seam을 호출하지 않는다

#### Scenario: CSRF 누락
- **WHEN** 세션은 있지만 CSRF가 없는 정책 저장 요청이 도착한다
- **THEN** 403을 반환하고 config, audit, broker state를 변경하지 않는다

## ADDED Requirements

### Requirement: 공통 정책 카드는 콘솔 선택·다음 기동 값·실행 중 엔진 값을 구분한다

최적화 화면의 공통 정책 필드는 콘솔 선택(최적화 이력 desired), 다음 기동 값(config), 실행 중 엔진 값(effective)을 별도 label 로 표시해야 한다(SHALL). 실행 중 엔진 값은 엔진의 읽기 전용 조회로 얻어야 하며, 엔진이 꺼져 있거나 조회가 실패하거나 엔진이 그 값을 알려 주지 않으면(옛 엔진) 사유와 함께 「알 수 없음」으로 표시하고 빈칸·영값·대체값으로 그려서는 안 된다(SHALL NOT). 비교에 낀 두 값을 모두 알 때에만, 다음 기동 값과 엔진 값이 다르면 다음 엔진 기동(자동 재시작·배포 포함)부터 적용되며 엔진 정지 동안 손절이 없다는 안내를, 콘솔 선택과 다음 기동 값이 다르면 그 불일치와 맞추는 경로(먼저 다음 기동 값을 적용한 뒤 원하는 정책을 적용)를 안내해야 한다(SHALL). config 의 값이 등록되지 않은 정책이면 그 값을 선택처럼 그리지 않고 거부됨과 사유를 표시한다(SHALL). 콘솔은 엔진을 재기동하지 않는다.

#### Scenario: 적용 직후
- **WHEN** 운영자가 HYBRID_50 을 적용해 config 가 HYBRID_50 이 되었고 실행 중 엔진은 기동 때 빈 값(RATCHET)을 읽었다
- **THEN** 필드는 HYBRID_50 · HYBRID_50 · 기존 RATCHET 과 다음 기동 안내를 표시한다

#### Scenario: 옛 엔진
- **WHEN** 엔진 조회 응답에 공통 정책 정보가 없다
- **THEN** 실행 중 엔진 값은 「알 수 없음」과 사유로 표시되고 다음 기동 안내는 표시되지 않는다

### Requirement: 공통 정책 preview 는 실제로 바뀌는 before 와 편입 영향을 보여 준다

공통 정책 preview 는 최적화 이력 기준 before 와 함께 config 의 현재 값(다음 기동 값 — 실제로 바뀌는 before)을 표시해야 하고(SHALL), 그 after 정책에서 편입 floor-only 설정이 유효인지 무시되는지를 기존 판정 규칙으로 읽어 표시해야 한다(SHALL). 읽지 못한 값은 「알 수 없음」으로 표시한다. 확인 방식은 기존 확인 체크와 대기이며 확인 문구 입력을 요구해서는 안 된다(MUST NOT).

#### Scenario: 이력과 config 가 다른 상태의 preview
- **WHEN** 최적화 이력의 desired 는 비어 있고 config 는 HYBRID_50 인 상태에서 운영자가 BALANCED preview 를 연다
- **THEN** preview 는 이력 before(없음)와 함께 실제 before HYBRID_50 → after BALANCED 를 표시하고, floor-only 설정이 켜져 있으면 BALANCED 에서 무시된다고 표시한다
