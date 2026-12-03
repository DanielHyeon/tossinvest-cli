# a217 증거 — 종목별 정책을 이미 열린 포지션에 재적용할 수 있는가

- 측정 순간: 2026-12-03, base `dace86eac447ef22c316957d14dc68519cd3e551`(= origin/main), worktree `/home/daniel/tossos-work/a217` 무수정 트리.
- 이 문서는 증거만 모은다. 설계 결정 · proposal 문장은 Manager 몫이다.
- 표기: **확인함** = 현재 소스 · AST · 명령 출력으로 직접 본 것. **추정** = 코드에서 유도했지만 실행 · 실측하지 않은 것. **확인 못 함** = 보지 못한 것.
- 분기 주장은 전부 `analysis/ast-evidence/*.ast.json`(tools/logic-map) 과, 그것을 기계적으로 소스 줄에 붙인
  `analysis/ast-evidence/branch-lines.txt` 의 Bn 번호를 근거로 한다(생성기 `branch_lines.py`, 명령 `commands.txt`).
  표기 `파일명 Bn` = 그 ast.json 의 n 번째 분기. 손으로 고른 분기 주장은 없다.
- CodeGraph: `codegraph --version` = **1.6.7**. 이 worktree 는 색인이 없어(`codegraph status` = Not initialized) init/sync 하지 않고
  primary checkout(같은 HEAD `dace86eac`)의 색인을 CLI 로 읽기만 했다(`codegraph callers <sym> -p .`). 그 색인은
  `position_policy_command.go` 를 a216 편집 전으로 보고 있어 줄 번호가 2 어긋난다(경고 줄 원문 포함, `analysis/codegraph-callers.txt`).
  MCP `codegraph_explore` 는 쓰지 않았다. CodeGraphContext: `not-applicable: CGC 미가동(2026-12-02)`. GBrain: 사용 안 함(Manager 지시).
- 선택 시험: 관련 63 개 PASS · 0 FAIL(`analysis/targeted-tests.txt`, 명령 포함). 전체 시험 · 게이트 · `make sdd-sync` 미실행.
- 금지 사항 준수: 운영 config · journal · audit · optimization-control.db · .env · 토큰 미열람, 운영 콘솔 미접속, 엔진 · 컨테이너 무조작, 코드 무수정.
  아래 수치 예는 전부 코드 표 · 시험 픽스처의 합성 값이다.

---

## Manager 가설 판정 — **맞음 (단, 두 가지를 보탠다)**

가설: 「종목별 관리의 OVERRIDE 는 `desired_policy_id` 만 바꾸고, 그 값은 READOPT 때만 읽힌다 — 열린 포지션의 실제 익절 · 보호선 판정은 바뀌지 않는다.」

- **맞음(확인함)**: OVERRIDE/INHERIT 는 `position_policy_lifecycles.desired_policy_id` 와 `position_policy_events` 감사 행만 쓴다(Q1).
  생산 코드에서 `desired_policy_id`/`DesiredPolicyID` 를 **판정 목적으로** 읽는 자리는 `PositionPolicyCommandService.prepare` 한 곳이고
  그 자리는 READOPT 갈래에서만 닿는다(Q2). 엔진 exit 루프는 `exit_states.policy_id`(개시 때 고정된 값)만 읽는다.
  시험 `TestPositionPolicyCommandsNeverRebindSavedExitSnapshot` 가 「OVERRIDE 뒤 exit_states 의 kind · id · version · digest · baseline · high_water 불변」을 고정한다.
- **보탬 1 — 엔진 진입 포지션에는 OVERRIDE 가 영원히 무효다(확인함)**: READOPT 는 외부 편입(adoption) provenance 에만 허용된다
  (`prepare` B3, `previewPositionPolicy` B17). 콘솔은 그런데도 MANAGED 인 모든 행에 OVERRIDE 버튼을 그린다
  (`handlePositionManagement` B21 — provenance 조건 없음). 다음 인스턴스는 새 position id 라 desired 가 이어지지도 않는다(Q2).
- **보탬 2 — READOPT 는 「정책 재적용」이 아니라 「초기화 후 재시작」이다(확인함)**: RELEASE(보호 공백) → READOPT 순서가 강제되고,
  READOPT 는 현재가로 t0 를 다시 잡아 high-water · rung · 부분익절 이력 · 보호선을 전부 버리며, **보호선을 이전보다 낮출 수 있다**(Q3).

---

## Q1. 포지션별 정책 지정 경로 전체

**화면 · 라우트(확인함)**
- `/optimization?category=position-management` 는 쓰기 표면이 아니다. 「전용 command 화면으로 분리」 안내와
  `/position-management` 링크만 그린다(`internal/console/optimization_view.go:229-230`, `internal/console/templates_optimization.go:161-165`).
- 실제 화면은 `/position-management`(`internal/console/console.go:839`, GET `session0(readOnly(handlePositionManagement))`),
  쓰기는 `/position-management/preview` · `/position-management/apply`(console.go:840-843). 격리 해제 라우트(847-850)는 정책을 바꾸지 않는다.

**명령 종류 — 넷뿐이다(확인함)**: `OVERRIDE` · `INHERIT` · `RELEASE` · `READOPT`
(`internal/positionpolicy/model.go:17-22`, DB CHECK `internal/journal/position_policy.go:43`). **EXCLUDE 라는 명령은 없다** —
제외(exclude)는 편입 설정 `engine.adoption.exclude_symbols`(config) 이고 이 명령 계열 밖이다(설정 · 상시 화면, operator-console spec:275).

**콘솔이 행마다 그리는 버튼(AST `console--Console.handlePositionManagement` B21/B24/B25, 소스 position_policy.go:323-334)**
- lifecycle status MANAGED → 「공통 정책 상속」(INHERIT) + 등록 공통 정책 3 개 각각의 OVERRIDE(BALANCED · RUNNER · HYBRID_50) — **provenance 무관**(B21).
  + 외부 편입이면 「자동관리 해제」(RELEASE, danger)(B24).
