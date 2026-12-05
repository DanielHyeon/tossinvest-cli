# a228 dead-code — CGC 를 뺀 뒤 빈 장치의 처분(tasks 3.2)

측정 2026-12-05, worktree `/home/daniel/tossos-work/a228`. 편집 전 = HEAD `da6fa8de5`(RED 커밋, 생산 코드는 base 와 같음),
범위 `tools Makefile .githooks .github scripts`(`git grep -n -- <심볼> HEAD -- …`), 편집 뒤 = 워킹트리 `rg` (archive change 제외 저장소 전체).

## 1. `sdd_doctor.OPTIONAL_TOOLS` — 삭제

| 심볼 | 편집 전 자리 | 원소 | 편집 뒤 |
| --- | --- | --- | --- |
| `OPTIONAL_TOOLS` | `tools/sdd/sdd_doctor.py:25`(정의) · `:202`(`report()` 루프) — 2 자리, 둘 다 같은 파일 | `{"codegraphcontext"}` 하나 | 0 자리(`rg` rc 1) |
| rc 판정의 `if status.get("required") is not False` | `tools/sdd/sdd_doctor.py:240` — 1 자리 | — | 삭제 |

- `OPTIONAL_TOOLS` 의 유일한 원소가 CGC 였으므로 탐침을 지우면 빈 집합이 됨 → 정의 · 루프 삭제.
- rc 판정의 `required is not False` 거름은 a212(`c83866c36`)가 `OPTIONAL_TOOLS` 와 함께 넣은 것(`git blame`)이고,
  rc 를 세는 네 묶음(`tools` · `skills` · `python_modules` · `files`)에서 `required: False` 를 다는 자리는 `OPTIONAL_TOOLS` 루프뿐이었음
  (`service_status` 의 `required: False` 는 `services` 묶음이라 원래 rc 판정 밖). 그래서 거름도 삭제하고 a212 이전 모양으로 되돌림.
- **남김**: 출력 표시줄의 `WARN if status.get("required") is False`(`sdd_doctor.py:228`, 원 커밋 `b12669558`) — `services` 묶음
  (`typedb(shared)` · `neo4j(shared)`)이 계속 쓰는 표시라 소비자가 있음.
- 시험: `test_an_optional_tool_failure_does_not_fail_doctor`(장치 전용) 삭제, `test_doctor_does_not_probe_codegraphcontext` 가
  `tools` 묶음에 `required` 키가 하나도 없음을 단언, `test_missing_required_cli_still_fails_doctor` 는 그대로 통과.

## 2. `check_index_freshness.ADVISORY_INDEXES` · advisory 경고 — 삭제

| 심볼 | 편집 전 자리 | 원소 | 편집 뒤 |
| --- | --- | --- | --- |
| `ADVISORY_INDEXES` | `tools/sdd/check_index_freshness.py:18`(정의) · `:119`(`check()` 루프) — 2 자리 | `("codegraphcontext",)` 하나 | 0 자리 |
| `check()` 의 `warnings` 반환 | 정의 `:112` · `:121` · `:122`, 소비 `main()` `:129-131` — 같은 파일 | — | 삭제(`check()` 는 `list[str]` errors 만) |

- `check()` 의 호출자(편집 전): `check_index_freshness.main()` 1 · `tools/sdd/test_index_freshness.py` 2 자리. 다른 모듈의 `freshness.check` /
  `from check_index_freshness import check` 는 0(`sdd_sync.py` 는 `record_index_state` 만 import, `test_sdd_without_gbrain.py` 는 `main()` 만 부름).
  Makefile `sdd-check` 는 스크립트를 실행해 rc 만 봄(`Makefile:174`) — 출력의 `WARN` 줄을 읽는 소비자 0
  (`rg 'index-freshness\] WARN|advisory index'` → 생산 · 시험 소비자 0).
- 원소가 CGC 하나뿐이라 지우면 루프 · `warnings` 목록 · `main()` 의 WARN 출력이 항상 비는 장치가 됨 → 모두 삭제, 반환형을 `list[str]` 로 줄이고
  두 시험 자리를 새 반환형으로 고침.
- **남김**: `HARD_INDEX` 판정과 `codegraph_index_status()` 탐침, `record_index_state()`(sdd_sync 가 codegraph 성공을 기록) — hard 판정 경로라 불변.
  index-state.json 에 남은 옛 `codegraphcontext` 기록은 읽지 않음(시험 `test_recorded_hard_index_passes_and_prints_no_warning` 가 옛 기록을 심고 잼).

## 3. 그 밖

- `sdd_sync.py`: CGC 블록과 함께 쓰던 `import os` 가 남은 코드에서 0 자리가 되어 삭제. `subprocess` 는 `run()` 이 계속 씀(남김).
- `refresh_indexes.py`: `os` 는 다른 갈래(`TOSSOS_CONTEXT_GRAPH_SYNC` 등)가 계속 씀(남김).
- `test_sdd_without_gbrain.py`: CGC 플래그를 빼는 `environ_without_cgc()` 와 그 패치를 삭제(CGC 갈래가 없어 무관), 그 뒤 0 자리가 된 `import os` 삭제.
- `check_agent_config_sync.py` 의 `Bash(codegraphcontext *)` 는 넓은 자동 허용 **금지** 목록이라 남김(proposal Non-goals).
