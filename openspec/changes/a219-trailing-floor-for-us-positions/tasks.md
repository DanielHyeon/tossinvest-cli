# a219 Tasks

> **High-risk(손절 경로).** 실계좌 주문을 내는 자동 시험 금지. 픽스처는 합성 값만. 운영 config · 저널 · 콘솔에 접근하지 않는다.
> 사용자 「a219 끝나면 바로 배포까지 진행해」(2026-12-04): 완료 게이트 · archive · Manager main 병합 · 운영 배포까지 승인됨.
> 리뷰는 최대 2회차, 리뷰가 낸 새 가드 · 새 정책은 Manager 결정 전 구현 금지. design 전제가 틀리면 문서를 고치지 말고 보고. 로그는 worktree 밖.

## 1. 계약과 증거

- [x] 1.1 change 디렉터리 · 증거(`analysis/evidence.md`, `analysis/ast-evidence/`, 커밋 `1306ac649`).
- [x] 1.1b Manager OpenSpec — 사용자 결정 U1 · U2(2026-12-04).
- [x] 1.2 Story `STORY-TOS-a219`(FEAT-TOS-009) 등록, registry · FEAT, tracker 재생성.
- [x] 1.3 편집 표면(`analysis/edit-surface.md`): 본전을 기록 경로로 넘기는 자리(`givebackCycle.judged`), `trailingFloorWatermark` 시그니처와 호출자 전수, 깨질 시험 · 구조 핀 전수(a163 · a166 포함 여부).
- [x] 1.4 편집 대상 기존 함수 FLM/BTM pre-edit 번들(gate ⑤).
- [x] 1.5 `openspec validate --strict`, proposal-freeze 적대 리뷰(최대 2회) — `review.md`.
- [x] 1.6 Manager freeze — r1 · r2 처분 뒤(2026-12-04, `review.md`).

## 2. Pre-Edit

- [ ] 2.1 Pre-Edit 선언(편집 함수 · 불변식 · 롤백 = a218 이미지 핀, 스키마 변경 없음).

## 3. RED → GREEN

- [ ] 3.1 RED: design 시험 1~12 — 실패 원문 `analysis/tdd/red.txt`.
- [ ] 3.2 GREEN: D1~D2 최소 구현, 한글 주석.
- [ ] 3.3 편집 뒤 번들 재생성, 기존 engine · journal 시험 통과.

## 4. 검증

- [ ] 4.1 변이 원장 — design 「변이 원장」 전부.
- [ ] 4.2 선택 시험 · `make lint` · `make test-seams` 해당 · strict · check_analysis.
- [ ] 4.3 구현 적대 리뷰 → gstack review.
- [ ] 4.4 Manager 독립 검증.

## 5. 종결

- [ ] 5.1 착지 기록 → origin/main merge → 완료 게이트 → archive → Story 경로 · PM sync.
- 5.2 (체크박스 아님) 운영 반영(승인됨): (가) 배포 직전 Manager 가 열린 US 포지션 위치(저장 고점 · 본전 × 1.007 · 현재가 — 구간 · 개수만)를 사용자에게 보고(design D2) →
  (나) `make image` → httpapi · tossos 교체 → 엔진 · reconcile 확인 → (다) 배포 기록(schema-compatibility 파일)에 「US 추적 하한 적용 시작 · 토글 audit 행 없음 ·
  롤백은 이미지(a218 핀, schema 38, 백업 복원 불필요) · 롤백/토글 OFF 는 이미 커밋된 US 하한을 되돌리지 않음」 명시.
