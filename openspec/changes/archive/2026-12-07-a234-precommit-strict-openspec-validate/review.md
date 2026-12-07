# Review — a234

- **Function Logic Map: not-applicable** — 기존 Go 함수 본문 변경 0(`git diff --stat 559babdd7..HEAD -- '*.go'` 빈 출력). 바꾼 것은 sh 훅 · Python 시험 · 하네스 · 문서뿐이고 `tools/logic-map` 은 Go 전용. gate ⑤ `check_analysis.py` 실측 「required 0 function(s) — judged at HEAD 6f6392df7e92」. 착지 기록 불가(`--record-landing` rc 1 「no `revision: current` evidence pins a landing」 — 고정 번들 0).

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

## gstack 리뷰 r2

- 실행: 구현자(Opus)가 2026-12-07 에 gstack `review` 스킬을 범위 `eab7096b1..43992063b`(diff 1,771줄, `.txt` 빼면 927줄)로 돌렸다.
  REVIEW_START `9c479513-6ba4-4019-bf90-823b921bdad2`, 적대 패스 PASS_START `1e57dd30-5566-4f0f-983b-8d117cbb3086`.
- 전문가: testing · maintainability · security · performance · simplification. 이어서 red team 과 적대 패스(네이티브 서브에이전트)를 돌렸다.
  performance · simplification 발견은 아래 표에 합쳤다(따로 처분할 것 없음).
- 돌리지 않은 것:
  - Codex 외부 리뷰(외부 전송 0).
  - GBrain 동기화(TossOS 규칙).
  - gstack 업그레이드(1.98 → 1.109 안내를 무시함).
  - PR 생성 · push.
  - 탐색 QA 단계 전체.
- RED 출력:
  - `analysis/tdd/r2-red.txt`: 시험 20~23 을 r1 훅에 돌린 결과. 20 은 이미 통과(고정용), 21 · 22 · 23 은 실패.
  - `r2-red-b.txt`: 시험 24~26, 셋 다 실패.
  - `r2-red-c.txt`: 시험 27 을 r1 훅과 LC_ALL=C 를 뺀 r2 훅에 돌림. 둘 다 실패.
- GREEN: `r2-green.txt` 28개 OK. CI 모사에서는 `OK (skipped=13)`.
- 변이: `analysis/mutation/mutation-r2.txt`. CAUGHT 23, SURVIVED-동등 4(R-nit · X2 · X3 · X4, 데모 첨부), 판정 실패 0.
  무변이 대조군은 GREEN 이고 건너뜀 0 이다.

