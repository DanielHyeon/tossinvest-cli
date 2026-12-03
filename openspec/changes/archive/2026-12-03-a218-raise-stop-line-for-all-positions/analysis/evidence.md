# a218 evidence — 고점 추적 손절선(모든 포지션 · 열린 포지션 포함)

증거 수집만. proposal · design · spec 은 Manager 가 쓴다. 기준 HEAD `58d972c38`(= base-commit.txt, origin/main).
분기 주장은 `ast-evidence/*.ast.json` 과 그 열거를 소스 줄과 나란히 적은 `ast-evidence/branch-lines.txt` 의 Bn 을 인용한다
(추출 명령 `ast-evidence/commands.txt`, 생성기 `ast-evidence/branch_lines.py` — a217 의 같은 스크립트 사본).
CodeGraph 는 쓰지 않았다(호출자는 `rg` 전수 + AST). 운영 저널 집계 **숫자 결과는 커밋하지 않는다** — 방법만 `mfe_giveback_buckets.py`.

## Q1 보호선이 오르는 방식(정책별)과 단일 합성 지점 — 확인함

| 정책 | 오르는 규칙 | 근거 |
|---|---|---|
| LADDER(BALANCED · RUNNER · HYBRID_50 · 편입 사본) | 워터마크(`max(high_water, 관측가)`)의 수익률이 rung 목표 이상인 최고 rung 의 lock = `entry × (1 + StopPct/100)` | `EvaluateLadder` B12(L355) · B13/B15(L374-381) · B16(L386) · `lockPrice` ladder.go:503-510 |
| LADDER 첫 rung | 모든 등록 정책의 rung0 `StopPct` 는 `0` → lock = **진입가 그대로**(비용 포함 본전 아님 — `BuildCandidates(in.Baseline, "", lock)` ladder.go:391 이 real_breakeven 자리를 비움) | common_policy.go:35 · 49 · 62 |
| LADDER 러너 트레일 | **최종 rung 에서만** `probe × (1 − RunnerTrailPct/100)` 후보 추가(B18 L392). 등록 정책 중 `RunnerTrailPct` 가 있는 것은 HYBRID_50(6.5, 최종 rung +6.5%) 하나 | ladder.go:392-401 · common_policy.go:67 |
| RATCHET | R 배수(`(probe − entry)/initial_risk`) 레벨: +0.4R → −0.5R, +0.8R → 실질 본전(비용 포함), +1.2R → +0.3R, +2.0R → +0.8R. 첫 트리거 미만이면 후보 없음 → 보호선 그대로 | `ratchetCandidate` B4-B15(L484-510) · `EvaluateRatchet` B11(L394) · B12(L400) · ratchet.go:171-183 |
| 엔진 진입 strategy protection | 정책 자체는 위 둘 중 하나(admission 스냅숏의 Kind/Identity). 추가로 admitted stop 이 저장 보호선보다 높으면 **판정 전에 메모리에서** baseline 을 올림(overlay) | exitloop.go:735-745(`workingSet` B30 · B31) |

- **단일 합성 지점**: 두 평가기 모두 `ComputeProtectedStop(candidates, previous)`(candidate.go:93-140)로 보호선을 합성한다 — 생산 호출자는 ladder.go:403 · ratchet.go:403 둘뿐(`rg`). `max(previous, 유효 후보)` 이고 previous 미만은 버린다(B8 L128). 「모든 정책에 적용」의 수학적 단일 지점은 여기(새 `StopCandidate`)지만, 후보를 **넣는** 자리는 평가기마다 따로다(ladder.go:391 · ratchet.go:404).
- **엔진 쪽 단일 지점**: `ExitObserver.judge`(exitloop.go:1010-1053)가 kind 로 갈리기 직전(B7 `switch m.state.PolicyKind` L1047)이고, `breakEven`(비용 포함 본전, L1041)도 여기서 두 kind 공통으로 이미 계산된다. `workingSet` 의 admitted-floor overlay(L739-745)가 「정책과 무관한 하한을 판정 입력 baseline 에 올려 넣는」 기존 선례다(a150, 시험 `internal/app/engine/a150_exit_protection_test.go`).
- **재사용 가능한 고점 추적 함수**: 없다. 러너 트레일은 `EvaluateLadder` 안의 인라인 3 줄(ladder.go:397-401)이고 최종 rung 조건에 묶여 있다. RATCHET 에는 고점 추적 후보가 없다. 후보 이름 `CandidateHighWaterRunner`(candidate.go:53)는 재사용 가능.

