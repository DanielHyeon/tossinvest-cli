# a223 편집 표면(tasks 1.3)

- 기준: worktree `feat/a223-break-even-digits-do-not-quarantine`, HEAD `26dcfc3d9`(Go 소스 = base `412636f8d` 와 같은 바이트 — `git diff --name-only 412636f8d HEAD` 중 `openspec/` 밖 0 줄).
- 줄 번호는 그 HEAD 의 소스에서 읽었다. 분기 번호는 이번 1.4 번들의 `ast.json`(`tools/logic-map`)과 1.1 산출물 `analysis/ast-evidence/`(같은 source_sha256) 기준.
- CodeGraph 는 **1.6.7**, primary checkout(HEAD `412636f8d`, clean — worktree 는 색인 없음, 같은 Go 바이트)에서 `codegraph_explore` 로 물었다. 결과는 `rg` · AST 로 다시 셌다.
- 운영 config · 저널 · 콘솔은 읽지 않았다. 시험 실행은 worktree 밖 사본(`git archive HEAD go.mod go.sum internal schemas fixtures cmd`)에서만 했다.

## 결론

| 항목 | 판정 |
|---|---|
| (1) `ExitObserver.breakEven` 호출자 | **생산 호출 2 자리**: `judge`(exitloop.go L1067) · `recordGivebackMarks`(a218_giveback.go L102). 메서드 값 참조 0. CodeGraph 1.6.7 「2 callers」 와 `rg '\.breakEven\b'` 2 줄이 같음. |
| (2) 수량별 본전에 기대는 소비자 | **0 — design 전제 성립.** 두 호출자와 그 하류(`raiseTrailingFloor` · `trailingFloorWatermark` · `judgeRatchet` → `RatchetInput.RealBreakeven` · `judgeLadder`)는 본전을 **1 주당 가격**으로만 쓴다(가격과 비교 · 배율 · max). 수량을 곱하거나 수량과 짝지어 저장하는 자리 없음. 저널 · 평가기는 본전을 다시 계산하지 않고 저장된 입력 문자열로 재평가한다. 생산의 다른 `BreakEvenSellPrice` 호출(Guardian · 순 RR)은 이미 `"1"`. |
| (3) 수량 공백 · 0 거절 → judge 가 판정하지 않음 | **AST 로 확인.** `breakEven` B2(L1096) → 오류 반환(L1097) → `judge` B6(L1068) → `alertRefused`(L1069, refused 래치) → `return nil`(L1070). L1073 `raiseTrailingFloor` · B7 switch(L1075) · `judgeLadder`/`judgeRatchet`(L1077/L1079)에 닿지 않음 — 평가 · 기록 · 주문 준비 0. 같은 주기 `recordGivebackMarks` 는 refused 래치(L91)로 그 포지션을 건너뜀. |
| (4) design 과 다른 점 | 두 가지(아래 §4): ① D1 뒤 **비용 층의 수량 거절이 사라짐**(float 범위 밖 수량 — 실측). B2 는 그대로라 「공백 · 0 거절 유지」 문장은 참이지만 거절 집합이 그만큼 좁아짐. ② 함수 doc 주석(L1083-1089)이 「*current* quantity … what a sale would actually be charged on」 이라 D1 과 모순 — 같이 고쳐야 함(design Impact 의 「한 줄(+ 한글 주석)」 범위 안). 정지 사유 아님 — Manager 판단 요청. |
| (5) D1 뒤 깨질 기존 시험 | **1 개: `TestA220ScaleInBreakEvenRiseIsStillQuarantinedLoudly`(11b)** — 의도된 뒤집힘. 근거: 영향 가능 패키지는 engine · cmd/tossctl 뿐(`go list -test -deps`), engine 무태그 전체(증거 A-5) · engine 태그 표적 · cmd/tossctl 표적을 후보 c 사본에서 실측(§5). |

## 1. 호출자 전수

