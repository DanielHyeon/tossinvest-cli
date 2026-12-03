# a218 evidence 3차 — 사용자 결정(2026-12-03) 기준 AST 재확인

증거 수집만. 기준 트리 = `1ec901053`(origin/main `bad2ba5f5` = a217 종결 · 스키마 v37 을 병합한 커밋). 생산 코드 수정 없음.
AST 는 `ast-evidence/` 28 번들(1차 19 + 새 9)을 이 트리에서 다시 뽑았고 `branch-lines.txt` 를 재생성했다(명령은 `ast-evidence/commands.txt`
와 같은 방법 — `GOFLAGS=-trimpath` · 전용 `GOCACHE` 로 빌드한 `tools/logic-map`). 아래 Bn 은 모두 새 번들 번호다.
계좌 · 가격 · 포지션 데이터 없음. 시뮬레이션 숫자 결과는 이 문서에 적지 않는다(방법만).

사용자 결정(최종): 엔진 overlay 하한 · 모든 포지션/정책 · KR 만 · watermark 수익률 ≥ +1.2% 에서 floor = max(비용 포함 본전, watermark × 0.98) ·
토글 거짓 = 바이트 동일 · 기동 고정 · 설정 키는 `engine.exit_policy` 블록 밖 · ① RATCHET 은 다음 라인이 Partial 후보인 동안만 생략 ·
② floor < 현재가일 때만 올림 · ③ a150 기존 지연 수리(저장 baseline 이 이미 돌파면 보류 안 함) · ④ giveback 기록은 토글 ON 일 때만,
v38 동반 표, 판정 tx 밖, 실패가 판정을 막지 않음.

## 판정 요약

| 항목 | 판정 | 핵심 |
|---|---|---|
| 1차 대비 Bn 변화 | 확인함 | `recordExitJudgementTx` 만 번호 이동(a217 B25 삽입 → 1차 B25-B59 가 B26-B60). `record` 는 번호 같고 B2 이후 줄만 +2. 나머지 17 번들 동일 |
| E2 전체/refresh 갈림 | 확인함 | `requiresFullJudgement` B1 L1201 + L1204 반환식. overlay 가 올리면 저장 line 과 `sameExitOperationalLine` 이 거짓 → 전체 판정 |
| E3 「다음 라인이 Partial」 판별 | 확인함 + 순수 함수 실측 | `nextRatchetLine` B6 L382 · B7 L385 · B8-B10 L390-395. 술어 = taken = 0 ∧ BreakevenTriggerR ≤ r < PartialTriggerR, r 은 judge 에 있는 값만으로 계산됨 |
| ③ record B5 조건 · 입력 | 확인함 | B5 L1387 에 가격 조건 없음. 저장 baseline = `m.floorExpectedState.Baseline`, 관측가 = `snapshot.ObservedPrice` 가 그 자리에서 쓸 수 있음 |
| **새 발견 N1** | 확인함(코드 경로) · 시험 미실행 | **B5 보류 주기에 LADDER rung 승격이 겹치면 부분익절 · FinalTakeFull 이 지연이 아니라 소실됨** — 2차 E4 「부분익절 깨지지 않음」 과 어긋남 |
| **새 발견 N2** | 확인함(순수 함수 실측) | **OFF 에서도** RATCHET BREAKEVEN 단계 · taken = 0 에서 r 이 1.0R 을 넘는 주기에 B8 거부 → 격리 경로. ON 이면 그 주기가 영구 충돌 고리가 될 수 있음 |
| 시뮬레이션 ② 모델링 | 확인함(스크립트 논리) | KR · T = 1.2% 에서는 「켜는 순간 floor > 가격」 갈래에 닿지 않고, 무눌림 모형의 모든 상승에서 floor < 가격 — ② 는 근사에 이미 들어 있음. 열린 포지션의 「낡은 고점」 경우는 모형 밖 |

## 1. 병합 · AST 재생성

- `git merge origin/main`(rebase 아님) — 충돌 없음, 병합 커밋 `1ec901053`. a217 이 바꾼 대상 파일: `exitloop.go`(record 안 필드 2 줄),
  `exit_state.go`(`LifecycleVersion` 필드 · 기록 tx 의 version 비교), `exit_snapshot.go`(`OpenExitStateResults` 가 versioned SELECT 사용).