- RELEASED 이고 외부 편입이면 「새 generation 재편입」(READOPT, danger)(B25).

**호출 사슬(확인함, CodeGraph callers 로 대조 — `analysis/codegraph-callers.txt`)**
1. 콘솔 GET 이 행마다 HMAC 서명 opaque token 발급(`Console.policyAction`, position_policy.go:340-349).
2. POST preview → `handlePositionPolicyPreview`(AST B1-B5) → 엔진 RPC `PositionPolicies.Preview`
   (loopback transport, `internal/app/engine/position_policy_transport.go`) → `PositionPolicyCommandService.Preview`(position_policy_command.go:162-179)
   → `prepare`(서버 시각 덮어쓰기, READOPT 면 가격 관측) → `Journal.PreviewPositionPolicy` → `previewPositionPolicy`(쓰기 없음) → 1회용 capability 발급(`issueCapability`).
   RELEASE/READOPT 는 notBefore = +3 초(`issueCapability` L241-243), READOPT 는 15 초 신선도(`verifyCapability` L290-293).
3. POST apply → `handlePositionPolicyApply` → `PositionPolicyCommandService.Apply`(AST `engine--PositionPolicyCommandService.Apply`):
   B2 RELEASE/READOPT 는 확인 체크 없으면 거절(권한 미소비) · capability 소비 · B4 현재 상태 ≠ preview before 면 거절 ·
   `Journal.ApplyPositionPolicy` · B6 결과 ≠ preview after 면 거절.
4. `Journal.ApplyPositionPolicy`(AST `journal--Journal.ApplyPositionPolicy`) 한 트랜잭션:
   - B4 generation/version CAS, `previewPositionPolicy` 재평가(L138, 쓰기 tx 안).
   - **B6 READOPT** → `resetExitStateForReadoptTx`(**exit_states 를 다시 씀** — Q3) + 새 generation 의 `position_policy_lifecycles` INSERT.
   - **B9 version 0(첫 명령)** → `position_policy_lifecycles` INSERT. **B10 그 외** → `UPDATE … SET version,status,desired_policy_id,updated_at`.
   - `position_policy_events` INSERT(before_json · after_json · actor=LOCAL_OPERATOR · server reason)(L191-196), commit.

**명령별로 바뀌는 값 — `previewPositionPolicy` AST(journal--previewPositionPolicy)**
| 명령 | 갈래 | lifecycle 행 변화 | exit_states |
|---|---|---|---|
| OVERRIDE | B9, B10(MANAGED 아니면 거절) | `desired_policy_id = PolicyID`(L235) | 안 건드림 |
| INHERIT | B11, B12 | `desired_policy_id = ""`(NULL)(L240) | 안 건드림 |
| RELEASE | B13, B14(외부 편입 아니면 거절), B15 | `status = RELEASED`(L248) | 안 건드림(단 작업 집합에서 빠짐 — Q3) |
| READOPT | B16, B17(외부 편입), B18(RELEASED 아니면 거절) | generation+1, version 1, MANAGED, observed_at=now(L257-260) | **전부 재설정**(Q3) |
- 공통: B1 CAS, B2/B3 CLOSING 이거나 미체결 exit 가 있으면 **RELEASE/READOPT 만** 거절(OVERRIDE/INHERIT 는 통과), B4-B6 OPENING/OPEN/SCALING/CLOSING 외 상태 거절.
- OVERRIDE 의 PolicyID 는 등록 공통 정책 3 개만 허용(`Request.Validate` B4/B6 → `exitpolicy.CommonPolicyByID`). a208 편입 보호선 사본 ID 는 등록부 밖이라 OVERRIDE 로 고를 수 없다(확인함: `CommonPolicyByID` 는 commonPolicies 3 개만 순회, common_policy.go:94-102).

## Q2. 엔진이 열린 포지션의 정책을 어디서 · 언제 얻는가 / `desired_policy_id` 전수

**바인딩 시점 — exit state 개시 때 한 번(확인함)**
- 엔진 진입: `ExitObserver.openState`(AST `engine--ExitObserver.openState`) B5 승인된 strategy protection 의 정책(kind · id · identity)이 있으면 그것,
  B6/B7 없고 `opts.CommonPolicy`(엔진 기동 config)가 있으면 LADDER+그 ID, 둘 다 없으면 RATCHET(L819-824). → `Journal.OpenExitState` 가
  `exit_states.policy_kind · policy_id · policy_version · policy_digest` 에 INSERT(exit_state.go:178-186). 이미 있으면 B18 `ErrExitStateExists`.
- 외부 편입: `openState` B1 → `openAdoptedState` → `Journal.OpenAdoptedExitState` 가 **adoption 기록의 `exit_policy_id`** 로 개시(adoption.go:279-291,
  kind 는 `policyKindForID` B1: 빈 ID → RATCHET). 편입 기록의 ID 는 `adoptionExitPolicyID`(Q5).

**매 주기 읽기 — journal 행에서, 정책별 캐시 없음(확인함)**
- `ExitObserver.workingSet`(AST `engine--ExitObserver.workingSet`) 이 주기마다 `OpenExitStateResults` 로 exit_states 를 읽는다(exitloop.go:601).
  그 SELECT 는 `currentManagedExitLifecycle` 술어(apply_hook.go:599-609)로 **최신 lifecycle 이 MANAGED 이고 generation 이 일치하는 행만** 고른다.
- LADDER 판정의 정책은 `ladderFor`(AST `engine--ExitObserver.ladderFor`) 가 **행의 `state.PolicyID`** 로 해소: B1 빈 값/`default_v1` → 주입된 기본 표,
  아니면 `exitpolicy.CommonLadderForPosition(id, adopted)`. 이어 `checkLadderPolicyStillFits`(AST B2/B5)가 「저장된 rung 이 새 표에 없거나 그 rung 의 lock 이
  저장 baseline 보다 높으면」 거부(「rung table was replaced under a live position」). `EvaluateLadder` B2 는 상태의 PolicyID ≠ 정책 PolicyID 면 거부.
