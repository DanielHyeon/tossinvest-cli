# a236 구현자 gstack 리뷰 (task 3.1)

- **Function Logic Map: not-applicable** — Go 파일 변경 0(`git diff --stat ce5b4ed3b..HEAD -- '*.go'` 0 줄; 생산 · 시험 diff 는 Python 실행기 `tools/sdd/run_python_suites.py`(신규) · 시험 `tools/sdd/test_run_python_suites.py`(신규) · Makefile `sdd-test` · README · 문서뿐). gate ⑤ `check_analysis.py` 실측 「required 0 function(s) — judged at HEAD 8f9bda372462」(2026-12-08 04:35 KST). 착지 기록 불가(`--record-landing` rc 1 「no `revision: current` evidence pins a landing」 — 고정 번들 0, `analysis/gate/record-landing.log`).

- 일시: 2026-12-08 · 대상: `ce5b4ed3b..1555c7971`(merge-base = origin/main `ce5b4ed3b`, fresh) · 수리 후 HEAD 는 아래 커밋들.
- 실행: gstack `/review` — core checklist + 전문 리뷰어 5(testing · maintainability · security · performance · simplification)
  + native adversarial 1 + red-team 1(DIFF_LINES 778 > 200). 범위 밖: data-migration · api-contract · design · state-machines(scope 신호 없음).
- Codex 외부 리뷰: **실행 안 함** — 위임 범위에 외부 전송 승인이 없음. archive · main 병합 전 외부 리뷰 1회는 Manager 몫(2026-12-07 규칙)으로 남김.
- Gate edits(`gstack-gate-diff`): listed 1 · eligible 0 · tagged 없음. `Makefile` 은 도구가 짝을 못 지어 unmatched — 손으로 읽음:
  손 목록 6줄 → 실행기 1줄(폴더 6 → 13, `analysis/verify.txt` 실측) + self-test 1줄 추가. 완화가 아니라 확대이므로 finding 아님.

## 고침

| # | 출처 · 신뢰도 | 내용 | 처분 |
|---|---|---|---|
| F1 | red-team · CRITICAL 8 | `TempRepo` 가 `os.environ` 을 통째로 물려받아, 연결 worktree 의 `git rebase -x` · 훅이 내보내는 `GIT_DIR` 이 있으면 `git -C <임시>` 도 **바깥 저장소 index 에 씀**(ceiling 무력). 2026-09-25 픽스처 사고와 같은 부류. | **고침** `62dc86069`: 상속 `GIT_*` 를 버림. 회귀 `test_9_inherited_git_env_cannot_reach_outer_repo` 를 먼저 써서 RED(`analysis/tdd/red-review-git-env.txt`: 바깥 임시 저장소 index 에 `a/test_a.py`) → GREEN. 실제 worktree index 는 전후 44791 항목으로 불변. |
| F2 | testing 9 + core | `test_6b`(git 밖)가 rc 1 · 머리 줄 없음만 단언 → git 실패 가드를 지워도 「검사 0」 가드가 rc 1 을 내 통과(형제 가드가 대신 막음). | **고침** `62dc86069`: `git ls-files 실패` 포함 · `검사 0` 불포함 단언. 변이 ⑥(git 실패 가드 삭제) 추가 → CAUGHT(`analysis/mutation/result.txt`). |

## 열림 — 허용 파일 밖(Manager 결정)

| # | 출처 | 내용 | 제안 |
|---|---|---|---|
| O1 | maintainability 9 | `tools/a151-…/README.md:5` · `tools/a152-…/README.md:5` · `tools/a153-…/README.md:3` 이 「저장소 게이트가 이 시험을 안 모음」이라 적음 — 이 change 뒤로 거짓(실측 확인). | 세 README 의 그 절을 지우거나 「`make sdd-test`(run_python_suites, a236)가 모음」으로. |
| O2 | red-team 5 | `.claude/CLAUDE.md` 하네스 주석의 「Python(`tools/**`)은 `make sdd-test` 의 해당 discover」 — 손 목록 줄이 없어져 가리킬 줄이 없음. | 「바뀐 폴더의 `python3 -m unittest discover -s <폴더> -p 'test_*.py'`(폴더 목록은 run_python_suites), 또는 `make sdd-test`」. 안전 부트스트랩 파일이라 사람 · Manager 가 고침. |
| O3 | adversarial #7 | `sdd-check-ci` 의 `compileall` 도 폴더를 손으로 나열(6곳) — auth-helper · a128~a153 도구의 시험이 import 안 하는 스크립트는 바이트 컴파일 검사 밖. 같은 손 목록 부류. | 별도 change. |

