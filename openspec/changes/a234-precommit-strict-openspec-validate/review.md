# Review — a234

## 적대 리뷰 r1 처분

- 리뷰어가 재현에 쓴 스크립트는 Manager 세션 스크래치패드의 `lib.sh`, `t1~t17.sh`, `mut.sh` 다.
  처분은 Manager 가 2026-12-07 에 정했다.
- 구현자(Opus)는 r1 보고 원문을 직접 받지 않았다. 아래 발견 문구는 Manager 처분 메시지와 재현 스크립트를 읽고 옮긴 것이다.
- 시험 번호는 `tools/sdd/test_precommit_openspec.py` 의 `test_<n>_` 이다.
- RED 출력은 `analysis/tdd/r1-red.txt`(커밋 `df6e3b270`), GREEN 출력은 `analysis/tdd/r1-green.txt`(커밋 `adead9bfa`)다.
- 변이 결과는 `analysis/mutation/mutation-r1.txt`(커밋 `284a776dd`)다.

| 발견 | 처분 | 무엇을 했나 | 시험 · 변이 | 커밋 |
| --- | --- | --- | --- | --- |
| M1 훅 인덱스 모드 100644 — ext4 체크아웃에서는 git 이 훅을 실행하지 않음 | 채택 | 인덱스와 HEAD 모드를 100755 로 바꿈. 처음 경로 제한 커밋(`adead9bfa`)은 `core.fileMode=false` 아래에서 작업 트리 모드(664)를 따라 HEAD 에 100644 를 썼음. 그래서 작업 트리 파일을 `chmod 755` 하고 `git -c core.fileMode=true commit -- <경로>` 로 다시 커밋했음(설정 파일 쓰기 아님) | `HookModeTest` 가 인덱스와 HEAD 를 **둘 다** 단언함. 인덱스만 보던 첫 판은 `adead9bfa` 의 HEAD 100644 를 놓쳤음 | `adead9bfa` · `93756c8dd` · `90434c2b7` |
| M2 충돌 merge 해결 커밋이 남(main)이 고친 경고 change 때문에 막힘 | 채택 | MERGE_HEAD 가 있으면 대상을 `diff --cached HEAD` ∩ `diff --cached MERGE_HEAD` 로 좁힘(둘 다 `--no-renames`) | 11(남의 change → 통과) · 12(해결하며 직접 고침 → 막힘). 변이 R-M2 CAUGHT(11) | `df6e3b270` · `adead9bfa` |
| M3-X1 change 사이 rename 시험 없음(`--no-renames` 를 지워도 시험이 통과) | 채택 | 시험을 추가함. 훅은 바꾸지 않음(이미 `--no-renames`) | 13. 변이 X1 CAUGHT(13) | `df6e3b270` |
| m1 공백 id 를 단어로 쪼개 조용히 건너뜀, `--help` id 가 openspec 옵션으로 읽힘 | 채택 | 줄 단위로 읽고 `core.quotePath=false` 를 씀. id 가 `[A-Za-z0-9._-]` 밖의 글자를 갖거나 `-` 로 시작하면 「검증 못 함」 을 내고 실패함. 호출은 `-- "$id"` 로 함 | 14 · 15. 변이 R-m1 CAUGHT(14 · 15) | `df6e3b270` · `adead9bfa` |
| m2 intent-to-add(`add -N`) 항목이 빈 파일로 꺼내져 판정됨 | 채택 | `git write-tree` 로 만든 트리를 임시 인덱스에 read-tree 한 뒤 꺼냄 | 17. 변이 R-m2 CAUGHT(17) | `df6e3b270` · `adead9bfa` |
| m3 change 아래 symlink 가 꺼낸 자리에서는 다른 곳을 가리킴 | 채택 | 대상 change 아래 모드 120000 항목이 있으면 그 줄을 출력하고 실패함 | 18. 변이 R-m3 CAUGHT(18) | `df6e3b270` · `adead9bfa` |
| m4 main spec 과 이름이 같은 change 가 「Ambiguous」 로 실패함 | 채택 | `--type change` 를 붙임 | 16. 변이 R-m4 CAUGHT(16 · 5) | `df6e3b270` · `adead9bfa` |
| m5 amend 한계 | 문서 | 훅은 amend 인지 알 수 없어 지금 스테이징이 HEAD 와 다른 것만 봄. 이미 커밋된 change 의 경고는 amend 로 잡히지 않음 → WORKFLOW 와 아래 「남은 위험」 에 적음 | — | 이 커밋 |
| m6 WORKFLOW 문장이 훅의 적용 범위를 과장함 | 문서 | `docs/WORKFLOW.md` 의 a234 문장을 고침: pre-commit 을 부르는 커밋에 한함. 충돌 없는 merge · rebase · cherry-pick 은 검사 안 함. 충돌 merge 는 두 부모와 다른 경로만 봄. amend 한계. 우회 `--no-verify` 는 쓰지 않음 | — | 이 커밋 |
| m7 CI 에서 건너뛰는 시험 | 문서 | 아래 「남은 위험」 에 적음 | — | 이 커밋 |
| nit 출력 명령 문구가 실제 명령과 다름 | 채택 | 출력 문구를 실제 argv 와 같게 함 | 5 가 출력 줄과 가짜 openspec 이 받은 argv 를 둘 다 단언함 | `df6e3b270` · `adead9bfa` |
| nit openspec 이 멈추면 커밋이 무기한 붙잡힘 | 채택 | `timeout 120`. rc 124 면 「시간 초과」 를 출력하고 실패함 | **시험 없음**(120초 대기 시험은 두지 않음). 변이로도 재지 않음 | `adead9bfa` |
| nit git diff · ls-files · write-tree 실패가 열린 통과 | 채택 | 출력을 변수나 파일로 받고 rc 를 확인해 `fail` 함(diff · MERGE_HEAD diff · ls-files · write-tree · read-tree · checkout-index) | 19(미해결 충돌 인덱스 → `git hook run` 실패). 변이 R-nit 는 SURVIVED-동등: write-tree 를 무시해도 뒤의 read-tree 가 같은 자리에서 막음(데모 rc 1 = 1) | `df6e3b270` · `adead9bfa` |
| 미재현 U1 SIGINT 로 끊긴 훅이 임시 디렉터리를 남기는가(dash 는 신호 사망 시 EXIT trap 미실행 가능) | 미재현 | 리뷰어 1차 시도 판정 불명, 2차는 넓은 `pkill` 패턴이 권한 분류기에 거부돼 중단(남은 프로세스 0 은 `pgrep` 확인). 기각 아님 — **남은 위험**: 끊긴 커밋마다 `$TMPDIR` 에 사본이 남을 수 있음(디스크만, 판정 영향 없음) | — | Manager 2026-12-07 r1 원문으로 채움 |
| 미재현 U2 `git diff --cached`·`ls-files` 실패 시 대상 0개로 열린 통과(sh 에 pipefail 없음) | 코드 읽기만, 유발 방법 못 찾음 | nit 처분(git 명령 출력을 변수로 받아 rc 확인)으로 닫음 — 시험 19(미해결 충돌 인덱스에서 실패) | adead9bfa | Manager 2026-12-07 r1 원문으로 채움 |

