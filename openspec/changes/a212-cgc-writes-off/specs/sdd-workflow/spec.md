## MODIFIED Requirements

### Requirement: Full SDD 단계의 완전한 실행
비자명 변경은 다음 Full SDD 순서를 준수해야 한다(MUST): 기억 회고, Story와 승인된 OpenSpec 계약, CodeGraph hard evidence,
CodeGraphContext 보조 문맥, evidence reconciliation, 기존 함수 의존 시 Function Logic
Map·Branch Test Map, Pre-Edit Gate, RED→GREEN→REFACTOR→VERIFY, review/security/QA,
archive와 PM sync, 검증된 memory 승격 순서로 수행해야 한다(MUST). TossOS
`docs/WORKFLOW.md`는 각 단계의 입력·산출물·차단 조건을 명시해야 한다(MUST).

CodeGraphContext 보조 문맥은 **선택** 단계다: 쓸 수 있으면 쓰고, 쓸 수 없으면 change 마다 `not-applicable` 사유 한 줄로
갈음해야 한다(MUST) — 침묵한 생략은 금지다. 이 선택성은 「Full SDD 권위 계층」의 순서에도 같이 적용된다.
TossOS 도구(에이전트 저장 훅 · post-commit 이 예약하는 색인 갱신, `make sdd-sync`)는 환경변수
`TOSSOS_CGC_ENABLED=1` 일 때만 `codegraphcontext` 명령을 실행해야 하며(MUST), 그 밖의 값이나 미설정이면 실행해서는
안 된다(MUST NOT). 그때 `make sdd-sync` 는 CodeGraphContext 단계를 건너뛴다는 한 줄을 출력하고, 그 건너뜀을 실패로도
신선한 갱신으로도 기록해서는 안 된다(MUST NOT).

#### Scenario: evidence reconciliation 없이 편집 시도
- **WHEN** CodeGraph와 CodeGraphContext 결과가 다르지만 현재 HEAD 확인과 조정 기록 없이 구현을 시작하면
- **THEN** Pre-Edit Gate는 편집을 차단한다

#### Scenario: archive 이전 완료 선언
- **WHEN** gate만 통과하고 Story sync와 OpenSpec archive를 수행하지 않은 change를 완료로 보고하면
- **THEN** Full SDD 완료 조건 미충족으로 간주한다

#### Scenario: CodeGraphContext 를 쓸 수 없는 change
- **WHEN** CodeGraphContext 를 쓸 수 없는 상태에서 change 가 4·5단계에 이르면
- **THEN** 그 change 는 CodeGraphContext 몫으로 `not-applicable` 사유 한 줄을 남기고, CodeGraph 와 현재 HEAD 대조는 그대로 한다

#### Scenario: 플래그 없이 도는 색인 갱신
- **WHEN** `TOSSOS_CGC_ENABLED` 가 `1` 이 아닌 환경에서 저장 훅 · post-commit 의 색인 갱신이나 `make sdd-sync` 가 돌면
- **THEN** `codegraphcontext` 명령은 하나도 실행되지 않고, `make sdd-sync` 는 CodeGraphContext 때문에 incomplete 로 끝나지 않으며 CodeGraphContext 신선도를 기록하지 않는다

#### Scenario: 플래그를 켠 색인 갱신
- **WHEN** `TOSSOS_CGC_ENABLED=1` 인 환경에서 같은 갱신이 돌면
- **THEN** 이전과 같이 `codegraphcontext` 를 부르고(`make sdd-sync` 는 stats 뒤 index 또는 update), 그 실패는 incomplete 로 보고된다
