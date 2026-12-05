# a228 gstack review r1 (2026-12-05)

판정: **not mergeable — P1 1 · P2 0 · P3 4** (P1 은 분석 하네스 3 줄 수리로 풀림. 생산 도구 · 문서 · spec delta 자체에는 차단 결함 없음)

- 대상: worktree `/home/daniel/tossos-work/a228`, 브랜치 `tools/a228-retire-codegraphcontext`, base `c8d5f7908` → HEAD `70bfb67fa`(커밋 9).
- 전체 diff: `rtk proxy git -C /home/daniel/tossos-work/a228 diff c8d5f7908..70bfb67fa > /tmp/claude-1000/a228-gstack/diff.patch`(2,454 줄, 36 파일, +1437/−387).
- 계약: `proposal.md` · `tasks.md` · `specs/sdd-workflow/spec.md`. 적대 리뷰 r1(`review.md`, P1 1 · P2 2 · P3 7)의 발견은 되풀이하지 않았다 — 아래는 r1 이 놓친 것만.
- 리뷰 구성: gstack `review` 스킬. core pass(Manager 하위 리뷰어 본인) + specialist 5(testing · maintainability · simplification · security · performance, 각 별도 에이전트) + Claude 적대 패스 1(별도 에이전트, 「Think like an attacker and a chaos engineer」).
  specialist 결과: testing · simplification · security · performance `NO FINDINGS`, maintainability 1(아래 P3-2 와 같은 것 — 독립 일치).

## 발견

### P1-1 커밋된 변이 하네스가 인자로 받은 기존 디렉터리와 그 형제 `shim` 을 통째로 지운다

- 위치: `openspec/changes/a228-retire-codegraphcontext/analysis/mut_r1.py:73-80`
  - `:73` `assert not str(copy).startswith(("/home/daniel/tossos-work", "/mnt/D")), copy`
  - `:74-75` `if copy.exists():` → `shutil.rmtree(copy)`
  - `:79-80` `shim = copy.parent / "shim"` → `shutil.rmtree(shim, ignore_errors=True)`
- 문제: docstring(`:4` 「사본 디렉터리(git 밖, 비어 있거나 없음)」)은 빈 디렉터리 · 없는 경로만 받는다고 하지만 코드는 **존재하는 아무 디렉터리**를 지운다.
  거부 장치는 접두 두 개짜리 `assert` 하나라 `python3 -O` 에서 사라진다. 형제 `shim` 은 확인 없이 지운다.
- 시나리오: 저장소 규칙(「인용된 하네스는 옮긴 뒤 실제로 돌려 볼 것」)대로 이 하네스는 다시 실행되는 대상이다. 다음 실행자가 `python3 mut_r1.py ~/scratch` 를 치면
  `~/scratch` 와 `~/shim` 이, `python3 mut_r1.py ~` 를 치면 홈 디렉터리 전체가 지워진다(되돌릴 수 없음). 데이터 손실 경로라 gstack 기준 CRITICAL.
- 덧(같은 파일): `:19` `REPO = Path(__file__).resolve().parents[4]` 는 archive 뒤(`openspec/changes/archive/<date>-…/analysis/`) `openspec/` 를 가리켜
  사본에 `tools/` 가 없어 대조군이 「CONTROL NOT GREEN」 으로 멈춘다 — 안전하게 실패하지만 archive 뒤 재현이 안 된다.
- 수리: ① `if copy.exists() and any(copy.iterdir()): raise SystemExit(f"{copy} 가 비어 있지 않음")` 로 바꾸고 `rmtree(copy)` 를 지운다.
  ② 접두 거부도 `assert` 대신 `raise SystemExit`. ③ shim 을 `copy / ".shim"`(사본 안)으로 옮겨 형제 삭제를 없앤다.
  ④ `REPO` 는 `git -C <이 파일의 디렉터리> rev-parse --show-toplevel` 로 유도. 수리 뒤 `/tmp/claude-1000/...` 새 경로로 한 번 돌려 `mutants-r1.txt` 와 같은 판정이 나오는지 확인.

### P3-1 부트스트랩 「에이전트 실행 순서」 가 WORKFLOW 실행 순서와 어긋남 — 교차검증 단계가 대체 없이 빠짐