- 정책 identity 검증: `managedPolicyIdentity`(AST B1-B3) 가 행의 identity 를 검증하고, 실패하면 workingSet B27 이 그 세대를 격리(`legacy_policy_identity_unknown`).
- 엔진 진입 포지션은 추가로 workingSet B8: exit 행의 kind/identity/entry/stop 이 승인된 strategy protection 과 다르면
  (`strategyProtectionMatchesExit`, strategy_protection.go:9-13) 오류 + `ReconcileStrategyProtection` 래치(신규 진입 차단) + 경보.
  → **엔진 진입 포지션의 exit_states 정책을 바꾸면 이 검사가 그 포지션을 「불일치」로 잡는다(추정 — 코드 경로, 실행 안 함).**
- 결론: 엔진이 쓰는 정책은 **`exit_states.policy_id`(+version/digest) 이고 개시 뒤 불변**이다. 공통 정책 · desired 어느 쪽도 열린 행을 다시 해석하지 않는다.
  시험 `TestStoredPolicyWinsOverLaterObserverCommonPolicy`(common_policy_test.go:26) · `TestPositionPolicyCommandsNeverRebindSavedExitSnapshot`(position_policy_test.go:369).

**`desired_policy_id` / `DesiredPolicyID` 를 읽는 모든 자리(rg 전수, openspec 제외; CodeGraph callers 대조)**
| 자리 | 종류 | 판정에 쓰이나 |
|---|---|---|
| `internal/journal/position_policy.go:30` | 스키마 v12 열 | — |
| position_policy.go:150-163 | ApplyPositionPolicy INSERT/UPDATE (쓰기) | — |
| position_policy.go:235, 240 | previewPositionPolicy OVERRIDE/INHERIT (쓰기 값 결정) | — |
| position_policy.go:289, 320 | `positionPolicySelect` · `scanPositionPolicyScope` B3 (State 로 읽기) | 아니오 — 표시 · 명령용 State |
| `internal/positionpolicy/model.go:81, 112, 115` | State 필드 · `DesiredLabel` B1 | 아니오 — 표시 문구 |
| `internal/console/templates_position_policy.go:65, 88, 89` | `{{.State.DesiredLabel}}` 등 (CodeGraph callers 는 템플릿 호출을 못 봄 — rg 로만 보임) | 아니오 — 화면 |
| **`internal/app/engine/position_policy_command.go:361`** | `prepare` — B1 에서 RELEASE/READOPT 외는 L313 에서 이미 반환, B4 RELEASE 는 L323 반환 → **READOPT 만 L361 에 닿음**, B14 빈 값이면 엔진 기동 공통 정책 | **예 — READOPT 의 새 정책 ID** |
| 시험 4 파일(a166_engine_poll_readopt_test.go, position_policy_command_test.go, console/position_policy_test.go, journal/position_policy_test.go) | 시험 | — |
- 다른 생산 소비자 없음: HTTP API(`cmd/tossctl/httpapi_reader.go:136`)는 `PositionPolicies` 를 읽어 노출만 하고 명령을 내지 않는다. CLI 명령 없음
  (`ActionOverride`/`ActionReadopt` 생산 사용처는 console/position_policy.go 와 position_policy_command.go 뿐 — rg).
- **새 인스턴스로 이어지지 않음(확인함)**: position id 는 `PositionID(account, market, symbol, seq)`(position_projection.go:348)로 인스턴스마다 다르고
  lifecycle 키는 `(position_id, adoption_generation)` 이므로, 청산 후 재매수 인스턴스는 desired 를 물려받지 않는다.
- 판정: **「READOPT 에서만 읽힌다」는 맞다.**

## Q3. READOPT — 무엇이고 언제 · 상태를 어떻게 다루는가 · 보호선 하향 경로

**트리거(확인함)**: 사람 명령뿐. 자동 READOPT 경로 없음(`ActionReadopt` 생산 사용처 rg 전수 = 콘솔 버튼 · 명령 서비스 · 모델).
전제 조건: 외부 편입 provenance(`prepare` B3, `previewPositionPolicy` B17) · 직전 lifecycle 이 RELEASED(B18) · 미체결 exit/CLOSING 아님(B2/B3) ·
3 초 지연 + 체크박스(`Apply` B2) · 15 초 신선도. **즉 READOPT 앞에는 반드시 RELEASE 가 있다.**

**RELEASE 동안(확인함 + 추정)**: RELEASE 는 exit_states 를 안 건드리지만 lifecycle 이 RELEASED 가 되어 `currentManagedExitLifecycle` 술어에서 빠진다
(시험 `TestPositionPolicyReleaseRemovesExactGenerationFromWorkingSet`). 엔진 workingSet 에서는 B14 `!ok` → `openState` → `OpenExitState` B18
`ErrExitStateExists` → 빈 상태 → B17 continue(「completed」 취급). 콘솔 preview 문구도 「현재 generation을 exit observer 대상에서 제거한다」.
→ **RELEASED 인 동안 엔진의 손절 판정은 없다(추정: 경로는 AST 로 열거했으나 엔진 주기 단위 시험은 찾지 못함).**
Preview 의 `ProtectionGap` = RELEASE 일 때 참(position_policy.go:270). 브로커 측 보호 주문(a100/a105 배선)이 RELEASE 때 어떻게 되는지는 **확인 못 함**.

**READOPT 가 만드는 새 상태(확인함 — `prepare` + `resetExitStateForReadoptTx`)**
- t0 관측가: 엔진이 공식 시세를 직접 읽음(`prepare` B6/B7 retrier 경유, B10 양수 Last, B11 없으면 거절).
- 합성 손절: `SyntheticStop(관측가, adoption.DefaultStopPct)` — 엔진 **기동 시점** config 값, B12 검증 실패면 0.05(L353-356).
- 정책: `prepare` B14 — desired 가 있으면 그것, 없으면 엔진 기동 공통 정책. `previewPositionPolicy` B19 — 그래도 빈 값이면 effective 표시 RATCHET.
  `resetExitStateForReadoptTx` 는 `policyKindForID`(빈 ID → RATCHET) + `seedPolicyIdentity(kind, id, adopted=true)` 로 identity 를 정함.
