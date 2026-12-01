# a212 — TossOS 도구가 공유 CodeGraphContext DB 에 쓰지 않는다

## Why

CodeGraphContext(CGC) DB `~/.codegraphcontext/global` 은 모든 프로젝트가 공유한다. 지금 FalkorDB 소켓이 지워져 cgc 가 KùzuDB 로
넘어가고, 그 배타 잠금은 다른 프로젝트(측정 시점 ArkOS)의 `cgc mcp start` 가 쥐고 있다(`docs/WORKFLOW.md`
「CodeGraphContext 현재 상태」, `bb3a0dd9c`). TossOS 는 CGC 를 「현재 미가동」으로 표시했지만 자기 도구가 계속 cgc 쓰기 명령을 보낸다.

- `tools/sdd-history/refresh_indexes.py:176` `refresh()` 의 `codegraphcontext update . --quiet` — 에이전트 저장 훅
  (`agent_save_hook.py`, `.claude/settings.json` · `.codex/hooks.json`)과 post-commit 이 예약한다.
- `tools/sdd/sdd_sync.py:162-190` — `stats` 가 실패하면 `index .`(전체 색인), `--full` 이면 `index . --force`, 아니면 `update`.
  그리고 CGC 실패만으로도 `make sdd-sync` 가 rc 1 · `[sdd-sync] incomplete` 를 낸다.

잠금이 풀리면 이 쓰기가 공유 kuzudb 에 들어가 다른 프로젝트를 잠글 수 있고, cgc health check 는 실패 시 소켓을 지운다(소켓 삭제 기전 후보).
사용자 승인 2026-12-02 「2 진행」 · 「이대로」(Manager 계약 a212): CGC 는 선택 계층이 되고, TossOS 도구는 기본으로 cgc 를 부르지 않는다.

## What Changes

- 환경변수 `TOSSOS_CGC_ENABLED=1` 일 때만 위 두 자리의 cgc 명령을 실행한다. 미설정 · 다른 값(`0` 포함)은 끔.
  기존 `TOSSOS_CONTEXT_GRAPH_SYNC` · `TOSSOS_TYPEDB_SYNC` 와 같은 `== "1"` 관례를 따른다.
- `refresh_indexes.refresh`: 끔이면 cgc 줄만 건너뜀(codegraph sync · 다른 단계 그대로).
- `sdd_sync.sync`: 끔이면 CGC 단계 전체(`which` · stats · index · update)를 건너뛰고 한 줄 출력
  `codegraphcontext: 건너뜀 — TOSSOS_CGC_ENABLED≠1(docs/WORKFLOW.md 「CodeGraphContext 현재 상태」)`.
  failures 에도 successes 에도 넣지 않는다 — CGC 만으로 rc 1 · `incomplete` 가 되지 않고, index-state 에 CGC 신선 기록도 생기지 않는다.
- 켬(`1`)이면 이전 동작 그대로(stats → index/update, 실패는 incomplete).
- 2차(적대적 리뷰 반영): `sdd_doctor` 는 `codegraphcontext` 를 선택 도구로 표시(`required: False`) — CLI 가 없어도 WARN 만, rc 불변.
  `.claude/settings.json` 의 `Bash(codegraphcontext stats *)` · `Bash(codegraphcontext report *)` 자동 허용 두 줄 제거.
- `docs/WORKFLOW.md` 「CodeGraphContext 현재 상태」 · 4·5단계 포인터: 상태 문구를 「선택(있으면 쓰고 없으면 사유 한 줄) — 현재는 공유 DB 고장으로 미가동」으로,
  쓰기 문단을 「a212 부터 기본으로 cgc 를 부르지 않음 — `TOSSOS_CGC_ENABLED=1` 일 때만」으로, 「영향」의 rc 1 문장과 a212 예외 문장을 갱신,
  사람 복구 절차에 「복구 확인 뒤 `TOSSOS_CGC_ENABLED=1`」.

## Non-goals

- cgc · redis · `~/.codegraphcontext` 상태 변경, CGC 복구, 다른 프로젝트 설정.
- `check_index_freshness` 의 CGC advisory 경고(미가동이라는 사실을 보여 줌) — 바꾸지 않음. `sdd_doctor` 의 `--help` 탐침 자체도 그대로다
  (2차: CLI 가 없을 때의 판정만 WARN 으로 — What Changes 참고). doctor 의 gbrain 항목은 a214 몫.
- `TOSSOS_CGC_ENABLED` 를 `.env` · Makefile · 훅 설정에 심는 것(켜는 것은 복구 뒤 사람 결정).

## Capabilities

### Modified Capabilities

- `sdd-workflow` — MODIFIED 「Full SDD 단계의 완전한 실행」: 순서 목록의 CodeGraphContext 에 「(선택 — 있으면 쓰고 없으면 `not-applicable` 한 줄)」.
  ADDED 「CodeGraphContext 는 선택이고 TossOS 도구는 기본으로 부르지 않는다」: 선택성이 「완전한 실행」과 「Full SDD 권위 계층」 두 순서에 모두 적용됨,
  `TOSSOS_CGC_ENABLED` 도구 계약, doctor WARN 시나리오. 「권위 계층」은 본문이 길어 MODIFIED 로 옮기지 않는다.

## Impact

- 위험 등급: 도구(비 High-risk). 주문 · 손절 · 익절 · 사이징 · Guardian · 원장 · 대사 · 인증 · 체결 경로와 게이트 판정 로직 불변.
- 영향 파일: `tools/sdd/sdd_sync.py`, `tools/sdd-history/refresh_indexes.py`, `tools/sdd/sdd_doctor.py`, `.claude/settings.json`,
  시험 세 파일(`tools/sdd/test_sdd_sync.py` · `tools/sdd/test_sdd_doctor.py` · `tools/sdd-history/test_sdd_history.py`), `docs/WORKFLOW.md`, 이 change · PM.
- Go diff 0 → gate ⑤ 대상 기존 Go 함수 0.
- 행동 변화:
  - 플래그 없는 워크스테이션에서 저장 훅 · post-commit · `make sdd-sync`(`--full` 포함)가 cgc 를 부르지 않고, `make sdd-sync` 는 CGC 만으로 incomplete 가 되지 않는다.
    `make sdd-check` 의 CGC advisory 경고는 그대로 남는다.
  - `codegraphcontext` CLI 없음: `sdd-doctor` FAIL rc 1 → WARN rc 0.
  - `.claude/settings.json` 의 `codegraphcontext stats/report` 자동 허용 제거.
