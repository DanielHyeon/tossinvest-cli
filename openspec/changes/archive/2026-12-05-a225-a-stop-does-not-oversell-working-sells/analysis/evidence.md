# a225 증거 — 발의 없는 손절이 다른 intent 의 작업 중 매도 위에 전량을 낸다

- base: `c95e5c8dc8422f3163ec701b62dc46f881148415`(main, `base-commit.txt`). **생산 코드 · 기존 시험 무변경** — 새 시험 파일 둘만
  (`internal/app/engine/a225_evidence_probe_test.go`, `internal/execgw/a225_evidence_classify_internal_test.go`, 둘 다 증거 전용).
- 분기 근거: `ast-evidence/*.ast.json`(`tools/logic-map`, 17 함수) → `ast-evidence/INDEX.md`(`ast_index.py` 생성). 아래 B 의 줄 번호는 전부 그 열거에서 옴.
- 호출 사슬: `rg` + CodeGraph 1.6.7 `codegraph_explore`(primary checkout 색인, HEAD 같음) — `Gateway.Place` 의 생산 호출자는
  `internal/flatten/liquidate.go` · `internal/app/engine/exitloop.go` · `internal/strategydispatch/adapters.go`(매수) 셋, rg 와 일치.
- 운영 config · 저널 · 콘솔 · 엔진 · 브로커 접근 0. 합성 저널만.
- Function Logic Map: not-applicable — 기존 Go 함수 본문 수정 0(새 시험 파일 둘), gate ⑤ required 0.

## 결론 한 줄씩

| | 답 |
|---|---|
| A | **재현됨**(main): 보유 10 · 발의 없음 · 다른 intent 접수 확정 매도 4 · 시세 67900 → `placed=[005930 sell x10] cancels=0 pending="BASELINE_BREACH_EXIT"`. 매도 Source(`engine` · `flatten-all`)와 무관. |
| B | 손절이 작업 중 매도 위로 나가는 조건은 7 개의 AND(아래 B 표). 결함 자리는 `clearTheSymbol` B8 L1773 `if !buy && !withPending { continue }` 하나이고, 그 뒤의 어느 판정(applyFloor · Guardian · 게이트웨이)도 작업 중 매도 합을 보지 않음(RECONCILE 하한만 예외). |
| C | 생산에서 「무장 발의가 아닌 원장 매도」를 만드는 생산자는 **`tossctl flatten-all` 하나**(사람 실행 · mutating · 토글 없음 · enginelock 안 잡음 → 엔진과 동시 실행 가능). 엔진 자신의 청산 매도 · 사다리 · a221 · 편입 · 정책 명령은 발의를 쥔 채로만 주문이 살아 있어 경로 아님(코드 근거 C 표). 원장 밖 매도(앱 · `tossctl order`)는 목록에 아예 안 보이는 **형제 경로**. |
| D | 저장소 측정: 작업 중 지정가 매도는 매도가능수량을 예약함(M29 US 115→114, M33 KR 6→5), 매도가능 초과 매도는 `422 insufficient-sellable-quantity`(M30 · M33). **단 측정한 초과는 「보유 = 매도가능」 상태의 보유+1 뿐 — 「보유 이하 · 작업 중 매도 때문에 매도가능 초과」는 미측정(문구로 추정만).** 공식 OpenAPI 계약(`docs/migration/openapi.latest.json`)에는 이 code 가 없음. |
| E | 브로커가 측정대로 거절하면 **초과 매도는 안 나지만 손절이 0 주**: 주기(기본 2초)마다 10 주 제출 → 422 → FAILED_CONFIRMED → 해제 → 재발의, 작업 중 매도가 끝날 때까지 무기한(시세 위 지정가면 하락 중엔 안 끝남). critical `exit.proposal_refused` 가 주기마다 Notify, 지연 경보(30초)는 안 남(이 갈래는 noteDelay 를 안 부름). 백오프 없음. |
| F | `analysis/ops-queries.sql` Q1 · Q1d · Q2 · Q3 · Q4a-d — 합성 저널에서 기대값 단언 통과(`TestA225EvidenceOpsQueries`). `A225_OPS_DB=<사본>` 으로 같은 시험이 운영 사본을 읽기 전용으로 셈. |
| G | 후보 넷(취소 · 상한 · 매도가능 읽기 · 422 처리) — 결정 없음, 각자 뒤집는 시험 · a221 상호작용 · 불변식 4/6 방향은 G 표. |

