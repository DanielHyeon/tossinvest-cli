# a181 설계

## 결정

| 결정 | 이유 | 고르지 않은 안 |
|---|---|---|
| legacy 와 compare 를 둘 다 읽음 | compare 는 11-02 부터라 compare 만 읽으면 10-23~10-30 이 빠진다 | compare 로 교체: 창 앞부분 손실 |
| legacy 는 `state_rev` 를 거르지 않음 | 편집 전 D2 결과(10-30 이전 날짜 줄)를 그대로 유지한다 | legacy 도 a128-s3 만: 과거 결과가 바뀔 수 있다 |
| compare state 는 a128-s3 J2 행의 digest 만 읽음 | `build_bars`·`d2_index` 는 넘겨받은 state 전부를 쓰므로 폴더째 읽으면 initial-fields-v1 state 가 봉·지수에 섞인다 | 폴더 전체 적재 |
| 없음·겹침·a128-s3 0행·알 수 없는 `state_rev` 는 `sys.exit` | 조용한 대체가 고치려는 결함 자체다. 0행 가드는 처음부터 a128-s3 행이 없는 원장을 막는다. 프로브가 판본 이름을 바꾸면 옛 a128-s3 행이 남아 0행 가드는 못 잡으므로, compare J2 의 `state_rev` 가 알려진 집합 `{a128-s3, initial-fields-v1}` 밖(없음 포함 — 실측 2026-12-06 없는 행 0)이면 값을 밝혀 멈추는 집합 가드를 따로 둔다(적대 리뷰 M1). 집합 가드와 겹침 가드는 D2 창 안(UTC 세션 날짜 2026-10-23~12-24) 행만 본다 — 프로브는 창 끝 뒤에도 덧붙이므로 창 밖 행이 사전등록된 「창 끝 뒤 한 번 판정」을 멈추면 안 된다(gstack G1) | 경고만 출력 |
| 겹침 판정 단위 = (market, UTC 세션 날짜) | D2 의 날짜 표본 단위이고 한 날짜가 두 출처에서 오면 목록이 섞인다 | 행 단위 중복 제거: 어느 쪽이 맞는지 임의로 고르게 된다 |
| `load_ledger(state_rev=…)` 는 남긴 J2 행의 라벨만 돌려줌 | review N1 — D2 집계는 라벨을 안 쓰지만(2.1 AST: `evaluate_d2`·`d2_trades` 에 `labels` 없음) compare 라벨의 절반은 initial-fields-v1 판단 것이라 나중 소비자가 섞을 수 있다 | 라벨 그대로 반환: 판단과 라벨의 판본이 어긋난다 |
| `load_ledger(state_rev=None)`, `load_states(only=None)` | 기본값이 기존 동작이라 다른 호출자와 `--window` 출력이 그대로다 | 별도 로더 복제 |

## 위험

- compare 의 a128-s3 입력이 legacy 와 같다는 근거는 a179 스펙(`state_rev` 유지)과 구조 대조다. 11-02 이후 두 원장이 함께 쓰인 적이 없어 값 대조는 불가능하다.
- `session_date` 는 UTC 날짜다. 겹침 판정도 같은 정의를 쓴다.
- compare `states/` 에는 판단 행이 가리키지 않는 state 149개(2026-11-26 KR HTTP 400 gap 무렵)가 있다. digest 거름 때문에 legacy 관례(폴더째)와 달리 D2 에서 빠지지만, 실 `--d2` 본문 비교로 영향이 없음을 적대 리뷰(2026-12-06)가 확인했다.
- compare `a128-s3` KR 10:00 회차 종목 수가 2026-11-13 부터 30 → 45(a128 `review.md` 49행·88~90행, `--pool 45`). 사전등록 2절
  「… J2 판단을 받은 종목 전부」대로라 코드는 규칙대로 읽지만 D2 KR 칸의 날짜당 모집단 크기가 창 중간에 바뀐다 — 판정 해석에서 알아야 한다(부록 A 데이터 경로 사실, gstack G3).
- 겹침 가드는 판단 행의 날짜만 본다. legacy state 폴더는 통째로 합쳐지므로(`{**states, **cstates}`) 판단 행이 가리키지 않는 legacy 고아 state 가
  창 안 compare 날짜에 있으면 `d2_index` 가 그것을 고를 수 있다. 실측(2026-12-06 읽기 전용 재측정: legacy state 23550개, 최대 `observed_at` 2026-10-30T18:50:00Z, 판단 행이 안 가리키는 state 0)으로 현재 영향 없음(gstack n6).
