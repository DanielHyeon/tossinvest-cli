# a218 design — KR 추적 하한 overlay

근거 표기: `evidence.md` = 1차, `evidence2.md` = 2차, `evidence3.md` = 3차. Bn 은 3차가 `1ec901053` 에서 다시 뽑은 `analysis/ast-evidence/` 번호다.
AST 없이 손으로 읽은 주장은 「추정」 으로 적었고, 1.3 에서 AST · 시험으로 바꾼다.

## 사용자 결정(2026-12-03)

| # | 결정 |
|---|---|
| 1 | 엔진 overlay 하한, 모든 포지션 · 정책(a150 과 같은 계열의 자리) |
| 2 | 첫 상승 = 비용 포함 본전(`breakEven`) |
| 3 | KR: 트리거 T = watermark 수익률 +1.2% 이상, 추적 폭 W = 2.0%. US 는 끔 |
| 4 | 토글 거짓 = 바이트 동일, 기동 때 고정 |
| 5 | 새로 올린 부분만 한 주기 늦을 수 있음, 기존 손절 지연 0 을 시험으로 증명 |
| ① | RATCHET 은 overlay 가 복구 검사와 충돌하는 구간(다음 라인이 Partial)에서만 생략 |
| ② | 하한은 이번 관측가보다 낮을 때만 올림(켤 때 일괄 매도 없음) |
| ③ | a150 기존 지연 수리 — 저장 손절선이 이미 깨졌으면 보류 없이 무장 |
| ④ | 눌림 기록은 토글 ON 일 때만, v38 동반 표, 판정 tx 밖 |

## D1 overlay 자리와 식

- 자리: `ExitObserver.judge`, `breakEven` 계산(B6 L1042) 바로 뒤 · kind switch(B7 L1047) 앞. 본전 계산이 실패하면 이미 반환하므로 overlay 는 본전이
  있을 때만 돈다(evidence3 §6). a150 overlay(workingSet B31 L740-743)는 가격을 읽기 전이라 그 자리에는 못 둔다 — 관측가가 필요하다(결정 ②).
- 대상: 토글 참 ∧ `clock.ParseMarket(m.position.Market) == KR` ∧ LADDER 또는 RATCHET(정책 · 출처 무관 — 편입 · 엔진 진입 · 편입 사본 · REAPPLY 행 모두).
- 계산(모두 `riskcalc` decimal, float 금지):
  - `watermark = max(m.state.HighWater, quote.Price)`
  - `armed = watermark ≥ m.state.EntryPrice × (1 + 0.012)` — 경계 포함
  - `floor = max(breakEven, watermark × (1 − 0.020))`
- 적용 조건: `armed ∧ floor > m.state.Baseline ∧ floor < quote.Price`. `m.state.Baseline` 은 a150 이 이미 올렸으면 그 값이다(둘 중 큰 쪽이 남음).
- 적용: `m.floorExpectedState == nil` 이면 올리기 **전** 행을 복사해 `floorExpectedState` 로 둔다(a150 이 이미 세웠으면 그대로 — 저장 행 그대로이므로).
  그다음 `m.state.Baseline = floor`. 정책 identity · 진입가 · 초기 손절 · 고점 · rung · 익절 비율 · generation 은 건드리지 않는다.
- 결정 ② 가 결정 5 의 「기존 손절 지연 0」 을 a218 쪽에서 보장한다: 저장 보호선이 이미 깨졌으면(`quote < baseline`) `floor > baseline > quote` 라 적용 조건이
  거짓 → overlay 없음 → 그 경로는 OFF 와 같다. a218 overlay 는 스스로 그 주기의 돌파를 만들 수 없다(evidence3 §4).
- 상수는 새 파일 `internal/app/engine/a218_trailing_floor.go` 에 근거 주석과 함께 둔다(설정화 안 함 — 2026-12-02 「손절 % 설정화 보류」 와 같은 이유).
  비용 모형상 floor 가 본전보다 높아지는 것은 watermark ≈ +2.55% 부터다(KR DefaultModel 본전 ≈ +0.50%). 그 아래는 본전이 하한이다.
- 반올림 없음: baseline 은 돌파 비교(`observed < baseline`, 엄격)에만 쓰이고 주문가가 아니다(추정 — 1.3 (가) 에서 baseline 이 호가 단위 가격으로 쓰이는 곳이
  없는지 `rg` · AST 로 확인; 있으면 보고하고 멈춤).

## D2 커밋 경로(새 저장 경로 없음)