- `UPDATE exit_states SET …`(apply_hook.go:727-737): `entry_price = 관측가`, `initial_stop = baseline_price = 합성 손절`, `high_water = 관측가`,
  `ratchet_level = 개시 레벨`, **`active_rung = NULL`, `taken_ratio_total = '0'`**, pending 3 열 NULL, `completed = 0`, snapshot/decision/observation/next_* 열 NULL,
  `effective_snapshot_json = NULL`, `lifecycle_generation = 새 generation`. 같은 tx 에 `READOPTED` exit 이벤트.
- 함수 주석(apply_hook.go:704-708): 「No old watermark, rung, taken ratio, proposal, or evaluated snapshot is carried into the new lifecycle.」
- **초기화한다 — 이어받지 않는다.** high-water · 도달 rung · 이미 한 부분익절 비율 · 현재 보호선 모두 버려진다.

**보호선이 내려갈 수 있는 경로 — 있다(확인함)**
- `resetExitStateForReadoptTx` 의 분기는 6 개이고 전부 오류 · 영향 행 검사다(AST B1 개시 계산 실패, B2 positions 읽기, B3 identity, B4 UPDATE 오류, B5 RowsAffected 오류,
  B6 영향 행 ≠ 1). **이전 baseline/ratchet_level 과 새 합성 손절을 비교하는 분기가 없다.** `prepare`(B1-B14) 에도 없다.
- 시험이 그 하향을 고정한다: `TestPositionPolicyReadoptResetsExitStateAtFreshT0`(position_policy_test.go:202-237) — 픽스처 baseline `71000` · high_water `75000` ·
  active_rung 1 · taken 0.5 에서 READOPT 뒤 `Baseline = 68400`, `HighWater = 72000`, `ActiveRung = NoRung`, `TakenRatioTotal = "0"` 를 요구한다(합성 값).
- spec 도 명시적으로 허용한다: exit-policy spec:493-495 「운영자 재편입(`positionpolicy.ActionReadopt` → reset)은 이 요구 밖이다 … 손절을 새 관측의 합성 손절로
  다시 세우는 — 따라서 낮출 수 있는 — 명시적 사람 행위다. 그 하향에 승인 · audit 를 물릴지는 이 요구가 정하지 않는다.」 Scenario 506-508.
- 자동 경로(판정 · 복구)는 반대로 baseline 을 못 내린다: `EvaluateLadder` 는 `ComputeProtectedStop` 로 「never below the input's」(ladder.go:256, 시험
  `TestTheLadderIsMonotoneToo` · `TestTripleMonotoneProperty`), 복구는 exit-policy spec:237-245 「복구된 기준선은 낮아질 수 없다」.

## Q4. 정책별 상태 표현과 진행 상태 이전 가능성

**상태 열(확인함)**: 한 행에 kind 하나(`OpenExitState` B3: RATCHET 아니면 LADDER, 그 외 거부).
- RATCHET: `ratchet_level`(HALF_RISK · BREAKEVEN · PARTIAL_LOCK · PROFIT_LOCK — **R 배수 기준**, ratchet.go:5-15), +1.0R 에서 40% 부분익절 **포지션당 1 회**
  (`taken_ratio_total > 0` 이면 억제, ratchet.go:28-33, snapshot.go:382 `index == 2 && taken.Sign() > 0`). `active_rung` 은 쓰지 않음.
- LADDER: `active_rung` = **그 정책 rung 배열의 인덱스**, rung 목표 · lock 은 **entry 대비 %**(`lockPrice` = entry × (1 + StopPct/100), ladder.go:503-509;
  `percentOf` ladder.go:514). `taken_ratio_total` = 누적 체결 비율(fill 때 이동, ladder.go:214-224). 주문 수량은 **현재 잔량 × rung 비율**(`EvaluateLadderSnapshot` B9 L138-139 `ProjectWholeShares(quantity, ratio)`).
- 정책 표(common_policy.go:33-71, 코드 원문):

| 정책 | rung0 | rung1 | rung2 | rung3 | 기타 |
|---|---|---|---|---|---|
| BALANCED | 1.5% / lock 0 / 0 | 2.5% / 1.0 / 0.25 | 4.0% / 2.0 / 0.25 | 6.0% / 3.5 / 1.0 | FinalTakeFull |
| RUNNER | 2.5% / 0 / 0 | 4.5% / 2.0 / 0.15 | 7.0% / 3.5 / 0 | 999% / 5.0 / 0 | 편입이면 부분 0(`CommonLadderForPosition` B3) |
| HYBRID_50 | 1.8% / 0 / 0 | 3.0% / 1.2 / 0.25 | 4.8% / 2.5 / 1/3 | 6.5% / 3.8 / 0 | RunnerTrailPct 6.5 |
| HYBRID_50 편입 사본(a208) | HYBRID_50 과 같은 트리거 · lock · trail, 부분 0 | | | | 편입 전용 |

**의미가 정책마다 다르다 → 열을 그대로 둔 채 정책 ID 만 바꾸면 충돌한다(확인함: 가드 존재 / 예: 코드 표에서 손계산)**
- 같은 `active_rung` 숫자가 정책마다 다른 목표 · lock 을 가리킨다. 가드: `EvaluateLadder` B2(상태 PolicyID ≠ 정책 → 거부, 시험 `TestAStateFromAnotherPolicyIsRefused`),
  B11(rung 범위 밖 거부), `checkLadderPolicyStillFits` B2/B5(시험 `TestARungTableSwappedUnderALivePositionIsRefused` · `TestARungTableShorterThanTheStoredIndexIsRefused`).
