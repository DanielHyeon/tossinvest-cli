# a218 evidence 2차 — 후보 설계(judge overlay) 검증

증거 수집만. 기준 HEAD `58d972c38`(base-commit.txt). 분기 주장은 1차와 같은 `ast-evidence/*.ast.json` · `ast-evidence/branch-lines.txt`
의 Bn 을 인용한다(새 AST 는 만들지 않았다 — 같은 기계에서 완료 게이트가 돌고 있어 go/make/logic-map 실행 금지). AST 산출물이 없는
함수에 대한 주장은 「추정 — AST 미생성」 으로 표시한다. 시험은 실행하지 않았다. 계좌 · 가격 · 포지션 데이터 없음.

검증 대상(Manager 후보): `ExitObserver.judge` 에서 `breakEven` 계산 직후(exitloop.go:1041 뒤, B7 switch L1047 앞) watermark =
max(저장 high_water, 관측가) 로 floor = max(비용 포함 본전, watermark × (1 − 0.020)) 을 계산하고, **floor > 저장 baseline 이고
관측가 ≥ 저장 baseline 일 때만** `m.state.Baseline` 을 올리고 `m.floorExpectedState` 를 저장 원본으로 둔다(a150 floor 가 이미 있으면
원본 유지).

## 판정 요약

| 질문 | 판정 | 핵심 |
|---|---|---|
| E1 | 확인함 | a150 은 floor 미커밋 주기에 **저장 손절선 아래 돌파도** 한 주기 보류한다(record B5 에 가격 조건 없음, 시험 없음). 후보 조건이면 그 경로는 OFF 와 같은 `m` 으로 들어간다 |
| E2 | 확인함(requiresFullJudgement 는 AST 미생성) | floorExpectedState 자체는 전체 판정을 강제하지 않지만 overlay 가 CurrentProtection 을 바꿔 `SameExitOperationalLine` 이 거짓 → 전체 판정. 울타리는 같은 주기 읽기와 비교하므로 floor 가 자주 올라도 그 자체로는 충돌 없음 |
| E3 | 코드 확인함 · 영향 추정(nextRatchetLine AST 미생성, 시험 미실행) | **RATCHET 은 막힌다**: BREAKEVEN 단계 · 부분익절 전 · 0.8R ≤ r < 1.0R 구간에서 overlay 는 매 주기 `ErrExitObservationConflict`(격리 아님)로 커밋되지 않는다 — floor · high_water 둘 다 안 오르고 로그 한 줄만 남는다. RATCHET + floor 시험 0 |
| E4 | 확인함(평가기) · 추정(정상 상태 논증) | LADDER 단조 규칙 · 부분익절 · FinalTakeFull · HYBRID_50 러너는 깨지지 않음. floor 가 현재가 위에 놓이는 것은 「낡은 고점」 경우뿐(목록 아래) |
| E5 | 확인함 | `m.position.Market` 은 string, `clock.ParseMarket` → `clock.Market`("kr"/"us"). `costs.Market = clock.Market`. 본전은 시장별 |
| E6 | 확인함(관례) · 제안 | v38 동반 표 + 주기 끝 별도 tx(권장) 또는 저널 무변경 구조화 로그. 판정 tx · refresh tx 에 태우지 않음 |
| E7 | 확인함 | 키 제안 `engine.exit_policy.trailing_floor` — 단 `SaveEngineExitPolicy` 가 `exit_policy` 블록 전체를 갈아끼우므로 이월이 필요 |
| E8 | 확인함 | a163 render hash(`judge`), a163 · a208 audit 순서 시험, a166 shapes.json(NewContext), schema_test 표 · 색인 목록, (workingSet 편집 시) a090 |

**후보 설계 판정**: LADDER 에는 통과(조건부 — 아래 R1 · R2 보완). RATCHET 에는 그대로 쓰면 안 된다(E3 R3). 보완 없이 RATCHET 에 적용하면
해당 구간 포지션의 새 하한이 조용히 영구 미적용되고, 같은 동안 high_water 커밋도 멈춘다. floorExpectedState 없이 overlay 하면 같은 오류가
**격리**(손절 포함 판정 중지)가 되므로 「overlay 는 반드시 floorExpectedState 와 함께」가 불변식이다.

## E1 record 의 arm 보류와 a150 기존 지연 — 확인함