## 열림 — 설계 결정 · 오늘 저장소에 해당 파일 없음(Low, 막지 않음)

| # | 출처 | 내용 |
|---|---|---|
| A1 | adversarial #1 | 한 폴더 안에서 unittest 가 못 싣는 `test_*.py`(이름이 Python 식별자가 아님 · pytest 식 함수만)는 조용히 건너뛰고 rc 0(재현). D2 의 「시험 0 은 실패」는 폴더 단위일 뿐. 제안: `collect()` 에서 `Path(p).stem.isidentifier()` 아닌 파일을 실패로. 오늘 34 파일 모두 해당 없음. |
| A2 | adversarial #2 | 폴더의 시험이 전부 skip 이면 3.12 도 rc 0(`OK (skipped=N)`). 전부-skip 을 실패로 칠지 결정 필요. 오늘 skip 이 있는 폴더(logic-map · sdd)는 늘 도는 시험도 있음. |
| A3 | adversarial #3 | 저장소 루트에 `test_*.py` 가 생기면 후보가 `.` 이 되어 `discover -s .` 가 패키지(`__init__.py`)를 따라 `openspec/` 아래까지 돎(D4 우회, 재현). 제안: 후보 `.` 을 오류로. 오늘 루트 시험 · openspec 아래 `__init__.py` 없음. |
| A5 | adversarial #5 | 폴더별 timeout 없음 — 매달린 스위트가 게이트를 무기한 붙잡음(이전부터 같음, 이번에 7폴더가 더 들어옴). 넣으면 `TimeoutExpired` 는 `OSError` 가 아니므로 따로 처리. |

## 결함 아님 · 기록

- adversarial #4: D1 「게이트는 커밋될 것을 잰다」는 정확히는 「index 에 있는 경로를, 작업 트리 내용으로 돈다」. 추적되나 디스크에 없는 폴더는 `Start directory is not importable` rc 1 로 **시끄럽게** 실패(재현). design 문구 정정은 Manager 몫.
- adversarial #6: 실행기가 실패하면 make 가 뒤 줄(a128 self-test · `go test ./tools/logic-map`)을 안 돎 — make 의 기존 의미(이전에도 앞 줄 실패 시 `go test` 안 돎). a128 archive 때 경로 동시 수정은 D3 의 의도된 결합.
- security · performance · simplification: NO FINDINGS. security 는 새로 들어온 7폴더가 네트워크 · `~/.config/tossctl` · DB 에 닿지 않음을 grep 으로 확인(a145 · a147 은 오히려 네트워크 차단 가드).

## 남은 위험 · 미실행

- `/` 디스크가 100%(여유 17~35 MB; `/tmp/claude-1000` 72 GB · `~/.cache/go-build` 52 GB, 이 change 산출물 아님). 그래서 변이 하네스는 sparse 사본(Makefile · tools/sdd)으로 바꿔 다시 돌렸고, **`make sdd-test` 전체는 시험 수리(`62dc86069`) 뒤 다시 돌리지 않음** — `analysis/verify.txt` 는 수리 전 `c878c74ac`+작업트리 기준. 수리 뒤 실행한 것은 `tools/sdd` 의 이 시험 파일 10개(OK)와 변이 하네스(6/6 CAUGHT)뿐. task 3.2 에서 Manager 가 `make sdd-test` 를 직접 재실행할 것.

# Manager 독립 검증 (task 3.2) — 2026-12-08 04:19~04:21 KST, HEAD `62dc86069`

