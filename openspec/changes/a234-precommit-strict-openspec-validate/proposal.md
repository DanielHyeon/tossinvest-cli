# Proposal — a234 커밋이 건드린 OpenSpec change 를 strict 로 검증한다

## Why

- a233 에서 `openspec validate … --strict | tail -1` 로 결과를 줄여 보다가 strict 실패(요구사항 500자 초과 경고)를 놓친 채
  커밋했다(ee8f6f8e4, 고친 커밋 6ca6837f9). 사람이 조심해서 막을 일이 아니라 커밋 경로가 막아야 한다(사람 지시 2026-12-07:
  「pre-commit 훅에 strict validate 를 넣고, 출력을 자르지 말고, 경고가 하나라도 있으면 커밋이 실패하게」).
- 지금 `.githooks/pre-commit` 은 `scripts/memory_index.py check` 하나만 돈다(9줄, 마지막 명령의 rc 가 훅 rc).
- 실측(2026-12-07, main `559babdd7`, `openspec` 1.16.0, `openspec validate --all --strict --no-interactive` rc 1):
  52개 중 4 통과 · 48 실패, 전부 WARNING(261줄)이고 ERROR 는 0. 실패 내역은 spec 41/42, 진행 중 change 7/10
  (a087 · a100 · a107 · a166 · a167 · a169 · a171). 그래서 「전부 검증」은 모든 커밋을 막는다 — **이번 커밋이 건드린 change 만** 검증한다.

## What Changes

- `.githooks/pre-commit` 이 기존 기억 검사 뒤에 다음을 한다.
  1. 스테이징된 경로 중 `openspec/changes/<id>/…`(`archive/` 제외, 인덱스에 그 change 가 남아 있는 것)의 `<id>` 를 모은다.
  2. 하나도 없으면 openspec 을 부르지 않는다.
  3. 있으면 **스테이징된 바이트**를 임시 디렉터리로 꺼내(`git checkout-index`) 그 위에서 `<id>` 마다
     `openspec validate <id> --strict --no-interactive` 를 돌린다. 작업 트리가 아니라 커밋될 내용을 판정한다.
  4. 출력은 자르지 않고 그대로 stderr 로 낸다. 하나라도 rc ≠ 0 이면 커밋을 실패시킨다.
- 기억 검사 실패도 지금처럼 커밋을 실패시킨다(뒤에 붙인 검사가 앞 검사의 rc 를 덮지 않는다).
- `openspec` 이 PATH 에 없는데 1 에서 `<id>` 가 나오면 설치 안내와 함께 실패한다(fail-closed). 「검사 0」을 「위반 0」으로 보고하지 않는다.
- 훅은 잊지 않게 하는 장치이지 강제 장치가 아니다. `rebase --continue` · 충돌 없는 merge · cherry-pick 일부 · amend · `--no-verify` 로
  우회될 수 있고, 한 번 우회된 것은 실패가 아니라 정상 동작이다(사용자 결정 2026-12-07). 막는 구조는 CI 몫이다(tasks 「미결」 (a)).

## 거부하는 정상 입력(fail-closed 가 막는 것)

- 위 7개 옛 change(a087 · a100 · a107 · a166 · a167 · a169 · a171)를 건드리는 커밋 — 경고를 먼저 고쳐야 커밋된다.
- `openspec` CLI 가 없는 환경(예: 설치 안 된 샌드박스)에서 `openspec/changes/` 를 건드리는 커밋.
- 우회는 git 기본 `--no-verify` 뿐이고 이 change 는 우회 환경변수를 만들지 않는다.

## Non-goals

- `openspec/specs/` 검증 — main spec 41/42 가 strict 실패라 archive 커밋(spec 반영)을 전부 막는다. spec 정리는 별도 change.
- 옛 change 7개 · spec 41개의 경고 정리.
- 게이트 ⑪(닫는 change 만 strict, a190) · `make validate` 변경. CI 변경(훅은 CI 에서 돌지 않는다).

## Impact

- 파일: `.githooks/pre-commit`, 시험 `tools/sdd/test_precommit_openspec.py`(`make sdd-test` discover 대상), `docs/WORKFLOW.md` 한 줄.
- 생산 Go diff 0 · 기존 Go 함수 편집 0 → FLM `not-applicable`. High-risk 경로 아님(비례 원칙) → 변이 원장 · 다중 적대 리뷰
  `not-applicable`, 시험 + 적대 리뷰 1 + gstack 1.
- 커밋마다 change 하나당 openspec 1회 실행 시간이 붙는다(미측정 — tasks 2.1 에서 잼).