## Q2 엔진 진입 포지션에 적용할 때 막는 것 — 확인함(코드), 영향 범위는 추정

새 정책 **identity**(ID/version/digest)를 쓰는 방식이면 다음이 막는다:

1. `strategyProtectionMatchesExit`(strategy_protection.go:9-13): `state.PolicyIdentity == binding.Policy.Identity` 와 entry · initial stop 동등을 요구. 다르면 `workingSet` B8(L632) → 오류 → `ReconcileStrategyProtection` 진입 잠금 latch(B10/B11 L638-641) + critical 알림(매 주기). journal 쪽 `requireStrategyProtectionPositionInTx`(strategy_protection_read.go:178)도 같은 비교. **baseline 은 비교하지 않는다** → baseline 만 올리는 방식은 이 검사를 통과한다.
2. `EvaluateLadder` B2/B4/B5(L311 · L321 · L325): state 의 policy ID · version · digest 가 표와 다르면 거부.
3. `judgeRatchet` L1076-1086: 활성 RatchetConfig identity ≠ 포지션 identity 이면 `alertRefused` 하고 **판정 자체를 안 함(손절 포함)**. 즉 RATCHET 표를 제자리에서 바꾸면 열린 RATCHET 포지션 전부가 판정 불능이 된다.
4. 등록 정책 digest 고정: `buildCommonPolicies` 가 표와 고정 digest 가 다르면 **init panic**(common_policy.go:71-80). 기존 ID 의 표를 바꾸는 길은 없다 — 새 ID/version 필요.
5. 복구: `SelectRecoverySnapshot` B4(recovery.go:144-148)가 saved · recomputed 의 policy identity · entry · initial stop 동등을 요구 → 다르면 `ErrRecoveryIdentity` → `recordExitJudgementTx` 가 격리(exit_state.go:542-549). a217 REAPPLY 는 effective snapshot 을 NULL 로 지워(saved=nil, B2) 이걸 피한다.
6. `checkLadderPolicyStillFits`(exitloop.go:1286-1312): 현재 rung lock > 저장 baseline 이면 거부 — baseline 을 올리는 쪽은 걸리지 않는다.

**바꿔야 할 것**: identity 를 바꾸지 않고 baseline(=판정 입력)만 올리는 방식이면 1~5 는 무편집 통과(추정 — 시험으로 확인 필요). identity 를 바꾸는 방식이면 1(엔진 진입 latch)과 5(복구)를 위한 재적용 경로가 필요하고, a217 은 엔진 진입을 명시적으로 제외했다(a217 design D1 · 사용자 결정 B1).

## Q3 열린 포지션에 새 규칙을 닿게 하는 선택지 — 코드 확인함, 우열은 사람 결정

`openspec/specs/common-exit-policy/spec.md:45-51` 「활성 포지션은 정책을 스냅샷한다 … 공통값 변경만으로 활성 포지션을 다른 정책으로 재해석해서는 안 된다(SHALL NOT)」.

| 선택지 | 필요한 코드 | 열린 포지션 | 엔진 진입 | OFF = 현행 |
|---|---|---|---|---|
| (A) 새 정책 version(표에 트레일 필드 추가) | `LadderPolicy`/`RatchetConfig` 필드 + `Identity()` digest 필드(identity.go:124-187) + 새 고정 digest + 평가기 후보 | 새로 여는 포지션만. 열린 편입 LADDER 는 a217 REAPPLY 로 운영자가 하나씩 | 막힘(Q2-1 · a217 B1) · RATCHET 은 REAPPLY 없음 | 자명(새 정책을 안 고르면 됨) |
| (B) 엔진 overlay 하한(정책 무관) — a150 admitted-floor 와 같은 자리 | `workingSet`/`judge` 에서 `floor = f(entry, high_water, breakEven, 설정)` 계산 → `m.state.Baseline` 을 올림 + `floorExpectedState` 울타리(exitloop.go:738-748) | 즉시 전부(LADDER · RATCHET · 편입 · 엔진 진입) | identity 무변 → Q2-1 통과 | 토글 거짓이면 overlay 분기를 안 탐 → 바이트 동일 |
| (C) 평가기 입력 필드(정책 밖) — `LadderInput`/`RatchetInput` 에 트레일 파라미터, 후보로 합성 | 두 평가기 + `canonicalLadderInput`/`canonicalRatchetInput`(snapshot.go:272-307)이 **값이 있을 때만** 필드를 digest 에 넣어야 OFF 바이트 동일 + 복구 JSON(`RecoveryPolicyDefinition` 이 입력 전체를 저장, recovery.go:68-94) | 즉시 전부 | identity 무변 | 조건부(빈 값이면 digest 미포함일 때만) |

