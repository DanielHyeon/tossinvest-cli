# a228 review

## proposal-freeze (2026-12-05) — 경량 리뷰(WORKFLOW 「리뷰 게이트」: 도구 · 문서 change = validate + Manager 셀프리뷰 + 기록)

- 보이스: Manager 셀프리뷰. `openspec validate a228-retire-codegraphcontext --strict` → valid.
- spec delta 생성 방식: main spec 의 두 요구 블록을 스크립트로 그대로 뽑아 CGC 문구만 치환(`count == 1` 단언, 치환 뒤 `CodeGraphContext` 0).
  difflib 대조: 「Full SDD 권위 계층」 434 줄 중 바뀐 줄 2(본문 1 · 시나리오 WHEN 1), 「Full SDD 단계의 완전한 실행」 14 줄 중 2.
- 셀프리뷰 발견과 처분:
  1. `check_agent_config_sync.py` 의 `Bash(codegraphcontext *)` 는 금지 목록이라 지우면 보호가 줄어듦 → Non-goal 로 남김(수용).
  2. 도구에서 CGC 를 빼면 doctor `OPTIONAL_TOOLS` · freshness `ADVISORY_INDEXES` 가 빈 장치가 될 수 있음 → 소비자 재고 뒤 삭제하고 `analysis/dead-code.md` 에 근거(tasks 3.2).
  3. Python 함수 본문 편집의 분기 근거: `tools/logic-map` 은 Go 전용 → AST `not-applicable`, 지운 갈래 · 남은 갈래를 시험으로 잼(Acceptance 2·3). 이 proposal 은 함수 안 분기를 근거로 주장하지 않고 `rg` 로 센 호출 자리만 인용함.
  4. 진행 중 change(a087 · a100 · a166 · a169)의 CGC 산출물은 이력 → 손대지 않음(Non-goal).
  5. 게이트 · 검사기가 CGC 문구(`미가동` · `codegraphcontext-context.md`)를 강제하는지 `rg` 로 확인 → 강제 0(`test_workflow_contract.py` 는 `evidence-reconciliation.md` 만 요구, 유지).
- 변이 원장 · 다중 적대 리뷰: `not-applicable — 도구 · 문서 변경, 게이트 판정 불변(비례 원칙)`. 구현 적대 리뷰 1 + gstack 1 + Manager 검증은 사용자 상시 지시대로 함.
