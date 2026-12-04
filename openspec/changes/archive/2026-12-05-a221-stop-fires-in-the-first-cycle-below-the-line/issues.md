# a221 issues

a221 의 범위 밖이거나 관측으로 남기는 항목. tasks 4.5 의 항목(R4 · 후보 D · E · 운영 δ 재측정)은 4.5 에서 이 파일에 더함.

## I-A (P2) — 발의 없는 보호 손절이 다른 intent 의 작업 중 엔진 매도를 치우지 않음 · HEAD 기존 위험 · a221 범위 밖 · 사람 결정 대기

- **기전**: 발의가 없는(또는 풀린) 판정의 치우기는 매도를 건너뜀(`internal/app/engine/exitloop.go` clearTheSymbol `if !buy && !withPending { continue }`).
  그래서 보호 손절이 다른 intent 의 작업 중 엔진 매도를 그대로 두고 ProjectedQuantity 전량을 제출함. 게이트웨이는 접수 확정된 작업 중 매도의 합을
  보유와 대조하지 않고, applyFloor 는 RECONCILE 차단 종목에서만 작동함.
- **실측**:
  - 리뷰어 탐침: base `412636f8d` 와 브랜치 `3e6668f16` 의 결과가 같음 — 보유 10 · 작업 중 매도 4 · sell x10 → 작업 중 매도 합 14 > 보유 10.
  - 구현자 c3 탐침(review.md 「변이 원장 4.1」): 첫 읽기 뒤 나타난 1 주 매도 위에 다음 주기 손절 x10 이 나감.
  - `TestA221NoProposalCancelsNoSell` 이 지금 동작(이 주기 sell x10)을 단언으로 고정함 — 후속 수리가 그 단언을 뒤집어야 함.
- **심각도는 브로커 동작에 달림**:
  - 매도가능 = 보유 − 미체결이면 손절이 거절되고 재발의 · 재거절이 반복됨. 남은 매도가 시세 위 지정가면 손절이 사실상 실행되지 않음(안전 불변식 4 위험).
  - 브로커가 받으면 과매도.
- **도달 후보**: flatten saga(`internal/flatten/liquidate.go`, `internal/protection/controller.go:551`)와 원장을 거친 수동 매도. 운영 빈도는 측정하지 않음.
- **a221 과의 관계**: a221 은 이 위험을 키우지 않음. 재확인의 「첫 읽기에 없던 주문」 무산(M15, `TestA221AnOrderAfterTheFirstReadKeepsTheHold`)이
  새 매도를 막고, 남는 창은 같은 주기 안 밀리초뿐임.
- **수리 후보**(별도 change, 사람 결정 필요):
  1. 보호 손절은 발의가 없어도 엔진 매도를 치움.
  2. 손절 수량 = 보유 − 작업 중 엔진 매도.

## I-B (P3-4) — RECONCILE 확정 하한 종목에서 재판정이 취소 직후 매도가능을 읽음 · 측정 안 됨 · 관측 항목

RECONCILE 확정 하한(applyFloor) 종목에서 치움 뒤 재판정은 취소가 확정된 직후 브로커 매도가능을 읽음. 그 취소가 아직 매도가능에 반영되지 않았으면
손절이 일부 수량만 나가고, 나머지는 HEAD 의 다음 주기 일괄 손절보다 늦을 수 있음. 배포 뒤 관측하고, 코드 수리는 권하지 않음.

## I-C — 비보호(익절) 전량 청산도 같은 주기 재판정을 탐 · 관찰

치움 뒤 재판정은 보호 손절에만 한정되지 않음 — 익절 전량 청산 판정도 같은 주기 재판정을 탐. spec 의 ADDED 요구가 「매도 취소」 일반을
다루므로 범위 안이며, 관찰로만 기록함.

## 시험 not-applicable (구현자 보고 — red.txt 와 같음)

- **「취소 접수 조회 실패」 하위 경우(시험 5)**: 원장 `ConfirmedCancelOf` 실패를 주입할 seam 이 없음. M3 은 나머지 하위 경우로 잡힘.
- **「보유 0 · 닫힘」 무산 판(시험 6)**: 같은 주기 안에서 보유를 0 으로 만드는 체결을 넣을 방법이 하네스에 없음. 다시 읽기의 닫힘 · 수량 0 무산은
  시험 5c 와 같은 갈래 함수(rereadAfterClear)로 덮음.

## 집계 — cycle.Proposed 가 재판정 발의도 셈

재판정 판에서 낸 발의도 `cycle.Proposed` 에 들어감 — A218 골든 S1-ladder c5 에서 proposed 가 0→1 로 바뀜. `cycle.Judged` · noteJudged · giveback 은
다시 세지 않음(D5). `Proposed` 를 쓰는 곳은 tracer 합산뿐이라 판정 · 경보에는 영향이 없음.

## I-D — 운영 효과 측정(gstack 2차 P3-3) · 관측 항목

