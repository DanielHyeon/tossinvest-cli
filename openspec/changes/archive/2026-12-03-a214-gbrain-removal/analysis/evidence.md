# a214 증거 — GBrain 제거 (증거 수집 전용, 코드·설정 수정 없음)

- 수집: 2026-12-03, 구현자(Opus) — 증거 수집만. proposal · design · spec delta 는 Manager 몫.
- base: `dace86eac447ef22c316957d14dc68519cd3e551`(= origin/main, `base-commit.txt`). worktree
  `/home/daniel/tossos-work/a214`, 브랜치 `chore/a214-gbrain-removal`, `make sdd-infra` rc 0.
- `base-commit.txt` 는 `capture_change_base.py` 와 같은 형식(40자 sha + 개행)으로 손으로 적었다 — 그 도구는
  `proposal.md` 가 있어야 돌므로(`tools/sdd/capture_change_base.py:18`) 지금은 못 쓴다. a217 도 같은 모양이다.
- 도구 판: codegraph 1.6.7(primary checkout 색인, HEAD `dace86eac` 와 같음), openspec 1.16.0, gbrain 0.42.51.0(실행만 `--version`).
- 쓰지 않은 채널: GBrain(지시로 금지, `make sdd-sync` 도 안 돌림), CodeGraphContext(not-applicable — 미가동,
  `docs/WORKFLOW.md` 「CodeGraphContext 현재 상태」), ai-memory · Hindsight recall(이번 지시 범위 밖 — 안 봤음).
- 원자료(이 디렉터리):
  - `rg-gbrain-refs.txt` — `git grep -n -i gbrain -- . ':!openspec/changes/archive' ':!.sdd' ':!.codegraph'` 전체 320줄 · 42 파일.
  - `codegraph-callers.txt` — `codegraph callers <sym> -f <file>` (1.6.7) 15 심볼.
  - `ast-evidence/py_branches.py` + `sdd_sync-branches.txt` — `sdd_sync.sync` · `main` 의 if/try/return AST 열거.
  - `baseline-tests.txt` — 편집 전 영향 시험 표적 실행(68 + 1 시험, 전부 OK).

## Q1. GBrain 참조 파일 전수와 분류

내용 일치 42 파일(Manager 의 수와 같다) + 이름만 일치 2(`.gbrain-source`, `tools/sdd/fixtures/codex_gbrain_registration.json` —
내용에 "gbrain" 글자가 없어 rg 에 안 잡힌다) + **글자 없는 숨은 결합 1**(`tools/sdd/test_index_freshness.py`).
집계: **A 12 · B 9 · C 16 · D 8** (= 42 + 2 + 1).

### (A) 동작 — 12