- `record` B5 L1385 `if orderable && m.floorExpectedState != nil` → `orderable = false`, `ArmSuppressedReason = ArmSuppressedFloorReconciliation`
  (L1386-1389). **가격 조건이 없다** — 저장 baseline 아래(기존 손절선 돌파)든 새 floor 만 돌파든 똑같이 보류하고, B6/B7(L1390 정리 갈래)
  앞이라 취소도 보내지 않는다. 보류된 판정은 `recordExitJudgementTx` 에서 B58 L648 → `ExitArmSuppressedFloorReconciliation` 로 끝나고
  floor 는 커밋된다. 다음 주기 workingSet B30/B31(L739-740)은 저장 baseline = admitted stop 이라 floorExpectedState 를 안 만들고, 그 주기에 arm.
- `judgeLadder`(B1-B8) · `judgeRatchet`(B1-B6)은 floorExpectedState 를 보지 않는다. 평가기 돌파 판정은 overlay 된 baseline 기준
  (`EvaluateLadder` B25 L439, `EvaluateRatchet` B16 L422) — 하류에서는 「기존 손절 돌파」와 「새로 올린 부분 돌파」를 구분할 수 없다.
  그래서 구분은 overlay 전에, judge 에서 해야 한다(후보가 그렇게 함).
- **a150 기존 지연 — 확인함(코드)**: admitted stop > 저장 baseline 인 첫 주기에 관측가가 저장 baseline 아래여도 B5 가 보류한다 →
  기존 손절선 돌파가 한 주기(기본 2 s) 늦는다. a150 시험(`internal/app/engine/a150_exit_protection_test.go`, `//go:build tossos_testseams`)
  중 이 경우를 고정하는 것은 없다 — 보류를 단언하는 유일한 시험 `TestA150MismatchedStopCannotWeakenAdmittedProtection`(L252)은
  저장 90 · admitted 위 · 관측 94 라 「새 floor 만 돌파」이고, 저장 ≥ admitted 경우(97, L209 의 관측 1 경우)는 floorExpectedState 가 없어 즉시 arm.
  즉 a150 의 「기존 손절 한 주기 지연」은 코드상 존재하고 시험으로 고정되지도 금지되지도 않았다. a218 범위 밖(별도 결정 필요)으로 적는다.
- **후보 조건과 OFF 동일성 — 확인함(코드)**: 관측가 < 저장 baseline 이면 overlay 를 안 하므로 `m` 은 OFF 와 같은 값으로 judgeLadder/Ratchet →
  record 로 간다(a150 floor 가 있으면 a150 보류도 OFF 와 같음). 경계: 평가기 돌파는 `observed < baseline`(엄격)이므로 후보의
  「관측가 ≥ 저장 baseline」 과 같은 경계다.
- 보완 R1(정의): 「저장 baseline」 은 `floorExpectedState != nil ? floorExpectedState.Baseline : m.state.Baseline`(a150 overlay 전 값),
  「올릴지」 비교는 현재 `m.state.Baseline`(a150 overlay 후 값)과 한다. 숫자 비교는 `riskcalc.CompareDecimal`(문자열 비교 금지).
- 보완 R2(잔여 경우 — 추정): 관측가 ≥ 저장 baseline 인데 **정책 자체의** 이번 주기 상승(rung lock · ratchet 레벨)이 관측가 위에 놓이면,
  OFF 는 즉시 arm 하지만 ON 은 overlay 가 floorExpectedState 를 세워 한 주기 보류한다(기존 정책 손절의 지연). 정상 상태에서는 불가능하다고
  본다 — 승격은 watermark 가 목표를 넘을 때이고(B12 L355 · B15 L379, ratchetCandidate B4-B15) 그 순간 관측가 = watermark ≥ 목표 > lock 이므로.
  가능한 것은 E4 의 「낡은 고점」 경우뿐. 정확히 막으려면 overlay 전 평가기를 한 번 더 돌려 「overlay 없이도 보호 발의가 있으면 overlay 생략」
  (평가기는 순수 함수) — 또는 이 경우를 시험으로 고정하고 수용. Manager 결정.

## E2 전체 판정 강제와 울타리 — 확인함(requiresFullJudgement · validateJudgementSnapshot 은 추정 — AST 미생성)

- `requiresFullJudgement`(exitloop.go:1200-1205)는 `m.reJudge` · 스냅숏 상태 · `snapshot.Changed` · `!SameExitOperationalLine(저장 line, snapshot)`
  만 본다. floorExpectedState 는 조건에 없다. 그러나 overlay 가 baseline 을 올리면 평가기 출력 `CurrentProtection` ≥ overlay 값 > 저장 line 의
  `CurrentProtection`(refresh · 판정 tx 둘 다 `baseline_price` 와 line 을 같은 값으로 씀 — exit_observation_refresh.go:136-147,
  exit_state.go:585-601)이라 `sameExitOperationalLine`(exit_observation_refresh.go:160-169, CurrentProtection 포함)이 거짓 → 전체 판정.
  주의: `ChangedFromState` 는 overlay 된 `m.state.Baseline` 과 비교하므로(L1180 · L1113) `Changed` 는 거짓일 수 있다 — 전체 판정을 만드는 것은
  `SameExitOperationalLine` 쪽이다. refresh 로 새면 `RefreshExitObservation` 이 L127-129 에서 `ErrExitObservationConflict` 를 내고
  `refreshObservation` 이 L1219 에서 **조용히 nil** 로 삼키므로 floor 가 소리 없이 안 써진다 — 지금 구조에서는 안 새지만 시험으로 고정할 가치가 있다.
