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

- [x] 3.1 구현자 gstack 리뷰 1회 → 처분을 `review.md` 에.
  — 전문 5 + adversarial + red-team. 고침 2(F1 픽스처 GIT_* 상속 → 바깥 index 오염: test_9 RED→GREEN · F2 test_6b 형제 가드: 변이 ⑥ CAUGHT, 재실행 6/6 CAUGHT). 열림: 허용 파일 밖 3(README 3곳 · `.claude/CLAUDE.md` 문구 · compileall 손 목록) · 설계 결정 4(Low). Codex 외부 리뷰 미실행. 수리 뒤 `make sdd-test` 전체 재실행 안 함(디스크 100%).
- [x] 3.2 Manager 독립 검증(시험 재실행 · 변이 몇 개 재현 · `make sdd-test` 직접 실행).
  — 2026-12-08 04:19~04:21 KST, HEAD `62dc86069`. 실행기 시험 10 OK. `make sdd-test` rc 0 · 폴더 13 · 시험 869 · self-test OK · 91 s(`analysis/verify-manager.txt`, 수리 뒤 첫 전체 실행).
    독립 변이 7(`analysis/mutation/manager_mutate.py` · `manager-result.txt`): CAUGHT 4 · **SURVIVED 3**(M3 기본 저장소 경로 · M6 제외를 접두 → 포함 · M7 중복 제거) → 3.3. 처분은 `review.md` 「Manager 독립 검증」.
- [x] 3.3 Manager 검증 수리(구현자): 생존 변이 M3 · M6 · M7 을 시험으로 닫고 `manager_mutate.py` 재실행 7/7 CAUGHT 를 `manager-result.txt` 에. review O1(README 3곳의 「게이트가 이 폴더를 안 모음」 문구)을 고침.
  허용 파일: `tools/sdd/test_run_python_suites.py` · `tools/a151-…/README.md` · `tools/a152-…/README.md` · `tools/a153-…/README.md` · 이 change 의 `analysis/`. 실행기(`run_python_suites.py`)는 고치지 않음(고쳐야 하면 멈추고 보고).
  — 시험 `746d48434`(M3 test_7 · M6 test_2 · M7 test_1) · 변이 재실행 `2b85c8722`(Manager 7/7 · 구현자 6/6 CAUGHT, HEAD `746d48434`) · README `8dae0ea4f` · `make sdd-test` rc 0 · 폴더 13 · 시험 869 · 86 s(`analysis/verify-after-3.3.txt`, HEAD `8dae0ea4f`). 실행기 diff 0.
- [x] 3.4 외부 리뷰 1회(2026-12-07 규칙 「archive · main 병합 전 1회 필수」): a235 5.0 과 같은 방식 — `codex exec -s read-only … </dev/null`, 입력은 `origin/main..HEAD` diff + change 문서.
  프롬프트 · 출력 전문을 `analysis/review/` 에, 발견별 처분을 `review.md` 에. 수리가 있으면 RED → GREEN.
  — Codex rc 0(`15b32ee25`, 대상 HEAD `3c9f844c5`): P0 0 · P1 4 · P2 3. 수리 2(#6 · #7 → `0d4634b83`, RED 변이 ⑦ ⑧ SURVIVED → 구현자 8/8 · Manager 7/7 CAUGHT) · 기각 3(#1 · #3 · #5) · Manager 결정 2(#2 실행기 · #4 D1 문구). 실행기 diff 0.
- [x] 3.5 Manager 재검증 · 외부 리뷰 잔여 처분(2026-12-08 04:5x KST, HEAD `9454bd81c`): 실행기 시험 11 OK · Manager 하네스 7/7 · 구현자 하네스 8/8 CAUGHT(직접 재실행, 원본 sha 불변).
  외부 리뷰 #2(지운 추적 파일이 조용히 빠짐) = 넣지 않음 · 알려진 한계로 design D1 에 기록, #4 = design D1 문구 정정. 처분 근거는 `review.md` 「Manager 재검증」.
- [x] 3.6 사용자 결정(2026-12-08, a232 `flm.py` 고정 경로 — 셋 중 1번 「archive 는 고치지 않음」): `docs/WORKFLOW.md` 에 「증거 하네스의 경로 — archive 뒤」 절
  (archive 하네스는 착지 커밋에서 다시 돌림 · 새 하네스는 경로를 자기 파일 위치에서 유도). 문서만 · 강제 검사 없음. archive 안 파일 편집 0.

## 4. 종결

- [x] 4.1 Opus: tracker 재생성 → `make sdd-sync` → `make gate CHANGE=a236-sdd-test-runs-every-python-suite` → gate 기록 → archive → Story/PM `--check` → push.
  — origin/main `ce5b4ed3b` 기준 14 앞 · 0 뒤(병합 불필요) · 착지 기록 불가(`--record-landing` rc 1, 고정 번들 0) · ⑤ required 0 · review.md 「Function Logic Map: not-applicable」.
    게이트 · archive · push 결과는 이 체크 뒤 커밋에 기록(게이트 2단계가 이 줄도 셈). CI 없음(워크플로는 의도적으로 꺼져 있음 — 기다리거나 켜지 않음).
- 4.2 (체크박스 없음 — archive 뒤 Manager 몫이라 이 change 의 gate 밖, a234 5.2 선례) Manager: 병합 직전 병행 세션에 「새로 시작한 작업 있나」 확인 → main `--no-ff` 병합 · push.
