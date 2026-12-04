# a223 증거 — 본전 끝자리 흔들림(I1)과 복구 선택 방어 깊이(I5)

- base: `412636f8d`(main, a220 병합 뒤). 생산 코드 · 기존 시험 무변경 — 후보는 전부 worktree 밖 사본(`$SCRATCH/{head,cand-c,cand-c2,cand-a,cand-a2,cand-b}`,
  `git archive HEAD go.mod go.sum internal schemas fixtures cmd`)에 적용해 잼. 사본 diff 는 `experiments/candidate-*.diff`.
- 분기 · 호출 자리 근거: `ast-evidence/*.ast.json`(`tools/logic-map`, 30 함수) → `ast-evidence/INDEX.md`(`ast_index.py` 생성). CodeGraph 1.6.7 `codegraph_explore` 로 교차 확인.
- 합성 값 · 합성 요율만. 실계좌 · 운영 DB/저널/config 접근 0.

## A-1. 본전 값 흐름(생산 경로 전부)

float 를 쓰는 자리는 **한 곳**이다: `costs.Model.BreakEvenSellPriceWithFloor`(costs.go L552-586) 가 `float64` 로
`(buyNotional + buyTotal + profit) / (qty × (1 − sellRate))` 를 계산하고 `formatAmount`(L670 `strconv.FormatFloat(v,'f',-1,64)`)로 문자열화(L585).
buyTotal 은 `EstimateTradeCost`(L485-514, float 곱 → `formatAmount` L509-512 → 다시 parse L567). 고정 수수료가 없으므로 **수학적으로 q 는 약분**되고
q 에 따른 차이는 float 반올림 잡음뿐이다(X1). 그 뒤 소비자는 모두 문자열을 `big.Rat` 으로 정확히 읽는다(새 float 없음).

| # | 소비 자리(AST) | 수량 인자 | 그 값이 흐르는 곳 | 영향 정책 |
|---|---|---|---|---|
| 1 | `engine.ExitObserver.breakEven` L1099 `o.opts.Costs.BreakEvenSellPrice(m.state.EntryPrice, quantity, market)` | **포지션 현재 수량** | `judge` L1067 → (2)(3)(4) | 전부 |
| 2 | `raiseTrailingFloor` L93 `ScaledPrice(breakEven,"1")` → L97 `MaxDecimal(floorBE, trail)` → L116 `m.state.Baseline = floor` (토글 ON) · `trailingFloorWatermark` L141 US 무장 `BE×1.007` | 1 의 값 | 판정 입력 보호선 → RATCHET · **LADDER** 판정 · 저장 line CurrentProtection · exit_states.baseline_price | RATCHET · LADDER(토글 ON 만) |
| 3 | `judgeRatchet` L1128 `RatchetInput.RealBreakeven` | 1 의 값 | `canonicalRatchetInput` L292-293(input digest) · `EvaluateRatchet` L359(검증) · `ratchetCandidate` B12 L498 → 반환 L499(BREAKEVEN 후보 = 본전) · `EvaluateRatchet` B12 L400-401(BE 이상에서 max 후보) → `decision.Baseline` → `nextRatchetLine` L389(다음 보호선 = Baseline) · **B9 L391-392(HALF_RISK 의 다음 보호선 = 본전 원값)** · `ratchetLevelAtPreviousHigh` L318 · 저장 `RecoveryPolicy.Ratchet.Evaluation.Input.RealBreakeven`(문자열 그대로) → `ValidateRecoveryDerivation` L116(저장 입력으로 재평가) · `SelectRecoverySnapshot` B8 L173-174 · exit_states(baseline_price · next_protection 평탄화) · exit_events 증거 JSON · 콘솔(저장 line 표시) | RATCHET 만 |
| 4 | `judgeLadder` | 1 의 값 | 재귀 L1213 에 넘길 뿐 — 래더 평가 입력에 본전 없음(래더 다음 라인 = `nextLadderLine`(진입가 · rung · 정책)) | LADDER: (2) 를 통해서만 |
| 5 | `recordGivebackMarks` L102 `o.breakEven(m)`(US 만) → `givebackMarksFor` L41 → `trailingFloorWatermark` | 1 의 값 | 눌림 기록 무장 여부(US BE×1.007) | 토글 ON · US |
| 6 | `risk.checkStopContract` L222 `BreakEvenSellPrice(LimitPrice, "1", market)` | **"1"** | Guardian TARGET_BELOW_BREAK_EVEN | 진입 |
| 7 | `risk.NetBreakEven` L98 `BreakEvenSellPrice(entry, "1", market)` ← `MeasureEntry` L149 · `NetRewardRisk` L65 | **"1"** | 순 RR · `EntryObservation.BreakEvenPrice`(journal entryobservation.go L160-163 「same BreakEvenSellPrice(entry, "1", market)」) | 진입 |