- Bn 변화(1차 `58d972c38` 대비, 기계 비교):
  - `journal--Journal.recordExitJudgementTx`: 분기 59 → 60. 새 B25 L496 `if judgement.LifecycleVersion != nil && *judgement.LifecycleVersion != lifecycleVersion`.
    1차 B25-B59 는 새 B26-B60. **2차 문서의 인용 환산**: 2차 B37 L539(floor 있으면 충돌) → 새 B38 L550, 2차 B38(격리) → 새 B39,
    2차 B58 L648(FloorReconciliation 결과) → 새 B59 L659, 2차 B12-B17 울타리는 번호 그대로(L448-464).
  - `engine--ExitObserver.record`: 분기 19 개 · 번호 동일. B2 이후 줄 +2(B5 L1385 → L1387, B6/B7 L1390 → L1392, B14 L1437 → L1439, B19 L1471 → L1473).
  - 나머지 17 번들(judge · judgeLadder · judgeRatchet · workingSet · openState · ladderFor · checkLadderPolicyStillFits · strategyProtectionMatchesExit ·
    exitpolicy 9 개)은 번호 · 줄 그대로(exitloop.go sha 만 바뀜).
- 새 번들 9 개: `ExitObserver.requiresFullJudgement`(1) · `ExitObserver.breakEven`(2) · `ExitObserver.ObserveOnce`(8) · `exitpolicy.nextRatchetLine`(11) ·
  `exitpolicy.nextLadderLine`(5) · `journal.validateJudgementSnapshot`(8) · `journal.(*Journal).RefreshExitObservation`(26) ·
  `config.(*Service).SaveEngineExitPolicy`(9) · `engine.recordGateSettings`(6). 괄호는 분기 수.

## 2. E2 — 전체 판정과 refresh 의 갈림 (확인함)

- `requiresFullJudgement`(exitloop.go:1200-1205) B1 L1201: `m.reJudge` · 스냅숏 상태 ≠ EVALUATED · 저장 스냅숏 nil 이면 전체. 아니면 L1204
  `snapshot.Changed || !journal.SameExitOperationalLine(m.state.Snapshot.Snapshot.Line, snapshot)`. floorExpectedState 는 조건에 없다(2차 주장 확인).
- overlay 는 `m.state.Baseline` 만 바꾸고 `m.state.Snapshot`(저장 line)은 그대로다(a150 선례 workingSet B31 L740-743 도 `state.Baseline` 만 바꿈).
  그래서 overlay 가 baseline 을 올린 주기에는 `ChangedFromState(m.state.HighWater, m.state.Baseline, …)`(judgeRatchet L1114 · judgeLadder L1180)의
  `Changed` 가 거짓일 수 있지만(입력 자체가 overlay 값), 저장 line 의 `CurrentProtection` 과 다르므로 L1204 둘째 항이 참 → 전체 판정(`record`).
  고점이 안 오른 「켜는 첫 주기」 도 같은 이유로 전체 판정이다.
- 정상 상태(이미 커밋된 floor 를 다시 계산해 같은 값): 저장 baseline = floor → ② · 「floor > 저장 baseline」 조건이 거짓 → overlay 없음 →
  저장 line 과 같음 → refresh 경로. 즉 overlay 는 floor 가 오르는 주기에만 전체 판정을 만든다.
- refresh 로 샌 경우의 방어: `RefreshExitObservation` B7 L63(orderable 거부) · B8 L76(`validateJudgementSnapshot`) · B23 L127
  (`sameExitOperationalLine(current.Effective.Line, request.Snapshot)` 거짓 → `ErrExitObservationConflict`). 엔진 `refreshObservation` 은 그 오류를
  `nil` 로 삼킨다(exitloop.go:1219-1221 — AST 번들 없음, 손으로 읽음). 지금 구조에서는 안 새므로 시험으로 고정할 가치만 있다(2차와 같음).
- `validateJudgementSnapshot`(exit_snapshot.go:285-317): B3 L298 기대 발의가 0 이면 발의 · 보류 사유 둘 다 금지(B4 L299), B5 L304 발의 nil 이면
  알려진 보류 사유만 허용(B6 L305), B8 L313 발의는 평가기 발의와 Action · Level 일치. **`ExpectedFloorState` 와 발의를 묶는 규칙은 없다** —
  floor 울타리가 있는 tx 에서 발의를 무장해도 이 검사는 통과한다(③ · N1 의 수리 여지).

## 3. E3 — 「다음 RATCHET 라인이 Partial」 판별 (확인함 + 실측)