| # | 출처 | 발견 | 처분 | 무엇을 했나 | 시험 · 변이 | 커밋 |
| --- | --- | --- | --- | --- | --- | --- |
| G1 | testing | change 를 안 건드린 커밋에서 기억 검사가 실패할 때, 대상 0 조기 종료(`exit "$status"`)를 고정하는 시험이 없음 | 고침(시험만) | 훅은 이미 맞음 | 20. 변이 R2-G1(`exit 0`) CAUGHT(20) | `c19700226` · `9349ed8be` |
| G2 | security · 적대 F1 | `openspec/changes/<id>` 자체가 symlink 면 id 가 안 잡혀 조용히 통과함. `openspec/changes` 를 통째로 symlink 로 바꾸면 change 가 「archive 로 옮긴 원본」 처럼 빠짐. gitlink 도 같음 | 고침 | id 추출에서 끝 `/` 요구를 뺌. 인덱스 조회와 꺼낼 대상도 끝 `/` 없이 함. 모드 120000 · 160000 이면 거절. 스테이징 경로에 `openspec` · `openspec/changes` 자체가 있으면 거절 | 21 · 24 · 25. 변이 R2-G2a · R2-G2b(21), R2-G2c(24), R2-G2d(25), R-m3(18 · 21 · 25) 모두 CAUGHT | `ff6cec840` |
| G3 | 적대 F2 | UTF-8 로캘의 sed 가 UTF-8 아닌 바이트가 든 줄을 버려 그 change 가 조용히 빠짐 | 고침 | id 추출 `sed` 와 `sort -u` 를 `LC_ALL=C` 로 돌림 | 22(id 안 바이트) · 27(정상 id 의 change 안 파일 이름의 바이트). 변이 R2-G3 CAUGHT(27) | `ff6cec840` · `d63b4edb9` |
| G4 | red team(심각, 확신 8) | 충돌 merge 에서 남의 경고 change 가 **자동 병합**되면(두 부모 모두와 다름) r1 의 교집합이 그 change 를 대상으로 잡아 해결 커밋을 막음(a166 같은 실제 경우) | 고침 | MERGE_HEAD 가 있으면 대상을 `git merge-tree --write-tree HEAD MERGE_HEAD` 의 자동 병합 트리와 다른 경로로 좁힘(사람이 해결하며 만든 변경). merge-tree 가 트리를 못 내면 좁히지 않고 전부 검증함 | 11 · 12 · 23 · 26. 변이 R-M2(11 · 23), R2-G4(r1 교집합으로 되돌림 → 23), R2-G4b · R2-G4c(26) CAUGHT | `ff6cec840` |
| G5 | 적대 F3 | `merge --squash` 뒤 커밋은 좁혀지지 않음 | 문서 | MERGE_HEAD 가 없어 들어온 change 를 전부 검증함(실측 훅 1회, MERGE_HEAD 없음). 더 많이 검증하는 쪽이라 고치지 않음. WORKFLOW 에 적음 | `analysis/measurements/r2-hook-calls.txt` | `3b92cdee8` |
| G6 | 적대 F4 | 충돌 rebase 를 `--continue` 로 이으면 pre-commit 이 돌지 않음. 충돌 cherry-pick 은 1회 돎 | 문서 | 실측으로 확인함(git 2.43: 충돌 rebase 0회 · 충돌 cherry-pick 1회 · squash 1회). WORKFLOW 문장을 고침 | `measure_r2_hook_calls.sh` · `r2-hook-calls.txt` | `3b92cdee8` |
| G7 | 적대 F5 | Ctrl-C 로 끊으면 `timeout` 이 자기 프로세스 그룹에서 돌린 openspec 이 고아로 남을 수 있음 | 문서(INVESTIGATE) | 판정에는 영향이 없음(커밋은 이미 중단됨). `timeout --foreground` 는 재지 않은 변경이라 넣지 않음 → 남은 위험 | — | 이 커밋 |
| G8 | 적대 F6 | 경로 단위로 좁히므로, 파일마다 한 부모와 같은 change(파일 A 는 ours, 파일 B 는 theirs)는 합쳐진 상태가 검증되지 않음 | 문서 | 자동 병합 트리 기준(G4)에서도 같음 → 남은 위험. 닫는 change 는 완료 게이트 ⑪ 이 strict 로 다시 봄 | — | 이 커밋 |
| G9 | red team | 설치(main 병합) 직후 a166 같은 경고 change 를 건드리는 커밋이 막힘 | 문서 · Manager 결정 | 5.0 · 5.2 조건 그대로. 설치 시점은 Manager · 사람이 정함 | — | — |
| G10 | red team(확신 4) | `openspec/config.yaml` · 스키마 파일은 꺼내지 않음 — 그 파일이 판정에 영향을 주면 커밋될 트리와 다르게 판정될 수 있음 | 문서 | 남은 위험. 2.1 실측에서 꺼낸 범위(대상 change + `openspec/specs/`)로 실제 change 판정이 저장소 뿌리와 같았음 | — | 이 커밋 |
| G11 | maintainability | design.md D1 · D2 · D5 가 3.2 판에 머묾(`-z` 입력, 끝 `/` 추출, 시험 1~9) | 고침(문서) | D1 · D2 · D5 를 현재 훅과 시험 1~27 에 맞춤 | — | `3b92cdee8` |
| G12 | maintainability | `run_mutations.py` 의 죽은 변수 `T` | 고침 | 지움 | — | `9349ed8be` |
| Gate | gate scan RH-14 | 시험 · 하네스의 `git commit --no-verify` 2곳(`run_mutations.py` · `test_precommit_openspec.py`) | **open**(사람 결정) | 권고 B(유지 — 사유 있음). 둘 다 임시 저장소에서 시험 전제를 커밋할 때만 쓰고, 실제 게이트를 우회하지 않음(`commit_base` · `demo`). 사람 결정 전까지 open | — | — |

### r2 로 바뀐 동작(행동 변화)

- 충돌 merge 해결 커밋은 r1 의 「두 부모 모두와 다른 경로」 대신 「자동 병합 결과와 다른 경로」 만 본다.
  그래서 자동 병합된 파일은 이제 대상이 아니다. 해결하며 사람이 고친 파일만 대상이다.
