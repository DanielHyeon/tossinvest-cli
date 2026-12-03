# a219 review

## proposal-freeze 적대 리뷰 r1 (2026-12-04, 다른 컨텍스트) — 판정 「수정한 뒤 freeze」

원문: `analysis/review/proposal-freeze-r1.md` (P0 0 · P1 0 · P2 3 · P3 9).

### Manager 처분(2026-12-04) — 전부 수용

| ID | 반영 |
|---|---|
| P2-1 judged 는 judge 전에 채워져 본전을 담을 수 없음 | D2: `recordGivebackMarks` 가 US 에 한해 `o.breakEven(m)` 호출, KR 은 본전 미계산 · 미요구. 시그니처 변경으로 a218 시험 호출 인자 6곳 변경(KR 기대값 무수정) |
| P2-2 여유는 고점-본전 거리 | D2 정의 명시 · spec 문장 · proposal 정정, 시험 12, 배포 전 열린 US 포지션 위치 확인(5.2) |
| P2-3 시간외 세션 매도 고지 | D4 |
| P3-1 영값 Model 로 US 시험 공허 | DefaultModel 주입 · 본전 양성 대조 |
| P3-2 `진입×1.012` 항 동등 변이 | 변이 원장(낮은 요율 Model 또는 동등 사유) |
| P3-3 시험 10 기대값 | US 본전으로 재계산 |
| P3-4 KR · US 혼합 | 시험 11 · 변이 |
| P3-5 여유를 KR 에 적용 변이 | +1.200% 경계 시험 유지 명시 |
| P3-6 「KR 한정」 문구 | D4: 새 파일 · config schema · config/audit 주석 · judge · Context.ExitObserver 본문 주석(FLM 대상) · common-exit-policy delta |
| P3-7 audit 행 없음 | D4 · 배포 기록 |
| P3-8 시나리오 전제 | spec 「US 무장」 보강 |
| P3-9 경계 기대값 리터럴 | 시험 머리말 |

## 1.3 결과에 따른 Manager 결정(2026-12-04)

- 시그니처 변경으로 바뀌는 a218 시험 호출은 2곳(L125 · L128) — design D2 정정(r1 처분 때 6곳은 오기).
- `TestA218OnlyAToggledKRJudgementTakesTheFloor` 이름 유지(gate ⑤ 키 보존), US 경우만 새 동작으로.
- 새 시험 · 헬퍼는 새 파일에(기존 함수 `}` 바로 뒤 삽입은 앞 함수까지 FLM 대상 — 1.3 (d) 실측).

## proposal-freeze 적대 리뷰 r2 (2026-12-04, 다른 컨텍스트, 마지막 회차) — 판정 「수정한 뒤 freeze」

원문: `analysis/review/proposal-freeze-r2.md` (P0 0 · P1 0 · P2 2 · P3 7). r1 처분 반영 확인.

| ID | 처분(Manager, 전부 수용) |
|---|---|
| P2-1 시험 11 · 12 가 3.1 범위 밖 | tasks 3.1 → 1~12 |
| P2-2 배포 전 US 위치 보고 · 배포 기록 단계 없음 | tasks 5.2 (가)(다) |
| P3-1 본전 실패 무시 변이는 동등 | 변이 원장 「동등(fail-closed)」, 빈 본전 → 미무장 시험 |
| P3-2 시험 8 행동 시험 | KR `Quantity:""` 로 4 행 |
| P3-3 시험 11 US 2 포지션 | 반영 |
| P3-4 US 하네스 | 새 파일 새 헬퍼, 기존 entry 무편집 |
| P3-5 문구 모순 | D1 · D3 · D4 정정 |
| P3-6 롤백 · OFF 는 커밋된 하한을 안 되돌림 | D4 · 5.2 (다) |
| P3-7 시나리오 전제 | spec 「US 무장」 DefaultModel 구절 |

**Manager freeze(2026-12-04)**: 리뷰 상한 2회 도달, P0 · P1 없음, 처분 반영 · strict valid. 3.x 착수 허가.