| 파일 | 참조 줄 | 제거 후 처리 제안 |
|---|---|---|
| `.mcp.json` | 13-19 (`"gbrain"` 서버 → `python3 tools/sdd/gbrain_project.py serve`) | `gbrain` 항목 삭제(codegraph 항목 뒤 쉼표 정리). `check_agent_config_sync.REQUIRED_PATHS` 가 `.mcp.json` 존재를 보므로(41) 파일은 남긴다 |
| `.codex/config.toml` | 8-10 `[mcp_servers.gbrain]` | 블록 삭제 |
| `.claude/settings.json` | 14 `"Bash(python3 tools/sdd/gbrain_project.py search *)"` | allow 항목 삭제 |
| `.gitignore` | 76 `/.sdd/gbrain-home/` | **유지 권장.** 데이터(primary 1.4 G)가 남은 채 이 줄을 지우면 `git ls-files --others --exclude-standard` 에 잡혀 `check_index_freshness.repository_fingerprint`(22-40)가 1.4 G 를 매번 해시하고 실수 커밋 위험. 지우려면 데이터 삭제(사람 결정) 뒤에만 |
| `.gbrain-source` (이름만) | 내용 `tossos-feat-p0-foundation` | 파일 삭제. **`sdd_doctor.FILES`(34) 와 짝** — 둘 중 하나만 바꾸면 doctor FAIL |
| `tools/sdd/gbrain_project.py` | 전체(205줄) | 파일 삭제. 가져다 쓰는 곳: `sdd_sync.py:14-19`(import), 시험 둘, 설정 셋, `memory-recall.sh:14` |
| `tools/sdd/sdd_sync.py` | 14-19 · 22 · 24-123 · 146 · 201-303 · 311 · 313 | 아래 「편집할 함수」 참조 |
| `tools/sdd/sdd_doctor.py` | 22 (`TOOLS["gbrain"]`), 34-35 (`FILES`) | 모듈 상수만 수정 — 함수 본문 편집 없음 |
| `tools/sdd/check_index_freshness.py` | 17 `ADVISORY_INDEXES = ("codegraphcontext", "gbrain")` | `("codegraphcontext",)` — 상수만. **gate ⑥ 의 「gbrain advisory index is missing or stale」 WARN 의 출처** |
| `tools/sdd/check_agent_config_sync.py` | 112 · 114 (`check()` 안 `forbidden` 집합) | **유지 권장**(거부 목록이라 무해; 지우면 Python 함수 본문 편집 1 개 추가). Manager 결정 |
| `scripts/memory-recall.sh` | 12-15 (`command -v gbrain` 이면 wrapper search) | 12-15 삭제. 남는 줄 10 은 `|| true` 라 rc 0 유지 |
| `Makefile` | 170 (주석 「rtk·openspec·codegraph·gbrain 등」) | 주석 문구만. recipe 무관 |

### (B) 정본 지침 / spec — 9

| 파일 | 참조 줄 | 제거 후 처리 제안 |
|---|---|---|
| `CLAUDE.md` | 30(advisory 목록), 34-39(「GBrain Search Guidance」 절), 50(skill routing `setup-gbrain` · `make sdd-sync` 설명) | 30 에서 GBrain 삭제, 34-39 절 삭제(rg · CodeGraph 안내로 대체), 50 줄 삭제 |
| `.claude/CLAUDE.md` | 150(**SDD_SHARED 블록 안**, 6-176), 244(블록 밖 하네스 주석 「GBrain 단계를 피하는 변형」) | 150 수정 → **`.codex/agents.md` 는 손으로 고치지 말고 `python3 tools/sdd/check_agent_config_sync.py --generate`** (`test_agent_config_sync.test_repository_contract_is_synchronized` 가 실제 두 파일 동일성을 본다). 244 는 `--no-gbrain` 변형 언급 삭제 |
| `.codex/agents.md` | 149 (미러) | 위 `--generate` 로만 갱신. 동기 검사 범위: `check_agent_config_sync.check()` 65-119 — SDD_SHARED 블록 동일성(79), `REQUIRED_BOOTSTRAP` 13 문구(16-30, GBrain 없음), 두 파일의 `docs/WORKFLOW.md` 포인터(84-86), `REQUIRED_PATHS` 10 개 실재(31-42, GBrain 없음), 루트 `CLAUDE.md`·`AGENTS.md` 라우팅(91-96), settings allow 거부 목록(106-118) |
| `AGENTS.md` | 15 「CodeGraphContext, GBrain, memory, SDD Control Graph는 advisory다」 | GBrain 삭제 |
| `docs/WORKFLOW.md` | 39 · 55(표) · 83(SDD 사이클 0 단계 `gbrain_project.py search`) · 156 · 353(두 계층 기억 「보조」 줄) · 444(「codegraph · gbrain 만」) · 564-566 · 601 · 603(`--no-gbrain` 명령) · 610 · 637 · 654-657(전역 설치 문단) · **659-689 절 「GBrain 단일 프로세스와 busy 복구」 전체** · 763 · 777 | 문구 삭제/수정. `test_workflow_contract` 의 필수 절 19 개 · 필수 문구 7 개(`tools/sdd/test_workflow_contract.py:33-71`)에는 GBrain 관련이 없다 — 「GBrain 단일 프로세스와 busy 복구」 절 삭제 안전 |
| `docs/frameworks/sdd.md` | 14(표), 26-27 | 표에서 GBrain 삭제, 26-27 문단 삭제 |
| `docs/memory/README.md` | 3 「GBrain은 보조 검색 계층이다」 | 문구 수정 |
| `openspec/specs/gbrain-codex-mcp-startup/spec.md` | capability 전체 | Q3 — REMOVED 2 + `retire_capabilities: true` |
| `openspec/specs/sdd-workflow/spec.md` | 107 · 564 · 605-649 | Q3 |