- overlay 가 올리면 저장 line 의 보호선과 달라져 `requiresFullJudgement` L1204 둘째 항이 참 → 전체 판정 `record` → `recordExitJudgementTx`(evidence3 §2).
  하한이 다시 오르지 않는 주기는 overlay 조건이 거짓이라 refresh 경로 그대로다.
- `floorExpectedState` 가 있으면 저널 울타리(B12-B17 L448-464)가 그 주기에 읽은 행과 비교하고, 복구 선택 실패는 격리가 아니라
  `ErrExitObservationConflict`(B38 L550)가 된다. overlay 는 반드시 `floorExpectedState` 와 함께 간다(evidence2 E2 — 없으면 같은 실패가 격리가 된다).
- 평가기는 `ComputeProtectedStop` 의 `max(previous, …)` 로 overlay 값을 previous 로 받으므로 단조 규칙(exit-policy spec 기준선 단조)과 맞다.
- `checkLadderPolicyStillFits`(exitloop.go:1286-1312)의 표 교체 방어는 **저장 보호선**과 비교해야 한다. overlay 값과 비교하면 방어가 가려진다(evidence2 E4).
  1.3 (나) 에서 그 함수가 어느 값을 받는지 AST 로 확인하고, overlay 값을 받으면 저장 값(`floorExpectedState.Baseline`, 없으면 `m.state.Baseline`)을 넘긴다.
  a150 에도 같은 문제가 있으면 같은 수리를 적용한다(보고 후).

## D3 복구 선택과 충돌하면 overlay 생략(결정 ①)

- 3차 실측: RATCHET BREAKEVEN 단계 · 부분익절 전 · 0.8R ≤ r < 1.0R 에서 overlay 하면 `SelectRecoverySnapshot` B8(recovery.go:162)이 거부한다.
  다음 라인 Partial 의 `NextProtection = decision.Baseline`(snapshot.go:389)이기 때문이다(evidence3 §3).
- 구현: 술어를 옮겨 적지 않고 **행동으로** 판정한다(evidence3 §3 (c)). overlay 를 넣고 평가한 스냅숏을 같은 저장 line 과 함께 `exitpolicy.SelectRecoverySnapshot`
  에 미리 넣어 오류면, overlay 를 되돌리고(`m.state.Baseline` · `floorExpectedState` 를 overlay 전 값으로) 다시 평가한다. 정책 kind 와 무관하게 한 경로(LADDER 는
  `nextLadderLine` 이 baseline 을 받지 않아 거부가 안 나므로 결과는 같다).
- 이 판정은 ① 보다 조금 넓다: OFF 에서도 B8 이 나는 RATCHET 1.0R 통과 주기(N2)도 overlay 를 생략한다. 그 주기의 결과는 OFF 와 같다(격리) — overlay 가 B8 을
  **만들지도 감추지도** 않는다는 ① 의 의도와 같다. 영구 충돌 고리(evidence3 N2 마지막 단락)를 막는다.
- 1.3 (다) 에서 엔진이 가진 저장 line(`m.state.Snapshot`)이 tx 가 다시 읽는 행과 같은 입력인지 AST 로 확인한다(울타리가 같은 행을 보장하는지).

## D4 floor 보류 범위(결정 ③ · N1) — 토글과 무관

- 지금: `record` B5 L1387 `orderable && floorExpectedState != nil` 이면 어떤 발의든 보류. (a) 저장 손절선이 이미 깨진 손절도 한 주기 늦고,
  (b) 보류 주기에 LADDER rung 승격이 겹치면 승격 상태만 커밋되고 그 rung 익절은 다시 안 나온다(EvaluateLadder B22 L420 · B27 L453, evidence3 N1).
- 바꿈: 보류는 `orderable ∧ floorExpectedState != nil ∧ isProtective(proposal) ∧ snapshot.ObservedPrice ≥ floorExpectedState.Baseline` 일 때만.
  즉 「새로 올린 하한 때문에만 생긴 돌파」 만 한 주기 미룬다(결정 5 가 허용한 지연). 그 밖에는 기존 B6/B7 이하 경로로 그대로 간다.