- 불변식(확인함): overlay 는 `m.state.Baseline` 을 바꿔서 해야 한다. 판정 tx 의 `validateJudgementSnapshot` → `StoredExitSnapshot.validate`
  (exit_snapshot.go:178-184) → `ValidateRecoveryDerivation` B3/B5 · B4/B6 가 저장된 평가기 입력(Baseline = overlay 값)으로 다시 계산해
  `ChangedFromState(input.Baseline …)` 까지 `reflect.DeepEqual` 한다(B8 L126). 엔진이 평가기에는 overlay 값을, ChangedFromState 에는 저장값을
  주면 불일치 → `ErrInvalidRequest`. a150 처럼 `m.state.Baseline` 을 바꾸면 양쪽이 같은 값을 쓴다.
- 울타리(`recordExitJudgementTx` B12-B17, exit_state.go:444-462): 저장 행(같은 tx)과 floorExpectedState 의 effective SnapshotID · Baseline ·
  HighWater · RatchetLevel · ActiveRung · positions.quantity · TakenRatioTotal · PendingAction · PendingLevel · PendingIntentID 를 비교, 하나라도
  다르면 `ErrExitObservationConflict`. 기대값은 **그 주기 workingSet 이 읽은 행**이므로 floor 가 몇 주기마다 올라도 그 자체로는 충돌하지 않는다.
  충돌은 읽기~tx 사이 다른 쓰기(체결 apply 의 수량 · pending 변경, 다른 관측자, a217 REAPPLY, 운영자 명령)뿐이고 다음 주기 재시도로 풀린다
  (a150 `TestA150FloorSeedRejectsConcurrentLegacyProgress` L487 · `TestA150StaleFloorCandidateDoesNotQuarantineExistingExit` L397 가 고정).
- 격리: floorExpectedState 가 있으면 `SelectRecoverySnapshot` 실패도 B37 L539 → `ErrExitObservationConflict`(격리 B38 아님). 없으면 B38 격리 →
  workingSet B21-B26 이 다음 주기부터 그 포지션을 손절 포함 판정하지 않는다.
- 충돌 오류의 흐름: `record` → `judge` 반환 → ObserveOnce L562 `cycle.Err` → `reportCycle`(L466-472) **로그 한 줄, 경보 없음**. 지속 충돌은
  알림 없이 계속된다(E3 의 위험이 조용한 이유).
- a217 병합 뒤: `LifecycleVersion` 울타리(a217 exit_state.go 신규 `ErrExitLifecycleStale`)가 추가된다 — floor 와 독립, 정책 명령 커밋 시 한 주기 재판정.

## E3 RATCHET — 코드 확인함, 영향은 추정(nextRatchetLine AST 미생성 · 시험 미실행)

- `nextRatchetLine`(snapshot.go:353-402)은 후보 목록 [HalfRisk 0.4R, Breakeven 0.8R, Partial 1.0R, PartialLock 1.2R, ProfitLock 2.0R]
  (기본값 ratchet.go:173-181) 중 r(=watermark 기준 `decision.RMultiple`, ratchet.go:374-383)보다 높은 첫 트리거를 고르고, **Partial 후보의
  보호선은 `decision.Baseline`**(L389), 나머지는 고정식(본전 = `in.RealBreakeven`, R 배수 식)이다. Partial 후보는 `taken > 0` 이면 건너뛴다(L380).
- `SelectRecoverySnapshot` B8 L162: 같은 단계(stage 0 — RATCHET 은 `RatchetLevel` 순위, recovery.go:295-315)에서 저장 · 재계산의
  `NextTarget` 또는 `NextProtection` 이 다르면 `ErrRecoveryIdentity`.
