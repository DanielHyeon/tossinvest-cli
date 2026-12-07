# a236 작업

> 비례 원칙: Python 실행기 · 시험 · Makefile 한 타깃. 생산 Go diff 0, 기존 Go 함수 편집 0 → FLM `not-applicable`.
> 변이 원장 · 다중 적대 리뷰 `not-applicable`, 시험 + 구현자 gstack 리뷰 1 + Manager 검증. `openspec validate` 는 파이프 없이 rc 로 판정.

## 1. 착수

- [x] 1.1 사람 지시(2026-12-08): 「a128 Python 시험을 sdd-test 에 넣기」 — Manager 가 원인을 손 목록으로 넓힘(목록 밖 7곳 실측, proposal).

## 2. RED / GREEN

- [x] 2.1 design D5 시험 1~8 을 먼저 쓰고 RED 출력을 `analysis/tdd/red.txt` 에 커밋한다(단언 실패여야 함 — import 실패만의 RED 는 안 됨: 실행기 빈 껍데기를 먼저 두고 잴 것).
  — `c878c74ac`: 시험 9개(D5 1~8 + git 밖 6b), 빈 껍데기에서 9 FAIL 전부 `AssertionError`, ImportError 0. 2·4 는 통과 폴더 머리 줄도 단언해 빈 껍데기에서 공허하게 통과하지 않음.
- [x] 2.2 `tools/sdd/run_python_suites.py` 구현(design D1 · D2 · D4) → GREEN. 한글 주석은 「왜」 만.
  — `analysis/tdd/green.txt`: 9 ok, rc 0(Python 3.12.3).
- [x] 2.3 `Makefile` `sdd-test` 를 design D3 대로 바꾸고 주석을 단다. `make sdd-test` 실제 실행 출력 전문을 `analysis/verify.txt` 에(폴더 13곳 머리 줄 · rc 0).
  — `analysis/verify.txt`: rc 0, `== ` 머리 줄 13, 시험 868개(폴더별 3~503), `self-test OK`, `go test ./tools/logic-map` ok, 경과 90 s.
- [x] 2.4 design D5 변이 5개를 사본에서 실행(무변이 대조군 GREEN 먼저)해 각각 CAUGHT 를 `analysis/mutation/` 에 기록.
  — `analysis/mutation/mutate.py`(HEAD `a22878570` 의 `git clone --shared` 사본) · `result.txt`: 대조군 rc 0, ①~⑤ 전부 CAUGHT(SURVIVED 0), 작업 트리 원본 sha256 불변.

## 3. 리뷰 · 검증

- [ ] 3.1 구현자 gstack 리뷰 1회 → 처분을 `review.md` 에.
- [ ] 3.2 Manager 독립 검증(시험 재실행 · 변이 몇 개 재현 · `make sdd-test` 직접 실행).

## 4. 종결

- [ ] 4.1 Opus: tracker 재생성 → `make sdd-sync` → `make gate CHANGE=a236-sdd-test-runs-every-python-suite` → gate 기록 → archive → Story/PM `--check` → push.
- [ ] 4.2 Manager: 병합 직전 병행 세션에 「새로 시작한 작업 있나」 확인 → main `--no-ff` 병합 · push.
