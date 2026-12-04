# a225 편집 표면(tasks 1.3)

- 기준: worktree `feat/a225-a-stop-does-not-oversell-working-sells`, HEAD `8ed17867a`(design v2). 생산 Go 소스는 base `c95e5c8dc` 와 같은 바이트다
  (`git diff --name-only c95e5c8dc 8ed17867a` 중 `openspec/` 밖은 새 증거 시험 파일 넷뿐 — `internal/app/engine/a225_evidence_probe_test.go` ·
  `a225_evidence_r2_probe_test.go` · `internal/execgw/a225_evidence_classify_internal_test.go` · `internal/reconcile/a225_evidence_external_sell_test.go`).
- **대조한 design 판**: design **v2**(`8ed17867a` — freeze r1 처분: 열 조건 `ReasonDispatchRejected` 만 · 상한은 `1 ≤ floor(매도가능) < 판정 수량` 일 때만 · 0 주 · 억제 0 ·
  한 번 쓰기 5 초 · 기록 전용 retrier 1.5 초). 결정 이름(D1~D8) · 시험 1~12 · 변이 M1~M18 은 그 판의 것이다. v1(`d0bcd2df7`)과 다른 점이 이 문서의 판정을 바꾼 곳은 §7 머리에 적었다.
- 줄 번호는 HEAD 에서 읽었다. 분기 번호는 1.4 번들의 `ast.json`(`tools/logic-map`, `analysis/function-logic/*/`)과 1.1 산출물 `ast-evidence/INDEX.md` ·
  `ast-evidence-r2/INDEX.md`(같은 source_sha256) 기준이다.
- CodeGraph 는 **1.6.7**, primary checkout(HEAD `c95e5c8dc`, 같은 생산 Go 바이트)에서 `codegraph_explore` 로 물었다:
  `submit` 호출자 1(`record` L1532) · `endExitOrderCycle` 호출자 1(`ObserveOnce` L524 defer) · `Context.ExitObserver` 호출자 16(cmd/tossctl engine.go L677 + 시험) ·
  `FloorSource.ConfirmedFloor → reconcileFloor.ConfirmedFloor`(동적 디스패치, exitwiring.go L192). 결과는 `rg` · AST 로 다시 셌다.
- 운영 config · 저널 · 콘솔 · 브로커 접근 0. 생산 코드 편집 0(이 문서 · 번들 · 하네스만).
- **Manager freeze 전 문서다.** 「편집 예정」 은 design 을 코드 자리에 옮긴 제안이고, design 과 코드가 어긋나는 곳은 §7 질문으로만 적었다(문서 무편집).

## 결론

