## MODIFIED Requirements

### Requirement: 두 계층 기억
파일 기반 episodic memory를 primary 정본으로 사용해야 한다(SHALL). 의미 검색 보조 계층은 advisory 이며 SDD 도구 · 게이트가 그 존재를 요구해서는 안 된다(SHALL NOT). 기억은 검증 전 자동으로 canonical 승격되어서는 안 되며(SHALL NOT), 시크릿·개인정보·검증되지 않은 실거래 수익 결론을 저장해서는 안 된다(SHALL NOT).

#### Scenario: 검증되지 않은 작업 학습 저장
- **WHEN** 완료 전 학습을 retain하면
- **THEN** episodic 상태로만 기록되고 canonical 승격은 별도 검증 근거를 요구한다

#### Scenario: 동시 retain과 canonical ID 재사용
- **WHEN** 여러 에이전트가 동시에 memory를 retain하거나 기존 canonical ID를 episodic으로 다시 retain한다
- **THEN** ledger transaction은 직렬화되고 canonical ID의 교체·강등은 거절된다

#### Scenario: 의미 검색 보조 계층이 없는 기계
- **WHEN** GBrain 이 설치되어 있지 않거나 실행되지 않는 기계에서 `make sdd-sync` · `make sdd-doctor` · `make sdd-check` · 완료 게이트 ⑥ 을 실행하면
- **THEN** 어느 것도 GBrain 을 호출하거나 요구하지 않고 그 부재로 실패 · 경고하지 않는다
- **AND** CodeGraph hard-evidence 색인이 stale 이면 지금처럼 실패한다

## REMOVED Requirements

### Requirement: 프로젝트 GBrain 단일 프로세스 소유권
**Reason**: TossOS 는 GBrain 을 제거한다(사용자 결정 2026-12-02). 프로젝트 GBrain 프로세스가 없으므로 소유권 요구가 대상이 없다.
**Migration**: 없음. `tools/sdd/gbrain_project.py` 는 삭제된다.

### Requirement: GBrain contention의 advisory 격리
**Reason**: GBrain 단계가 `make sdd-sync` 에서 빠지므로 contention 자체가 없다.
**Migration**: 없음.

### Requirement: GBrain 중복 복구의 소유자 보존
**Reason**: 복구할 GBrain 프로세스가 없다.
**Migration**: 없음.