- 위치: `.claude/CLAUDE.md:149-150`, 미러 `.codex/agents.md:148-149`.
- 문제: 옛 4번 「CodeGraphContext 보조 문맥 교차검증」 을 지우면서 그 자리를 비웠다. 지금 부트스트랩은 「3 CodeGraph hard evidence」 다음이 바로 「4 Function Logic Map」 이다.
  반면 `docs/WORKFLOW.md` SDD 사이클 4단계 · 실행 순서 5번은 「evidence reconciliation (CodeGraph ↔ 현재 HEAD)」 를 유지하고, spec 「Full SDD 단계의 완전한 실행」 도 MUST 로 요구한다.
- 시나리오: 부트스트랩만 읽는 에이전트(Codex 미러 포함)가 증거 조정을 단계로 보지 못한다. WORKFLOW 강제 지점 표에서도 이 단계는 「없음」(2026-08-02 이후 산출물 0 의 구멍)이라 더 묻힌다.
- 수리: 4번을 지우지 말고 「CodeGraph ↔ 현재 HEAD 증거 조정(`analysis/code-context/evidence-reconciliation.md`)」 으로 바꾸고 `check_agent_config_sync.py --generate` 로 미러 동기화.
  (적대 패스 발견 1. 원래 부트스트랩에도 reconciliation 이름은 없었으므로 회귀가 아니라 어긋남 — P3.)

### P3-2 재번호로 ROADMAP 문장의 「4단계」 가 다른 단계를 가리키게 됨(r1 P3-2 보다 넓음)

- 위치: `docs/ROADMAP.md:321`(「SDD 4단계 **선택** 슬롯」), `:330`(「채택(SDD 4단계 슬롯 …)」 · 「CodeGraph(1 · 3단계 hard evidence)」).
- 문제: r1 P3-2 는 `:321` 의 「CodeGraphContext 현재 상태」 포인터만 다뤘다. a228 재번호 뒤 4단계는 「증거 조정」 이라 위 문장은 증거 조정을 「선택 슬롯」 으로 읽힌다.
- 시나리오: merge 뒤 ROADMAP 을 읽은 에이전트가 증거 조정을 선택 단계로 오해해 건너뛴다.
- 수리: tasks 5.3 의 ROADMAP 교체 줄 범위를 `:321` · `:330` 의 단계 번호까지 넓힌다(예: 「(a228 이전 번호) SDD 4단계」 또는 은퇴 절 포인터 한 줄 추가).
  (maintainability specialist 와 적대 패스가 독립으로 같은 것을 냄.)

### P3-3 자동 허용 금지 목록이 `cgc` 별칭을 막지 않음

- 위치: `tools/sdd/check_agent_config_sync.py:106-115`(`forbidden` 집합 — `"Bash(codegraphcontext *)"` 만 있음).
- 근거: 이 호스트에 `/home/daniel/.local/bin/cgc` 와 `/home/daniel/.local/bin/codegraphcontext` 가 둘 다 있다(`command -v` 실측). proposal Non-goals 는 이 줄을 「cgc 가 호스트에 남아 있으므로 … 되살림 방지」 로 남긴다고 했다.
- 시나리오: 누군가 `.claude/settings.json` allow 에 `Bash(cgc *)` 를 넣으면 config sync 가 통과하고, 에이전트가 승인 없이 공유 DB(`~/.codegraphcontext`)에 `cgc index` 를 보낼 수 있다. 기존부터 있던 구멍이지만 이 change 가 내세운 근거의 범위다.
- 수리: `forbidden` 에 `"Bash(cgc *)"` 한 줄 추가 + 시험 하나(또는 Non-goals 에 「별칭은 범위 밖」 이라고 명시).

### P3-4 저장소 밖 기억이 옛 사실(「플래그=1 이면 CGC 가 돈다 · 선택 계층」)을 계속 돌려줌

- 위치: `tasks.md` 5.3(기억 갱신 줄 없음). 대상은 저장소 밖 — Hindsight bank `tossos-dev-episodes` 의 a212 사실(1.1 에서 recall), Claude 파일 기억 `tossos-tool-and-memory-dispositions.md`(「CGC 선택(2/56)」).
- 시나리오: 다음 세션이 recall 로 옛 사실을 받아 플래그 켜기 · CGC 복구를 제안하거나 `not-applicable: CGC` 줄을 계속 쓴다.
- 수리(사람 결정): 종결 때 은퇴 사실을 retain 하고 옛 a212 사실을 무효화하며 파일 기억 한 줄을 정정한다 — tasks 5.3 에 한 줄 추가.

