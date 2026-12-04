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
- [x] 1.5 `openspec validate --strict`, proposal-freeze 적대 리뷰(최대 2회) — `review.md`(r1 BLOCKER 0 · P1 0 · P2 4 · P3 4, 처분 반영).
- [x] 1.6 Manager freeze.

## 2. Pre-Edit

- [x] 2.1 Pre-Edit 선언(편집 함수 · 불변식 · 롤백 = a220 이미지 핀, 스키마 무변, 토글 무관 동작 변화, 배포 · 롤백 전제 = 엔진 정지 뒤 · 기동 전 Q2 = 0,
  **불변식 6 근거 문장**(design D5: 정확한 본전 · 엄격 `<` · 사용자 결정 「a223 1」)). `a218_giveback.go` L98 주석이 함수 본문 안이면 그 함수 FLM 번들 추가.

## 3. RED → GREEN

- [x] 3.1 RED: design 시험 1~8(1b 포함) — 실패 원문 `analysis/tdd/red.txt`(회귀 · 대조 시험은 이유 표시).
- [x] 3.2 GREEN: D1 최소 구현, 한글 주석.
- [x] 3.3 편집 뒤 번들 재생성, engine · exitpolicy · journal · costs · risk 시험.

## 4. 검증

- [x] 4.1 변이 원장 M1~M4(+).
- [x] 4.2 선택 시험 · `make lint` · `make test-seams` 해당 · strict · check_analysis.
- [x] 4.3 구현 적대 리뷰 → gstack review.
- [x] 4.4 Manager 독립 검증 — Manager 독립 검증 PASS — 생산 diff = D1 그대로, 선택 시험 재실행 ok.
- [x] 4.5 `issues.md`: 요율을 바꾼 릴리스 배포 시 같은 모양 격리(기존, override 미배선) · 후보 b/c2 를 쓰지 않은 이유 · US 0.0001 격자 · 1달러 미만 미측정(r1 미확인).

## 5. 종결

- [x] 5.1 착지 기록 → origin/main merge → 완료 게이트 → archive → Story 경로 · PM sync. (착지 4fd579c8b 기록 `3e2108ed2`, origin/main d84fc4514 병합 `b1e72697b` — PM 5파일 충돌만, 양쪽 Story 유지 · generated 재생성)
