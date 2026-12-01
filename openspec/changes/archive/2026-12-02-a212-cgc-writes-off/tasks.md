# a212 tasks

> 착수 2026-12-02(base `bb3a0dd9c`, 브랜치 `tools/a212-cgc-writes-off`, worktree `/home/daniel/tossos-work/a212`). 사용자 승인 2026-12-02 「2 진행」 · 「이대로」(Manager 계약 a212).

## 1. 계약

- [x] 1.1 Story `STORY-TOS-a212` 을 registry · `FEAT-TOS-001`(도구 선례 a202 · a210 · a213) 에 등록하고 proposal · tasks · review 를 쓴다.
  `sdd-workflow` 의 「Full SDD 단계의 완전한 실행」이 CGC 를 MUST 순서에 넣고 있어 `skip_specs` 대신 MODIFIED delta(CGC 선택 · `TOSSOS_CGC_ENABLED` 계약).
  `openspec validate a212-cgc-writes-off --strict` 통과, tracker 재생성 + `--check`.
- [x] 1.2 기억 회고 `scripts/memory-recall.sh "codegraphcontext"` — file primary 결과 0건, gbrain advisory 출력 없음.

## 2. 시험(RED)

- [x] 2.1 `tools/sdd/test_sdd_sync.py`: 플래그 미설정 · `0` · `yes` → codegraphcontext 명령 0 · 건너뜀 한 줄 · failures/successes 에 CGC 없음,
  플래그 `1` → stats 뒤 update(정상) / index(stats 실패) 그대로. CGC 를 켠 채 쓰인 기존 시험 — `test_sdd_sync.py` 4 개 · `test_sdd_doctor.py` `test_sync_reports_all_missing_indexers` 1 개 — 는 `TOSSOS_CGC_ENABLED=1` 로 고정.
- [x] 2.2 `tools/sdd-history/test_sdd_history.py`: `refresh()` 가 플래그 미설정 · `0` 이면 codegraphcontext 를 안 부르고 codegraph sync 는 부름, `1` 이면 부름.
- [x] 2.3 RED 원문 `analysis/red.out.txt`.

## 3. 구현(GREEN)

- [x] 3.1 `refresh_indexes.refresh`: `TOSSOS_CGC_ENABLED == "1"` 일 때만 cgc 줄.
- [x] 3.2 `sdd_sync.sync`: 끔이면 CGC 블록 전체를 건너뛰고 한 줄 출력, failures · successes 불변.
- [x] 3.3 GREEN 원문 `analysis/green.out.txt` — 두 discover + `check_agent_config_sync.py`.
- [x] 3.4 호출 자리 전수 `rg -n 'codegraphcontext|\bcgc\b' tools/ Makefile .githooks/ .github/ scripts/` → `analysis/call-sites.txt`.

## 4. 문서

- [x] 4.1 `docs/WORKFLOW.md` 「CodeGraphContext 현재 상태」 · 4·5단계 포인터 · 표 · 완료 보고 · 실행 순서 문구 갱신. `python3 -m unittest tools.sdd.test_workflow_contract` 통과.

## 4b. 적대적 리뷰 수정 라운드(Manager 지시 2026-12-02)

- [x] 4b.1 [P2-1] WORKFLOW: 기본 끔은 체크아웃 단위(옛 worktree 는 여전히 cgc 를 부름) 한 줄.
- [x] 4b.2 [P2-2] `.claude/settings.json` 의 `codegraphcontext stats/report` 자동 허용 두 줄 제거. `check_agent_config_sync.py` rc 0(그 목록은 넓은 자동 허용 **금지** 목록). `.codex/` 동등 규칙 0.
- [x] 4b.3 [P3-1] spec: MODIFIED 는 순서 목록 안 「(선택 …)」만, 도구 계약은 ADDED 요구사항으로. 요구사항 본문 403 · 341 자(< 500), strict valid.
- [x] 4b.4 [P3-2] 시험: 끔 + `full=True` → cgc 0, refresh 끔 값에 `true` · `" 1"` · `"1 "`. 사본 변이 셋(`analysis/mutants-round2.txt`)이 1차 시험은 통과 · 2차 시험은 FAIL.
- [x] 4b.5 [P3-3] WORKFLOW: 켠 경우 worker 는 락을 먼저 잡은 프로세스의 환경으로 큐 전체를 처리 — 모든 세션에서 같게.
- [x] 4b.6 [P3-4] `sdd_doctor`: `codegraphcontext` 선택 도구(WARN, rc 판정 제외). RED `analysis/red-round2.out.txt` → GREEN `analysis/green-round2.out.txt`.
- [x] 4b.7 [P3-5] WORKFLOW 「CLI 로만 쓰며, a212 부터는 `TOSSOS_CGC_ENABLED=1` 일 때만 부른다」.

## 5. 리뷰 · 종결 (Manager · 사용자 지시 대기)

- [x] 5.1 적대적 리뷰 → gstack 리뷰 → 처분을 `review.md` 에.
  — 적대적 리뷰 P2-1 · P2-2 · P3-1~5 는 4b 수정 라운드, gstack 리뷰(mergeable) 처분 표 6 건은 `review.md`.
- [x] 5.2 Manager 독립 검증.
  — `f44a2eb5b` 병합 전 Manager 실행: `tools/sdd` 122 OK · `tools/sdd-history` 48 OK · config sync rc 0 · strict valid · Go diff 0(`review.md`).
- [x] 5.3 착지 기록 → origin/main merge → 완료 게이트(사용자 명시 요청 시) → archive → Story 경로 · PM sync.
  — 사용자 「a212·a213 게이트 승인」(2026-12-02). 착지 기록 not-applicable(번들 0) → `git merge origin/main`(fast-forward `d477631e7`) →
  이 체크 · tracker 재생성 → sdd-sync → sdd-check → `make gate CHANGE=a212-cgc-writes-off` → archive · Story 경로 · push(feature 브랜치), main 병합은 Manager.
  게이트 2단계가 자기 change 의 미완료 줄도 세므로 gate 전에 체크함(a206 3.3 · a211 3.1 선례). gate 결과는 `review.md` 「완료 게이트」.
