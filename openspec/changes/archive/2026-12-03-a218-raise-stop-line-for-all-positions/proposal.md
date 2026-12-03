# a218 — 고점을 따라 올라가는 손절 하한을 KR 의 모든 열린 포지션에 둔다

## Why

사용자 지시(2026-12-03 「네 진행하세요 다른 모든 것들도 손절선을 올리도록」, 「지금 내가 올랐다가 손해나는 케이스가 많았음」).

증거(`analysis/evidence.md` · `evidence2.md` · `evidence3.md`, 기준 트리 `1ec901053` = main `bad2ba5f5` 와 같은 코드):

1. 닫힌 포지션은 전부 편입 HYBRID_50 LADDER 였고, KR 에서 최대 상승폭이 +3% 미만이었던 거래는 결과가 있는 것이 전부 손실이었다.
   원인은 첫 rung(+1.8%) 전에는 보호선이 오르지 않고, 첫 rung 의 잠금이 비용을 뺀 본전이 아니라 진입가 그대로라는 데 있다(evidence Q1).
2. 정책 표를 고치면 열린 포지션에 닿지 않는다(정책 identity 고정 · digest panic, evidence Q2). 정책과 무관하게 판정 입력의 보호선을
   올리는 엔진 overlay 는 a150(admitted floor)에 선례가 있고 identity 검사 · 복구 검사를 통과한다(evidence Q3 (B), evidence2 E2).
3. a150 overlay 의 보류(`ArmSuppressedFloorReconciliation`, exitloop.go record B5 L1387)는 가격 조건이 없어,
   저장 손절선이 이미 깨진 주기에도 손절 발의를 한 주기 미룬다. 또 그 주기에 LADDER rung 승격이 겹치면 그 rung 의 익절 발의가 영영 나오지 않는다
   (evidence3 §4 · N1). 시험 0.

## What Changes

1. **추적 하한(KR 만, 모든 정책 · 편입 · 엔진 진입)**: 판정 직전, watermark = max(저장 고점, 이번 관측가)의 수익률이 +1.2% 이상이면
   하한 = max(비용 포함 본전, watermark × 0.98). 하한이 저장 보호선보다 높고 **이번 관측가보다 낮을 때만** 판정 입력 보호선을 하한으로 올린다
   (켜는 순간의 일괄 매도 없음 — 사용자 결정 ②). 정책 표 · identity · 진입가 · 초기 손절 · 고점 · 익절 비율은 바꾸지 않는다.
   올린 값은 정상 판정 tx 로 커밋되어 단조 보호선 규칙을 그대로 따른다.
2. **하한은 발의 없는 주기에만 커밋**: 하한을 넣은 평가가 발의(손절 · 익절)를 내거나, 복구 선택(`SelectRecoverySnapshot`)에서 거부되거나
   (RATCHET BREAKEVEN · 부분익절 전 · 0.8R ≤ r < 1.0R — 사용자 결정 ①), 격리 재판정 주기면 그 주기는 하한 없이 판정한다(design D3). 하한이 손절 · 익절 발의를
   늦추거나 지우는 경로가 없다.
3. **a150 이미 깨진 손절 수리(결정 ③)**: admitted floor 가 오르는 주기에 관측가가 이미 저장 보호선 아래면 그 주기는 floor 없이 판정해 같은 주기에 손절을
   무장한다(pending 발의가 있어도). 토글과 무관하게 항상 적용된다(손절을 빠르게 하는 쪽만, design D4).
4. **눌림 기록(토글 ON 일 때만, 결정 ④)**: +1.2% 를 넘은 포지션이 고점 대비 0.5 · 1.0 · 1.5 · 2.0% 눌림을 처음 지날 때 그때의 고점과 함께
   새 동반 표 `exit_giveback_marks` 에 한 번씩 남긴다(스키마 v38, 기존 표 무편집). 판정 tx 밖 · 주기 끝 한 번 · 실패는 로그만.
5. **토글**: `engine.exit_trailing_floor`(bool, 기본 거짓, 기동 때 고정, `engine.exit_policy` 블록 밖 — 콘솔의 공통 정책 저장이 덮지 않음).
   기동 audit 행. 거짓이면 1 · 2 · 4 의 코드 경로를 타지 않아 판정 · 발의 · 저널 바이트가 현재와 같다.

## 이 change 가 하지 않는 것

- US 포지션(비용 모형상 본전 +2.12% 가 트리거보다 높아 켜자마자 손실 매도 — 비용 모형 실측 수리 뒤 별도 결정).
- 정책 표 · 공통 정책 · 편입 기본 손절폭 변경, 손절 % · 트리거 · 폭의 설정화(근거 데이터 쌓인 뒤).
- 보호선을 낮추는 어떤 경로.
- OFF 에도 있는 RATCHET 1.0R 통과 주기 격리(evidence3 N2) — 별도 change 후보(issues).
- ATR · 분봉 입력(브로커 호출 추가 없음).
- 운영 토글 flip · 배포(사람 승인).

## Capabilities

### New Capabilities
(없음)

### Modified Capabilities
- `exit-policy`: 추적 하한 overlay · floor 보류 범위 · 눌림 기록 · 토글.
- `common-exit-policy`: 「활성 포지션은 정책을 스냅샷한다」 에 보수 방향 overlay 예외 명시.
- `risk-management`: 「Admitted protection floor recovery preserves concurrent protection」 — 이미 깨진 저장 손절선 주기는 floor 없이 판정.

## Impact

- High-risk: 손절 · 익절 · 원장 경로(`internal/app/engine/exitloop.go` judge · record · ObserveOnce, `internal/journal` 새 표 · 스키마,
  `internal/config` 새 키, `internal/app/engine/exitwiring.go` · `interlock.go` 기동 audit).
- 스키마 v37 → v38. 배포 뒤 롤백 이미지(v37 이하)는 저널 백업 복원 없이 못 쓴다.
- 토글을 켜는 운영 반영은 엔진 재기동이 필요하다(재기동 동안 손절 없음 — 창 선택은 사람).
- 기준: `base-commit.txt` 를 `bad2ba5f5`(a217 종결 main)로 갱신 — 그 전 a218 커밋은 문서뿐이다.
