# a216 Tasks

> **High-risk(익절·보호선 정책 선택 경로).** 실계좌 주문을 내는 자동 시험 금지. 픽스처는 합성 값만. 운영 config·저널·`optimization-control.db` 를 읽거나 쓰지 않는다(시험은 임시 경로).
> 엔진 판정·주문 경로 무편집. `engine.go` `NewContext`·`NewOrderPath`, `engine_assembly.go` `assembleEngine` 편집 금지(a166 census).
> 전체 시험·전체 게이트는 종결 단계에서 사용자 명시 요청 시에만. 리뷰는 최대 2회차, 리뷰가 낸 새 가드·새 정책은 Manager 결정 전 구현 금지.

## 1. 계약과 증거

- [x] 1.1 change 디렉터리·`base-commit.txt`(4552d55d9)·증거 수집(`analysis/evidence.md`, `analysis/ast-evidence/`, 커밋 `d935fa0ec`).
- [x] 1.2 Story `STORY-TOS-a216`(FEAT-TOS-009) 등록, registry·FEAT 갱신, tracker 재생성. 진행 중 change 가운데 `internal/console/optimization.go`·`settings_tabs.go`·`internal/app/engine/position_policy_command.go`·`internal/positionpolicy/management.go` 를 만지는 것이 있는지 확인(`openspec/changes/*/` diff 대상 grep).
- [x] 1.3 편집 표면 확정(`analysis/edit-surface.md`): 편집할 기존 함수 목록, 그 함수들을 고정하는 구조·census 시험 grep 전수(a166 shapes.json·sites.json, a163 렌더 해시, static_test.go capability 검사 :1012), 뒤집힐 기존 시험 목록(최소 `optimization_lifecycle_test.go:112` 계열). design 의 전제가 틀리면 문서를 고치지 말고 Manager 에게 보고.
- [x] 1.4 편집 대상 기존 함수의 FLM/BTM 번들(pre-edit 판) — gate ⑤ 형식.
- [ ] 1.4.1 (Manager 결정 2026-12-02, 1.3 보고 #5) 화면 문구를 고정한 a175 시험 함수 `TestExitPresetsCompareInOneTable` 의 FLM/BTM 번들(pre-edit 판). 검사 도구 경로는 `tools/logic-map/check_analysis.py`.
- [ ] 1.5 `openspec validate a216-common-exit-policy-selection-reaches-the-engine --strict` 통과, proposal-freeze 적대 리뷰(다른 컨텍스트, 최대 2회) — `review.md`.
- [ ] 1.6 Manager 1단계 검증·freeze.

## 2. Pre-Edit

- [ ] 2.1 Pre-Edit 선언(편집 함수·불변식·롤백)을 `review.md` 에.

## 3. RED → GREEN

- [ ] 3.1 RED: design §4 의 1~9 시험(새 시험 파일 우선, 기존 `saves==0` 단언 뒤집기 포함) — 현재 HEAD 에서 실패 원문 `analysis/tdd/red.txt`.
- [ ] 3.2 GREEN: design D2~D6 최소 구현. 새 함수는 새 파일. 한글 주석(의도·핵심 분기, 「~함」 종결).
- [ ] 3.3 편집 뒤 번들 AST·FLM·BTM 재생성, 기존 optimization·console·positionpolicy·engine 시험 통과.

## 4. 검증

- [ ] 4.1 변이 원장(`analysis/mutation/`) — design §4 변이 전부, 닿음 확인·무변이 대조군 GREEN 뒤.
- [ ] 4.2 선택 시험 원문, `make lint`, `openspec validate --strict`, `check_analysis.py --change a216-…`. 미실행 범위 기록.
- [ ] 4.3 콘솔 실측(규칙 13): 임시 config·임시 스냅숏 DB 로 콘솔을 띄워 세 값·안내·버튼 렌더와 콘솔 오류 0 을 브라우저로 확인(주문·토글·승인 버튼 누르지 않음, 운영 콘솔 아님) — 스크린샷·요약 `analysis/verify/`.
- [ ] 4.4 구현 적대 리뷰(다른 컨텍스트) → gstack review 1회 — `review.md`.
- [ ] 4.5 Manager 독립 검증.

## 5. 종결

- [ ] 5.1 착지 기록 → origin/main merge → 완료 게이트(사용자 명시 요청 시) → archive → Story 경로 · PM sync.
- [ ] 5.2 운영 반영은 별도 사용자 승인: 배포 전 운영 config 값과 스냅숏 desired 값 대조 보고(값 종류만) → `make image CHANGE=a216-…`.
