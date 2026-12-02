# a216 Tasks

> **High-risk(익절·보호선 정책 선택 경로).** 실계좌 주문을 내는 자동 시험 금지. 픽스처는 합성 값만. 운영 config·저널·`optimization-control.db` 를 읽거나 쓰지 않는다(시험은 임시 경로).
> 엔진 판정·주문 경로 무편집. `engine.go` `NewContext`·`NewOrderPath`, `engine_assembly.go` `assembleEngine` 편집 금지(a166 census).
> 전체 시험·전체 게이트는 종결 단계에서 사용자 명시 요청 시에만. 리뷰는 최대 2회차, 리뷰가 낸 새 가드·새 정책은 Manager 결정 전 구현 금지.

## 1. 계약과 증거

- [x] 1.1 change 디렉터리·`base-commit.txt`(4552d55d9)·증거 수집(`analysis/evidence.md`, `analysis/ast-evidence/`, 커밋 `d935fa0ec`).
- [x] 1.2 Story `STORY-TOS-a216`(FEAT-TOS-009) 등록, registry·FEAT 갱신, tracker 재생성. 진행 중 change 가운데 `internal/console/optimization.go`·`settings_tabs.go`·`internal/app/engine/position_policy_command.go`·`internal/positionpolicy/management.go` 를 만지는 것이 있는지 확인(`openspec/changes/*/` diff 대상 grep).
- [x] 1.3 편집 표면 확정(`analysis/edit-surface.md`): 편집할 기존 함수 목록, 그 함수들을 고정하는 구조·census 시험 grep 전수(a166 shapes.json·sites.json, a163 렌더 해시, static_test.go capability 검사 :1012), 뒤집힐 기존 시험 목록(최소 `optimization_lifecycle_test.go:112` 계열). design 의 전제가 틀리면 문서를 고치지 말고 Manager 에게 보고.
- [x] 1.4 편집 대상 기존 함수의 FLM/BTM 번들(pre-edit 판) — gate ⑤ 형식.
- [x] 1.4.1 (Manager 결정 2026-12-02, 1.3 보고 #5) 화면 문구를 고정한 a175 시험 함수 `TestExitPresetsCompareInOneTable` 의 FLM/BTM 번들(pre-edit 판). 검사 도구 경로는 `tools/logic-map/check_analysis.py`.
- [x] 1.3b (r1, Manager 결정 2026-12-02) 추가 편집 표면과 전제 확인 — `analysis/edit-surface.md` 갱신: (가) `Store.apply`(commit 직전 훅)·`ApplyRequest`·actorCommander 전달 경로, preview 렌더 경로(실제 before·floor-only 표시를 넣을 함수), floor-only 판정 함수(`internal/config/a208_floor_only_ignored.go`)와 콘솔이 adoption 값을 읽는 seam; (나) `BeginTx(ctx, nil)` 의 SQLite 잠금 시점 — 훅이 쓰기 잠금 뒤에서 도는지; (다) 콘솔이 띄우는 엔진 자식 프로세스가 같은 `--config-dir` 를 받는지(spawn 인자, 코드·compose) — 아니면 즉시 Manager 보고; (라) r1 로 `validateOptimizationForm` 편집이 불필요해졌는지(새 action 없음). 새로 편집할 기존 함수의 FLM/BTM pre-edit 번들, 더는 편집하지 않는 함수의 번들은 제거하거나 not-applicable 표시.
- [x] 1.5 `openspec validate a216-common-exit-policy-selection-reaches-the-engine --strict` 통과, proposal-freeze 적대 리뷰(다른 컨텍스트, 최대 2회) — `review.md`.
- [x] 1.6 Manager 1단계 검증·freeze(2026-12-02, review.md §2).

## 2. Pre-Edit

- [x] 2.1 Pre-Edit 선언(편집 함수·불변식·롤백)을 `review.md` 에.

## 3. RED → GREEN

- [x] 3.1 RED: design §4 의 1~10 시험과 §4b 보강(5b·3b 포함)(새 시험 파일 우선 — 뒤집힐 기존 시험은 0, edit-surface §5) — 현재 HEAD 에서 실패 원문 `analysis/tdd/red.txt`.
- [x] 3.2 GREEN: design D2~D5 최소 구현. 새 함수는 새 파일. 한글 주석(의도·핵심 분기, 「~함」 종결).
- [x] 3.3 편집 뒤 번들 AST·FLM·BTM 재생성, 기존 optimization·console·positionpolicy·engine 시험 통과.

## 4. 검증

- [x] 4.1 변이 원장(`analysis/mutation/`) — design §4 변이 전부, 닿음 확인·무변이 대조군 GREEN 뒤.
- [x] 4.2 선택 시험 원문, `make lint`, `openspec validate --strict`, `check_analysis.py --change a216-…`. 미실행 범위 기록.
- [x] 4.3 콘솔 실측(규칙 13): `TOSSOS_DATA_DIR`·임시 `--config-dir`·임시 스냅숏 DB 로(운영 audit 파일 mtime 을 전후로 재어 불변 확인 — design §3) 콘솔을 띄워 세 값·안내·버튼 렌더와 콘솔 오류 0 을 브라우저로 확인(주문·토글·승인 버튼 누르지 않음, 운영 콘솔 아님) — 스크린샷·요약 `analysis/verify/`.
- [x] 4.4 구현 적대 리뷰(다른 컨텍스트) → gstack review 1회 — `review.md`.
- [x] 4.5 Manager 독립 검증.

- [x] 4.6 `issues.md`: design §5 의 범위 밖 항목(commit 실패 창, HTTP API 의 낡은 effective, fsync, EffectiveEntry 표시, `?notice=`, audit best-effort)을 후속 후보로 기록.

## 5. 종결

- [x] 5.1 착지 기록 → origin/main merge → 완료 게이트(사용자 명시 요청 시) → archive → Story 경로 · PM sync.
  — 사용자 「네 돌리세요」(2026-12-02). 착지 `f7346787c`(커밋 `c0284ab7e`, `check_analysis` required 8 evidence complete) → `git merge origin/main`
    (Already up to date — origin/main = base `4552d55d9`, rebase 아님) → 이 체크 · tracker 재생성 → sdd-sync → gate → archive · Story 경로 · push(feature 브랜치),
    main 병합은 Manager. 게이트 2단계가 자기 change 의 미완료 줄도 세므로 gate 전에 체크함(a211 3.1 · a212 5.3 · a213 4.3 선례). gate 결과는 `review.md` 「완료 게이트」.
    게이트 1 회차 rc 2(⑥ sdd-doctor — worktree `.sdd/.venv` 없음, `make sdd-infra` 뒤) · 2 회차 rc 0 GATE PASS 11/11(HEAD `8181de686`) — 원문 `analysis/gate/`.
- 5.2 (체크박스 아님 — 이 change 범위 밖, 게이트 2단계가 미완료 줄로 세므로 a199 · a211 선례대로 평문) 운영 반영은 별도 사용자 승인: 배포 전 운영 config 값과 스냅숏 desired 값 대조 보고(값 종류만) → `make image CHANGE=a216-…`.