### (C) 역사 기록 — 16 (고치지 않음)

| 파일 | 참조 줄 | 비고 |
|---|---|---|
| `docs/architecture-evidence/2026-10-15/verification.md` | 20 | 역사 |
| `docs/handoff/2026-10-19-manager-handoff.md` | 151 (`sdd_sync.py --no-gbrain`) | 역사 — 플래그를 없애면 이 명령은 rc 2 가 되지만 지난 handoff 라 그대로 둔다 |
| `docs/memory/episodes/EP-TOS-20260730-004.md` | 13 곳 | 원장 연결 검증 대상(`scripts/memory_index.py check`, sdd-check-ci). 고치지 않음 |
| `docs/memory/ledger.jsonl` | 4 | 같음 |
| `docs/pm/generated/00-master-tracker.md` | 11 · 34 | 생성물. 줄은 아카이브된 Story 034 · a119 의 제목·change_id 에서 온다 — **재생성해도 남는다**(Story 가 남으므로). a214 Story 제목에 "GBrain" 을 넣으면 줄이 하나 늘 뿐 |
| `docs/pm/generated/01-active-change-map.md` | 37 · 119 | 같음 |
| `docs/pm/portfolio/stories/STORY-TOS-034.yaml` | 3 · 7 · 8 · 10 | 아카이브된 Story — 그대로 |
| `docs/pm/portfolio/stories/STORY-TOS-a119.yaml` | 3 · 7 · 8 · 13 · 18 · 19 | 같음 |
| `openspec/changes/a087-…/analysis/gate-0.4-codegraph.md` | 7 | 진행 중 change 의 분석 |
| `openspec/changes/a100-…/review.md` | 329 | 같음 |
| `openspec/changes/a100-…/tasks.md` | 58 | 같음 |
| `openspec/changes/a166-…/analysis/time-namespace-lot/review.md` | 91 | 같음 |
| `openspec/changes/a169-…/analysis/code-context/codegraph-baseline.md` | 14 | 같음 |
| `openspec/changes/a169-…/analysis/code-context/codegraphcontext-context.md` | 3 · 9 | 같음 |
| `openspec/changes/a169-…/analysis/daily-session-lot/preedit/preedit.md` | 9 | 같음 |
| `openspec/changes/a169-…/review.md` | 92 · 151 · 198 | 같음 |

아카이브(`openspec/changes/archive/`)에도 386 파일이 GBrain 을 말한다 — 범위 밖, 그대로.

### (D) 시험 — 8

기준선(`baseline-tests.txt`): 아래 파일 포함 68 시험 OK + `scripts/test_memory_scripts` 1 OK.

