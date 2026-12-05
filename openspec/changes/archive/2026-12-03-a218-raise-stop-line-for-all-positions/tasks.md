# a218 Tasks

> **High-risk(손절 · 익절 · 원장 경로).** 실계좌 주문을 내는 자동 시험 금지. 픽스처는 합성 값만. 운영 config · 저널 · 콘솔에 접근하지 않는다.
> 전체 시험 · 전체 게이트는 종결 단계에서 사용자 명시 요청 시에만. 리뷰는 최대 2회차, 리뷰가 낸 새 가드 · 새 정책은 Manager 결정 전 구현 금지.
> design 의 전제가 틀리면 문서를 고치지 말고 Manager 에게 보고한다. gate · sdd-sync 로그는 worktree 밖에 쓰고 끝난 뒤 복사한다.

## 1. 계약과 증거

- [x] 1.1 change 디렉터리 · 증거 1~3차(`analysis/evidence*.md`, `analysis/ast-evidence/` 28 번들, 기준 `1ec901053`).
- [x] 1.1b Manager OpenSpec(proposal · design · specs · tasks) — 사용자 결정 2026-12-03(design 표).
- [x] 1.2 Story `STORY-TOS-a218`(FEAT-TOS-009) 등록, registry · FEAT 갱신, tracker 재생성.
- [x] 1.3 편집 표면 확정(`analysis/edit-surface.md`) — 각 항목 AST 근거:
  (가) baseline 이 호가 단위 가격 · 주문가로 쓰이는 곳이 있는지(D1 반올림 없음 전제);
  (나) `checkLadderPolicyStillFits` 가 받는 보호선 값과 a150 영향(D2);
  (다) D3 사전 검사에 쓸 저장 line 이 tx 가 다시 읽는 행과 같은 입력인지, `SelectRecoverySnapshot` 을 엔진에서 부를 때의 입력 모양;
  (라) `refreshObservation` · `SameExitOperationalLine` AST(3차에 번들 없음);
  (마) 깨질 구조 시험 전수 — a163 렌더 해시(judge · record), a163 · a208 audit 끝 위치, a166 shapes(`NewContext` 등), a090 workingSet census, schema_test 표 목록,
  exit 이벤트 census(새 이벤트 없음 확인);
  (바) 스키마 v38 관례(a217 v37 동반 표와 같은 모양), SchemaVersion 고정 시험.
- [x] 1.4 편집 대상 기존 함수의 FLM/BTM 번들(pre-edit 판) — gate ⑤ 형식(judge · record · ObserveOnce · 설정 병합 · 배선 · audit 자리 · 마이그레이션 함수).
- [x] 1.5 `openspec validate a218-raise-stop-line-for-all-positions --strict` 통과, proposal-freeze 적대 리뷰(다른 컨텍스트, 최대 2회) — `review.md`.
- [x] 1.6 Manager 검증 · freeze — 3.x 착수 허가. r1 · r2 처분 뒤 Manager freeze(2026-12-03, `review.md`).

## 2. Pre-Edit

- [x] 2.1 Pre-Edit 선언(편집 함수 · 불변식 · 롤백 — 스키마 v38 롤백은 백업 복원)을 `review.md` 에.

## 3. RED → GREEN

- [x] 3.1 RED: design 「시험」 1~22 · 6p · 10b(새 시험 파일 우선) — 현재 HEAD 에서 실패 원문 `analysis/tdd/red.txt`. 6 · 6p 는 지금 동작이 틀렸음을 보이는 RED 여야 하고, 나머지 새 기능 시험은 기능 부재로 RED.
- [x] 3.2 GREEN: design D1~D7 최소 구현. 새 함수는 새 파일(`a218_*.go`). 한글 주석(의도 · 핵심 분기, 「~함」 종결).
- [x] 3.3 편집 뒤 번들 AST · FLM · BTM 재생성, 기존 journal · engine · config · console 시험 통과.

## 4. 검증

- [x] 4.1 변이 원장(`analysis/mutation/`) — design 「변이 원장」 전부. 닿음 확인 · 무변이 대조군 GREEN 뒤.
- [x] 4.2 선택 시험 원문, `make lint`, `make test-seams` 해당 패키지, `make test-race` 해당 시 · `openspec validate --strict`, `check_analysis.py --change a218-…`. 미실행 범위 기록.
- [x] 4.3 구현 적대 리뷰(다른 컨텍스트) → gstack review 1회 — `review.md`.
- [x] 4.4 Manager 독립 검증. — PASS(2026-12-03, HEAD 4c7078de1, `review.md`).
- [x] 4.5 `issues.md`: 범위 밖 후보 — RATCHET 1.0R 통과 주기 격리(OFF, evidence3 N2), US 비용 모형 실측 · US 하한, 트리거 · 폭 재조정(눌림 기록 기반), 콘솔 표시.

## 5. 종결

- [x] 5.1 착지 기록 → origin/main merge → 완료 게이트(사용자 명시 요청 시) → archive → Story 경로 · PM sync.
- 5.2 (체크박스 아님) 운영 반영은 별도 사용자 승인: 스키마 v38(롤백 = 백업 복원 2 단계), 엔진 재기동 창, 토글 flip 은 사람이 직접.
