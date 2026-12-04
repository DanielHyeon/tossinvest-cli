# a221 증거 — 작업 중 익절 매도가 있으면 보호선 아래 첫 관측 주기에 손절이 무장되지 않음(a220 I3 · C6)

- 기준: worktree `/home/daniel/tossos-work/a221`, 브랜치 `feat/a221-stop-fires-in-the-first-cycle-below-the-line`, HEAD = main `412636f8d`(2026-12-04).
- 범위: 증거 단계만. 생산 코드 변경 0. 임시 시험 파일(`internal/app/engine/zz_a221_*_test.go`)은 실행 뒤 지웠고 사본을 `experiments/*.go.txt` 로 둠.
  수리 후보는 후보마다 별도 스크래치 worktree(detached `412636f8d`, 저장소 밖)에만 적용해 잼 — 이 브랜치 `exitloop.go` sha256 `4d7dd7832ada25a3…` 무변.
- 값은 전부 합성(KR 005930 · 진입 70000 · 초기 손절 68000 · 10 주 / a150 고정물: 진입 100 · 손절 90 · admitted 95 · 3 주).
  운영 config · 저널 · 콘솔 · .env · 토큰 파일은 읽지 않음.
- 표기: **확인함** = 이 문서의 산출물(AST · 시험 원문)로 잰 것. **추정** = 코드 읽기 · 논증뿐이고 시험하지 않은 것.
- 분기 번호(Bn)는 `ast-evidence/*.ast.json`(tools/logic-map 산출물)의 열거이고, 줄 번호 색인은 `ast-evidence/INDEX.md`(같은 폴더 `ast_index.py` 로 생성).
  AST 산출물은 분기 · 반환 · 호출 · 대입의 **위치**만 담음 — 그 줄의 조건 문장은 같은 source_sha256 의 소스에서 인용함.

## 0. 결론