| 파일 | 무엇을 고정하나 | 제거 후 |
|---|---|---|
| `tools/sdd/test_gbrain_project.py` (297줄, 8 시험) | wrapper 의 `GBRAIN_HOME` 고정 · flock 단일 프로세스 · busy exit 75 · legacy PGLite 소유자 · lock 메타 · 이름 바뀐 체크아웃의 DB 경로 | **파일 삭제** |
| `tools/sdd/test_codex_gbrain_registration.py` (90줄, 5 시험) + `tools/sdd/fixtures/codex_gbrain_registration.json`(이름만) | `.codex/config.toml` 에 wrapper 등록 정확히 1 개 · raw gbrain 금지 · 호스트 로더 fixture 와 개수 일치 | **둘 다 삭제**(`fixtures/` 에 다른 파일 없음 → 디렉터리도 빈다) |
| `tools/sdd/test_sdd_sync.py` (507줄, 21 시험) | `SourceProbeTest` 10(17-295), `CodeGraphContextFlagTest` 7(307-413), `SourcePathDriftTest` 4(415-507) | **삭제 13**: `SourceProbeTest` 의 9(54 · 59 · 69 · 74 · 96 · 129 · 162 · 210 · 249)와 `SourcePathDriftTest` 4(447 · 455 · 462 · 485). **유지 8**: `test_context_stats_timeout_preserves_only_successful_hard_index`(39, 48 줄 `include_gbrain=False` 인자 제거 — 클래스 docstring 이 gbrain 이라 CGC 클래스로 옮기기 권장), `CodeGraphContextFlagTest` 7(헬퍼 `sync_with_flag` 336 줄 인자 제거) |
| `tools/sdd/test_sdd_doctor.py` | `test_sync_reports_all_missing_indexers`(303-311): `sync(include_gbrain=True)` 와 `"gbrain missing"` 단언 | 308 인자 제거, 311 단언 삭제(또는 `assertNotIn`) |
| `tools/sdd/test_ci_runs_portable_sdd_checks.py` | 28 은 주석(「rtk·openspec·codegraph·gbrain」) — 단언 아님 | 주석 문구만(선택) |
| `scripts/test_memory_scripts.py` (시험 1 개뿐) | `memory-recall.sh` 가 PATH 에 gbrain 이 있으면 wrapper search 를 부름 | 다시 쓰기 권장: 가짜 gbrain 이 PATH 에 있어도 `gbrain_project.py` 를 안 부르고 `memory_index.py search` 만 부름. 지우면 `memory-recall.sh` 시험이 0 이 된다 |
| **`tools/sdd/test_index_freshness.py`** (글자 없는 결합) | 27 · 47 `assertEqual(len(warnings), 2)` — `ADVISORY_INDEXES` 가 2 개라는 사실에 묶임 | **`ADVISORY_INDEXES` 를 바꾸면 두 시험이 깨진다** → 1 로. rg "gbrain" 으로는 안 잡힌다 |
| (절차 결합) `tools/sdd/test_agent_config_sync.py` | `test_repository_contract_is_synchronized` 가 실제 `.claude/CLAUDE.md` ↔ `.codex/agents.md` 동일성 확인 | 편집 없음. `.claude/CLAUDE.md:150` 수정 뒤 `--generate` 를 빼먹으면 실패 |

## Q2. 제거 후 실행 경로

### `make sdd-sync` (`Makefile:138-139` → `sdd_sync.py main → sync`)

AST 열거(`ast-evidence/sdd_sync-branches.txt`): `sync()`(146-305)의 최상위 문장은 codegraph if(149-161) · CGC if(166-199) ·
gbrain if(201-303) · `record_index_state(successes)`(304) · `return failures`(305). **이른 `return failures` 10 개(214 · 218 · 232 ·
236 · 243 · 250 · 263 · 273 · 277 · 297)는 전부 201-303 gbrain if 안**이고, codegraph · CGC 갈래에는 return 이 없다. 그러므로 201-303
삭제 뒤 codegraph · CGC 결과는 그대로 304 의 `record_index_state` 로 가고 305 에서 돌아간다 — 남는 단계 동작 불변.
CodeGraph(`codegraph-callers.txt`): `sync` 호출자는 `main`(313)과 시험 10 곳(`test_sdd_sync` 9 · `test_sdd_doctor` 1)뿐, 다른 생산 호출자 없음.
`probe_unreachable` · `source_registered` · `registered_path` · `project_gbrain_command` · `project_gbrain_busy` · `run_project_gbrain` ·
`report_project_gbrain_busy` 의 생산 호출자는 `sync`(와 서로)뿐 → 통째 삭제 가능. `import sys`(10)는 이 셋(83 · 114)만 써서 같이 빠진다.
`gbrain_project.project_environment` 호출자: `gbrain_project.main`(197) · `sdd_sync.sync`(203) · `test_gbrain_project`(18) — 파일 통째 삭제와 함께 사라진다.