- `openspec/changes/` 바로 아래의 일반 파일(예: `openspec/changes/README.md`)도 이제 id 로 잡힌다.
  openspec 이 「change 아님」 으로 실패하므로 그 커밋은 막힌다. 저장소에는 지금 그런 파일이 없다(`awk -F/ 'NF==3'` 결과 0).
  임시 저장소 실측: `openspec validate … -- README.md` 가 rc 1 을 냈고, 훅 rc 도 1 이었다.
- merge 해결 커밋마다 `git merge-tree --write-tree` 가 자동 병합 트리 객체를 저장소 객체 DB 에 쓴다.
  참조되지 않으므로 `git gc` 가 지운다.

### r2 남은 위험(위 r1 「남은 위험」 에 더함)

- **CI**: openspec 이 없는 PATH 에서는 28개 중 13개를 건너뛴다(`r2-green.txt` 의 CI 모사).
  r2 에서 추가한 시험 가운데 CI 에서 도는 것은 20 · 21 · 22 · 24 · 25 · 26 · 27 이다. 이 시험들은 가짜 openspec 으로 잰다.
  23 은 진짜 CLI 가 필요하다.
- **충돌 rebase**: `rebase --continue` 로 이은 커밋은 검사하지 않는다(G6 실측 0회).
- **합쳐진 상태(G8)**: change 의 파일이 각각 한쪽 부모와 같으면 merge 결과의 조합은 검증하지 않는다.
- **Ctrl-C(G7)**: 끊긴 openspec 이 고아로 남을 수 있다(미재현).
- **config · 스키마(G10)**: `openspec/config.yaml` · 스키마는 꺼내지 않는다.
- **octopus**: 첫 MERGE_HEAD 만 본다. merge-tree 도 두 갈래로만 돌린다(`shortcut:`).
- **`sort -u` 의 LC_ALL=C**: 이 부분만 변이로 재지 않았다. id 는 이름 규칙(ASCII) 안에서만 쓰이므로, 정렬 로캘이 판정에 닿는 경로를 찾지 못했다.

## Manager 독립 검증 r3 (tasks 4.3, 2026-12-07, HEAD 940c11269 → 이 기록 커밋)

원문은 `analysis/verify/4.3-*.txt`. 구현자 주장을 다시 돌려 확인함.

| 확인 | 결과 |
|---|---|
| 자체 시험 `python3 -m unittest -v tools/sdd/test_precommit_openspec.py` | rc 0, Ran 28, OK |
| `openspec validate a234-… --strict --no-interactive`(파이프 없음) | rc 0, is valid |
| 변이 하네스 재실행(`run_mutations.py`) | rc 0, 대조군 rc 0 · 실패 0 · 건너뜀 0, CAUGHT 23 · SURVIVED-동등 4(R-nit · X2 · X3 · X4) · 판정 실패 0. 실행 전후 훅 blob 같음, `/tmp/a234-mut-*` 잔여 0 |
| 훅 모드 | 인덱스 · HEAD 둘 다 100755(blob 35928d28) |
| 끝에서 끝(버릴 저장소: HEAD 의 `.githooks` · `scripts/memory_index.py` · `docs/memory` · `openspec/specs` · a087 · a234 만 꺼냄, `core.hooksPath=.githooks`, 진짜 기억 검사 · 진짜 openspec 1.16.0) | a087 을 건드린 커밋 **rc 1 · HEAD 그대로**(경고 전문 출력) / a234 를 건드린 커밋 rc 0 / README 만 바꾼 커밋 rc 0 · openspec 줄 없음 |
| primary 체크아웃 | `git status -- .githooks` 변경 0, `.githooks` 마지막 커밋 b12669558(2026-07-27) 그대로 |
| `.git/config` | `core.hooksPath` = `/mnt/D/Axipient/workspace/TossOS/.githooks` 그대로, `branch.feat/a234*` 항목 없음(rc 1). Manager 가 06:15 에 쓴 추적 두 줄은 사람 승인 뒤 `--unset-upstream` 으로 지움(전후 `branch.*` 비교에서 그 두 줄만 빠짐) |
| a233 | a233 브랜치에 a234 커밋 0(`merge-base --is-ancestor eab7096b1` 거짓). a233 worktree 파일 쓰기 0 은 Manager 가 HANDOFF.md 한 건(246196a24, a234 와 무관)만 썼다는 것까지 — 그 밖은 커밋 기록으로만 확인 |

판정: 4.3 통과. 남은 것은 5.0(tossos-0b 로트 종료 보고) → 6.1 종결(main 병합 = 설치) → 5.2(설치 직후 실제 차단 실측).

