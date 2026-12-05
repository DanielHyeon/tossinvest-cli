# a219 design — US 추적 하한

근거: `analysis/evidence.md`(Q1~Q6), `analysis/ast-evidence/`(기준 `2a7fa2cad`). a218 design(archive `2026-12-03-a218-raise-stop-line-for-all-positions`) D1~D8 을 그대로 잇는다.

## 사용자 결정(2026-12-04)

| # | 결정 |
|---|---|
| U1 | US 포지션에도 추적 하한 · 눌림 기록(「US 하한도 켜두세요」 · 「네」) |
| U2 | US 첫 하한 여유: watermark 가 본전 × 1.007 이상일 때만 무장(「1」) — KR 의 무장 시 틈(≈ 0.7%)과 같은 수준 |

## D1 시장 범위

- `raiseTrailingFloor` B2 · `givebackMarksFor` B1 의 `market != clock.MarketKR` 를 「KR 도 US 도 아님」 으로 바꾼다(`ParseMarket` 실패는 지금처럼 반환 — 실제로는 judge 의 `breakEven` 이 먼저 반환, evidence Q1).
- 다른 함수(`trailingFloorMustYield` · `dropBreachedAdmittedFloor` · judge · 저널)는 시장 분기가 없어 그대로다(evidence Q1, AST). `recordGivebackMarks` 는 D2 의 US 본전 갈래가 들어간다.

## D2 US 무장 조건

- KR: `armed = watermark ≥ entry × 1.012`(a218 그대로, 바이트 동일).
- US: `armed = watermark ≥ entry × 1.012 ∧ watermark ≥ breakEven × 1.007`. 상수 `trailingFloorUSBreakEvenMargin = "1.007"`(근거 주석: 사용자 결정 U2, KR 틈과 같은 수준).
  DefaultModel 에서 본전 = entry × 1.02123357 이므로 실효 무장 ≈ entry × 1.02838(+2.84%). 무장 뒤 하한 = max(본전, watermark × 0.98) — 본전/0.98 ≈ +4.21% 부터 고점 추적.
- 본전 — 하한 경로: judge 가 이미 계산한 값(`breakEven`, exitloop.go:1090-1100)을 `raiseTrailingFloor` 가 지금처럼 받는다.
- 본전 — 눌림 기록 경로(r1 P2-1 처분, Manager 2026-12-04): `givebackCycle.judged` 는 judge 호출 **전**(ObserveOnce L582)에 채워지고 본전은 judge 안에서야 생기므로
  「판정이 쓴 본전을 담는다」 는 불가능하다. 그래서 `recordGivebackMarks` 가 **US 포지션에 한해** `o.breakEven(m)` 을 부른다 — 입력(Market · Quantity ·
  EntryPrice)이 judge 와 같고 Costs 는 순수 함수라 값이 같다(r1 확인). 본전 계산이 실패하면 그 포지션은 기록하지 않는다. **KR 은 본전을 계산하지도 요구하지도
  않는다** — KR 바이트 동일의 조건. judge(a163 핀) · judged 타입은 건드리지 않는다.
- `givebackMarksFor` · `trailingFloorWatermark` 는 본전 인자를 받는다(KR 은 빈 값을 넘기고 무시). 이 시그니처 변경으로 a218 시험의 호출 인자 2곳
  (a218_trailing_floor_internal_test.go L125 · L128, 같은 시험 함수 — 1.3 실측; judged 타입 · recordGivebackMarks 시그니처는 그대로라 L295 · L324 · L400-402 · L440 무변)이 바뀐다 — **인자만 바꾸고 KR 기대값은 하나도 바꾸지 않는다**(시험 8 의 「무수정」 은 「기대값 무수정」 으로 정정).
- 무장 판정은 `trailingFloorWatermark` 한 곳에 둔다(하한 · 기록이 같은 함수를 부름 — 두 사본 금지). 시그니처에 본전 · 시장을 더한다.
- 비교는 a218 과 같이 `ScaledPrice` · `CompareDecimal`(US 센트 · 1달러 미만 정확 — evidence Q2 탐침).

- **여유의 정의(r1 P2-2)**: 1.007 은 **고점(watermark)과 본전 사이**의 거리다. 관측가와 본전 사이 거리를 보장하지 않는다 — 저장 고점이 이미 본전 × 1.007 이상이고
  관측가가 본전 바로 위면 하한 = 본전이 관측가 바로 아래에 커밋된다(r1 탐침: 고점 103.5 · 관측가 102.1240 → 틈 0.0006%). 이것은 KR(a218)과 같은 성질이고
  (KR 도 고점 +1.2% 뒤 관측가가 본전 근처면 같다), 사용자에게 설명한 규칙(「고점이 본전 + 0.7% 를 넘어야 하한을 켠다」)과 같다. 「올랐다가 본전 아래로 가는 것」 을
  막는 의도된 동작이며, 보호선은 오르기만 하므로 안전 불변식 위반이 아니다. 배포 전 Manager 가 열린 US 포지션의 위치(고점 · 본전 × 1.007 · 현재가)를 개수 · 구간으로만
  확인해 보고한다(5.2).

## D3 OFF · KR 불변

- 토글 거짓: a218 과 같다(시장 분기 전에 반환).
- KR: 무장 식 · 하한 · 기록 결과가 a218 과 같다 — 시험으로 고정(기존 a218 시험 기대값 무수정 통과 + KR 에 US 여유 조건이 끼지 않음을 단언).

## D4 결과로 바뀌는 것(사용자 고지)