- 돌파는 익절보다 먼저 판정되므로(EvaluateRatchet 4단계 · EvaluateLadder B25 L439) `관측가 < 저장 보호선` 인 주기의 발의는 언제나 보호 발의다.
- 저널은 울타리 tx 에서도 발의 무장을 막지 않는다(B49 L623 · B58 L655, evidence3 §4) — 엔진 조건만 바꾼다.
- 바뀌는 순서: 보류가 풀린 경우 정리 갈래(B6/B7, 실제 취소 전송)가 floor 커밋 tx 보다 먼저 탄다. 울타리 · 선택 충돌로 커밋이 안 되면 취소는 나갔고 무장은 다음
  주기다. OFF(a150 floor 없음)도 정리 → 기록 순서라 OFF 보다 나빠지지 않는다(추정 — 시험 3.1-9 로 고정).
- 이 수리는 a150 floor 가 있는 주기(엔진 진입 포지션의 admitted stop 상향)의 동작을 바꾼다 → 결정 4 「토글 거짓 = 바이트 동일」 의 예외다.
  손절을 빠르게 · 익절을 안 잃게 하는 쪽만이고, 사용자 결정 ③ 이 이 수리를 a218 에 넣기로 했다. 범위는 B5 한 줄의 조건이다(사람 확인 대상 — 완료 보고에 명시).

## D5 눌림 기록(결정 ④)

- 표 `exit_giveback_marks`(스키마 v38, 추가만): `position_id`, `instance_seq`, `threshold_bp`(50 · 100 · 150 · 200 CHECK), `high_water`, `observed_price`,
  `observed_at`, PK(`position_id`, `instance_seq`, `threshold_bp`). `INSERT OR IGNORE`. 기존 표 · 색인 무편집. 롤백은 백업 복원(a217 v37 과 같은 규칙).
- 계산: 토글 참 ∧ KR ∧ armed(D1 과 같은 식)인 포지션에서 `giveback = (watermark − quote) / watermark`. 넘은 임계마다 한 행. 「처음 지남」 은 PK 가 보장하고,
  같은 주기 반복 쓰기를 줄이려 엔진 메모리에 기록한 (포지션, generation, 임계) 집합을 둔다(재기동하면 비고 `OR IGNORE` 가 중복을 막음).
- 자리: `ObserveOnce` 의 포지션 순회 · 판정이 모두 끝난 뒤 한 번(evidence3 §6 — `reportSourceAge` 와 같은 자리 · 같은 관례). 판정이 쓰는 관측가를 순회 중
  메모리에 모으고 끝에서 한 tx 로 쓴다. 판정 tx · refresh tx 에 태우지 않는다(실패가 판정 롤백이 됨), 순회 안에서 쓰지 않는다(뒤 포지션 판정 지연).
- 실패 · 패닉: 함수 안에서 recover · 로그 한 줄(가격 · 수량 없음), 판정 · 무장에 영향 0. 다음 주기에 같은 임계를 다시 시도.
- 결정 ④ 와 정보: W = 2.0% 로 팔리기 전 0.5 · 1.0 · 1.5% 첫 통과는 관측된다 — 나중에 W 를 좁힐지 판단할 근거. 넓힐지는 판단할 수 없다(팔린 뒤 경로가 없음).

## D6 토글 · 설정 · audit

- `engine.exit_trailing_floor`(bool, `omitempty`, 기본 거짓). `Engine.ExitTrailingFloor` + raw 포인터 병합 — `exit_source_age_report`(a163) · `cancel_external_opposite_buy`
  (a197)와 같은 모양(engine.go:61-68 · 290-292 · 370-375). `engine.exit_policy` 블록 밖이라 `SaveEngineExitPolicy` 의 값 범위 교체가 건드리지 않는다(evidence3 §6).
- 기동 때 고정: `exitwiring.go` 에서 로드된 설정으로 옵션을 덮는다(L357-360 과 같은 규칙). 주기마다 다시 읽지 않는다.
- audit: `recordGateSettings` 목록 끝에 한 행(이름 · 값). a163 · a208 의 「목록 끝 위치」 시험과 a166 shapes 는 기대값을 갱신한다(evidence2 E8).
- 콘솔 화면 변경 없음(설정 파일로만 켬, a208 선례). 콘솔 설정 저장이 이 키를 이월하는지 시험으로 고정.

## D7 OFF 와의 관계

토글 거짓이면: D1 overlay 함수는 첫 줄에서 반환, D3 사전 검사 없음, D5 기록 함수 호출 없음. 판정 · 발의 · 기존 표 행은 현재와 같다.
예외는 D4(토글 무관 수리)와 스키마 v38 의 빈 새 표뿐이다.

## D8 결과로 바뀌는 것(사용자 알림 대상)

