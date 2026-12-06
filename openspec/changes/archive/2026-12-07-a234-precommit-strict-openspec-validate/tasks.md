# a234 작업

> 비례 원칙: 훅(sh) · 파이썬 시험 · 문서 한 줄. 생산 Go diff 0, 기존 Go 함수 편집 0 → FLM `not-applicable`.
> 변이 원장 · 다중 적대 리뷰 `not-applicable`, 시험 + 적대 리뷰 1 + gstack 1. `openspec validate` 는 파이프 없이 rc 로 판정.

## 1. 착수

- [x] 1.1 Manager 가 proposal · design 을 사람에게 보이고 「건드린 change 만 · spec 제외 · 옛 change 7개 막힘」 을 확인받는다.
      (사람 승인 2026-12-07: 설계 동의 · 옛 change 7개는 막히는 채로 둠 · 구현은 이 세션 Opus · **설치는 미룸**.)

## 2. 실측

- [x] 2.1 `analysis/measurements/` 에 기록: (a) ee8f6f8e4 의 a233 change 를 꺼내 `--strict` rc 1 · `--strict` 없이 rc 0 재현,
      (b) `git checkout-index` 로 꺼낸 최소 파일 집합에서 `openspec validate <id> --strict` 가 도는지(필요한 뿌리 파일 목록),
      (c) change 하나 검증 소요 시간(5회 중앙값).
      → `measure_2_1.sh` · `2_1-output.txt`: (a) strict rc 1 · 비 strict rc 0 재현, (b) 필요한 것은 `openspec/specs/` + `openspec/changes/<id>/`
      (change 만 꺼내면 MODIFIED delta 에 INFO 한 줄이 더 붙음; 진행 중 change 11/11 이 openspec/ 전체와 rc · 출력 동일; `project.md` · `config.yaml` 불필요,
      `config.yaml` 은 추적 0 · 작업 트리 없음), (c) 꺼내기 + 검증 중앙값 434 ms(검증만 155 ms).

## 3. RED / GREEN

- [x] 3.1 design D5 시험 1~9 를 먼저 쓰고 RED 출력을 `analysis/tdd/` 에 커밋한다.
- [x] 3.2 `.githooks/pre-commit` 구현(design D1~D4) → GREEN. 한글 주석은 「왜」 만.
- [x] 3.3 design D5 변이 4개를 사본에서 실행해 각각 CAUGHT 를 `analysis/mutation/` 에 기록(무변이 대조군 GREEN 먼저).
- [x] 3.4 `docs/WORKFLOW.md` 에 한 줄: 커밋이 건드린 change 는 훅이 strict 로 검증함, 우회는 `--no-verify` 뿐이고 쓰지 않음.

## 4. 리뷰

- [x] 4.1 별도 적대 리뷰 → 처분을 `review.md` 에 기록.
- [x] 4.2 gstack 리뷰 → 처분 기록.
- [x] 4.3 Manager 독립 검증(시험 재실행 · 임시 저장소에서 `core.hooksPath=<a234 worktree>/.githooks` 로 실제 커밋 1회 — 이 worktree 의 커밋은 아직 primary 의 옛 훅을 쓴다).

## 5. 설치 시점(사람 지시 2026-12-07)

> `core.hooksPath` 는 primary 체크아웃의 절대경로 `/mnt/D/Axipient/workspace/TossOS/.githooks`(`.git/config`)다.
> 그래서 **primary 의 main 이 바뀌는 순간 모든 worktree 에 설치된다** — main 병합이 곧 설치다.
> 구현 · 시험 · 리뷰 · 검증 중에는 primary 체크아웃과 그 `.githooks/` 를 만지지 않고, 시험은 임시 저장소의 `core.hooksPath` 로만 돈다.

- [x] 5.0 tossos-0b(a233 구현 세션)가 로트 종료를 보고하기 전에는 6.1 의 main 병합을 하지 않는다(그 세션이 커밋하는 중에 strict 검사가 걸려 멈추지 않게).
      — 충족: 2026-12-07 tossos-0b 로트 종료 보고(a233 HEAD 17bb8b7d9, Manager 전달).
- 5.2 (체크박스 없음 — 설치 뒤 Manager 몫. main 병합이 곧 설치이고 그때는 이미 archive 뒤라 이 change 의 gate 밖이다. 설치 전 같은 확인은 4.3 끝에서 끝 a087 rc 1 로 함) 설치 직후 확인: 경고가 있는 옛 change(예: a087)를 건드리는 커밋을 버릴 worktree 에서 만들어 **실제로 막히는지** 보고,
      원문 출력을 `analysis/measurements/` 에 기록해 사람에게 보낸다. 그 커밋 시도는 남기지 않는다(막히므로 커밋이 생기지 않음을 `git log` 로 확인).

## 미결(이 change 에서 구현하지 않음)

체크박스 없음 — 이 change 의 완료 조건이 아니다(사용자 결정 2026-12-07).

- (a) 같은 strict 검사를 CI 에 다는 것 — 훅이 뚫린 자리(rebase · 충돌 없는 merge · amend · `--no-verify`)를 CI 가 막는 것이 원래 구조다.
- (b) `timeout 120` 이 실제로 걸리는지 미측정 — 안 걸리면 멈춘 openspec 이 커밋을 오래 붙잡는다.

## 6. 종결

- [x] 6.1 Opus 종결(5.0 충족 뒤): origin/main 병합 → 착지 기록 → tracker 재생성 → sdd-sync → `make gate CHANGE=a234-precommit-strict-openspec-validate`
      → gate 기록 → archive(spec `sdd-workflow` 반영) → Story/PM `--check` → push. Manager `--no-ff` main 병합.
      — origin/main(559babdd7)은 base 와 같아 병합할 것 없음(fetch 뒤 `HEAD..origin/main` 0) · 착지 기록 불가(`--record-landing` rc 1, 고정 번들 0) ·
        ⑤ required 0 · review.md 「Function Logic Map: not-applicable」. 게이트 · archive · push 결과는 이 체크 뒤 커밋에 기록(게이트 2단계가 이 줄도 셈).
