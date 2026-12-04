## ADDED Requirements

### Requirement: 같은 ratchet 단계 안의 다음 라인 이동은 격리 사유가 아니다

시스템은 identity가 일치하고 둘 다 rung 미활성인 두 RATCHET 복구 후보를 같은 ratchet level(HALF_RISK 이상)이라는 이유만으로 다음 목표가 다르다고 거부해서는 안 된다(SHALL NOT).
다음 목표가 앞선 후보는 같은 단계 안에서 앞선 것으로 비교하고 protection · high-water와 함께 기존 단조 선택을 따라야 한다(SHALL).
저장 후보가 HALF_RISK이고 다음 목표가 같으며 다음 보호선(비용 포함 본전)만 다르면 그 차이를 거부 사유로 삼지 않아야 한다(SHALL).
이 동작은 추적 하한 토글과 무관하다.

#### Scenario: 1.0R 을 넘는 BREAKEVEN 포지션
- **WHEN** RATCHET 포지션이 BREAKEVEN 단계 · 부분 청산 0 에서 r 이 1.0R 을 넘어 다음 목표가 entry+1.0R 에서 entry+1.2R 로 바뀐다
- **THEN** 포지션은 격리되지 않고 재계산 후보가 선택되며, 그 주기 부분익절이 발의되고 이후 관측에서 손절을 포함해 계속 판정된다

#### Scenario: 엔진 밖 수동 매도
- **WHEN** BREAKEVEN 포지션의 일부가 엔진 밖에서 매도되어 부분 청산 비율이 오르고 다음 목표가 바뀐다
- **THEN** 포지션은 격리되지 않고 이후 관측가가 보호선 아래로 오면 손절이 발의된다

#### Scenario: HALF_RISK 의 본전 끝자리 변화
- **WHEN** HALF_RISK 포지션의 수량이 바뀌어 다음 보호선(비용 포함 본전) 문자열만 달라지고 다음 목표 · protection · high-water 는 같다
- **THEN** 포지션은 격리되지 않고 재계산 후보가 선택된다

### Requirement: 같은 단계 완화는 격리 기준과 위조 탐지를 약화하지 않는다

같은 단계 · 같은 다음 목표 · 다른 다음 보호선은 HALF_RISK 밖(BREAKEVEN 이상 · ladder)에서 기존대로 거부해야 한다(SHALL).
protection이나 high-water가 저장 후보보다 낮은 후보, 다음 목표가 뒤로 갔는데 다른 축이 앞선 후보(엇갈림), identity 불일치, 해석할 수 없는 단계는 기존대로 고르지 않거나 격리해야 한다(SHALL).
판정 트랜잭션에서 평가기 출력과 다른 저장 line은 선택 전에 거부되어야 한다(MUST).

#### Scenario: BREAKEVEN 의 같은 목표 · 다른 보호선
- **WHEN** BREAKEVEN 포지션의 두 후보가 다음 목표는 같고 다음 보호선만 다르다
- **THEN** 기존대로 정체성 불일치로 거부한다

#### Scenario: 뒤로 간 다음 목표
- **WHEN** 재계산 후보의 다음 목표가 저장 후보보다 뒤인데 high-water 는 높다
- **THEN** 하나의 후보를 고르지 않고 해당 포지션을 격리한다

#### Scenario: 다음 목표만 뒤로 간 재계산
- **WHEN** 같은 ratchet 단계에서 재계산 후보의 다음 목표만 저장 후보보다 뒤이고 protection · high-water 는 같다
- **THEN** 저장 후보를 유지하고 기준선을 낮추지 않는다

#### Scenario: ladder 의 같은 단계 · 다른 다음 라인
- **WHEN** 두 ladder 후보가 모두 rung 미활성이고 다음 목표나 다음 보호선이 다르다
- **THEN** 기존대로 정체성 불일치로 거부한다

#### Scenario: 평가기와 다른 저장 line
- **WHEN** 판정 트랜잭션에서 저장 line 이 정확한 평가 입력의 재계산 결과와 다르다(예: 다음 목표만 앞당긴 line)
- **THEN** 선택 전에 거부되어 그 line 은 채택되지 않는다

## MODIFIED Requirements

### Requirement: 같은 정책 안의 rung 전진은 격리 사유가 아니다

시스템은 policy identity·position·generation·entry·initial stop이 모두 일치하는 두 복구 후보에 대해, 한쪽만 rung을 활성화했다는 이유로 그 쌍을 비교 불가로 판정해서는 안 된다(SHALL NOT).
rung 미활성은 ladder 단계의 **최하위**이며, rung 미활성에서 rung n으로의 이동은 정상적인 전진으로 비교해야 한다(SHALL). ladder 정책은 rung으로, ratchet 정책은 ratchet level로 단계를 판정하며, 두 후보가 모두 rung 미활성이면 ratchet level 순위로 먼저 비교하고, 순위가 같고 그 level 이 NONE 이 아니면(RATCHET HALF_RISK 이상 — ladder 는 늘 NONE) 다음 목표(next target)를 같은 단계 안의 하위 단계로 비교해야 한다(SHALL) — 빈 다음 목표는 마지막 라인 뒤라 값이 있는 다음 목표보다 앞이다.

이 요구사항은 격리 자체를 약화해서는 안 된다(SHALL NOT). policy identity가 다르거나, 해석할 수 없는 ratchet level이거나, protection·high-water·단계가 서로 다른 방향으로 움직여 하나의 검증된 후보를 고를 수 없으면 기존대로 해당 포지션을 격리해야 한다(SHALL). 재계산 후보가 저장 후보보다 뒤쳐진 단계이면 저장 후보를 유지해야 하며 기준선을 낮춰서는 안 된다(MUST NOT).

#### Scenario: 첫 rung 활성화
- **WHEN** 저장된 canonical snapshot이 rung 미활성이고 같은 정책의 재계산 후보가 rung 0을 활성화하며 protection과 high-water도 함께 올랐다
- **THEN** 재계산 후보가 통째로 선택되고 포지션은 격리되지 않으며 판정이 계속된다

#### Scenario: rung을 잃은 재계산
- **WHEN** 저장된 후보가 rung n을 보유하고 재계산 후보가 rung 미활성으로 돌아갔다
- **THEN** 저장된 후보가 유지되고 기준선이 낮아지지 않는다

#### Scenario: 여전히 엇갈리는 축
- **WHEN** 재계산 후보의 rung은 더 높은데 protection은 저장 후보보다 낮다
- **THEN** 하나의 후보를 고르지 않고 해당 포지션을 격리한다

#### Scenario: 정책이 다른 두 후보
- **WHEN** 두 후보의 policy identity·entry·initial stop 중 하나라도 다르다
- **THEN** rung 상태와 무관하게 정체성 불일치로 거부한다

#### Scenario: 해석할 수 없는 ratchet level
- **WHEN** 두 후보가 모두 rung 미활성이고 한쪽의 ratchet level이 알려진 순위에 없다
- **THEN** 기존대로 정체성 불일치로 거부한다

#### Scenario: 판정이 멈추지 않는다
- **WHEN** 관리 중인 ladder 포지션이 첫 익절선을 넘는다
- **THEN** 그 포지션은 이후 관측 주기에서도 계속 판정 대상이며 손절 평가가 유지된다
