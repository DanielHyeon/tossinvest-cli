# a228 tasks

> 착수 2026-12-05(base `c8d5f7908`, 브랜치 `tools/a228-retire-codegraphcontext`, worktree `/home/daniel/tossos-work/a228`).
> 사용자 결정 2026-12-05 「1번으로 진행해, 디렉터리 삭제도 승인」(a227 「CGC 무대체 은퇴」). 도구 · 문서 change, 비 High-risk.

## 1. 계약

- [x] 1.1 Manager: proposal · spec delta(sdd-workflow MODIFIED 2 · ADDED 1 · REMOVED 1) · tasks. 기억 회고(Hindsight `tossos-dev-episodes` — a212 「TOSSOS_CGC_ENABLED=1 일 때만」 사실, 현재 코드와 일치).
- [x] 1.2 Story `STORY-TOS-a228` 을 registry · `FEAT-TOS-001`(도구 선례 a212) 에 등록, tracker 재생성 + `--check`, `openspec validate a228-retire-codegraphcontext --strict`.
  — `docs/pm/portfolio/stories/STORY-TOS-a228.yaml` · registry · `FEAT-TOS-001` 등록, `generate_master_tracker.py` rc 0 · `--check` rc 0(「hierarchy and generated trackers are current」), strict 「valid」 rc 0.

## 2. 시험(RED)

- [x] 2.1 `tools/sdd/test_sdd_sync.py`: CGC 를 켠 채 고정하던 시험을 「플래그 미설정 · `1` 둘 다 cgc 0 · 출력 · failures · successes 에 CGC 없음(full 포함)」 으로 바꾼다.
  — `CodeGraphContextRetiredTest` 4 시험(플래그 None · `1` × full False · True, cgc CLI 없음, codegraph 실패 · 없음 갈래 유지).
- [x] 2.2 `tools/sdd-history/test_sdd_history.py`: `refresh()` 가 플래그 `1` 이어도 cgc 를 안 부르고 codegraph sync 는 부른다.
  — `test_refresh_never_sends_codegraphcontext_even_with_the_old_flag`(None · `1` → `[["codegraph","sync",".","--quiet"]]` 만).
- [x] 2.3 `tools/sdd/test_sdd_doctor.py` · `test_index_freshness.py` · `test_sdd_without_gbrain.py`: doctor 결과에 codegraphcontext 키 없음, freshness 가 CGC 경고 없음. CGC 전용 시험(선택 도구 WARN 등)은 삭제.
  — doctor: `test_missing_codegraphcontext_is_advisory` → `test_doctor_does_not_probe_codegraphcontext`, `test_an_optional_tool_failure_does_not_fail_doctor` 삭제, `test_sync_reports_all_missing_indexers` 기대 `["codegraph missing"]`(플래그 `1`).
    freshness: 두 시험이 경고 없음 · 옛 CGC 기록 무시 · `check()` 는 errors 만. without_gbrain: CGC 플래그 사본 `environ_without_cgc` 삭제(무관해짐).
- [x] 2.4 RED 원문 `analysis/red.out.txt`(바뀐 시험이 현재 코드에서 실패함을 보임).
  — `tools/sdd` Ran 101 · FAILED (failures=10) rc 1, `tools/sdd-history` Ran 47 · FAILED (failures=1) rc 1.

## 3. 구현(GREEN)

- [x] 3.1 `sdd_sync.py` CGC 단계 · 플래그 삭제. `refresh_indexes.py` cgc 줄 · 플래그 삭제.
  — `sync()` 는 codegraph 단계 + `record_index_state` 만(실패 처리 불변), 0 자리가 된 `import os` 삭제. `refresh()` 는 codegraph sync 줄 뒤 바로 이벤트 갈래.