## A. 재현(`analysis/probe.txt` 원문)

탐침 `internal/app/engine/a225_evidence_probe_test.go`(지금 동작을 단언 — 수리가 뒤집어 RED 로 씀):

- **P1** `TestA225EvidenceP1StopSubmitsFullOverAWorkingSell/{engine,flatten-all}` — 리뷰어 탐침과 같은 픽스처를 하네스 기본(`a218Harness`, 진짜 Guardian ·
  진짜 원장)으로. 결과 둘 다 `live_before=1 placed=[005930 sell x10] cancels=0 err=<nil> pending="BASELINE_BREACH_EXIT"`.
- **P2** `TestA225EvidenceP2RejectedStopLoopsEveryCycle` — 제출자를 「매도가능 = 보유 − 원장 작업 중 매도, 초과면 422 insufficient-sellable-quantity
  기록(FAILED_CONFIRMED · `dispatch_rejected_by_broker`)」 으로 흉내(측정 M29 · M30 · M33 만 옮김). 5 주기 내내 `placed=[005930 sell x10]` · 거절 · `pending=""`
  · `live_sells=1` · `refused_alerts` 1→5 · `delayed_alerts=0` · `PROPOSAL_REFUSED` 5.
- **P3**(대조) `TestA225EvidenceP3BrokerStandInAcceptsWithinSellable` — 흉내 브로커 보유 14(매도가능 10)면 같은 손절이 접수 · 무장 유지 → P2 의 거절이 흉내 제출자 결함이 아님.
- **execgw** `TestA225EvidenceInsufficientSellableIsADefinitiveGenericRejection` — 진짜 `classifyMutation` 에 `APIError{422, code insufficient-sellable-quantity}`:
  `class=REJECTED reason=dispatch_rejected_by_broker detail_has_code=true`. code 목록(`refusal_code.go:47-49`)에 없어 일반 422 확정 거절이 됨 → P2 의 흉내 기록 모양과 같음.

리뷰어 탐침(`…/a221-review/impl/branch/internal/app/engine/zz_review_probe_test.go`)은 읽기만 함 — 같은 픽스처(보유 10 · `a094RecordSell("old-sell",4,72000,CONFIRMED)` · 67900)이고 단언 없이
로그만 찍음. P1 은 그 모양에 단언 · Source 두 갈래를 더함.

## B. 분기 지도(AST — `ast-evidence/INDEX.md`)

사슬: `ObserveOnce` → `judge` → `EvaluateRatchet`/`EvaluateLadder` → snapshot → `record` → `clearTheSymbol` → `RecordExitJudgementResult` → `submit` →
`applyFloor` → `IssueReduction`(`evaluateReduction`) → `Place` → 게이트웨이 `submit` → `checkSymbolFree` → `unsettledFor`.

손절이 **접수 확정된 다른 intent 의 엔진 원장 매도가 작업 중인 종목에** 제출되는 조건(전부 AND):

| # | 조건 | AST 자리 |
|---|---|---|
| 1 | 무장 발의 없음 → 손절 발의의 `CancelPendingFirst=false` | ratchet `EvaluateRatchet` B16 L422(이탈) · B17 L423(손절 자신이 무장이면 억제) · L432 `CancelPendingFirst = PendingAction != None`; ladder `EvaluateLadder` B24 L436 · B25 L439 · L447 |
| 2 | 이번 주기에 a150 admitted floor 커밋 대기 아님 | `record` B5 L1441(`orderable && m.floorExpectedState != nil` → 그 주기 무장 안 함) |
| 3 | 손절은 전량 청산이라 치움 경로로 들어가고 `withPending=CancelPendingFirst=false` | `record` B7 L1446 `isFullExit` · B8 L1447(재판정 보류는 익절만) · `o.clearTheSymbol` L1474 |
| 4 | 같은 종목 미종결 attempt 없음 | `clearTheSymbol` B3 L1748(`len(unsettled) > 0` → 치움 미완료) |
| 5 | 그 매도에 접수 확정된 엔진 취소가 없음(있으면 종결 대기 = 보류) · 취소 조회 성공 | `clearTheSymbol` B5 L1760 · B6 L1767 · B7 L1768 |
| 6 | **매도 + 발의 없음 → 건너뜀(결함 자리)** | `clearTheSymbol` **B8 L1773** `continue` → B14 L1826 거짓 → 반환 L1839 `cleared=true` |
| 7 | RECONCILE 하한이 그 종목에 걸리지 않음(걸리면 `min(보유, 매도가능) − 로컬 작업 중 매도`로 깎음) | `applyFloor` B1 L1854 · B4 L1871(`!applies` → 수량 그대로); `reconcileFloor.ConfirmedFloor` B2 L197 · `localOpenSells` L243 |