결론: **수량을 넣는 소비자는 1 하나**이고 나머지 둘(6 · 7)은 이미 `"1"` 이다. q 잡음이 판정에 닿는 경로는 1 → (2)(3)(5).

## A-2. 잡음 크기와 I1 빈도(X1, `experiments/x1-be-quantity-sweep.txt`, 탐침 `costs_zz_a223_be_sweep_test.go.txt`)

q = 1..100, KR 진입가 6,300(KRX 호가 단위 격자 1,000~999,000 전수), US 17,349(0.0001 · 0.01 격자 표본).

| 모형 · 시장 | ① BE(q)≠BE(1) | 그중 BE(q)>BE(1) / BE(q)<BE(1) | 최대 \|Δ\| · 상대 | ② q1<q2 에서 BE(q2)>BE(q1)(I1 쌍) | I1 쌍이 있는 진입가 |
|---|---|---|---|---|---|
| default KR | 227,675 / 630,000 | 112,475 / 115,200 | 2.0e-10 · 5.76e-16 | 6,865,049 / 31,185,000 (22.0%) | 6,251 / 6,300 |
| default US | 761,745 / 1,734,900 | 377,632 / 384,113 | 2.0e-13 · 5.56e-16 | 23,095,749 / 85,877,550 (26.9%) | 17,348 / 17,349 |
| 합성 KR | 239,545 / 630,000 | 125,094 / 114,451 | 3.0e-10 · 6.06e-16 | 7,042,992 / 31,185,000 | 6,289 / 6,300 |
| 합성 US | 762,125 / 1,734,900 | 330,242 / 431,883 | 2.0e-13 · 6.24e-16 | 21,545,143 / 85,877,550 | 17,349 / 17,349 |

- I1 은 드문 모양이 아니다: 거의 모든 진입가에 「추가 매수로 본전 끝자리가 오르는」 수량 쌍이 있다(RATCHET BE · taken 0 · r<1 에서 격리 조건).
- float 결과를 D 자리 반올림해도 흔들림이 남는다(③): default KR 에서 D=0 ceil/floor 18 진입가, D=2~6 27, D=8 35; default US D=2~8 14~18.
  정확한 본전이 격자 위에 있는 진입가(예: default KR 은 p·1001/996 이 정수인 p)에서 잡음이 격자를 가로지르기 때문. → **float 반올림은 근본 수리가 아니다.**
- 정확한 유리수(④): 수량 무관이 구조로 보장되지만, 12 자리 이하 어떤 D 로 ceil 하든 옛 float 문자열보다 **높은** 값이 거의 전부(default KR 630,000/630,000;
  US 1,733,419+), floor 하면 거의 전부 낮지만 default KR 177~275 쌍은 여전히 높다.

## A-3. 후보 비교 — 배포 순간 실측(X3, 두 빌드 · 한 DB 파일)

