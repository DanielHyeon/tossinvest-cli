# a225 증거 2차 — 원장 밖 앱 매도(편입 포지션)

- base: `c95e5c8dc8422f3163ec701b62dc46f881148415`(1차와 같음). 생산 코드 · 기존 시험 변경 0. 새 시험 파일 둘:
  - `internal/app/engine/a225_evidence_r2_probe_test.go`
  - `internal/reconcile/a225_evidence_external_sell_test.go`
- 분기 근거: `ast-evidence-r2/*.ast.json`(`tools/logic-map`, 14 함수) → `ast-evidence-r2/INDEX.md`. 1차 열거(`ast-evidence/INDEX.md`)의 submit · applyFloor ·
  reconcileFloor.ConfirmedFloor · classifyMutation 도 그대로 인용함.
- 배경(Manager 운영 측정, 저널 사본 · 개수만, 2026-12-04 23시):
  - 지금 노출: Q1 = [] · Q2 over_working_sell 0 · Q3 insufficient-sellable-quantity 0.
  - flatten-all 은 한 번도 돌지 않음.
  - 원장 밖 매도의 흔적: Q4d adjustment_decrease:UNKNOWN 84 · ADJUSTMENT_CLOSED 49.
  - 사용자 답: 「앱에서 산 종목이 편입된 뒤 앱에서 매도를 거는 경우가 있음」.
- Function Logic Map: not-applicable — 기존 Go 함수 본문 수정 0(새 시험 파일만), gate ⑤ required 0.
- 운영 config · 저널 · 콘솔 · 엔진 · 브로커 접근 0.

## 결론 한 줄씩

| | 답 |
|---|---|
| H | **재현됨**: 편입 BALANCED 포지션(보유 10) · 원장에 없는 앱 매도 4 · 시세 9390 → 주기마다 `999217 sell x10` → (흉내 브로커 매도가능 6) 거절 → 해제 → 재발의. 5 주기 동안 손절 0 주, 지연 경보 0. a197 토글을 켜도 미체결 판독 0. 앱 매도가 끝나면(H2) 다음 주기 같은 손절이 접수됨. 대사는 그 앱 매도를 「외부 주문」 으로 분류만 하고 차단하지 않음 → 확정 하한(매도가능 읽기)이 걸리지 않음. |
| I | 손절 경로의 브로커 조회 중 외부 매도를 반영하는 것은 둘뿐임. ① RECONCILE 확정 하한의 `SellableQuantity`: 블록이 그 종목을 덮을 때만 돌고, 실패하면 **0 주**로 떨어짐. ② a197 미체결 판독: 토글 · 「반대 미체결」 거절 뒤 주기 끝에만 돌고, 매도 행은 번호만 읽고 수량을 버림. 대사 루프는 OPEN 전체를 30초+마다 읽어 외부 매도를 분류하지만, 그 결과를 청산 루프에 넘기지 않음. 시세 · 하한가 판독은 주문 정보 없음. |
| J | (A) 첫 제출 앞에 조회가 1 회 더해짐 — main spec 「보호 손절의 첫 제출 앞에 브로커 조회를 더해서는 안 된다(SHALL NOT)」 와 충돌, 실패 시 전량으로 떨어지면 오늘과 같음. (B) 정상 경로 0 회 · 미측정 거절 모양에 전적으로 의존. (C) main · a221 「엔진 귀속 주문만」 과 a197 「유일한 경우」 문장을 고쳐야 함 · 사람 주문을 취소함. (D) 대사 스냅숏의 외부 매도 합 재사용(조회 0, 30초+ 낡음) · 주기 끝 매도가능 읽기(a197 모양) · 거절 문구 명명. |
| K | 「보유 이하 · 매도가능 초과」 측정 설계: 먼 지정가 1 주 매도로 매도가능을 깎은 뒤 그 매도가능을 넘는(보유 이하) 매도 1 건. 도구 노출 상한(1 주)을 지키려면 보유 = 매도가능 = 1 인 종목에서 주문 2 · 취소 ≤ 2, 또는 매도가능 s 주 종목에서 1 주 주문 s+1 · 취소 ≤ s+1. 실행은 사람 승인 대상(이번에 실행 안 함). |

## H. 재현(`analysis/probe-r2.txt` 원문)

탐침 `internal/app/engine/a225_evidence_r2_probe_test.go`(지금 동작 단언 — 수리가 뒤집어 RED 로 씀):