(B) 의 알려진 비용(코드 확인함): overlay 가 baseline 을 올린 주기에는 `record` 가 **발의를 arm 하지 않는다**(exitloop.go:1385-1389 `ArmSuppressedFloorReconciliation` — 「floor 를 먼저 커밋하고 다음 관측에서 재시도」). 트레일 하한은 고점마다 오르므로 「하한이 오른 바로 그 주기에 관측가가 그 아래」면 손절 발의가 한 주기(기본 2 s, exitloop.go:101) 늦어진다 — 안전 불변식 4 검토 대상. 또 같은 주기에 `ExpectedFloorState` 가 저장 행과 다르면 `ErrExitObservationConflict`(exit_state.go:444-462).
(B)/(C) 공통 위험(추정, 미시험): RATCHET 에서 다음 단계가 부분익절 트리거(+1.0R)일 때 `nextRatchetLine` 의 NextProtection 은 `decision.Baseline`(snapshot.go:389)이라 baseline 을 올리면 같은 stage 의 saved 와 NextProtection 이 달라져 `SelectRecoverySnapshot` B8(recovery.go:162)이 거부할 수 있다 — overlay 경로에서는 격리가 아니라 `ErrExitObservationConflict`(exit_state.go:539-540)로 커밋이 안 될 수 있음. a150 overlay 도 같은 경로라 기존에 시험됐는지 확인 필요.

## Q4 변동성(ATR) — 확인함: exit 루프에는 없음

- exit 루프 입력은 주기당 `GET /api/v1/prices` 한 번(exitloop.go:21)의 현재가뿐. 봉 · ATR 입력 없음.
- ATR 구현은 `internal/breakoutsignal/signal.go:113-120 OpeningRangeATR`(1분봉 opening range 15 봉의 Wilder ATR14) 하나이고 생산 호출자는 `tools/a140-breakout-signal-shadow` 뿐. `internal/strategyproposal/production.go:57-61` 은 「ATR … 생산자가 없다」고 거절한다.
- 원천은 있음: `official.Client.StrictMinuteCandles(ctx, market, …)` 가 KR · US 둘 다 받음(strict_minute_candles.go:133 · 200-208), 일반 `Client.Candles`(candle_reads.go:53). exit 루프에 붙이면 새 브로커 호출 · 예산(`PathMinuteCandles`) · 실패 시 동작이 새로 생긴다.
- 대안(브로커 호출 0): 정책의 고정 비율(러너 트레일과 같은 `high_water × (1 − pct)`) 또는 진입 시 확정된 초기 위험(`initial_risk`, R) 배수 — 둘 다 이미 `exit_states` 에 있음.

## Q5 증거 데이터와 집계 방법 — 확인함(방법), 결과는 보고에만

`mfe_giveback_buckets.py` 머리말이 정의 · 한계를 적는다. 읽는 열: `positions`(market · adoption_id · state · closed_at) · `exit_states`(policy_kind · policy_id · entry_price · initial_stop · initial_risk · baseline_price · high_water · ratchet_level · active_rung) · `trade_outcomes`(realized_pnl_after_costs 부호 · realized_r · initial_risk) · `exit_events`(action). 편입 포지션의 성과 기준가는 관측가로 exit state 의 entry_price 와 같다(trade_outcomes.go:447-463, design A7) — MFE 와 실현% 의 기준이 일치함.

## Q6 제약하는 spec — 확인함

- `openspec/specs/exit-policy/spec.md:35` 기준선 = `max(이전 기준선, 레벨 후보, …)`, :41-43 기준선 · 레벨 · 워터마크 비감소(property).
- `openspec/specs/exit-policy/spec.md:57` 포지션당 정책 하나 · rung lock 비감소.
- `openspec/specs/exit-policy/spec.md:401-402` 「기존 청산 우선순위와 단조성 보존」 — breach 우선 · cancel-first · arm-before-submit.
- `openspec/specs/exit-policy/spec.md:189` 단조 보호선(낮은 후보 미적용).
- `openspec/specs/exit-policy/spec.md:1062` 편입 보호선 사본: 보호선은 공통 정책보다 느슨해서는 안 됨, 부분익절 없음.
- `openspec/specs/common-exit-policy/spec.md:45-47` 활성 포지션 정책 스냅샷 — 공통값 변경으로 재해석 금지(SHALL NOT). (B)/(C) 는 정책 표는 그대로 두지만 열린 포지션의 보호선 의미를 바꾸므로 이 문장의 예외(보수 방향 overlay)를 spec 에 명시해야 함(추정 — 해석은 Manager).
- `openspec/specs/common-exit-policy/spec.md:37-39` HYBRID_50 T4 뒤 `high_water × 0.935` 러너.
- a100 D9(`openspec/changes/a100-wire-fill-to-broker-protection/design.md:503-534`, 진행 중): 브로커 상주 trigger 는 `exit_states.baseline_price` 를 따라 교체 — baseline 이 자주 오르면 modify 호출이 늘어남(D11 비용). main 에는 미배선(a217 M6).

