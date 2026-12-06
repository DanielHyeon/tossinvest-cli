## ADDED Requirements

### Requirement: 커밋은 건드린 OpenSpec change 를 strict 로 검증한다

pre-commit 훅은 스테이징된 경로가 건드린 `openspec/changes/<id>/`(archive 제외) 마다 스테이징된 바이트로
`openspec validate <id> --strict` 를 실행해야 하며(SHALL), 하나라도 실패하거나 경고가 있으면 커밋을 실패시키고
출력을 자르지 않고 보여야 한다(SHALL). 건드린 change 가 없으면 openspec 을 실행하지 않아야 하고(SHALL),
건드린 change 가 있는데 openspec CLI 가 없으면 커밋을 실패시켜야 한다(SHALL). 기존 기억 검사의 실패는 계속 커밋을 실패시켜야 한다(SHALL).

#### Scenario: 경고가 있는 change 를 스테이징
- **WHEN** 500자를 넘는 요구사항이 있는 change 를 스테이징하고 커밋하면
- **THEN** 커밋이 실패하고 openspec 의 경고 문구 전문이 출력된다

#### Scenario: 작업 트리만 고친 경우
- **WHEN** 스테이징된 change 에는 경고가 있고 작업 트리에서만 고쳤으면
- **THEN** 커밋이 실패한다

#### Scenario: change 를 건드리지 않는 커밋
- **WHEN** `openspec/changes/` 밖의 파일만 커밋하면
- **THEN** openspec 은 실행되지 않고 다른 change 의 경고와 무관하게 커밋된다

#### Scenario: openspec CLI 가 없음
- **WHEN** PATH 에 openspec 이 없는데 change 를 스테이징하고 커밋하면
- **THEN** 커밋이 실패하고 설치 안내가 출력된다