- 포지션: `a217Adopt`(외부 보정 fold → `AdoptPosition`, BALANCED, 보유 10, 기준 10000, 합성 손절 9500) — 편입 경로 그대로. 첫 관측 10120 으로 exit 행 엶.
- 앱 매도: 원장에 아무것도 쓰지 않음(사람 주문은 `trading.Service` 직행이라 `mutation_attempts` 가 없음 — `internal/ops/write_operations.go:191` · `:241`).
- 흉내 브로커: 1차 `a225Broker`, holdings 자리에 6(= 보유 10 − 앱 매도 4, M29 · M33 예약). 넘는 매도는 422 `insufficient-sellable-quantity` 를 FAILED_CONFIRMED · `dispatch_rejected_by_broker` 로 기록함(1차 execgw 탐침이 진짜 `classifyMutation` 으로 확인한 모양).
  **이 모양의 실제 브로커 응답은 미측정**(1차 D) — 흉내는 추정임.
- 관측기: a197 토글 켬(`ExternalBuyCancel=true`, 운영과 같음) + 부를 때마다 세는 미체결 판독기(앱 매도 한 행을 돌려줌).

```
PROBE H1 cycle=1 placed=[999217 sell x10] rejected_total=1 cancels=0 err=<nil> pending="" journal_live=0 refused_alerts=1 delayed_alerts=0 open_order_reads=0
… cycle=2..4 같은 모양 …
PROBE H1 cycle=5 placed=[999217 sell x10] rejected_total=5 cancels=0 err=<nil> pending="" journal_live=0 refused_alerts=5 delayed_alerts=0 open_order_reads=0
PROBE H2 cycle=1 app_sell_working=true  placed=[999217 sell x10] rejected_total=1 pending=""
PROBE H2 cycle=2 app_sell_working=true  placed=[999217 sell x10] rejected_total=2 pending=""
PROBE H2 cycle=3 app_sell_working=false placed=[999217 sell x10] rejected_total=2 pending="STOP_LOSS_LADDER"
PROBE H2 cycle=4 app_sell_working=false placed=[] rejected_total=2 pending="STOP_LOSS_LADDER"
PROBE reconcile external_orders=1 quantity_mismatches=0 missing_orders=0 blocks_entry=false
```

- 제출 수량 10 의 근거는 1차 B 의 조건 7 과 같음. 이 모양은 1차 조건 6(B8 L1773 건너뜀)조차 필요 없음 — 원장에 작업 중 매도가 없어서 `clearTheSymbol` 이 볼 것이 없음
  (`journal_live=0`).
- **확정 하한이 안 걸리는 근거(AST)**: `Comparer.Compare` B21 range L468 · B22 if L469 → 짝 없는 브로커 OPEN 행은 `ExternalOrd` 로만 감.
  `Diff.BlocksEntry` L313 = `len(Quantities) > 0 || len(MissingOrders) > 0` — 외부 주문은 들어가지 않음.
  보유가 일치하면 블록이 없고 → `reconcileFloor.ConfirmedFloor` B2 L197 「블록 없음 → applies=false」 → `applyFloor` B4 L1871 → 전량.
  탐침 `TestA225EvidenceAnAppSellOnAManagedHoldingDoesNotBlock` 이 그 비교를 직접 단언함. spec 근거: main exit-policy/reconciliation 「외부 수동 주문 발견」(compare.go:306-311 주석).
- a197 판독 0 의 근거(AST): `externalBuyOpens` L69 = `isProtective ∧ FAILED_CONFIRMED ∧ Reason == ReasonOppositePendingOrder`.
  `definitiveRefusalCodes` 에는 `opposite-pending-order-exists` 하나뿐(`internal/execgw/refusal_code.go:47-49`)이라, 422 `insufficient-sellable-quantity` 는 일반 사유 → 대기열에 안 들어감 → `runExternalBuyStage` B1 L108 즉시 반환.
