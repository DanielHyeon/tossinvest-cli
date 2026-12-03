# a217 — 직접 산 종목의 열린 포지션에 익절 정책을 진행 상태째 다시 적용한다

## Why

사용자 결정(2026-12-02 「권장대로」 순서 (2), 2026-12-03 「B 권장대로」): 종목별로 고른 익절 정책이 **이미 열린** 포지션에 실제로 적용돼야 한다.

증거(`analysis/evidence.md`, base `dace86eac`)가 보인 현재 상태:

1. 종목별 관리의 OVERRIDE 는 `position_policy_lifecycles.desired_policy_id` 만 쓴다. 엔진은 개시 때 고정한 `exit_states.policy_id` 만 읽는다(evidence Q1·Q2).
2. desired 가 엔진에 닿는 유일한 길은 RELEASE → READOPT 다(외부 편입만). 이 길은 (a) RELEASED 동안 손절 판정이 없고(Q3, 추정 — 경로 열거), (b) high-water·도달 rung·부분익절 비율을 버리고 현재가로 다시 시작하며, (c) 보호선을 이전보다 낮출 수 있다(시험 `TestPositionPolicyReadoptResetsExitStateAtFreshT0` 가 하향을 고정).
3. 엔진 진입 포지션의 OVERRIDE 는 영원히 효과가 없는데 콘솔은 버튼을 그린다(`handlePositionManagement` B21). 빈 effective 는 「공통 정책 상속」으로 잘못 표시된다(Q7).

## What Changes

1. **새 명령 `REAPPLY`**(외부 편입 · MANAGED · 미체결 exit 없음 · LADDER 인 포지션만): 한 트랜잭션에서 exit state 의 정책 identity 를 등록 공통 정책 3 개(BALANCED · RUNNER · HYBRID_50) 또는 편입 보호선 사본(익절 없음) 중 하나로 바꾸고, 진입가 · 초기 손절 · high-water · 부분익절 비율 · lifecycle generation 은 **유지**한다. 해제 단계가 없으므로 보호 공백이 없다.
2. **보호선**: 기본은 `max(현재 보호선, 새 정책으로 계산한 보호선)`. 새 값이 더 낮으면 preview 가 두 값을 보이고, 운영자가 같은 화면의 위험 확인(기존 체크박스 · 3 초 방식, 타이핑 없음)을 하면 그때만 낮춘다.
3. **도달 rung**: 새 정책 표에서 high-water 가 이미 지난 rung 은 도달한 것으로 둔다 — 그 rung 의 부분익절은 소급해 내지 않는다. 이후 rung 은 현재 잔량 기준으로 동작한다.
4. **감사**: 동반 표 `position_policy_reapply_events` 에 REAPPLY 행(before/after 에 정책 · 보호선 · rung · high-water · 부분익절 비율 · 하향 승인 여부), exit 이벤트 `REAPPLIED`(자유 열만). 스키마 v37(표 추가만, 기존 표 무편집 — design M7).
5. **반영 시점**: 커밋 다음 관측 주기. 엔진 재기동 불필요, 장중 허용.
6. **콘솔**: 재적용 가능한 외부 편입 MANAGED 행(LADDER · 격리 없음)은 정책별 「지금 이 정책으로 바꾸기」(REAPPLY)를 보인다. 엔진 진입 행은 정책 버튼을 그리지 않고 「개시 때 정한 정책으로 끝까지 관리됨」을 보인다. OVERRIDE · INHERIT 버튼은 더 그리지 않는다(명령 · journal 경로는 남김). 빈 effective 는 「저장된 정책 없음」.

## 이 change 가 하지 않는 것

- 엔진 진입 포지션의 정책 변경(전략 보호 스냅숏 일치 검사 `strategyProtectionMatchesExit` 와 충돌 — 사용자 결정 B1).
- RATCHET 포지션(정책 ID 빈 legacy 편입)의 재적용 — R 기준 상태를 % 기준 rung 으로 옮기는 대응 표가 없다. 거부하고 기존 해제 · 재편입을 안내.
- 「비상 손절만」 정책(3 단계 장기 보유 change 몫). (편입 보호선 사본은 design §9 로 선택지에 들어감.)
- 미체결 청산이 있을 때 예약 적용(거부만 — 사용자 결정 B6).
- RELEASE · READOPT 동작 변경, 공통 정책 · config 변경, LIVE 토글.

## Capabilities

### New Capabilities
(없음)

### Modified Capabilities
- `position-exit-policy-management`: REAPPLY 요구 추가.
- `operator-console`: 종목별 관리 화면의 버튼 노출과 effective 표시 문구.

## Impact

- High-risk: 손절 · 익절 · 원장 경로(`internal/journal` exit state · position policy, `internal/app/engine/position_policy_command.go`, `internal/positionpolicy`, `internal/console` 종목별 관리 화면).
- 스키마 v36 → v37. 배포 뒤 롤백 이미지(schema 36)는 저널 백업 복원 없이 못 쓴다.
- 영향 시험: evidence Q9 표 전부 + a166 `TestA166ReadoptSharesEnginePriceHint`(prepare 편집 시), a207 · a166 exit 이벤트 목록 census, `trade_outcome_refusal` 의 generation 규칙.