방법(`experiments/engine_zz_a223_deploy_test.go.txt`): **HEAD 빌드**가 시나리오별 포지션을 만들고 주기를 돌린 저널 파일을 복사(`A223_PHASE=write`) →
**후보 빌드**가 그 파일 사본을 그대로 열어 배포 뒤 주기를 돌림(`A223_PHASE=read`). 옛 계산으로 쓴 저장 snapshot 을 새 코드의 derivation 검증 · digest · 선택기가 그대로 읽는다.
배포 뒤 주기: 같은 단계 관측 → 보호선 · 초기 손절 아래(손절이 나가야 함) → 한 번 더. 원문 `experiments/x3-deploy-moment.txt`(head · c · a · b) · `x3-deploy-moment-a2.txt` · `x3-deploy-moment-c2.txt`.

후보 c2(조사 중 찾은 더 작은 수리의 변형 — 질문 A-2 (c)): `breakEven` 이 같은 세대 · 같은 진입가의 **저장 RATCHET 평가 입력 `RealBreakeven` 문자열을 다시 쓰고**, 없을 때(첫 판정 · LADDER)만 `BreakEvenSellPrice(entry, "1", market)`(`experiments/candidate-c2.diff`, 생산 +7 줄).

| 시나리오(옛 빌드 seed) | HEAD(대조) | 후보 c(`"1"`) | 후보 c2(저장 본전 재사용 + `"1"`) | 후보 a(정확 유리수 · 12 자리 올림, costs) | 후보 a2(평가기 안 6 자리 올림) | 후보 b(B8 BE 잡음 허용 · 개정 4) |
|---|---|---|---|---|---|---|
| S1 RATCHET BE · taken 0 · r .85 · q5 · e50000(BE(5)<BE(1)) | 격리 0 · 47000 에서 `sell x5` | **격리 `ambiguous_recovery` + 경보 1, 47000 · 46500 주문 0(손절 정지)** | 격리 0 · `sell x5` | **같음(격리 · 주문 0)** | **`stored_snapshot_corrupt` 격리 · 주문 0** | 격리 0 · `sell x5` |
| S1on 같은 것 토글 ON(하한 50666 이 본전 위) | 격리 0 · `sell x5` | 격리 0 · `sell x5` | 격리 0 · `sell x5` | 격리 0 · `sell x5` | **corrupt · 주문 0** | 격리 0 · `sell x5` |
| S2 RATCHET BE · q7 · e70000(BE(7)>BE(1)) | 격리 0 · `sell x7` | 격리 0 · `sell x7`(보호선 max 가 옛 값 유지) | 격리 0 · `sell x7` | 격리 0 · `sell x7` | **corrupt · 주문 0** | 격리 0 · `sell x7` |
| S3 RATCHET HALF_RISK · q5 | 격리 0 · `sell x5` | 격리 0(다음 보호선 …425→…426, a220 D2 가 받음) | 격리 0(다음 보호선 …425 그대로) | 격리 0(…4258) | **corrupt · 주문 0** | 격리 0 |
| S4 RATCHET BE → 1.05R 부분익절 | `sell x2` → 손절 `sell x5` | 같음(보호선 …426 로 잡음만큼 상향) | 같음(…425 그대로) | 같음(…4258) | **corrupt · 주문 0** | 같음 |
| S5 **LADDER** 토글 ON(하한 = 본전 구간) | 격리 0 · `sell x5` | 격리 0 · 보호선 …425→…426 재상향 커밋 · `sell x5` | 같음(LADDER 는 저장 본전 없음 → `"1"`) | 격리 0 · …4258 · `sell x5` | 격리 0 · `sell x5` | 격리 0 · `sell x5` |
| S6 **LADDER** 토글 OFF | 격리 0 · `sell x5` | 같음(본전 미사용) | 같음 | 같음 | 같음 | 같음 |

