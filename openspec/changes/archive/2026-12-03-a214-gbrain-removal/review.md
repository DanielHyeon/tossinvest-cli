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

바꾸지 않는 것: `tools/sdd/check_agent_config_sync.py::check` 의 GBrain 거부 목록 2 줄(Manager 결정). `check_agent_config_sync.py:106-118` 의 거부 목록은 `.claude/settings.json` `permissions.allow` 에 GBrain 도구 이름이 다시 들어오는 것을 막는다(정확한 문자열 일치). MCP 재등록 가드는 `test_sdd_without_gbrain.py::AgentConfigWithoutGBrainTest`.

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
  CodeGraph hard-evidence stale → FAIL 은 그대로(GREEN 시험이 단언 — 그 불변식이 시험으로 고정됨은 적대적 리뷰 변이 M1 이 보였다, 아래 「적대적 리뷰 1회」).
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
| RED(편집 전 HEAD `7b9aed864`) | `analysis/tdd/red.txt` | `test_sdd_without_gbrain` 10 시험 FAIL 9 · ERROR 1(`.gbrain-source` 없음 → FileNotFoundError), `test_memory_scripts` FAIL 1. **정정(적대적 리뷰 P3-3)**: `test_a_stale_hard_index_still_fails` · `test_a_missing_codegraph_still_fails` 의 RED 사유는 stale · codegraph 실패가 아니라 GBrain 문구(`gbrain advisory` WARN · `gbrain missing`)였다 — 두 불변식은 편집 전에도 참이라 RED 가 그것을 재지 않았다. stale 불변식이 시험으로 고정됨은 리뷰어 변이 M1 이 보였다 |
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

## 적대적 리뷰 1회 (2026-12-03, 다른 컨텍스트, HEAD `e2df85906` — Manager 전달)

요약: **P0 0 · P1 0 · P2 1 · P3 4.** 생산 동작 결함 없음. 남은 것은 문서 정합 1 · 시험 강도 2 · 서술 정정 1 · 문서 표 1.

| # | 발견 | 처분(Manager 원문) | 반영 |
|---|---|---|---|
| P2-1 | 정본 spec 107 「Full SDD 권위 계층」의 GBrain 언급이 archive 뒤에도 남음 | **문장은 고치지 않는다**(Manager 결정 — 435줄 요구 MODIFIED 의 위험이 이득보다 큼; 문장은 「advisory 이며 대체하지 않는다」라 제거 뒤에도 참). proposal.md 「하지 않는 것」의 「(435줄)」 위치 표기를 「(spec 105-539, GBrain 언급은 107)」로 정정하고, 「정본 spec 107 에 GBrain 이 advisory 계층으로 이름만 남는다 — 다음 지침 정리(CLAUDE.md 재구성) 때 함께 정리할 후보」를 issues.md(없으면 새로)에 한 줄. | `proposal.md` 위치 표기 정정, `issues.md` 신설(I1) |
| P3-1 | `scripts/test_memory_scripts.py` 의 가짜 gbrain 이 호출을 기록하지 않아 직접 `gbrain` 을 부르는 경로가 다시 생겨도 통과 | 가짜 gbrain 이 호출을 `CALL_LOG` 에 기록하게 하고 「gbrain 호출 0」을 단언. 리뷰어 변이 M4(스크립트 끝에 `if command -v gbrain …; then gbrain query "$QUERY" \|\| true; fi`)를 사본에서 넣어 시험이 FAIL 하는지 확인 → 원문을 analysis/verify/ 에. | 가짜 gbrain 기록 + `gbrain ` 호출 0 단언. `analysis/verify/m4-memory-recall-mutation.txt`: 무변이 사본 OK rc 0 · M4 사본 FAIL rc 1(`['gbrain query query'] != []`) · 수정 전 시험 + M4 는 OK rc 0(리뷰어 관찰 재현) |
| P3-2 | `tools/sdd/test_sdd_sync.py` 끝의 `if __name__ == "__main__": unittest.main()` 이 2.2 정리 때 빠짐 | 복원, 직접 실행으로 시험 수 > 0 확인. | 복원. `python3 test_sdd_sync.py` → `Ran 8 tests` OK |
| P3-3 | review.md RED 서술이 stale · codegraph 불변식까지 RED 가 잰 것처럼 읽힘 | review.md 의 RED 서술 정정 — `test_a_stale_hard_index_still_fails` · `test_a_missing_codegraph_still_fails` 의 RED 사유는 GBrain 문구였고, stale 불변식은 리뷰어 변이 M1 로 고정됨을 적는다. 코드 수리 없음. | 위 「구현 · 검증 기록」 RED 줄과 Pre-Edit 게이트 입력 줄 정정 |
| P3-4 | `docs/WORKFLOW.md:39` · `:55` 기억 표가 2026-12-02 사용자 결정과 다름(파일 memory 만) | 사용자 결정(2026-12-02)과 `.claude/CLAUDE.md` 규칙 18 에 맞춘다 — 파일 기억(episodic 원문), ai-memory(단기 · 자동 기록 · 이어받기), Hindsight(bank `tossos-dev-episodes`, 장기 정본 — change 종결 retain). 두 줄만, 다른 절은 건드리지 말 것. `test_workflow_contract` 통과 확인. | 두 줄만 수정, `test_workflow_contract` · `test_agent_config_sync` OK |