- 끝나는 조건: 앱 매도의 종결(H2) 또는 시세 회복뿐. 그동안 매 주기(2초) POST 1 회(Critical 예산) · critical `exit.proposal_refused` 1 회.
- 운영 사례(문서 기록, 측정 원장 아님): 2026-08-02 042660 은 편입 포지션에서 「사람이 낸 매도가 매도가능을 0 으로」 잡았음(`docs/operations.md:800-807`, `exit_stop_sold_nothing.go:7-9`).
  그때는 RECONCILE 하한이 걸려 있어 매도가능을 읽고 0 주로 깎였음(13 회/3 분). 오늘 같은 모양에서 RECONCILE 이 아니면 H 의 「10 주 제출 → 거절」 이 됨.
  → **공식 API 매도가능 조회가 앱 매도의 예약을 반영한다는 것은 운영 관찰로만 있음**(M29 · M33 은 도구가 공식 API 로 건 매도로 잼).

## I. 손절 경로에 이미 있는 브로커 조회 — 전수

청산 관측기에 배선된 브로커 판독기(`Context.ExitObserver`, `internal/app/engine/exitwiring.go:319-373`):

- `Prices` L337
- `lowerLimitBoard` L341
- `ExternalBuyCancel` · `OpenOrders` L360-361
- `Floor` L370

제출 자체는 `Gateway` L340 을 거침.

| 조회 | 언제 | 게이트 | 실패하면 | 외부(원장 밖) 매도를 보나 |
|---|---|---|---|---|
| 시세 `Prices.Prices` (`exitloop.go:937`) | 매 주기 1 회, 관리 종목 묶음 | 없음 | 그 주기 미관측(a090 집계) | **아니오** — 시세만 |
| 하한가 `ProtectivePriceLimits` (`exit_lower_limit.go:222`) | 미리 읽기(KR · 장중 창 · 종목당 하루 유효, 이미 보호 시도가 있으면 생략) | KR 창 | 미리 읽기 중단(기록 없음) | **아니오** — 가격 범위만 |
| RECONCILE 확정 하한 `Holdings` + `SellableQuantity` (`exitwiring.go:207-241`, `Retrier.Query` · `QueryHoldings`) | 손절 · 익절 **제출 직전**(`submit` L1578 → `applyFloor`) | **대사 블록이 그 종목을 덮거나 계좌 영구 블록일 때만**(`ConfirmedFloor` B2 L197) — 토글 아님 | `applyFloor` 오류 갈래 → **"0" 주**(exitloop.go:1857-1864, critical `exit.stop_sold_nothing`) | **간접적으로 예** — 매도가능이 예약을 반영함(M29 · M33, 042660 운영 관찰). 단 공식 `min(보유, 매도가능) − 원장 작업 중 매도`(`ConfirmedFloorQuantity` L164 · L173 · L180)라, 원장 매도는 브로커 예약과 **이중으로 빠짐**(1차 P1 모양이면 6 − 4 = 2) |
| a197 미체결 판독 `OrdersPageRaw(Status OPEN, Symbol)` (`a197_external_opposite_buy.go:267`) | 보호 손절이 `ReasonOppositePendingOrder` 로 확정 거절된 **주기의 끝**(`exitloop.go:1689-1690` → `endExitOrderCycle` L237), 주기당 포지션 하나 | 토글 `cancel_external_opposite_buy`(`noteExternalBuyBlock` B1 L74). 판독기 자체는 토글과 무관하게 늘 배선(exitwiring.go:361) | 3 초 시한 · 5 쪽 상한 · 한 행이라도 해석 못 하면 「읽지 못함」 → 취소 0 · 로그(`handleExternalBuy` B5 L162). 손절은 막지 않음 | **행은 받지만 수량을 버림** — `parseExternalBuyRow` B4 case `SELL` L318 → 번호만 돌려줌. `pickExternalBuyTarget` 은 `!row.buy` 를 건너뜀(L360). 매도 수량을 쓰려면 해석을 바꿔야 함 |
| 대사 루프 `Collector.Collect` OPEN 전체 + 보유 (`internal/reconcile/snapshot.go:271` · `:286`) | 청산 루프와 **별도 goroutine**, 최소 30 초 간격(`DefaultReconcileInterval`, mismatch.go:289), 2 초 이상 간격의 두 스냅숏이 같아야 안정(`RunOnce` B1 L434) | 없음 | 그 주기 미안정 · 오류 기록 | **예** — 앱 매도는 `ExternalOrd` 로 분류됨(Compare L468-472). 그러나 `diff` 는 `RunOnce` 지역 변수(L446)이고 ingest · converge · tracker 에만 쓰임 — **청산 루프에 넘어가지 않음** |
| 제출 응답 `Gateway.Place` | 손절 제출 | — | — | 거절 본문 code 가 detail 에만 남음(1차 execgw 탐침). 지금은 이름 없는 일반 확정 거절 |