지금 동작과의 차이: gbrain 이 PATH 에 있으면 1800 초 시한 sync(291), 없으면 `"gbrain missing"` 으로 incomplete rc 1(302-303).
제거 뒤에는 codegraph(+ `TOSSOS_CGC_ENABLED=1` 일 때 CGC)만 rc 를 정한다.
`--no-gbrain`(311): 지우면 argparse 가 rc 2 로 거절한다. 저장소 안 사용처는 `docs/WORKFLOW.md:603`(B, 고침)과 지난 handoff(C)뿐.

### `make sdd-check` = gate ⑥ (`tools/gate.sh:348-357` 가 `make sdd-check` 를 부름)

`Makefile:173-175`: `sdd-doctor` → `check_index_freshness.py` → `$(MAKE) sdd-check-ci`.
- `sdd-doctor`: 지금 `TOOLS["gbrain"]`(22)이 **필수**(`OPTIONAL_TOOLS` 는 CGC 하나, 26) — 전역 gbrain 을 지우면 a214 가 들어가기 전에는
  gate ⑥ 이 FAIL 한다. 22 · 34 · 35 를 지우면 gbrain 존재와 무관. `report()`(203-221) · `main()` 본문은 안 바뀐다.
- `check_index_freshness.py`: **「advisory stale WARN」 출처는 `check()` 118-120 의 `ADVISORY_INDEXES` 순회**, 출력은 `main()` 129-130
  `[index-freshness] WARN: gbrain advisory index is missing or stale`. WARN 은 rc 에 안 들어간다(135). 상수만 바꾸면 CGC WARN 하나만 남음.
  기존 `.sdd/index-state.json` 의 `gbrain` 기록은 아무도 안 읽게 되어 무해.
- `sdd-check-ci`(`Makefile:160-165`): agent-config 동기(위 B) · memory_index check(C 파일 안 건드리면 불변) · PM `--check` ·
  compileall · `sdd-test`(위 D 시험 반영 필요).
- `sdd_sync.py:121` 의 「WARN: GBrain advisory busy」 도 함수와 함께 사라진다.

### `make sdd-doctor` — 위와 같음.

### `make gate` 나머지 단계 — gate ⑤ 는 Go 만(Q 편집 목록 아래), ⑦~⑩ Go 시험 · vet 무관, ⑪ openspec validate 는 Q3 의 `retire_capabilities` 확인 결과 참조.

### CI (`.github/workflows/ci.yml`)

GBrain 글자 0. `sdd-checks` job 이 `make sdd-check-ci`(182) — 즉 `sdd-test` 로 gbrain 시험들이 지금 CI 에서 돈다(gbrain 실행 파일 없이).
제거 뒤 그 시험이 빠질 뿐 job 구성 변경 없음. `test_ci_runs_portable_sdd_checks` 는 recipe 줄만 보므로 Makefile 주석 170 수정과 무관.

### `scripts/memory-recall.sh`

12-15 삭제 뒤 남는 것은 `memory_index.py search … || true`(10) — rc 0 유지. 시험은 D 표 참조.

### 훅

`.claude/settings.json` 훅 · `.codex/hooks.json` · `.githooks/*` · `save-session.sh` · `tools/sdd-history/*`(저장 훅 · post-commit 갱신기)에 GBrain 0
(`git grep -i gbrain` 결과 없음). 영향 없음.

### 편집할 Python 기존 함수 본문 (Go 0)

gate ⑤ 는 **기존 Go 함수**만 요구한다(`docs/WORKFLOW.md:173-175`, 표 317). Go diff 는 0 이어야 하므로 required 0 → `Function Logic Map: not-applicable`
가능(a212 선례 `archive/2026-12-02-a212-cgc-writes-off/review.md:5-6` — Python 함수 이름을 review 에 적고 분기는 시험으로 고정).
Python 편집은 게이트가 안 잡으므로 **review.md Pre-Edit 에 아래를 이름으로 적을 것**:

생산 코드
1. `tools/sdd/sdd_sync.py::sync` — 인자 `include_gbrain` 제거, 201-303 삭제(AST 증거 위).
2. `tools/sdd/sdd_sync.py::main` — 311 `--no-gbrain` 삭제, 313 `sync(args.full)`.
3. (선택) `tools/sdd/check_agent_config_sync.py::check` — 112 · 114. 유지 권장 → 편집 0.

함수 통째 삭제(본문 편집 아님): `sdd_sync.py` 의 `probe_unreachable` · `source_registered` · `registered_path` · `project_gbrain_command` ·
`project_gbrain_busy` · `run_project_gbrain` · `report_project_gbrain_busy`, 모듈 줄 10 · 14-19 · 22 · 24-33; `gbrain_project.py` 전체.
상수만: `check_index_freshness.ADVISORY_INDEXES`(17), `sdd_doctor.TOOLS`(22) · `FILES`(34-35).

시험 함수 본문
4. `test_sdd_sync.SourceProbeTest.test_context_stats_timeout_preserves_only_successful_hard_index`(48).
5. `test_sdd_sync.CodeGraphContextFlagTest.sync_with_flag`(336).
6. `test_sdd_doctor.SDDDoctorTests.test_sync_reports_all_missing_indexers`(308 · 311).
7. `test_index_freshness.IndexFreshnessTests.test_missing_hard_index_fails_and_advisory_only_warns`(27) ·
   `test_recorded_hard_index_passes_with_stale_advisory_warning`(47).
8. `scripts/test_memory_scripts.MemoryScriptTests.test_recall_routes_gbrain_through_project_wrapper` — 다시 쓰기(또는 삭제).

권장 RED: (a) `which` 가 모든 이름에 경로를 주는 상태에서 `sync()` 가 내보낸 명령 어디에도 `gbrain` 이 없다,
(b) `sdd_doctor.TOOLS` · `FILES` 에 gbrain · `.gbrain-source` 없음, (c) `.mcp.json` · `.codex/config.toml` 에 gbrain 서버 없음,
(d) `memory-recall.sh` 가 가짜 gbrain 이 있어도 wrapper 를 안 부름. 편집 전에는 (a)(b)(c)(d) 모두 실패한다(현재 코드가 gbrain 을 부르고 등록함).

## Q3. 정본 spec

### `gbrain-codex-mcp-startup` (capability 전체 — 요구 2)

- 「One effective Codex project registration」 → REMOVED
- 「Preserve project ownership and agent isolation」 → REMOVED

**실측(openspec 1.16.0, 스크래치 사본에서만 — 저장소 안 바꿈):** 두 요구를 REMOVED 한 탐침 change 는 `validate --strict` 통과하지만
`archive --yes` 가 「Spec must have at least one requirement … To retire the capability and delete its spec, add
`retire_capabilities: true` to the change's .openspec.yaml」 로 **중단**(아무 파일도 안 바꿈). `.openspec.yaml` 에
`retire_capabilities: true` 를 넣자 archive 가 `openspec/specs/gbrain-codex-mcp-startup/spec.md` 를 지우고(「Retiring … all requirements
removed」) sdd-workflow 에서 3 개 제거, 뒤의 `validate --all` 52/52 통과. 저장소 도구(`tools/`, `scripts/`) 중 `.openspec.yaml` 을 읽는 것은
없다(`git grep skip_specs|retire_capabilities|openspec.yaml` 0) — 키 추가가 gate 다른 단계와 충돌하지 않는다.
→ a214 는 `skip_specs` 가 아니라 spec delta + `retire_capabilities: true` 가 맞다.

### `sdd-workflow`

GBrain 을 말하는 요구 5(요구 제목 원문):