- 예 A(손계산, 합성 entry 10000): BALANCED 에서 high-water +4.2% → `active_rung = 2`, baseline = 10200(4.0% rung 의 lock 2.0%), rung1 · rung2 부분익절 체결로 taken 0.5.
  - 열을 둔 채 HYBRID_50 로 바꾸면: HYBRID_50 rung2 는 목표 4.8%(미도달)인데 인덱스 2 가 「도달」로 남고, 그 lock 2.5% = 10250 > baseline 10200
    → `checkLadderPolicyStillFits` B5 가 거부(판정 정지).
  - rung 을 high-water 로 다시 계산하면: HYBRID_50 에서 +4.2% 가 도달한 최고 rung 은 rung1(3.0%, lock 1.2% = 10120). **새 표만으로 보호선을 계산하면
    10200 → 10120 으로 내려간다** — 기존 baseline 과의 max 를 지켜야 한다(자동 경로의 단조 규칙 방향).
  - 부분익절: BALANCED 로 이미 50% 를 팔았는데 HYBRID_50 는 rung1 25% · rung2 1/3 를 기대한다. 이미 판 것을 어떻게 셀지(초과분 무시? 남은 rung 부분 생략?)의 규칙이 코드에 없다.
- 예 B: RATCHET → LADDER 는 상태 열 자체가 다르다(R 기준 `ratchet_level` ↔ % 기준 `active_rung`). 대응 표가 코드에 없다.
- 예 C: BALANCED → RUNNER(편입) 는 이후 부분익절이 없어 추가 매도 충돌은 없지만, 이미 판 비율은 되돌릴 수 없다. RUNNER 는 lock 이 더 늦게 오르므로
  같은 high-water 에서 새 표의 보호선이 더 낮을 수 있다(예 A 와 같은 하향 문제).
- 엔진 진입 포지션은 exit 정책을 바꾸면 workingSet B8 `strategyProtectionMatchesExit` 불일치로 래치된다(Q2) — 승인된 strategy protection 스냅숏까지 함께 바꾸는
  경로가 필요하다(추정).
- 결론: **진행 상태를 새 정책으로 「옮기는」 코드는 없다.** 현재 가능한 것은 READOPT(전부 버리고 재시작)뿐이다.

## Q5. 편입 포지션 vs 엔진 진입 포지션 · floor-only(a208)

| | 엔진 진입 | 외부 편입(adoption) |
|---|---|---|
| provenance(`ClassifyProvenance`) | ENGINE_ENTRY → EXIT_ONLY | EXTERNAL_ADOPTION → EXTERNAL_LIFECYCLE (둘 다면 AMBIGUOUS → EXIT_ONLY) |
| 개시 정책 원천 | 승인된 strategy protection 스냅숏, 없으면 엔진 기동 공통 정책, 없으면 RATCHET(`openState` B5-B7) | 편입 기록 `exit_policy_id`(`OpenAdoptedExitState`) |
| t0 | 진입 결정의 limit · stop | 편입 관측가 · 합성 손절 |
| OVERRIDE/INHERIT | 받아들여 기록되지만 **효과 없음**(READOPT 불가) | 기록되고 **READOPT 때만** 효과 |
| RELEASE/READOPT | 거부(`prepare` B3, `previewPositionPolicy` B14/B17) | 허용 |
| 매 주기 추가 검사 | strategy protection 일치(workingSet B8) | 없음(workingSet B7 `!p.Adopted()` 갈래 밖) |
- floor-only(확인함): `adoptionExitPolicyID`(AST B1) — `adoptionFloorOnlyPolicy` B1 이 `FloorOnlyExit` 거짓이면 사본 없음 → 공통 정책 그대로; 참이고
  공통 정책에 사본이 있으면(HYBRID_50 만, a208_adopted_floor_only.go:30-33) 사본 ID 를 편입 기록에 씀(adoption.go:392). 사본 의미는
  `CommonLadderForPosition` B1 에서 해소(편입이 아니면 `adoptedFloorOnlyIdentity` 가 거부).
- **READOPT 는 floor-only 를 따르지 않는다(확인함)**: `prepare` B14 의 대체값은 `s.commonPolicy`(엔진 기동 공통 정책) 이지 `adoptionExitPolicyID` 가 아니다.
  desired 로도 사본을 고를 수 없다(`Request.Validate` B6 는 등록 3 개만). → floor-only 로 편입된 HYBRID_50 포지션을 READOPT 하면 **부분익절이 있는 원본
  HYBRID_50** 으로 다시 열린다. spec 이 이를 명시: exit-policy spec:1102 「운영자 재편입(READOPT)의 정책 선택은 이 토글을 따르지 않는다(SHALL NOT — 별도 change 범위).」
- 단계 (3)「직접 산 종목만 · 비상 손절만」과의 관계(추정): 현재 「부분익절 없음」은 RUNNER-편입 사본과 HYBRID_50 floor-only 사본 두 가지뿐이고 둘 다 보호선 승격(lock ·
  trail)은 한다. 「보호선 승격 없이 손절만」인 정책 ID 는 등록부에 없다.

## Q6. 현재 spec 이 열린 포지션 정책 변경에 대해 말하는 것(인용)

- common-exit-policy spec:45-51 「활성 포지션은 정책을 스냅샷한다 … 공통값 변경만으로 활성 포지션을 다른 정책으로 재해석해서는 안 된다 (SHALL NOT).」
  Scenario 49-51 「그 포지션은 BALANCED를 계속 사용하고 새로 열리는 exit state만 HYBRID_50을 사용한다」.
- common-exit-policy spec:72 「공통 정책의 조회·저장은 … 기존 포지션 rebind를 수행해서는 안 된다 (MUST NOT).」
- exit-policy spec:255-260 「전역 정책 변경은 활성 포지션을 재해석하지 않는다 … 기존 exit state의 policy ID/version을 변경해서는 안 된다 (MUST NOT).」
- exit-policy spec:390-392 「exit 관측 루프는 LADDER 포지션마다 저장된 policy ID로 등록 정책을 해석하고, observer 전역 공통표로 … 재해석해서는 안 된다 (SHALL NOT).」
- exit-policy spec:237-241 「복구된 기준선은 낮아질 수 없다 … protection/high-water 비교는 같은 policy digest 안에서만 허용 … rung과 next target/protection은 선택된
  immutable policy에서 파생 … digest가 다르면 … 격리해야 한다 (SHALL).」 → 정책을 바꾸는 순간 digest 가 바뀌므로 복구 비교 규칙과 충돌한다(추정).