## Q7 토글 · 감사 표면 — 확인함(패턴)

선례 a208 `engine.adoption.floor_only_exit`: 설정 필드 `internal/config/engine.go:131-134`(bool, omitempty, 기본 거짓) · 엔진 분기 `internal/app/engine/a208_adoption_floor_only.go:19` · 기동 audit 행 `internal/app/engine/interlock.go:842`(목록 끝에 덧붙임) · 콘솔 seam `internal/console/settings.go:255`. 요구: `openspec/specs/engine-safety/spec.md:447-452` 「운영 설정 audit — 변경 전후 값 · 시각 · 주체」, 콘솔 저장 시점 audit `openspec/specs/operator-console/spec.md:220`. 기동 시 설정이 고정되고 가동 중 엔진은 재기동 전까지 옛 값을 씀(operator-console 반영 시점 규율).

## 확인 못 한 것

- (B)/(C) 의 RATCHET NextProtection · 복구 경로 상호작용(시험 미실행).
- 열린 포지션 현재 분포(정책 · 출처별 개수) — 운영 저널 실행은 지시대로 1 회만 했고 열린 포지션은 세지 않음.
- 보호선이 진입가 이상으로 오른 뒤에도 손실로 끝난 포지션의 원인(갭 · 관측 공백 · 체결 지연) — 집계가 체결가 대 보호선 비를 안 셈.

## (3) 시뮬레이션 — 방법만(결과 숫자는 보고에만, 사용자 결정 2026-12-03 「3 은 시뮬레이션 먼저」)

- 경로 데이터: **없음(확인함)**. `exit_events` 는 전체 판정에서만 쓰이고(`requiresFullJudgement` exitloop.go:1200-1205), 변화 없는 관측은
  `RefreshExitObservation`(exit_observation_refresh.go:136, exit_states UPDATE 만)으로 간다. a111(882a0b490, 2026-08-15) 이전에도 `!snapshot.Changed`
  이면 기록 없이 반환했다. 남는 것은 새 고점 · 단계 변화 · 발의 · 체결(`PROPOSAL_FILLED`, apply_hook.go:1014-1019) · 종결(`COMPLETED`)뿐이고 고점 사이 눌림은 없다.
- 그래서 `trailing_floor_sim.py` 는 경로 재생이 아니라 MFE(high_water) · 실현 R · 체결된 부분익절로 하는 **근사**이고, 낙관(눌림 없음)과
  비관(하한이 켜진 직후 눌림 → 전량 켜진 순간 하한에 매도) 두 경계를 낸다. 이긴 거래가 더 일찍 팔렸을 가능성은 비관 경계에만 들어간다.
- 비용은 엔진이 쓰는 `costs.DefaultModel()`(costs.go:189-214, cmd/tossctl/engine.go:679) 그대로: 본전 = (1+b)/(1−s) — KR b 0.0010 · s 0.0040,
  US b 0.0100(수수료+FX) · s 0.0110(수수료+규제+FX). 전부 `[미검증 — 과대추정]` 값이다. **US 본전(+2.12%)은 격자의 모든 T(+1.0~1.5%)보다 높다** —
  「T 도달 시 하한 = 본전」을 US 에 그대로 쓰면 하한이 켜지는 순간 현재가 위에 놓여 즉시 전량 매도가 된다(시뮬은 그 가격에 매도로 둠).
- 미끄러짐은 같은 데이터의 실제 손절(`STOP_LOSS_LADDER`, ratchet.go:104) 청산에서 「보호선 − 잔량 청산가」 중앙값을 시장별로 재서 쓴다.
- 1 차 실행은 `taken_ratio_total`(닫힌 포지션은 1)로 부분익절을 가정해 전 행이 제외돼 결과가 없었고, 부분익절을 체결 이벤트로 세도록 고쳐 2 차 실행했다(둘 다 `mode=ro`).