- 실행기 시험: `python3 -m unittest discover -s tools/sdd -p 'test_run_python_suites.py'` → 10 OK.
- `make sdd-test` 전체(수리 `62dc86069` 뒤 첫 실행, 구현자가 디스크 100% 로 못 돌린 것): rc 0 · 머리 줄 13 · 시험 869(폴더별 3~503) · 「Python 시험 폴더 13곳 모두 통과」 ·
  `self-test OK` · `go test ./tools/logic-map` ok · 91 s. 전문 `analysis/verify-manager.txt`. 같은 시각에 a233 변이 하네스 둘이 돌고 있었다(loadavg 6.9).
- 구현자 미커밋 4파일(`review.md` · `tasks.md` · `mutation/mutate.py` · `mutation/result.txt`): 0바이트 · 잘림 없음(`py_compile` 통과, 본문 끝까지 읽음).
- 독립 변이 7(구현자 ①~⑥ 과 다른 자리, 구현자 하네스의 사본 · 대조군 · 복원 단언 재사용 — `analysis/mutation/manager_mutate.py`, 결과 `manager-result.txt`): 대조군 GREEN, CAUGHT 4 · SURVIVED 3.

| # | 변이 | 판정 | 처분 |
|---|---|---|---|
| M1 | `ls-files` 에 `--others`(추적 안 된 파일도 후보) | CAUGHT(test_4 · test_6) | — |
| M2 | discover 의 `cwd=root` 삭제 | CAUGHT(test_1 · 2 · 4) | — |
| M3 | 인자 없을 때의 `ROOT` 를 `parents[1]`(= `tools/`) 로 | **SURVIVED** | **닫는다(3.3).** `make sdd-test` 가 타는 경로(인자 없음)를 시험이 한 번도 안 지난다 — test_7 은 시험 파일이 따로 계산한 `ROOT` 를 넘긴다. 이 변이에서 `git -C tools ls-files` 는 `tools/` 기준 상대 경로를 내고 cwd 도 `tools/` 라 그 아래 폴더는 돌고 `scripts` · `auth-helper/tests` 는 **rc 0 으로 조용히 빠진다** — 이 change 가 막으려는 부류. 제안: test_7 이 `run_python_suites.collect(run_python_suites.ROOT)` 를 부른다. |
| M4 | discover 패턴을 `*_test.py` 로 | CAUGHT(test_1 · 2 · 4) | — |
| M5 | 실패 요약을 찍고 rc 0 | CAUGHT(test_3 · test_5) | — |
| M6 | `openspec/` 제외를 접두 → 포함(`in`) | **SURVIVED** | **닫는다(3.3).** `tools/openspec/…` 같은 폴더가 조용히 빠지는 변이(오늘 그런 폴더 0). 제안: test_2 에 `openspec/` 가 중간에 든 통과 폴더를 두고 머리 줄 단언. |
| M7 | 폴더 중복 제거(set) 삭제 | **SURVIVED** | **닫는다(3.3, 값이 쌈).** 한 폴더에 시험 파일이 둘이면 그 폴더를 두 번 돈다(빠뜨리지는 않음 — 시간만). 제안: test_1 의 한 폴더에 파일 둘, 머리 줄 1회 단언. |

## 구현자 「열림」 의 Manager 처분

- O1(README 3곳): **이 change 에서 고친다(3.3)** — 이 change 가 그 문장을 거짓으로 만들었다.
- O2(`.claude/CLAUDE.md` 하네스 주석): **Manager 가 고침** — 「`make sdd-test` 의 해당 discover」 → 폴더별 discover 명령 + `make sdd-test`(실행기). SDD_SHARED 블록 밖 · 안전 규칙 변경 0 ·
  `python3 tools/sdd/check_agent_config_sync.py` rc 0. 사용자에게 보고함(2026-12-08).