| 항목 | 판정 |
|---|---|
| 거절 갈래(D1) | `ExitObserver.submit` **B15**(default case L1682-1698). 같은 갈래의 a197 대기열(B17 L1689 `externalBuyOpens` → `noteExternalBuyBlock`) 옆에 a225 대기열 넣기 한 갈래. 열 조건 `isProtective ∧ FAILED_CONFIRMED ∧ out.Reason == journal.ReasonDispatchRejected`(lifecycle.go L94). |
| 보호 손절 수량이 정해지는 자리 | **하나로 모인다**: 평가기 스냅숏(`EvaluateLadderSnapshot` · `EvaluateRatchetSnapshot` → `ProjectWholeShares`, snapshot.go L139 · L204) → `record` L1398 `quantity := snapshot.ProjectedQuantity` → `submit` 인자 → L1578 `applyFloor` → `submitQuantity`(L1585 a129 줄 · L1586 B2 0 주 · L1602 Guardian · L1624 주문 의도 · L1635 Place 가 모두 이 값). LADDER · RATCHET · a094 치움 뒤 · a221 재판정(미병합, `judge → record → submit`) 전부 `submit` 을 지난다. **D6 자리 = B1 블록 끝(L1584) 뒤 · L1585 앞 한 줄** — `applyFloor` 뒤 · `IssueReduction`(L1596) 앞. |
| 주기 끝(D2) | `ExitObserver.endExitOrderCycle`(exit_order_log.go L235-259) L237 `runExternalBuyStage` 바로 뒤 · L239 앞(B1 L240 조기 반환 앞). 「a197 이 판독한 주기엔 건너뜀」 의 판별 자리는 §7 Q2. |
| 판독기 | `OfficialReads.SellableQuantity`(reads.go L56 → `official.Client.SellableQuantity` sellable_qty_reads.go L22-30). 빈 · 해석 불가 응답은 오류 없이 **0**(`parseDecimal` market_reads.go L15-24) — D4 · D5(0 · 1 미만은 기억 안 함)로 무해해짐. 호출은 `o.opts.Retrier.Query(ctx(1.5 s), execgw.QueryHoldings, …)` — `opts.Retrier` 는 생산에서 이미 기록 전용 exit retrier(exitwiring.go L338 무조건 덮음). |
| 판독기를 나르는 자리 | `ExitObserverOptions` 새 필드(판독 메서드 하나짜리 인터페이스 — `OfficialReads` 가 만족) + `Context.ExitObserver` 배선 한 줄(`c.Official`, 호출자 값과 무관하게 덮음 — a197 `OpenOrders` L361 선례). design 시험 10 이 이 모양을 전제함. |
| 본문을 고칠 기존 함수(gate ⑤) | **셋**: `ExitObserver.submit`(exitloop.go L1574-1700, 두 자리) · `ExitObserver.endExitOrderCycle`(exit_order_log.go L235-259) · `Context.ExitObserver`(exitwiring.go L319-373). 구조체 두 개(`ExitObserverOptions` · `ExitObserver`)는 필드만 더함 — 함수 아님. `record` · `applyFloor` · `clearTheSymbol` · a197 함수 · `reconcileFloor.*` · `NewExitObserver` · `noteUnblocked` 무편집. |
| 깨질 census · 핀 | **0 예상**(§3 표 — 각 시험이 읽는 자리를 대조). a163 렌더 해시 대상 `record` 를 피해 상한을 `submit` 에 둠. |
| 경보 종류 · key | 제안 하나(§4): 알림(outbox) 없이 전용 로거 warn 줄 — 이벤트 `exit.proposal_capped`(a091 이 부분 캡에 남겨 둔 normal 종류), 필드 `stage=a225_sellable_cap`, 포지션별 연속 구간 래치 key `a225|<포지션 id>`(메모리). |
| 뒤집힐 기존 시험 | **0**(새 판독기 필드는 nil 기본 — 기존 하네스는 종전 동작, 생산 조립 시험 중 보호 손절 확정 거절을 내는 것 0). 증거 탐침 처분은 §5. |
| a207 해소 알림(D7 요청 확인) | **오해 소지 있음**: 상한 주문(10 중 6)이 접수되면 확정 갈래 L1655 `noteUnblocked` 가 「청산 막힘이 풀려 주문이 접수됐다 … 브로커가 청산 주문을 받았다」(a207_unblock_notice.go L57-63)를 냄 — 수량 · 상한 여부 필드 없음. §7 Q6. |
| a221 겹침 | 함수 겹침 0(a221: `ObserveOnce` · `workingSet` · `record` · `clearTheSymbol` · 구조체 머리 필드). 같은 파일 exitloop.go 줄 이동 → 늦게 착지하는 쪽이 번들 재생성(§6). |

## 1. 편집 자리 — 하나씩

### 1-a. 거절 갈래(D1) — `submit` B15

`submit` AST(`function-logic/internal-app-engine--exitobserver.submit/ast.json`, branches 18 · returns 10): B8 switch L1646 → B9 확정 L1647 · B10 모호 L1657 ·
B12 종목 진행 중 L1667 · B13 기록 미종결 L1672 · **B15 default L1682**(B16 if L1684 detail · **B17 if L1689 a197** · B18 if L1693 이벤트 종류) → `release(ProposalRefused)` L1696 → return L1698.

- B15 에 닿는 결과: 확정 거절(`FAILED_CONFIRMED`) · 브로커 전 미전송(`NOT_DISPATCHED`, 사유 ≠ SymbolInFlight) · attempt 없는 기타. D1 은 그중
  `isProtective ∧ FAILED_CONFIRMED ∧ Reason == ReasonDispatchRejected` 만 연다 — 반대 미체결(`ReasonOppositePendingOrder`, B17 몫)과 `ClassifyBrokerRefusal` 사유는 다른 값이라 겹치지 않음.
- 증거 1차 execgw 탐침(`TestA225EvidenceInsufficientSellableIsADefinitiveGenericRejection`): 422 `insufficient-sellable-quantity` → `classifyMutation` → `REJECTED` ·
  `dispatch_rejected_by_broker` → FAILED_CONFIRMED. 즉 D1 의 사유 일치를 이 탐침이 그대로 고정함.
- 커버리지(편집 전, `harness/btm-coverage.json`): B15 taken 42 시험 · B17 taken 24 — B15 를 타는 기존 시험이 많아 대기열 넣기 갈래의 「안 열림」 회귀를 잴 표본이 있음.
- 편집 예정: B17 블록 뒤(L1691 다음)에 `if sellableCapOpens(proposal, out) { o.noteSellableRead(m) }` 꼴 한 갈래(두 함수는 새 파일). 브로커 호출 · 원장 쓰기 0.