### 리뷰어 변이 M1~M5 (리뷰어 원문 — 사본에서, 원본 무변이; Manager 전달)

| 변이 | 내용 | 결과 |
|---|---|---|
| M1 | hard stale 오류를 지움(`check_index_freshness.check` 의 stale 판정 무력화) | CAUGHT — `test_a_stale_hard_index_still_fails` |
| M2 | advisory 목록에 gbrain 되돌림 | CAUGHT — 4건 FAIL |
| M3 | doctor `TOOLS` 에 gbrain 되돌림 | CAUGHT — FAIL |
| M4 | `memory-recall.sh` 끝에 raw gbrain 호출(`if command -v gbrain …; then gbrain query "$QUERY" \|\| true; fi`) | 수정 전 SURVIVED → 처분 P3-1 뒤 CAUGHT(`analysis/verify/m4-memory-recall-mutation.txt`) |
| M5 | sync 가 다시 `gbrain missing` 을 넣음 | CAUGHT — 3건 FAIL |

스크래치의 `cif.bak` · `mr.bak` · `sync.bak` · `doc.bak` 는 리뷰어가 사본 작업에 쓴 백업이다(Manager 확인). 처분 반영 시작 시점 `git status` 깨끗.

## gstack 리뷰 1회 (2026-12-03, HEAD `c21383391` — Manager 전달)

판정: **「4 issues (0 critical, 4 informational)」** — 차단 · 생산 동작 결함 없음. 원문 `analysis/review/gstack-review-r1.md`.

| # | 발견 | 처분(Manager 원문) | 반영 |
|---|---|---|---|
| 1 | `.claude/CLAUDE.md:262` 의 `tools/sdd/sdd_sync.py:148-153` 인용이 낡음(헬퍼 삭제로 줄 이동) | `.claude/CLAUDE.md:262` 의 인용 `tools/sdd/sdd_sync.py:148-153` → 현재 줄(`def sync` 의 `init` 갈래, 리뷰는 37-44 로 측정 — 직접 확인해 맞는 번호로). SDD_SHARED 밖인지 확인. | `:39-44` 로 정정 — base 148-153(`successes` 줄 ~ `index --force` 줄)과 같은 범위, `.codegraph` 없음 갈래 41 · `init` 42. 줄 262 는 SDD_SHARED(6-176) 밖 — 미러 무영향 |
| 2 | `docs/WORKFLOW.md:39` · `:55` 의 「Hindsight … 장기 정본」이 같은 문서 · spec 의 파일 기억 정본 규정과 충돌 | `docs/WORKFLOW.md:39` · `:55`: Hindsight 칸에서 「정본」을 뺀다 — 「Hindsight(bank `tossos-dev-episodes`, 장기 기억 — 검증된 교훈을 change 종결 때 retain)」. 저장소 정본은 spec 대로 `docs/memory/ledger.jsonl` 파일 기억이다. 한 칸에 「정본」과 「advisory」가 같이 있지 않게. `docs/frameworks/sdd.md:14` 는 건드리지 않는다. | 두 줄에서 「정본」 제거, sdd.md 무편집 |
| 3 | proposal · review Pre-Edit 이 거부 목록의 범위를 넓게 적음 | proposal.md 「하지 않는 것」 · review.md Pre-Edit 의 거부 목록 설명을 사실대로: 「`check_agent_config_sync.py:106-118` 의 거부 목록은 `.claude/settings.json` `permissions.allow` 에 GBrain 도구 이름이 다시 들어오는 것을 막는다(정확한 문자열 일치). MCP 재등록 가드는 `test_sdd_without_gbrain.py::AgentConfigWithoutGBrainTest`」. | 두 곳 문구 교체 |
| 4 | 저장소 밖 Claude 파일 기억이 `--no-gbrain` 을 씀 | (저장소 밖 Claude 기억 — Manager 가 직접 고침, 당신은 하지 않음.) | 구현자 무접촉 |
| 결정 2 | gstack 서문이 `/sync-gbrain` 을 권함 | 루트 `CLAUDE.md` 의 `## 검색` 절에 한 줄 — 「gstack 서문이 GBrain 동기화(`/sync-gbrain`)를 권해도 TossOS 에서는 실행하지 않는다(a214 에서 제거).」 | 그 한 줄 추가 |
| 결정 3 · 4 | memory-recall `\|\| true`, 데이터 · 옛 worktree | issues.md 에 두 줄: I2 `scripts/memory-recall.sh:10` 의 `\|\| true` 가 색인 실패를 삼킴(기존 결함, 이제 유일한 recall 경로 — 후속 후보); I3 `.sdd/gbrain-home/`(약 3.7 G) 삭제는 a214 병합 뒤 사람 결정, main 을 병합하지 않은 옛 worktree 는 옛 wrapper 를 띄울 수 있음. | `issues.md` I2 · I3 |

