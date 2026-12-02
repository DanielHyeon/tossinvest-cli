# a214 Tasks

> 도구 · 문서 change(High-risk 아님). Go 변경 0. 엔진 · 콘솔 · 운영 파일 무접촉. `.sdd/gbrain-home/` 등 데이터 삭제 금지(사람 결정). 전역 gbrain · `~/.gbrain` · 다른 프로젝트 설정 무접촉.
> 전체 시험 · 전체 게이트는 종결 단계에서 사용자 명시 요청 시에만. 리뷰 최대 2회차, 리뷰가 낸 새 가드 · 정책은 Manager 결정 전 구현 금지. GBrain · `make sdd-sync` 를 증거 도구로 쓰지 않는다.

## 1. 계약과 증거

- [x] 1.1 worktree · base(`dace86eac`) · 증거 수집(`analysis/evidence.md`, 커밋 `2dbe9357d`).
- [x] 1.2 Story `STORY-TOS-a214`(FEAT-TOS-001) 등록, registry · FEAT 갱신, tracker 재생성. `openspec validate a214-gbrain-removal --strict` 통과.
- [x] 1.3 Pre-Edit(`review.md`): 편집하는 기존 Python 함수(`sdd_sync.sync` · `sdd_sync.main` · 시험 함수 5)와 상수(`ADVISORY_INDEXES` · `TOOLS` · `FILES`), 바뀌는 게이트 판정 입력(doctor 필수 도구 · ⑥ advisory 목록), 롤백(이 change revert). FLM · 변이 원장 · 다중 적대 리뷰 not-applicable 사유 한 줄씩.

## 2. RED → GREEN

- [x] 2.1 RED: 「GBrain 이 PATH 에 없고 `.gbrain-source` 가 없어도 `sdd_doctor` · `sdd_sync`(codegraph 대역) · `check_index_freshness` 가 GBrain 을 호출 · 요구 · 경고하지 않는다」 시험(현재 HEAD 에서 실패 원문 `analysis/tdd/red.txt`). CodeGraph stale → FAIL 이 유지됨을 함께 단언.
- [x] 2.2 GREEN: proposal 「What Changes」 1 · 2. 삭제 우선, 호환 분기 없음(`--no-gbrain` 은 argparse 오류). `check_agent_config_sync` 거부 목록 유지. `.gitignore:76` 유지.
- [x] 2.3 지침 · 문서: proposal 「What Changes」 3. `.codex/agents.md` 는 `check_agent_config_sync.py --generate` 로만. 역사 기록 무편집.
- [x] 2.4 남은 참조 census: `rg -il gbrain`(archive · .sdd · .codegraph 제외) 결과를 `analysis/verify/rg-after.txt` 에 — 남은 줄마다 분류(역사 기록 C · 거부 목록 · `.gitignore` · 이 change 문서)를 적고 그 밖은 0.

## 3. 검증

- [x] 3.1 `make sdd-test`(tools · scripts Python 스위트), `make sdd-doctor`, `make sdd-check`(CodeGraph fingerprint 는 sdd-sync 로 갱신 — GBrain 단계가 빠진 sync), `openspec validate --strict`, `openspec validate --all`. 원문 `analysis/verify/`.
- [x] 3.2 GBrain 부재 실측: PATH 에서 gbrain 을 뺀 셸(`env PATH=<gbrain 없는 PATH>`)로 doctor · sdd-check 를 돌려 rc 0 원문.
- [x] 3.3 적대적 리뷰(다른 컨텍스트) → gstack review 1회 — `review.md`.
- [x] 3.4 Manager 독립 검증. — Manager 독립 검증 PASS(2026-12-03, HEAD 79f204c9f): 브랜치=origin, Go diff 0, 삭제 5개 계약 일치, 비시험 코드 잔여 참조는 거부 목록만, gbrain 없는 PATH 에서 tools/sdd · scripts 시험 OK · doctor rc 0 · --no-gbrain rc 2 · strict valid · porcelain 0

## 4. 종결

- [x] 4.1 origin/main merge(rebase 아님) → 완료 게이트(사용자 명시 요청 시) → archive(`retire_capabilities` 로 `openspec/specs/gbrain-codex-mcp-startup/` 삭제 확인) → Story 경로 · PM sync → feature 브랜치 push. main 병합은 Manager.
  — 사용자 「실행」(2026-12-03). 착지 기록 not-applicable(번들 0 · required 0, `review.md` 「종결」) → `git merge origin/main`
    (Already up to date — origin/main = base `dace86eac`, rebase 아님) → 이 체크 · tracker 재생성 → sdd-sync → gate → archive · Story 경로 · push(feature 브랜치),
    main 병합은 Manager. 게이트 2단계가 자기 change 의 미완료 줄도 세므로 gate 전에 체크함(a216 5.1 선례). gate 결과는 `review.md` 「완료 게이트」, 원문 `analysis/gate/`.

이 change 범위 밖(평문): `.sdd/gbrain-home/` 삭제와 그 뒤 `.gitignore:76` 정리, `.claude/settings.local.json` 정리는 병합 뒤 사람 결정.