- O3(`sdd-check-ci` 의 `compileall` 손 목록 6곳): 이 change 밖 — 별도 change 후보로 사용자에게 보고.
- A1 · A2 · A3 · A5(Low): 넣지 않는다 — 오늘 해당 파일 0 이고 전부 「돌았는데 통과」 가 아니라 「그런 모양이 생기면」 의 가정이다. A3(루트 `test_*.py` → 후보 `.`)만 생기면 D4 를 우회하므로 그때 고친다.
- adversarial #4: `design.md` D1 문구를 「index 에 있는 경로를 작업 트리 내용으로 돈다」 로 정정함.

## 남은 것

- 3.3 수리 → Manager 가 `manager_mutate.py` 재실행으로 7/7 확인. 3.4 외부 리뷰 1회(Codex). 그 뒤 4.1.
- 안 본 것: 새로 들어온 7 스위트의 반복 실행 안정성은 구현자 1회 + Manager 1회뿐(둘 다 rc 0).

# 외부 리뷰 1회 — Codex(task 3.4, 2026-12-08 04:25~04:28 KST, 대상 HEAD `3c9f844c5`)

- 실행: `codex exec -s read-only -C <scratchpad>/codex-a236/input --skip-git-repo-check --color never "<프롬프트>" </dev/null`(codex-cli 0.165.0), rc 0, 2분 25초.
  입력은 저장소 밖 scratchpad 의 한 폴더뿐 — `origin/main..HEAD` diff(실행기 · 시험 · `Makefile` · README 3 · `.claude/CLAUDE.md` 한 문장 `-U0`, hunk 머리의 함수 문맥 지움) + proposal · design · spec delta.
  `-C` 를 저장소가 아니라 그 폴더로 줘서 저장소의 다른 내용은 보내지 않았고, Codex 의 exec 3건도 전부 그 폴더 안이었다(출력 원문 51 · 414 · 564 행).
  프롬프트 `analysis/review/codex-external-review-prompt.txt` — 결론 없이 「조용히 빠지는 시험 폴더 · 실패가 rc 0 으로 보이는 경로 · 픽스처가 바깥 저장소를 건드리는 경로 · 실패할 수 없는 시험」 을 물음.
  출력 전문 `analysis/review/codex-external-review-2026-12-08.txt`.
- **한계:** 읽기 전용 샌드박스라 Codex 는 시험 · 픽스처를 하나도 못 돌렸다(메모리 안 탐침만). 그래서 실행기 쪽 발견은 `analysis/review/codex_repro.py`(임시 저장소, 실제 저장소는 읽기만)로
  재현했다 — 결과 `analysis/review/codex-repro-result.txt`(실제 저장소 index 44797 항목 전후 불변).
- Codex 판정: 오늘 13 폴더 모양에서 **P0 없음**. P1 4 · P2 3.