| # | 호출 자리 | 조건(그 자리에 닿는 경로) | 오류일 때 | 근거 |
|---|---|---|---|---|
| 1 | `ExitObserver.judge` exitloop.go **L1067** `breakEven, err := o.breakEven(m)` | `judge` B1(L1036 시세 사용 가능) · B2(L1043 보류 발의 해제 아님) · B3(L1046 신원 오류 아님) 통과 뒤, `dropBreachedAdmittedFloor`(L1066) 다음. 시장 · 정책 종류 무관(KR · US · LADDER · RATCHET 모두). | B6(L1068) `alertRefused` · `return nil` — 그 주기 판정 없음 | judge `ast.json` calls `o.breakEven` L1067, branches B6 if L1068, returns L1070 |
| 2 | `ExitObserver.recordGivebackMarks` a218_giveback.go **L102** `if breakEven, err = o.breakEven(m); err != nil` | 토글 참 · 핸들 있음(L74) · 이번 주기 판정됨 · 신원 오류 없음 · refused 래치 아님(L91) · **시장 US 만**(L101). | `continue` — 그 포지션 눌림 기록 건너뜀(L103) | CodeGraph 소스 L98-105 |

- 검색: `rg -n '\.breakEven\(' --type go` → 위 2 줄. `rg -n '\.breakEven\b[^(]'` → 0(메서드 값 · 함수 인자로 넘기는 자리 없음). 정의는 exitloop.go L1090 하나.
- CodeGraph 1.6.7 blast radius: 「`breakEven` (exitloop.go:1090) — 2 callers in a218_giveback.go, exitloop.go」.
- 자리 2 는 `ParseMarket` 성공 · US 일 때만 부르므로 `breakEven` B1(시장 해석 실패)에 닿을 수 없다. 자리 2 가 B2 에 닿으려면 판정이 거절되지 않았어야 하는데, 같은 주기 `judge` 가 같은 `m` 으로 B2 오류를 받으면 `alertRefused` 가 refused 래치를 세워 L91 에서 먼저 빠진다.

## 2. 호출자마다 본전 값을 어디에 쓰는가

| 소비 자리 | 무엇과 비교 · 계산 | 수량을 쓰나 | 영향 |
|---|---|---|---|
| judge L1073 → `raiseTrailingFloor`(a218_trailing_floor.go L74) | L84 `trailingFloorWatermark(m, quote, breakEven, market)` → US 무장 `ScaledPrice(breakEven, "1.007")`(L141)과 watermark(가격) 비교 L145. L93 `ScaledPrice(breakEven, "1")` → L97 `MaxDecimal(floorBE, trail)` → L102 저장 보호선과 · L106 관측가와 비교 → L116 `m.state.Baseline = floor` | 아니오(전부 1 주당 가격끼리) | 토글 참 · 무장 후만. 판정 입력 보호선(RATCHET · LADDER) |
| judge L1079 → `judgeRatchet` L1128 `RatchetInput.RealBreakeven: breakEven` | 평가기 입력. 증거 A-1 표 3: `canonicalRatchetInput`(input digest) · `ratchetCandidate` BREAKEVEN 후보 = 본전 · `nextRatchetLine`(다음 보호선) · 저장 `RecoveryPolicy.Ratchet.Evaluation.Input.RealBreakeven` → `ValidateRecoveryDerivation` 은 **저장 문자열**로 재평가 · `SelectRecoverySnapshot` B8 | 아니오 — 평가기는 본전을 가격 후보로만 씀. `TakenRatioTotal` 은 비율 | RATCHET. 이번 결함(I1)의 경로 |
| judge L1077 → `judgeLadder` | 인자로 받아 L1213 재귀(`withoutTrailingFloor`)에 넘길 뿐 — `LadderInput` 에 본전 필드 없음(L1183-1205) | 해당 없음 | LADDER 는 L1073 하한을 통해서만 |
| `recordGivebackMarks` L106 → `givebackMarksFor`(L36) → `trailingFloorWatermark` L41 | US 무장 여유 `breakEven × 1.007` 과 watermark 비교(위와 같은 함수) | 아니오 | 토글 참 · US · 눌림 기록 여부 |

- 생산 `BreakEvenSellPrice(WithFloor)` 호출 전수(`rg -g '!*_test.go'`): exitloop.go L1099(이것) · risk/contract.go L222(`"1"`) · risk/netrr.go L98(`"1"`), 정의 costs.go L534 · L552. journal 은 주석(entryobservation.go L160 「the same BreakEvenSellPrice(entry, "1", market)」)뿐, **저널 · 평가기 안에서 본전을 다시 계산하는 자리 0**.
- 생산 `RealBreakeven` 쓰기(`rg -g '!*_test.go'`, exitpolicy 밖): exitloop.go L1128 하나.
- `o.opts.Costs` 는 인터페이스가 아니라 `costs.Model` 구조체(exitloop.go L203) — 다른 구현(수량별 고정 수수료 등)으로 바꿔 끼울 자리 없음. `EstimateTradeCost`(costs.go L485-514)는 commission · tax · fx 모두 `value × rate`.
- 따라서 「다른 호출자가 수량별 본전에 기대고 있음」 은 **아님**. 멈출 사유 없음.

