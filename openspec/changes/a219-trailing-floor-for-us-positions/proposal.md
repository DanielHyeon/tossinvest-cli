# a219 — 추적 하한을 US 포지션에도 둔다(본전 + 0.7% 여유 뒤 무장)

## Why

사용자 지시(2026-12-03 「US 하한도 켜두세요」 · 2026-12-04 「네」 · 「1」).

a218 은 US 를 뺐다 — 비용 모형(DefaultModel, 과대추정)상 US 본전이 진입가 +2.12% 라 트리거(+1.2%)에서 하한이 관측가 위에 놓여 켜자마자 팔린다는 이유였다.
a218 결정 ② 「하한은 관측가보다 낮을 때만 올림」 이 그 경로를 막았으므로 US 에서도 켜자마자 매도는 없다(`analysis/evidence.md` Q3).
남은 문제(evidence 「반대 근거」 1): US 는 관측가가 본전을 넘는 바로 그 주기에 하한 = 본전이 커밋돼 틈이 거의 0(탐침 0.002%)이고, 한 틱 되돌림에 본전 매도가 된다.
KR 은 무장(+1.2%) 때 본전(≈ +0.50%)과의 틈이 약 0.7% 다. 사용자 결정 「1」: US 도 같은 여유를 둔다.

## What Changes

1. 추적 하한 · 눌림 기록의 KR 한정 두 자리(`raiseTrailingFloor` B2 a218_trailing_floor.go:73, `givebackMarksFor` B1 a218_giveback.go:36)를 KR · US 로 넓힌다.
2. US 무장 조건 = watermark ≥ 진입가 × 1.012 **그리고** watermark ≥ 비용 포함 본전 × 1.007(약 +2.84%). KR 무장 조건은 바꾸지 않는다(바이트 동일).
   무장 뒤 하한 식(max(본전, watermark × 0.98)) · 적용 조건(> 보호선, < 관측가) · 발의 없는 주기에만 커밋 · 복구 충돌 · 재판정 생략은 a218 그대로다.
3. 눌림 기록의 무장도 같은 조건을 쓴다.
4. 토글은 a218 의 `engine.exit_trailing_floor` 하나 그대로(운영에서 이미 켜짐 — 배포하면 US 에 바로 적용).

## 이 change 가 하지 않는 것

- US 비용 모형 실측 · 수정(과대추정이면 본전 · 하한이 높아지는 보수 방향).
- 정규장 밖 US 세션 거르기(기존 US 손절도 세션 게이트 없음 — 확인함, evidence Q3).
- 튄 고가 · 배당락 보정(사용자 2026-12-03 폐기).
- 시장별 토글 · 숫자 설정화.

## Capabilities

### Modified Capabilities
- `exit-policy`: 추적 하한 · 눌림 기록 요구의 시장 범위(KR → KR · US)와 US 무장 조건.

## Impact

- High-risk: 손절 경로(`internal/app/engine/a218_trailing_floor.go` · `a218_giveback.go`). 스키마 · 설정 · 저널 변경 없음 → 롤백은 이미지만(a218 핀, schema 38).
- 운영: 토글이 켜져 있어 배포 즉시 열린 US 포지션(현재 LADDER 1)에 적용된다.
