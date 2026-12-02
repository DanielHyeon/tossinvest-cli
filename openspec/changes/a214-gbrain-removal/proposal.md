# a214 — GBrain 을 TossOS 개발 도구에서 제거한다

> **상태: 1단계(계약), 도구·문서 change — High-risk 아님.** Story `STORY-TOS-a214`(FEAT-TOS-001, 도구 선례 a202 · a210 · a212 · a213). 작성: Manager(2026-12-03).
> 증거: `analysis/evidence.md`(Opus, 커밋 `2dbe9357d`). 사용자 결정: 2026-12-02 「이대로」(도구 · 기억 처분 — GBrain 제거), 2026-12-03 「a214 진행」.

## Why

| 사실 | 근거 |
|---|---|
| `make sdd-sync` 의 GBrain 단계가 1800초 시한에 반복 실패한다 — 2026-12-02 실측 30분 46초, a216 종결에서도 `incomplete: - gbrain project sync`(rc 2) | evidence §Q2, a216 archive `analysis/gate/sdd-sync.log` |
| GBrain 은 advisory 다 — 게이트는 stale WARN 만 내고 rc 에 넣지 않는다. 그런데 `sdd_doctor` 는 `gbrain` 을 **필수 도구**로 요구한다 | `check_index_freshness.check()` 118-120, `sdd_doctor.TOOLS` 22(evidence §Q2) |
| 데이터가 체크아웃마다 쌓인다 — primary 1.4 G, 연결 worktree 각 766 M, 합계 약 3.7 G | evidence §Q4 |
| 기억 역할은 2026-12-02 에 다시 정했다: ai-memory = 단기, Hindsight = 장기 정본, 파일 기억 = episodic. GBrain 에 남은 역할이 없다 | 전역 지침 「TossOS exception」 |

## What Changes

1. **동작 경로에서 GBrain 을 뺀다**: `tools/sdd/gbrain_project.py` 삭제, `sdd_sync.sync` 의 GBrain 블록과 `--no-gbrain`/`include_gbrain` 인자 삭제(옛 플래그는 argparse 오류 — 호환 분기를 두지 않음), `sdd_doctor` 의 필수 도구 · 파일 목록에서 `gbrain` · `.gbrain-source` 삭제, `check_index_freshness.ADVISORY_INDEXES` 에서 GBrain 삭제, `scripts/memory-recall.sh` 의 GBrain 경로 삭제, `.mcp.json` · `.codex/config.toml` · `.claude/settings.json` 의 GBrain 등록 삭제, `.gbrain-source` 삭제, Makefile 주석.
2. **시험**: GBrain 전용 시험 파일 둘과 그 fixture 삭제, `test_sdd_sync.py` 의 GBrain 시험 삭제 · 남는 시험 인자 수정, `test_sdd_doctor.py` · `test_index_freshness.py`(27 · 47 의 경고 수 — 파일에 "gbrain" 글자가 없는 숨은 결합) · `scripts/test_memory_scripts.py` 수정. 「GBrain 없이 sync · doctor · freshness 가 통과한다」를 시험으로 고정.
3. **정본 지침**: `CLAUDE.md` 「GBrain Search Guidance」 절과 `setup-gbrain` 라우팅 줄 삭제(검색은 `rg` · CodeGraph), `.claude/CLAUDE.md` 의 GBrain 줄(SDD_SHARED 안 150 · 밖 244), `.codex/agents.md` 는 `check_agent_config_sync.py --generate` 로 재생성, `AGENTS.md`, `docs/WORKFLOW.md`(「GBrain 단일 프로세스와 busy 복구」 절 포함), `docs/frameworks/sdd.md`, `docs/memory/README.md`.
4. **정본 spec**: `gbrain-codex-mcp-startup` capability 폐기(요구 둘 REMOVED + `retire_capabilities: true` — 없으면 archive 가 「Spec must have at least one requirement」로 멈춤, evidence §Q3 실측), `sdd-workflow` 의 GBrain 요구 셋 REMOVED, 「두 계층 기억」 MODIFIED.

## 이 change 가 하지 않는 것

- **데이터 삭제**: `.sdd/gbrain-home/`(약 3.7 G)은 지우지 않는다 — 되돌릴 수 없으므로 병합 뒤 사람이 따로 결정. 그래서 `.gitignore:76` 은 남긴다(지우면 데이터가 fingerprint 계산과 실수 커밋에 노출됨).
- **전역 gbrain**: `~/.bun/bin/gbrain` · `~/.gbrain` 은 ArkOS · StockOS 가 쓴다 — 건드리지 않는다. 비추적 `.claude/settings.local.json` 정리는 사람 결정.
- `check_agent_config_sync` 의 GBrain 거부 목록 2줄은 **유지** — `check_agent_config_sync.py:106-118` 의 거부 목록은 `.claude/settings.json` `permissions.allow` 에 GBrain 도구 이름이 다시 들어오는 것을 막는다(정확한 문자열 일치). MCP 재등록 가드는 `test_sdd_without_gbrain.py::AgentConfigWithoutGBrainTest`.
- 「Full SDD 권위 계층」 요구(spec 105-539, GBrain 언급은 107)는 고치지 않는다 — 「CodeGraphContext·GBrain·기억·관측 그래프는 advisory」 문장은 제거 뒤에도 참이다.
- 역사 기록(지난 handoff · episode · ledger · 다른 change 의 analysis · 아카이브된 Story)은 고치지 않는다. PM 생성물은 재생성 결과만 따른다.
- CodeGraph · CodeGraphContext 동작 변경.

## Capabilities

### Removed Capabilities
- `gbrain-codex-mcp-startup`: TossOS 가 GBrain MCP 를 등록 · 기동하지 않으므로 폐기.

### Modified Capabilities
- `sdd-workflow`: GBrain 단일 프로세스 · contention · 중복 복구 요구 삭제, 「두 계층 기억」에서 GBrain 보조 계층 의무 삭제.

## Impact

- 편집하는 기존 Python 함수(게이트 ⑤ 는 Go 만 요구 — Pre-Edit 에 이름으로 기록): `sdd_sync.sync`, `sdd_sync.main`; 시험 함수 본문 5(evidence 「편집할 함수 목록」). 모듈 상수 `ADVISORY_INDEXES` · `TOOLS` · `FILES`. Go 변경 0.
- **게이트 판정 입력이 바뀐다**: doctor 의 필수 도구 목록과 ⑥ 의 advisory 색인 목록. 그래서 리뷰는 「GBrain 이 없는 기계에서 doctor · sdd-check · gate ⑥ 이 통과하고, CodeGraph stale 은 여전히 FAIL 한다」를 확인해야 한다.
- 엔진 · 주문 · 콘솔 · 운영 배포 영향 0(이미지 재빌드 불필요 — 개발 도구만).
- 비례 원칙: FLM · 변이 원장 · 다중 적대 리뷰는 not-applicable(Go 함수 변경 0, High-risk 경로 0). 적대적 리뷰 1 + gstack 리뷰 1 은 수행(Manager 상시 지시).
