# a221 Tasks

> **High-risk(손절 경로 · 길 치우기 · 주문 제출).** 실계좌 주문을 내는 자동 시험 금지. 합성 값만. 운영 config · 저널 · 콘솔 접근 금지.
> 사용자 「모두 다 진행」 · 「a221 1」(2026-12-04). 범위: 완료 게이트 · archive · Manager main 병합까지. **운영 배포는 별도 승인.**
> 리뷰 최대 2회, 새 가드 · 정책은 Manager 결정 전 구현 금지. design 전제가 틀리면 문서를 고치지 말고 보고. 로그는 worktree 밖.

## 1. 계약과 증거

- [x] 1.1 증거(`analysis/`, 커밋 `a382d79e7`).
- [x] 1.1b Manager OpenSpec(후보 B).
- [x] 1.2 Story `STORY-TOS-a221`(FEAT 는 a220 · a223 과 같은 exit-policy Feature) 등록, registry · FEAT, tracker 재생성.
- [x] 1.3 편집 표면: `ObserveOnce` · `record` · `clearTheSymbol` · `workingSet` 호출자 · 부수효과 전수(AST · CodeGraph), 깨질 시험 목록(evidence §5.1 넷 + 새로 찾은 것), a166 census 대상 여부. → `analysis/edit-surface.md`(design `529e7d7ba` 반영 — D3-i 권고, 깨질 시험 확정 4 + D3-ii 조건부 2, a166 대상 아님).
- [x] 1.4 FLM/BTM pre-edit 번들: 편집할 생산 함수 전부 + 기대값을 바꿀 기존 시험 함수(gate ⑤). → `analysis/function-logic/` 6 번들(ObserveOnce · record · clearTheSymbol · workingSet · 시험 둘), BTM 은 커버리지 실측(`analysis/harness/btm-coverage.json`, 316 시험 rc 0), check_analysis rc 0.
- [x] 1.5 `openspec validate --strict`, proposal-freeze 적대 리뷰(최대 2회) — `review.md`(r1 BLOCKER 1 · P1 2 → D2 · D3, r2 P2 4 · P3 5 처분).
- [x] 1.6 Manager freeze.

## 2. Pre-Edit

- [x] 2.1 Pre-Edit 선언(편집 함수 · 불변식 · D3-i · D2b 허용식 위치 · D2c · D2d · 롤백 = 배포 직전 이미지 핀, 스키마 무변, 토글 무관 동작 변화). → review.md 「Pre-Edit 선언」, 번들 7(+ `Journal.ReleaseClearedExitProposal`).

## 3. RED → GREEN

- [x] 3.1 RED: design 시험 1~10 — 실패 원문 `analysis/tdd/red.txt`(회귀 · 대조 시험은 이유 표시).
- [x] 3.2 GREEN: D1~D5 최소 구현, 한글 주석.
- [x] 3.3 계약 시험 넷 갱신(design 11 — a090 census 둘은 D3-i 라 무변이어야 함), 편집 뒤 번들 재생성, `go test -tags tossos_testseams` engine · exitpolicy · journal + 추이 의존 패키지.

## 4. 검증

- [x] 4.1 변이 원장 M1~M7(+).
- [x] 4.2 선택 시험 · `make lint` · `make test-seams` 해당 · strict · check_analysis.
- [x] 4.3 구현 적대 리뷰 → gstack review.
- [x] 4.4 Manager 독립 검증. → Manager 독립 검증 PASS — 병합 뒤 ObserveOnce 순서(순회 → judgeAfterClear → prune → reportSourceAge → settleUnobserved) · 조기 반환 없음 확인, 선택 시험 재실행 ok.
- [x] 4.5 `issues.md`: R4(a150 admitted floor 띠 한 주기 보류, 운영 0) · 후보 D(δ 줄이기) · E(덮이지 않은 수량 먼저) · 운영 δ 재측정 방법. → issues.md 「I-F」.

## 5. 종결

- [x] 5.1 착지 기록 → origin/main merge → 완료 게이트 → archive → Story 경로 · PM sync.
