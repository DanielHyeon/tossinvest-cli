# a228 — CodeGraphContext 를 TossOS SDD 에서 은퇴시킨다

## Why

2026-12-05 사용자 결정 「1번으로 진행해, 디렉터리 삭제도 승인」 — a227 측정 뒤 「CGC 무대체 은퇴」
(`openspec/changes/archive/2026-12-05-a227-gortex-isolated-trial/analysis/report.md` 「사용자 결정 … CGC 무대체 은퇴」, ROADMAP a227 절).
근거(a227 측정, Manager 독립 재계산 일치):

- 이 호스트에서 CGC 0.6.13(Kùzu) 색인 1 회 2:18:38 · RSS ≈ 27.3 GB — 운영 엔진 메모리 보호선 위 155 MiB 까지 내려감.
- 판정 칸 재현율 CGC 0.907 < CodeGraph 1.6.7 0.984. Gortex 대 CGC 는 「혼재」(표본 하나로 뒤집힘) — 대체 도구 없음.
- CGC 는 2026-12-02 부터 공유 DB 고장으로 미가동이고(유효 포착 2/56), a212 이후 change 마다 `not-applicable: CGC 미가동` 줄만 남겨 왔다.

지금 CGC 는 「선택 · 미가동」 이라는 이름으로 SDD 순서(정본 지시 3 곳 · spec 2 요구)에 남아 있고, 도구에는
`TOSSOS_CGC_ENABLED=1` 로 켜는 갈래 · doctor 탐침 · freshness advisory 경고가 남아 있다. 쓰지 않는 단계가 매 change 에
사유 줄을 요구하고, 플래그 하나로 공유 DB 쓰기가 되살아날 수 있다.

## What Changes

1. **정본 지시 · 문서에서 CGC 단계를 없앤다.**
   - `CLAUDE.md`, `.claude/CLAUDE.md`(SDD_SHARED 블록 + 실행 순서), `.codex/agents.md`(같은 블록 미러), `AGENTS.md`:
     Full SDD 순서 「CodeGraph → CodeGraphContext → Go AST…」 에서 CodeGraphContext 를 빼고, 「CodeGraphContext, SDD Control Graph 는 advisory」 의 CGC 를 뺀다.
     에이전트 실행 순서의 「4. CodeGraphContext 보조 문맥 교차검증」 줄을 없애고 번호를 다시 매긴다.
   - `docs/WORKFLOW.md`: 표 · 4단계 · 산출물 · 설치 · 동기화 · 질의 · 완료 보고 · 실행 순서에서 CGC 를 없앤다.
     「CodeGraphContext 현재 상태」 절은 짧은 「CodeGraphContext 은퇴(2026-12-05)」 절로 바꾼다 — 결정 · 근거 포인터(a227) ·
     「호스트 cgc · `~/.codegraphcontext` · redis 는 다른 프로젝트 공유라 TossOS 가 건드리지 않음」 · 「옛 change 의 CGC 산출물 · `not-applicable` 줄은 이력으로 둠」.
   - `docs/frameworks/sdd.md` 의 「관련 문맥 후보는 무엇인가 | CodeGraphContext」 행.
2. **도구에서 CGC 갈래를 없앤다(환경 변수와 무관).**
   - `tools/sdd/sdd_sync.py`: CGC 단계 전체와 `TOSSOS_CGC_ENABLED` 읽기 삭제. 건너뜀 줄도 내지 않는다.
   - `tools/sdd-history/refresh_indexes.py`: `codegraphcontext update` 줄과 플래그 읽기 삭제.
   - `tools/sdd/sdd_doctor.py`: `codegraphcontext` 탐침 삭제. 그러면 `OPTIONAL_TOOLS` 의 소비자가 없어지는지 재고, 없으면 그 장치도 삭제.
   - `tools/sdd/check_index_freshness.py`: `ADVISORY_INDEXES` 의 CGC 삭제. 남는 원소가 없으면 advisory 루프 · 경고 장치도 삭제.
   - 시험: CGC 를 고정하던 시험은 지우거나 「CGC 를 부르지 않음」 으로 바꾼다(아래 Acceptance).
3. **spec(`sdd-workflow`)**: MODIFIED 「Full SDD 권위 계층」 · 「Full SDD 단계의 완전한 실행」(CGC 문구만 삭제, 나머지 바이트 동일),
   ADDED 「CodeGraphContext 는 TossOS SDD 에서 은퇴했다」, REMOVED 「CodeGraphContext 는 선택이고 TossOS 도구는 기본으로 부르지 않는다」.

## Non-goals