그 뒤 어느 판정도 작업 중 매도 합을 보지 않음:

- Guardian `evaluateReduction` B4 L241: `수량 > HeldQuantity` 만 거절. `HeldQuantity = m.position.Quantity`(원장 투영, `submit` L1604) → 10 ≤ 10 허용.
- 게이트웨이 `checkSymbolFree` B2 L808 미종결 attempt 만 거절(B1 L805 는 조회 오류), B3 L814 `!plan.raisesExposure`(매도)면 즉시 허용 — 작업 중 매도 합 검사 없음.
- 제출 수량 = `snapshot.ProjectedQuantity` = 포지션 수량 × 비율 1(`snapshot.go` `ProjectWholeShares(quantity, ratio)`).

대조(지금 막히는 갈래): 무장 발의가 있으면(`withPending=true`) B8 을 지나 다른 intent 매도도 취소 → 접수돼도 「종결 대기」로 보류(시험
`TestA094AnotherIntentsCancelledSellStillHoldsTheStop`), 그리고 이미 엔진 취소가 접수된 매도는 발의 유무와 무관하게 보류(B6, `TestA094ACancelledSellStillHoldsTheStopAfterTheProposalIsReleased`).

**지금 동작은 의도된 결정이었음**: a094 design 「자기 방향 미체결의 부재 확인 — 3판에서 철회」(`archive/2026-09-30-a094-…/design.md:1324-1349`) ·
시험 3.D1 `TestA094AnOwnSideSellDoesNotWithholdAStopWithoutAProposal`(`a094_exit_clear_more_test.go:113-122`) · a094 review A9 「발의 없는 주기에 다른 intent 의 엔진 매도는
청소 안 함 — 범위 밖」(`review.md:1251`). 철회 사유 1 은 「엔진 자신의 두 번째 매도는 `armExitProposalTx` 가 거부」 — **무장 발의의 매도에만 맞고, 발의가 아닌 원장 매도(flatten-all)는
그 전제 밖**. 사유 2 는 「사용자 앱 매도가 손절을 영구 보류」 — 앱 매도는 원장 목록에 없어 원장 매도에 한정한 수리에는 해당 없음(단 G 의 오래된 행 위험이 같은 모양으로 남음).
main spec(`openspec/specs/exit-policy/spec.md`)에는 이 모양의 명시 시나리오가 없음.

## C. 도달 경로 — 무장 발의가 아닌 작업 중 SELL 을 원장에 만드는 생산자

`LiveOrdersForSymbol`(`internal/journal/fills.go:1854-1883`)은 Source · 거래일을 거르지 않음: 계좌 · 시장 · 종목의 CONFIRMED PLACE/AMEND 중 종결 스냅숏 없는 것 전부.
원장에 attempt 를 쓰는 곳은 게이트웨이 `Prepare`(`gateway.go:548`) 하나(그 밖 `journal.Run` 생산 호출자 0).

