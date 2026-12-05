# a212 review

## 리뷰 등급과 not-applicable 사유 (2026-12-02, 구현자)

- **Function Logic Map: not-applicable** — 기존 Go 함수 본문 변경 0(Go diff 0). gate ⑤ 의 required 0.
  바꾸는 함수는 Python(`sdd_sync.sync` · `refresh_indexes.refresh`)이고 분기 주장은 문서 근거가 아니라 시험으로 고정한다.
- **변이 원장: not-applicable** — `docs/WORKFLOW.md` 「비례 원칙」: 도구 변경, High-risk 경로 · 게이트 판정 불변
  (`sdd-sync` 의 incomplete 판정에서 CGC 몫만 플래그로 빠진다 — `make gate` · `check_analysis` 판정 불변).
  대신 플래그 off/on × 두 자리 시험이 RED 를 먼저 보이고 GREEN 이 된다(`analysis/red.out.txt` · `analysis/green.out.txt`).
- **다중 적대 리뷰: not-applicable** — 같은 비례 원칙. 사용자 standing 지시(2026-11-28)에 따른 구현자별 적대적 리뷰 1 회 · gstack 리뷰 1 회는 Manager 가 진행한다(task 5.1).
- **CodeGraphContext(4·5단계): not-applicable** — CGC 미가동(2026-12-02, 「CodeGraphContext 현재 상태」). CodeGraph · 현재 HEAD 대조는 아래 Pre-Edit 에.
- **proposal-freeze 리뷰:** 경량 — `openspec validate --strict` + 작성자 셀프 검토 + Manager 검증(도구 등급).

## Pre-Edit 선언

- 대상: `tools/sdd/sdd_sync.py` `sync()` 의 CGC 블록(줄 162-190), `tools/sdd-history/refresh_indexes.py` `refresh()` 의 cgc 줄(176).
- 호출자(현재 HEAD `rg`): `sync()` ← `sdd_sync.main()`(`make sdd-sync` · `sdd-sync-full`), `refresh()` ← `refresh_indexes.run_worker()`
  ← `schedule()` ← `agent_save_hook.py` · `git_commit_event.py`(post-commit).
- 바꾸지 않는 것: `sdd_doctor` 의 `codegraphcontext --help` 탐침 명령 자체, `check_index_freshness` 의 CGC advisory 경고, codegraph · GBrain 단계, 훅 등록.
  (2차 정정: doctor 의 **판정**은 바뀌었다 — CLI 가 없으면 FAIL rc 1 → WARN rc 0, 아래 수정 라운드 P3-4.)
- 불변식: 플래그 `1` 이면 이전 명령 · 순서 · 실패 처리 그대로. 플래그 없음이면 cgc 프로세스 0.
- 설정 · DB · journal 변경: 없음. rollback: 커밋 revert.
- 안전 불변식 §0: 주문 · 토글 · 계좌 경로 무관 — 통과.

## 선택한 시험과 이유 · 미실행 범위

- `python3 -m unittest discover -s tools/sdd -p 'test_*.py'` — `sdd_sync` 시험과 `test_workflow_contract`(WORKFLOW 문구 계약)가 여기 있다.
- `python3 -m unittest discover -s tools/sdd-history -p 'test_*.py'` — `refresh_indexes` 시험.
- `python3 tools/sdd/check_agent_config_sync.py` — 에이전트 설정 정본 동기.
- 미실행: `make test` · `make sdd-check` · `make sdd-sync`(실제 cgc 를 부르지 않기 위해, 그리고 전체 범위) · `make gate`(사용자 명시 요청 없음) · Go 시험(Go diff 0).

## 구현 · 검증 기록 (2026-12-02, 구현자)

| 항목 | 원문 | 결과 |
|---|---|---|
| RED(생산 편집 전, 시험만) | `analysis/red.out.txt` | `tools/sdd` 118 중 FAIL 7(새 off 시험: 미설정 · `0` · 빈 값 · `yes` · `true` · `" 1"` 여섯 subTest + missing CLI 1) rc 1, `tools/sdd-history` 48 중 FAIL 4(refresh off 네 subTest) rc 1. on 시험 · 기존 시험은 그때 이미 통과(이전 동작 보존을 잼) |
| GREEN | `analysis/green.out.txt` | `tools/sdd` 118 OK rc 0, `tools/sdd-history` 48 OK rc 0, `check_agent_config_sync.py` rc 0. 첫 GREEN 판에서 `test_sdd_doctor.test_sync_reports_all_missing_indexers` 가 FAIL — CGC 를 켠 이전 동작을 재던 시험이라 플래그 `1` 로 고정 후 재실행(기록에 적음) |
| 호출 자리 전수 | `analysis/call-sites.txt` | 쓰기 자리 둘(refresh_indexes:178, sdd_sync:174-193) 모두 플래그 안. 그 밖은 `sdd_doctor --help`(읽기) · 이름 · 권한 문자열. Makefile · .githooks · .github · scripts 0 |
| WORKFLOW 문구 | `python3 -m unittest tools.sdd.test_workflow_contract` | 4 OK |
| Go diff | `git diff --stat bb3a0dd9c -- '*.go'` | 0 |

