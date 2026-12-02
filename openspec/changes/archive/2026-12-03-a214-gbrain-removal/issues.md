# a214 issues — 범위 밖 · 후속 후보

| # | 항목 | 근거 | 분류 | 상태 |
|---|---|---|---|---|
| I1 | 정본 spec 107 에 GBrain 이 advisory 계층으로 이름만 남는다 — 다음 지침 정리(CLAUDE.md 재구성) 때 함께 정리할 후보 | `openspec/specs/sdd-workflow/spec.md:107`(「Full SDD 권위 계층」, spec 105-539), 적대적 리뷰 P2-1 · Manager 처분(문장 수정 안 함 — 「advisory 이며 대체하지 않는다」라 제거 뒤에도 참) | 개발 편의(문서 정합) | 후속 후보 |
| I2 | `scripts/memory-recall.sh:10` 의 `\|\| true` 가 색인 실패를 삼킴 — 이제 유일한 recall 경로라 「기억 없음」과 구별되지 않음(기존 결함) | gstack 리뷰 r1 Manager 결정 3, adversarial F4 | 개발 편의 | 후속 후보 |
| I3 | `.sdd/gbrain-home/`(약 3.7 G) 삭제는 a214 병합 뒤 사람 결정. main 을 병합하지 않은 옛 worktree 는 옛 wrapper(`gbrain_project.py`)를 띄울 수 있음(busy 복구 runbook 은 이 change 가 삭제) | gstack 리뷰 r1 Manager 결정 4, adversarial F3, evidence §Q4 | 개발 편의 | 사람 결정 |