### 1-b. 수량 결정 자리(D3 소비 · D5 상한 · D6 자리)

| 단계 | 자리 | a225 편집 |
|---|---|---|
| 평가기 | `exitpolicy.EvaluateLadderSnapshot` snapshot.go L139 · `EvaluateRatchetSnapshot` L204 — `ProjectWholeShares(보유, 비율)`(L73, 비율 1 · 내림). 손절(BASELINE_BREACH_EXIT · LADDER_STOP)은 비율 1 → 보유 전량. | 없음 |
| 기록 | `record` L1397-1398 → L1506 `RecordExitJudgementResult`(발의 무장, 스냅숏 ProjectedQuantity 를 그대로 기록) → L1532 `submit(…, quantity, …)` | 없음(a163 렌더 해시 대상 — §3) |
| a094 치움 | `record` B7 L1446(`CancelPendingFirst ∨ isFullExit`) → L1474 `clearTheSymbol` — 제출 **여부**만 정함, 수량 무관 | 없음 |
| 확정 하한 | `submit` L1578 `applyFloor(ctx, m, quantity, isProtective(proposal))` — `Floor` nil 이면 그대로(B1 L1854), RECONCILE 블록 밖이면 그대로(B4 L1871), 오류면 "0"(B2), 그 밖 `min`. B1(L1579) 산술 실패면 상한 자리에 닿지 않고 반환 → 기억은 소비되지 않고 5 초 뒤 낡음 | 없음 |
| **a225 상한** | **L1584 뒤 · L1585 앞**: `submitQuantity, capped = o.capAtSellable(m, proposal, submitQuantity, capped)` 꼴 한 줄(새 파일). 보호 손절이면 기억을 **소비**(걸리든 안 걸리든 지움, D3)하고, 새것(판독 요청 뒤 5 초 이내 · 같은 세대)이고 `1 ≤ 정수 매도가능 < submitQuantity` 일 때만 줄임(D5). 확정 하한 뒤라 결과는 둘의 min, 확정 하한 경보의 `proposed` 는 종전 값(D6). | **편집** |
| 0 주 | `submit` B2 L1586 | 무편집 — a225 는 0 을 만들지 않음(D5) |
| Guardian · 주문 | L1602 `Quantity: submitQuantity` · L1604 `HeldQuantity: m.position.Quantity`(상한 값 ≤ 보유 → 허용) · L1624 `sellIntent` · L1635 `Place` | 없음(상한 뒤 값을 그대로 씀) |

- a221(미병합 `feat/a221-stop-fires-in-the-first-cycle-below-the-line`, `/home/daniel/tossos-work/a221` HEAD `1924faaf4`)의 치움 뒤 재판정은 `exit_after_clear.go` L91 `o.judge(ctx, fresh, …)` →
  `judge → record → submit` 이므로 상한이 **추가 코드 없이** 걸림(design D6).
- `capped` 반환값은 a129 줄(`exitOrderLineFor(…, capped)` L1585)과 확정 로그(L1653)에 실림 — a225 상한이 걸리면 `capped=true` 로 둘 것을 제안(줄에서 「일부만 냄」 이 보임).

### 1-c. 주기 끝(D2) — `endExitOrderCycle`

AST(branches 4 · returns 1): 호출 L237 `runExternalBuyStage` · L239 `flushUnblockNotices` → B1 if L240(`ExitOrderLog == nil` → return L241) → B2 range L245 줄 쓰기 · L248 `flushClearCancelFailures` → B3 range L250 · B4 if L251 래치 정리 → L256-258 체결 따라가기.

- 편집 예정: L237 과 L239 사이에 a225 단계 호출 한 줄 — a197 바로 뒤(D2), B1 조기 반환 앞(전용 로거 없는 조립에서도 돎 — design 시험 11, a197 §4-13 · a207 과 같은 규칙).
- 「그 주기에 a197 단계가 브로커 판독을 했으면 건너뜀」 의 판별은 지금 코드에 신호가 없음: `runExternalBuyStage`(a197_external_opposite_buy.go L104-117)는 대기열을 비우고 반환값이 없으며,
  판독은 `handleExternalBuy` 안 `readExternalBuyRows`(L259-)에서만 일어나고 그 앞에 조기 반환 넷(원장 재읽기 실패 · 재확인 탈락 · park · 판독기 nil)이 있음. 선택지는 §7 Q2.
- 「닫힌 포지션의 기억은 주기 끝에서 지운다(a218 `givebackMarked` 선례)」: a218 은 정리를 `recordGivebackMarks` 안에서 그 주기 작업 집합(`g.states`)으로 함(a218_giveback.go L112-114).
  `endExitOrderCycle(ctx)` 에는 작업 집합이 없음 — §7 Q3.
