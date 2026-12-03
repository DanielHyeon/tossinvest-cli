# a219 design — US 추적 하한

근거: `analysis/evidence.md`(Q1~Q6), `analysis/ast-evidence/`(기준 `2a7fa2cad`). a218 design(archive `2026-12-03-a218-raise-stop-line-for-all-positions`) D1~D8 을 그대로 잇는다.

## 사용자 결정(2026-12-04)

| # | 결정 |
|---|---|
| U1 | US 포지션에도 추적 하한 · 눌림 기록(「US 하한도 켜두세요」 · 「네」) |
| U2 | US 첫 하한 여유: watermark 가 본전 × 1.007 이상일 때만 무장(「1」) — KR 의 무장 시 틈(≈ 0.7%)과 같은 수준 |

## D1 시장 범위

- `raiseTrailingFloor` B2 · `givebackMarksFor` B1 의 `market != clock.MarketKR` 를 「KR 도 US 도 아님」 으로 바꾼다(`ParseMarket` 실패는 지금처럼 반환 — 실제로는 judge 의 `breakEven` 이 먼저 반환, evidence Q1).
- 다른 함수(`trailingFloorMustYield` · `dropBreachedAdmittedFloor` · `recordGivebackMarks` · judge · 저널)는 시장 분기가 없어 그대로다(evidence Q1, AST).

## D2 US 무장 조건

- KR: `armed = watermark ≥ entry × 1.012`(a218 그대로, 바이트 동일).
- US: `armed = watermark ≥ entry × 1.012 ∧ watermark ≥ breakEven × 1.007`. 상수 `trailingFloorUSBreakEvenMargin = "1.007"`(근거 주석: 사용자 결정 U2, KR 틈과 같은 수준).
  DefaultModel 에서 본전 = entry × 1.02123357 이므로 실효 무장 ≈ entry × 1.02838(+2.84%). 무장 뒤 하한 = max(본전, watermark × 0.98) — 본전/0.98 ≈ +4.21% 부터 고점 추적.
- 본전은 judge 가 이미 계산한 값(`breakEven`, exitloop.go:1090-1100)을 그대로 쓴다. 눌림 기록(`givebackMarksFor`)은 지금 본전을 받지 않으므로, 판정 진입 자리에서
  모으는 `givebackCycle.judged` 항목에 그 판정이 쓴 본전을 함께 담아 같은 무장 판정을 쓴다(새 계산 · 새 브로커 호출 없음). 1.3 에서 AST 로 자리 확정.
- 무장 판정은 `trailingFloorWatermark` 한 곳에 둔다(하한 · 기록이 같은 함수를 부름 — 두 사본 금지). 시그니처에 본전 · 시장을 더한다.
- 비교는 a218 과 같이 `ScaledPrice` · `CompareDecimal`(US 센트 · 1달러 미만 정확 — evidence Q2 탐침).

## D3 OFF · KR 불변

- 토글 거짓: a218 과 같다(시장 분기 전에 반환).
- KR: 무장 식 · 하한 · 기록 결과가 a218 과 같다 — 시험으로 고정(KR 경우의 기존 a218 시험 전부 무수정 통과 + KR 에 US 여유 조건이 끼지 않음을 단언).

## D4 결과로 바뀌는 것(사용자 고지)

- 배포 즉시 열린 US 포지션에 적용(토글 이미 켜짐). 고점이 본전 × 1.007(≈ +2.84%)을 넘은 무발의 주기에 하한 = 본전(≈ +2.12%)으로 오르고, ≈ +4.21% 위부터 고점 × 0.98 을 따른다.
- US 본전은 미검증 과대추정 요율(수수료 · FX 양쪽)에서 나와 하한이 실제 본전보다 높을 수 있다 — 매도가 실제로는 소폭 이익일 수 있는 보수 방향.
- 정규장 밖(프리 · 애프터 · 주간) 시세도 판정에 들어간다(세션 게이트 없음, 기존 US 손절과 같음). 얇은 시간외 시세가 고점을 올릴 수 있다(a218 P2-1 과 같은 종류, 폐기된 수리).

## 시험(RED 먼저)

1. US LADDER: watermark < 본전 × 1.007 → 하한 · 기록 없음(관측가 > 본전이어도).
2. US: watermark = 본전 × 1.007 정확히 → 무장(경계 포함), 하한 = 본전(관측가 > 본전, 무발의).
3. US: watermark > 본전/0.98 → 하한 = watermark × 0.98.
4. US: 하한 ≥ 관측가 → 하한 없음.
5. US RATCHET 복구 충돌 구간 → 하한 빠짐(a218 D3 그대로).
6. US 눌림 기록: 무장 뒤 임계 첫 통과 1 행, 무장 전 0 행.
7. US 1 달러 미만 진입가 · 센트 가격에서 1 · 2 · 3 성립.
8. KR 불변: a218 시험 전부 무수정 통과, KR 무장 경계(+1.2%)가 US 여유 조건과 무관.
9. 토글 거짓 · US → 하한 · 기록 없음(OFF golden 그대로).
10. 기존 `TestA218OnlyAToggledKRJudgementTakesTheFloor` 의 US 경우를 새 동작으로 바꿈(뒤집힘을 review 에 기록).

## 변이 원장(최소)

시장 조건 KR 로 되돌림(하한) · 같은 것(기록) · US 여유 조건 제거 · 여유 `≥` → `>` · 여유를 KR 에도 적용 · 여유 배율 1.007 → 1 · 기록이 하한과 다른 무장 판정을 씀 ·
기록 쪽 본전 누락(빈 값 → 무장 안 됨/됨) — 닿음 확인 · 무변이 대조군 GREEN 뒤.