- 따라서 **BREAKEVEN 단계 · taken = 0 · 0.8R ≤ r < 1.0R** 에서 overlay 가 baseline 을 올리면 재계산 NextProtection(= overlay 값) ≠ 저장
  NextProtection(= 이전 baseline) → B8 → floorExpectedState 있음 → B37 `ErrExitObservationConflict` → 커밋 없음. 다음 주기도 저장 baseline ·
  high_water 가 그대로라 같은 overlay → 같은 충돌. 이 구간에 있는 동안 **새 하한도, 고점(high_water)도 저장되지 않는다**. 관측가가 저장 baseline
  아래로 가면 후보 조건상 overlay 가 빠져 기존 손절은 정상 arm(손절 지연 0 은 유지) — 잃는 것은 새 하한 전부와 경보.
- LADDER 는 영향 없음 — `nextLadderLine`(snapshot.go:327-351)은 entry · ActiveRung · 정책 표로만 정해진다(추정 — AST 미생성).
- 관련 관찰(추정, OFF 에도 해당 — a218 범위 밖): 같은 B8 이 BREAKEVEN 단계에서 r 이 1.0R 을 넘고 1.2R 미만일 때(부분익절 전) 저장
  NextTarget(entry+1.0R) ≠ 재계산 NextTarget(entry+1.2R)로 거부할 수 있다 — 그 주기는 floorExpectedState 가 없으므로 격리 경로(B38).
  기존 시험 `TestA111PendingSuppressionSemanticChangeUsesFullJudgementPath`(a111_flat_exit_observation_test.go:441)는 NONE 에서 한 번에
  1.0R 로 뛰어 단계가 바뀌므로(stage ≠ 0) 이 경우를 지나지 않는다. RED 시험으로 먼저 사실 여부를 잴 것(주장 아님).
- 기존 시험: a150 시험 12 개 전부 `ExitPolicyLadder` + `CommonLadderHybrid50`. **RATCHET + floor 시험 0**(`rg floorExpectedState|ExpectedFloorState`
  시험 출현은 a150_exit_protection_test.go:302 · 417 둘뿐). 목록과 고정 내용:
  - L72 `TestA150ExitSeedsAdmittedPolicyAfterConfigurationChange` — 설정이 바뀌어도 admission 스냅숏 정책으로 exit 시드
  - L85 `TestA150RestartAfterLatchSeedsAdmittedExit` — latch 뒤 재기동해도 admitted exit 시드
  - L113 `TestA150ForeignGenerationDoesNotSeedButExistingExitSurvives` — 다른 generation 보호는 시드 안 함, 기존 exit 유지
  - L142 `TestA150ExistingExitRemainsManagedWhenLatchFails` — latch 실패에도 기존 exit 관리 유지
  - L180 `TestA150ExistingExitRemainsManagedWhenAdmissionEvidenceUnreadable` — admission 증거 읽기 실패에도 관리 유지
  - L209 `TestA150StopBreachUsesSellableFloorWhenLatchFails` — 저장 = admitted, 관측 1 → 보류 없이 즉시 손절(수량 = 매도 가능 floor 2)
  - L252 `TestA150MismatchedStopCannotWeakenAdmittedProtection` — 저장 90(latch 성공/실패) · 97 vs admitted, 관측 94: 90 이면 첫 주기
    `ArmSuppressedFloorReconciliation` · 주문 0 · 취소 0, 둘째 주기 1 건; 97 이면 즉시 1 건
  - L326 `TestA150RaisedFloorPersistsAcrossRestartAndPendingSell` — 올린 floor 가 커밋 · 재기동 뒤 유지, 돌파 1 건 · 중복 없음
  - L397 `TestA150StaleFloorCandidateDoesNotQuarantineExistingExit` — 낡은 floor 후보는 충돌로 끝나고 격리 안 함, 이후 정상 손절
  - L460 `TestA150FloorReconciliationPreservesExistingPendingSell` — 기존 pending 부분익절을 보류 주기에 건드리지 않음
  - L487 `TestA150FloorSeedRejectsConcurrentLegacyProgress` — 읽기 뒤 watermark · pending 변경 시 울타리 충돌
  - L536 `TestA150UnrecoverablePositionIsCountedAndWarned` — 복구 불가 포지션 집계 · 경고
- 보완 선택지(Manager 결정, 모두 추정):
  - (a) RATCHET 은 「다음 후보가 Partial」(taken = 0 · BreakevenTriggerR ≤ r < PartialTriggerR) 인 동안 overlay 생략 — 최소 변경, 그 구간만 하한 공백.
  - (b) RATCHET 전체 제외 — 사용자 결정 「모든 정책」 과 충돌하므로 사람 확인 필요. RATCHET 은 공통 정책이 비었을 때 엔진 진입 ·
    정책 ID 없는 편입의 기본(strategy_protection_policy.go:22-25, adoption.go:469-473, exitloop.go:818-825)이다.
  - (c) `nextRatchetLine` 의 Partial 보호선을 baseline 무관 값으로 바꾸기 — OFF 의 스냅숏 바이트 · OutputDigest 가 바뀌고, 배포 순간 저장 스냅숏과
    재계산이 stage 0 에서 갈려 격리를 낳을 수 있음 → 기각 권고.
  - (d) B8 완화(높은 보호선이면 허용) — 복구 선택기 변경 = `RecoverySelectorRevision` 갱신 · High-risk → 기각 권고.