요약:

- 정상 경로에서 손절 직전에 도는 브로커 조회는 0 회임(RECONCILE 아닐 때). 이것은 의도된 결정임 — `reconcileFloor` 주석 「asking anyway would put two broker round trips in front of every exit — including the ones §0.3 says must not be delayed」(exitwiring.go:165-168).
- main spec 도 같은 결정을 적음:
  - exit-policy `openspec/specs/exit-policy/spec.md:599` 「이 요구는 손절 경로에 브로커 조회를 더하지 않는다(SHALL NOT)」
  - a197 요구 `:953` 「보호 손절의 첫 제출 앞에 브로커 조회를 더해서는 안 된다(SHALL NOT)」

## J. 후보 — 앱 매도 경로 기준 사실(판정 없음)

공통 사실:

- 거절이 지금 끝나는 조건은 앱 매도의 종결뿐임(H2).
- 운영에서 이 거절은 아직 0 건임(Q3).
- 원장 밖 매도가 체결돼 보정된 흔적은 84 건(Q4d UNKNOWN 감소)임. 그 매도들이 손절선 아래 시세와 겹쳤는지는 이 측정으로 알 수 없음.

### (A) 손절 수량 = 브로커 매도가능(손절 제출 때만 읽음)

- 재사용:
  - `OfficialReads.SellableQuantity`(`reads.go:56`) · `Retrier.Query` 감싸기(exitwiring.go:233-241).
  - `reconcileFloor.ConfirmedFloor` 를 블록 조건 없이 그대로 쓰면 맞지 않음:
    - 공식이 원장 작업 중 매도를 다시 뺌 → 원장 매도가 있으면 덜 팖(I 표).
    - 보유 조회가 1 회 더해짐.
    - 실패 시 0 주.
- 조회 증가:
  - 손절 제출당 +1(매도가능만) — 보유까지 읽으면 +2.
  - 앱 매도가 일부만 잡으면: 첫 제출이 매도가능만큼 접수 → 발의 무장 → 다시 안 읽음.
  - **앱 매도가 전량을 잡으면(매도가능 0)**: 수량 0 → `submit` B2 L1586 → 해제 → 다음 주기 재발의 → **주기(2초)마다 +1 판독**, 판 것 0. 042660 과 같은 모양임(13 회/3 분).
- 지연: 「지연 0」 이 아님 — 첫 제출 앞에 GET 1 회. a197 주석의 단건 GET p99 ≤ 0.6 s(`a197_external_opposite_buy.go:43`, 측정 원본은 대조 안 함)를 인용함. `Retrier` 기본 정책을 쓰면 최악은 3 회 · 8 초 예산(`retry.go:129-137`).
- 실패 방향:
  - **전량 제출로 떨어지면 = 오늘 HEAD 동작 그대로**(앱 매도가 없으면 정상, 있으면 H 의 거절 반복).
  - 0 주로 떨어지면 손절 보류임. 지금 RECONCILE 갈래(exitloop.go:1857-1864)가 그 규약이므로 그 갈래를 재사용하면 안 됨.
  - 인증 실패 분류(`ClassAuthFatal`)는 `Retrier` 가 진입 게이트를 막고 강화 통지함(retry.go:356-360) — 손절 경로 조회가 그 부작용을 갖게 됨.
- 뒤집히는 시험 · 계약:
  - H1 · H2(x10 → x6, 첫 주기 접수).
  - 1차 P1 · P2(관측기에 매도가능 판독기를 달면).
  - a221 `TestA221NoProposalCancelsNoSell` 의 x10(하네스가 매도가능 < 10 을 줄 때).
  - **main spec `exit-policy/spec.md:953` 「보호 손절의 첫 제출 앞에 브로커 조회를 더해서는 안 된다(SHALL NOT)」 · `:599`** 와 정면 충돌함.
  - reconcileFloor 설계 주석(§0.3 지연 금지)도 뒤집힘.
  - 판독기가 없는 기존 하네스(대부분 exit 시험)는 nil 판독기 = 오늘 동작이어야 안 깨짐.