## 3. judge 의 수량 거절 경로(AST)

`ExitObserver.breakEven`(L1090-1100, `function-logic/internal-app-engine--exitobserver.breakeven/ast.json`): B1 if L1092(`ParseMarket` 오류 → return L1093) · B2 if L1096(`quantity == "" || isZeroQuantity(quantity)` → return L1097 오류) · return L1099(`BreakEvenSellPrice`).

`isZeroQuantity`(L2099-2106): 공백 → 참, `riskcalc.CompareDecimal(q, "0")` 이 오류(평문 십진이 아님)거나 `≤ 0` 이면 참. 즉 B2 는 공백 · 해석 불가 · 0 · 음수를 거절한다.

`ExitObserver.judge`(L1034-1081, 1.1 산출물 `ast-evidence/engine--ExitObserver_judge.ast.json` 과 같은 source_sha256 `4d7dd7832ada25a3…` 로 재생성): B1 if L1036 · B2 if L1043 · B3 if L1046 · B4 if L1050 · B5 if L1060 · **B6 if L1068** · B7 switch L1075(B8 case L1076 · B9 case L1078). 반환 L1037 · L1044 · L1048 · L1062 · **L1070** · L1077 · L1079. 호출 순서: … `dropBreachedAdmittedFloor` L1066 → `o.breakEven` L1067 → `o.alertRefused` L1069 → `o.raiseTrailingFloor` L1073 → `o.judgeLadder` L1077 / `o.judgeRatchet` L1079.

→ `breakEven` 이 오류면 B6 의 `return nil`(L1070)이 L1073 이후 전부보다 앞이다. 평가(`Evaluate*Snapshot`) · 기록(`record` / `refreshObservation`) · 발의 · 주문 준비는 `judgeLadder` / `judgeRatchet` 안에만 있으므로 **그 포지션은 그 주기 판정되지 않는다.** `alertRefused`(L1950-) 는 포지션당 한 번 `EventExitJudgementRefused` 경보를 내고 `o.refused` 래치를 세운다. design D1 의 「수량 공백 · 0 거절 시 judge 가 그 포지션을 판정하지 않는다」 는 참.

D1 은 B1 · B2 를 건드리지 않으므로 이 경로는 그대로다. 바뀌는 것은 L1099 의 인자뿐.

기존 시험이 이미 B2 를 두 호출자 쪽에서 고정한다(1.4 커버리지 실측 `harness/btm-coverage.json`, 편집 전 HEAD): `TestA218AnUnpricedBreakEvenIsRefusedAsBefore`(a218_trailing_floor_internal_test.go L144, 태그 — 수량 "0" → `o.refused` 참 · 상태 seed 그대로 · 주문 요청 0) · `TestA219GivebackComputesEachUSBreakEvenOnly`(a219_us_trailing_floor_internal_test.go, 태그 — US 수량 "0" 포지션 눌림 기록 0 행). 둘 다 후보 c 사본 태그 실행에서 통과(§5-3). design 「시험」 5(수량 0 · 공백 거절 회귀)는 이 둘이 이미 맡고 있으므로 새로 쓸지는 RED 단계 판단. B1(시장 해석 실패)은 후보 시험 47 개 중 본문에 닿는 것 0.

## 4. design 과 다른 점

### 4-① 비용 층의 수량 거절이 사라진다(좁아지는 거절 집합)

지금은 B2 를 통과한 수량도 `BreakEvenSellPrice` 안의 `parsePositive("quantity", …)`(costs.go L557 · B2 L558) · 곱 `price × qty`(L565 → L566 `EstimateTradeCost` 의 유한성 검사)가 한 번 더 거른다. D1 뒤에는 수량을 넘기지 않으므로 이 둘째 거름이 없다. 실측(스크래치 사본 탐침, DefaultModel, KR 진입 70000):

