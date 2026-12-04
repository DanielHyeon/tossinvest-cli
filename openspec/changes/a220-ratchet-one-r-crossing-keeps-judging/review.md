# a220 Review

## proposal-freeze r1 (2026-12-04, 별도 적대적 리뷰어, HEAD dc8b6d551)

판정: P1 0 · P2 4 · P3 5. 실험: 순수 전수 104,976 쌍(위조 포함) — 선택 결과가 두 후보보다 보호선 · 고점이 낮은 경우 0; `TestA220Sweep` D2 사본 거부 1,048 → 120; 래더 rung 미활성 쌍 · 위조 저장 line · NextTarget 표기 차이 탐침. 원문 요지는 `analysis/review/proposal-freeze-r1.md`.

| # | 지적 | Manager 처분 |
|---|---|---|
| P2-1 | 설계 시험 6(래더 같은 단계 · 다른 다음 라인 거부)이 D1 과 모순 — D1 이 RatchetLevel NONE(래더)에도 적용됨 | 수용: D1 · D2 를 RatchetLevel ≠ NONE 으로 한정(범위 좁히기, 새 가드 아님). 시험 6 문구 유지 · 6 에 RATCHET NONE 추가, 변이 M10 추가, spec MODIFIED 문장 · ladder 시나리오 추가 |
| P2-2 | 「같은 단계 · 목표만 후퇴 · 다른 축 같음」 이 B8 격리(경보) → 저장 선택 · 그 주기 발의 버림(경보 없음)으로 바뀌는데 미기술 | 수용: design 불변식에 생산 도달 불가 논거(file:line) 기술, 시험 6b 로 고정, 시험 10 재계산 후보에 손절 발의를 넣어 위조 저장 line 이 손절을 삼키지 않음 단언, spec 시나리오 추가 |
| P2-3 | BREAKEVEN 잔여 120 쌍은 추가 매수(엔진 scale-in 포함)라는 실재 경로가 있음 | 수용(비목표 유지): proposal 비목표 문구 정정, 엔진 시험 11b(E4 — 현재 동작 격리 + 경보 고정), issues 등록 예정. a220 이 악화시키지 않음 |
| P2-4 | 「a218 · a219 ON 동작 불변」 이 너무 강함 — N2 · N2b · N2c ON 주기는 하한 빼기 → 격리에서 하한 커밋으로 바뀜(보호선 올림 방향) | 수용: design 주장 정정, 시험 11 에 ON 판(격리 0 · 보호선 ≥ OFF · 손절 무장), a218 D3 (b) 문장 낡음은 issues |
| P3-1 | 「어떤 사유든」 재판정은 틀림 — `NeedsReJudgement` 가 ambiguous_recovery · 낮은 개정만 받음 | 수용: 표 정정 |
| P3-2 | main spec 「개정이 다르면」 대 코드 「더 낮으면」 의 기존 불일치, 롤백 판정 경로 무관 | issues 만 |
| P3-3 | D1 비교 오류 갈래는 `validateRecoverySnapshot` 이 먼저 막아 도달 불가 — 변이 생존 | 수용: 갈래는 fail-closed 유지, 원장에 「도달 불가 — 동등」(M11), M2 는 순수 시험으로만 |
| P3-4 | M9 픽스처 함정(OutputDigest 재봉인 · 평탄화 열)이 design 에 없음 | 수용: 시험 10 에 기술 |
| P3-5 | spec delta 가 기존 요구사항과 모순 없음 | 확인 — 조치 없음 |