- a221: `clearTheSymbol` 무변. a221 재판정은 「새로 읽은 보유 수량」 을 손절 수량으로 씀(a221 ADDED 1번) — 그 뒤에 매도가능 상한을 씌우는 자리를 정해야 함. a221 의 「브로커 조회 추가 0」(ADDED 2번)은 재판정 결정의 읽기에 대한 문장이라 제출 직전 판독과는 별개지만, 문서 충돌 여부를 확인해야 함.
- 불변식:
  - 4(즉시성): 첫 제출 앞 GET 1 회 지연. 대신 매도가능 몫은 첫 주기에 나감(오늘은 0).
  - 6(보수): 수량을 줄임. 덜어낸 몫은 사람 매도에 묶여 있음(시세 위 지정가면 그 몫은 하락 중 보호 밖).
- 미측정 응답 의존: **없음**(422 를 피함). 의존하는 것은 「매도가능이 앱 매도를 반영」(M29 · M33 은 도구 주문, 앱 주문은 042660 운영 관찰만).

### (B) 정상 경로 무변, `insufficient-sellable-quantity` 거절 시 그 주기에 매도가능 재판독 → 줄인 수량 재제출

- 재사용:
  - code 명명: `definitiveRefusalCodes`(refusal_code.go:47-49)에 한 줄. 이 목록의 규칙은 「code 마다 계약·실물 근거」(L44-45)이고, M30 · M33 실물이 있음(보유 초과 모양).
  - 판독: `SellableQuantity` 동일.
  - 대기열 · 주기 끝 처리 모양은 a197(`noteExternalBuyBlock` · `runExternalBuyStage`)이 선례임.
- 조회 증가: 정상 경로 0. 거절된 주기에만 +1 GET(+ 재제출 POST 1).
- 「그 주기」 재제출의 사실:
  - 거절 갈래는 발의를 해제함(`submit` default L1696).
  - 같은 주기에 다시 내려면 재무장이 필요함. a221 의 같은 주기 재판정은 「원장만 읽고(브로커 조회 추가 0) 한 번뿐」(a221 ADDED 2번) — 그 장치에 얹으면 그 문장과 충돌함.
  - a197 처럼 주기 끝에서 읽고 **다음 주기** 제출에 쓰면 +1 주기(2 초) 지연. 단 오늘은 그 주기에 아무것도 안 나가므로 오늘 대비 지연은 아님.
- 실패 방향: 판독 실패 → 오늘과 같음(다음 주기 전량 재발의 · 거절).
- 뒤집히는 시험 · 계약:
  - 1차 execgw 탐침(사유 일반 → 명명).
  - H1 · P2 의 주기별 단언(2 주기째부터 접수).
  - a197 spec 「이 단계는 … 재제출 간격을 만들지 않는다」 는 a197 단계 문장이라 직접 충돌 아님. 새 요구가 필요함.
- a221: 같은 주기 재제출을 a221 재판정 장치로 하면 「원장만 읽고」 와 충돌. 별도 경로면 무관.
- 불변식: 4는 오늘 대비 개선(거절 주기 + 0~1 주기 뒤 매도가능 몫이 나감). 6은 (A)와 같음.
- **미측정 응답 의존: 전적임.** 「보유 이하 · 매도가능 초과」 가 422 + 이 code 로 오지 않으면 발동 안 함.
  - 다른 status 로 오는 경우: 409 면 code 목록 밖 비확정 → IN_DOUBT · 종목 동결(1차 D (ii)).
  - 부분 접수로 오는 경우: 거절 아님 → 발동 안 함.
  - 또는 다른 code 로 오는 경우.

### (C) a197 처럼 토글 + 외부 같은 방향(매도) 미체결 취소

- 재사용(구조만):
  - `readExternalBuyRows`(L259-294)는 종목 OPEN 판독을 그대로 씀.
  - `parseExternalBuyRow` 는 SELL 행 수량을 버림(B4 L318) → 해석을 바꿔야 함.
  - `pickExternalBuyTarget` 은 매수만 고름(L360).
  - `handleExternalBuy` 의 취소 결정 · 요청은 `Side: "BUY"` 고정(L191 · L204).
  - 열 조건 `externalBuyOpens` 는 `ReasonOppositePendingOrder` 고정(L69).