- [x] 3.2 `sdd_doctor.py` 탐침 삭제 — `OPTIONAL_TOOLS` 소비자가 없으면 장치 삭제. `check_index_freshness.py` CGC 삭제 — `ADVISORY_INDEXES` 가 비면 장치 삭제. 지운 장치 · 남긴 장치와 그 이유를 `analysis/dead-code.md` 에.
  — `OPTIONAL_TOOLS`(2 자리 · 원소 CGC 하나) · rc 거름 `required is not False`(a212 `c83866c36`) 삭제, 표시용 WARN 은 services 가 써서 남김.
    `ADVISORY_INDEXES`(2 자리 · 원소 CGC 하나) · `warnings` 반환 · WARN 출력 삭제, `check()` 는 errors 만(외부 호출자 0, 시험 2 자리 갱신).
- [x] 3.3 GREEN 원문 `analysis/green.out.txt` — Acceptance 4 의 명령 전부.
  — `tools/sdd` Ran 101 OK rc 0 · `tools/sdd-history` Ran 47 OK rc 0 · `tools.sdd.test_workflow_contract` Ran 4 OK rc 0 · `check_agent_config_sync.py` rc 0.

## 4. 문서

- [x] 4.1 `CLAUDE.md` · `.claude/CLAUDE.md` · `.codex/agents.md`(SDD_SHARED 같은 편집) · `AGENTS.md` · `docs/frameworks/sdd.md`.
  — Full SDD 순서 · advisory 목록에서 CGC 삭제, 에이전트 실행 순서 4 줄 삭제 후 1~9 재번호, sdd.md Evidence stack 행 삭제. `check_agent_config_sync.py` rc 0. 하네스 주석 절(SDD_SHARED 밖)은 무변경 — 그 안의 `tools/sdd/sdd_sync.py:39-44` 인용은 `import os` 삭제로 한 줄 당겨졌으나 init 갈래(새 40~41행)를 여전히 감쌈.
- [x] 4.2 `docs/WORKFLOW.md` — CGC 단계 · 표 · 설치 · 질의 · 보고 문구 삭제, 「CodeGraphContext 현재 상태」 → 「CodeGraphContext 은퇴(2026-12-05)」 짧은 절.
  — 권위 경계 · 도구 계층 표 행 삭제, 4계층 앵커 문구, SDD 사이클 4단계 삭제 후 0~10 재번호(증거 조정 = 4단계, CodeGraph ↔ HEAD 두 파일), 단계별 강제 지점 표 재번호,
    코드 증거 · 설치 확인 · 설치 · 최초 초기화 · 직접 질의 · 공식 문서 · `make sdd-sync` 주석 · sdd-check 설명 · Pre-Edit · 완료 보고 · 실행 순서 5 의 CGC 문구 삭제. 재번호에 맞춰 `tools/sdd/test_workflow_contract.py` 주석 2 줄(「5단계」→4 · 「6단계」→5) 갱신.
    문서 편집 뒤 재실행 `analysis/green.out.txt` 끝 절: tools/sdd 101 OK · sdd-history 47 OK · workflow_contract 4 OK · config sync rc 0.
- [x] 4.3 잔여 전수 `analysis/residue.txt`(Acceptance 1).
  — 56 줄: [가] 은퇴 절 9 · [나] 금지 목록 1 · [다] 「부르지 않음」 시험 29 · [라] main spec 17(전부 delta 의 MODIFIED 2 · REMOVED 1 블록 안 — archive 때 사라지고 ADDED 은퇴 요구가 들어옴, Manager 판단 필요). 분류 밖(??) 0.

## 5. 리뷰 · 종결

- [ ] 5.1 구현 적대 리뷰(별도 에이전트) → 처분 → gstack review → 처분, `review.md`. 변이 원장 · 다중 적대 리뷰는 `not-applicable — 도구 · 문서, 게이트 판정 불변`.
- [ ] 5.2 Manager 독립 검증.
- [ ] 5.3 착지 기록(필요 시) → origin/main merge → 완료 게이트(사용자 승인 범위) → archive → Story 경로 · PM sync → `openspec validate --all` → push. Manager main 병합.