### 리뷰어 변이 X1~X5 (`mut.sh` → `run_mutations.py` 에 넣음)

| 변이 | 판정 | 근거 |
| --- | --- | --- |
| X1 `--no-renames` 제거 | CAUGHT(13) | — |
| X2 `openspec/specs/` 꺼내기 제거 | SURVIVED-동등 | openspec 1.16.0 은 main spec 이 없어도 rc 가 같음(데모: 원본 rc 0 · X2 rc 0). 출력은 INFO 한 줄만 다름(「MODIFIED failed for header … not found」 → 「target spec does not exist」). 2.1 (b1) 실측과 같음. 남기는 이유: 출력이 원본 트리와 같고, 앞으로 판정이 갈릴 수 있음 |
| X3 `set -f` 제거 | SURVIVED-동등 | 이름 검사가 글롭 글자가 든 id 를 먼저 거절함(데모: `a9*` · `:(glob)a9` 를 원본 · X3 둘 다 「검증 못 함」, rc 1 = 1) |
| X4 `:(literal)` 제거 | SURVIVED-동등 | X3 과 같은 데모. 원본 · X4 둘 다 rc 1 |
| X5 `--strict` 제거 | CAUGHT(1 외 4개) | — |

3.3 의 변이 4개(M1 · M2 · M3 · M4)와 보강 3개(M1b · M3a · M3b)도 새 훅에서 다시 쟀고, 기대한 시험이 실패해 모두 CAUGHT 다.
하네스는 이제 「기대한 시험이 실패 목록에 들었는가」 를 단언한다(`CAUGHT-기대밖` 판정 0).