- HYBRID_50 러너(최종 rung +6.5% 뒤 6.5% 추적)는 실질적으로 2.0% 추적이 된다. 다만 rung 잠금(+3.8%)이 더 높은 구간이 있어 실제 차이는 고점이 약 +11% 를
  넘은 뒤부터다(evidence2 E4).
- 편입 보호선 사본 · REAPPLY 포지션도 대상이다. a217 REAPPLY 의 「보호선 max(현재, 새 값)」 는 overlay 로 커밋된 보호선을 유지한다(추정 — 시험 3.1-13).
- 엔진 진입 포지션: identity 를 안 바꾸므로 `strategyProtectionMatchesExit` 를 통과한다(baseline 미비교, evidence Q2-1) — 시험 3.1-12 로 고정.
- 토글을 켤 때 이미 고점 대비 2% 넘게 빠진 열린 포지션은 결정 ② 로 하한이 걸리지 않는다. 가격이 하한 위로 돌아오면 그때부터 걸린다.

## 시험(RED 먼저, 새 시험 파일 우선)

1. 토글 거짓: 대표 시나리오(LADDER · RATCHET · 편입 · 엔진 진입 · 돌파 · 익절)의 기록 판정이 현재 HEAD 와 같음 + overlay · 기록 함수 미호출(구조 단언).
2. KR LADDER: watermark +1.19% → overlay 없음, +1.20% 정확히 → 보호선 = 본전(경계 포함).
3. watermark +3.0%, 관측가 +2.9% → 보호선 = watermark × 0.98(본전보다 높음).
4. 하한 ≥ 관측가 → overlay 없음(결정 ②) — 켜는 첫 주기 낡은 고점 경우 포함.
5. 저장 보호선 아래 관측(토글 참) → overlay 없음 · 같은 주기 무장(지연 0).
6. a150 floor 상향 + 저장 보호선 아래 관측 → 같은 주기 무장(D4, 지금은 실패 — RED).
7. a150 floor 상향 + LADDER rung 승격 → 같은 주기 익절 무장 1 건(N1, RED).
8. a218 overlay 상향 + LADDER rung 승격 → 같은 주기 익절 무장 1 건.
9. a150 floor 상향 + 새 floor 때문에만 생긴 돌파 → 한 주기 보류, 다음 주기 무장(결정 5 허용 지연의 상한 고정).
10. RATCHET BREAKEVEN · taken 0 · r 0.9 → overlay 생략, 커밋 성공, 고점 저장(충돌 고리 없음).
11. RATCHET HALF_RISK r 0.6 · PARTIAL_LOCK r 1.5 → overlay 적용, 커밋 성공.
12. 엔진 진입 strategy protection 포지션 → overlay 적용, protection 일치 latch 없음.
13. a217 REAPPLY 뒤 · 전 overlay 보호선 유지(max 규칙).
14. 단조 property: 임의 관측열에서 보호선 비감소, overlay 보호선 ≤ 그 주기 관측가.
15. `checkLadderPolicyStillFits` 가 저장 보호선으로 판정(D2).
16. US 포지션 → overlay · 기록 없음. 본전 계산 실패 → OFF 와 같은 거절.
17. 눌림 기록: 임계별 첫 통과 1 행, 반복 주기 쓰기 없음(메모리 집합), 토글 거짓이면 0 행, 저널 쓰기 오류 · 패닉 주입 → 판정 결과 불변 · 로그 1 줄.
18. 설정: 기본 거짓, 파일 로드, 콘솔 공통 정책 저장 뒤 키 보존, 기동 audit 행.
19. 스키마 v37 → v38 마이그레이션, schema_test 표 목록.
20. 울타리: overlay 주기에 행이 바뀌면 `ErrExitObservationConflict` · 아무것도 안 씀(기존 동작 유지).

## 변이 원장(최소)

경계 `≥` → `>`(트리거) · `floor < quote` 조건 제거 · `floor > baseline` 제거 · floorExpectedState 를 안 세움 · KR 조건 제거 · W 를 본전만으로 · 본전 대신 진입가 ·
D3 사전 검사 제거 · D3 생략 시 되돌리기 누락 · D4 가격 조건 제거 · D4 `isProtective` 제거 · D4 를 원래대로 · 토글 무시(항상 참) · 기동 고정 대신 주기 재읽기 ·
기록을 판정 tx 안으로 · 기록 실패를 반환 · 메모리 집합 제거 · PK 의 instance_seq 제거 · `checkLadderPolicyStillFits` 에 overlay 값 · audit 행 제거.
닿음 확인 · 무변이 대조군 GREEN 뒤.
