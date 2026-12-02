## ADDED Requirements

### Requirement: 최적화 화면은 공통 정책의 세 값과 불일치를 보여 준다

최적화 화면의 공통 정책 카드는 콘솔 선택(최적화 이력 desired), 다음 기동 값(config), 실행 중 엔진 값을 함께 보여 주어야 한다(SHALL). 읽지 못한 값은 사유와 함께 「알 수 없음」으로 표시하고 빈칸이나 영값으로 그려서는 안 된다(SHALL NOT). config 와 실행 중 엔진 값이 다르면 엔진 재기동 뒤 적용되며 엔진 정지 동안 손절이 없다는 안내를, 콘솔 선택과 config 가 다르면 config 에 반영되지 않았다는 안내를 표시해야 한다(SHALL). 콘솔은 엔진을 재기동하지 않는다.

#### Scenario: 적용 직후
- **WHEN** 운영자가 HYBRID_50 을 적용해 config 가 HYBRID_50 이 되었고 실행 중 엔진은 기동 때 RATCHET 을 읽었다
- **THEN** 카드는 세 값(HYBRID_50 · HYBRID_50 · RATCHET)과 재기동 안내를 표시한다

#### Scenario: 엔진 값을 읽지 못한다
- **WHEN** 엔진 조회 seam 이 미배선이거나 오류다
- **THEN** 실행 중 엔진 값은 「알 수 없음」과 사유로 표시되고 나머지 두 값은 그대로 표시된다

### Requirement: config 반영 실패는 사람이 다시 쓴다

최적화 적용 뒤 config 저장이 실패하면 결과 안내가 그 실패와 엔진에 닿지 않았음을 말해야 한다(SHALL). 화면은 콘솔 선택을 config 에 다시 쓰는 사람 조작을 세션과 CSRF 를 통과한 POST 로 제공해야 하며(SHALL), 그 조작은 서버가 이력 저장소에서 읽은 값만 쓰고 요청이 보낸 값을 쓰지 않으며(SHALL NOT), 값이 이미 같으면 저장하지 않는다. 기동·배포·화면 열람이 이 저장을 자동으로 수행해서는 안 된다(SHALL NOT).

#### Scenario: config 쓰기 실패 뒤 다시 쓰기
- **WHEN** 적용은 성공했지만 config 저장이 실패했고 운영자가 다시 쓰기를 누른다
- **THEN** config 가 콘솔 선택 값으로 한 번 저장되고 audit 가 남으며 불일치 안내가 사라진다

#### Scenario: CSRF 없는 다시 쓰기
- **WHEN** 세션은 있지만 CSRF 가 없는 다시 쓰기 요청이 도착한다
- **THEN** 403 을 반환하고 config 와 audit 는 바뀌지 않는다
