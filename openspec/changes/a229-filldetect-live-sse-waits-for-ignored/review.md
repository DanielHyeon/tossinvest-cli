# a229 review

## proposal-freeze (2026-12-05) — 경량 리뷰(시험 전용: validate + Manager 셀프리뷰 + 기록)

- 분기 근거는 손으로 고르지 않고 `go run ./tools/logic-map` AST(`analysis/ast-evidence/`, base 56291c86b, source sha 시험 6d8504ca… · hints.go c33dccdc…)로 자리를 정한 뒤 그 줄을 읽음.
- 셀프리뷰 발견과 처분:
  1. `Ignored >= 1` 대기는 분류 회귀를 시한 초과로 바꿔 진단을 흐림 → `Events >= 4`(같은 잠금 구간) 채택.
  2. 같은 경합 모양 전수: 같은 파일 `waitFor` 7 자리 중 다른 고루틴 카운터를 단언하는 곳은 320 행 하나(proposal Why).
  3. 확률적 재현(-count)은 RED 로 약함 → 지연 주입 사본으로 결정적 RED(Acceptance 1)와 반증(Acceptance 2).
- 변이 원장 · 다중 적대 리뷰: `not-applicable — 시험 전용, 게이트 판정 불변(비례 원칙)`.