## E4 LADDER 상호작용 · floor 가 현재가 위에 놓이는 경우 — 확인함(평가기 AST) · 정상 상태 논증은 추정

- `checkLadderPolicyStillFits`(B1-B5, L1286-1312): 현재 rung lock > `m.state.Baseline` 이면 거부. overlay 는 baseline 을 올리기만 하므로 새 거부는
  없다. 단 judge 에서 overlay 한 뒤 judgeLadder 가 이 검사를 부르므로(L1135), OFF 에서 「표가 교체됨」 으로 거부될 포지션이 ON 에서는
  overlay 값에 가려 통과할 수 있다(방어 검사 가림 — 결과는 손절 판정이 계속되는 쪽). 원하면 검사를 저장 baseline 기준으로 유지.
- `EvaluateLadder`: B16 L386 `newIndex > NoRung` 일 때만 `ComputeProtectedStop(BuildCandidates(in.Baseline, "", lock) [+ 러너], in.Baseline)` —
  previous = overlay 값이므로 lock · 러너가 낮으면 버려지고(1차 Q1 B8 L128) 결과 = overlay 값, `Raised` 거짓. NoRung 이면 baseline 그대로 통과
  (L364). 단조성 유지. rung 승격 상태(B22 L420)는 baseline 과 무관하게 진행.
- 부분익절 · FinalTakeFull(B27-B31 L453-466): 돌파 판정(B25 L439) 뒤에만 도달. 승격 주기는 관측가 = watermark 이고 floor = max(본전, 0.98W) < W
  이므로 정상 상태에서는 돌파로 바뀌지 않는다. pending 부분익절이 있는 중 floor 돌파 → `CancelPendingFirst`(L447) 손절 → 첫 주기 B5 보류 →
  다음 주기 정리 · arm(새로 올린 부분만 한 주기).
- HYBRID_50 러너: 최종 rung 의 `probe × (1 − 6.5/100)`(B18 L392-401)보다 overlay `0.98 × W` 가 항상 높다 → 러너 트레일이 사실상 2.0% 로 좁아진다.
  의미 변경(사용자 결정 「모든 정책」 의 결과)으로 spec 에 적을 것.
- floor 가 현재가 위에 놓이는 경우(전수, 후보 조건 하):
  1. 정상 상태 — **없음**(추정): floor 는 watermark 가 오를 때만 오르고, 그 주기 관측가 = W, `0.98W < W`, KR 본전 ≈ entry × 1.0050
     (`DefaultModel` KR b 0.0010 · s 0.0040, 최소 수수료 없음 costs.go:189-214) < entry × 1.012 ≤ W.
  2. 토글 ON 첫 기동 · 배포 직후 — 저장 high_water 가 이미 T 이상인 열린 포지션(「낡은 고점」). floor 가 관측가 위면 그 주기 보류 → 다음 주기 매도.
     **사용자 의도대로 「켜는 순간 이미 고점 대비 2% 넘게 빠진 포지션은 다음 주기 전량 매도」 가 된다** — 배포 전 고지 대상.
  3. 앞 주기 overlay 커밋 실패(E2 울타리 충돌, a217 version 이동, 쓰기 오류) 뒤 재시도.
  4. E3 RATCHET 구간 — 커밋이 안 되어 매 주기 「낡은 고점」.
  5. KR 본전 > 관측가 — 2 · 3 · 4 의 하위 경우로만(W ≥ T 인데 관측가가 본전 아래).
- 수치 표현: overlay 값은 정준 십진(평가기 `formatPrice` 와 같은 표기)으로 쓰는 편이 낫다. 다른 표기여도 첫 주기 `Changed` 가 참이 될 뿐 다음
  주기는 `CompareDecimal` 비교라 반복 overlay 는 없다(추정).

## E5 시장 · 본전 — 확인함