- 판독 시한 1.5 초(D2)만큼 다음 주기 시작이 밀릴 수 있음 — a197 파일 머리 D4 · D5 공시와 같은 모양(design D8 operations.md 공시).

### 1-d. 판독기와 생산 배선

- 판독: `official.Client.SellableQuantity`(sellable_qty_reads.go L22-30) GET `/api/v1/sellable-quantity` → `adaptSellableQuantity`(L40-) `Quantity: parseDecimal(…)` float64.
  빈 · 해석 실패 → 0 · 오류 없음(market_reads.go L15-24). D4 floor 뒤 0 이면 기억 안 함 → 상한 없음. 음수 · 1 미만도 같음.
- Retrier: `Retrier.Query`(retry.go L336-403) — 성공이면 `Gate.RecordSuccess(QueryHoldings)`(진입 게이트 holdings 신선도 — 확정 하한과 같은 부작용, design D2 가 적음),
  일시 오류 최대 3 회 · 8 초 예산이지만 1.5 초 ctx 가 먼저 끊음(`sleepWithin` 이 ctx 를 봄), 401/403 즉시 진입 차단 + 기록 전용 강화 통지(exit retrier — a092 C1).
- 생산 배선: `Context.ExitObserver` L338 `opts.Retrier = exitRetrier` 는 이미 무조건 덮음 → 새로 나를 것은 판독기 하나. 배선 한 줄 `opts.<새 필드> = c.Official`(L361 `OpenOrders` 옆).
  `c.Official` 은 `OfficialReads`(engine.go L159) — 생산 값은 `*official.Client`.
- 확정 하한 사슬(`buildGateway` gateway.go L383 → engine.go L633 `exitFloor` → exitwiring.go L369-371 `exitSideFloor`)은 무편집 — a225 는 그 판독기 **객체**가 아니라 같은 **메서드**를 같은 exit retrier 로 부름.

### 1-e. 구조체

- `ExitObserverOptions`(exitloop.go L175-272): 새 필드 하나(a197 `OpenOrders` L238-240 옆 — 「nil 이면 판독 0 · 상한 0 = 종전 동작」 주석). 함수 아님 → gate ⑤ 무관.
  a163 SourceAgeReport census 는 이 타입의 `SourceAgeReport` 식별자만 셈 → 무관. cmd/tossctl `a092_exit_options_pin_test.go` 는 engineRuntime 리터럴의 `Alerts · Announcer · Retrier · Floor` 키만 금지 → 무관.
- `ExitObserver`(exitloop.go L275-355): 새 필드(대기열 · 포지션별 기억 · 포지션별 마지막 판독 시각 · warn 래치)를 **끝(L354 `quoteCurrencyWarned` 뒤)** 에 — a221 은 머리(L282 근처)에 두 필드라 같은 hunk 아님.

## 2. 본문을 고칠 기존 함수 · 고치지 않는 함수

| 함수 | 파일 · 줄(HEAD) | 편집 | 번들 |
|---|---|---|---|
| `ExitObserver.submit` | exitloop.go L1574-1700 | ① 상한 한 줄(L1584 뒤 · L1585 앞) ② B15 안 대기열 넣기 한 갈래(L1691 뒤) | `function-logic/internal-app-engine--exitobserver.submit/` |
| `ExitObserver.endExitOrderCycle` | exit_order_log.go L235-259 | 단계 호출 한 줄(L237 뒤) + §7 Q2 가 (가)면 그 앞 판별 한 줄 | `function-logic/internal-app-engine--exitobserver.endexitordercycle/` |
| `Context.ExitObserver` | exitwiring.go L319-373 | 판독기 배선 한 줄(L361 근처) | `function-logic/internal-app-engine--context.exitobserver/` |
| `record` 외 a163 핀 열 | exitloop.go | 무편집(렌더 해시 유지) | — |
| `applyFloor` · `reconcileFloor.ConfirmedFloor` · `localOpenSells` | exitloop.go · exitwiring.go | 무편집(D6 「applyFloor 뒤」 · a092 k3 핀 대상) | — |
| a197 `runExternalBuyStage` · `handleExternalBuy` · `readExternalBuyRows` · `externalBuyItemCurrent` · `pickExternalBuyItem` | a197_external_opposite_buy.go | 무편집 — 단 §7 Q2 를 (나)로 고르면 판독 신호 한 줄 때문에 `readExternalBuyRows` 또는 `runExternalBuyStage` 가 편집 대상(번들 하나 추가) | (Q2 (나)일 때만) |
| `noteUnblocked` | a207_unblock_notice.go L52- | 무편집 — §7 Q6 을 문구 수정으로 고르면 편집 대상 | (Q6 일 때만) |
| `NewExitObserver` | exitloop.go L360- | 무편집(판독기 nil 허용 — 필수 검사 추가 안 함) | — |
| `ExitObserver.applyFloor` | exitloop.go | **구현 때 편집으로 바뀜**: applyFloor 편집(넷째 반환값 applies) — 상세는 pre-edit.md(Manager Q1(b), 위 「무편집」 줄을 대체) | `function-logic/internal-app-engine--exitobserver.applyfloor/` |