- 배포 즉시 열린 US 포지션에 적용(토글 이미 켜짐). 고점이 본전 × 1.007(≈ +2.84%)을 넘은 무발의 주기에 하한 = 본전(≈ +2.12%)으로 오르고, ≈ +4.21% 위부터 고점 × 0.98 을 따른다.
- US 본전은 미검증 과대추정 요율(수수료 · FX 양쪽)에서 나와 하한이 실제 본전보다 높을 수 있다 — 매도가 실제로는 소폭 이익일 수 있는 보수 방향.
- 정규장 밖(프리 · 애프터 · 주간) 시세도 판정에 들어간다(세션 게이트 없음, 기존 US 손절과 같음). 얇은 시간외 시세가 고점을 올릴 수 있다(a218 P2-1 과 같은 종류, 폐기된 수리).
- **시간외 세션의 매도(r1 P2-3)**: 하한이 시간외에 깨지면 그 세션에서 관측가 지정가로 전량 보호 매도를 낸다. 브로커가 그 세션 주문을 받는지 · 거절 뒤 엔진 동작은
  미측정(docs/operations.md:347-351). 하한은 고점 2% 아래라 기존 US 손절보다 발의가 잦다.
- 토글이 이미 참이라 이 배포는 새 audit 행을 남기지 않는다 — US 적용 시작은 배포 기록(schema-compatibility 파일)에만 남고, US 만 끄는 방법은 이미지 롤백뿐이다(r1 P3-7). 롤백 · 토글 OFF 는 이미 커밋된 US 하한을 되돌리지 않는다(보호선은 낮아지지 않음, r2 P3-6).
- 「KR 한정」 문구 정리: 새 파일(a218_trailing_floor.go · a218_giveback.go · `internal/exitpolicy/a218_scaled_price.go:3`) 주석, `schemas/config.schema.json:116`, config · audit 주석, judge · Context.ExitObserver 본문 주석
  (본문이라 FLM 번들 대상)을 KR · US 로 고친다. common-exit-policy spec 의 「KR 추적 하한」 문구(L46 · L56)는 a219 delta 에서 함께 고친다(r1 P3-6).

## 시험(RED 먼저)

US 루프 수준 시험은 새 파일의 새 US 헬퍼로 만든다 — 기존 `(h *exitHarness).entry`(kr/KRW 고정, exitloop_test.go:319-344)는 고치지 않는다(gate ⑤ · 호출자 전수 변경 회피, r2 P3-4). US 시험은 `costs.DefaultModel()` 을 주입하고 본전 값을 양성 대조로 단언한다(영값 Model 은 US 본전 = 진입가라 여유 조건이 묶이지 않음 — r1 P3-1). 경계 기대값은
`ScaledPrice` 가 아니라 리터럴 · 독립 계산으로 쓴다(r1 P3-9).

1. US LADDER: watermark < 본전 × 1.007 → 하한 · 기록 없음(관측가 > 본전이어도).
2. US: watermark = 본전 × 1.007 정확히(리터럴) → 무장(경계 포함), 하한 = 본전(관측가 > 본전, 본전 > 현재 보호선, 무발의).
3. US: watermark > 본전/0.98 → 하한 = watermark × 0.98.
4. US: 하한 ≥ 관측가 → 하한 없음.
5. US RATCHET 복구 충돌 구간 → 하한 빠짐(a218 D3 그대로).
6. US 눌림 기록: 무장 뒤 임계 첫 통과 1 행, 무장 전 0 행, US 본전 계산 실패 → 그 포지션 0 행 · 다른 포지션 영향 없음.
7. US 1 달러 미만 진입가 · 센트 가격에서 1 · 2 · 3 성립.
8. KR 불변: a218 시험 기대값 무수정 통과(호출 인자만 변경), 정확히 +1.200% KR 경계 시험(a218_trailing_floor_test.go:80) 유지, KR 기록 경로가 본전을 계산하지 않음 — 행동으로: KR 포지션 `Quantity:""`(본전 계산이 실패할 입력)로도 눌림 4 행이 기록됨(r2 P3-2).
9. 토글 거짓 · US → 하한 · 기록 없음(OFF golden 그대로).
10. 기존 `TestA218OnlyAToggledKRJudgementTakesTheFloor`(이름 유지 — gate ⑤ 키 보존)의 US 경우를 새 동작으로(US 본전으로 기대값 재계산 — r1 탐침 71486.34984833165, review 에 뒤집힘 기록).
11. 한 주기에 KR 1 · 진입가가 다른 US 2 가 섞인 판정 · 기록 — 각자 자기 본전 · 자기 무장(r1 P3-4, r2 P3-3).
12. 배포 순간 경우: 저장 고점 ≥ 본전 × 1.007 · 관측가가 본전 바로 위 → 하한 = 본전(문서화된 동작 고정, r1 P2-2).

## 변이 원장(최소)

시장 조건 KR 로 되돌림(하한) · 같은 것(기록) · US 여유 조건 제거 · 여유 `≥` → `>` · 여유를 KR 에도 적용(KR 본전 × 1.007 = 진입 × 1.012055 라 +1.200% 경계 시험이 잡음) ·
여유 배율 1.007 → 1 · 기록이 하한과 다른 무장 판정 · 기록 쪽 본전 누락 · 다른 포지션 본전 사용 · US 의 `진입 × 1.012` 항 제거(DefaultModel 에선 동등 —
낮은 요율 Model 시험으로 묶거나 원장에 동등 사유 기록, r1 P3-2) · US 기록에서 본전 실패를 무시하고 기록(**동등 — fail-closed**: 빈 본전은 `parseRat` 이 막고(decimal.go:63-64) 생산에선 judge 의 refused 래치가 먼저 섬(exitloop.go:1954) — 원장에 동등 사유, 빈 본전 → 미무장은 시험으로 고정, r2 P3-1) — 닿음 확인 · 무변이 대조군 GREEN 뒤.