| 수량 문자열 | `isZeroQuantity`(B2) | 지금 `BreakEvenSellPrice(70000, q, kr)` | D1 뒤 |
|---|---|---|---|
| `1` 뒤 0 400 개(401 자리 정수) | 통과(평문 양수) | 오류 `quantity "1000…" is not a decimal`(ParseFloat 범위 초과) → judge 거절 | 오류 없음 → 판정 |
| `0.` 뒤 0 400 개 + `1` | 통과 | 오류 `quantity "0.000…1" must be positive`(float 아래 넘침 → 0) → judge 거절 | 오류 없음 → 판정 |
| `1` 뒤 0 300 개 | 통과 | 오류 없음(곱 7e304 유한) | 오류 없음 |

- 현실 포지션 수량에서는 닿지 않는 모양이다(주문 · 체결 수량은 float64 로 오가는 값). 방향은 「거절(판정 정지) → 판정(손절 가능)」 이다. 청산 주문 단계는 별개로 수량을 `floatOf`(L1908 → L2115, `strconv.ParseFloat`)로 읽는다 — 범위 초과는 거기서 오류, 아래 넘침은 0 으로 읽힘(코드 읽기, 미실측).
- 그래도 design D1 의 「기존 거절은 그대로 둔다」 와 문자 그대로는 다르다. B2 문법(riskcalc 평문 십진)만 남는다는 사실을 Manager 가 받아들일지 판단 요청. 새 가드 제안이 아니다(tasks: 새 가드 · 정책은 Manager 결정 전 구현 금지).

### 4-② 함수 doc 주석이 D1 과 모순

exitloop.go L1083-1089: 「It is priced against the frozen entry price and the position's *current* quantity, because that is what a sale would actually be charged on.」 — D1 뒤에는 거짓이다. proposal Impact 의 「`breakEven` 한 줄(+ 한글 주석)」 범위로 고칠 수 있으나, 주석 줄이 함수 범위(L1090-1100) 밖이라 FLM 번들 범위 밖 편집이다(gate ⑤ 는 함수 본문만 셈 — 번들 요구 수 변화 없음).

## 5. 본전 값을 단언하는 기존 시험과 D1 뒤 깨질 시험

### 5-1. 영향 가능 패키지

`breakEven` 은 engine 패키지의 비공개 메서드다. `go list -test -deps` 로 `internal/app/engine` 에 기대는 패키지를 셌다(무태그 · `tossos_testseams` 둘 다 같은 답): `cmd/tossctl`(+ 그 시험) · `internal/app/engine`(내부 · 외부 시험). **journal · exitpolicy · costs · risk 의 시험은 engine 을 import 하지 않으므로 D1 로 결과가 바뀔 수 없다**(그 시험들은 본전을 리터럴이나 `BreakEvenSellPrice` 직접 호출로 만든다).

### 5-2. 본전을 단언하는 시험 전수(`rg -il 'break.?even|RealBreakeven' -g '*_test.go'`)

| 패키지 | 파일 | D1 의 영향 |
|---|---|---|
| engine | `a220_same_stage_recovery_test.go` | **11b 가 깨짐**(아래). 나머지 a220 시험은 수량 10 고정(`a220Run(…, "10", …)`) — 수량 변화 없음 |
| engine | `a218_trailing_floor_test.go`(무태그) · `a218_trailing_floor_internal_test.go`(태그) · `a219_us_trailing_floor_test.go`(무태그) · `a219_us_trailing_floor_internal_test.go`(태그) | 기대 본전을 `BreakEvenSellPrice(entry, 픽스처 수량, market)` 으로 계산해 엔진 보호선과 비교. 쓰는 (진입, 수량, 시장) 쌍 전부에서 BE(q) = BE(1) 바이트 동일(탐침 실측: KR 70000×10 · 10000×10, US 70000×10 · 100×1 · 200×1 · 0.5123×1000 · 23.45×3) → 기대값 · 엔진 값 모두 불변 |
| engine | `adoption_manage_forward_test.go` | 보호선을 범위(69000~72000)로만 단언 — 불변 |
| engine | `a094_exit_clear_test.go` | `LevelBreakeven` 상수만 씀 — 본전 값 무관 |
| engine(태그) | `a150_exit_protection_test.go` · `a218_admitted_floor_breach_test.go` · `a159_protection_restart_test.go` | 엔진 판정을 돌림(본전 문구 없음). a150 픽스처 수량 1. 실측으로 확인(§5-3) |
| cmd/tossctl | `a111_httpapi_exit_freshness_test.go` | 저장 snapshot 시드에 리터럴 `RealBreakeven: "201"` — `breakEven` 을 안 거침 |
| journal(12) · exitpolicy(8) · costs(3) · risk(4) | (5-1 의 이유로 생략 — 파일 목록은 `rg` 재현 가능) | engine 을 import 하지 않음 → 불변 |

