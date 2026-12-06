# Design — a234

## D1. 대상 change 모으기

- `git diff --cached --name-only -z` 로 스테이징 경로를 받는다(공백 · 비 ASCII 경로 안전).
- `openspec/changes/<id>/` 로 시작하고 `<id> != archive` 인 것만. `<id>` 는 중복 제거 · 정렬.
- archive 커밋은 `openspec/changes/<id>/` 가 삭제로 잡힌다 → 인덱스에 `openspec/changes/<id>/` 아래 파일이 하나도 없으면 건너뛴다
  (`git ls-files -z -- openspec/changes/<id>/` 가 비면 건너뜀). 옮겨진 곳(`archive/…`)은 검증하지 않는다.

## D2. 스테이징된 바이트로 판정

- 임시 디렉터리(`mktemp -d`, `trap` 으로 정리)에 `git checkout-index --prefix=<tmp>/ -z --stdin` 으로
  `openspec/` 아래 인덱스 파일을 꺼낸다. 범위는 대상 change 디렉터리 + openspec 이 저장소 뿌리를 알아보는 데 필요한 최소
  파일(무엇이 필요한지는 tasks 2.1 에서 실측해 적는다 — 추측으로 정하지 않는다).
- `openspec` 은 그 임시 디렉터리를 cwd 로 실행한다. 작업 트리를 읽지 않음을 시험으로 고정한다(D5 시험 3 · 4).

## D3. 출력과 판정

- 각 `<id>` 의 표준 출력 · 표준 오류를 자르지 않고 그대로 훅의 stderr 로 낸다. 파이프로 줄이지 않는다.
- 판정은 rc 만으로 한다. `--strict` 에서 WARNING 이 rc 1 이 되는 것은 실측으로 확인한다(tasks 2.1: ee8f6f8e4 의 실제 change 로 재현).
- 기억 검사 rc 와 openspec rc 를 각각 받아 하나라도 0 이 아니면 훅 rc 1. 기억 검사가 실패해도 openspec 검사는 돌려 둘 다 보여 준다.

## D4. openspec 이 없을 때

- 대상 `<id>` 가 있고 `command -v openspec` 이 실패하면 「openspec CLI 없음 — 설치 후 다시 커밋」 과 대상 목록을 내고 rc 1.
- 대상이 없으면 openspec 유무를 보지 않는다(코드 · 문서만 고치는 커밋은 영향 없음).

## D5. 시험(`tools/sdd/test_precommit_openspec.py`, `make sdd-test`)

임시 git 저장소(`git -C <절대경로>`, 뿌리 단언 — 리뷰 픽스처가 실제 저장소에 떨어진 이력)에 훅을 복사해 `git commit` 과 `git hook run pre-commit`
둘 다로 잰다(`git commit` 이 훅을 조용히 건너뛰는 경로가 있었음). openspec 은 실제 CLI 를 쓴다(픽스처는 진짜 도구로).

1. 500자 초과 요구사항이 있는 change 스테이징 → 커밋 실패, stderr 에 경고 문구 전문.
2. 경고 0 change → 커밋 성공.
3. 스테이징은 경고 · 작업 트리는 고침 → 실패(스테이징 바이트를 판정).
4. 스테이징은 깨끗 · 작업 트리는 경고 → 성공.
5. `openspec/` 밖만 바꾼 커밋 → openspec 실행 0(PATH 에 호출을 기록하는 가짜 `openspec` 을 앞세워 0회 단언).
6. 경고 있는 change 가 저장소에 있어도 건드리지 않은 커밋 → 성공.
7. PATH 에서 openspec 제거 + change 스테이징 → 실패 · 안내 문구.
8. 기억 검사 실패(가짜 `memory_index.py` rc 1) + 깨끗한 change → 실패(앞 검사 rc 를 덮지 않음).
9. archive 커밋 모양(`openspec/changes/<id>/` 삭제 + `archive/…` 추가) → 옮긴 change 를 검증하지 않고 성공.

변이(사본에서): 대상 필터 제거 · `checkout-index` 대신 작업 트리 사용 · rc 합치기를 마지막 명령 rc 로 · openspec 없음 갈래를 통과로 —
각각 위 시험 중 하나 이상이 실패해야 한다.