- derivation 검증(`ValidateRecoveryDerivation`)은 저장 입력의 `RealBreakeven` **문자열**로 재평가하므로, 본전을 **생산자 쪽**(엔진 · costs)에서 바꾸는 후보(c · a)는 옛 snapshot 을
  corrupt 로 만들지 않는다(S1~S6 corrupt 0). **평가기 안**에서 바꾸면(a2) 옛 RATCHET snapshot 전부가 `stored_snapshot_corrupt` → 손절 정지(S1~S4, 본전과 무관한 HALF_RISK 포함).
  LADDER 는 평가 입력에 본전이 없어 a2 에서도 무사.
- c · a 의 배포 순간 위험 = 「RATCHET · BREAKEVEN · taken 0 · r<1 이고 새 본전 > 저장 보호선」 포지션 → 1 회 `ambiguous_recovery` 격리 · 경보 · **손절 정지**(I1 그 자체가 배포 순간 한 번 남).
  c 는 그 집합이 「BE(q_old) < BE(1)」(X1 ①: default KR 115,200/630,000 · US 384,113/1,734,900), a(올림)는 사실상 전부.
- c2 는 배포 순간 격리 0(S1~S6): 기존 RATCHET 포지션은 저장된 옛 본전 문자열을 그대로 다시 쓰므로 값이 안 바뀐다. 세대 안에서 본전이 고정되어 이후 추가 매수 · 수동 매도로도 안 바뀐다(시험 11b E4 가 뒤집힘 — §A-5).
- b 는 배포 순간 · 이후 모두 격리 0, 개정 4 로 기존 `ambiguous_recovery` 격리(관리 중 포지션)를 한 번 재판정함.

### 순수 함수 전수(X2, `experiments/x2-sweep-{head,cand-b}.txt`, 탐침 `exitpolicy_zz_a223_noise_sweep_test.go.txt`)

a220 하네스의 연쇄(저장 line → 그 출력이 다음 입력)를 **실제 본전 문자열**로 돌림: 진입가 50000 · 70000 · 10000, 본전 쌍 4 갈래(같음 · 끝자리 상승 · 끝자리 하강 · 의미 있는 +0.2%),
관측가 진입가×0.95..1.25(0.25% 간격) 쌍, taken 0→0 · 0→0.2 · 0.4→0.4. 총 527,076 쌍.

| 본전 갈래 | HEAD(개정 3) 거부 | 후보 b(개정 4) 거부 | 후보 c(정상 상태) | 후보 c 배포 순간 |
|---|---|---|---|---|
| 같음 | 0 | 0 | 0 (c 의 정상 상태는 늘 「같음」) | — |
| 끝자리 상승 | **280**(전부 BREAKEVEN→BREAKEVEN · taken 0→0) | **0** | 해당 없음(본전 고정) | BE(q_old)<BE(1) 인 포지션은 HEAD 의 「상승」 행과 같음(280 모양) |
| 끝자리 하강 | 0 | 0 | 해당 없음 | 0 |
| 의미 있는 +0.2% | 280 | **280**(a218 D3 (b) 가 기대는 거부 유지) | 280 | — |

후보 a 의 정상 상태도 「같음」(거부 0), 배포 순간은 올림 판에서 사실상 모든 쌍이 「상승」 행. 후보 c2 는 배포 순간 · 정상 상태 모두 「같음」(기존 포지션은 저장 본전, 새 포지션은 BE(1) 고정) → 거부 0.

## A-4. 값 변화(손절 · 익절 · 사이징)