- 조회 증가: 정상 경로 0. 거절된 주기 끝에 OPEN 판독 1(≤ 5 쪽, 3 초) + 취소 POST 1, 주기당 포지션 하나.
- 지연: 거절 주기 k → 주기 끝 취소 → k+1 손절. 브로커가 취소 접수 뒤 매도가능을 언제 돌려주는지는 미측정.
- 실패 방향: 판독 · 취소 실패 → 취소 0 · 오늘과 같은 거절 반복(손절을 막지 않음). 취소 결과 불명(IN_DOUBT)은 a197 처럼 park → 그 종목 신규 진입이 해동까지 막힘(a197 D11).
- 계약 충돌(문장 그대로):
  - main `exit-policy/spec.md:576` · a221 MODIFIED 같은 요구 「보호 청산의 길 치우기는 엔진 귀속 주문만 다룬다 — 엔진에 귀속되지 않는 주문을 이 경로에서 취소해서는 안 된다(SHALL NOT — 다른 포지션이나 **사람의 보호 주문을 치울 수 있다**)」.
  - a197 요구(`:951`) 「이 단계는 엔진의 청산 경로가 엔진에 귀속되지 않는 주문을 취소하는 **유일한 경우**」 → 고쳐야 함. 4판 메모 「사람이 넣은 외부 주문의 취소는 사용자 결정 대기」(`:584-585`)의 결정 대상임.
  - a197 처럼 별도 요구로 두면 길 치우기 요구 자체는 안 바뀜(a197 5판 선례, `:587`).
- 사람 의도: 사람이 건 매도(목표가 지정가일 수 있음)를 엔진이 취소함. 취소 뒤 손절이 그 몫까지 시장 쪽으로 팖.
- a221: a221 은 엔진 귀속 매도의 같은 주기 재판정만 다룸. 외부 매도 취소는 그 장치(원장 미체결 목록)에 안 보이므로 재판정 대상 아님 → 다음 주기 손절.
- 불변식: 4는 오늘 대비 개선이지만 ≥ 1 주기 + 취소 처리 시간. 6은 수량을 줄이지 않음(전량 매도).
- **미측정 응답 의존: 전적임**(열 조건이 그 거절 code). 다른 status · 부분 접수면 발동 안 함.

### (D) 증거가 시사하는 그 밖의 것

- **D1 대사 스냅숏의 외부 매도 재사용(조회 0)**:
  - 대사가 이미 30 초+마다 OPEN 전체를 읽고 앱 매도를 `ExternalOrd` 로 분류함(I 표). 종목별 외부 SELL 잔량 합을 청산 루프에 넘겨 손절 수량 = 포지션 − 그 합.
  - 추가 브로커 조회 0, 지연 0.
  - 사실:
    - `diff` 는 지금 `RunOnce` 지역 변수(L446)라 전달 배선이 새로 필요함.
    - 스냅숏은 최대 30 초 + 안정화만큼 낡음. 그 뒤 생긴 앱 매도면 오늘과 같은 거절(다음 대사까지).
    - 그 뒤 앱 매도가 체결 · 취소되면 덜 팖(다음 대사까지).
    - 앱 매도 체결이 보유를 줄이면 대사가 보정(Q4d)함.
- **D2 주기 끝 매도가능 판독(a197 모양)**: (B)의 「다음 주기」 변형.
  - 거절(일반 422 포함)된 보호 손절 하나를 주기 끝에 골라 `SellableQuantity` 1 회 → 포지션 메모리에 두고 다음 제출 수량 상한으로 씀.
  - 첫 제출 앞 조회 0 이라 spec `:953` 과 충돌 없음.
  - 열 조건을 code 로 할지 「보호 손절 확정 거절 전부」 로 할지에 따라 미측정 응답 의존이 달라짐. 거절 전부면 의존 작음 — 호가 단위 거절(운영 641 건)에도 판독이 돌게 됨.
- **D3 거절 명명만**: 엔진 매도 0 변화.
  - code 명명 → critical 문구가 「앱 매도가 매도가능을 잡고 있음 — 앱에서 직접 매도」(운영 문서 042660 절차 `docs/operations.md` 확인 3)로 바뀜.
  - 조회 0. 손절은 여전히 0 주.
- 조합: D1/D2/(A)는 「지금 팔 수 있는 몫」, (C)는 「막는 사람 매도를 치움」 — 배타 아님.

## K. 「보유 이하 · 매도가능 초과」 측정 단계 — 설계만(실행 금지, 사람 승인 대상)

기존 `stepSellBoundary`(`internal/verifylive/steps.go:467-551`):

