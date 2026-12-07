# Design — a234

## D1. 대상 change 모으기

- `git -c core.quotePath=false diff --cached --no-renames --name-only` 로 스테이징 경로를 한 줄에 하나씩 받는다.
  `--no-renames` 는 다른 change 로 옮긴 파일의 떠난 쪽 change 도 대상에 남긴다(시험 13). 줄바꿈 · 따옴표 · 역슬래시가 든
  경로는 git 이 `"…"` 로 감싸고, 그 이름은 아래 이름 규칙에 걸려 「검증 못 함」 이 된다(조용히 건너뛰지 않음).
- `openspec/changes/<id>` 로 시작하는 경로에서 `<id>` 를 뽑는다(끝 `/` 를 요구하지 않음 — change 자리 자체가 symlink 여도 잡힘, 시험 21).
  추출 `sed` 와 `sort -u` 는 `LC_ALL=C` 로 돈다 — UTF-8 로캘의 sed 는 UTF-8 아닌 바이트가 든 줄을 버리거나 id 를 깨뜨림(시험 22 · 27).
- 이름 규칙: `<id>` 가 `[A-Za-z0-9._-]` 밖의 글자를 갖거나 `-` 로 시작하면 「검증 못 함」 으로 실패(시험 14 · 15 · 22). 이 규칙이 글롭 ·
  pathspec 마법 글자도 먼저 거절한다. `archive` 는 건너뛴다.
- archive 커밋은 `openspec/changes/<id>/` 가 삭제로 잡힌다 → 인덱스에 `openspec/changes/<id>` 아래 항목이 없으면 건너뛴다(시험 9).
- `openspec` · `openspec/changes` 자리 자체가 바뀐 경로(디렉터리가 symlink 등으로 바뀜)가 스테이징에 있으면 실패(시험 24).
- MERGE_HEAD 가 있으면(충돌 merge 해결 커밋) 대상을 `git merge-tree --write-tree HEAD MERGE_HEAD` 가 만든 **자동 병합 트리와 다른 경로**로 좁힌다.
  사람이 해결하며 만든 변경만 남고, 남이 고친 change 는 자동 병합(두 부모 모두와 다름)으로 들어와도 대상이 아니다(시험 11 · 12 · 23).
  merge-tree 가 트리를 못 내면(옛 git · 커밋 아닌 MERGE_HEAD) 좁히지 않고 전부 검증한다(시험 26). 첫 MERGE_HEAD 만 본다(octopus 는 `shortcut:`).

## D2. 커밋될 트리의 바이트로 판정

- `git write-tree` 로 커밋될 트리를 만들고 임시 인덱스(`GIT_INDEX_FILE=<tmp>/index git read-tree`)에 읽은 뒤
  `git checkout-index --prefix=<tmp>/root/ -z --stdin` 으로 대상 change 와 `openspec/specs/` 를 꺼낸다(2.1 실측: MODIFIED delta 는
  main spec 과 대조됨). intent-to-add 항목은 트리에 안 들어가므로 판정에서도 빠진다(시험 17).
- 대상 change 아래(change 자리 포함)에 symlink(120000) · gitlink(160000)가 있으면 실패 — 꺼낸 자리에서 가리키는 곳이 달라지거나
  꺼낼 내용이 없어 커밋될 내용을 판정할 수 없다(시험 18 · 21 · 25).
- `openspec validate --strict --no-interactive --type change -- <id>` 를 `<tmp>/root` 를 cwd 로, `timeout 120` 으로 실행한다.
  `--type change` 는 main spec 과 이름이 같은 change 의 「Ambiguous」 를 막는다(시험 16). rc 124(시간 초과)도 실패.
  `OPENSPEC_TELEMETRY=0 DO_NOT_TRACK=1` 로 사용 통계 전송을 끈다. 작업 트리를 읽지 않음을 시험 3 · 4 로 고정한다.
- git 명령(diff · ls-files · write-tree · read-tree · checkout-index)의 실패는 통과가 아니라 실패다(시험 19).

## D3. 출력과 판정

