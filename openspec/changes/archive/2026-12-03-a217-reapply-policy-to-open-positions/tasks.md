# a217 Tasks

> **High-risk(손절 · 익절 · 원장 경로).** 실계좌 주문을 내는 자동 시험 금지. 픽스처는 합성 값만. 운영 config · 저널 · 콘솔에 접근하지 않는다.
> 전체 시험 · 전체 게이트는 종결 단계에서 사용자 명시 요청 시에만. 리뷰는 최대 2회차, 리뷰가 낸 새 가드 · 새 정책은 Manager 결정 전 구현 금지.
> design 의 전제가 틀리면 문서를 고치지 말고 Manager 에게 보고한다.

## 1. 계약과 증거

- [x] 1.1 change 디렉터리 · `base-commit.txt`(dace86eac) · 증거 수집(`analysis/evidence.md`, `analysis/ast-evidence/`, 커밋 `2e72e5daa`).
- [x] 1.1b Manager OpenSpec(proposal · design · specs · tasks) — 사용자 결정 「B 권장대로」(2026-12-03).
- [x] 1.2 Story `STORY-TOS-a217`(FEAT-TOS-009) 등록, registry · FEAT 갱신, tracker 재생성.
- [x] 1.3 편집 표면 확정(`analysis/edit-surface.md`) — 각 항목 AST 근거:
  (가) 보호선 계산에 재사용할 `exitpolicy` 함수(rung lock · runner trail) 확정, D3 표의 열 집합이 실제 스키마와 맞는지;
  (나) D5(→ M2 로 대체) — 기존 `recordExitJudgementTx` 가드가 옛 정책 판정을 거부하는지(시험 또는 AST 갈래로);
  (다) exit 이벤트 이름을 열거하는 곳 전수(`rg` + census 시험)와 `REAPPLIED` 처리;
  (라) 브로커 보호 주문(a100/a105)이 baseline 변경을 따라가는지;
  (마) 엔진이 다음 주기에 새 정책을 읽는다는 전제(캐시 없음);
  (바) 스키마 v37 마이그레이션 관례(CHECK 변경 · 표 재작성)와 SchemaVersion 을 고정한 시험 · census;
  (사) a166 shapes · sites census, 콘솔 렌더 해시 등 편집 함수를 고정한 구조 시험, 뒤집힐 기존 시험 목록(최소 `TestUnsetDesiredAndEffectiveLabelsBothExplainInheritance`, 버튼 노출 시험).
- [x] 1.4 편집 대상 기존 함수의 FLM/BTM 번들(pre-edit 판) — gate ⑤ 형식.
- [x] 1.5 `openspec validate a217-reapply-policy-to-open-positions --strict` 통과, proposal-freeze 적대 리뷰(다른 컨텍스트, 최대 2회) — `review.md`.
- [x] 1.6 Manager 1단계 검증 · freeze. B3 사용자 결정 「1」(2026-12-03, design §8), A1 · B2(§9). r1 · r2 리뷰 처분(§7 · §10) 뒤 Manager freeze(2026-12-03) — 3.x 착수 허가.

## 2. Pre-Edit

- [x] 2.1 Pre-Edit 선언(편집 함수 · 불변식 · 롤백 — 스키마 v37 롤백은 백업 복원)을 `review.md` 에.

## 3. RED → GREEN

- [x] 3.1 RED: design §4 의 1~17 시험과 §10 의 추가 시험(새 시험 파일 우선) — 현재 HEAD 에서 실패 원문 `analysis/tdd/red.txt`.
- [x] 3.2 GREEN: design D1~D7 최소 구현. 새 함수는 새 파일. 한글 주석(의도 · 핵심 분기, 「~함」 종결).
- [x] 3.3 편집 뒤 번들 AST · FLM · BTM 재생성, 기존 journal · engine · positionpolicy · console 시험 통과.

## 4. 검증