| 후보 | 코드 근거 | 생산 배선 · 토글 | 이후 `withPending=false` 손절과 공존? |
|---|---|---|---|
| **flatten-all 청산 매도** | `flatten/liquidate.go:506` `Gateway.Place`(Source `"flatten-all"`, `cmd/tossctl/flatten.go:249`), 매도가능 기준 공격적 지정가(`flatten.go:84-85`) | 배선됨: `tossctl flatten-all`(`mutating: true`, TTY 확인 문자열, 토글 없음). **enginelock 을 안 잡음**(`enginelock.Acquire` 호출자: engine · engine_reconcile · verify · console · a206 — flatten 없음), 같은 기본 저널(`journal.DefaultPath`, `engine.go:187-196` · `flatten.go:231-237`). 엔진 exit 루프는 flatten 진행을 안 읽음(`ActiveFlatten` 엔진 호출 0) | **예** — 사람이 엔진을 켠 채 flatten-all 을 돌리고, 그 지정가가 체결 전인 동안 시세가 손절선 아래면 P1 모양. 매도는 첫 단계에서 엔진 매도를 모두 취소한 뒤 나가므로 이 손절 직전 원장엔 flatten 매도만 남음 |
| 엔진 청산 발의 매도(익절 · 손절 · 사다리 rung) | 발의 해제 자리 전수(`pending_action = NULL` 쓰기 3 곳 — `rg` 비시험 `internal/journal`, SQL 줄 467 · 736 · 895): `ResolvePending`(`apply_hook.go:460`, 호출 `ApplyExitFill` B11 L1014 — **terminal 체결에서만**) · `clearExitProposalTx`(`:873`, `release` = 입증된 비수용만 · `ReleaseClearedExitProposal` = 치움 뒤) · `resetExitStateForReadoptTx`(`:714`, READOPT — `position_policy.go:219-224` 가 발의 중이면 거절) | 배선됨, exit 루프는 자동화 게이트 아래(`exitwiring.go` `ErrExitObserverUnavailable`) | **아니오** — 주문이 살아 있는 동안 발의가 늘 무장 → 손절은 `CancelPendingFirst=true`(ratchet L432 · ladder L447) |
| 거절 · 해제된 이전 발의의 주문 | `submit` 해제 갈래(L1591 0주 · L1610 Guardian · L1627 intent · L1669 SymbolInFlight · L1696 확정 거절/미전송)는 모두 주문 없음; IN_DOUBT · 미상(L1657 · L1672)은 무장 유지 | — | **아니오**(코드상). 예외: 운영자가 실제론 접수된 UNRESOLVED attempt 를 비수용으로 닫으면 브로커엔 살아 있고 원장엔 없음 → 아래 「원장 밖」 모양 |
| LADDER rung 매도 | 위 「엔진 청산 발의」와 같음 | LADDER 정책일 때 | 아니오 |
| a221 재판정(미병합) | `exit_after_clear.go`(a221 HEAD 4e1ed9aec): 새 매도 없음; 재판정 판의 치움은 새로 읽은 발의로 `withPending` 을 정함, 첫 판이 `withPending=true` 로 매도를 모두 취소한 경우에만 표시 | 미병합 | 아니오(새 생산자 아님). a221 시험 `TestA221NoProposalCancelsNoSell`(`a221_after_clear_test.go:410-424`)이 이 결함을 「HEAD 동작 · issues I-A」 로 고정 |
| 대사 편입(adoption) | 편입은 포지션 · exit 행만 만듦, 매도 0 | 배선됨 | 아니오(원장 매도 생산 없음). 편입 보유에 사람이 앱에서 건 매도는 「원장 밖」 |
| 다른 정책의 부분 익절 | 포지션당 정책 하나 · 발의 하나(`exit_states.pending_*` 한 벌); 정책 명령 RELEASE · READOPT · REAPPLY 는 발의 중 거절 | — | 아니오 |
| 전략 디스패치 · tracer | `strategydispatch/adapters.go:112` · `tracer.go:445` 모두 `Side: "buy"` | — | 해당 없음(매수 — 매수는 `withPending` 무관 취소) |
| 보호(조건주문) 컨트롤러 | `protection/controller.go:540` `DesiredProtectionQuantity` 는 openSell 을 뺌; 생산 생성자 호출 0(`gateway.go:314` 는 readiness 어댑터만) | **미배선** | 해당 없음 |
| **원장 밖 매도(형제 경로)** | 앱 · `tossctl order`/ops 주문은 `trading.Service` 직행(`internal/ops/write_operations.go:191` · `:241`) → `mutation_attempts` 없음 → `LiveOrdersForSymbol` 에 안 보임. 2026-08-02 042660(사람 매도가 매도가능을 0 으로, `exit_stop_sold_nothing.go:7` · `docs/operations.md:800-807`)이 실제 사례(그때는 RECONCILE 하한이 0 주로 깎음) | — | **예**, RECONCILE 이 아니면 조건 7 이 안 걸려 P2 와 같은 「주기마다 422」 가 됨. 원장 매도에 한정한 수리(G1 · G2)는 이것을 못 막음 |

## D. 브로커가 하는 일 — 저장소에 있는 것