| # | Codex 등급 | 발견 | 재현 | 처분 |
|---|---|---|---|---|
| 1 | P1 | 실행기가 물려받은 `GIT_DIR` · `GIT_INDEX_FILE` 을 버리지 않아 다른 index 를 읽을 수 있음 | 실제로 생기는 모양(연결 worktree 의 `git rebase -x` 가 내보내는 자기 `GIT_DIR`)으로 실제 저장소 `collect`: 13곳 = 13곳, 같음 | **기각.** 다른 index 를 가리키는 `GIT_INDEX_FILE` 은 운영자의 명시 지정이고, 게이트의 다른 git 호출도 모두 같은 env 를 따른다 — 실행기만 버리면 오히려 판정이 갈린다. 픽스처 쪽(바깥 저장소 쓰기)은 test_9 가 이미 막음 |
| 2 | P1 | 추적되나 작업 트리에서 지운 실패 시험은, 같은 폴더에 통과 시험이 있으면 조용히 빠지고 rc 0 | **재현** rc 0(`== a` · `Ran 1 test`) | **Manager 결정으로 넘김.** 실행기 수정(추적 경로마다 파일 존재 단언)이 필요하고 design D1 · proposal 「거부하는 정상 입력」 이 바뀐다(`git rm` 전 지운 상태 · non-cone sparse 사본이 실패하게 됨). CI 체크아웃 · 커밋된 트리에는 해당 없음 |
| 3 | P1 | 이름이 Python 식별자가 아닌 `test_*.py`(예 `test_broken-name.py`)는 unittest 가 안 싣고, 같은 폴더 통과 시험 덕에 rc 0 | **재현** rc 0. 오늘 추적 `test_*.py` 35개 중 해당 0 | **기각(중복)** — 구현자 리뷰 A1 과 같은 발견이고 Manager 가 「오늘 0, 생기면 고침」 으로 이미 처분. 재현으로 처분 근거만 갱신 |
| 4 | P1 | 추적 폴더 안의 추적 안 된 시험도 돈다 — design D1 「추적되지 않은 시험 파일은 돌지 않는다」 와 다름. test_4 는 다른 폴더(`u/`)라 이 경우를 못 봄 | **재현** rc 1(추적 안 된 실패 시험이 돌아 실패) | **Manager 결정으로 넘김(문서).** 조용한 통과가 아니라 더 엄격한 쪽(시끄러운 실패)이다. D1 문구를 「추적 시험이 있는 폴더를 고르고, 그 폴더 안은 작업 트리 전체를 돈다」 로 고칠지 — design.md 는 이 task 의 허용 파일 밖 |
| 5 | P2 | `text=True` 가 경로 속 `\r` 을 `\n` 으로 바꿈 · 비 UTF-8 이름은 예외 | 오늘 추적 `test_*.py` 경로에 CR 0. 비 UTF-8 은 예외 → rc ≠ 0(시끄러움) | **기각** — 오늘 해당 0, 대부분 시끄러운 실패. 기록만 |
| 6 | P2 | test_1 은 머리 줄만 보는데 머리 줄은 실행 전에 찍힘 — 하위 폴더를 안 돌아도 통과 | **RED**: 변이 ⑧(머리 줄만 찍고 `/` 든 폴더는 건너뜀) SURVIVED(`analysis/tdd/red-codex.txt`) | **수리** `0d4634b83`: test_1 이 폴더마다 unittest 의 `Ran 2 tests in` · `Ran 1 test in` 을 단언 → ⑧ CAUGHT |
| 7 | P2 | test_7 은 `collect(ROOT)` 만 불러 `main()` 의 인자 없는 기본 경로 선택(`if args else ROOT`)을 안 지남 — `Path.cwd()` 로 바꿔도 통과 | **RED**: 변이 ⑦(`if args else Path.cwd()`) SURVIVED | **수리** `0d4634b83`: test_10 이 cwd 를 ROOT 밖 임시 폴더로 옮기고 `collect` 를 실패하게 mock 한 뒤 `main([])` → `collect` 가 실행기 `ROOT` 로 한 번 불림 단언(실제 스위트는 안 돎) → ⑦ CAUGHT |

- 수리 뒤 재실행(HEAD `0d4634b83`): 구현자 하네스 **8/8 CAUGHT**(①~⑧, `analysis/mutation/result.txt`) · Manager 하네스 **7/7 CAUGHT**(`manager-result.txt`), 원본 sha256 불변. 실행기 `run_python_suites.py` diff 0.
- Codex 가 「맞다」 고 본 것(검증 아님, 읽기): 후보 수집의 `parents[2]` · 루트 `test_*.py` 포함 · `-z` · 폴더별 별도 프로세스 · rc 5 와 신호 종료를 실패로 셈 · Makefile 레시피에 오류 무시 접두 · 파이프 없음 · TempRepo 의 GIT_* 제거.
- Codex 가 따로 적은 관찰: 전부 skip 인 폴더는 rc 0 — 구현자 리뷰 A2 와 같음(처분 그대로).
- 수리 뒤 `make sdd-test` 전체는 다시 돌리지 않았다 — 바뀐 것은 시험 파일 하나이고 그 파일은 11 OK(`python3 -m unittest discover -s tools/sdd -p 'test_run_python_suites.py'`).


# Manager 재검증 · 외부 리뷰 잔여 처분 (task 3.5) — 2026-12-08, HEAD `9454bd81c`

