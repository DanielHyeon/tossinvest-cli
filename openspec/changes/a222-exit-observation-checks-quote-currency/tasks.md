# a222 Tasks

> **High-risk(청산 관측 — 손절 · 익절 경로).** 실계좌 주문 · 실 시세 API 호출 시험 금지. 합성 값 · fixture 만. 운영 config · 저널 · 콘솔 접근 금지.
> 사용자 「모두 다 진행」(2026-12-04). 범위: 완료 게이트 · archive · Manager main 병합까지. **운영 배포는 별도 승인.**
> 리뷰 최대 2회, 새 가드 · 정책은 Manager 결정 전 구현 금지. design 전제가 틀리면 문서를 고치지 말고 보고. 로그는 worktree 밖.

## 1. 계약과 증거

- [x] 1.1 증거(`analysis/`, 커밋 `a63988414`).
- [x] 1.1b Manager OpenSpec(C1).
- [x] 1.2 Story `STORY-TOS-a222`(FEAT-TOS-009) 등록, registry · FEAT, tracker 재생성.
- [x] 1.3 편집 표면: 거름 자리(AST), 미관측 원인 문자열 소비자 전수(design D2 — 닫힌 enum · 골든이면 정지), `observedQuote` 생성 · 소비 자리, `fakePrices` 꼬리표에 기대는 시험 전수.
- [x] 1.4 FLM/BTM pre-edit 번들: `ExitObserver.observe` · `ExitObserver.ObserveOnce` · `fakePrices.Prices`(+ 편집하는 기존 함수 전부, gate ⑤).
- [x] 1.5 `openspec validate --strict`, proposal-freeze 적대 리뷰(최대 2회) — `review.md`(r1 P1 → C1′, r2 P2 2 · P3 5 처분).
- [x] 1.6 Manager freeze.

## 2. Pre-Edit

- [x] 2.1 Pre-Edit 선언(편집 함수 · 불변식 · 롤백, 토글 무관 동작 변화, 손절 관측을 끄지 않는 근거 — 방향 술어 · `big.Rat` · 고점 기준 · 경고 래치). ObserveOnce FLM 의 경고 위치 문장을 B7 뒤로 고치고, 고점 기준이 새 기존 함수 편집을 부르면 그 FLM 번들 추가.

## 3. RED → GREEN

- [x] 3.1 RED: design 시험 1~6 — `analysis/tdd/red.txt`.
- [x] 3.2 GREEN: D1~D4 최소 구현, 한글 주석.
- [x] 3.3 편집 뒤 번들 재생성, engine(태그 포함 해당 범위) · official 시험.

## 4. 검증

- [x] 4.1 변이 원장 M1~M6(+).
- [x] 4.2 선택 시험 · `make lint` · `make test-seams` 해당 · strict · check_analysis.
- [x] 4.3 구현 적대 리뷰 → gstack review.
- [x] 4.4 Manager 독립 검증 PASS — 생산 diff = design 그대로(B7 거름 · big.Rat 배타 경계 · 판단 불가 = 판정), 선택 시험 재실행 ok
- [x] 4.5 `issues.md`: 기호 충돌(KR · US 같은 기호), 브로커 이상 지정가 처리, 단위 오류(C4), L5 토글 OFF 대기 잔류 원인, 비상 청산 `aggressivePrice` · tracer 통화 미대조, 간헐 엇갈림 경보 없음.

## 5. 종결

- [ ] 5.1 착지 기록 → origin/main merge → 완료 게이트 → archive → Story 경로 · PM sync.