- **측정**(`openspec/changes/verify-execution-capability/measurements.md`, 사람 승인 실측):
  - M29(US) · M33(KR): 작업 중 지정가 매도 1 주가 매도가능수량을 예약(115→114, 6→5).
  - M30(US) · M33(KR): 「보유 초과 매도는 `422 insufficient-sellable-quantity`(“주문수량이 일반매도가능수량을 초과하였습니다”)」, 부분 매도 수락, 전량 매도 `unverified`.
  - M13 · M34: 조건주문은 매도가능을 예약하지 않음(원장 매도 경로와 무관 — 보호 컨트롤러 미배선).
- 측정 방법의 한계(`internal/verifylive/steps.go:526-541` · `plan.go:683-689`): 초과 매도 수량 = **시작 시 매도가능 + 1**, 그 직전 부분 매도는 취소됨 → 측정한 것은 「보유 = 매도가능」 상태의
  보유+1. **「보유 이하지만 작업 중 매도 때문에 매도가능 초과」(이 결함의 모양)는 직접 측정된 적 없음** — 문구(일반매도가능수량 초과)와 M29/M33 예약으로 같은 422 일 것이라 추정만 함.
- 공식 계약(`docs/migration/openapi.latest.json` `POST /api/v1/orders` 오류 예시): `insufficient-sellable-quantity` 없음(400 invalid-request 류 · 409 `opposite-pending-order-exists` · 422 `insufficient-buying-power` 등만).
  `GET /api/v1/sellable-quantity` 응답 `sellableQuantity`(KR 정수 · US 소수) — 예약 의미는 계약에 서술 없음. spec 도 「매도가능수량의 의미는 `[미측정 — 2b]`」(`order-execution/spec.md` RECONCILE 절).
- 이 빌드의 분류(A 의 execgw 탐침): 그 422 는 일반 확정 거절(`dispatch_rejected_by_broker`, FAILED_CONFIRMED) — 원장 reason_code 로는 다른 422 와 못 가르고 detail 에만 code 가 남음.
- `docs/trading/error-codes.md:34 · 48` 은 WTS 관찰 기반 「예상」 목록(“insufficient sellable quantity”) — 공식 경로 근거 아님.
- **모름**: (i) 위 미측정 모양에서 브로커가 거절하는지 · 매도가능만큼 부분 접수하는지 · 접수하는지; (ii) 거절이 422 인지 다른 status 인지(409 면 code 목록 밖이라 **IN_DOUBT** 로 분류돼 발의가 무장된 채 종목이 동결 — `classify.go` B8 L84 → `ClassifyHTTPMutation` 비확정 status); (iii) 시장가 손절의 경우; (iv) US 소수 수량.

## E. 거절되면 — 효과 사슬

`submit` default 갈래(B15 L1682 → `alertProposalRefused` L1687 → `release(ProposalRefused)` L1696):

1. 주기 k: 손절 무장 → 10 주 Place → 422 → FAILED_CONFIRMED(`classifyMutation` B8 L84 → status 422 확정 거절) → critical `exit.proposal_refused`
   (`obs/event.go:391` critical, key `…|포지션|BASELINE_BREACH_EXIT|레벨`) → 발의 해제 · `PROPOSAL_REFUSED` exit 이벤트 · 거절 로그 줄(같은 서명은 한 번, `exit_order_log.go:202-215`).
2. 주기 k+1(기본 2초, `DefaultExitObservationInterval` `exitloop.go:101`): 같은 이탈 → 다시 발의(spec 「브로커가 청산 주문을 거부한다 … 발의는 종전대로 해제되어 다시 발의된다」) → 1 반복.
3. 끝나는 조건: 그 작업 중 매도의 종결(체결 · 취소 · 만료) 또는 시세 회복. **유계 아님** — 시세 위 지정가(P2 의 72000)는 하락 중 체결되지 않음. flatten-all 의 공격적 지정가면 보통 짧음(미측정).
4. 그동안 손절 0 주. 한 번도 「작업 중 매도 + 손절 > 보유」 가 브로커에 남지 않음(거절이 막음) — **E 아래에서 결함의 실효는 초과 매도가 아니라 보호 정지(불변식 4)**.
5. 경보: 주기마다 `Notify`(P2 의 fake 는 5 회 셈) — 운영 outbox 의 같은 key 중복 제거 여부는 이 change 에서 재지 않음. **지연 경보(`exit.liquidation_delayed`)는 안 남** — 이 갈래는 `noteDelay` 를
   안 부르고(`submit` AST: noteDelay 는 L1668 SymbolInFlight 갈래뿐), P2 `delayed_alerts=0`. 매 주기 브로커 POST 1 회(Critical 예산) — 백오프 없음.