## 남은 위험 · 판단

- `TOSSOS_CGC_ENABLED` 는 정확히 `"1"` 만 켬이다(`" 1"` · `true` 도 끔, 시험 고정). 기존 `TOSSOS_CONTEXT_GRAPH_SYNC` · `TOSSOS_TYPEDB_SYNC` 관례와 같다.
- 「Full SDD 권위 계층」(SHALL 순서)은 본문이 길어 MODIFIED 로 옮기지 않았다. 그 순서에도 CGC 선택성이 적용된다는 문장은
  2차부터 ADDED 요구사항 「CodeGraphContext 는 선택이고 TossOS 도구는 기본으로 부르지 않는다」 본문에 있다(MODIFIED 「완전한 실행」에는 순서 목록 안 「(선택 …)」만).
- `.claude/CLAUDE.md` · 루트 `CLAUDE.md` 의 SDD 순서 문장(「CodeGraphContext 보조 문맥」)은 이 change 에서 고치지 않았다(미러 동기 범위 밖, 계약에 없음).

## 적대적 리뷰 수정 라운드 (2026-12-02, 구현자 — Manager 지시 P2-1 · P2-2 · P3-1~5)

| 항목 | 전 | 후 | 근거 |
|---|---|---|---|
| P2-1 체크아웃 단위 | WORKFLOW 에 없음 | 「기본 끔은 체크아웃 단위 — 옛 worktree 는 여전히 cgc 를 부름, merge 또는 정리」 | worktree 는 지우지 않음(Manager 가 사용자에게) |
| P2-2 자동 허용 | `.claude/settings.json` 에 `Bash(codegraphcontext stats *)` · `Bash(codegraphcontext report *)` | 두 줄 제거 | `check_agent_config_sync.py:104-113` 은 넓은 자동 허용 **금지** 목록이라 제거와 충돌 없음, rc 0. `.codex/` 에 codegraphcontext 0건 |
| P3-1 spec | MODIFIED 하나(본문 802 자) | MODIFIED(순서 목록 안 「(선택 …)」, 403 자) + ADDED(도구 계약 · 두 순서 적용 · 시나리오 4, 341 자) | strict valid |
| P3-2 시험 | 끔 + `--full` 갈래 · `true`/`" 1"`/`"1 "`(refresh) 미시험 | 시험 추가 | `analysis/mutants-round2.txt`: M1(`and not full`) · M2(`.strip()`) · M3(`in ("1","true")`) 셋 모두 1차 시험 OK(생존) · 2차 시험 FAIL(3 · 2 · 1 건), 무변이 대조군 OK |
| P3-3 worker 환경 | 없음 | 「켠 경우 worker 는 락을 먼저 잡은 프로세스의 환경으로 큐 전체 처리 — 모든 세션에서 같게」 | `schedule` 은 락을 못 잡으면 큐에만 넣고 끝남, `run_worker` 가 남은 큐를 자기 환경으로 처리 |
| P3-4 doctor | `codegraphcontext` 가 없으면 FAIL, rc 1 | `required: False` → WARN, rc 판정에서 제외(다른 도구는 그대로 필수) | RED: 122 중 FAIL 2(`None is not False` · `1 != 0`) → GREEN 122 OK |
| P3-5 문구 | 「CLI 로만 쓴다(…)」 | 「CLI 로만 쓰며 …, a212 부터는 `TOSSOS_CGC_ENABLED=1` 일 때만 부른다」 | — |

- 2차 GREEN(`analysis/green-round2.out.txt`): `tools/sdd` 122 OK · `tools/sdd-history` 48 OK · `test_workflow_contract` 4 OK · `check_agent_config_sync` rc 0 · tracker `--check` rc 0 · strict valid.
- 미실행: 실제 `make sdd-doctor`(내부에서 `codegraphcontext --help` 를 부르므로 cgc 실행 금지 규칙에 따라 돌리지 않음), `make sdd-check` · `make gate` · 전체 시험.
- doctor 의 gbrain 항목은 건드리지 않음(a214).

## gstack 리뷰 (2026-12-02, 판정 mergeable) — 처분

