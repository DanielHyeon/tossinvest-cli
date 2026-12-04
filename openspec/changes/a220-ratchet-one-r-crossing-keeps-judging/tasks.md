# a220 Tasks

> **High-risk(복구 선택기 — 손절 판정 경로).** 실계좌 주문을 내는 자동 시험 금지. 픽스처는 합성 값만. 운영 config · 저널 · 콘솔에 접근하지 않는다.
> 사용자 「a220도 a219 끝나면 이어서 진행해」 · D2 「네」(2026-12-04): 완료 게이트 · archive · Manager main 병합 · 운영 배포까지 승인됨.
> 리뷰는 최대 2회차, 리뷰가 낸 새 가드 · 새 정책은 Manager 결정 전 구현 금지. design 전제가 틀리면 문서를 고치지 말고 보고. 로그는 worktree 밖.

## 1. 계약과 증거

- [x] 1.1 change 디렉터리 · 증거(`analysis/evidence.md`, `analysis/ast-evidence/`, `analysis/experiments/`, 커밋 `ab335ba03`).
- [x] 1.1b Manager OpenSpec — 사용자 결정 D2(2026-12-04).
- [x] 1.2 Story `STORY-TOS-a220`(FEAT-TOS-009) 등록, registry · FEAT, tracker 재생성.
- [x] 1.3 편집 표면(`analysis/edit-surface.md`): 생산 호출 자리 4곳마다 선택 전 derivation 검증 유무(design D4 — 검증 없는 자리가 있으면 보고 후 정지), `RecoverySelectorRevision` 을 단언하는 시험 전수, 닫힌 포지션의 격리 행이 재판정 대상이 아닌지(`workingSet` 경로), 깨질 시험 전수.
- [x] 1.4 편집 대상 기존 함수(`compareRecoveryStage` · `SelectRecoverySnapshot` · `TestRecoveryRefusesCrossedAxesAndPolicyDrift` · 개정 상수 단언 시험) FLM/BTM pre-edit 번들(gate ⑤).
- [x] 1.5 `openspec validate --strict`, proposal-freeze 적대 리뷰(최대 2회) — `review.md`.
- [x] 1.6 Manager freeze.

## 2. Pre-Edit

- [x] 2.1 Pre-Edit 선언(편집 함수 · 불변식 · 롤백 = a219 이미지 핀, 스키마 변경 없음, 토글 무관 동작 변화).

## 3. RED → GREEN

- [x] 3.1 RED: design 시험 1~13(6b · 11b 포함) — 실패 원문 `analysis/tdd/red.txt`(설계상 RED 가 아닌 회귀 · 대조 시험은 이유와 함께 표시).
- [x] 3.2 GREEN: D1~D3 최소 구현, 한글 주석.
- [x] 3.3 편집 뒤 번들 재생성, exitpolicy · journal · engine 시험 통과.

## 4. 검증

- [x] 4.1 변이 원장 — design 「변이 원장」 M1~M12.
- [ ] 4.2 선택 시험 · `make lint` · `make test-seams` 해당 · strict · check_analysis.
- [ ] 4.3 구현 적대 리뷰 → gstack review.
- [ ] 4.4 Manager 독립 검증.
- [ ] 4.5 `issues.md`: BREAKEVEN 추가 매수 잔여(시험 11b, 본전 십진 반올림 후보) · a218 D3 (b) 「N2 는 OFF 와 같은 격리」 문장 낡음 · 부분익절 대기 중 돌파 주기의 한 주기 손절 지연(C6) · main spec 「개정이 다르면」 대 코드 「더 낮으면」(r1 P3-2) · 저장 line 방어가 derivation 한 겹(r2).

## 5. 종결

- [ ] 5.1 착지 기록 → origin/main merge → 완료 게이트 → archive → Story 경로 · PM sync.
- 5.2 (체크박스 아님) 운영 반영(승인됨): `make image` → httpapi · tossos 교체 → 엔진 · reconcile 확인 → 배포 기록(schema-compatibility 파일)에
  「토글 무관 결함 수리 · 선택기 개정 3 · 운영 RATCHET 0 건 · 미해제 격리 행 수 · 롤백 = a219 이미지(schema 38, 백업 복원 불필요)」 명시.
