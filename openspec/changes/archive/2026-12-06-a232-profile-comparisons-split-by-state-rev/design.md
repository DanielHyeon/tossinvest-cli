# Design — a232

## D1. 묶음 열쇠 = (current 행 state_rev, initial 행 state_rev) 짝

짝(current ↔ initial)은 지금 열쇠 그대로 맞추고, 짝이 된 뒤 두 행의 `state_rev`(없으면 빈 값) 짝으로 묶어 집계를 따로 함.
열쇠에 넣으면 두 쪽 값이 달라(`a128-s3` ↔ `initial-fields-v1`) 짝이 안 되므로 넣지 않음. G5 · P3 같은 규칙.
initial 쪽도 묶음 열쇠에 넣는 이유(적대 리뷰 1차 F1): current 가 모두 같아도 initial 입력 모양(`initial-fields-v1` · `v2`)이 바뀌면 모집단이 다름.
출력 이름: Go 블록 머리 `## current state_rev "<c>", initial state_rev "<i>"`(`%q`), Python `by_state_rev` 열쇠 `"<c>|<i>"`
(JSON 열쇠라 문자열, 정렬은 (c, i) 튜플로 한 뒤 이음 — 표시 순서일 뿐 판정 의미 없음).

## D2. 판본 하나면 출력 불변

묶음(판본 짝)이 하나 이하면 지금 출력 그대로(머리 · 줄 · 숫자 형식 동일 — 짝 0 도 포함). 둘 이상이면 판본 짝 이름을 단 블록을 (current, initial) 이름 순으로 냄.
이유: 기존 원장(전부 a128-s3)에 대한 보고 · 골든 · 소비자를 바꾸지 않음. 판본이 섞이는 것은 재빌드 뒤뿐임.

## D3. legacy 판본 가드

`prereg_eval.py` legacy 경로에 알려진 판본 집합 `{None, "a128-s2", "a128-s3"}` 을 상수로 두고(값은 proposal 실측), 밖의 J2 행이
하나라도 있으면 경로 · 값(repr) · 행 수를 밝혀 종료. compare 경로(a181 `D2_COMPARE_KNOWN_REVS`)는 바꾸지 않음.
`seen` census 와 같은 한 번 읽기 안에서 함(원장을 두 번 읽지 않음 — a181 관례).

## Risks

- (적대 리뷰 1차 F2, 수용) 단일 형식은 바이트 불변 규칙 때문에 판본 이름을 달지 않음. 형식을 고르는 행 집합이 Go(짝이 된 묶음 전부)와
  Python(`in_window` 를 지난 짝만)에서 다름 — 어느 쪽이든 섞어 합치는 일은 없음.
- (F3, 수용) 나눈 출력에서도 프로필별 행 계수 · unpaired · duplicate · invalid · 관측 실패 줄은 판본을 합쳐 셈 — 짝 통계가 아니므로 spec 범위 밖.
- (N2, 수용) Python 은 거짓으로 평가되는 비문자열 `state_rev` 를 `""` 로 합침 — 생산자는 문자열만 씀.
- (N3, 수용) 블록 순서는 문자열 정렬 — 표시 순서일 뿐임.
- (gstack #1, 수용) legacy 가드는 창이 아니라 원장 전체 J2 를 봄(D3) — legacy 원장은 2026-10-31 뒤 쓰기가 없고 프로브는 `--input-profile current`
  일 때만 거기 씀(live KR 유닛은 compare). 그런 행이 생기면 세 명령이 모두 멈추지만 틀린 수치 없이 경로 · 값을 밝히는 fail-closed 임.
  compare 가드(a181)만 창으로 한정한 이유: compare 원장은 재빌드 뒤에도 계속 쓰이고 legacy 원장은 얼어 있음.
- `prereg_eval.py` 는 D2 판정 도구 — 편집 전후 실 원장 `--window in-sample` · `--calibrate-x` · `--d2` stdout sha 동일이 완료 조건.
  `--d2` 집계 수치 · 판정 칸은 문서에 옮기지 않음(사전등록 §8).
- G5 출력 형식이 프로브 보고서 골든(`testdata/`)에 걸려 있으면 단일 판본 불변으로 지켜짐을 시험이 보임.
