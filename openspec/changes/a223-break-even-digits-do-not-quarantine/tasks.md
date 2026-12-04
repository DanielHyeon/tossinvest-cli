# a223 Tasks

> **High-risk(청산 판정 본전 — 손절 경로).** 실계좌 주문을 내는 자동 시험 금지. 합성 값만. 운영 config · 저널 · 콘솔 접근 금지.
> 사용자 「모두 다 진행」(2026-12-04). 범위: 완료 게이트 · archive · Manager main 병합까지. **운영 배포는 별도 승인.**
> 리뷰 최대 2회, 새 가드 · 정책은 Manager 결정 전 구현 금지. design 전제가 틀리면 문서를 고치지 말고 보고. 로그는 worktree 밖.

## 1. 계약과 증거

- [x] 1.1 증거(`analysis/`, 커밋 `3bd834765`).
- [x] 1.1b Manager OpenSpec(후보 c, I5 둘째 층 없음).
- [x] 1.2 Story `STORY-TOS-a223`(FEAT-TOS-009) 등록, registry · FEAT, tracker 재생성.
- [x] 1.3 편집 표면: `breakEven` 호출자 전수(AST · CodeGraph), 본전을 단언하는 기존 시험 전수와 깨질 시험 목록.
- [x] 1.4 FLM/BTM pre-edit 번들: `ExitObserver.breakEven` · `TestA220ScaleInBreakEvenRiseIsStillQuarantinedLoudly`(gate ⑤).
- [ ] 1.5 `openspec validate --strict`, proposal-freeze 적대 리뷰(최대 2회) — `review.md`.
- [ ] 1.6 Manager freeze.

## 2. Pre-Edit

- [ ] 2.1 Pre-Edit 선언(편집 함수 · 불변식 · 롤백 = a220 이미지 핀, 스키마 무변, 토글 무관 동작 변화, 배포 전제 Q2 = 0).

## 3. RED → GREEN

- [ ] 3.1 RED: design 시험 1~7 — 실패 원문 `analysis/tdd/red.txt`(회귀 · 대조 시험은 이유 표시).
- [ ] 3.2 GREEN: D1 최소 구현, 한글 주석.
- [ ] 3.3 편집 뒤 번들 재생성, engine · exitpolicy · journal · costs · risk 시험.

## 4. 검증

- [ ] 4.1 변이 원장 M1~M3(+).
- [ ] 4.2 선택 시험 · `make lint` · `make test-seams` 해당 · strict · check_analysis.
- [ ] 4.3 구현 적대 리뷰 → gstack review.
- [ ] 4.4 Manager 독립 검증.
- [ ] 4.5 `issues.md`: 비용 요율 변경 재기동 시 같은 모양 격리(기존) · 후보 b/c2 를 쓰지 않은 이유.

## 5. 종결

- [ ] 5.1 착지 기록 → origin/main merge → 완료 게이트 → archive → Story 경로 · PM sync.