- `m.position.Market` 은 `journal.Position.Market string`. `breakEven`(exitloop.go:1062-1074)이 `clock.ParseMarket`(clock/market.go:31-38,
  소문자 정규화, "kr" · "us" 외 오류)로 `clock.Market` 를 얻고 `o.opts.Costs.BreakEvenSellPrice(entry, quantity, market)`(costs.go:534) 호출.
  `costs.Market = clock.Market`(costs.go:98). 본전은 시장별 · 현재 수량 기준이고 실패하면 judge B6 L1042 `alertRefused` 후 반환 — overlay 위치가
  그 뒤이므로 본전 실패 시 overlay 도 안 돈다(OFF 와 같음).
- KR 한정: judge 에서 `clock.ParseMarket(m.position.Market) == clock.MarketKR` 을 한 번 더 부르거나 breakEven 이 시장을 함께 돌려주게 하면 된다
  (후자는 breakEven 본문 편집 → FLM 대상).

## E6 giveback 기록 저장 — 관례 확인함 · 선택지는 제안

- 마이그레이션 관례(schema.go:8-21): 단계 추가만, 새 열은 nullable 또는 DEFAULT, 열 삭제 · 이름 변경 · 과거 행 재작성 금지, down 없음(이전 바이너리는
  `ErrSchemaTooNew` 로 거부 → 백업 복원). `ALTER TABLE … ADD COLUMN` 은 여러 번 썼다(exit_snapshot.go:22-24 v10, execution_contract.go:255-281,
  adoption.go:92, strategy_protection_v36.go:11 v36). 최근 단계는 SQL 을 쓰는 코드 옆 파일에 두고 schema.go 목록에 주석 한 줄(v30-v36).
- a217(읽기만): `SchemaVersion = 37`, `schemaV37` = 동반 표 `position_policy_reapply_events`(a217_reapply.go:27-45), schema_test.go 표 목록에 한 줄.
  a218 은 a217 병합 뒤 rebase → **v38**. 롤백 이미지(v36 · v37)는 v38 저널을 거부 → 롤백 = 백업 복원 2 단계(배포 전 schema 대조 필요).
- 주기별 관측 저장 위치: 변화 없는 관측은 `RefreshExitObservation`(exit_observation_refresh.go:136-147) 의 `exit_states` UPDATE 만(이벤트 없음),
  변화가 있으면 `recordExitJudgementTx` 의 `exit_states` UPDATE + `exit_events` 1 행(exit_state.go:585-636). giveback 0.5 · 1.0 · 1.5% 교차는
  floor(2.0%) 위라 대부분 refresh 경로(무이벤트)에서 일어난다 → 지금 저장소에는 남지 않는다.
- 제약: 판정 · arm 을 막거나 늦추면 안 됨. ObserveOnce 의 포지션 순회는 순차이고(L544-564) 각 시세는 lease 안에서만 쓸 수 있어(L555
  `quoteUsable`) 순회 안의 추가 쓰기는 **뒤 포지션의 판정을 늦춘다**. 선례: a163 `reportSourceAge` 는 순회 뒤 한 번, 패닉 격리(recover) 안에서
  돈다(exitloop.go:565-567, exit_source_age.go:71-81).
- 선택지(둘 다 판정 tx · refresh tx 에 태우지 않음 — 태우면 기록 실패가 판정 롤백이 된다):
  - **(A) v38 동반 표 + 주기 끝 별도 tx(권장)**. 예 `exit_giveback_marks(position_id, position_generation, threshold_bp, high_water, observed_price,
    observed_at, created_at, PRIMARY KEY(position_id, position_generation, threshold_bp)) STRICT`, `INSERT OR IGNORE` 로 「처음 교차」 를 원장이 보장.
    쓰기는 ObserveOnce 에서 `settleUnobserved` 뒤(순회 · 알림 뒤 마지막), recover 격리, 오류는 로그만. 입력은 순회가 이미 가진 `states` · `quotes`
    (watermark = max(저장 high_water, 관측가), 도달 조건 W ≥ entry × 1.012). 주기마다 쓰지 않도록 엔진 메모리에 기록한 임계 집합을 두고
    (재기동 뒤 첫 교차는 IGNORE 로 흡수). 트랜잭션: 자기 BEGIN IMMEDIATE 하나(주기당 최대 1). 비용: 스키마 v38(롤백 = 백업 복원),
    schema_test 표 · 색인 목록, 쓰기 잠금이 체결 apply 와 잠깐 겹칠 수 있음(busy_timeout 범위, 추정).
  - **(B) 저널 무변경 — 구조화 로그 이벤트**(`o.log` → `opts.Log.Event`, exitloop.go:2011-2020). 같은 자리 · 같은 메모리 집합, 원장 쓰기 0 · 스키마 0 ·
    롤백 영향 0. 단점: 보존 기간이 로그 보존에 묶임(보존 정책은 이번에 확인 안 함), 집계에 로그 수집이 필요. obs 이벤트 목록 시험 존재 여부 미확인.
  - 기각: `exit_events` 에 행 추가 — 판정 이력으로 읽는 소비자(이력 화면 · trade outcome · 집계 스크립트)가 많고 a217 도 증거 열 오인을 이유로 피함
    (a217_reapply.go:20-22). `exit_states` 에 열 추가 — 판정 tx 와 같은 행이라 쓰기 실패 격리가 안 됨.
