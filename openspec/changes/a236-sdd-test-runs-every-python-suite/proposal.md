# Proposal — a236 `make sdd-test` 가 추적되는 Python 시험 폴더를 전부 돈다

## Why

- a232 리뷰 #7(2026-12-06): `make sdd-test` · CI 가 `tools/a128-jev-shadow-probe` unittest 와
  `prereg_eval.py --self-test` 를 안 돈다(a179 이전부터). 그 시험들은 수동 실행 전용이었다.
- 원인은 a128 하나가 아니다. `sdd-test` 는 시험 폴더를 **손으로 나열**한다(`Makefile` 144~151행, 6곳).
  새 도구 폴더가 생겨도 목록에 안 더하면 조용히 빠진다. 실측(2026-12-08, main `ce5b4ed3b`, Python 3.12.3):
  추적되는 `test_*.py` 가 있는 폴더(archive 제외) 13곳 중 **7곳이 목록에 없다** —
  `tools/a128-jev-shadow-probe`(10) · `tools/a145-jev-offline-analysis`(16) · `tools/a147-jev-mfi-offline`(22) ·
  `tools/a151-compare-stop-policies-offline`(23) · `tools/a152-qualify-volume-profile-evidence`(28) ·
  `tools/a153-evaluate-cost-aware-strategy-variants`(26) · `auth-helper/tests`(3). 괄호는 시험 수, 7곳 모두 rc 0,
  폴더당 0.1~0.6 초. `prereg_eval.py --self-test` 도 rc 0(0.08 초).
- a118(태그 시험 71개가 어느 게이트에서도 안 돌았다)과 같은 모양이다. 정정 단위는 「a128 한 줄」이 아니라 「손 목록」이다.

## What Changes

- 새 실행기 `tools/sdd/run_python_suites.py`: `git ls-files` 로 추적되는 `test_*.py` 의 폴더를 모아(`openspec/` 아래 제외)
  폴더마다 지금과 같은 명령 `python3 -m unittest discover -s <폴더> -p 'test_*.py'` 를 돈다.
  하나라도 실패하면 나머지를 다 돈 뒤 rc 1. 모은 폴더가 0 이면 rc 1(「검사 0」을 「위반 0」으로 보고하지 않음).
- `Makefile` `sdd-test`: 손 목록 Python 6줄을 실행기 한 줄로 바꾸고, `prereg_eval.py --self-test` 한 줄을 더한다.
  `go test ./tools/logic-map` 은 그대로.
- `sdd-test` 는 `sdd-check-ci` → `sdd-check` → 게이트 ⑥ 이 부르므로 게이트와 CI 가 같이 넓어진다(별도 수정 없음).

## 거부하는 정상 입력(새로 실패하게 되는 것)

- 지금 목록 밖 7곳 중 하나가 실패하는 커밋의 게이트 — 지금까지는 통과했다. 오늘 7곳 모두 통과(위 실측).
- `openspec/changes/a128-…` 를 archive 하는 커밋 — self-test 경로가 옮겨져 `sdd-test` 가 「파일 없음」으로 실패한다.
  a128 을 닫을 때 그 한 줄의 경로를 함께 고친다(Makefile 주석과 design D3).
- git 밖(추출한 tarball 등)에서 `make sdd-test` — 폴더 0 으로 실패한다. 지금은 git 없이도 돌았다.

## Non-goals

- `openspec/` 아래 하네스 시험(archive · 진행 중 change 의 `analysis/`)을 게이트에 넣기 — 증거 재현용이고 착지 커밋에서 돈다.
- 시험 내용 수정, Python 판본 행렬, `go test` 쪽 변경.
- archive 하네스의 고정 경로(a232 `flm.py` BASE 등)를 고치는 것 — 사용자 결정(2026-12-08, 셋 중 1번): **archive 는 고치지 않는다.**
  대신 `docs/WORKFLOW.md` 에 「archive 하네스는 착지 커밋에서 다시 돌린다 · 새 하네스는 경로를 자기 파일 위치에서 유도한다」 를 적는다(tasks 3.6, 강제 검사 없음).

## Impact

- 파일: `tools/sdd/run_python_suites.py`(새), `tools/sdd/test_run_python_suites.py`(새), `Makefile` `sdd-test`.
- 생산 Go diff 0, 기존 Go 함수 편집 0 → FLM `not-applicable`. High-risk 경로 아님.
- 게이트 시간: 약 +3 초(7곳 합).