| 요구 | 줄 | 후보 |
|---|---|---|
| 「프로젝트 GBrain 단일 프로세스 소유권」 | 605-625 | REMOVED |
| 「GBrain contention의 advisory 격리」 | 627-639 | REMOVED |
| 「GBrain 중복 복구의 소유자 보존」 | 641-649 | REMOVED |
| 「두 계층 기억」 | 563-572 | **MODIFIED 필수** — 「GBrain을 의미 검색 보조 계층으로 사용해야 한다(SHALL)」 는 제거 뒤 거짓이 된다. 11 줄 · 시나리오 2 라 복사 비용 작음. 보조 계층 대체 후보: `docs/WORKFLOW.md:351-352` 의 파생 색인 `docs/memory/index.jsonl` · `index.db`(`scripts/memory-recall.sh` → `memory_index.py search`) |
| 「Full SDD 권위 계층」 | 105-539 | 107 의 「CodeGraphContext·GBrain·기억·관측 그래프는 advisory」 — 제거 뒤에도 **참**(빈 대상). MODIFIED 하려면 435 줄 · 시나리오 약 40 개를 통째로 복사해야 해 표류 위험이 크다. **Manager 결정**(손대지 않음 권장, 또는 MODIFIED) |

GBrain 을 말하지 않는 요구 중 영향 확인: 「SDD 도구의 실재와 동기 검증」(540-561) · 「Full SDD 단계의 완전한 실행」(673-686) · 「TossOS 프로젝트 특성
보존」(688-697)에는 GBrain 글자 없음 — 수정 불필요.

## Q4. 저장소 밖 상태 (읽기만)

- **TossOS 전용 데이터 홈** `.sdd/gbrain-home/` (체크아웃마다, gitignore):
  primary `/mnt/D/Axipient/workspace/TossOS` **1.4 G** · `~/tossos-work/a212` 766 M · `a213` 766 M · `a216` 766 M ·
  a181 · a182 · a184 각 20 K · `TossOS.worktrees/a169-docs` 1 K. 합계 약 3.7 G.
- `.gbrain-source`(추적 파일): `tossos-feat-p0-foundation`.
- **전역 gbrain 실행 파일**: `/home/daniel/.bun/bin/gbrain` → `/home/daniel/gbrain/src/cli.ts`(bun 링크), `gbrain 0.42.51.0`.
  **다른 프로젝트가 쓴다**: ArkOS `/mnt/D/Axipient/workspace/arkos/.codex/config.toml:11-13` 이 자기 `tools/sdd/gbrain_project.py serve` 를 등록
  (ArkOS 데이터 홈은 1 K), StockOS `.claude/CLAUDE.md` 가 gbrain 을 말한다(내용은 안 읽음). 전역 brain `~/.gbrain` 43 M(마지막 변경 12-02 02:35).
  → TossOS change 범위에서 전역 실행 파일 · `~/.gbrain` 는 건드리지 않는다.
- **MCP 등록**: `~/.claude.json` 전역 `mcpServers`(chrome-devtools · reticle · ai-memory · headroom · hindsight)와 프로젝트별 항목 어디에도 gbrain 없음.
  `~/.codex/config.toml` 의 `[mcp_servers.*]`(node_repl · reticle · exa · context7 · hindsight · headroom · ai-memory)에 gbrain 없음.
  → **TossOS 전용 전역 MCP 등록은 없다.** TossOS 등록은 저장소 안 `.mcp.json` · `.codex/config.toml` 뿐(A).
- 저장소 로컬 비추적 `.claude/settings.local.json`: `enabledMcpjsonServers` 에 `"gbrain"`(80-83), `disabledMcpjsonServers` 에 `"gbrain"`(90-92),
  skillOverrides `"setup-gbrain": "on"`(78). 이 세션에도 `mcp__gbrain__*` 도구가 없다 — Claude 쪽은 이미 꺼져 있음.
  전역 `~/.claude/settings.json` 은 `sync-gbrain` · `setup-gbrain` 을 `"off"`(154 · 159).