새 코드(새 파일, 예 `internal/app/engine/a225_sellable_cap.go`): 열 조건 · 대기열 넣기 · 주기 끝 단계(차례 고르기 → 원장 재확인 → 판독 → 정수화 · 기억) · 상한(소비) · warn 줄 · 정리.
`externalBuyItemCurrent`(L92, M-3 재확인 판정식)는 **호출만** 재사용 후보(무편집).

## 3. census · 핀 — 이 파일들을 읽는 시험

| 시험(파일) | 읽는 것 | a225 편집과 | 판정 |
|---|---|---|---|
| a087 `TestA087SubmitUsesOneChoiceAndMarksOnlyAfterPlace`(a087_submit_structure_test.go L12) | `submit` 안 호출 순서: `exitLimitPrice` < `applyFloor`, `exitOrderLineFor` 6번째 인자 `choice`, `sellIntent` 3번째 `choice.price`, `Place` < `markProtectiveAttempt` | 상한 줄은 `applyFloor` 뒤 · 줄 앞, 그 밖 순서 무변 | 통과 예상 |
| a090 `a090_workingset_exits_test.go` | `workingSet` 루프 이탈 목록 | 무편집 함수 | 무관 |
| a091 obs `TestA091NoOtherGradeMoved`(19 + 1 critical) · `TestA091TheStopSoldNothingKindIsCritical` | `criticalEvents` 표 | 새 종류 0 · 알림 0(§4 는 로그 줄) | 통과 예상 |
| a091 engine `a091_stop_sold_nothing_test.go` | 하네스의 `exit.stop_sold_nothing` 행 수 · 확정 하한 0 주 | a225 는 0 을 만들지 않고 판독기 nil 하네스 | 통과 예상 |
| a092 `TestA092TheCriticalRecordersAreEnumerated` | `RecordAlert` · `ClaimAlertForDelivery` · `EnqueueAlert` 비시험 호출자 | a225 는 원장 알림 입구를 안 부름 | 통과 예상 |
| a092 `TestA092TheFloorQueriesOnlyThroughTheRetrier` | `reconcileFloor.ConfirmedFloor` 본문의 `f.official.*` 가 retrier 리터럴 안 | 무편집. 새 판독도 `o.opts.Retrier.Query` 리터럴 안에서만 부르게 하고, 같은 모양의 핀을 새 함수에 두는 것을 제안(M18 대응) | 통과 예상 |
| a163 `TestA163TheJudgementFunctionsRenderExactlyAsBeforeTheChange` | `judge · judgeLadder · judgeRatchet · noteHeldProposal · quoteUsable · record · refreshObservation · requiresFullJudgement · snapshotContext · stableObservationID` | **`submit` 은 목록 밖** | 통과 예상 |
| a163 SourceTimestamp · SourceAgeReport census | 두 식별자의 출현 자리 | 새 코드가 안 씀 | 통과 예상 |
| a166 wiring census(`internal/accountbudgetruntime/testdata/a166-wiring/shapes.json`) | 얼린 함수 본문 — engine 은 `NewContext` · `NewOrderPath` · `buildGateway` · `newGatewayReplay` 넷뿐(shapes.json 키 전수) | 넷 다 무편집(배선은 `Context.ExitObserver` — 목록 밖) | 통과 예상 |
| a197 `a197_external_opposite_buy_internal_test.go` · `a197_startup_audit_test.go` · `a197_external_opposite_buy_test.go` | key 접두 · 단계 동작(§4-13 로거 없는 조립 포함) | a197 무편집(Q2 (가)) | 통과 예상 |
| a198 `a198_clear_cancel_log_order_test.go` L164 | `endExitOrderCycle` 본문에 `flushClearCancelFailures` 호출 | 그 호출 유지 | 통과 예상 |
| a218 `TestA218GivebackRecordingRunsAfterTheCycleSettles` | `ObserveOnce` defer 순서 · `recordGivebackMarks` 호출 수 | 무편집 | 무관 |
| a071 `TestProtectionReadinessIsAbsentFromExitReconcileAndFillLoopSources` | exitloop.go · exitwiring.go · reconcileloop.go · runtime_wiring.go 에 `ProtectionReadiness` · `ReadinessAdapter` · `checkProtection` 문자열 금지 | 새 줄에 그 문자열 안 씀 | 통과 예상 |
| a094 `TestA094TheSessionNeverRunsTheRestartRules` | exitloop.go `RecoverPending` 참조 | 무관 | 무관 |
| a111 observe · quoteUsable 렌더 | exitloop.go 두 함수 | 무편집 | 무관 |
| a129 표 시험 L393 「B2 zero floor」 등 | 확정 하한 0 주의 사유 `confirmed_floor_zero` · 갈래별 줄 | B2 무편집 | 통과 예상 |
| 패키지 전수 걸음(a092Walk · a112 census 다수 · a124 · deps_test · entryreach_test · strategy_* guard) | 저장소 · 패키지 비시험 Go 전부 | 새 파일은 전략 · 진입 · 조건주문 · 원장 쓰기 식별자를 안 씀(설계상) | 구현 뒤 실측 |
| cmd/tossctl `a092_exit_options_pin_test.go` | engineRuntime 리터럴의 금지 키 넷 | 새 필드를 engineRuntime 에 안 넣음 | 통과 예상 |
| obs 이벤트 등록 | `criticalEvents` · 이벤트 상수 | 새 종류 0(§4 는 기존 normal 종류 이름을 로그 줄에 씀) | 통과 예상 |