## 우리가 건드리지 않은 것

- primary 체크아웃(`/mnt/D/Axipient/workspace/TossOS`)의 파일 쓰기 0. `.githooks/` 는 `git status` 에 변경이 없고 마지막 커밋도 2026-07-27 이다.
- a233 worktree(`/home/daniel/tossos-work/a233`) 쓰기 · 스테이징 0. `git status --short` 를 읽기만 했다.
- `.git/config`
  - 구현자(Opus)는 쓰지 않았다. 모드 커밋에 쓴 `git -c core.fileMode=true` 는 그 명령에만 적용되는 덮어쓰기라 설정 파일에 남지 않는다.
  - `git config` 쓰기는 시험 · 변이 · 데모의 임시 저장소에서 `git -C <임시 절대경로>` 로만 했다.
  - Manager 가 2026-12-07 06:15 `git worktree add -b … origin/main` 으로 이 브랜치의 추적 설정 두 줄(`branch.feat/a234-….remote` · `.merge`)을 썼다. 사용자 승인을 받아 `git branch --unset-upstream` 으로 지웠다(branch.* 설정 비교에서 그 두 줄만 빠졌다 — Manager 보고).
  - 구현자가 읽기로 확인한 결과는 다음과 같다: `git config --get-regexp '^branch\.feat/a234'` rc 1(항목 없음), `core.hooksPath` = `/mnt/D/Axipient/workspace/TossOS/.githooks` 로 바뀌지 않았다.

## 남은 위험

- **post-commit 모드(범위 밖)**: `.githooks/post-commit` 은 바꾸지 않았다. ext4 체크아웃(연결 worktree 등)에서 상대 `core.hooksPath` 를 쓰면 실행 비트가 없어 돌지 않는다. 그 모드를 100755 로 바꾸면 지금까지 안 돌던 훅이 돌기 시작하는 행동 변화이므로 별도 결정이 필요하다.
- **amend**: `git commit --amend` 는 지금 스테이징과 HEAD 의 차이만 본다. 이미 `--no-verify` 로 커밋된 change 의 경고는 메시지만 바꾸는 amend 나 무관한 파일을 더하는 amend 로 잡히지 않는다.
- **pre-commit 이 돌지 않는 경로**: 충돌 없는 merge · rebase · cherry-pick 으로 들어온 change 는 검사하지 않는다(git 이 pre-commit 을 부르지 않는다). 완료 게이트 ⑪ 이 닫는 change 를 strict 로 다시 본다.
- **CI**: openspec 이 없는 PATH(`/usr/bin:/bin`)에서는 20개 중 12개를 건너뛴다(`analysis/tdd/r1-green.txt` 「CI 모사」 — `OK (skipped=12)`). CI 에서 도는 것은 5 · 7 · 8 · 14 · 15 · 18 · 19 · `HookModeTest` 8개다. 진짜 CLI 판정(1~4 · 6 · 9~13 · 16 · 17)은 openspec 이 있는 워크스테이션에서만 잰다.
- **octopus**: merge 해결 커밋 판정은 첫 MERGE_HEAD 만 본다(`shortcut:` 주석). `merge --no-commit` octopus 에서는 대상이 넓어질 수 있다. 다만 넓어지는 쪽이라 경고를 놓치지는 않는다.
- **timeout**: `timeout 120` 이 실제로 걸리는지는 시험도 변이도 재지 않았다.
- **이름 규칙**: `[A-Za-z0-9._-]` 밖의 이름(한글 · 공백 등)을 가진 change 는 커밋할 수 없다. 저장소의 현재 change 이름은 모두 이 규칙 안이다(`openspec/changes/` 목록 기준, 2026-12-07).