| # | 판정 | 상태 |
|---|---|---|
| R1 | 지연 조건은 「부분익절 대기」 자체가 아니라 **그 종목에 엔진 익절 매도가 작업 중(접수 확정 · 종결 증거 없음)인 채 손절 판정이 나는 주기**임. RATCHET · LADDER(HYBRID_50 · BALANCED) · 토글 ON · OFF · 보호선 아래 · 초기 손절 아래 모두 같음: 첫 아래 주기 = 익절 매도 취소만, 손절 무장 0(`arm_suppressed_reason = working_order_not_cleared`), 다음 주기에 손절 | 확인함(§2 — 20 경우 × 토글 2) |
| R2 | 대조군: 익절 매도가 이미 체결된 뒤(체결 직후 주기 포함)와 익절 발의가 없던 포지션은 **첫 주기에 손절** — 지연 0 | 확인함(§2) |
| R3 | 「한 주기」는 하네스 가짜 취소가 종결 스냅숏을 취소와 **동시에** 쓰기 때문에 보이는 최솟값임. 종결 증거가 늦으면(운영 모양) 손절은 **종결 증거가 원장에 들어온 다음 주기**에 남 — 지연 = 종결 증거 지연(δ) + ≤ 1 관측 주기 | 확인함(§2 「late terminal」 — 2 주기 보류 → 증거 다음 주기 손절) |
| 근본 원인 | `clearTheSymbol` B12 L1802 → 대입 L1804 `res.cleared, res.awaitingClose = false, true` — 이 주기에 취소 접수된 **매도**는 종결 증거가 이미 원장에 있어도 원장 재확인 없이 「치움 아님」(a094 D−4.3). 그 결과 `record` B12 L1462 → L1467 `orderable = false` · L1468 보류 사유 → 무장 없는 판정 기록. 다음 주기엔 종결 체결 적용 훅(`ApplyExitFill` B11 L1014 → `ResolvePending` L1016)이 이미 발의를 풀어 둔 상태라 손절 무장 | 확인함(AST §3 · 탐침 사건열 ev#3 `PROPOSAL_FILLED`) |
| 비원인 | a150 admitted-floor 울타리(`record` B5 L1425), a218 `trailingFloorMustYield` · `dropBreachedAdmittedFloor`, a220 복구 선택기 — C6 모양에서 판정을 바꾸지 않음(보류 사유가 `working_order_not_cleared`, ON · OFF 손절 주기 동일, 격리 0) | 확인함(§2 · §4) |
| 별건 R4 | a150 admitted floor(95)가 저장 손절선(90) **위**로 판정선을 올린 포지션에서 관측가가 그 사이(93)면 첫 주기 손절 보류(`admitted_floor_reconciliation`, `record` B5 L1425) → 다음 주기 손절. a218 D4 는 저장선 **아래**(89)만 같은 주기로 고쳤음(89 는 첫 주기 손절 확인) | 확인함(§2.3) — C6 과 다른 원인, 별도 결정 대상 |
| 후보 | A(같은 주기 원장 재확인) — **기각**: 취소 전 부분 체결이면 낡은 수량으로 **과매도**(보유 8 에 sell x10). AQ(재확인 + 수량 같을 때만) — 깨끗한 취소만 첫 주기, 부분 체결은 지금처럼 한 주기 보류(fail-closed). B(재확인 + 같은 주기 새 원장으로 재판정) — 두 모양 모두 첫 주기 · 정확한 수량(8 · 9). **셋 다 운영 모양(종결 증거 늦음)에는 효과 0** | 확인함(§5) |
| 추천 | 조건부 **B** — 측정한 후보 중 유일하게 즉시성 ↑ · 수량 정확 · a094 D−4.3(종결 증거 없이는 손절 안 냄) 유지. 단 운영 지연의 본체는 체결 감지 지연(δ)이라 B 만으로는 운영 지연이 거의 안 줆(추정). Manager 가 §7 Q2 · Q4 로 δ 를 잰 뒤 결정. δ 가 관측 주기(2 s)를 크게 넘으면 D(취소 접수 시 종결 즉시 조회, 미실측)가 운영 수리의 본체이고 B 는 그 뒤 마지막 1 주기를 줄이는 보조 | §5 · §6 |

## 1. 기억 회고 (advisory — 현재 코드로 재검증함)

- Hindsight(bank `tossos-dev-episodes`, recall 2026-12-04): 「clearTheSymbol → ReleaseClearedExitProposal 는 같은 사이클의 ExpectedFloorState 장벽을 항상 무너뜨림」(a218), 「a150 admit-floor overlay 가 ArmSuppressedFloorReconciliation 로 arming 을 억제 … pre-existing one-cycle stop delay」(a217). → a150 경로는 §2.3 으로 따로 재서 C6 과 다른 원인(R4)임을 확인함. C6 자체는 a150 · a218 경로가 아니라 a094 D−4.3 갈래(§3).
- ai-memory: 조회 안 함(Hindsight 로 충분했고 결론은 전부 현재 HEAD 산출물로 잼).

## 2. 재현 (엔진 · 저널 수준, 확인함)

하네스: `experiments/engine_zz_a221_probe_test.go.txt`(a218 의 `a218Harness` · `a218Cycle` · `a218Seed` · `h.entry` 재사용 — 실제 저널 · Guardian, 가짜 시세 · 전송).
각 주기 뒤 원장의 마지막 `exit_events` 행(action · arm_suppressed_reason · effective_source …)과 새로 나간 주문 · 취소 수를 읽음. 원문: `experiments/probe-current-HEAD.txt`.

```bash
cp openspec/changes/a221-stop-fires-in-the-first-cycle-below-the-line/analysis/experiments/engine_zz_a221_probe_test.go.txt internal/app/engine/zz_a221_probe_test.go
go test ./internal/app/engine -run 'TestA221Probe$' -count=1 -v      # rc 0
rm internal/app/engine/zz_a221_probe_test.go
```

### 2.1 손절이 처음 무장된 주기(HEAD) vs 보호선 아래 첫 관측 주기

진입 70000 · 초기 손절 68000 · 10 주. RATCHET 72100 = 부분익절 4 주(보호선 BREAKEVEN 70351.4…). LADDER H50 = COMMON_LADDER_HYBRID_50(72100 에서 rung 익절 2 주, 보호선 70840), BAL = COMMON_LADDER_BALANCED(71750 에서 2 주, 보호선 70700).
토글 = `engine.exit_trailing_floor`(하네스 `TrailingFloor`). 「지연」 = 손절 주기 − 보호선 아래 첫 관측 주기. ON · OFF 손절 주기 · 수량은 HALF_RISK 한 줄 말고 전부 같음.

| 정책 | 상태 | 가격열 | 첫 아래 주기 | 손절 주기(수량) | 지연 | 첫 아래 주기 보류 사유 |
|---|---|---|---|---|---|---|
| RATCHET | 익절 매도 작업 중(C6) | 72100 · 69000 · 69000 | 2 | 3 (sell x10) | **1** | working_order_not_cleared |
| RATCHET | 작업 중(N2) | 71700 · 71800 · 72100 · 69000 · 69000 | 4 | 5 (x10) | **1** | 같음 |
| RATCHET | 작업 중 · 초기 손절 아래 | 72100 · 67000 · 67000 | 2 | 3 (x10) | **1** | 같음 |
| RATCHET | 작업 중 · 종결 증거 늦음 | 72100 · 69000 · 69000 · [종결] 69000 | 2 | 4 (x10) | **2**(= 증거 다음 주기) | 같음(2 · 3 주기) |
| RATCHET | 작업 중 · 취소 전 절반 체결 | 72100 · 69000 · 69000 | 2 | 3 (x8 — 남은 수량) | **1** | 같음 |
| RATCHET | 익절 체결 직후 | 72100 · [체결] 69000 · 69000 | 2 | 2 (x6) | 0 | — |
| RATCHET | 익절 체결 · 조용한 주기 뒤 | 72100 · [체결] 72000 · 69000 | 3 | 3 (x6) | 0 | — |
| RATCHET | 둘 다 아님 · BREAKEVEN | 71700 · 69000 · 69000 | 2 | 2 (x10) | 0 | — |
| RATCHET | 둘 다 아님 · NONE | 70500 · 67000 · 67000 | 2 | 2 (x10) | 0 | — |
| RATCHET | 둘 다 아님 · HALF_RISK | 71200 · 69500 · 69500 | OFF: 아님(보호선 69000) · ON: 2(하한 70351.4) | OFF 없음 · ON 2 (x10) | 0 | — (의도된 a218 하한 차이) |
| LADDER H50 | 익절 매도 작업 중 | 72100 · 70500 · 70500 | 2 | 3 (x10) | **1** | working_order_not_cleared |
| LADDER H50 | 작업 중 · 초기 손절 아래 | 72100 · 67000 · 67000 | 2 | 3 (x10) | **1** | 같음 |
| LADDER H50 | 작업 중 · 종결 증거 늦음 | 72100 · 70500 · 70500 · [종결] 70500 | 2 | 4 (x10) | **2** | 같음 |
| LADDER H50 | 작업 중 · 취소 전 절반 체결 | 72100 · 70500 · 70500 | 2 | 3 (x9) | **1** | 같음 |
| LADDER H50 | 익절 체결 직후 | 72100 · [체결] 70500 · 70500 | 2 | 2 (x8) | 0 | — |
| LADDER H50 | 익절 체결 · 조용한 주기 뒤 | 72100 · [체결] 72000 · 70500 | 3 | 3 (x8) | 0 | — |
| LADDER H50 | 둘 다 아님 · rung1 | 71300 · 69900 · 69900 | 2 | 2 (x10) | 0 | — |
| LADDER H50 | 둘 다 아님 · rung 없음 | 70500 · 67000 · 67000 | 2 | 2 (x10) | 0 | — |
| LADDER BAL | 익절 매도 작업 중 | 71750 · 70500 · 70500 | 2 | 3 (x10) | **1** | working_order_not_cleared |
| LADDER BAL | 익절 체결 직후 | 71750 · [체결] 70500 · 70500 | 2 | 2 (x8) | 0 | — |

전수(토글별 · 후보별): `experiments/verdict-table.txt`.

### 2.2 C6 사건열(RATCHET, OFF — `probe-current-HEAD.txt`)

```
c1 72100: placed [sell x4], ev#2 action=RATCHET_PARTIAL                         — 익절 매도 작업 중(가짜 제출기: 접수 확정, 체결 없음)
c2 69000: cancels=1, placed [], ev#4 action="" arm_supp=working_order_not_cleared — 평가 결과(line.Action)는 BASELINE_BREACH_EXIT(§7 Q1 하네스 실행이 확인)
          (ev#3 = 취소와 동시에 기록된 종결 스냅숏의 적용 훅이 남긴 PROPOSAL_FILLED — 발의는 이 주기 안에 이미 풀림)
c3 69000: placed [sell x10], ev#5 action=BASELINE_BREACH_EXIT
```

### 2.3 별건 R4 — a150 admitted floor 띠(확인함)

하네스: `experiments/engine_zz_a221_a150_probe_test.go.txt`(build tag `tossos_testseams`, a218 `a218AdmittedFixture` 재사용). 원문: `experiments/probe-a150-band-current-HEAD.txt`.

| 관측가 | c1 | c2 |
|---|---|---|
| 93(저장 90 < 93 < admitted 95) | 울타리 · 무장 0 · `admitted_floor_reconciliation` | STOP_LOSS_LADDER 무장 |
| 89(저장 90 아래) | 같은 주기 STOP_LOSS_LADDER(a218 D4) | — |

후보 A · AQ · B 는 이 결과를 바꾸지 않음(`probe-a150-band-candidate*.txt` 바이트 동일).

## 3. 근본 원인 — 호출 사슬과 AST 근거

CodeGraph(v1.6.7, primary checkout 색인 — 이 worktree 와 같은 커밋 `412636f8d`) `codegraph_explore`:
`clearTheSymbol` 호출자 1(`record`), `record` 호출자 2(`judgeRatchet` L1156 · `judgeLadder` L1230). `ReleaseClearedExitProposal` 은 CodeGraph 가 「4 callers」로 셌으나
현재 HEAD `rg` 로 생산 호출 **자리**는 1(`exitloop.go:1815`) — 함수 단위 집계 차이로 보고 자리 수는 rg · AST 값을 씀.

```
ObserveOnce B5 range L565 → judge L584 (포지션당 주기마다 한 번 — 같은 주기 재판정 갈래 없음)
judge → judgeLadder / judgeRatchet → 평가기
   EvaluateRatchet B16 L422(관측 < 보호선) → L432 CancelPendingFirst = 발의 대기 있음 · return
   EvaluateLadder  B24 L436 → L447 CancelPendingFirst = 발의 대기 있음 · return            ← 손절 발의 자체는 첫 주기에 나옴
judgeRatchet L1156 / judgeLadder L1230 → record
record B5 L1425(울타리) 거짓 → B7 L1430(orderable && (CancelPendingFirst || isFullExit)) 참 → B8 L1431(reJudge) 거짓 → B9 else
   → clearTheSymbol L1458
      B4 range L1738(작업 중 주문) → ConfirmedCancelOf L1743 → accepted 아님 → Cancel L1785 → B11 L1796 성공 → noteClearCancelConfirmed L1801
      → B12 L1802(!buy = 매도) → 대입 L1804  res.cleared, res.awaitingClose = false, true      ← 원장 재확인 없음
      → B13 L1807(!res.cleared) → return L1808                                                ← ReleaseClearedExitProposal L1815 에 닿지 않음
   → record B12 L1462(!cleared) → L1467 orderable=false · L1468 ArmSuppressedReason=working_order_not_cleared
   → B14 L1477(orderable) 거짓 → RecordExitJudgementResult L1490(무장 없음) → B19 L1511 return
다음 주기: 종결 스냅숏이 들어와 있으면 ApplyExitFill B11 L1014(종결 · 발의 대기 · 같은 intent) → ResolvePending L1016 · PROPOSAL_FILLED L1019 가 이미 발의를 풀었음
   → 평가 입력에 발의 대기 없음 → CancelPendingFirst 거짓 · isFullExit 참 → clearTheSymbol: 작업 중 주문 0 → cleared → 무장 · 제출
```

AST 산출물(`analysis/ast-evidence/<패키지>--<함수>.ast.json`, `go run ./tools/logic-map --file <파일> --func <함수>`):
engine — `ExitObserver_ObserveOnce` · `ExitObserver_judge` · `ExitObserver_judgeRatchet` · `ExitObserver_judgeLadder` · `ExitObserver_requiresFullJudgement` · `ExitObserver_record` · `ExitObserver_clearTheSymbol` · `ExitObserver_workingSet` · `dropBreachedAdmittedFloor` · `ExitObserver_raiseTrailingFloor` · `ExitObserver_trailingFloorMustYield`; exitpolicy — `EvaluateRatchet` · `EvaluateLadder`; journal — `Journal_ReleaseClearedExitProposal` · `Journal_releaseExitProposal` · `exitIntentAttemptsQ` · `Journal_ConfirmedCancelOf` · `Journal_LiveOrdersForSymbol` · `Journal_recordExitJudgementTx` · `ApplyExitFill` · `clearExitProposalTx`; execgw — `Gateway_Cancel`. 줄 색인: `ast-evidence/INDEX.md`.
`exitloop.go` source_sha256 `4d7dd7832ada25a3…` = a220 산출물과 같은 바이트(a220 이후 exitloop.go 무변).

- 「종결 증거」: `LiveOrdersForSymbol`(journal/fills.go)이 `confirmedOrderTerminalEvidence` 없는 접수 확정 PLACE/AMEND 를 「작업 중」으로 돌려줌(L1883 `WHERE NOT …`).
  `fill_snapshots` 를 쓰는 생산 호출은 `internal/filldetect/ledger.go:80` 의 `RecordFill` 하나(현재 HEAD rg). `Gateway.Cancel`(AST 분기 0 — `g.trading.Cancel` L423 · `g.submit` L425)은
  종결 스냅숏을 쓰지 않음 → **운영에서 취소 접수 직후 같은 주기 안에 종결 증거가 있을 일은 드묾**(추정 — 체결 감지 기본 PollInterval 3 s `internal/filldetect/detect.go:130`,
  KR 앱 취소 종결은 a191 종결 목록 조회 간격 30 s `internal/filldetect/closed_lookup.go:82`).
- 그래서 L1804 의 지연은 하네스에서는 「증거가 이미 있는데도 한 주기」, 운영에서는 「증거가 올 때까지(δ) + ≤ 1 주기(2 s, `DefaultExitObservationInterval` exitloop.go:101)」로 나타남(§2 late terminal 이 후자를 재현).
- a094 D−4.3 의 의도(exitloop.go 주석 L1740-1742 · L1803): 매도 취소 접수는 취소 전 체결량을 말하지 않음 → 종결 체결 기록 없이 손절 수량을 정하면 과매도. 의도는 옳고,
  그것을 깨는 후보 A 는 실제로 과매도함(§5).
- 기존 시험이 이 동작을 계약으로 고정함: `exitloop_test.go` `TestABreachDisplacesAnOutstandingTakeProfit` L855-859(주석 「취소한 주기에는 손절을 내지 않고 … 다음 주기에 낸다(이 가짜 제출자는 취소와 함께 종결 스냅숏을 기록한다)」),
  a220 시험 9(C6 2 주기 빈 목록), a218 OFF 골든 S1-ladder c5. 즉 「종결 증거가 같은 주기에 이미 있어도 한 주기 미룸」은 a094 가 명시적으로 받아들인 단순화 — 바꾸려면 Manager 결정.

## 4. a150 · a218 · a220 경로가 C6 판정을 바꾸지 않는 근거

- `record` B5 L1425 는 `m.floorExpectedState != nil` 일 때만 참 — C6 첫 아래 주기 보류 사유는 `working_order_not_cleared`(울타리 갈래면 `admitted_floor_reconciliation`).
- a218 하한(`raiseTrailingFloor` · `trailingFloorMustYield` · `dropBreachedAdmittedFloor`): ON · OFF 손절 주기 동일(§2.1) — C6 모양의 손절 시점을 바꾸지 않음.
- a220 복구 선택기: 모든 경우 `quarantined=false`.

## 5. 수리 후보 — 스크래치 사본 실측

적용: `experiments/cand.sh <A|AQ|B> <probe|regress>` — 후보마다 **별도 스크래치 worktree**(`git worktree add --detach <scratch>/wt-<C> 412636f8d`)에
`experiments/apply_candidate.py` 와 `clearResult.reread` 필드 한 줄을 적용(이 브랜치의 생산 파일은 무변). diff: `experiments/candidate{A,AQ,B}.diff`.
재현: `A221_SCRATCH=<스크래치 폴더> experiments/cand.sh B probe` — 준비 절차는 cand.sh 머리 주석.

세 후보 공통 핵심 — `clearTheSymbol` 에서 **이 주기에 취소 접수된 매도만** 남은 미완료면 원장을 한 번 더 읽음(`LiveOrdersForSymbol` · `UnsettledOnSymbol`, 브로커 호출 0).
그 매도들이 작업 중 목록에서 빠졌으면(종결 증거 있음) 치움으로 봄. 종결 적용 훅이 같은 주기에 발의를 이미 풀었으면 `ReleaseClearedExitProposal` 이 `ORDERS_CLOSED · released=false` 를
돌려주므로(`clearExitProposalTx` B3 L886 발의 없음), 그때는 `ExitState` 를 다시 읽어 발의가 비었으면 치움으로 봄(1차 시도는 이 처리가 없어 세 후보 모두 효과 0 이었음 — 탐침으로 발견).

| 후보 | 추가 | 작업 중(종결 동시) C6 · N2 · 초기 손절 아래 · H50 · BAL | 취소 전 절반 체결 | 종결 증거 늦음(운영 모양) | 대조군(체결 · 둘 다 아님) | a150 띠 |
|---|---|---|---|---|---|---|
| HEAD | — | 둘째 아래 주기 | 둘째 · x8 / x9(정확) | 증거 다음 주기 | 첫 주기 | 한 주기 보류 |
| A | 재확인만 | **첫 주기** | **첫 주기 · x10 — 보유 8 / 9 에 과매도** | 변화 없음 | 변화 없음 | 변화 없음 |
| AQ | 재확인 + 원장 수량 = 판정 수량일 때만 | **첫 주기** | 둘째(지금과 같음) · x8 / x9 | 변화 없음 | 변화 없음 | 변화 없음 |
| B | 재확인 → 이 판정은 기록 안 함 → `ObserveOnce` 끝에서 작업 집합을 새로 읽어 같은 시세로 한 번 재판정 | **첫 주기** | **첫 주기 · x8 / x9(정확)** | 변화 없음 | 변화 없음 | 변화 없음 |

탐침 원문: `experiments/probe-candidate{A,AQ,B}.txt`(토글 ON · OFF 같은 결과). 재현성: 커밋된 `cand.sh` · `apply_candidate.py` · `*.go.txt` 로 새 worktree 에서 B 를 다시 돌려 diff · VERDICT 줄이 바이트 동일함을 확인함.

### 5.1 기존 시험 회귀

명령(각 스크래치 worktree): `go test -timeout 45m -tags tossos_testseams ./internal/app/engine ./internal/exitpolicy ./internal/journal -count=1`. 원문 `experiments/regress-seams-*.txt`.
태그 실행은 무태그 시험의 상위집합(세 패키지에 `!tossos_testseams` 시험 파일 0 — rg; 태그별로 갈리는 것은 생산 파일 `strategy_lane_*.go` 뿐). 무태그 기본 timeout 10 m 실행은
부하 평균 ≈ 18-22 에서 시간 초과로 판정 불능이어서 Makefile 과 같은 45 m 로 다시 돌림.
`TestA221ManagerQueriesRunOnTheHarnessJournal` 실패(HEAD · B 판)는 내 스크래치 질의 검증 시험이 환경변수 없이 돈 것(판정 무관 — 나중 사본은 환경변수 없으면 Skip 이라 A · AQ 판에는 실패로 안 나옴).

| 판 | engine | exitpolicy | journal | 깨진 기존 시험 |
|---|---|---|---|---|
| HEAD | FAIL(스크래치 시험 1 만) 1458.9 s | ok | ok 1465.8 s | 0 |
| A | FAIL 1310.1 s | ok | ok 1320.4 s | 3: `TestA218OffJudgementsMatchTheHeadGolden` · `TestA220OneRCrossingKeepsJudging` · `TestABreachDisplacesAnOutstandingTakeProfit`(record 본문 무변이라 A163 핀은 통과) |
| AQ | FAIL 1310.8 s | ok | ok 1321.1 s | 4: B 와 같은 넷(A163 핀 포함 — record 에 수량 비교 갈래 추가) |
| B | FAIL 1456.4 s | ok | ok 1465.4 s | 4: `TestA163TheJudgementFunctionsRenderExactlyAsBeforeTheChange`(판정 함수 본문 렌더 핀), `TestA218OffJudgementsMatchTheHeadGolden`(S1-ladder c5 가 같은 주기 `10@70600` 무장으로 바뀜), `TestA220OneRCrossingKeepsJudging`(N2 c4 `sell x10`), `TestABreachDisplacesAnOutstandingTakeProfit`(취소 주기 places 2) |

B 가 깨는 넷은 전부 「취소 주기에는 손절 없음」 또는 판정 함수 본문을 **계약으로 고정**한 시험 — 결함이 아니라 계약 변경이므로 수리 change 가 골든 · 핀 · 기대값을 같이 바꿔야 함.

### 5.2 후보별로 거부 · 허용이 바뀌는 정상 입력

| 후보 | 새로 허용(첫 주기 손절) | 계속 거부(지금처럼 보류) | 새 위험 |
|---|---|---|---|
| A | 이 주기 취소한 매도가 같은 주기에 종결 증거를 가진 모든 경우 — **취소 전 부분 체결 포함** | 증거 없음 · 다른 사유 미완료 · 앞 주기 취소 대기 | **과매도**(판정 수량이 취소 전 보유) — 매도 수량을 보유 이상으로 늘리는 오류, 보수 방향 아님 → **기각** |
| AQ | 같은 주기 종결 증거 + 원장 수량 불변(체결 0 취소) | 부분 체결 취소(수량 바뀜) · 수량 재조회 실패 · 증거 없음 | 낡은 평가 입력(PendingAction 이 남은 평가)으로 무장 — 이번 탐침에선 수량 · 사유 동일, 저장 snapshot 다른 필드 영향 미실측 |
| B | 같은 주기 종결 증거가 있는 모든 경우(부분 체결 포함, 수량은 새로 읽음) | 증거 없음 · 다른 사유 미완료 · 앞 주기 취소 대기 · 재판정 때 시세를 쓸 수 없게 됨 | `workingSet` 를 한 주기에 두 번 읽음(그 부수효과 — 격리 알림 · 재판정 도장 — 중복 여부 미실측), 첫 판정 기록 한 번 건너뜀 |

손절을 늦추거나 손절선을 내리는 후보는 없음(셋 다 손절 시점을 앞당기거나 그대로). A 는 수량 오류로 기각.

### 5.3 미실측 설계 후보(제안만 — Manager 결정)

- **D. 종결 증거 지연(δ) 줄이기**: 엔진 매도 취소 접수 시 체결 감지에 그 주문의 즉시 조회(다음 poll 앞당김 · 종결 목록 우선 조회)를 요청. 운영 지연의 본체를 직접 줄이는 유일한 후보지만 filldetect 쪽 API · 배선이 새로 필요. 하네스로는 잴 수 없음(체결 감지 시계 의존).
- **E. 덮이지 않은 수량 먼저 손절**: 작업 중 익절 매도 수량을 뺀 나머지(예: 10 − 4 = 6)를 첫 주기에 즉시 손절하고 종결 증거 뒤 나머지. 과매도 없이 첫 주기 보호를 주는 모양이나 「발의 하나만 무장」 원장 불변식과 a094 해제 규칙을 바꿔야 함 — 새 정책(High-risk).

## 6. 운영 노출 추정(코드 · 시험만 — 추정)

- 노출 조건: 엔진 익절 매도(RATCHET 부분익절 · LADDER rung 익절 · 전량 익절)가 지정가 = 관측가로 나간 뒤(`sellIntent` exitloop.go:1899, `OrderType: "limit"` L1920) 체결 전에 가격이 보호선 아래로 내려감. 지정가 익절 직후 하락은 곧 미체결이므로 이 순서는 드물지 않음.
- LADDER(운영 열린 포지션 전부 — 과제 문장 기준): rung 익절 비율이 있는 단계에 올라 익절 주문이 나간 포지션만 노출. 익절 주문이 체결 · 종결된 뒤에는 노출 없음(R2).
- 지연 크기: 하네스 최솟값 1 주기(2 s). 운영 = δ(취소 접수 → 종결 스냅숏 커밋) + ≤ 2 s. δ 는 체결 감지 poll(기본 3 s)과 KR 앱 취소의 종결 목록 확인(a191, 30 s 간격)에 달림 — 잰 적 없음. `noteDelay` 경보는 30 s(`DefaultExitLiquidationDelayBound` exitloop.go:121) 넘으면 울림.

## 7. Manager 가 운영 저널 사본에서 셀 질의

`experiments/manager-queries.sql`(읽기 전용 SELECT 4 개, SQLite). 하네스 저널(합성)에서 스키마 · 결과 모양 검증: `experiments/sql-on-harness.txt`
(C6: Q1 1 행 `judged_action=BASELINE_BREACH_EXIT`, Q2 `delay_s=1 held_cycles=1`; LADDER late terminal: Q2 `held_cycles=2 delay_s=2`; Q3 · Q4 0 행 — Q4 는 가짜 취소가 CANCEL attempt 를 안 써서 모양만 검증).

- Q1 손절 판정이 작업 중 매도(`working_order_not_cleared`) · a150 울타리(`admitted_floor_reconciliation`) 뒤로 보류된 기록 — 포지션 · 사유별 건수
- Q2 일화별 지연 초(보류 첫 기록 → 다음 손절 무장) · 보류 주기 수
- Q3 지금 부분익절 · 전량 익절 발의가 무장된 채인 exit 상태 수(정책별) — 현재 노출
- Q4 엔진 매도 취소 접수 → 그 주문 종결 스냅숏 커밋까지 초(δ) — B 의 운영 효과 여부를 가름

## 8. 남은 불확실성

1. 운영 δ 미측정 — B 의 운영 효과는 Q4 결과에 달림(추정: 거의 0).
2. B 의 `workingSet` 두 번 읽기 부수효과(격리 알림 · 재판정 도장 · 미관측 집계)는 시험하지 않음.
3. AQ 의 낡은 평가 입력이 저장 snapshot 의 다른 필드에 남기는 차이는 미실측.
4. 하네스 가짜 취소는 CANCEL attempt 를 원장에 쓰지 않아 「late terminal」 모양에서 다음 주기에 취소를 다시 보냄 — 운영 게이트웨이는 attempt 를 써서 `ConfirmedCancelOf`(L1743-1755)가 재취소를 막음(추정). 손절 주기 판정에는 영향 없음.
5. 운영 체결 감지 PollInterval 이 기본값(3 s)인지는 런타임 config 를 안 읽어 미확인.
6. CodeGraph 의 `ReleaseClearedExitProposal` 「4 callers」와 rg 자리 수 1 의 차이는 원인 미확인(자리 수는 rg 기준).