- exit-policy spec:491-508 READOPT 는 손절 하향 금지 요구 「밖」(Q3 인용).
- exit-policy spec:1102 floor-only 이후 변경은 이미 편입된 포지션의 정책을 바꾸면 안 됨(SHALL NOT), READOPT 는 토글 무관(별도 change 범위).
- position-exit-policy-management spec:17-26 「re-adopt는 새 generation과 새 관측 t0를 만들어야 한다 (MUST)」, Scenario 「과거 high-water/rung을 재사용하지 않고 새 generation으로 시작한다」.
- position-exit-policy-management spec:9-11 「정상 override — 새 policy snapshot과 … audit가 한 transaction에 기록된다」 — **문구 모호**: 코드는 exit snapshot 이 아니라
  lifecycle desired 만 쓴다(시험이 exit snapshot 불변을 고정). 「policy snapshot」을 lifecycle 행으로 읽어야 코드와 맞는다.
- operator-console spec:377-382 「override/release/re-adopt 전 … 현재 정책·기본 정책·실효 정책·다음 정책·적용 generation과 적용 시점/restart 필요 여부를 표시 …
  기존 포지션 재해석 여부와 LIVE toggle이 바뀌지 않음을 승인 전에 표시한다」.
- operator-console spec:394-397 「한 종목에 override가 없다 → 기본값과 실효값은 `공통 정책 상속`으로 표시」 — 코드는 실효값에 저장 snapshot ID(예: BALANCED)를 보인다(Q7).
- a044 design.md:22 「5. 기존 포지션 일괄 rebind는 별도 명시 작업 없이는 금지한다.」(archive, 결정 기록) · proposal.md:12 「기존 포지션 불변성을 함께 유지」.
- **「신규 포지션만」 「immutable」 계열 금지 문구는 있다** — 단 대상은 「공통값 변경」「전역 정책 변경」「일괄 rebind」이다. **운영자의 종목별 명시 재적용을 금지하는
  SHALL NOT 문구는 찾지 못했다**(rg `rebind|재해석|override|desired_policy|재편입|readopt` over specs). a044 결정 5 는 「별도 명시 작업」을 열어 두었다.

## Q7. 콘솔 종목별 관리 UI 가 운영자에게 보여 주는 것(코드 · 템플릿만)

- 행 열(templates_position_policy.go:57-75): 계좌 · 종목, generation/version, 관리 상태 · lifecycle status · provenance · eligibility, **desired/effective**:
  `{{.State.DesiredLabel}}` + `effective {{.State.EffectiveLabel}}`, exit 줄(현재 보호선 · 다음 익절 · 다음 보호선 · 관측가 · 고점).
- desired = lifecycle 의 `desired_policy_id`(`DesiredLabel` B1: 빈 값 → 「공통 정책 상속」). effective = `exit_states.policy_id`
  (`scanPositionPolicyScope` L306, B4 RELEASED 면 빈 값) — `EffectiveLabel` B1: 빈 값 → 「공통 정책 상속」.
  → **지정값과 실제 적용값을 구분해 보인다(확인함).** 섹션 문구: 「desired는 generation별 override · effective는 저장된 exit snapshot이다. 적용 시점: 다음 adoption generation부터」
  (templates_position_policy.go:49-50, `Descriptor().ApplyTiming` model.go:265).
- OVERRIDE/INHERIT preview 의 「적용 효과」: 「기존 exit snapshot과 LIVE toggle은 변경하지 않는다.」, 「restart 불필요」(templates_position_policy.go:91-92).
- 오해 소지(확인함: 코드 경로):
  1. 엔진 진입 포지션에도 OVERRIDE 버튼이 있고(B21) 「다음 adoption generation부터」라고 안내하지만, 그 포지션에는 다음 generation 이 올 수 없다(READOPT 불가).
     desired 가 effective 와 영원히 다른 채로 남는다.
  2. `EffectiveLabel` 의 빈 값 대체 문구가 「공통 정책 상속」이다. 빈 값은 (a) RELEASED, (b) exit state 없음, (c) policy_id 가 NULL 인 legacy 행
     (legacy LADDER NULL 은 `default_v1` BALANCED 의미 — common-exit-policy spec:52-54) 일 때 나온다 — 어느 경우도 「공통 정책을 상속 중」은 아니다.
     시험 `TestUnsetDesiredAndEffectiveLabelsBothExplainInheritance`(model_test.go:29-34)가 이 문구를 고정한다.
  3. `/optimization?category=position-management` 는 「현재 포지션 상속·override·release 상태 보기」 링크만 있다(읽기 전용 안내).

## Q8. 엔진 재기동 없이 열린 포지션 정책을 바꾸는 seam

- **정책을 바꾸면서 진행 상태를 보존하는 seam 은 없다(확인함).** `resetExitStateForReadoptTx` 주석: 「the only reset writer for the four guarded execution-time
  columns」(apply_hook.go:704). exit_states 의 policy 열을 다시 쓰는 생산 경로는 `OpenExitState`(INSERT, 개시 때)와 READOPT 리셋뿐이다(rg `policy_kind=?,policy_id=?`).
  관측 갱신(exit_observation_refresh.go:138) · 판정(exit_state.go:592)은 같은 identity 를 다시 쓰는 경로이고 다른 정책으로 바꾸지 않는다(추정 — 그 함수들의 AST 는 만들지 않음).
- **있는 것**: 엔진 프로세스 안의 `PositionPolicyCommandService`(cmd/tossctl/engine.go:287 에서 생성, 엔진 journal 핸들 재사용) — 재기동 없이 RELEASE → READOPT 가능.
  단 외부 편입만 · 보호 공백 · 초기화 · 하향 가능(Q3).
