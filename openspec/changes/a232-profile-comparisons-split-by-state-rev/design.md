# Design — a232

## D1. 묶음 열쇠 = current 행의 state_rev

짝(current ↔ initial)은 지금 열쇠 그대로 맞추고, 짝이 된 뒤 current 행의 `state_rev`(없으면 빈 값)로 묶어 집계를 따로 함.
열쇠에 넣으면 initial 행(`initial-fields-v1`)과 갈라져 짝이 안 되므로 넣지 않음. G5 · P3 같은 규칙.

## D2. 판본 하나면 출력 불변

묶음이 하나면 지금 출력 그대로(머리 · 줄 · 숫자 형식 동일). 둘 이상이면 판본 이름을 단 블록을 판본 이름 순으로 냄.
이유: 기존 원장(전부 a128-s3)에 대한 보고 · 골든 · 소비자를 바꾸지 않음. 판본이 섞이는 것은 재빌드 뒤뿐임.

## D3. legacy 판본 가드

`prereg_eval.py` legacy 경로에 알려진 판본 집합 `{None, "a128-s2", "a128-s3"}` 을 상수로 두고(값은 proposal 실측), 밖의 J2 행이
하나라도 있으면 경로 · 값(repr) · 행 수를 밝혀 종료. compare 경로(a181 `D2_COMPARE_KNOWN_REVS`)는 바꾸지 않음.
`seen` census 와 같은 한 번 읽기 안에서 함(원장을 두 번 읽지 않음 — a181 관례).

## Risks

- `prereg_eval.py` 는 D2 판정 도구 — 편집 전후 실 원장 `--window in-sample` · `--calibrate-x` · `--d2` stdout sha 동일이 완료 조건.
  `--d2` 집계 수치 · 판정 칸은 문서에 옮기지 않음(사전등록 §8).
- G5 출력 형식이 프로브 보고서 골든(`testdata/`)에 걸려 있으면 단일 판본 불변으로 지켜짐을 시험이 보임.