- 사이징 · 익절 비율 · 목표가: 어느 후보도 바꾸지 않음(본전은 보호선 후보에만 들어감 — A-1 표).
- 보호선(손절선):
  - c: 포지션마다 본전이 BE(q) → BE(1). 차이 ≤ 2.0e-10 원(KR) · 2.0e-13 달러(US), 상대 ≤ 5.8e-16. 방향은 반반(KR 112,475 낮춤 · 115,200 올림 / 630,000).
    저장 보호선은 max 단조라 **이미 저장된 보호선은 내려가지 않는다**(S2). 새 포지션은 지금 코드 대비 절반은 2e-10 이하 낮게, 절반은 높게 잡힘.
    호가 격자에서 실제 발의 가격이 달라지는 것은 본전이 호가 단위에 2e-10 이내로 붙은 진입가뿐(③ 의 default KR 18 진입가 모양) — 그 경우에도 이제 q 와 무관한 한 값으로 고정됨.
  - a(올림): 모든 포지션 +≤1e-12(12 자리 올림) + 잡음 제거 — 보수 방향, 크기 동일 수준. 배포 순간 격리 위험이 사실상 전체(위).
  - c2: 기존 포지션 값 변화 0(저장 본전 재사용 — S1~S4 보호선 · 다음 보호선 바이트 동일). 새 포지션은 c 와 같음(BE(1)). 의미 변화: 같은 세대 안에서는 비용 요율 설정이 바뀌어도
    본전이 따라가지 않음(지금은 따라가되, 올라가면 BE · taken 0 · r<1 에서 같은 B8 격리가 남 — 요율 상향 시 덜 보수적인 쪽으로 남는 것이 c2 의 대가).
  - b: 값 불변(선택기만).

## A-5. 시험 영향(사본 회귀)

사본 회귀, 무태그. 원문은 `experiments/regress/`. 이것은 **전체 `go test ./...` 가 아니다**. 후보 diff 가 닿는 패키지를 중심으로 축소한 범위다(아래 「미실행」).

| 실행 | HEAD(대조) | c | c2 | b | a |
|---|---|---|---|---|---|
| `internal/app/engine` 전체 | ok(1011s, `head-core.txt`) | FAIL 2: **11b** + A091(부하) | FAIL 2: **11b** + A091(부하) | — | — |
| engine `-run 'A084\|A220'` | (전체 ok 에 포함) | — | — | FAIL 1: **11b** | — |
| engine `-run 'A218\|A219\|A220'` | ok | — | — | — | FAIL 8: **11b** + A219 7(US 본전 리터럴 `102.12335692618807` ≠ `102.123356926189`) |
| `internal/exitpolicy` | ok | — | — | ok | ok |
| journal `-run 'Quarantine\|ReJudge\|Revision\|Rollback\|Rejudgement\|Selector'` | ok | — | — | ok | — |
| costs · risk | ok | — | — | — | costs FAIL 1 `TestBreakEvenCannotRunAwayAboveTheCap`(올림이 상한 `129.41176470588235` 를 넘음), risk ok |
| measure · console | ok | — | — | — | ok |

- **11b** = `TestA220ScaleInBreakEvenRiseIsStillQuarantinedLoudly`(a220 이 I1 을 「아직 격리됨」으로 못 박은 시험). c · c2 · b 는 E4 에서 격리가 사라져 뒤집힌다
  (`E4 toggle=false: cycle 2 quarantined=false … want the ambiguous_recovery quarantine`). 의도된 뒤집힘이므로 a223 구현에서 기대값을 바꿔야 한다.
- A091 `TestA091TheReportFitsItsShare` 는 부하에 따라 결과가 바뀌는 시간 시험이다. 부하 평균 36(20 코어, 병행 세션)일 때 worst 1.249s 로 share 750ms 를 넘었다.
  부하 14 에서 head · c · c2 를 단독으로 다시 돌리니 셋 다 ok 였다(`*-a091.txt`). 후보 회귀로 세지 않는다.
- b 는 개정을 3→4 로 올리는데도 journal · engine 의 개정 시험이 깨지지 않았다. 그 시험들은 상수를 참조하고 리터럴 3 을 쓰지 않는다.
- HEAD 의 환경 실패 3건(execgw a066 census 2: 사본에 `tools/` 없음, journal `TestA087…`: 사본에 `exit_slippage.sql` 없음)은 사본의 결함이다. 후보 diff 와 무관하다.
- 미실행: `cmd/tossctl`(engine 을 import 하는 유일한 비시험 패키지, `go list -deps` 실측)과 `-tags tossos_testseams`(HEAD 는 costs · risk 만 돌고 중단됨)는 돌리지 않았다.
  b 는 journal · engine 전체를 돌리지 않았고, a 는 execgw · journal 전체와 costs 에 의존하는 나머지 패키지를 돌리지 않았다.

