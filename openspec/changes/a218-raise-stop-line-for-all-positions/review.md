# a218 review

## proposal-freeze 적대 리뷰 r1 (2026-12-03, 다른 컨텍스트) — 판정 「수정한 뒤 freeze」

원문: `analysis/review/proposal-freeze-r1.md` (P1 2 · P2 7 · P3 6).

### Manager 처분(2026-12-03)

| ID | 처분 | 반영 |
|---|---|---|
| P1-1 a150 울타리 + pending → 정리 갈래의 pending 해제가 울타리를 깨 손절 무장이 다음 주기 | 수용 | design D4 재작성: 저장 손절선이 이미 깨진 주기는 a150 floor 를 빼고 판정(B5 무편집). 시험 6p |
| P1-2 risk-management main 요구와 모순 | 수용 | `specs/risk-management` MODIFIED + 시나리오 「Stored stop already breached」 |
| P2-1 a218 하한 주기의 보호 발의 보류 | 수용 | D3 원칙 「하한은 발의 없는 주기에만 커밋」 (a) — 발의가 나오면 하한 빼고 재평가. 시험 8 |
| P2-2 reJudge 기회 소진 | 수용 | D3: reJudge 주기는 하한 없음. 시험 17 |
| P2-3 PK 에 lifecycle_generation 누락 | 수용 | D5 PK · 메모리 키. 시험 19 |
| P2-4 기록 쓰기가 손절 루프를 busy_timeout 동안 막음 | 수용 | D5: settleUnobserved 뒤 · 기한 ≤ 250 ms · 커밋 뒤 메모리 갱신, 기한이 안 먹으면 보고(구조화 로그 대안) |
| P2-5 편입 기준은 편입 관측가 | 수용(고지) | D8 · 사용자 보고 |
| P2-6 Baseline Ratchet 식과의 관계 | 수용 | exit-policy ADDED 요구 1 에 명시, D8 |
| P2-7 FLM 목록 · D2 의 a150 확장 | 수용 | D3 편집 자리(judgeLadder · judgeRatchet), D2 a150 확장은 보고만 · D7 예외 문구 |
| P3-1 baseline 이 대체 주문가로 쓰임 | 수용 | D1 정규화(기존 baseline 관례) · 1.3 (가) |
| P3-2 상향 이유 미기록 | 범위 밖 | issues 후보 |
| P3-3 audit 행은 a197 처럼 별도 | 수용 | D6 |
| P3-4 미커밋 하한 갭 | 수용(문서) | D8 |
| P3-5 시험 공백 | 수용 | 시험 1 · 6p · 7 · 8 · 10b · 17 · 18 · 19 |
| P3-6 메모리 집합 정리 | 수용 | D5 |

N1 의 a150 쪽(a150 상향 + rung 승격 → 익절 소실, 기존 결함)은 이 change 에서 고치지 않고 issues 후보(D4 마지막).

## 1.3 결과에 따른 Manager 결정(2026-12-03)

원문: `analysis/edit-surface.md`(커밋 7c9adf906 · 6376bd7bb).

| 항목 | 사실 | 결정 |
|---|---|---|
| (가) 정규화 | 「CanonicalDecimal · 호가 처리」 관례 없음, 기존 baseline 은 평가기 `formatPrice` | D1: 같은 `formatPrice` 관례, 호가 정규화 없음(대체 주문가 갈래는 생산 경로에서 미도달 — issues 후보) |
| (나) D2 비교값 | `floorExpectedState.Baseline` 과 비교하면 a150 포지션 판정이 멈춤 | D2: a218 하한 넣기 전 값(a150 반영 후)과 비교, `managed` 필드 하나를 D3 되돌림과 공유 |
| (사) D5 기한 | context 기한이 busy 대기를 못 끊음(250 ms → 4.5 s) | D5: busy 대기 ≤ 50 ms 연결, 바쁘면 그 주기 버림. 구조화 로그는 보존(10 MB × 3, 재배포 소실) 때문에 기각 — 사용자 결정 ④(표) 유지 |
| D8 REAPPLY 하향 | 승인된 하향도 다음 주기 하한이 다시 올림 | D8 에 고지 문구, 사용자 보고 |

## proposal-freeze 적대 리뷰 r2 (2026-12-03, 다른 컨텍스트, 마지막 회차) — 판정 「수정한 뒤 freeze」

원문: `analysis/review/proposal-freeze-r2.md` (P0 0 · P1 0 · P2 3 · P3 8). r1 지적 반영은 전부 확인됨.

### Manager 처분(2026-12-03) — 전부 수용

| ID | 반영 |
|---|---|
| P2-1 시험 15 가 D2 와 반대 | 시험 15 (가)(나)(다)로 재작성 |
| P2-2 D5 연결 방식 미결 · 단일 writer 불변식 | D5: 전용 핸들(busy 50 ms, SetMaxOpenConns 1, defer 롤백), conn 단위 PRAGMA 기각, 불변식 예외 근거 · 저널 주석. 시험 19 · 변이 2 추가 |
| P2-3 시험 19 공허 · 충족 불가 | 실패 격리는 다음 주기로, 시간은 기록 함수 구간만 |
| P3-1 D4 주기의 표 교체 방어 비교값 | D2: D4 로 a150 을 뺀 주기에도 비교값은 a150 값 — 시험 15 (다) |
| P3-2 D4 보류 범위 문구 | D4 문구 정정(합성 후보 돌파 포함, 기존 동작) |
| P3-3 risk-management 시나리오 과장 | 「admitted floor 없는 포지션과 똑같이 판정 · 무장」 으로 |
| P3-4 시나리오 · 시험 전제 | exit-policy 시나리오 · 시험 2 · 3 · 11 전제 보강 |
| P3-5 tasks 3.1 번호 · RED 대상 | 3.1 정정(6 · 6p 가 현재 결함 RED) |
| P3-6 formatPrice 비공개 | D1: 공개 경로 또는 내보낸 래퍼, 근거는 CompareDecimal |
| P3-7 변이 누락 | 변이 원장 보강 |
| P3-8 float 문구 | D1 정정 |

**Manager freeze(2026-12-03)**: 리뷰 상한 2회 도달, P0 · P1 없음, 위 처분 반영 · strict valid. 3.x 착수 허가.