남은 위험(이 검증이 못 본 것):
- 끝에서 끝 저장소에서 `post-commit` 은 100644 라 「ignored」 힌트가 났다. 범위 밖으로 둠(r1 처분).
- `timeout 120` 실발동 · Ctrl-C 고아 · 충돌 rebase 무검사는 r1/r2 남은 위험 그대로.
- gate RH-14(시험 픽스처의 `--no-verify` 2곳)는 사람 결정 대기.
- 끝에서 끝 버릴 저장소 `scratchpad/v43-e2e-918350` 은 작업 디렉터리 삭제 안전 검사에 걸려 지우지 못함(세션 scratchpad 안, 저장소 밖).

## 사용자 결정 — RH-14 유지 + 조건 (2026-12-07)

| 항목 | 처분 | 무엇을 했나 | 확인 | 커밋 |
| --- | --- | --- | --- | --- |
| gate RH-14: 시험 · 하네스의 `--no-verify` | **유지(사용자 결정)**, 조건 2개 | (1) `--no-verify` 커밋을 파일마다 한 자리로 모음: 시험은 `Repo.commit_base`(init 커밋도 이것을 씀), 하네스는 `fixture_commit`. 그 앞에 가드를 둠 — 대상 저장소의 resolve 한 절대경로가 그 시험 · 데모가 만든 임시 루트 아래가 아니면 git 을 부르기 전에 `AssertionError`. 하네스는 시작할 때 `check_guard()` 로 가드를 스스로 확인함(존재하지 않는 밖 경로 → `AssertionError`). (2) 두 자리에 한글 이유 주석 「경고가 이미 있는 상태를 시험 전제로 만들기 위해 훅을 건너뜀 — 임시 저장소 전용」 | 시험 28: 밖 경로 → `AssertionError`, mock 한 `git` 호출 0회. RED `analysis/tdd/r3-red.txt`(rc 1, 「AssertionError not raised」) → GREEN `r3-green.txt` 29개 OK · CI 모사 `OK (skipped=13)`. 변이 `mutation-r3.txt`: CAUGHT 23 · SURVIVED-동등 4 · 판정 실패 0(데모도 가드를 거친 커밋으로 돎). `make sdd-test` rc 0, strict validate rc 0 | `47104af1b` |
| 문서: 훅의 성격 | 문서 | proposal What Changes 와 WORKFLOW a234 줄에 적음: 「훅은 잊지 않게 하는 장치이지 강제 장치가 아니다. `rebase --continue` · 충돌 없는 merge · cherry-pick 일부 · amend · `--no-verify` 로 우회될 수 있고, 한 번 우회된 것은 실패가 아니라 정상 동작이다」 | — | 이 커밋 |
| 미결 | 문서 | tasks.md 「## 미결(이 change 에서 구현하지 않음)」 절을 체크박스 없이 만듦(gate 2단계 정규식 `^ {0,3}- \[ \]` 에 안 걸림): (a) 같은 strict 검사를 CI 에 다는 것, (b) `timeout 120` 실발동 미측정 | — | 이 커밋 |

## 설치 순서 기록(2026-12-07, Manager)

- 08:33 KST: Manager 가 a234 를 main 에 병합(`5a2ac1aa9`)해 설치했다. 근거는 tossos-0b 의 「로트 셋(1a · 2a 후속 · 3) 종료, 지금 돌고 있는 구현 에이전트 0」 보고였고, 병합 직전 tossos-0b 에 알렸다.
- 그 무렵 a233 2b 파서 작업(`/home/daniel/tossos-work/a233-lot2`)은 **이미 시작돼 있었다**. Manager 는 병합 전에 「지금 새로 시작한 작업이 있나」 를 다시 묻지 않았다.
- 「훅 설치는 2b 파서 작업이 끝난 뒤로 미루라」 는 사용자 지시는 tossos-0b 세션에 **설치(08:33) 뒤**인 08:3x 에 도착했다(정확한 분은 미확인). 미룰 수 없는 시점이었다.
- 결과: 2b 의 a233 은 strict rc 0 이라 막히지 않았다. 차단은 Manager(`install-verify-2026-12-07.txt`)와 tossos-0b(a233-lot3 detached `e511ec36d`, a087 커밋 rc 1)가 따로 확인했다.
  사용자 결정(2026-12-07): 되돌리지 않고 그대로 둔다. 2b 도중 strict 에 걸리면 `--no-verify` 로 넘기지 말고 멈춰서 보고한다.