- 사람 결정 필요: 토글 OFF 일 때도 기록할지(재조정용 기준 데이터로는 유용하나, OFF 에서 새 쓰기 = 「OFF 바이트 동일」 범위를 판정 경로로 한정해야 함).

## E7 토글 선례와 키 이름 — 확인함

- a208 `engine.adoption.floor_only_exit`: 설정 `internal/config/engine.go:131-134`(bool, omitempty) · 병합 L315(`mergeAdoption`) · raw L196 ·
  엔진 분기 `internal/app/engine/a208_adoption_floor_only.go:19` · 기동 audit 행 `internal/app/engine/interlock.go:842`(recordGateSettings 목록 끝) ·
  콘솔 이월 `internal/console/settings.go:255`(폼에 없는 토글을 파일 값으로 이월). 시험: `internal/app/engine/a208_adoption_floor_only_test.go` ·
  `a208_floor_only_audit_test.go` · `internal/config/a208_floor_only_exit_test.go` · `internal/console/a208_floor_only_save_test.go`.
- 청산 루프 토글 선례가 더 가깝다: a163 `engine.exit_source_age_report`(config engine.go:61-64 · raw L290 · 병합 L370-371 · 배선
  `exitwiring.go:358` `opts.SourceAgeReport = …`(기동 때 한 번, 호출자 값 덮음) · audit interlock.go:840), a197 `engine.cancel_external_opposite_buy`
  (engine.go:65-68 · raw L292 · L374-375 · 배선 exitwiring.go:360 · audit 은 recordGateSettings 밖 `engine.go:495-499` NewContext 안 별도 `RecordChange`).
- a150 파일: `internal/app/engine/a150_exit_protection_test.go`(tossos_testseams 태그 — `make test-seams` 로만 돎) · `a150_exit_policy_test.go` ·
  `a150_policy_fixture_test.go` · `internal/journal/a150_*_test.go` 5 개 · `internal/execgw/a150_protection_testseam_test.go` ·
  `internal/positioncampaign/a150_replay_test.go`.
- 기존 `engine.exit_policy.*` 키: **`engine.exit_policy.common_policy` 하나**(audit 행 `cmd/tossctl/exitpolicysettings.go:35`, action `exit_policy.common`
  audit.go:91). `ExitPolicy.Rejected`(json `rejected,omitempty`)는 로더 파생값. raw 는 `rawExitPolicy{CommonPolicy}` 뿐(engine.go:295-297).
- 키 제안: `engine.exit_policy.trailing_floor`(bool, omitempty, 기본 거짓). **주의 — 확인함**: `SaveEngineExitPolicy`(exit_policy_io.go:32-68)는
  `{"common_policy":…}` 만 담은 블록으로 `engine.exit_policy` 값 전체를 갈아끼운다(`spliceExitPolicy` L71-80). 콘솔 공통 정책 저장(a216
  `internal/console/a216_common_policy.go:248` `seam.Save(config.ExitPolicy{CommonPolicy: …})`)이 토글을 **조용히 끈다**. 이 키를 쓰려면
  `ExitPolicy` 필드 + `rawExitPolicy` + `LoadRawEngineExitPolicy` · `SaveEngineExitPolicy` 이월(a208 settings.go:255 와 같은 규칙) + 시험이 필요하다.
  대안은 a163/a197 처럼 engine 최상위 키(`engine.exit_trailing_floor`) — 어느 저장기도 건드리지 않지만 `exit_policy.*` 와 이름이 어긋난다. Manager 결정.
- audit 자리: recordGateSettings 목록 끝에 덧붙이면 a163 · a208 audit 시험의 끝 위치 단언이 깨지고(E8), 값을 넘기려면 시그니처 · NewContext 호출부가
  바뀐다. a197 처럼 NewContext 안 별도 `RecordChange` 도 NewContext 본문 편집이다 — 어느 쪽이든 a166 shapes.json 갱신 대상(E8).
  ExitPolicy 블록을 기동 audit 에 쓰는 기존 자리는 없다(공통 정책 audit 은 저장 시점 exitpolicysettings.go 뿐).

## E8 편집 시 깨질 census · 핀 시험 — 확인함(목록), 실제 실패는 미실행