- 직접 재실행: 실행기 시험 `Ran 11 tests … OK` · `manager_mutate.py` `CAUGHT 7 / SURVIVED 0`(M3 · M6 · M7 닫힘) · `mutate.py` `CAUGHT 8 / SURVIVED 0`(①~⑧), 두 판 모두 대조군 rc 0 · 원본 sha256 불변.
- `85107e4b0..9454bd81c` 의 생산 쪽 diff: 실행기 0줄, 시험 파일 +26 −2, README 3곳 한 문장씩.
- 외부 리뷰 #2(추적되나 작업 트리에서 지운 시험 파일이, 같은 폴더에 다른 시험이 있으면 rc 0 으로 빠짐): **넣지 않는다 — 알려진 한계.**
  예전 손 목록(`discover -s <폴더>`)도 같은 동작이라 이 change 의 회귀가 아니다. 막는 가드(추적 경로마다 존재 단언)는 스테이징 전 삭제와
  sparse 사본(이 change 의 변이 하네스가 쓰는 모양 — test_7 이 `collect(ROOT)` 를 부른다)을 거절한다. design D1 에 한계로 적음.
- 외부 리뷰 #4(추적 폴더 안의 추적 안 된 시험도 돎): design D1 문구를 「추적은 폴더를 고르는 기준, 폴더 안은 작업 트리 전체」 로 정정. 동작은 더 엄격한 쪽이라 그대로.
- 외부 리뷰 #1 · #3 · #5 기각, #6 · #7 수리(`0d4634b83`)는 구현자 처분 그대로 받는다.
- 안 본 것: 3.4 수리 뒤 `make sdd-test` 전체는 다시 안 돌림(바뀐 것은 시험 파일 하나, 그 파일 11 OK). 종결 게이트가 전체를 돈다.


## 완료 게이트(4.1, 2026-12-08) — PASS(r2)

- HEAD `6361b8faf0c25331db938438ed590d51102171ec`(종결 준비 커밋, origin/main `ce5b4ed3b` 기준 0 뒤라 병합 없음), `make gate CHANGE=a236-sdd-test-runs-every-python-suite`.
- 게이트 전: `make sdd-infra`(.sdd/.venv 생성) rc 0 · `make sdd-sync` rc 0(`.codegraph/` 없어 init, 3,639 파일 · 62,441 노드 · 211,189 엣지, 「all indexes current」, `analysis/gate/sdd-sync.log`).
  그 로그를 worktree 안에 쓴 탓에 `check_index_freshness.py` 가 stale(rc 1) → 출력을 worktree 밖에 두고 `make sdd-sync` 한 번 더(「Already up to date」 · rc 0) → freshness rc 0. sync 뒤 HEAD 불변.
- **r1 — FAIL(⑦)**: 2026-12-08 04:38:12 → 05:09:56 KST, `make gate` rc 2(make 의 실패 코드). loadavg 시작 26.38 / 13.06 / 8.18, 중간 최고 1분 54.46(04:51), 끝 8.41 / 12.10 / 22.21(20 코어, 병행 변이 세션).
  ①~⑥ OK, ⑦ `make test` 에서 실패 하나뿐: `--- FAIL: TestMaximumAttributionGenerationIntegrityScanMeetsP95Target (57.39s)` ·
  `attribution_persistence_test.go:50: 10k-row attribution integrity scan p95=4.166055856s target<=2s`(runs 1.23 s ~ 4.94 s) · `FAIL github.com/JungHoonGhae/tossinvest-cli/internal/performance 129.166s`. 원문 `analysis/gate/gate-r1.log`.
  판별(05:10:16, load 7.70): `go test -count=1 -v -run 'TestMaximumAttributionGenerationIntegrityScanMeetsP95Target$' ./internal/performance` → PASS, p95=594.428679ms(runs 0.52 s ~ 0.61 s), rc 0
  (`analysis/gate/perf-rerun-after-r1.txt`). 벽시계 p95 시험이 부하에 7배 느려진 것 — 이 change 의 diff(Go 0)와 무관. 코드 수정 없이 게이트만 한 번 다시 돌림.