「통과 예상」 은 자리 대조 판정이다 — 실행 확인은 구현 뒤 3.3(영향 패키지 · census 포함 무태그 · `-tags tossos_testseams`).

## 4. 경보 종류 · key — 제안 하나(design D7)

design D7(v2)은 「새 critical 없음 · 상한이 걸린 제출에 warn 줄 한 줄(포지션별 연속 구간 래치) · 판독 실패 warn 한 줄(래치)」 이다. 그래서 a091 의 critical 종류는
**쓰지 않는다**(a225 는 0 주를 만들지 않으므로 「손절이 한 주도 나가지 않았다」 가 참이 될 일이 없음).

**제안**: 알림(outbox · Notify) 없이 전용 로거 `o.opts.ExitOrderLog`(생산은 엔진 로거 — a129 · a197 과 같은 싱크)에 warn 줄.

| 사실 | 이벤트 이름 | 필드 | 래치 |
|---|---|---|---|
| 상한이 걸린 제출(판정 M 주 → N 주) | `exit.proposal_capped`(`obs.EventExitProposalCapped`, normal — a091 이 부분 캡 · 익절 0 주용으로 남긴 「옛 종류」) | `origin=exit` · `stage=a225_sellable_cap` · `position_id` · `symbol` · `proposed=M` · `quantity=N` · `detail`(D7 문구) | 포지션별 연속 구간 — key `a225|<포지션 id>`(메모리), 상한 없이 제출되거나 포지션이 닫히면 풂 |
| 판독 실패 · 시한 초과 | 같은 이벤트 이름 | `stage` · `position_id` · `symbol` · `detail`(고정 문구 — 원문 오류 금지) | 같은 래치 표의 다른 사유 |

- 이유: ① 등급표 · 알림 경로 무변(a091 19 + 1 · a092 기록자 census 무변) — 로그 줄이라 꺼진 알림 엔진에서도 진입을 멈추는 행이 생기지 않음.
  ② a197 `externalBuyLog`(a197_external_opposite_buy.go L440-450)가 같은 싱크에 `origin` · `stage` 필드로 기존 이벤트 이름을 쓰는 선례. ③ 「일부만 나갔다」 는 `exit.proposal_capped` 의 정의(event.go L268-271)와 같은 사실.
- 버린 후보: `exit.stop_sold_nothing`(a091 critical) — a225 는 0 주를 만들지 않음(D5). `exit.proposal_capped` 를 Notify 로 보냄(outbox 행) — design D7 이 줄을 정함, 연속 구간마다 normal 행이 쌓임.
  `exit.liquidation_delayed`(a197 critical) — 정의가 「미종결 attempt 로 유계를 넘은 지연」.

## 5. 뒤집힐 시험

### 5-a. 기존 시험(증거 탐침 제외)

**0 — 자리 대조 근거:**
- 기존 하네스(`newExitHarness` · `a218Harness` · a091 · a129 · a197 하네스)는 `NewExitObserver` 를 직접 부르고 새 판독기 필드를 채우지 않음 → nil = 판독 0 · 상한 0 = 종전 동작.
- 생산 조립(`Context.ExitObserver`)으로 관측기를 만드는 시험 13 파일(`rg '\.ExitObserver\('` — CodeGraph 「16 callers」 와 대조) 중 확정 거절을 단언하는 것은 `rg 'StateFailedConfirmed|FAILED_CONFIRMED|422|Rejected'` 로
  a198(취소 attempt 거절만) · a199(매수 거절만) 둘 — 보호 손절의 확정 거절은 0 → 생산 조립 시험에서 주기 끝 판독이 열리지 않음.
