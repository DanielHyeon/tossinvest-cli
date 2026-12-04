## RENAMED Requirements

- FROM: `### Requirement: KR 포지션의 보호선은 고점 추적 하한을 따른다`
- TO: `### Requirement: 관리 포지션의 보호선은 고점 추적 하한을 따른다`

## MODIFIED Requirements

### Requirement: 관리 포지션의 보호선은 고점 추적 하한을 따른다
추적 하한 토글이 참이면 엔진은 KR · US 의 모든 관리 포지션(LADDER · RATCHET, 편입 · 엔진 진입 무관)에서 watermark(저장 고점과 이번 관측가 중 큰 값)가 무장 조건을 넘으면 하한 = max(비용 포함 본전, watermark × 0.98) 을 계산하고, 하한이 현재 보호선보다 높고 이번 관측가보다 낮으면 판정 입력 보호선을 하한으로 올려야 한다 (SHALL). 무장 조건은 KR 은 watermark ≥ 진입가 × 1.012, US 는 그에 더해 watermark ≥ 비용 포함 본전 × 1.007 이다 (SHALL). 이 여유는 고점과 본전 사이 거리이며 관측가와 하한 사이 거리를 보장하지 않는다. 정책 identity · 진입가 · 초기 손절 · 고점 · rung · 익절 비율은 바꾸지 않는다 (MUST NOT). 하한은 「Baseline Ratchet」 식의 이전 기준선 자리로 들어가므로 RATCHET 레벨이 BREAKEVEN 미만이어도 기준선이 본전 이상일 수 있다.

#### Scenario: 트리거 경계
- **WHEN** 발의가 없는 주기에 KR 포지션의 watermark 수익률이 정확히 +1.2% 이고 비용 포함 본전이 현재 보호선보다 높고 관측가보다 낮다
- **THEN** 보호선은 비용 포함 본전으로 오른다

#### Scenario: 고점 추적
- **WHEN** 발의가 없는 주기에 KR 포지션의 watermark 가 진입가 +3.0%, 관측가가 +2.9% 다
- **THEN** 보호선은 watermark × 0.98 로 오른다

#### Scenario: US 포지션
- **WHEN** US 포지션의 관측가가 비용 포함 본전보다 높지만 watermark 가 본전 × 1.007 미만이다
- **THEN** 보호선은 하한 때문에 바뀌지 않는다

#### Scenario: US 무장
- **WHEN** 발의가 없는 주기에 US 포지션(DefaultModel 본전 ≈ 진입가 × 1.0212 라 본전 × 1.007 이 진입가 × 1.012 보다 큼)의 watermark 가 정확히 본전 × 1.007 이고 관측가가 본전보다 높으며 본전이 현재 보호선보다 높다
- **THEN** 보호선은 비용 포함 본전으로 오른다

### Requirement: 추적 하한 이후의 눌림을 기록한다
토글이 참이면 엔진은 KR · US 포지션이 추적 하한 무장 조건을 넘은 뒤 고점 대비 0.5 · 1.0 · 1.5 · 2.0% 눌림을 처음 지날 때 포지션 · lifecycle generation · 임계 · 그때 고점 · 관측가 · 시각을 동반 표에 한 번씩 기록해야 한다 (SHALL). 무장 조건은 추적 하한과 같은 판정을 쓴다 (SHALL). 기록은 판정 트랜잭션 밖 주기 끝에 하고, 그 실패 · 패닉은 판정과 발의에 영향을 주어서는 안 된다 (MUST NOT). 토글이 거짓이면 기록하지 않는다 (MUST NOT).

#### Scenario: 첫 통과만
- **WHEN** 포지션이 여러 주기 동안 고점 대비 1.2% 아래에 머문다
- **THEN** 0.5% · 1.0% 임계 행이 각각 하나만 있다

#### Scenario: 기록 실패
- **WHEN** 눌림 기록 쓰기가 실패한다
- **THEN** 그 주기의 판정 · 발의 결과는 실패가 없을 때와 같다

#### Scenario: US 무장 전
- **WHEN** US 포지션의 watermark 가 본전 × 1.007 미만이다
- **THEN** 눌림 기록 행이 없다