- **프로세스**: `pgrep -af gbrain` → 내 셸 1 줄뿐, gbrain 프로세스 0(2026-12-03 수집 시점).

## Q5. 진행 중 다른 change

- `openspec/changes/` 의 비아카이브 change 10 개 중 GBrain 글자가 있는 것은 a087 · a100 · a166 · a169 의 분석 · 리뷰 문서(C, 고치지 않음)뿐.
- a217: worktree `~/tossos-work/a217`(HEAD `dace86eac`, 커밋 0), 비추적 `openspec/changes/a217-reapply-policy-to-open-positions/`
  (`base-commit.txt` · `analysis/ast-evidence/*`) — GBrain 글자 0, 겹침 없음.
- origin/main 에 안 합친 로컬 브랜치 11 개의 `git diff origin/main...<b>` 와 위 45 파일 교집합:
  `docs/pm/generated/00-master-tracker.md` · `01-active-change-map.md`(a182 · a184 · a185 · a188 · a204 — 생성물, 재생성으로 해소) ·
  `openspec/changes/a100-…/tasks.md`(docs/a100-ma-prep — GBrain 줄은 안 바꿈, a214 도 안 고침). **충돌할 A · B · D 파일 겹침 0.**
- 작업 트리 비커밋 겹침: `~/tossos-work/a181-d2-compare-ledger` 의 PM 생성물 2 개뿐(재생성 대상).

## 사람 결정 항목 (되돌릴 수 없음 · 저장소 밖)

1. `.sdd/gbrain-home/` 삭제 여부 — primary 1.4 G, a212 · a213 · a216 worktree 각 766 M(그 셋은 이미 종결된 change 의 worktree), 나머지 수십 K.
   삭제는 되돌릴 수 없다(색인 재생성은 30 분+ 이었음). a214 가 들어간 뒤에 하는 것이 안전(그 전에 지우면 `make sdd-sync` 가 gbrain init 을 다시 시도).
2. `.gitignore:76` 을 지울지 — 데이터를 지운 뒤에만(Q1 A).
3. 전역 gbrain 실행 파일 · `~/.gbrain` — ArkOS · StockOS 가 쓰므로 **지우지 않음** 권장. 지우더라도 a214 이후에(그 전에는 sdd-doctor 필수 도구라 gate ⑥ FAIL).
4. 로컬 `.claude/settings.local.json` 의 `gbrain` enabled/disabled 항목과 `setup-gbrain: on` 정리 여부(비추적 개인 설정).

## Manager 결정 항목

1. `sdd_sync.py --no-gbrain` — 지움(argparse rc 2, 권장 · YAGNI) vs 받아서 무시.
2. `check_agent_config_sync.check()` 의 gbrain 거부 목록 2 줄 — 유지(권장, 함수 편집 0) vs 삭제.
3. `scripts/test_memory_scripts.py` — 다시 쓰기(권장, `memory-recall.sh` 시험 유지) vs 삭제.
4. sdd-workflow 「Full SDD 권위 계층」 — 손대지 않음(권장) vs 435 줄 MODIFIED.
5. 「두 계층 기억」 MODIFIED 문안(보조 계층을 파생 색인으로 할지, 단일 계층으로 할지).
6. `.claude/CLAUDE.md:244` 등 하네스 주석 · 루트 `CLAUDE.md` 의 skill routing(`setup-gbrain`) 줄 처리.
7. `test_context_stats_timeout_preserves_only_successful_hard_index` 를 gbrain 클래스에서 CGC 클래스로 옮길지.
8. FLM: Go diff 0 → `Function Logic Map: not-applicable`(gate ⑤ required 0), 변이 원장 · 다중 적대 리뷰 not-applicable(비례 원칙 — 도구 · 문서 변경,
   High-risk 경로 · 게이트 판정 무관). 단 gate ⑥ 의 doctor 필수 도구 목록이 바뀌는 것은 「게이트 판정 입력」 이므로 경량 리뷰에서 명시할 것.
