## ADDED Requirements

### Requirement: D2 평가기는 compare 원장의 동일 입력 행만 더한다
`prereg_eval.py --d2` 는 legacy 원장·state 에 더해 compare 원장의 J2 판단 중 `state_rev` 가 `a128-s3` 인 행과 그 행이 가리키는 state 만 읽어야 한다(SHALL). `state_rev` 가 다르거나 없는 compare 행과 그 state 는 D2 입력에 들어가서는 안 된다(MUST NOT). `--window`, `--calibrate-x` 는 legacy 원장만 읽어야 한다(SHALL).

#### Scenario: compare 에 두 입력 프로필 행이 있다
- **WHEN** 같은 스냅숏에 `a128-s3` 행과 `initial-fields-v1` 행이 있다
- **THEN** `a128-s3` 행 하나만 D2 입력이 되고 `initial-fields-v1` 행의 state 는 읽지 않는다

#### Scenario: 사전등록 팔을 평가한다
- **WHEN** `--window` 또는 `--calibrate-x` 를 실행한다
- **THEN** compare 경로가 없어도 실행되고 출력은 편집 전과 바이트가 같다

### Requirement: D2 입력 출처 이상은 조용히 대체되지 않는다
`--d2` 는 compare 원장이나 state 폴더가 없거나, D2 창 안 compare J2 행에 알려진 판본(`a128-s3`·`initial-fields-v1`) 밖 `state_rev`(없음 포함)가 있거나, `a128-s3` J2 행이 0 이거나, D2 창 안의 같은 (market, UTC 세션 날짜) 가 두 출처에 모두 있으면 경로 또는 값을 밝혀 종료해야 한다(SHALL). 창 밖 행은 판본·겹침 때문에 종료시켜서는 안 된다(MUST NOT). 정상 실행은 출처별 행·날짜 수를 출력해야 한다(SHALL).

#### Scenario: compare 입력이 없다
- **WHEN** compare 원장 또는 state 폴더가 없다
- **THEN** 평가기는 없는 경로를 밝혀 비정상 종료하고 legacy 만으로 집계하지 않는다

#### Scenario: 같은 세션이 두 출처에 있다
- **WHEN** D2 창 안의 같은 (market, UTC 세션 날짜) 가 legacy 와 compare 양쪽에 있다
- **THEN** 평가기는 겹친 시장·날짜를 밝혀 비정상 종료한다

#### Scenario: compare 에 해당 입력 행이 없다
- **WHEN** compare 원장에 `a128-s3` J2 행이 하나도 없다
- **THEN** 평가기는 원장 경로를 밝혀 비정상 종료한다

#### Scenario: compare 에 알 수 없는 입력 판본이 있다
- **WHEN** D2 창 안 compare J2 행 중 `state_rev` 가 `a128-s3`·`initial-fields-v1` 이 아니거나 없는 행이 하나라도 있다(`a128-s3` 행이 남아 있어도)
- **THEN** 평가기는 낯선 값과 원장 경로를 밝혀 비정상 종료한다

#### Scenario: 창 끝 뒤 행은 판정을 멈추지 않는다
- **WHEN** 알 수 없는 `state_rev` 행이나 두 출처의 같은 (market, UTC 세션 날짜) 가 D2 창 끝 뒤에만 있다
- **THEN** 평가기는 종료하지 않고 D2 집계를 출력한다

#### Scenario: 정상 실행
- **WHEN** 두 출처가 모두 유효하다
- **THEN** 출력에 legacy 와 compare 각각의 행 수와 시장-날짜 수가 나온다
