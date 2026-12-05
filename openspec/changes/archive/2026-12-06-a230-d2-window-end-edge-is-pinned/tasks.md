# a230 작업

> 시험 전용. 생산 판정 코드(`d2_self_test` 밖) diff 0, Go diff 0 이어야 함.

## 1. 착수

- [x] 1.1 `base-commit.txt` 고정(origin/main 6bd2f0e5e), Story 등록, tracker 재생성.
      근거: `base-commit.txt`(capture_change_base.py, 6bd2f0e5e97d…), `docs/pm/portfolio/stories/STORY-TOS-a230.yaml` ·
      `_registry.yaml` · `FEAT-TOS-006.yaml`, `generate_master_tracker.py --check` rc 0.
- [x] 1.2 Manager freeze 리뷰 기록(`review.md`, light, 최대 2라운드).
      근거: `review.md` §1 Manager freeze r1(판정 freeze).

## 2. 근거

- [x] 2.1 `session_date` · `d2_trades` · `d2_add_compare`(`in_d2`) 의 창 비교 자리를 Python `ast` 로 열거한 산출물을
      `analysis/` 에 남김(a181 `analysis/ast-evidence/enumerate_prereg_eval.py` 재사용 가능). 비교 연산자 자리 수를 셈.
      근거: `analysis/ast-evidence/enumerate_window_compares.py` → `base-window-compares.txt`(base blob 6bd2f0e5e). 창 상수 비교
      연산자 자리 4개(d2_trades L493 시작·끝, d2_add_compare.in_d2 L572 시작·끝), 두 함수 밖 자리 없음, session_date = UTC 날짜.

## 3. 시험

- [x] 3.1 `d2_self_test` 에 창 끝 시나리오 추가(proposal What Changes). 편집 전 스크립트에서 새 단언이 통과함(행동 불변)을 기록하고,
      `--self-test` 통과.
      근거: `d2_self_test` 끝에 시나리오 추가 — d2_trades 12-24 KR·US 포함/12-25 제외(+결측 집계), in_d2 가드 12-24·10-23 낯선
      판본·겹침 종료 / 12-25·10-22 비종료(KR·US). 생산 코드는 base 와 AST 동일(`analysis/invariance.out.txt` 「AST … 동일 = True」)이고
      그 위에서 `--self-test` rc 0 「self-test OK」 — 새 단언은 편집 전 판정 코드로 통과함.
- [x] 3.2 변이: 사본(저장소 밖)에서 무변이 대조군 GREEN 먼저, 그다음 2.1 이 센 창 비교 자리마다 `<=`→`<` 하나씩 → 각각
      `--self-test` 실패. 시작 경계 변이는 기존 픽스처로 잡히는지도 함께 기록. 원문은 `analysis/`.
      근거(현재 판, src sha256 c604fba5…7c61): `analysis/harness/mutate_window_edges.py` → `analysis/mutation.out.txt`(대조군 GREEN,
      변이 15 · CAUGHT 아님 0, 변이마다 기대 단언 꼬리표 확인, 실제 파일 sha 불변). `analysis/mutation-base.out.txt`(같은 15 변이를 base
      시험으로: CAUGHT 아님 13 — 기존 픽스처는 d2_trades 시작 두 변이만 잡음).
      변이 15 = 네 자리 `<=`→`<` + 네 자리 하루 넓힘 + in_d2 쓰는 두 가드를 창 끝에서만 좁힘 2 + 적대 리뷰 A · B · I · G 4
      + gstack H(d2_trades 날짜 = 시장 현지 날짜) 1. 처분은 `review.md` §2 · §3.
      이력: r0 판(bad4cbc94)은 변이 10 · 생존 0(base 시험 생존 8), r1 판(34723a638)은 변이 14 · CAUGHT 아님 0(base 12).
- [x] 3.3 불변: 실 원장(읽기 전용) `--window in-sample` · `--calibrate-x` · `--d2` 출력이 편집 전후 바이트 동일(sha 만 기록,
      `--d2` 집계 수치 · 판정 칸은 문서에 옮기지 않음 — 사전등록 §8).
      근거: `analysis/harness/invariance_real_ledger.py` → `analysis/invariance.out.txt` 판정 IDENTICAL(세 인자 stdout sha 동일,
      입력 원장 sha · 폴더 지문 전후 동일). sha 만 기록. gstack 리뷰 3 반영으로 현재 판(src c604fba5…7c61)에서 다시 잼.

## 4. 리뷰 · 종결

- [x] 4.1 별도 적대 리뷰 → 처분 기록.
      근거: `review.md` §2(8건 전부 반영, 34723a638 · c8669aaf1).
- [x] 4.2 gstack 리뷰 → 처분 기록.
      근거: `review.md` §3(6건 — 반영 5 · 범위 밖 기록 1).
- [x] 4.3 Manager 독립 검증.
      근거: `review.md` §4(Manager 실측을 HEAD eccbb8e62 에서 같은 명령으로 재실측 — 전부 일치).
- [x] 4.4 Opus 종결: origin/main 병합 → (필요 시 base 재고정) → tasks 체크 → tracker 재생성 → sdd-infra · sdd-sync → loadavg
      → `make gate CHANGE=a230-d2-window-end-edge-is-pinned` → gate 기록 → archive(`--skip-specs`) → Story 경로 · PM `--check`
      → `openspec validate --all` → push.
      근거: `review.md` 「완료 게이트」(gate 판정 원문 `analysis/gate/`). origin/main = base 6bd2f0e5e 라 병합 · base 재고정 없음.