6. 만약 브로커가 접수한다면(D 의 미측정 (i)): 작업 중 4 + 손절 10 = 14 > 보유 10 — 두 주문이 다 체결되면 초과 매도(미측정 가정).

## F. 운영 노출 질의 — `analysis/ops-queries.sql`

`sqlite3` CLI 가 이 기계에 없어 실행은 시험으로: `A225_OPS_DB=<사본 경로> go test -run TestA225EvidenceOpsQueries -v -count=1 ./internal/app/engine/`
(합성 단언 통과 뒤 `file:<경로>?mode=ro` 로 열어 `OPS OPS-COPY Qn rows=[…]` 만 찍음). 결과는 개수 · 범주뿐.

| 질의 | 돌려주는 것 | 합성 저널 검증(`TestA225EvidenceOpsQueries`) |
|---|---|---|
| Q1 | 열린 관리 포지션 중 무장 발의가 아닌 작업 중 매도가 있는 것: `source · no_proposal/proposal_armed · latest_day/older_day · positions · sells` — **`no_proposal` 행이 결함 노출 모집단**, `older_day` 는 종결 스냅숏이 안 온 지난 거래일 행(실제 주문 없을 수 있음 — G1 · G2 위험의 크기) | A: `engine\|no_proposal\|latest_day\|1\|1`, C: `engine\|proposal_armed\|…\|1\|1` |
| Q1d | 분모: 열린 관리 포지션 수(발의 유무별) | A: `no_proposal\|1` |
| Q2 | 과거 손절 PLACE attempt(`exit_events.action` 손절 + `proposed_intent_id`) 를 최종 상태 · 사유 · `over_working_sell/no_other_working_sell` 별로 | B: `FAILED_CONFIRMED\|dispatch_rejected_by_broker\|over_working_sell\|2`, C: 접수 1 행 추가 |
| Q3 | 확정 거절된 매도 attempt 를 source · reason_code · detail 속 브로커 code 별로 | B: `engine\|dispatch_rejected_by_broker\|insufficient-sellable-quantity\|2` |
| Q4a · Q4b | flatten_sagas(단계 · dry_run) · flatten_steps(종류 · 상태) 개수 | 0 행(구문 · 실행만 검증, 양성 행 미검증) |
| Q4c | 매도 PLACE attempt 를 source · 상태별(flatten-all 대 엔진) | `engine\|CONFIRMED\|1 · engine\|FAILED_CONFIRMED\|2 · engine/test\|CONFIRMED\|1` |
| Q4d | 원장 밖 매도의 흔적: 수량을 줄인 보정(kind 별) · `ADJUSTMENT_CLOSED` 개수 | `exit_event:ADJUSTMENT_CLOSED\|0`(보정 감소 양성 행 미검증) |

근사(파일 머리에도 적음): 「작업 중」 은 `LiveOrdersForSymbol` 의 소유 모호 제외 · 정정 계보 해소를 하지 않음. Q2 의 「그때 작업 중」 은 `settled_at ≤ 손절 recorded_at` 이고
그 시각 전 종결 스냅숏이 없음 — `fill_snapshots` 는 주문당 마지막 스냅숏 하나라 종결 뒤 다시 쓰인 행은 시각이 늦게 잡힐 수 있음(과대 계상 방향).

## G. 수리 후보(결정 없음)