- **r2 — PASS**: 2026-12-08 05:10:48 → 05:57:36 KST(약 47분), 같은 HEAD, **`GATE_RC=0`**. loadavg 시작 7.16 / 11.15 / 21.35, 끝 4.19 / 5.44 / 8.10.
  ⑦ 에서 `ok github.com/JungHoonGhae/tossinvest-cli/internal/performance 35.851s`. ⑥ 안 `make sdd-test`: `== ` 머리 줄 13 · unittest 합계 870 · `self-test OK`.
- 단계 결과 줄(r2 원문, `analysis/gate/gate-r2.log`):
  - ① `OK: openspec/changes/a236-sdd-test-runs-every-python-suite/tasks.md`
  - ② `OK: 미완료 태스크 0건`
  - ③ `OK: 짝 선언 없음 — 이 change 는 혼자 배포한다`
  - ④ `OK: openspec/changes/a236-sdd-test-runs-every-python-suite/review.md`
  - ⑤ `[logic-map] … required 0 function(s) — judged at HEAD 6361b8faf0c2` · `evidence complete or diff-proven exempt` · `OK: Function Logic Map`
  - ⑥ `OK: make sdd-check`
  - ⑦ `OK: make test`
  - ⑧ `OK: make test-seams`
  - ⑨ `OK: make test-race`
  - ⑩ `OK: make vet`
  - ⑪ `(가) OK: a236-sdd-test-runs-every-python-suite strict valid` · `(나) OK: 저장소 전체(strict 없음) 오류 0` · `advisory — 판정 아님: 저장소 전체 strict 5 passed, 48 failed (53 items) — 목록: make validate` · `OK: openspec validate`
  - `GATE PASS: a236-sdd-test-runs-every-python-suite`
- 4.2 는 체크박스 없는 줄로 바꿈(archive 뒤 Manager main 병합 — 이 change 의 gate 밖, a234 5.2 선례). 그대로 두면 ② 가 미완료 1건으로 실패.
- CI 없음(의도된 상태 — 워크플로는 사용자가 끈 상태, 기다리거나 켜지 않음).

## main 병합 · CI 기록(Manager, 2026-12-08)

- 병합 전 사용자 확인: 「새로 시작한 작업 있나」 → 답 「1」(없음), 2026-12-08.
- main 병합: `49b95e15f`(`--no-ff`, 부모 `ce5b4ed3b` · `c3436b9be`), push 2026-12-08(`ce5b4ed3b..49b95e15f`, rc 0). 병합 결과 트리는 브랜치 끝 `c3436b9be` 와 같다(tree `7927a8eb6…` 둘 다) —
  브랜치가 `origin/main` 을 이미 품고 있었고(0 뒤 · 17 앞) 그 사이 main 은 움직이지 않았다. 게이트를 돈 HEAD `6361b8faf` 뒤의 두 커밋은 게이트 기록 · archive(`openspec/` · `docs/pm/`)다.
- 병합 전 Manager 재확인: `analysis/gate/gate-r2.log` 의 11단계 `OK:` 줄과 `GATE PASS` 줄 · 아카이브 `tasks.md` 미체크 0 · 작업 트리 깨끗함. r1 실패(부하 중 성능 시험 p95 4.17s > 2s, a236 Go 변경 0)와 r2 PASS 는 위 「완료 게이트」 절 그대로.
- **CI 없음(의도된 상태).** 실측(2026-12-08, `gh workflow list -R DanielHyeon/tossinvest-cli --all`): 워크플로 일곱(`CI` · `Daily Monitor` · `Release` · `Sponsors` · `star-history` · `Stats` · `WTS API Monitor`)이 전부 `disabled_manually`.
  `gh run list --commit 49b95e15f…` → 빈 목록(run 0). 사용자 결정(2026-12-07): Actions 를 쓰지 않는다 — 기다리지도 켜지도 않았다. 이 change 는 로컬 완료 게이트(`GATE_RC=0`)로 닫는다.
