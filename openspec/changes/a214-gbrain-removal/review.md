# a214 review

## 리뷰 등급과 not-applicable 사유 (2026-12-03, 구현자)

- **Function Logic Map: not-applicable** — 기존 Go 함수 본문 변경 0(생산 · 시험 모두). gate ⑤ 는 기존 Go 함수만 요구하므로 required 0
  (`docs/WORKFLOW.md` 「비례 원칙」, 선례 a212 · a213). 편집하는 Python 함수의 분기 주장은 손으로 읽지 않고 AST 열거를 근거로 썼다
  (`analysis/ast-evidence/sdd_sync-branches.txt` — `sync()` 의 이른 `return failures` 10 개가 전부 GBrain if(201-303) 안).
- **변이 원장: not-applicable** — 도구 · 문서 change. High-risk 경로(주문 · 손절 · 원장 · 대사 · 인증) 0. 대신 RED 원문(`analysis/tdd/red.txt`)이
  편집 전 HEAD 에서 새 시험이 실패함을 보인다.
- **다중 적대 리뷰: not-applicable** — 같은 비례 원칙. 사용자 standing 지시(2026-11-28)에 따른 적대적 리뷰 1 회 · gstack 리뷰 1 회는 Manager 가 진행한다(task 3.3).
- **proposal-freeze 리뷰:** 경량 — `openspec validate --strict` + Manager 검증(WORKFLOW 「리뷰 게이트」 도구 등급).

## Pre-Edit 선언

### 편집하는 기존 Python 함수 (gate ⑤ 밖 — 이름으로 기록)

생산 코드
1. `tools/sdd/sdd_sync.py::sync` — 인자 `include_gbrain` 제거, GBrain if 블록(201-303) 삭제. codegraph · CGC 갈래와 304 `record_index_state(successes)` · 305 `return failures` 는 그대로.
2. `tools/sdd/sdd_sync.py::main` — `--no-gbrain` 인자 삭제, `sync(args.full)`. 옛 플래그는 argparse 오류(rc 2) — 호환 분기 없음(Manager 결정).

통째 삭제(본문 편집 아님): `sdd_sync.py` 의 `probe_unreachable` · `source_registered` · `registered_path` · `project_gbrain_command` ·
`project_gbrain_busy` · `run_project_gbrain` · `report_project_gbrain_busy`, 모듈 줄 `import sys` · `from gbrain_project import …` · `GBRAIN_WRAPPER` ·
`UNREACHABLE_MARKERS`; `tools/sdd/gbrain_project.py` 전체.

바꾸지 않는 것: `tools/sdd/check_agent_config_sync.py::check` 의 GBrain 거부 목록 2 줄(Manager 결정 — Codex/Claude 설정에 GBrain 자동 승인이 다시 들어오는 것을 막는 가드).

시험 함수 본문
3. `test_sdd_sync.SourceProbeTest.test_context_stats_timeout_preserves_only_successful_hard_index` — `include_gbrain=False` 인자 제거, **`CodeGraphContextFlagTest` 로 옮김**
   (이유: `SourceProbeTest` 의 나머지 9 시험이 모두 GBrain 이라 클래스가 통째로 사라지고, 이 시험의 대상은 CGC stats 시한이다).
4. `test_sdd_sync.CodeGraphContextFlagTest.sync_with_flag` — `include_gbrain=False` 인자 제거.
5. `test_sdd_doctor.SDDDoctorTests.test_sync_reports_all_missing_indexers` — `include_gbrain=True` 인자와 `"gbrain missing"` 단언 제거.
6. `test_index_freshness.IndexFreshnessTests.test_missing_hard_index_fails_and_advisory_only_warns` · `test_recorded_hard_index_passes_with_stale_advisory_warning` —
   경고 수 2 → 1(`ADVISORY_INDEXES` 길이에 묶인 숨은 결합, 파일에 "gbrain" 글자 없음).
7. `scripts/test_memory_scripts.MemoryScriptTests.test_recall_routes_gbrain_through_project_wrapper` — GBrain 없는 경로로 다시 씀(Manager 결정):
   가짜 gbrain 이 PATH 에 있어도 `memory_index.py search` 만 부르고 `gbrain_project.py` 는 안 부른다.

삭제하는 시험: `tools/sdd/test_gbrain_project.py`(8) · `tools/sdd/test_codex_gbrain_registration.py`(5) + `tools/sdd/fixtures/codex_gbrain_registration.json`,
`test_sdd_sync.py` 의 `SourceProbeTest` GBrain 9 · `SourcePathDriftTest` 4.

### 바꾸는 모듈 상수

- `tools/sdd/sdd_doctor.py::TOOLS` — `"gbrain"` 삭제. `FILES` — `.gbrain-source` · `tools/sdd/gbrain_project.py` 삭제(`.gbrain-source` 파일 삭제와 짝).
- `tools/sdd/check_index_freshness.py::ADVISORY_INDEXES` — `("codegraphcontext", "gbrain")` → `("codegraphcontext",)`.

