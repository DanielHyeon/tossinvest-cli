# a241 L3 기억 recall(task 3.1 앞)

- 질의 시각: 2026-12-18, 워크트리 `TossOS.worktrees/a241`.
- 채널 둘 다 봤음. 기억은 advisory — 아래 「적용」 은 현재 HEAD 로 다시 확인한 뒤 쓴 것.

## Hindsight(bank `tossos-dev-episodes`)

질의: 「주문 발주 멱등 ClientOrderID 중복 주문 rate budget 콘솔 상태 변경 route 교훈」(budget mid).

| 기억 | 적용 |
|---|---|
| a165 교훈 1 — 재시도 창 판정은 주입 Clock 하나로, `context.WithTimeout` 은 매달린 전송을 끊는 실시간 상한으로만 | 표지 5분 만료는 콘솔 주입 시계 `c.now` 로만 판정(`buyTicketStore.take`). `buySubmitTimeout` · `buyReadyTimeout` 은 실시간 상한일 뿐 판정에 쓰지 않음 |
| a166 census(ai-memory gotcha 와 같은 내용) — 배선 함수 본문 · `Budget`/`NewClient`/`Do` 선택자를 통째로 고정, 선택 시험에 안 잡힘 | 콘솔 매수의 budget 결속 확인이 `factory.Budget()` 을 부르므로 `internal/accountbudgetruntime/testdata/a166-wiring/sites.json` 에 한 줄 등록(아래 evidence §6). 고정된 함수(`consoleBroker.resolve` · `newRootOfficialClient` · `rootBudgetOwner.get`)는 고치지 않음 |
| a216 — 콘솔 호출 자리에서 요청 ctx 취소가 비동기로 일을 끊음 → `context.WithoutCancel` | 발주는 `context.WithoutCancel(r.Context())` + 30초 상한 — 브라우저가 끊겨도 반쯤 보낸 주문을 남기지 않음 |
| a198 — 「새 가드 제안은 거부할 정상 입력을 적어 기각」 | Pre-Edit 의 「거부하는 정상 입력」 절에 열거(운영 budget OFF 면 모든 확정 거부 등) |
| a197 — 「이미 냈다」 표시는 원장 행 자체 | 하루 누적은 기록 파일을 다시 읽어 셈(따로 세는 카운터 없음) |

## ai-memory

질의: `order idempotency OR clientOrderId OR "rate budget" OR "console route" OR 중복주문`.

| 기억 | 적용 |
|---|---|
| `gotchas/console-change-gate-lessons-a173-a177.md` ① — 기존 Go 함수 본문 1줄(시험 함수 포함) = gate ⑤ FLM 번들 1개 | 정적 시험 함수 셋(`routeFindings` · `TestEveryStateChangingRouteAlsoGoesThroughTheCSRFGate` · `TestTheSeamsWithVerbExemptionsAreEnumeratedAndArgued`)을 고치기 전에 AST 번들을 뽑고, 같은 파일을 만진 L1 번들의 AST 도 다시 뽑음 |
| 같은 페이지 ② — 상태 갈래 밖에서 영값을 그리면 샌다 | 토글 OFF 화면을 L3 편집 전 바이트와 대조하는 시험(`TestA241BuyToggleOffScreenIsByteIdenticalToL1b`) — 꺼짐 · 미배선 · 설정 오류 셋 |
| `gotchas/a166-census-freezes-wiring-function-bodies.md` | 위 Hindsight 행과 같음 |
| 세션 기록(`clientOrderId` 멱등 키 문서 원문 인용) | `internal/orderintent/intent.go` 의 `ClientOrderID` 주석 · `internal/official/orders_write.go` 의 본문 · echo 검사로 재확인(evidence §3) |