### Gate edits RH-1 4건(시험 삭제) — **closed (Manager)**

`test_codex_gbrain_registration.py` 전체 · `test_gbrain_project.py` 전체 · `test_sdd_sync.py` `SourceProbeTest` GBrain 9 · `SourcePathDriftTest` 4.
처분: **B) Keep** — 삭제된 코드만 고정하던 시험이고 대응 spec 요구가 REMOVED.

## 종결 (2026-12-03, 종결 구현자 — 사용자 「실행」)

- **착지 기록(`landed-commit.txt`): not-applicable** — 이 change 는 Go diff 0 이고 `revision: current` 번들이 0 이라 도구가 착지를 계산하지 않는다
  (WORKFLOW 「착지 지점」: 고정 번들 0 인 change 는 받을 수 없음). 실측 `python3 tools/logic-map/check_analysis.py --change a214-gbrain-removal`
  rc 0 — `required 0 function(s) — judged at HEAD 79f204c9fce4`, `no landing recorded — no \`revision: current\` evidence pins a landing for this change`,
  `evidence complete or diff-proven exempt`. 창의 끝은 워킹트리 그대로이며 required 0 이라 gate ⑤ 판정에 영향 없음.

## 완료 게이트 (2026-12-03, 종결 구현자 — 사용자 「실행」)

선행: `make sdd-sync` rc 0(`analysis/gate/sdd-sync.log` — codegraph 「Already up to date」, CGC 건너뜀, GBrain 단계 없음), `codegraph status .` 워밍업 0.56 · 0.58 · 0.56 초.
worktree `.sdd/.venv` 있음 — `make sdd-infra` 불요.

| 회차 | HEAD | rc | 결과 | 원문 |
|---|---|---|---|---|
| 1 | `6f5fd4e42` | 2 | ①~⑦ OK, ⑧ `make test-seams` FAIL — `internal/performance` `TestMaximumAttributionGenerationIntegrityScanMeetsP95Target` p95 2.112s > 2s | `analysis/gate/gate-r1.*` |
| 2 | `6f5fd4e42` | 0 | **GATE PASS 11/11** — ⑥ WARN 은 codegraphcontext advisory 하나, ⑪ (가) strict valid · (나) 저장소 전체 오류 0(advisory: strict 5 passed · 49 failed) | `analysis/gate/gate-r2.*` |

1 회차 원인(측정): 부하 민감 시간 시험. 20 표본 중 시간순 7 · 8 번째만 2.11s · 2.49s, 나머지 1.38~1.70s. 같은 패키지가 ⑦(무태그)에서 39.2s 로 통과, ⑧ 에서 80.0s(배 걸림).
그때 병행 a217 커버리지 하네스(`btm_coverage.py` — `journal.cover.test` 반복 실행)와 로컬 LLM 서버가 돌았고 load avg 끝 시점 6.57 · 8.05 · 12.67(20 코어).
a214 는 Go diff 0 이라 이 시험의 대상 코드와 무관. 수리 없음 — 부하가 3.06 으로 내려간 뒤 1 회 재실행(2 회차 ⑧ 에서 같은 패키지 36.2s 통과). 2 회차 끝 `dirty=0`.