- `nextRatchetLine`(snapshot.go:353-403): 후보 [HalfRisk, Breakeven, Partial, PartialLock, ProfitLock] 을 B4 L377 로 돈다.
  B6 L382 `index == 2 && taken.Sign() > 0` → Partial 건너뜀. B7 L385 `rMultiple.Cmp(trigger) >= 0` → 건너뜀. 첫 남는 후보의 보호선은 기본
  `decision.Baseline`(L389)이고, B9 L391(본전 후보 → `in.RealBreakeven`) · B10 L393(명시 보호선 R 식)만 덮어쓴다. **Partial 후보만 두 case 어디에도
  안 걸려 `NextProtection = decision.Baseline` 이 된다** → baseline 에 의존하는 다음 라인은 Partial 하나뿐(확인함).
- r 은 `decision.RMultiple` = (max(저장 HighWater, 관측가) − Entry) / (Entry − InitialStop)(EvaluateRatchet L370-374, `riskOf` ratchet.go:575-590).
  baseline 과 무관하다 → overlay 전에 계산 가능.
- **술어(정확)**: RATCHET 이고 `TakenRatioTotal = 0` 이고 `cfg.BreakevenTriggerR ≤ r < cfg.PartialTriggerR`(기본 0.8R ≤ r < 1.0R).
  judge 에서 쓸 수 있는 입력: `m.state.EntryPrice` · `InitialStop` · `HighWater` · `TakenRatioTotal`, `quote.Price`, `o.ratchet`(judgeRatchet 이 평가기에
  넘기는 같은 설정, L1104). 판정 위치는 judge B7 L1047 switch 의 default(B9 L1050, RATCHET) 쪽 — LADDER(B8 L1048)는 `nextLadderLine` 이 baseline 을
  입력으로 받지 않으므로(B1-B5 L329-343, 서명 `entry, active, policy`) 생략 대상 아님(확인함).
- 순수 함수 실측(스크래치 복사본 — `internal/exitpolicy` · `riskcalc` · `settingmeta` 비시험 파일을 HEAD `1ec901053` 에서 복사, 탐침 시험을
  `analysis/b8_probe_test.go.txt` 로 커밋 — `.go` 로 두면 `go test ./...` 가 openspec 디렉터리를 패키지로 잡으므로 확장자를 바꿈.
  재현: 그 세 디렉터리를 `go.mod`(`module github.com/JungHoonGhae/tossinvest-cli`) 아래 같은 경로로 복사하고 이 파일을 `internal/exitpolicy/zz_b8_probe_test.go` 로 둔 뒤
  `go test ./internal/exitpolicy -run TestProbe -v`). entry 100 · 초기 손절 90 · 본전 100.5 의 합성 값, `SelectRecoverySnapshot(saved, recomputed)`:

  | 경우 | B8 거부 |
  |---|---|
  | BREAKEVEN · taken 0 · r 0.9 → 0.95, overlay 로 baseline 상승 | **예** |
  | 같은 경우, overlay 없음(대조군) | 아니오 |
  | BREAKEVEN · taken 0 · 고점 그대로(켜는 첫 주기), overlay | **예** |
  | HALF_RISK(r 0.6), overlay | 아니오 |
  | PARTIAL_LOCK(r 1.5), overlay | 아니오 |
  | **OFF**: BREAKEVEN · taken 0 · r 0.9 → 1.05(1.0R 통과), overlay 없음 | **예** (N2) |
  | 같은 통과, taken > 0 | 아니오 |

  → ① 의 술어가 overlay 로 인한 B8 을 정확히 가른다(실측). 엔진 · 저널 수준 시험은 아님.
- 구현 선택지(Manager 결정):
  - (a) 술어를 judge 에 옮겨 적음 — `nextRatchetLine` 의 B6/B7 과 두 곳이 되어 갈라질 위험(옮겨 적은 코드는 양쪽을 다 못 박아야 함).
  - (b) exitpolicy 에 `nextRatchetLine` 과 후보 선택 루프를 공유하는 내보낸 술어를 둠 — 정본 하나. `nextRatchetLine` 본문 편집 = FLM 번들 · 평가기
    출력 바이트 불변 증명 필요.
  - (c) 행동 술어: overlay 한 스냅숏을 `exitpolicy.SelectRecoverySnapshot(저장 line, overlay 스냅숏)` 에 미리 넣어 거부되면 overlay 생략 — 순수 ·
    내보낸 함수, 평가기 편집 없음. 단 ① 보다 넓다: N2 의 통과 주기(overlay 와 무관하게 B8)도 생략하게 되는데, 그건 OFF 와 같은 결과라 오히려
    ① 의 의도(「overlay 가 B8 을 만들지 않게」)에 맞는다. 사용자 결정 문구와 다르므로 확인 필요.