- [x] 4.1 변이 원장(`analysis/mutation/`) — 최소: max 를 새 값으로(하향 무승인), generation 증가, high-water/taken 초기화, 하향 플래그 capability 결속 제거, preview-before 비교 제거, lifecycle version 판정 가드 제거, 엔진 판정이 version 을 안 싣게(nil), 행 없음을 nil 로 매핑, 격리 거부 제거, 격리 검사를 tx 밖(preview)으로 옮김, openState 경로 version 누락, FinalTakeFull 거부 제거, 사본 행 부분익절 대상 거부 제거, SEED→EVALUATED, OVERRIDE 가 사본 ID 를 받음, 기존 `position_policy_events` 로 REAPPLY 기록, provenance 검사 제거. 닿음 확인 · 무변이 대조군 GREEN 뒤.
- [x] 4.2 선택 시험 원문, `make lint`, `make test-seams` 해당 패키지, `openspec validate --strict`, `check_analysis.py --change a217-…`. 미실행 범위 기록.
- [x] 4.3 콘솔 실측(규칙 13): 임시 `TOSSOS_DATA_DIR` · 임시 `--config-dir` · 합성 저널로 콘솔을 띄워 편입 행 · 엔진 진입 행 · 하향 preview · 경고 렌더와 콘솔 오류 0 을 브라우저로 확인(주문 · 토글 · 승인 버튼 누르지 않음, 운영 콘솔 아님) — `analysis/verify/`.
- [x] 4.4 구현 적대 리뷰(다른 컨텍스트) → gstack review 1회 — `review.md`.
  - r1 처분(Manager 2026-12-03, 셋 다 수용): R1(P2) legacy exit 행 REAPPLY 거부(`ErrReapplyLegacyExit` ⊂ ErrUnknownState, 콘솔 사유 줄, 시험 · 변이 M18) · R2(P3) exit 행 · REAPPLIED 시각 = apply 시점 서버 시각 · R3(P3) 하향 확인 누락 전용 오류 · 문구(`lower_confirmation_required`), AMBIGUOUS · UNKNOWN 행 문구 — 구현 완료.
  - gstack 처분(Manager 2026-12-03): GS1 수용(하향 위험 문구 「현재」 = 하향 preview 의 `Lower.Before.Baseline`, 렌더 시험) · GS2 수용(`ErrExitStateNotFound` → `ErrUnknownState`, 시험) · GS4 수용(`slices.Contains`) · GS3 코드 무변경 · issues I3 보강 — 구현 완료, 검증 원문 `analysis/verify-4.4.txt`.
- [x] 4.5 Manager 독립 검증.
- [x] 4.6 `issues.md`: 범위 밖 후보(엔진 진입 포지션 재적용, RATCHET 재적용, OVERRIDE · INHERIT 명령 삭제, 판 비율 기준 rung 생략) 기록.

## 5. 종결

- [x] 5.1 착지 기록 → origin/main merge → 완료 게이트(사용자 명시 요청 시) → archive → Story 경로 · PM sync.
  — 사용자 「권장대로」 = A1(2026-12-03). 착지 기록 `landed-commit.txt` = `c3181096f`(도구 계산, 커밋 `54d81b942`) → `git merge origin/main`
    (`58d972c38`, rebase 아님, 병합 `8b7207080` — 충돌 `_registry.yaml` Story 목록 합집합, Go 변경 없음, SchemaVersion · change id 충돌 없음) → 선택 시험 재실행 rc 0
    (`analysis/gate/post-merge-selected-tests.txt`) → 이 체크 · tracker 재생성 → sdd-sync → gate → archive · Story 경로 · push(feature 브랜치), main 병합은 Manager.
    게이트 2단계가 자기 change 의 미완료 줄도 세므로 gate 전에 체크함(a214 · a216 선례). gate 결과는 `review.md` 「완료 게이트」, 원문 `analysis/gate/`.
- 5.2 (체크박스 아님) 운영 반영은 별도 사용자 승인: 스키마 v37 이라 롤백 핀은 백업 복원 2 단계임을 배포 전에 보고 → `make image CHANGE=a217-…`.