| # | 지적 | 처분 |
|---|---|---|
| 1 | `proposal.md` Impact 의 영향 파일 · 행동 변화가 2차 변경(doctor · settings.json · 시험 세 파일)을 빠뜨림 | 고침(이번 커밋) |
| 2 | `review.md` 의 「남은 위험」(권위 계층 문장 위치)과 Pre-Edit 「바꾸지 않는 것: sdd_doctor」가 2차 뒤 낡음 | 고침(이번 커밋) |
| 3 | 플래그를 켜면 stats 의 rc≠0 이면 무엇이든(Kùzu 잠금 오류 포함) 전체 `codegraphcontext index .` 로 넘어감(`sdd_sync.py:185-189`, `test_with_the_flag_a_failed_stats_still_falls_back_to_index` 가 그 동작을 고정) | **플래그를 켜기 전 선행 조건(후속 change, 사용자 결정)** — a212 는 켬 동작을 이전 그대로 둔다는 계약이라 손대지 않음. WORKFLOW 복구 항목에 적음 |
| 4 | `OPTIONAL_TOOLS` 는 플래그를 보지 않아, 플래그를 켰는데 CLI 가 없으면 doctor 는 통과하고 sdd-sync 는 `codegraphcontext missing` 으로 실패 | **플래그를 켜기 전 선행 조건(후속 change, 사용자 결정)** — WORKFLOW 복구 항목에 적음 |
| 5 | spec ADDED 의 MUST NOT 주체가 「TossOS 도구」로 넓어 doctor `--help` 와 겹치고, doctor WARN 계약이 시나리오에만 있음 | 고침(이번 커밋) — 주체를 색인 갱신 경로(저장 훅 · post-commit · `make sdd-sync`)로 좁히고 doctor 문장을 본문으로 |
| 6 | 루트 `CLAUDE.md` · `AGENTS.md` · `.claude/CLAUDE.md` 의 SDD 순서 문구가 CGC 를 필수처럼 적음 | CLAUDE.md 재구성 change 로 넘김(이 change 범위 밖) |

## Manager 독립 검증 (2026-12-02, task 5.2)

- `f44a2eb5b`(main 병합) 전에 Manager 가 직접 실행: `tools/sdd` 122 OK · `tools/sdd-history` 48 OK · `check_agent_config_sync.py` rc 0 ·
  `openspec validate a212-cgc-writes-off --strict` valid · Go diff 0. 이 결과를 근거로 main 병합.

## 완료 게이트 (2026-12-02, 사용자 「a212·a213 게이트 승인」 — a212)

- 선행: `git fetch origin && git merge origin/main` = fast-forward `ae2ee0f28` → `d477631e7`(a213 병합 포함, rebase 아님, 충돌 0) →
  5.1 · 5.2 · 5.3 체크 · tracker 재생성(게이트 2단계가 자기 change 의 미완료 줄도 세므로 gate 전 체크 — a206 3.3 · a211 3.1 선례).
- 착지 기록: **not-applicable** — `revision: current` 번들 0(Go 함수 변경 0)이라 `--record-landing` 이 받지 않음(WORKFLOW 「착지 지점」).
  `check_analysis.py --change a212-cgc-writes-off` = base `bb3a0dd9c996` → working tree required 0, evidence complete or diff-proven exempt, rc 0.
- 워크트리 venv: `.sdd/.venv`(gitignore 대상)를 `uv venv` + `tools/sdd/requirements.txt` 고정본(`typedb-driver==3.11.5`)으로 만듦 — a207 · a209 선례.
- 로그는 워크트리 밖(`/home/daniel/tossos-work/logs/a212/`)에 쓰고 gate 뒤 이 change 의 `analysis/gate/` 로 옮김(a206 · a211 선례).
- `make sdd-sync` rc 2(advisory 하나 시한 초과: GBrain project sync 1800s — 새 worktree 라 `.sdd/gbrain-home` 초기화부터 함, a206 · a211 선례와 같음).
  CodeGraph 는 `.codegraph/` 가 없어 init(파일 3,421 · 노드 59,164 · 엣지 202,063, 31.5s, codegraph 1.6.7). CGC 는
  `codegraphcontext: 건너뜀 — TOSSOS_CGC_ENABLED≠1` 한 줄(이 change 의 기대 동작). HEAD `70807688e` 무변(전진 없음).
- `make sdd-check` rc 0(`CodeGraph hard-evidence index matches the worktree`, codegraphcontext · gbrain advisory stale WARN — 판정 아님).
  doctor 는 정의대로 `codegraphcontext --help` 탐침을 부름(쓰기 아님). codegraph status 워밍업 1.84s · 0.74s · 0.78s.
- **1 회차 — HEAD `70807688e`, rc 0, `GATE PASS: a212-cgc-writes-off`(11/11)** — 원문 `analysis/gate/gate-1.log` · `gate-1.rc`
  (2026-12-01T21:38:15Z → 22:19:59Z, 끝난 뒤 HEAD 무변 · 미커밋 0):

| 단계 | 결과 |
|---|---|
| ① tasks.md | OK |
| ② 미완료 태스크 | OK(0건) |
| ③ 짝 change | OK(짝 선언 없음) |
| ④ review.md | OK |
| ⑤ Function Logic Map | OK — base `bb3a0dd9c996` → working tree required 0, evidence complete or diff-proven exempt |
| ⑥ make sdd-check | OK(codegraphcontext · gbrain advisory stale WARN — 판정 아님) |
| ⑦ make test | OK(internal/app/engine 847.7s) |
| ⑧ make test-seams | OK(internal/app/engine 1035.0s) |
| ⑨ make test-race | OK(engine 이름 목록 203.7s) |
| ⑩ make vet | OK |
| ⑪ openspec validate | OK — (가) a212 strict valid · (나) 저장소 전체 오류 0; advisory 저장소 strict 6 passed / 49 failed(55) |

- 게이트 로그의 `ok` 패키지 줄 254, `FAIL` 줄 0. 운영 저널 · audit · 컨테이너는 이 종결에서 열거나 만지지 않음.