## B. 저장 후보가 `SelectRecoverySnapshot` 에 닿는 생산 경로(HEAD `412636f8d` 재측정)

`rg 'SelectRecoverySnapshot\('` 비시험 .go 전 저장소: 정의 1 + 호출 4(파일 3) — a220 edit-surface 의 4 곳과 같음. CodeGraph 1.6.7: 비시험 호출 파일 3 개 같음.

| # | 호출 자리(AST) | saved 후보 출처 | 선택 **전** derivation 검증 | recomputed 출처 |
|---|---|---|---|---|
| 1 | `StoredExitSnapshot.validate` B1 L179 `SelectRecoverySnapshot(nil, s.Line)` | **없음(nil)** — 형태 검사용 | 해당 없음(저장 후보 없음). derivation 은 바로 뒤 L182 | 저장 line 자신 |
| 2 | `validateExitEventArmSuppression` L502 | `event.Evaluation.Saved.Snapshot` ← `decodeExitEventSnapshot`(L413) → `decodeStoredSnapshot` L543 → `validate()` L264 → L182 | **예** — 호출자 `hydrate…`(L413-425)가 세 JSON 을 모두 decode 한 뒤에만 L425 에서 부름 | 같은 경로(L416) |
| 3 | `Journal.recordExitJudgementTx` L548 | `current.Effective` ← `scanExitProgress` L708 `decodeStoredSnapshot`(실패 → `ErrExitSnapshotCorrupt`) | **예** | `validateJudgementSnapshot`(호출 L431 · B9) → L286 `stored.validate()` |
| 4 | `ExitObserver.trailingFloorMustYield` L169 | `m.state.Snapshot.Snapshot` ← journal exit_snapshot.go L694 `decodeStoredSnapshot` + L700-709 평탄화 열 대조 성공 시에만 L713 설정. 실패면 `result.Corruption` → `workingSet` L698-710 `stored_snapshot_corrupt` 격리 · `identityErr` → `judge` B3 L1046 에서 반환(선택에 안 감) | **예** | 이번 주기 엔진 평가(저장 아님) |

- 검증 없이 저장 후보가 선택기에 닿는 생산 경로: **0**. 저장 snapshot 을 읽는 나머지 두 자리(`exit_quarantine_list.go:80`, `exit_observation_refresh.go:252`)도 `decodeStoredSnapshot`(검증 포함)이고 선택기를 부르지 않음.
- 판단: 둘째 겹은 지금 막을 경로가 없다 → **YAGNI 후보**. derivation 이 못 잡는 것은 「입력과 line 을 함께 일관되게 위조(digest · 평탄화 열까지)」하는 DB 쓰기 주체뿐인데,
  그 위조는 선택기 안의 어떤 둘째 겹(B8 포함)도 구조적으로 가려낼 수 없다(입력이 평가기와 일치하므로) — 신뢰 경계(DB 쓰기 권한) 문제.
- 그래도 둘째 겹을 둔다면 후보는 「같은 단계에서 저장 후보의 NextTarget 이 앞서고 보호선 · 고점은 같지 않게 앞서지 않으면 saved_monotone 대신 거부」 류인데, 이것이 거부할
  정상 입력: ① 관측기 둘의 같은 주기 판정에서 먼저 커밋한 쪽이 1.0R 통과를 기록한 경우(a220 r1 P2-2 · 시험 6b `TestA220SameStageRetreatingTargetAloneKeepsTheSavedCandidate` 모양 —
  지금은 조용한 saved_monotone, 다음 주기 정상), ② rung · level 후퇴 + 보호선 · 고점 같음 쌍의 기존 stage<0 의미론(a220 design 「바뀌는 한 모양」). 둘 다 격리로 바뀌면 손절이 멈춘다.