- **동시성 처리(확인함)**:
  - 명령끼리: 서비스 `mu`(Preview/Apply/List 직렬화, position_policy_command.go:163,183), 1회용 capability, `Apply` B4(현재 = preview before) · B6(결과 = preview after),
    journal CAS(`ApplyPositionPolicy` B4, UPDATE 의 `WHERE … version=?` + B12 영향 행 ≠ 1 → mismatch, B14 unique 위반 → mismatch). 시험 `TestPositionPolicyConcurrentCASCommitsExactlyOneWinner`.
  - 명령 ↔ exit 루프: `mu` 는 exit 루프와 공유되지 않는다(서비스 필드). 경합은 SQLite 트랜잭션과 다음 검사로 막는다 —
    (1) RELEASE/READOPT 는 쓰기 tx 안 `previewPositionPolicy` B2/B3 로 미체결 exit/CLOSING 이면 거부(시험 `TestPositionPolicyReleaseRejectsPendingExitWithoutMutation`);
    (2) 리셋 UPDATE 는 `WHERE completed=0` + B6 영향 행 1 검사;
    (3) 판정 기록 `recordExitJudgementTx` B20(판정이 들고 온 lifecycle generation ≠ 현재 exit generation → `ErrExitLifecycleStale`) · B24(최신 lifecycle 이 MANAGED 아니거나
    generation 다르면 거부) — READOPT/RELEASE 뒤 늦게 도착한 옛 세대 판정을 거부. 시험 `TestLateOldGenerationJudgementIsQuarantined`.
  - OVERRIDE/INHERIT 은 exit_states 를 안 건드리므로 exit 루프와 경합할 대상이 없다(B2/B3 도 OVERRIDE/INHERIT 은 통과시킴).
- 엔진 쪽 정책 캐시: exit 루프는 주기마다 행을 다시 읽고 `ladderFor` 가 행의 PolicyID 로 해소하므로, exit_states 를 tx 로 바꾸면 다음 주기부터 반영된다(추정 — READOPT 가
  재기동 없이 반영된다는 것은 journal 시험 `TestPositionPolicyReadoptResetsExitStateAtFreshT0` 의 `OpenExitStates` 결과로만 확인, 엔진 주기 단위 시험은 찾지 못함).

## Q9. 관련 기존 시험과 고정하는 불변식(선택 실행 63 PASS · `analysis/targeted-tests.txt`)

| 시험 | 파일:줄 | 고정하는 것 |
|---|---|---|
| TestPositionPolicyCommandsNeverRebindSavedExitSnapshot | internal/journal/position_policy_test.go:369 | OVERRIDE 뒤 exit_states 정책 · baseline · high_water 불변 |
| TestPositionPolicyOverrideCASAndAuditAreAtomic | :72 | lifecycle + audit 원자성 |
| TestPositionPolicyReleaseRejectsPendingExitWithoutMutation | :116 | 미체결 exit 중 RELEASE 거부 |
| TestPositionPolicyReleaseAndReadoptCreateFreshGeneration | :128 | READOPT = generation+1 |
| TestPositionPolicyReleaseRemovesExactGenerationFromWorkingSet | :184 | RELEASED 는 작업 집합에서 빠짐 |
| **TestPositionPolicyReadoptResetsExitStateAtFreshT0** | :202 | READOPT 가 high-water · rung · taken · baseline 을 새 t0 로 **초기화(하향 포함)** |
| TestPositionPolicyReleaseAndReadoptRequireExternalAdoptionAtJournalBoundary | :239 | 엔진 진입 포지션 RELEASE/READOPT 거부 |
| TestReadoptedGenerationFillAndCompletionEventsStayGenerationTwo | :264 | 재편입 뒤 이벤트 generation |
| TestLateOldGenerationJudgementIsQuarantined | :326 | 옛 세대 판정 거부 |
| TestPositionPolicyConcurrentCASCommitsExactlyOneWinner | :418 | CAS 단일 승자 |
| TestPositionPolicyLifecycleAndAuditRollbackTogetherOnInjectedCrashPoint | :458 | crash 시 함께 롤백 |
| TestPositionPolicyServiceDerivesReadoptObservationInsideEngine | internal/app/engine/position_policy_command_test.go:127 | t0 · 손절은 엔진이 관측 · 계산 |
| TestPositionPolicyServiceRequiresExternalAdoptedProvenanceForLifecycleActions | :472 | 서비스 계층 provenance 검사 |
| TestPositionPolicyDangerousCapabilityRequiresServerSideConfirmation · TestReadoptCapabilityHasShortFreshnessAndRejectsClockRollback | :217, :253 | 3 초 · 체크 · 15 초 신선도 |
| TestA166ReadoptSharesEnginePriceHint | internal/app/engine/a166_engine_poll_readopt_test.go:34 | READOPT 가격 읽기의 rate 예산 |
| TestStoredPolicyWinsOverLaterObserverCommonPolicy · TestNewSelfOpenedStateSnapshotsTheObserverCommonPolicy | internal/app/engine/common_policy_test.go:26, :12 | 저장 정책 우선 / 개시 때 공통 정책 스냅숏 |
| TestARungTableSwappedUnderALivePositionIsRefused · TestARungTableShorterThanTheStoredIndexIsRefused | internal/app/engine/exitloop_test.go:1076, :1119 | 살아 있는 포지션의 rung 표 교체 거부 |
| TestAStateFromAnotherPolicyIsRefused | internal/exitpolicy/ladder_test.go:268 | 상태 PolicyID ≠ 정책 거부 |
| TestTheLadderIsMonotoneToo · TestTripleMonotoneProperty | ladder_test.go:601 · ratchet_test.go:572 | 자동 경로 baseline · high-water · rung 단조 |
| TestLadderExitStateSnapshotsItsPolicyID · TestLegacyLadderNullPolicyReadsAsDefaultV1 · TestAdoptionPolicySnapshotSurvivesUntilExitStateRecovery | internal/journal/policy_snapshot_test.go:10, :30, :56 | 개시 스냅숏 · legacy NULL 의미 · 편입 기록 정책 복구 |
| TestA208FloorOnlyCopy* (3) | internal/exitpolicy/a208_adopted_floor_only_test.go:15, :54, :91 | 사본은 편입 전용 · 선택 불가 |
| TestPositionPolicyPreviewExplainsReleaseAndFreshReadoptSemantics · TestPositionManagementDoesNotOfferReadoptForIneligibleHolding · TestPositionManagementOffersReleaseOnlyForExternalAdoption | internal/console/position_policy_test.go:206, :284, :302 | 화면 문구 · 버튼 노출 조건 |
| TestUnsetDesiredAndEffectiveLabelsBothExplainInheritance | internal/positionpolicy/model_test.go:29 | 빈 desired/effective 문구 「공통 정책 상속」 |
- 없는 시험(확인함: 이름 rg): 「OVERRIDE 가 엔진 진입 포지션에 효과 없음」을 운영자에게 알리는 시험, 「READOPT 하향에 경고 · 승인」 시험, 엔진 주기 단위
  「RELEASED 포지션은 손절 평가되지 않음」 시험.