1. `internal/app/engine/a163_judgement_pin_test.go:46-57` 렌더 해시 10 개(judge · judgeLadder · judgeRatchet · noteHeldProposal · quoteUsable · record ·
   refreshObservation · requiresFullJudgement · snapshotContext · stableObservationID). 후보(judge 안 overlay 호출)는 **`judge` 값**을 바꾼다 — 갱신 시
   이유 · 전후 렌더 diff 근거를 주석에 적는 선례(a189 L33-38, a217 의 `record` 갱신). a217 병합 뒤 `record` 기대값은 a217 값(`f7077b2d…`)이 된다.
   같은 파일의 금지 census(L239 · L255 · L265)는 `SourceTimestamp` · `SourceAgeReport` 출현을 센다 — 새 헬퍼가 이 둘을 안 읽으면 무관.
2. `internal/app/engine/a163_source_age_audit_test.go:33 · 37`(a163 행 = 끝에서 둘째) · `a208_floor_only_audit_test.go:32 · 36`(a208 행 = 마지막) —
   recordGateSettings 목록에 행을 덧붙이면 둘 다 깨짐. `a074_notification_audit_test.go` 는 「최소 개수」 만 봄(L146).
3. `internal/accountbudgetruntime/testdata/a166-wiring/shapes.json` — `internal/app/engine/engine.go||NewContext`(a197 audit 포함 본문 고정) ·
   `cmd/tossctl/engine_assembly.go||assembleEngine` 등. `exitwiring.go` 의 `Context.ExitObserver`(L319, 토글 배선 자리)는 **목록에 없음**.
   exitloop.go · exit_state.go · config 는 shapes 대상 아님(rg 0).
4. `internal/app/engine/a090_workingset_exits_test.go` — workingSet 의 `for _, p := range positions` 이탈 자리 · 표시 자리를 얼림(L46-60 · L157-).
   후보처럼 judge 만 고치면 무관, overlay 를 workingSet 에 두면 깨질 수 있음(관측가가 workingSet 시점엔 없어 후보 위치가 맞음).
5. `internal/journal/schema_test.go` — 표 목록(L82-190) · 색인 목록(L656-) · `SchemaVersion` 단언(L434-491). 선택지 (A) 면 v38 표 · 색인 추가.
   마이그레이션 시험 관례(migration_vNN_test.go)도 따라야 함.
6. ObserveOnce 구조 시험 — `a087_submit_structure_test.go:51-76`(Run 안 ObserveOnce→cycleComplete→Sleep 순서) · `a111_flat_exit_observation_test.go:1185-1240`
   (ObserveOnce 의 `MaxExitObservationCycle` 호출 0). 순회 뒤 호출 하나 추가는 둘 다 안 건드릴 것(추정).
7. gate ⑤ FLM: 기존 함수 본문 편집마다 번들 필요 — 후보 기준 `judge`(+ KR 판정을 breakEven 에 넣으면 `breakEven`), 설정 `mergeEngine`, 저장기
   `SaveEngineExitPolicy` · `LoadRawEngineExitPolicy`(exit_policy 키 선택 시), 배선 `Context.ExitObserver`, audit 자리(`recordGateSettings` 또는 `NewContext`),
   giveback 이면 `ObserveOnce`. 판정 경로(judge)는 High-risk → 변이 · 적대 리뷰 대상.
8. spec: `openspec/specs/exit-policy/spec.md:35 · 41-43 · 189` 기준선 합성식에 overlay 항 추가, `common-exit-policy/spec.md:45-47` 스냅숏 원칙의 보수 방향
   예외, HYBRID_50 러너 의미 변화(1차 Q6).

## 확인 못 한 것

- 위 모든 「추정」 은 시험 미실행 — 특히 E3 RATCHET 충돌과 그 관련 관찰(1.0R 교차 시 OFF 격리 가능성)은 RED 시험으로 먼저 잴 것.
- 새 AST 가 필요한 함수: `ExitObserver.requiresFullJudgement`(exitloop.go:1200) · `ExitObserver.breakEven`(L1062) · `ExitObserver.ObserveOnce`(L500) ·
  `exitpolicy.nextRatchetLine`(snapshot.go:353) · `exitpolicy.nextLadderLine`(snapshot.go:327) · `journal.validateJudgementSnapshot`(exit_snapshot.go:285) ·
  `journal.(*Journal).RefreshExitObservation` · `config.(*Service).SaveEngineExitPolicy` · `recordGateSettings`(interlock.go:774). 위 해당 주장은 손으로 읽은 것.
- 로그 보존 기간(선택지 B), obs 이벤트 목록 시험 유무, busy_timeout 값.