- 각 `<id>` 의 표준 출력 · 표준 오류를 자르지 않고 그대로 훅의 stderr 로 낸다. 파이프로 줄이지 않는다.
- 판정은 rc 만으로 한다. `--strict` 에서 WARNING 이 rc 1 이 되는 것은 실측으로 확인한다(tasks 2.1: ee8f6f8e4 의 실제 change 로 재현).
- 기억 검사 rc 와 openspec rc 를 각각 받아 하나라도 0 이 아니면 훅 rc 1. 기억 검사가 실패해도 openspec 검사는 돌려 둘 다 보여 준다.

## D4. openspec 이 없을 때

- 대상 `<id>` 가 있고 `command -v openspec` 이 실패하면 「openspec CLI 없음 — 설치 후 다시 커밋」 과 대상 목록을 내고 rc 1.
- 대상이 없으면 openspec 유무를 보지 않는다(코드 · 문서만 고치는 커밋은 영향 없음).

## D5. 시험(`tools/sdd/test_precommit_openspec.py`, `make sdd-test`)

임시 git 저장소(`git -C <절대경로>`, 뿌리 단언 — 리뷰 픽스처가 실제 저장소에 떨어진 이력)에 훅을 복사해 `git commit` 과 `git hook run pre-commit`
둘 다로 잰다(`git commit` 이 훅을 조용히 건너뛰는 경로가 있었음). openspec 은 실제 CLI 를 쓴다(픽스처는 진짜 도구로). 실제 CLI 가
필요한 시험은 openspec 이 PATH 에 없으면 건너뛴다(CI) — 호출 여부 · 인자만 보는 시험은 호출을 기록하는 가짜 `openspec` 을 쓴다.

1. 500자 초과 요구사항이 있는 change 스테이징 → 커밋 실패, stderr 에 경고 문구 전문.
2. 경고 0 change → 커밋 성공.
3. 스테이징은 경고 · 작업 트리는 고침 → 실패(스테이징 바이트를 판정).
4. 스테이징은 깨끗 · 작업 트리는 경고 → 성공.
5. `openspec/` 밖만 바꾼 커밋 → openspec 실행 0. change 커밋에서는 출력 명령 줄과 가짜가 받은 argv 가 같다.
6. 경고 있는 change 가 저장소에 있어도 건드리지 않은 커밋 → 성공.
7. PATH 에서 openspec 제거 + change 스테이징 → 실패 · 안내 문구.
8. 기억 검사 실패(가짜 `memory_index.py` rc 1) + 깨끗한 change → 실패(앞 검사 rc 를 덮지 않음).
9. archive 커밋 모양(`openspec/changes/<id>/` 삭제 + `archive/…` 추가) → 옮긴 change 를 검증하지 않고 성공.
10. 여러 change 중 하나만 실패 → 실패.
11~13 (r1). 충돌 merge 해결 커밋: 남의 경고 change → 통과(11), 해결하며 직접 고침 → 막힘(12). change 사이 rename → 떠난 change 검증(13).
14~19 (r1). 공백 id · `-` 로 시작하는 id → 「검증 못 함」(14 · 15), spec 과 같은 이름의 change(16), intent-to-add(17),
    change 아래 symlink(18), 미해결 충돌 인덱스에서 `git hook run` 실패(19).
20~27 (gstack r2). change 를 안 건드린 커밋의 기억 검사 실패(20), change 자리 symlink(21), UTF-8 아닌 id(22), 충돌 merge 의 자동 병합
    파일(23), `openspec/changes` symlink(24), change 아래 gitlink(25), merge-tree 실패 시 좁히지 않음(26), change 안 UTF-8 아닌 파일 이름(27).
`HookModeTest`: 훅의 인덱스 · HEAD 모드가 둘 다 100755.

변이(사본에서, `analysis/mutation/run_mutations.py`): 변이마다 **기대한 시험이** 실패 목록에 드는지 단언한다.
결과는 `mutation-3.3.txt` → `mutation-r1.txt` → `mutation-r2.txt`. 동등으로 선언한 변이는 사유와 실측 데모를 함께 낸다.