| 후보 | 하는 일 | 뒤집는 시험 · 계약 | a221 상호작용 | 불변식 4(즉시성) · 6(보수 방향) |
|---|---|---|---|---|
| G1 발의 없이도 손절이 원장 매도를 취소(같은 종결 증거 대기) | B8 L1773 의 `!withPending` 조건 제거(또는 손절일 때만) | 3.D1 `TestA094AnOwnSideSellDoesNotWithholdAStopWithoutAProposal`; a221 `TestA221NoProposalCancelsNoSell`(병합 시); 탐침 P1 · P2; `clearTargets` 의미(`exit_held_proposal.go:89-97` 「매도는 발의가 있을 때만」) → `onlyEngineCancelsInFlight` 계수; a094 design D2 3판 철회 결정을 뒤집음 | a221 이 같은 함수의 바로 아래(취소 확정 뒤 `cancelledSells`)를 고침 — 문서 충돌 위험. 의미: 취소된 매도는 a221 `closedOnReread(withPending=false)` 가 L「`!withPending` → true」 로 통과하지만 `rereadMoved`(발의 · 수량 불변)가 거짓 → 같은 주기 재판정 없음 → 손절은 종결 증거 뒤 다음 주기 | 4: 손절이 최소 한 주기 + 종결 증거까지 늦어짐; 취소 불가 행(종결 스냅숏이 안 온 지난 거래일 행 — Q1 `older_day`, 취소 실패)이 **손절을 영구 보류**(a094 「차단 8」 과 같은 모양). flatten-all 매도를 엔진이 취소하면 운영자의 비상 청산과 충돌(`source='engine'` 한정이면 flatten-all 경로가 남음 — 현재 생산 생산자가 그것뿐) |
| G2 손절 수량 상한 = 포지션 − 원장 작업 중 매도 합 | `localOpenSells`(`exitwiring.go:260-280`)와 같은 합을 RECONCILE 밖에서도 빼기 | 3.D1 은 수량을 안 봐서 안 뒤집힘; a221 `TestA221NoProposalCancelsNoSell` 의 `SELL x10`; 탐침 P1(x10 → x6) · P2(접수); spec RECONCILE 절은 「로컬 미체결 SELL」 감산을 RECONCILE 에만 둠 — 넓히면 spec 개정 | `clearTheSymbol` 무변 → a221 과 문서 충돌 없음(수량은 `submit`/`applyFloor` 쪽) | 4: 지연 없음, 측정 아래 422 를 접수로 바꿔 보호가 늘어남. 6: 제출 수량을 줄이는 변경 — 덜어낸 몫은 이미 다른 매도에 묶임(M29/M33); 단 **실제 주문이 없는 오래된 행**이면 덜 팖(보수 아님) → 거래일 · 종결 증거 거름 필요. 덜어낸 몫이 시세 위 지정가면 그 몫은 보호 밖 |
| G3 손절 직전 브로커 매도가능 1 회 읽기 → `min(포지션, 매도가능)` | RECONCILE 하한 장치(`reconcileFloor`)를 조건 없이 | 탐침 P1 · P2; a221 x10 단언; 하네스에 매도가능 읽기 fake 필요; spec RECONCILE 절 | `clearTheSymbol` 무변 | 4: 손절마다 조회 1 회 지연 · 예산(Critical); 읽기 실패 처리 결정 필요(RECONCILE 규칙 「실패 = 0」 을 그대로 쓰면 손절 정지). 원장 밖 매도까지 덮는 유일한 후보. 6: 브로커 정본만 씀 |
| G4 `insufficient-sellable-quantity` 거절을 이름 붙여 처리 | code 목록에 넣어 명명 · 전용 경보, 선택적으로 같은 주기 매도가능 읽기 뒤 재제출 | execgw 탐침(사유 일반 → 명명); P2 경보 문구 | 무관 | 4: 정상 경로 지연 0, 거절 뒤에만 1 회 조회 · 재제출; 원장 밖 매도도 덮음. 단 미측정 모양(D (i)~(ii))이 422 가 아니면 발동 안 함 |

조합 메모: G2(또는 G3)는 「지금 낼 수 있는 몫을 즉시」, G1 은 「막고 있는 원장 매도를 치움」 — 둘은 배타 아님. 어느 것이든 Q1 `older_day` 가 0 이 아니면 오래된 행 처리가 선행 조건.

## 모름 · 미측정

- D (i)~(iv): 보유 이하 · 매도가능 초과 매도에 대한 브로커 실제 응답(거절 status · 부분 접수 여부), 시장가 · US 소수.
- flatten-all 을 엔진과 동시에 돌린 운영 이력(Q4 로만 셀 수 있음 — 동시성은 시각 대조 필요, 질의에 넣지 않음), flatten 지정가의 실제 체결 시간.
- 운영 저널에서의 Q1~Q4 값(Manager 실행 몫). 운영 outbox 의 같은 key `exit.proposal_refused` 중복 제거 동작.
- flatten-all 과 엔진의 account_ref 가 운영에서 같은 문자열인지(같지 않으면 엔진 목록에 flatten 매도가 안 보여 「원장 밖」 모양이 됨) — 코드상 둘 다 계좌 DisplayName 계열이나 미확인.
- 리뷰어 탐침(a221 브랜치 · 412636f8d)의 결과는 재실행하지 않음 — main 에서 같은 모양을 새로 잼.