## 4. ③ — record B5 의 조건과 쓸 수 있는 입력 (확인함)

- `record` B5 L1387 `if orderable && m.floorExpectedState != nil` → `orderable = false` · `ArmSuppressedReason = ArmSuppressedFloorReconciliation`
  (L1390-1391). 가격 · 발의 종류 조건 없음(2차 E1 확인). B6/B7 L1392(정리 갈래)보다 앞이라 취소도 안 보냄.
- 그 자리에서 쓸 수 있는 입력: `m.floorExpectedState`(`*journal.ExitState`, workingSet B31 L740-743 이 a150 상향 **전** 행을 복사 — `.Baseline` = 저장 baseline),
  `m.state.Baseline`(상향 뒤), `snapshot.ObservedPrice`(= 평가기에 넘긴 `quote.Price`, judgeRatchet L1097 · judgeLadder L1155), `snapshot.CurrentProtection`,
  `proposal`(L1343 `snapshot.ExecutableProposal()`), `isProtective(proposal)`(L1500-1502 — BASELINE_BREACH · LADDER_STOP).
- 저장 baseline 돌파 여부 = `riskcalc.CompareDecimal(snapshot.ObservedPrice, m.floorExpectedState.Baseline) < 0`. 평가기 돌파는 엄격 `<`
  (EvaluateRatchet L422 `observed.Cmp(baseline) < 0`, EvaluateLadder B25 L439) — 같은 경계.
- 돌파는 부분익절보다 먼저 판정된다(EvaluateRatchet 4단계가 5단계 앞, EvaluateLadder B25 L439 가 B27-B31 L453-466 앞). 따라서 「관측가 < 저장 baseline」 인
  주기의 발의는 언제나 보호 발의다.
- 저널은 floor 울타리 tx 에서 발의 무장을 막지 않는다 — `recordExitJudgementTx` B12-B17(울타리) · B49 L623 · B50 L625(발의 무장) · 결과 switch B58 L655
  (`Proposal != nil` → Armed 가 B59 FloorReconciliation 보다 먼저). 즉 ③ 은 엔진 B5 조건만 바꾸면 되고 저널 변경 없음(코드 경로).
- 주의 — 순서: B5 가 안 걸리면 전량 청산 발의는 B6/B7 정리 갈래(실제 취소 전송)를 **floor 커밋 tx 전에** 탄다. B5 의 주석 「Commit the admitted floor
  before touching any outstanding order」 가 지키던 순서가 이 경우에 풀린다. 울타리 충돌(B17) · 선택 충돌(B38) 이면 취소는 나갔는데 무장은 다음 주기 —
  OFF(a150 floor 없음)도 정리 → 기록 순서라 OFF 보다 나빠지지는 않음(추정, 시험 미실행).
- 사용자 결정 ② 와의 결합: floor < 관측가일 때만 올리므로 **a218 overlay 자신은 그 주기에 돌파를 만들 수 없다**. 「새로 올린 floor 때문에만 생긴 돌파」 는
  a150 admitted floor 에서만 생긴다. → B5 보류 조건을 「a150 상향 표지 있음 ∧ 관측가 ≥ 저장 baseline」 으로 두고, a218 overlay 는 울타리(ExpectedFloorState)만
  쓰고 보류 표지는 세우지 않는 구성이 결정 ③ 의 정확한 구현이다(아래 N1 도 같이 풀림). 현재 `managed` 에는 둘을 가르는 필드가 없다
  (exitloop.go:580 `floorExpectedState` 하나) — 필드 추가 시 workingSet 의 `managed` 리터럴(L746-750) 편집 → a090 census(`a090_workingset_exits_test.go`)
  영향 여부를 편집 전에 확인할 것.

## 5. 새 발견

### N1 — 보류 주기의 LADDER rung 승격은 부분익절을 잃는다 (확인함 — 코드 경로 · AST, 시험 미실행)

- `EvaluateLadder` B22 L420: rung 승격 상태는 발의 여부와 무관하게 `NextState.ActivatedRung = newIndex`. B27 L453: 승격이 없으면(`RungPromotedTo == NoRung`)
  부분익절 · FinalTakeFull 발의 없이 반환.