### 바뀌는 게이트 판정 입력

- **`make sdd-doctor` 필수 도구 · 파일 목록** — gbrain 실행 파일 · `.gbrain-source` · wrapper 가 빠진다. gate ⑥(`make sdd-check`)이 이 doctor 를 먼저 부른다.
  결과: GBrain 이 없는 기계에서 doctor 가 FAIL 하던 것이 통과로 바뀐다(이전엔 필수). 다른 필수 도구(rtk · openspec · codegraph · ast-grep 등)는 그대로.
- **gate ⑥ 의 advisory 색인 목록** — `[index-freshness] WARN: gbrain advisory index is missing or stale` 가 사라진다. WARN 은 원래 rc 에 안 들어가므로 판정 불변.
  CodeGraph hard-evidence stale → FAIL 은 그대로(RED/GREEN 시험이 함께 단언).
- **`make sdd-sync` 의 rc** — 이전에는 GBrain 이 없으면 `gbrain missing`, 있으면 1800 초 sync 실패로 incomplete(rc 1). 이제 codegraph(+ `TOSSOS_CGC_ENABLED=1` 일 때 CGC)만 rc 를 정한다.
  `.sdd/index-state.json` 의 옛 `gbrain` 기록은 아무도 읽지 않게 되어 무해(지우지 않음).

### 불변식

- `.sdd/gbrain-home/` · 전역 gbrain · `~/.gbrain` · `.claude/settings.local.json` 무접촉. `.gitignore:76` 유지.
- Go diff 0. 엔진 · 콘솔 · 운영 파일 무접촉.
- 역사 기록(evidence 분류 C) 무편집. PM 생성물은 재생성만.

### rollback

이 change 의 커밋 revert. 데이터를 지우지 않으므로 revert 뒤 `make sdd-sync` 가 옛 GBrain 데이터 홈을 그대로 이어 쓴다.

## 구현 · 검증 기록 (2026-12-03, 구현자)

| 항목 | 원문 | 결과 |
|---|---|---|
| RED(편집 전 HEAD `7b9aed864`) | `analysis/tdd/red.txt` | `test_sdd_without_gbrain` 10 시험 FAIL 9 · ERROR 1(`.gbrain-source` 없음 → FileNotFoundError), `test_memory_scripts` FAIL 1 |
| GREEN(표적) | `analysis/tdd/green.txt` | 39 + 1 시험 OK |
| `make sdd-test` | `analysis/verify/make-sdd-test.txt` | rc 0 — scripts 15 · logic-map 503 · sdd 106 · sdd-history 48 · pm 16 · deploy 18 OK, `go test ./tools/logic-map` ok |
| `make sdd-doctor` | `analysis/verify/make-sdd-doctor.txt` | rc 0 — 도구 목록에 gbrain 없음, 파일 목록에 `.gbrain-source` · wrapper 없음 |
| `make sdd-sync`(이 change 판) | `analysis/verify/make-sdd-sync.txt` | rc 0 · 17 초 — `.codegraph/` 가 없던 worktree 라 `codegraph init .`(1.6.7, 3,439 파일), CGC 건너뜀, GBrain 단계 없음. 실행 뒤 `git status` 깨끗 |
| `make sdd-check` | `analysis/verify/make-sdd-check.txt` | rc 0 — `CodeGraph hard-evidence index matches the worktree`, WARN 은 codegraphcontext 하나 |
| GBrain 부재(PATH 에서 `~/.bun/bin` 제거) | `analysis/verify/no-gbrain-path.txt` | `command -v gbrain` rc 127, `make sdd-doctor` rc 0, `make sdd-check` rc 0 |
| CodeGraph stale 은 여전히 FAIL | `analysis/verify/stale-still-fails.txt` | 위 로그를 작업 트리에 넣은 직후(sync 없이) `check_index_freshness.py` rc 1 · `FAIL: CodeGraph hard-evidence index is missing or stale` |
| `openspec validate a214-gbrain-removal --strict` | `analysis/verify/openspec-validate-strict.txt` | valid rc 0 |
| `openspec validate --all` | `analysis/verify/openspec-validate-all.txt` | 54 passed · 0 failed rc 0 |
| 남은 참조 | `analysis/verify/rg-after.txt` | 731 줄 전부 분류, 미분류 0 |

- 이 기록 · 로그 커밋 뒤에는 fingerprint 가 다시 바뀌므로 종결 때 `make sdd-sync` 를 다시 돌려야 `make sdd-check` 가 통과한다(위 stale 실측과 같은 기전).
- 실행하지 않은 것: 전체 `go test ./...` · `make gate`(사용자 명시 요청 전), GBrain 명령(금지), archive.
