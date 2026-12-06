# a234 작업

> 비례 원칙: 훅(sh) · 파이썬 시험 · 문서 한 줄. 생산 Go diff 0, 기존 Go 함수 편집 0 → FLM `not-applicable`.
> 변이 원장 · 다중 적대 리뷰 `not-applicable`, 시험 + 적대 리뷰 1 + gstack 1. `openspec validate` 는 파이프 없이 rc 로 판정.

## 1. 착수

- [ ] 1.1 Manager 가 proposal · design 을 사람에게 보이고 「건드린 change 만 · spec 제외 · 옛 change 7개 막힘」 을 확인받는다.

## 2. 실측

- [ ] 2.1 `analysis/measurements/` 에 기록: (a) ee8f6f8e4 의 a233 change 를 꺼내 `--strict` rc 1 · `--strict` 없이 rc 0 재현,
      (b) `git checkout-index` 로 꺼낸 최소 파일 집합에서 `openspec validate <id> --strict` 가 도는지(필요한 뿌리 파일 목록),
      (c) change 하나 검증 소요 시간(5회 중앙값).

## 3. RED / GREEN

- [ ] 3.1 design D5 시험 1~9 를 먼저 쓰고 RED 출력을 `analysis/tdd/` 에 커밋한다.
- [ ] 3.2 `.githooks/pre-commit` 구현(design D1~D4) → GREEN. 한글 주석은 「왜」 만.
- [ ] 3.3 design D5 변이 4개를 사본에서 실행해 각각 CAUGHT 를 `analysis/mutation/` 에 기록(무변이 대조군 GREEN 먼저).
- [ ] 3.4 `docs/WORKFLOW.md` 에 한 줄: 커밋이 건드린 change 는 훅이 strict 로 검증함, 우회는 `--no-verify` 뿐이고 쓰지 않음.

## 4. 리뷰

- [ ] 4.1 별도 적대 리뷰 → 처분을 `review.md` 에 기록.
- [ ] 4.2 gstack 리뷰 → 처분 기록.
- [ ] 4.3 Manager 독립 검증(시험 재실행 · 이 브랜치에서 실제 커밋 1회로 훅 발동 확인).

## 5. 종결

- [ ] 5.1 Opus 종결: origin/main 병합 → 착지 기록 → tracker 재생성 → sdd-sync → `make gate CHANGE=a234-precommit-strict-openspec-validate`
      → gate 기록 → archive(spec `sdd-workflow` 반영) → Story/PM `--check` → push. Manager `--no-ff` main 병합.