- `record` B5 L1387 보류 → B14 L1439 `if orderable` 거짓 → 발의 nil. 저널은 effective line(승격된 `ActiveRung`)을 그대로 커밋한다
  (`recordExitJudgementTx` L590-611 UPDATE `active_rung`, B49 L623 발의 무장 건너뜀). 다음 주기 입력의 `ActivatedRung` = newIndex → B22 거짓 → B27 반환.
  **그 rung 의 익절 발의는 다시 나오지 않는다.** B5 주석의 「A fresh observation retries」 는 매 주기 다시 판정되는 보호 발의(돌파)에만 맞다.
- RATCHET 부분익절은 다르다: `ratchetCandidate` L479 의 partial 플래그가 r(고점) 기준이고 EvaluateRatchet 5단계가 taken = 0 · pending 없음이면 매 주기
  다시 발의 → 한 주기 지연만.
- a218 영향: 2차 후보처럼 overlay 가 상승할 때마다 floorExpectedState 를 세우면, LADDER 는 **고점이 올라 rung 목표를 넘는 바로 그 주기**에 floor 도 오르므로
  (watermark × 0.98 이 저장 baseline 보다 높아짐) 보류가 체계적으로 겹친다 → 익절 소실이 드문 경우가 아니라 정상 경로. 2차 E4 의 「부분익절 · FinalTakeFull
  깨지지 않음」 은 평가기만 본 판정이었고 record B5 를 거치는 경로에서는 성립하지 않는다(2차와 모순 — 정정).
- a150 기존 경로에도 같은 기전이 있다(admitted floor 상향 주기 = 승격 주기일 때). 빈도는 낮다(상향은 보호 admission 직후 한 번). 시험 0
  (`a150_exit_protection_test.go` 에 floor 보류 + 승격 동시 시험 없음 — rg 로 `LadderPartial` 출현 L466 · L482 · L521 은 pending 보존 시험).
- 수리 방향(Manager 결정): §4 끝의 구성(보류 표지를 a150 상향에만, a218 은 울타리만). 또는 보류를 보호 발의에만 적용하고 익절 발의는 같은 tx 에서 무장.
  어느 쪽이든 RED 시험: 「floor 상향 주기 + rung 승격 → 익절 무장 1 건」.

### N2 — OFF 에서도 RATCHET 1.0R 통과 주기가 B8 로 거부된다 (확인함 — 순수 함수 실측, 엔진 수준 미실측)

- BREAKEVEN 단계(1.2R 미만) · taken = 0 에서 r 이 1.0R 을 넘으면 `nextRatchetLine` B7 L385 가 Partial 을 건너뛰어 NextTarget 이 entry+1.0R → entry+1.2R 로 바뀐다.
  단계는 같다(`compareRecoveryStage` 는 RatchetLevel 순위만 봄, recovery.go:295-315). → `SelectRecoverySnapshot` B8 L162 `ErrRecoveryIdentity` →
  `recordExitJudgementTx` B37 L549 → B38 L550 거짓(ExpectedFloorState 없음) → B39 **격리**(손절 포함 판정 중지, 알림 있음). 위 탐침의 OFF 행이 B8 거부를 실측.
- 2차 E3 의 「관련 관찰(추정)」 을 순수 함수 수준에서 확인. 엔진 · 저널 수준(실제 격리 행 생성)은 시험 미실행 — RED 로 먼저 잴 것.
- 노출: 이번 시뮬레이션 표본(닫힌 포지션)은 모두 HYBRID_50 LADDER 였고 제외 0 — 운영 RATCHET 거래 표본 없음. RATCHET 은 공통 정책이 비었을 때의 기본(2차 E3 (b)).
- a218 과의 상호작용: ① 술어를 이번 주기 r 로만 계산하면 통과 주기(r ≥ 1.0R)는 「다음 라인 PartialLock」 이라 overlay 가 적용되고 floorExpectedState 가 서므로,
  OFF 의 격리 대신 B38 `ErrExitObservationConflict`(커밋 없음)가 된다. 저장 line 이 안 바뀌므로 **다음 주기도 같은 충돌 — 영구 고리**(로그 한 줄, 경보 없음,
  RATCHET_PARTIAL 무장도 안 됨). 관측가가 floor 아래로 오면 ② 로 overlay 가 빠져 OFF 와 같은 격리. 회피: ① 술어를 「저장 r 또는 이번 r 이 Partial 구간」 으로 넓히거나
  §3 (c) 행동 술어. N2 자체(OFF 결함)는 a218 범위 밖 — 별도 change 결정 필요(High-risk, 복구 선택기).

## 6. 설정 · 기동 audit · giveback 자리 (확인함)

