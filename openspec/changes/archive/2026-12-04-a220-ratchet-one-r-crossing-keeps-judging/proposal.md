# a220 — RATCHET 의 같은 단계 안 다음 라인 이동이 포지션을 격리해 손절 판정을 멈추지 않게 한다

## Why

RATCHET 정책 포지션이 같은 ratchet 단계 안에서 다음 라인(다음 목표 · 다음 보호선)만 바뀌면, 복구 선택기
`SelectRecoverySnapshot` 의 B8(「같은 단계면 다음 라인이 같아야 한다」)이 `ErrRecoveryIdentity` 로 거부하고 그 포지션이 **격리**된다.
격리된 포지션은 손절을 포함한 모든 판정이 멈추고 스스로 풀리지 않는다. 토글과 무관한 기존 결함이다(a218 evidence3 N2).

엔진 · 저널 수준에서 실측(`analysis/evidence.md` §3, 토글 OFF):

- **N2**: BREAKEVEN · taken 0 에서 r 이 1.0R 을 넘는 주기(다음 목표 entry+1.0R → entry+1.2R) → 격리 1 · 알림 1 · 그 주기 부분익절 미발의,
  이후 관측가가 본전 보호선 · 초기 손절 아래여도 발의 0 · 주문 0.
- **N2b**: BREAKEVEN 에서 엔진 밖 수동 매도로 taken 0 → 0.2(`ApplyExitFill` 은 모든 SELL 을 셈) → 같은 격리.
- **N2c**: HALF_RISK 에서 수동 매도로 수량 10 → 7 → 수량별 본전 float 끝자리 차이(…995 → …997)로 다음 보호선 문자열이 달라짐 → 같은 격리.

근본 원인(AST 근거): B8 의 불변식은 래더에서만 참이다(`nextLadderLine` 입력 = 진입가 · rung · 정책). 래칫의 `nextRatchetLine` 은
같은 단계 안에서도 r(B7) · taken(B6) · 본전(B9) · 보호선(L389)에 따라 다음 라인이 움직인다. 순수 함수 전수 22,326 쌍 중 거부 1,048 쌍이
전부 래칫 HALF_RISK · BREAKEVEN 의 같은 단계 쌍이고, 래더 · 나머지 단계 · 단계가 바뀌는 쌍은 거부 0 이다.

운영 노출은 지금 0 이다(2026-12-04 Manager 읽기 전용 측정: 운영 저널의 RATCHET exit_states 0 건, 열린 포지션 전부 LADDER).
그러나 RATCHET 은 공통 정책이 비었을 때의 기본이라, 노출되면 그 포지션의 손절이 조용히 사라진다(안전 불변식 4).

사용자 결정(2026-12-04): 「a220도 a219 끝나면 이어서 진행해」 · 수리 후보 D2(권장)에 「네」.

## What Changes

- `compareRecoveryStage`: 두 후보가 모두 rung 미활성이고 ratchet level 이 같으면 **다음 목표(NextTarget)를 같은 단계 안의 하위 단계**로 비교한다
  (빈 값 = 마지막 라인 뒤 = 가장 앞). 단계 앞섬은 기존 protection · high-water 단조 선택(SelectRecoverySnapshot 의 마지막 두 갈래)에 그대로 들어간다.
- `SelectRecoverySnapshot` B8: 같은 단계 · 같은 다음 목표에서 다음 보호선만 다른 쌍은, **저장 후보의 ratchet level 이 HALF_RISK 일 때만**
  거부하지 않고 protection · high-water 단조 선택으로 넘긴다. 그 밖(BREAKEVEN 등 · 래더)의 같은 목표 · 다른 다음 보호선은 지금처럼 거부한다.
- `RecoverySelectorRevision` 2 → 3: 선택기가 받아들이는 쌍이 바뀌었으므로, 이미 이 결함으로 격리된 행이 한 번 재판정된다(기존 요구사항 「격리는 그것을 내린 판정자가 바뀌면 한 번 다시 판정된다」).
- 결함 규칙을 고정한 기존 시험 `TestRecoveryRefusesCrossedAxesAndPolicyDrift` 의 sameStage 단언(래칫 BREAKEVEN · 앞선 다음 목표 999 거부)을 새 규칙으로 재정의한다.

## Impact

- 코드: `internal/exitpolicy/recovery.go`(compareRecoveryStage · SelectRecoverySnapshot B8 조건 · 개정 상수) 만. 평가기 · 엔진 · 저널 · 스키마 · config 변경 없음.
- 토글 OFF 동작이 바뀐다 — 결함 수리이고 토글로 가려지지 않는 경로다(안전 불변식 3 은 토글이 켜는 기능에 대한 것). 바뀐 동작은 「격리 → 판정 계속(그 주기 부분익절 · 이후 손절 발의)」 로 보호를 되살리는 방향이다.
- a218 · a219 토글 ON 동작은 바뀌지 않는다: BREAKEVEN 의 같은 목표 · 다른 보호선 거부(a218 D3 (b) 가 기대는 거부)는 유지된다(증거 §7, 사본 실측).
- 롤백: a219 이미지(schema 38 같음, 백업 복원 불필요). 롤백 이미지(개정 2)는 개정 3 격리 행을 재판정하지 않는다. 개정 3 이 쓴 해당 주기 exit_events 는 옛 이미지 콘솔 이력에서 `invalid_event_evidence` 로 보일 수 있다(추정, 판정 경로 무관, 현재 노출 0).

## Non-goals

- 본전 매도가를 결정적 십진 반올림으로 바꾸는 근본 수리(모든 포지션의 snapshot digest 를 바꿈) — 별도 후보.
- BREAKEVEN 의 같은 목표 · 다른 보호선 쌍(증거 전수 120 쌍) — 이번에 풀지 않는다(D 후보는 a218 결정 ① 재결정이 필요해 기각). **실재 경로가 있다**(r1 P2-3): RATCHET BE · taken 0 · 0.8R ≤ r < 1.0R 에서 추가 매수(엔진 자신도 함 — open_positions.go scale-in)로 본전 끝자리가 오르면 보호선 · 다음 보호선이 바뀌어 지금처럼 격리 + 경보. a220 이 악화시키지 않으며 현재 동작을 시험 11b 로 고정하고 issues 에 등록한다. 근본 수리 후보는 본전 십진 반올림(아래).
- 부분익절 대기 중 돌파 주기의 한 주기 손절 지연(증거 C6, 현재 코드에도 있음, 원인 미조사) — issues 로만.
- 래더 정책 · 평가기(`nextRatchetLine`) · 엔진 a218 술어 변경.
