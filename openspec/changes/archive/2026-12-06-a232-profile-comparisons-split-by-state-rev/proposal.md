# Proposal — a232 입력 프로필 비교 · legacy 원장이 state 판본을 섞지 않게 함 (a128 재빌드 선행 조건 (a))

## Why

- a231(a128 일봉 경계 수정, `stateRev` a128-s3 → a128-s5, branch 완료 · D2 판정 뒤 착지)의 census 가 새 판본 행을 옛 행과
  **조용히 한 합계로 섞는** 자리 3곳을 찾음(a231 `analysis/state-rev-census.md` 35~42행). 고정 바이너리를 재빌드해 a128-s5 행이
  생기는 순간부터 해당되므로 재빌드 전에 고쳐야 함(a128 `issues.md` §1 선행 조건 (a), a231 branch).
  - **G5** `tools/a128-jev-shadow-probe/compare_report.go` `renderProfileComparison`: current ↔ initial 짝 열쇠(37행
    `fmt.Sprintf(...)`, AST 편집 전 산출물 `analysis/pre-design/renderProfileComparison.ast.json` — 분기 35, source sha 6ffe3b0a…)에
    `StateRev` 가 없어 s3 짝과 s5 짝을 한 합계(paired · crossings · delta)로 셈.
  - **P3** `tools/a128-jev-shadow-probe/profile_eval.py` 짝 열쇠(`key = tuple(...)`, 12개 필드)에 `state_rev` 가 없음.
  - **P2** `openspec/changes/a128-jev-shadow-judgment-probe/analysis/prereg_eval.py` `load_ledger` 의 legacy 경로(`state_rev=None`)는
    판본을 보지 않음. 지금 legacy 원장의 J2(`j2_hold_off_red_flag`) 판본은 `None` 90 · `a128-s2` 2,430 · `a128-s3` 21,030 행뿐
    (2026-12-06 07:27 KST 구현자 재실측, 읽기 전용 — primary `shadow-ledger/ledger.jsonl` 의 `kind == judgment` 행을 `question_id == j2_hold_off_red_flag` 로
    거른 `state_rev` 별 행 수, `python3 -I` 로 한 줄씩 `json.loads`. 앞 판의 180 · 4,860 · 73,740 은 J1–J4 전 질문 합계였음 — 적대 리뷰 1차 N1).

## What Changes

- G5 · P3: 짝을 **(current 행, initial 행) `state_rev` 짝별로 따로** 셈(두 값이 서로 달라 짝 열쇠가 아니라 묶음 열쇠 — 적대 리뷰 1차 F1).
  짝의 판본 짝(current, initial)이 하나뿐이면 출력은 지금과 **바이트까지 같음**. 둘 이상이면 판본 짝마다 이름을 단 블록으로 따로 냄(합계 없음).
- P2: legacy 경로가 알려진 판본 집합(`None`, `a128-s2`, `a128-s3` — 위 실측) 밖의 J2 행을 만나면 경로와 값을 밝혀 종료함.
  `--window` · `--calibrate-x` · `--d2` 의 지금 실 원장 출력은 바이트까지 같아야 함(**D2 판정 도구이므로 필수**).

## Non-goals

- 판정 규칙 · 창 · 사전등록 문서 변경, D2 판정 실행. 원장 · state 쓰기. 고정 바이너리 재빌드 · 타이머.
- a145 · a147 · a184(별도 그룹이거나 거절로 이미 섞지 않음 — census P4 · a147 · a184 행).
- `profile_eval.py` 의 `in_window`(시각대만 봄) — 판본 섞임이 아님.

## Impact

- 편집: `compare_report.go`(기존 Go 함수 → FLM 번들), `profile_eval.py`, `prereg_eval.py`(`load_ledger` 또는 legacy 호출 자리), 시험.
- 위험 등급: Normal(오프라인 측정 · 분석 도구, 주문 경로 아님). 다만 `prereg_eval.py` 는 진행 중인 D2 판정의 도구이므로 실 원장
  불변 대조(a181 · a230 하네스 재사용)를 완료 조건으로 둠.