- `SaveEngineExitPolicy`(exit_policy_io.go:32-70): L33 `next := ExitPolicy{CommonPolicy: …}` 로 공통 정책만 담고, 파일 있음 경로는 `spliceExitPolicy`(L72-)가
  `engine.exit_policy` **값 범위만** 갈아끼움. 파일 없음 B4 L47 은 `DefaultFile()` 로 새로 씀(다른 키는 기본값 = 토글 거짓 = OFF). → 결정대로 키를 블록 밖
  (engine 최상위, a163/a197 선례)에 두면 콘솔 저장이 토글을 건드리지 않는다.
- `recordGateSettings`(interlock.go:774-850): B5 L844 `for _, c := range changes` · B6 L845 `RecordChange` — 목록 끝 추가 시 a163 · a208 audit 끝 위치 시험이 깨짐(2차 E8).
  a197 처럼 NewContext 안 별도 `RecordChange` 도 a166 shapes 대상(2차와 같음).
- `ObserveOnce`(exitloop.go:500-572): B5 L544 순회 · B8 L562 `judge` 뒤, L568 `reportSourceAge` → L570 `settleUnobserved`. ④ giveback 기록은 순회 뒤 한 번,
  판정 tx 밖 — `reportSourceAge` 와 같은 자리 · 같은 「토글 판단 · 패닉 격리는 함수 안」 관례가 맞다. 실패는 로그만(판정 지연 0).
- `breakEven`(exitloop.go:1062-1072): B1 L1064 `clock.ParseMarket` 실패 · B2 L1068 수량 0 이면 오류 → judge B6 L1042 에서 `alertRefused` 후 판정 없음(OFF 와 같음).
  KR 판별은 같은 `clock.ParseMarket(m.position.Market)` 값으로 할 수 있다.
- 비용 모형 상수(시뮬레이션 결과 아님, costs.go DefaultModel KR b 0.0010 · s 0.0040): 본전 = entry × 약 1.0050. floor = max(본전, W × 0.98) 이 본전보다 높아지는 것은
  watermark 가 약 entry × 1.0255 이상일 때부터 — +1.2% ~ +2.55% 구간의 floor 는 본전 그대로다.

## 7. 시뮬레이션 재실행 (방법만 — 숫자는 커밋 안 함)

- `analysis/trailing_floor_sim.py` 를 고치지 않고 한 번 실행(`python3 -I`, `file:<운영 저널>?mode=ro`, 저널은 한 번만 열음). 스크립트 격자에 T = 1.2% × W = 1.5 · 2.0 · 2.5% 가
  이미 들어 있어 한 번 실행으로 비교됨. KR 행만 읽음. 결과 숫자는 Manager 보고에만.
- ② 모델링: 스크립트의 「켜는 순간 floor > 가격 → 그 가격 전량」 갈래는 KR 본전(약 +0.50%) < 1 + T 라 T = 1.2% 에서 닿지 않음. 낙관 경계는 고점 h 의
  floor f(h) = max(본전, h(1 − W)) < h, 비관 경계는 f(1 + T) < 1 + T — 무눌림 모형의 모든 상승 시점에서 floor < 가격이므로 ② 는 이미 충족. 모형 밖: 토글을 켤 때
  이미 열린 포지션의 「낡은 고점」(2차 E4 경우 2) — ② 로 그때는 올리지 않음(강제 매도 없음).
- 모형 밖(정성): 실제 손절 청산의 미끄러짐을 floor 에서 빼므로, floor 가 본전인 구간에서 걸리면 비관 경계에서 소폭 손실로 분류된다(본전 하한 ≠ 손실 0).
  ① RATCHET 생략 · N1 은 모형에 없음(표본이 LADDER 뿐이고 익절은 실제 체결 이벤트로 셈).

## 확인 못 한 것

- 모든 판정은 시험 미실행(엔진 · 저널 수준). §3 탐침은 순수 함수 복사본 실측일 뿐이다. N1 · N2 · ③ 순서 주의는 RED 시험으로 먼저 잴 것.
- `refreshObservation`(exitloop.go:1206-1225) · `SameExitOperationalLine` 공개 래퍼 · a217 REAPPLY 가 overlay 로 올린 baseline 을 어떻게 다루는지(「보호선 max」 라 유지될
  것으로 추정)는 AST 번들 없음.
- 운영 저널의 RATCHET 열린 포지션 · 격리 행 존재 여부는 보지 않았다(저널 1 회 열기 제한 — 시뮬레이션에 씀).