## 확인했고 문제없음(근거)

- 도구 4 파일의 남은 갈래: `sdd_sync.sync()` 는 codegraph 단계 + `record_index_state` 만(`tools/sdd/sdd_sync.py:36-54`), `refresh()` 는 codegraph sync 뒤 이벤트 갈래(`refresh_indexes.py:174-183`).
- `sdd_doctor` rc 거름 삭제: 지금 `required: False` 를 내는 곳은 `service_status`(`sdd_doctor.py:67,80,85`)뿐이고 services 는 rc 그룹(`tools · skills · python_modules · files`, `:230-234`) 밖 → rc 동작 불변.
- `check_index_freshness.check()` 반환형 변경(tuple → list): 저장소 안 호출자는 `main()` 과 시험뿐, Makefile `sdd-check` 는 프로세스 rc 만 본다(`Makefile:173-174`).
- 색인 갱신 큐 · 락은 체크아웃마다(`refresh_indexes.py:21-24` `ROOT/.sdd/history`) — 다른 worktree 의 옛 worker 가 이 체크아웃 작업을 집어 cgc 를 부르는 경로 없음.
- 저장소 전체 `rg --hidden -i 'codegraphcontext|\bcgc\b|cgcignore|TOSSOS_CGC'`(archive · changes 제외): 생산 경로 잔여는 금지 목록 한 줄뿐. `.mcp.json` · `.codex/config.toml` 은 codegraph 만 등록.
- spec delta MODIFIED 두 블록: main 대비 바뀐 줄은 블록당 2 줄(434/434 줄 · 14/14 줄, difflib 재계산). ADDED 3 시나리오 · REMOVED Reason/Migration 있음.
- 지운 시험(RH-1 3 hunk): 지운 CGC 갈래만 고정하던 것이고, 은퇴 시험(`CodeGraphContextRetiredTest` 4) + 원문 토큰 시험(`CodeGraphContextAbsentFromSourceTest`)이 대신한다. `codegraph init` 갈래는 `test_sdd_without_gbrain.py:50` 이 계속 고정.

## 실행한 명령(rc)

| 명령 | 결과 |
| --- | --- |
| `python3 -m unittest discover -s tools/sdd` | Ran 102 · OK · rc 0 |
| `python3 -m unittest discover -s tools/sdd-history` | Ran 47 · OK · rc 0 |
| `python3 -m unittest tools.sdd.test_workflow_contract` | Ran 4 · OK · rc 0 |
| `python3 tools/sdd/check_agent_config_sync.py` | 「synchronized」 rc 0 |
| `openspec validate a228-retire-codegraphcontext --strict` | 「valid」 rc 0 |
| Acceptance-1 `rg -n -i …`(proposal 의 경로 목록) | 63 줄, 파일별 분포가 `residue.txt` 와 일치 |
| `gstack-gate-diff c8d5f7908` | listed 14 · eligible 13 · inspected 13 · unread 0 · RH-1 3 |

Gate edits: 14 listed, 13 read, 3 findings — 0 kept, 0 restored, 3 open
- RH-1 `tools/sdd/test_sdd_sync.py` · `tools/sdd/test_sdd_doctor.py` · `tools/sdd-history/test_sdd_history.py`(지운 시험). 제안 처분 「Keep — justified(verified): 지운 시험은 은퇴한 CGC 갈래만 고정했고 은퇴 시험 + 원문 토큰 시험이 대체함」. 하위 에이전트 세션이라 처분은 사람 몫(open).

## 하지 않은 것(제약 · 범위)

- 실행 안 함: `make gate` · `make test` · `go test` · `make sdd-sync` · cgc · `sdd_doctor.py` 실행 · PM `--check` · `mut_r1.py` 실제 실행. `TOSSOS_CGC_ENABLED` 실제 설정 0.
- gstack 스킬 단계 중 생략: Codex 외부 리뷰(외부 전송 · 비용), Aside 웹 검색, PR 봇 댓글(PR 없음), fix-first 자동 수정(읽기 전용 지시), review-log 기록 · telemetry, ship · push.
- 다른 worktree 의 UNGATED 15 개는 r1 기록을 재측정하지 않았다. 그 worktree 들이 origin/main 을 merge 하는 동안 옛 저장 훅이 cgc `update` 를 부를 수 있다는 점은 실측하지 않은 남은 위험이다.