- 호스트 cgc 설치 제거 · `~/.codegraphcontext` · redis · relate · 다른 프로젝트의 cgc 프로세스 · 설정(공유 — 사람 결정).
- `tools/sdd/check_agent_config_sync.py` 의 `Bash(codegraphcontext *)` — 넓은 자동 허용 **금지** 목록이다. cgc 가 호스트에 남아 있으므로 그대로 둔다(되살림 방지).
- 아카이브 · 진행 중 change(a087 · a100 · a166 · a169 등) · handoff · architecture-evidence 의 CGC 언급 — 이력이라 고치지 않는다.
- GBrain 문구(a214 몫), Gortex 채택(사용자 결정으로 하지 않음).
- Go 코드 · 게이트 판정 로직(`make gate` 단계) 변경.

## Capabilities

### Modified Capabilities

- `sdd-workflow` — 위 3.

## Impact

- 위험 등급: 도구 · 문서(비 High-risk). 주문 · 손절 · 익절 · 사이징 · Guardian · 원장 · 대사 · 인증 · 체결 경로와 `make gate` 판정 불변. Go diff 0.
- 비례 원칙: 변이 원장 · 다중 적대 리뷰는 `not-applicable — 도구 · 문서 변경, 게이트 판정 불변`. 단 사용자 상시 지시대로 구현 적대 리뷰 1 + gstack 1 + Manager 검증은 한다.
- FLM: Go 함수 0 → gate ⑤ 대상 없음. Python 함수 본문 편집(sdd_sync · refresh · doctor · freshness)은 `tools/logic-map` 이 Go 전용이라
  AST 산출물 `not-applicable` — 대신 각 편집 함수의 시험이 지운 갈래와 남은 갈래를 둘 다 잰다(Acceptance 2·3).
- 행동 변화: `TOSSOS_CGC_ENABLED=1` 이어도 cgc 를 부르지 않는다. `make sdd-sync` 의 「codegraphcontext: 건너뜀」 줄, `make sdd-check` 의
  「codegraphcontext advisory index is missing or stale」 경고, `make sdd-doctor` 의 codegraphcontext WARN 이 사라진다.
- 미러 검사: `.claude/CLAUDE.md` 와 `.codex/agents.md` 의 SDD_SHARED 블록은 `check_agent_config_sync.py` 가 같음을 검사한다 — 둘 다 같은 편집.

## Acceptance

1. `rg -n -i 'codegraphcontext|\bcgc\b|TOSSOS_CGC_ENABLED'` 를 `CLAUDE.md .claude/CLAUDE.md .codex/agents.md AGENTS.md docs/WORKFLOW.md docs/frameworks/sdd.md tools/ Makefile .githooks .github scripts openspec/specs`
   에 돌린 결과가 (가) WORKFLOW 「CodeGraphContext 은퇴」 절, (나) `check_agent_config_sync.py` 금지 목록 두 줄(`codegraphcontext *` · `cgc *` — gstack r1 P3-3), (다) 아래 2·3 의 「부르지 않음」 시험과 금지 목록 두 줄을 단언하는 시험, (라) `openspec/specs/sdd-workflow/spec.md` 의 줄 — archive 전에는 이 delta 가 MODIFIED · REMOVED 로 바꿀 블록 안의 줄만, archive 뒤에는 ADDED 「CodeGraphContext 는 TossOS SDD 에서 은퇴했다」 블록만(Manager 판단 2026-12-05, 구현 보고 「남은 판단」 1)뿐이다 — 전수 목록을 `analysis/residue.txt` 에 남긴다.
2. 시험: `TOSSOS_CGC_ENABLED` 미설정 · `1` 둘 다에서 `sdd_sync.sync`(full 포함) · `refresh_indexes.refresh` 가 `codegraphcontext` 를 하나도 실행하지 않고, sync 출력 · failures · successes 에 CGC 가 없다.
3. 시험: `sdd_doctor` 결과에 `codegraphcontext` 키가 없다. `check_index_freshness` 가 CGC 경고를 내지 않는다(codegraph hard 판정 시험은 그대로 통과).
4. `python3 -m unittest discover -s tools/sdd` · `discover -s tools/sdd-history` · `tools.sdd.test_workflow_contract` · `check_agent_config_sync.py` rc 0. 영향 범위 밖은 돌리지 않는다(전체 게이트는 종결 때 사용자 승인 범위).
5. spec delta: MODIFIED 두 블록은 main 대비 CGC 문구 줄(각 2 줄)만 다르다(Manager 가 생성 · 대조함). `openspec validate a228-retire-codegraphcontext --strict` 통과.
6. Go diff 0.
