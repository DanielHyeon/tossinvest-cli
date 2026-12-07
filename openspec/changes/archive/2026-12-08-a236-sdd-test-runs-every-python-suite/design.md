# Design — a236

## D1. 무엇을 도는가

- 후보 = `git -C <저장소> ls-files -z -- ':(glob)**/test_*.py'` 의 각 경로의 부모 폴더(중복 제거, 정렬).
  `openspec/` 로 시작하는 경로는 뺀다(D4).
- 추적은 **폴더를 고르는 기준**이다: 추적되는 `test_*.py` 가 하나도 없는 폴더는 돌지 않는다(test_4) — 게이트는 커밋될 것을 재고,
  CI 체크아웃에도 추적 파일만 있다. 고른 폴더 안은 `discover` 가 **작업 트리 전체**를 돈다 — 그 폴더의 추적 안 된 `test_*.py` 와
  커밋 안 된 수정도 돈다(더 엄격한 쪽으로 틀린다, 외부 리뷰 #4).
- 추적되나 디스크에 없는 **폴더**는 `Start directory is not importable` rc 1 로 시끄럽게 실패한다(review adversarial #4 재현).
- 알려진 한계(외부 리뷰 #2, 재현됨): 추적되나 작업 트리에서 지운 **파일**은, 같은 폴더에 다른 시험이 남아 있으면 돌지 않고 rc 0 이다.
  예전 손 목록도 같았다(회귀 아님). 막으려면 추적 경로마다 파일 존재를 단언해야 하는데, 그 가드는 스테이징 전 삭제와 sparse 사본
  (이 change 의 변이 하네스가 쓰는 모양)을 거절한다 — 넣지 않는다.
- 폴더마다 `sys.executable -m unittest discover -s <폴더> -p 'test_*.py'`, cwd = 저장소 루트.
  지금 손 목록 6줄과 같은 명령이라 기존 6곳의 동작은 바뀌지 않는다.
- 하위 폴더 중복: 지금 후보 13곳 사이에 조상 · 자손 관계는 없다(실측). `discover` 는 `__init__.py` 없는 하위 폴더로 내려가지
  않으므로, 나중에 그런 관계가 생겨도 같은 파일을 두 번 돌 수는 있지만 빠뜨리지는 않는다.

## D2. 실패 의미

- 폴더 하나의 rc ≠ 0 → 기록하고 **다음 폴더를 계속** 돈다(한 번에 실패 전부를 보이게). 끝에 실패 폴더 목록과 rc 1.
- 「Ran 0 tests」 — Python 3.12 의 `unittest` 는 rc 5 를 낸다 → 실패로 센다(시험 파일은 있는데 시험이 0 인 것은 결함).
- 후보 0 → `검사 0: 추적되는 test_*.py 없음` 과 rc 1. `git` 실패(저장소 아님 · git 없음) → git 의 오류 원문과 rc 1.
- 출력은 자르지 않는다(폴더마다 머리 줄 `== <폴더>` 다음 unittest 출력 그대로).

## D3. `prereg_eval.py --self-test`

- `python3 -I -B openspec/changes/a128-jev-shadow-judgment-probe/analysis/prereg_eval.py --self-test` 를 `sdd-test` 에 한 줄로 둔다
  (a232 review #7 이 적은 수동 명령 그대로).
- 이 경로는 a128 이 archive 되면 바뀐다. 그때 `sdd-test` 는 「파일 없음」으로 **시끄럽게** 실패하므로 조용한 누락은 없다.
  Makefile 에 「a128 archive 때 이 경로를 함께 고친다」 주석을 단다. 경로 탐색(glob)으로 두 위치를 다 찾게 하지 않는다 — 없어도 통과하는
  모양이 되기 쉽다.

## D4. `openspec/` 제외

- archive 하네스 시험(지금 4곳)과 진행 중 change 의 `analysis/` 시험은 증거 재현용이다. 착지 커밋의 코드에 묶여 있어 HEAD 에서는
  깨질 수 있고, 진행 중 change 의 하네스가 모든 게이트를 막아서도 안 된다. a128 self-test 하나는 D3 처럼 명시한다.

## D5. 시험(`tools/sdd/test_run_python_suites.py`) — 임시 git 저장소에서

1. 두 폴더에 통과 시험 → rc 0, 출력에 두 폴더 머리 줄.
2. `openspec/changes/x/analysis/test_a.py`(실패하는 시험) → 돌지 않음, rc 0.
3. 한 폴더 실패 + 다른 폴더 통과 → rc 1, **둘 다** 돈 흔적, 실패 폴더 이름이 끝 요약에.
4. 추적 안 된 `test_*.py`(실패 시험) → 돌지 않음.
5. 시험 0 개인 `test_empty.py` → rc 1.
6. 추적 시험 0 → rc 1, 「검사 0」.
7. 실제 저장소: 후보에 지금 13곳이 다 있다(특히 a128 · auth-helper) — 실행은 안 하고 목록만 단언.
8. `Makefile` `sdd-test` 레시피에 실행기 줄과 self-test 줄이 있고, 손 목록 `unittest discover -s` 줄이 없다(손 목록 회귀 방지).

변이(사본에서): ① `openspec/` 제외 삭제 ② 실패 rc 무시 ③ 첫 실패에서 멈춤 ④ 후보 0 검사 삭제 ⑤ rc 5 를 통과로 침 — 각각 CAUGHT.

## D6. 비례

- 생산 Go diff 0 · 기존 Go 함수 편집 0 → FLM · 변이 원장 · 다중 적대 리뷰 `not-applicable`. 시험 + 구현자 gstack 리뷰 1 + Manager 검증.
