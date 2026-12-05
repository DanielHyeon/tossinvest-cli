# a181 설계

## 결정

| 결정 | 이유 | 고르지 않은 안 |
|---|---|---|
| legacy 와 compare 를 둘 다 읽음 | compare 는 11-02 부터라 compare 만 읽으면 10-23~10-30 이 빠진다 | compare 로 교체: 창 앞부분 손실 |
| legacy 는 `state_rev` 를 거르지 않음 | 편집 전 D2 결과(10-30 이전 날짜 줄)를 그대로 유지한다 | legacy 도 a128-s3 만: 과거 결과가 바뀔 수 있다 |
| compare state 는 a128-s3 J2 행의 digest 만 읽음 | `build_bars`·`d2_index` 는 넘겨받은 state 전부를 쓰므로 폴더째 읽으면 initial-fields-v1 state 가 봉·지수에 섞인다 | 폴더 전체 적재 |
| 없음·겹침·a128-s3 0행은 `sys.exit` | 조용한 대체가 고치려는 결함 자체다. 0행 조건은 `state_rev` 이름이 바뀌면 같은 결함이 재발하므로 넣었다 | 경고만 출력 |
| 겹침 판정 단위 = (market, UTC 세션 날짜) | D2 의 날짜 표본 단위이고 한 날짜가 두 출처에서 오면 목록이 섞인다 | 행 단위 중복 제거: 어느 쪽이 맞는지 임의로 고르게 된다 |
| `load_ledger(state_rev=…)` 는 남긴 J2 행의 라벨만 돌려줌 | review N1 — D2 집계는 라벨을 안 쓰지만(2.1 AST: `evaluate_d2`·`d2_trades` 에 `labels` 없음) compare 라벨의 절반은 initial-fields-v1 판단 것이라 나중 소비자가 섞을 수 있다 | 라벨 그대로 반환: 판단과 라벨의 판본이 어긋난다 |
| `load_ledger(state_rev=None)`, `load_states(only=None)` | 기본값이 기존 동작이라 다른 호출자와 `--window` 출력이 그대로다 | 별도 로더 복제 |

## 위험

- compare 의 a128-s3 입력이 legacy 와 같다는 근거는 a179 스펙(`state_rev` 유지)과 구조 대조다. 11-02 이후 두 원장이 함께 쓰인 적이 없어 값 대조는 불가능하다.
- `session_date` 는 UTC 날짜다. 겹침 판정도 같은 정의를 쓴다.