- a221 `TestA221NoProposalCancelsNoSell`(미병합)의 `SELL x10` — 그 하네스에 판독기 없음 + 브로커 접수 → 무변.
- 실행 확인은 구현 뒤(design 시험 12, tasks 3.3).

### 5-b. 증거 탐침 `a225_evidence_*` — 처분 제안

| 시험 | 지금 단언 | a225 뒤(판독기 배선 시) | 제안 |
|---|---|---|---|
| `TestA225EvidenceH1AdoptedStopLoopsOverAnAppSell`(r2) | 5 주기 내내 `999217 sell x10` 거절 · a197 판독 0 | 판독기를 달면 c2 `sell x6` 접수 | **뒤집음** → design 시험 1(RED). a197 판독 0 단언은 유지 |
| `TestA225EvidenceH2StopGoesOutOnceTheAppSellEnds`(r2) | 앱 매도 작업 중 2 주기 거절 → 끝나면 접수 | 판독기를 달면 c2 에 x6 접수 · 무장 → 주기 3 이후 모양이 달라짐 | **삭제**(목적 「거절이 끝나는 조건」 은 시험 1 · 4 가 대신함) |
| `TestA225EvidenceP1StopSubmitsFullOverAWorkingSell/{engine,flatten-all}` | 원장 작업 중 매도 위에 `sell x10` 접수(흉내 없음) | 거절 없음 → 판독 0 · 무변 | **유지 + 확장** → design 시험 1 의 「정상 경로 판독 0」 짝(계수 판독기를 달고 0 단언). 이름이 말하는 결함(G1, 원장 경로 초과 접수 가정)은 issues 로 연결 |
| `TestA225EvidenceP2RejectedStopLoopsEveryCycle` | 원장 매도(flatten-all 모양) · 흉내 거절 5 주기 | 판독기를 달면 c2 매도가능만큼 접수 | **뒤집음** → design 시험 9 |
| `TestA225EvidenceP3BrokerStandInAcceptsWithinSellable` | 흉내 브로커 대조군 | 무변 | **유지**(시험 1 · 9 가 같은 흉내를 씀) |
| `TestA225EvidenceOpsQueries` | ops-queries.sql 합성 단언(+ `A225_OPS_DB` 사본) | 무변 | **유지** |
| `TestA225EvidenceInsufficientSellableIsADefinitiveGenericRejection`(execgw) | 422 code → FAILED_CONFIRMED · `dispatch_rejected_by_broker` | 무변 — D1 사유 일치의 전제 | **유지**(머리 주석만 「증거」 → 「전제 핀」) |
| `TestA225EvidenceAnAppSellOnAManagedHoldingDoesNotBlock`(reconcile) | 앱 매도는 외부 주문 분류만 · 블록 없음 | 무변 — 확정 하한이 안 걸리는 전제 | **유지**(같은 이유) |

증거 시험 파일은 base 뒤 새 파일이라 고쳐도 gate ⑤ 「modified existing」 이 아님(번들 불요).

## 6. a221 겹침

- a221 브랜치(`/home/daniel/tossos-work/a221`, HEAD `1924faaf4`, merge-base `c95e5c8dc`) Go 변경: exitloop.go(+28 −10 — `ExitObserver` 머리 필드 2 · `ObserveOnce` 재판정 호출 · `workingSet` 유도 함수화 · `record` 표시 3 자리 · `clearTheSymbol` 매도 취소 집합) ·
  새 `exit_after_clear.go` · `exit_held_proposal.go` +3 · journal 2 파일 · 시험(a163 핀 `record` 해시 갱신 포함).
- 함수 겹침 **0**: a225 는 `submit` · `endExitOrderCycle` · `Context.ExitObserver` 만. 구조체는 a221 머리 · a225 끝.
- 줄 이동: a221 이 `submit` 위(`record` · 구조체)에 줄을 더하므로 a221 이 먼저 착지하면 a225 의 `submit` 앵커(L1574-)가 밀림 → a225 는 main 병합 뒤 번들 재생성(번들의 source_sha256 은 파일 단위 — 1.1 INDEX 의 같은 파일 함수들이 같은 값). a225 가 먼저면 a221 쪽이 재생성.
- 의미 겹침: a221 재판정은 `submit` 을 지나므로 상한이 걸림(§1-b). a221 첫 판 보류는 제출 없음 → a225 대기열에 안 들어감. design 「롤백 · 배포」 의 a221 ADDED 문장 MODIFIED 는 문서 일.