### 5-3. 실측(후보 c 사본 = design D1 과 같은 한 줄)

사본 둘: `head`(무변경) · `candc`(`experiments/candidate-c.diff` 적용 — L1099 수량 인자 → `"1"`, design D1 과 같은 줄). 2026-12-04, `GOFLAGS=-buildvcs=false`(trimpath 없음), 원문 로그는 worktree 밖 스크래치(`…/scratchpad/a223-impl/regress-{head,candc,a159}.txt`).

| 실행 | head | candc |
|---|---|---|
| engine `-tags tossos_testseams -run 'A084\|A150\|A218\|A219\|A220'`(태그 내부 시험 a150 · a218 내부 · a218 admitted · a219 내부 포함) | `ok … 73.947s` rc=0 | `--- FAIL: TestA220ScaleInBreakEvenRiseIsStillQuarantinedLoudly` · `a220_same_stage_recovery_test.go:210: E4 toggle=false: cycle 2 quarantined=false reason="", want the ambiguous_recovery quarantine` · `FAIL … 67.395s` rc=1 — **실패 1 개뿐** |
| engine 무태그 같은 `-run` | `ok … 43.279s` rc=0 | 같은 11b 하나 FAIL(같은 줄 · 같은 메시지) `38.109s` rc=1 |
| engine `-tags tossos_testseams -run A159 -v`(4 시험) | PASS 4 · `ok 5.247s` rc=0 | PASS 4 · `ok 5.166s` rc=0 |
| cmd/tossctl `-run` 엔진 관측기를 만드는 시험 파일 8 개의 시험 34 개(a090 · engine_assembly · a092 · engine_runtime_branch · a129 · engine · a163 · a111 — `rg -l 'ExitObserver\|ObserveOnce\|RealBreakeven' cmd/tossctl -g '*_test.go'`) | `ok … 6.261s` rc=0 | `ok … 6.076s` rc=0 |
| (증거 A-5) engine 무태그 **전체** | ok(1011s) | FAIL 2: 11b + A091(부하 시간 시험 — 부하 14 단독 재실행 ok) |

- 표적 실행이 11b 를 포함하므로 「FAIL 1 개뿐」 은 그 `-run` 집합 안의 진술이다(집합 밖은 증거 A-5 의 무태그 전체가 덮음).

### 5-4. 깨질 시험 목록(예상 이유)

| 시험 | 깨지는 단언 | 이유 | 처리 |
|---|---|---|---|
| `TestA220ScaleInBreakEvenRiseIsStillQuarantinedLoudly`(engine, 무태그) | B3: `E4 toggle=false: cycle 2 quarantined=false reason="", want the ambiguous_recovery quarantine` | 수량 6 → 7 에서 본전이 …248995 → …248997 로 오르던 것이 D1 뒤 둘 다 BE(1) = 70351.40562248995 — 다음 보호선이 같아 B8 거부 · 격리가 사라짐 | design 「시험」 4 — 이름 · 기대를 새 규칙(격리 0 · 이후 손절)으로 재정의(3.1 RED). FLM 번들 1.4 |

- 부하 시간 시험 `TestA091TheReportFitsItsShare` 는 증거 A-5 에서 부하 36 일 때 head 와 무관하게 실패했고 부하 14 단독 재실행에서 ok — 후보 회귀로 세지 않는다(증거 그대로).
- 미실행 범위: engine 태그 전체(`make test-seams` 의 engine 부분 — a112 · a166 · strategy 등 진입 · 배선 시험, `breakEven` 호출자 경로 밖)와 cmd/tossctl 의 나머지 시험(엔진 관측기를 만들지 않는 것), `-race`. 무거운 전체 시험은 지시(병행 세션)로 돌리지 않았다.