## C. 추천(결정은 Manager)

1. **후보 c**(`breakEven` 의 수량 인자를 `"1"` 로, 생산 1 줄)를 추천. 근거:
   - 잡음의 근원은 q 가 수학적으로 약분되는데 float 로 곱했다 나누는 것(A-1). q 를 넣는 소비자는 엔진 하나뿐이고 Guardian · netrr · entryobservation 은 이미 `"1"` —
     정의를 하나로 맞추는 수리이지 새 반올림 관례를 만드는 것이 아니다(netrr.go L91-93 의 「한 정의」 원칙과 같은 방향).
   - 정상 상태 거부 0(X2), 손절 · 익절 · 사이징 값 변화 ≤ 2e-10 원(A-4), 선택기 · 평가기 · 저널 · 스키마 무변경, derivation 안전(X3 corrupt 0), 개정 상수 불변.
   - **배포 전제조건**: `ops-queries.sql` Q2(RATCHET · BREAKEVEN · taken 0 열린 행)가 0 행. 1 행 이상이면 그 행은 배포 순간 1 회 격리 · 손절 정지 후보(X3 S1)이므로
     c 대신 c2, 또는 그 행이 1.0R 을 지나거나 닫힌 뒤 배포.
2. c2 는 배포 순간까지 안전하지만(+7 줄) 「세대 안 본전 고정」 이라는 새 의미(요율 상향이 열린 포지션에 안 따라감)와 엔진 본전 경로가 저장 snapshot 을 읽는 새 결합이 생긴다 — Q2 가 0 이면 YAGNI.
3. b 는 값의 잡음을 그대로 두고 High-risk 선택기에 수치 허용오차 개념을 들여옴(개정 4) — 비추천(필요해지는 경우: 이미 I1 로 격리된 관리 중 포지션을 자동으로 풀어야 할 때. Q4 로 확인).
4. a 는 배포 순간 노출이 사실상 전체 RATCHET BE 포지션(④ · X3 S1)이고 diff 가 가장 크며 Guardian · netrr 값까지 바꿈 — 비추천. **평가기 안 반올림(a2)은 금지 수준**:
   모든 옛 RATCHET snapshot 을 `stored_snapshot_corrupt` 로 만들어 손절을 멈춘다(X3).
5. 질문 B: 둘째 겹 불필요(검증 없는 경로 0). 둘째 겹을 둔다면 거부할 정상 입력 두 모양(§B)을 먼저 시험으로 못 박을 것.

## D. 남은 불확실성

- 운영 비용 요율(설정 override)은 읽지 않음 — X1 은 DefaultModel · 합성 요율 둘로 같은 모양을 확인했을 뿐.
- 운영 a218 토글 상태 · 추가 매수 빈도 미확인(LADDER 가 본전 잡음에 닿는 유일한 길은 토글 ON 하한 — X3 S5, 격리 아님).
- US 진입가는 표본(17,349), KR 은 1,000~999,000 격자 전수 — 1,000 원 미만 · 100 만 원 이상 미측정.
- X3 는 시험 하네스(실제 저널 · 가짜 브로커) 두 빌드이지 운영 이미지 · 데몬이 아님. `cmd/tossctl` 시험은 사본 회귀에 넣지 않음(§A-5).
- c 뒤에도 남는 같은 모양의 다른 방아쇠: 운영자가 비용 요율을 **올려** 재기동하면 RATCHET BE · taken 0 · r<1 포지션은 본전이 올라 같은 B8 격리(기존 동작, c 가 바꾸지 않음 · c2 는 막음).
- b 의 허용오차(상대 1e-12)는 임의 선택 — a218 하한 상향이 그 안에 들 확률은 측정하지 않음(값 영향은 1e-12 상대 이내).