## 7. design 과 코드가 어긋나는 곳 — Manager 질문(문서 무편집)

v1(`d0bcd2df7`) 대비 v2(`8ed17867a`)가 이미 정한 것(이 문서 초안의 질문 중 닫힌 것): 판독기 운반은 Options 필드 + 배선(시험 10) · 판독은 기록 전용 `opts.Retrier`(D2) ·
「0 → 제출 막음」 폐기(D5 — 그래서 `parseDecimal` 의 거짓 0 이 무해해짐) · 정수 내림(D4) · 열 조건을 `ReasonDispatchRejected` 로 좁힘(D1) · 한 번 소비(D3).
남은 것:

1. **`submit` 편집 범위 확인** — v2 에서 a225 는 0 을 만들지 않으므로 B2(0 주 갈래) 사유 편집은 불필요 → `submit` 편집은 「상한 한 줄 + B15 대기열 한 갈래」 둘. 상한이 걸리면 `capped=true` 로 a129 줄 · 확정 로그에 실을지(제안: 참).
2. **「a197 이 판독한 주기엔 건너뜀」(D2) 의 판별 자리** — 지금 신호가 없음(§1-c). (가) `endExitOrderCycle` 에서 a197 호출 **전에** `len(o.externalBuyQueue) > 0` 를 읽어 건너뜀(과대 근사: a197 이 판독 전에 반환해도 건너뜀 — 그 주기 판독 0, 대기열 유지, 다음 주기 판독; a197 무편집, 편집은 이미 대상인 `endExitOrderCycle` 한 줄 더). (나) a197 판독 자리(`readExternalBuyRows` 또는 `runExternalBuyStage`)에 「이 주기에 판독했음」 표시 한 줄(정확, 대신 a197 기존 함수 하나가 gate ⑤ 대상 + a197 시험 영향). 권고 (가). 결정 필요.
3. **「닫힌 포지션의 기억은 주기 끝에서 지움」(D3) 의 재료** — `endExitOrderCycle(ctx)` 에는 작업 집합이 없음(a218 은 `recordGivebackMarks` 가 `g.states` 로 정리). (가) 주기 끝에 낡은(5 초 초과) 기억을 지움 — 닫힌 포지션의 기억도 5 초 안에 사라짐, 작업 집합 불요. (나) 단계가 이미 하는 원장 재확인(`Positions`)이 있을 때만 그 결과로 정리. (다) `ObserveOnce`(a221 편집 함수)에서 작업 집합을 넘김 — a221 과 같은 함수를 고침. 권고 (가). 결정 필요.
4. **기억 소비 범위** — D3 「제출 수량을 정하는 자리에 닿을 때만 소비」: 같은 포지션에 익절이 그 5 초 안에 `submit` 에 닿으면(손절 거절 직후 시세 급등) 소비할지. 제안: 보호 손절일 때만 소비(익절은 상한도 소비도 없음 — 다음 손절 기회를 남김). 확인.
5. **경보** — §4 제안(Notify 없이 전용 로거 warn 줄 · 이벤트 `exit.proposal_capped` · `stage=a225_sellable_cap` · 메모리 래치 `a225|<포지션>`). 승인 또는 Notify 로 바꿀지.
6. **a207 해소 알림 문구(D7 요청)** — c1 거절(release → a207 연속 해제 셈 +1) 뒤 c2 상한 주문(10 중 6)이 접수되면 `noteUnblocked`(L1655 → a207_unblock_notice.go L52-80)가 normal 알림 「청산 막힘이 풀려 주문이 접수됐다 · … 브로커가 청산 주문을 받았다」 를 냄. 수량 · 상한 필드가 없어 「전량 해소」 로 읽힐 수 있음(남은 4 주는 앱 매도가 덮음). (가) 그대로 두고 a225 warn 줄이 같은 주기에 「N 주만」 을 말함(코드 무편집). (나) 상한일 때 본문에 「판정 M 주 중 N 주(매도가능 상한)」 를 더함 — `noteUnblocked` 시그니처 · 본문 편집(기존 함수 + 번들 + a207 시험 영향). 권고 (가) — 결정 필요.
7. **증거 탐침 처분** — §5-b 제안(H1 · P2 뒤집음, H2 삭제, P1 유지 + 확장, P3 · ops · execgw · reconcile 유지).
8. **판독 시각의 기준** — D3 은 「판독 요청 시작 시각(`o.clk`)」, 판독기의 `FetchedAt` 은 `time.Now()`(adaptSellableQuantity — 시험 시계와 무관). 제안: `FetchedAt` 을 쓰지 않고 요청 직전 `o.clk.Now()` 를 기억(design 문장 그대로). 확인만.