배포 뒤 같은 주기 안의 「보류 행(`working_order_not_cleared`) → 손절 행」 쌍 수를 셈 — a221 이 실제로 앞당긴 손절 수. proposal 의 운영 효과는
이 측정 전까지 추정임.

## I-E — 다시 읽기의 자격 판정은 workingSet 을 손으로 옮긴 사본(gstack 2차 ADV-1)

`rereadAfterClear`(exit_after_clear.go)는 workingSet 의 탈락 갈래(닫힘 · 수량 0 · ExitEligible · 상태 손상 · 전략 보호 불일치 · 격리 · 정책 신원)를
옮겨 적었고, 둘의 짝을 강제하는 시험은 없음. 다음에 workingSet 탈락 갈래를 바꾸는 change 가 두 함수의 갈래를 대조하는 구조 시험을 넣을 것.

## 작은 기록(gstack 2차)

- ADV-2 불채택: `judgingAfterClear` 해제를 defer 로 바꾸지 않음 — 판정 중 패닉은 recover 가 없어 프로세스 종료라 표지가 남은 채 이어질 수 없음.
- ADV-3: M8 의 CAUGHT 증인은 재확인 접근자 시험(5b) 하나뿐 — 주기 수준에서는 D2c 가 가려 단독 증인 없음(원장 표기 유지).

## I-F (tasks 4.5) — R4 · 후보 D · E · 운영 δ 재측정

### R4 — a150 admitted floor 띠에서 첫 주기 손절 보류 · 다른 원인 · 운영 0 · 별도 결정 대상

- **모양**: a150 admitted floor(95)가 저장 손절선(90) **위**로 판정선을 올린 포지션에서 관측가가 그 사이(93)면 첫 주기 손절이
  `admitted_floor_reconciliation` 으로 보류되고(`record` B5 울타리) 다음 주기에 STOP_LOSS_LADDER 가 무장됨. 저장선 **아래**(89)는 a218 D4 가
  이미 같은 주기로 고쳤음.
- **근거**: `analysis/evidence.md` §2.3, 원문 `analysis/experiments/probe-a150-band-current-HEAD.txt`. 후보 A · AQ · B 는 결과를 바꾸지 않음
  (`probe-a150-band-candidate*.txt` 바이트 동일), design 시험 10 이 a221 뒤에도 바이트 동일을 고정함.
- **운영**: Manager 읽기 전용 저널 사본 질의 Q1(2026-12-04, 개수만)에서 보류된 손절 판정 0. 수리는 별도 change · 사람 결정.

### 후보 D — 종결 증거 지연(δ) 줄이기 · 미실측 · 제안만

엔진 매도 취소 접수 시 체결 감지에 그 주문의 즉시 조회(다음 poll 앞당김 · 종결 목록 우선 조회)를 요청함. 운영 지연의 본체(δ)를 직접 줄이는
유일한 후보이나 filldetect 쪽 API · 배선이 새로 필요하고 하네스로는 잴 수 없음(체결 감지 시계 의존). 운영 δ 가 관측 주기(2 s)를 크게 넘을 때
별도 change 로 검토함(evidence §5.3).

### 후보 E — 덮이지 않은 수량 먼저 손절 · 새 정책(High-risk) · 제안만

작업 중 익절 매도 수량을 뺀 나머지(예: 10 − 4 = 6)를 첫 주기에 즉시 손절하고 종결 증거 뒤 나머지를 손절함. 과매도 없이 첫 주기 보호를 주나
「발의 하나만 무장」 원장 불변식과 a094 해제 규칙을 바꿔야 함 — 사람 결정 전 구현 금지(evidence §5.3). I-A 수리 후보 2(손절 수량 = 보유 −
작업 중 엔진 매도)와 겹치므로 함께 결정할 것.

### 운영 δ 재측정 방법

- **질의**: `analysis/experiments/manager-queries.sql` 의 Q4(엔진 매도 취소 접수 → 그 주문 종결 스냅숏 커밋까지 초)와 Q2(보류 첫 기록 → 다음 손절
  무장까지 초 · 보류 주기 수)를 운영 저널의 **읽기 전용 사본**에서 돌림(SQLite, SELECT 만). 결과 모양은 합성 하네스 저널로 검증됨
  (`analysis/experiments/sql-on-harness.txt`).
- **기록 범위**: 개수 · 초 · 주기 수만 남김 — 종목 · 계좌 · 금액은 남기지 않음(안전 부트스트랩 8).
- **현재 값**: 2026-12-04 Q4 엔진 매도 취소 1 건 δ = 0 s(표본 1). 표본이 작아 운영 효과는 아직 추정임 — 배포 뒤 I-D 의 쌍 수와 함께 다시 셈.
- **판단 기준**: δ 가 관측 주기(2 s)를 크게 넘거나 `noteDelay` 경보(30 s, `DefaultExitLiquidationDelayBound`)가 울리면 후보 D 를 별도 change 로 올림.