- 매도가능 s 를 읽음.
- 먼 지정가(`farSellPrice` → `FarSellLimit(last, upper, offset)`, steps.go:871-877 — 시세 위 · 상한가 이내)로 부분 1 주 → 예약 관찰 → 취소한 뒤 전량(s ≤ 상한일 때만) → 취소한 뒤 초과 s+1 을 냄.
- 도구 노출 상한 `DefaultMaxSellQuantity = 1`(runner.go:138) — 그래서 M30 · M33 의 전량은 unverified 임.
- 초과 s+1 을 낸 시점에 다른 미체결은 없음 → 잰 것은 「매도가능 = 보유 상태의 보유 초과」.

추가 단계(가칭 `sell.boundary.over_sellable_within_holding`) 설계:

1. 매도가능 s · 보유 h 를 읽음(s ≥ 1, h ≥ s 를 기록).
2. 같은 먼 지정가로 1 주 매도 R 을 냄(접수 확정) → 매도가능 재판독(기대 s−1, M29 · M33).
3. 탐침 매도 P(수량 q, s−1 < q ≤ h)를 같은 먼 지정가로 냄. 응답을 기록함 — 접수 · 거절 status · code · 메시지 · 부분 접수 여부.
4. P 가 접수됐으면 즉시 취소 → R 취소 → 미체결 0 확인(`cancelLiveOrders`).

노출 상한 1 주를 지키는 두 형태:

- **K-a(보유 = 매도가능 = 1 주 종목)**: R 1 주 → 매도가능 0 → P 1 주(= 보유, > 매도가능). **주문 2 · 취소 ≤ 2**, 각 1 주, 먼 지정가.
- **K-b(매도가능 s 주 종목)**: 1 주 매도 s 건으로 매도가능 0 → P 1 주. **주문 s+1 · 취소 ≤ s+1**. 동시 미체결 매도 합 s(+1) 주.
  - KR 333430(s = 6, M33)이면 주문 7 · 취소 ≤ 7.
  - US MWG(s = 115, M29)면 116 건이라 비현실적임.
- 상한을 올리는 형태(R = s−1 주 1 건 + P = s 주)는 주문 2 · 취소 ≤ 2 이지만 한 주문에 보유 전량이 걸림 — 상한 변경 자체가 사람 결정임.

실계좌 위험:

- P 가 접수되고 R · P 가 모두 체결되면 보유보다 1 주 더 팖. 먼 지정가 + 즉시 취소로 줄이지만 0 은 아님.
- 기존 초과 단계와 같은 처리: 접수되면 `sr.fail`.

못 재는 것:

- 실제 손절은 시세 근처 지정가(`sellIntent` OrderType `limit`, exitloop.go:1936)라 체결 가능 가격임 — 먼 지정가 탐침은 접수 규칙만 잼.
- 앱(MTS)에서 건 매도의 예약 여부 — 도구는 공식 API 로 R 을 걺. 앱 주문으로 R 을 거는 것은 사람 손이 필요함.

## 모름 · 미측정

1. 「보유 이하 · 매도가능 초과」 매도의 실제 브로커 응답(거절 status · code · 부분 접수) — (B) · (C) · D2(code 조건)는 이것에 전적으로 의존함, (A) · D1 은 의존하지 않음. K 가 그 측정 설계임.
2. 앱(MTS) 매도가 공식 API 매도가능에 반영된다는 것 — 042660 운영 관찰(문서)뿐, 측정 원장 없음.
3. 운영에서 앱 매도가 손절선 아래 시세와 겹친 적이 있는지 — Q3 = 0 이 「겹친 적 없음」 인지 「겹쳤지만 RECONCILE 이라 0 주로 깎임」(042660 모양, exit.stop_sold_nothing)인지는 이 질의들이 가르지 않음.
4. (A) 의 지연 수치(단건 GET p99)는 a197 코드 주석 인용 — 측정 원본은 대조하지 않음.
5. 취소 접수 뒤 매도가능 복구 시점((C)) · 대사 스냅숏 실제 나이 분포(D1) — 미측정.
6. a197 판독 0 의 대조군(같은 하네스에서 반대 미체결 거절이면 판독 > 0)은 이번에 돌리지 않음 — a197 자체 시험이 그 갈래를 잼.
7. a221 원격 브랜치 tip 은 `629afceab`(미병합) — 인용한 spec 문장은 그 tip 의 델타임.
