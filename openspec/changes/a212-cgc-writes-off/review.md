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
- 바꾸지 않는 것: `sdd_doctor` 의 `codegraphcontext --help`, `check_index_freshness` 의 CGC advisory 경고, codegraph · GBrain 단계, 훅 등록.
- 불변식: 플래그 `1` 이면 이전 명령 · 순서 · 실패 처리 그대로. 플래그 없음이면 cgc 프로세스 0.
- 설정 · DB · journal 변경: 없음. rollback: 커밋 revert.
- 안전 불변식 §0: 주문 · 토글 · 계좌 경로 무관 — 통과.

## 선택한 시험과 이유 · 미실행 범위

- `python3 -m unittest discover -s tools/sdd -p 'test_*.py'` — `sdd_sync` 시험과 `test_workflow_contract`(WORKFLOW 문구 계약)가 여기 있다.
- `python3 -m unittest discover -s tools/sdd-history -p 'test_*.py'` — `refresh_indexes` 시험.
- `python3 tools/sdd/check_agent_config_sync.py` — 에이전트 설정 정본 동기.
- 미실행: `make test` · `make sdd-check` · `make sdd-sync`(실제 cgc 를 부르지 않기 위해, 그리고 전체 범위) · `make gate`(사용자 명시 요청 없음) · Go 시험(Go diff 0).
