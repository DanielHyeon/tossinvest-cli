## ADDED Requirements

### Requirement: sdd-test 는 추적되는 Python 시험 폴더를 손 목록 없이 전부 돈다

`make sdd-test` 는 `openspec/` 밖에서 git 이 추적하는 `test_*.py` 가 있는 모든 폴더의 unittest 를 실행해야 하며(SHALL),
폴더를 손으로 나열하지 않아야 한다(SHALL). 한 폴더가 실패하면 나머지 폴더를 다 돈 뒤 실패해야 하고(SHALL),
실행한 폴더가 0 이거나 시험이 0 개인 폴더가 있으면 실패해야 한다(SHALL).

#### Scenario: 목록에 없던 도구 폴더의 시험이 실패
- **WHEN** `tools/` 아래 새 폴더에 추적되는 실패 시험이 있으면
- **THEN** `make sdd-test` 가 실패하고 그 폴더 이름을 보인다

#### Scenario: 한 폴더 실패
- **WHEN** 두 폴더 중 하나만 실패하면
- **THEN** 두 폴더가 모두 실행되고 rc 는 실패다

#### Scenario: 증거 하네스 시험
- **WHEN** `openspec/` 아래에만 `test_*.py` 가 있으면
- **THEN** 그 시험은 실행되지 않는다

#### Scenario: 시험을 하나도 못 찾음
- **WHEN** 추적되는 `test_*.py` 가 없으면
- **THEN** 「검사 0」 과 함께 실패한다