---

## 겹치는 진행 중 change(확인함)

진행 중 change 10 개 중 이 영역 파일을 언급하는 것: a087(exitloop.go 86 회 · apply_hook.go · exit_state.go — FLM 산출물), a100(exitloop.go · apply_hook.go · exit_state.go),
a166(exitloop.go · position_policy_command.go), a128 · a169(exitloop.go 1 회). 그러나 **origin/main 에 병합 안 된 브랜치 중 대상 8 파일
(position_policy.go · apply_hook.go · exit_state.go · exitloop.go · position_policy_command.go · positionpolicy/model.go · console/position_policy.go ·
templates_position_policy.go)을 바꾼 것은 0**, 연결 worktree 21 개 중 그 파일에 미커밋 변경이 있는 것도 0. a166 은 READOPT 의 가격 읽기 예산을 다룬 change 라
`prepare` 를 고치면 그 시험(`TestA166ReadoptSharesEnginePriceHint`)이 영향 범위다.

## 확인 못 함

1. RELEASE 시 브로커 측 보호 주문(a100/a105 배선)의 처리 — 엔진 손절 판정이 멈춘다는 것만 경로로 봤다.
2. 엔진 주기 단위로 「RELEASED 포지션은 판정 안 됨」·「READOPT 가 다음 주기에 반영됨」 — journal 시험과 AST 경로뿐, 엔진 시험 없음.
3. 정책 ID 만 바꾼 exit 행이 복구 · 스냅숏 경로(`effective_snapshot_json` digest 비교)에서 격리되는지 — spec 문구(237-241)로 추정만 함, 해당 함수 AST 미작성.
4. 운영 중 실제 포지션들의 provenance 분포(엔진 진입 vs 편입) — 운영 journal 열람 금지라 안 봄. 단계 (2)의 실효 범위가 이것에 달려 있다.
5. `taken_ratio_total` 의 정확한 분모(초기 수량 대비 누적)와 부분익절 수량(현재 잔량 × 비율)의 관계를 정책 전환 시 어떻게 해석할지 — fill apply hook 을 열거하지 않았다.

## 설계 전에 사람이 정해야 할 질문

1. **대상 범위**: 재적용을 외부 편입 포지션에만 할 것인가, 엔진 진입 포지션도 포함할 것인가? 엔진 진입은 승인된 strategy protection 스냅숏과
   일치 검사(workingSet B8)가 있어 그 스냅숏까지 바꿔야 한다.
2. **보호선 하향**: 새 정책으로 계산한 보호선이 현재 보호선보다 낮을 때 — (a) 현재 보호선 유지(max), (b) 거부, (c) 사람 승인 뒤 하향 허용 중 무엇인가?
   (§0.9 「손절 · 익절 변경은 더 보수적 방향만」, 현재 READOPT 는 (c)도 아닌 「무조건 재설정」이다.)
3. **이미 한 부분익절**: 옛 정책으로 판 비율을 새 정책의 rung 에 어떻게 셀 것인가 — 새 정책의 남은 부분익절을 (a) 이미 판 만큼 건너뜀, (b) 새로 처음부터,
   (c) 재적용 뒤 부분익절은 없음(보호선만) 중 무엇인가?
4. **진행 기준점**: t0 · entry 를 유지(지금까지의 상승분을 새 rung 표로 재평가)할 것인가, 현재가로 새로 잡을 것인가(READOPT 방식, 상승분 소실)?
   high-water 는 이어받는가?
5. **보호 공백**: RELEASE 없이 원자적으로 바꾸는 새 명령이 필요한가(현재 경로는 RELEASE → 공백 → READOPT)?
6. **floor-only · 「비상 손절만」**: 재적용 대상 정책 목록에 a208 편입 사본(부분익절 0)이나 단계 (3)의 「손절만」 정책을 넣을 것인가? 지금 OVERRIDE 는 등록 3 개만 고를 수 있다.
7. **미체결 exit 중 요청**: pending exit/CLOSING 인 포지션에 재적용 요청이 오면 거부(RELEASE/READOPT 와 같이)인가, 체결 후 적용 예약인가?
8. **시점**: 엔진 재기동 없이 즉시(다음 관측 주기) 반영인가, 다음 기동부터인가? 즉시라면 장중 적용을 허용하는가?
9. **화면 문구**: 엔진 진입 포지션의 무효 OVERRIDE 버튼과 「공통 정책 상속」 빈 effective 문구(Q7 2)를 이번에 바로잡는가, 별도 change 인가?
10. **감사**: 재적용 audit 에 before/after 보호선 · rung · taken 을 남길 것인가(현재 `position_policy_events` 는 lifecycle State JSON 만 남긴다)?
