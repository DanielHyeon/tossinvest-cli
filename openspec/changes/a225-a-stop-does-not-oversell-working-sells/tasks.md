# a225 Tasks

> **High-risk(보호 손절 수량 — 손절 경로).** 실계좌 주문을 내는 자동 시험 금지. 합성 값만. 운영 config · 저널 · 콘솔 접근 금지(Manager 읽기 전용 측정 제외).
> 사용자 「새 change를 열어 증거를 먼저 잰다」 · 「1번으로 진행해」(2026-12-04). 범위: 완료 게이트 · archive · Manager main 병합까지. **운영 배포는 별도 승인.**
> 리뷰 최대 2회, 새 가드 · 정책은 Manager 결정 전 구현 금지. design 전제가 틀리면 문서를 고치지 말고 보고. 로그는 worktree 밖.
> a221(미병합, `exitloop.go` `clearTheSymbol` · `record` · `ObserveOnce` 편집)과 겹침 — 늦게 착지하는 쪽이 main 병합 뒤 FLM · 변이 기준점 재정렬.

## 1. 계약과 증거

- [x] 1.1 증거 1차 · 2차(`analysis/`, 커밋 `2749405cf` · `506d638c8`), Manager 운영 측정(개수만).
- [x] 1.1b Manager OpenSpec(사용자 선택 후보 1).
- [ ] 1.2 Story `STORY-TOS-a225`(FEAT-TOS-009) 등록, registry · FEAT, tracker 재생성.
- [ ] 1.3 편집 표면: 거절 갈래 · 수량 결정 자리 · 주기 끝 호출 자리(AST · CodeGraph), 경보 종류 · key 와 a091 critical 수 핀 · a090 · a163 · a197 census 영향, 깨질 시험 목록.
- [ ] 1.4 FLM/BTM pre-edit 번들(편집하는 기존 함수 전부, gate ⑤).
- [ ] 1.5 `openspec validate --strict`, proposal-freeze 적대 리뷰(최대 2회) — `review.md`.
- [ ] 1.6 Manager freeze.

## 2. Pre-Edit

- [ ] 2.1 Pre-Edit 선언(편집 함수 · 불변식 4 · 6 근거 · 롤백 · 토글 무관 동작 변화 · 정상 경로 조회 0).

## 3. RED → GREEN

- [ ] 3.1 RED: design 시험 1~10 — 실패 원문 `analysis/tdd/red.txt`(회귀 · 대조 시험은 이유 표시). evidence 탐침 시험(`a225_evidence_*`)은 뒤집거나 정리.
- [ ] 3.2 GREEN: 최소 구현(새 코드는 새 파일), 한글 주석.
- [ ] 3.3 편집 뒤 번들 재생성, 영향 패키지 시험(추이 의존 · census 포함, 무태그 · `-tags tossos_testseams`).

## 4. 검증

- [ ] 4.1 변이 원장 M1~M10(+).
- [ ] 4.2 선택 시험 · `make lint` · `make test-seams` 해당 · strict · check_analysis.
- [ ] 4.3 구현 적대 리뷰 → gstack review.
- [ ] 4.4 Manager 독립 검증.
- [ ] 4.5 `issues.md`: RECONCILE 확정 하한 원장 매도 이중 차감 후보 · 앱 매도가 덮는 몫(시세 위 지정가) · 「보유 이하 · 매도가능 초과」 브로커 응답 미측정(측정 설계 evidence-r2 K, 사람 승인) · 409 응답이면 IN_DOUBT 로 열리지 않음 · 재시작 시 기억 소실.

## 5. 종결

- [ ] 5.1 착지 기록 → origin/main merge → 완료 게이트 → archive → Story 경로 · PM sync.
