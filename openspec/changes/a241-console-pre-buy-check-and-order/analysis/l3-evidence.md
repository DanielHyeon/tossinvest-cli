# a241 L3 증거 — CodeGraph · 현재 HEAD 대조(task 3.1)

- 기준: 워크트리 `TossOS.worktrees/a241`, 브랜치 `feat/a241-console-pre-buy-check`, 시작 커밋 `92f3e9ffa`(3.0 커밋 뒤 `30acc60d0`).
- CodeGraph: v1.6.7, 세션 기본 색인(primary checkout, main). 질의 셋 — ① `trading.Service.Place PreviewPlace guard ClientOrderID PlaceIntent hybrid PlacePendingOrder official PlaceOrder`
  ② `buildOrderCreate apiOrderCreate clientOrderId postWithHeaders official Client budget Priority Normal accountbudget`
  ③ `consoleBroker resolve newConsoleBroker verifyBrokerFactory buildConsoleAccountBroker runConsole`. 줄 번호는 모두 워크트리 파일을 `rg -n` 으로 다시 연 값.
- 실 API · 운영 설정 · 운영 장부 · 운영 콘솔 읽기 0. 이 문서에 실측은 없음(시험은 지어낸 창구 · 로컬 httptest 뿐).

## 1. 발주 게이트 — `trading.Service.Place`(읽기만)

| 대상 | 자리 | 결론 |
|---|---|---|
| `Service.Place` | `internal/trading/service.go:186` | ① `placeIntentSupported` ② sell 정책 ③ fractional 정책 ④ `guard(ActionPlace, PreviewPlace(intent), opts)` ⑤ `broker == nil` → `ErrLiveMutationPending` ⑥ `broker.PlacePendingOrder` |
| `Service.guard` | `:237` | `trading.place`(requireActionEnabled) → `opts.Execute` → `trading.allow_live_order_actions` → 확인 토큰 상수시간 비교 |
| `Service.PreviewPlace` | `:109` | `ConfirmToken(CanonicalPlace(intent))` — `ClientOrderID` 는 canonical 에 없음(`internal/orderintent/intent.go` 주석) |
| `placeIntentSupported` | `:269` | 비소수 주는 limit 만, KR 은 KRW, US 는 KRW · USD |

결론: 콘솔 창구는 `trading.NewService(cfg.Trading, consoleBuyBroker)` 를 만들고 `Place(ctx, intent, ExecuteOptions{Execute: true, Confirm: PreviewPlace(intent).ConfirmToken})`.
`trading.place` · `allow_live_order_actions` 게이트는 그대로 적용됨(시험 `TestA241ConsoleBuySubmitGoesThroughTheTradingGate`). 주문 경로 패키지 수정 0.

## 2. 공식 경로와 WTS — hybrid · ops(읽기만)

| 대상 | 자리 | 결론 |
|---|---|---|
| `hybridBroker.PlacePendingOrder` | `internal/hybrid/broker.go:65` | `off == nil` · `Prefer == "wts"` · `!officialEligiblePlace` 이면 **WTS 로 감**. 공식 실패 뒤 WTS 재시도는 없음 |
| `ops.OfficialBroker` | `internal/ops/write_operations.go:20` | 공식 전용 trading.Broker(MCP 가 씀, `cmd/tossctl/mcp.go:77`) — 정정 · 취소도 가짐 |
| 콘솔 공유 클라이언트 | `cmd/tossctl/console.go:847` `consoleBroker.resolve` → `verifyBrokerFactory`(`cmd/tossctl/verify.go:875` `buildVerifyBroker`) | 돌려주는 것은 `*official.Client`(`newRootOfficialClient`) — WTS 세션 클라이언트가 아님 |

**설계와 다르게 한 것(보고):** 지시서는 「hybrid 공식 경로」 를 말하지만 hybrid 는 설정(`openapi.prefer=wts`)에 따라 WTS 로 갈 수 있음. 콘솔에는 WTS 세션이 없고,
WTS 를 구조로 닫으려고 hybrid 를 쓰지 않고 **발주 전용 trading.Broker**(`cmd/tossctl/a241_console_buy.go` `consoleBuyBroker` — `PlacePendingOrder` 만 공식 `PlaceOrder` 로, 정정 · 취소 · 동작 조회는 거부)를 새 파일에 둠.
`ops.OfficialBroker` 를 쓰지 않은 이유: 정정 · 취소 능력까지 붙어 있고, 「브로커로 보냈는지」(sent)를 알 수 없어서. 주문 경로 패키지 수정은 없음 — 멈출 조건 아님.

## 3. `ClientOrderID` 가 브로커 요청에 실리는가 — 실림(멈출 조건 아님)

| 대상 | 자리 | 결론 |
|---|---|---|
| `PlaceIntent.ClientOrderID` | `internal/orderintent/intent.go` `PlaceIntent` | 브로커 멱등 키(문서 「동일 값으로 재요청 시 이전 주문 결과를 그대로 재반환 … 10분간 유효」) |
| `buildOrderCreate` | `internal/official/orders_write.go:100` · `:113` · `:122` | 두 변형 모두 `ClientOrderID: intent.ClientOrderID` — JSON `clientOrderId,omitempty` |
| `Client.PlaceOrder` | `:182` | 응답 echo 가 다른 키면 오류(남의 주문 번호를 붙이지 않음) |
| 기존 시험 | `internal/official/orders_write_test.go` `TestPlaceOrderEchoedClientOrderIDMatches` 등 | 본문에 키가 실림을 잼 |
| a241 시험 | `cmd/tossctl/a241_console_buy_test.go` `TestA241ConsoleBuyKeyReachesTheWireBody` | 콘솔 창구 → trading.Service → 실제 `official.Client` → **로컬 httptest** 본문에 `clientOrderId` · `BUY` · `LIMIT` · 가격 · 수량이 실림(실 API 아님) |
| 키 형식 | `internal/journal/idempotency.go:78` `ValidClientOrderID` | ≤ 36자 · `[A-Za-z0-9_-]`. 콘솔 키 = `a241c-` + base32 24자(30자) — 발급 때와 발주 때 둘 다 검사 |

## 4. 계정 공유 rate budget — 콘솔 공유 클라이언트는 budget 이 켜져 있으면 결속됨(멈출 조건 아님)

| 대상 | 자리 | 결론 |
|---|---|---|
| `newRootOfficialClient` | `cmd/tossctl/root_budget.go:93` | `root.budgetOwner` 가 있으면 `factory.NewClient` |
| `Factory.NewClient` | `internal/accountbudgetruntime/runtime_linux.go:104` | ModeOff → 결속 없는 `official.New`, ModeRequired → `official.NewWithAccountBudget` |
| `Factory.Budget` | `:284` | OFF 면 nil |
| `Client.UsesAccountBudget` | `internal/official/account_budget.go:42` | 봉인 · 결속 transport · 토큰 클라이언트가 같은 budget 인지 |
| 우선순위 | `internal/accountbudget/transport_linux.go:21` `WithPriority` · `:24` `PriorityFromContext`(기본 Normal) | 콘솔 발주 ctx 에 `Normal` 을 못 박음(부르는 쪽이 Critical 을 달고 와도 내림 — `TestA241ConsoleBuySubmitGoesThroughTheTradingGate`) |

결론: 콘솔 공유 클라이언트(`consoleBroker.resolve` → `buildVerifyBroker` → `newRootOfficialClient`)는 `TOSSOS_ACCOUNT_BUDGET_MODE=required` 일 때 계정 budget 에 결속됨.
콘솔 창구는 확인 화면 때와 발주 직전에 `consoleBuyBudgetBound` 로 `factory.Budget()` 이 nil 이 아니고 `client.UsesAccountBudget(b)` 가 참인지 봄 — 아니면 거부(D6-7 fail-closed).
**운영 영향(사람이 알아야 함):** 기억(2026-12-05 핀)에 「예산은 OFF」 로 적혀 있음 — 그 상태 그대로면 콘솔 확정은 모두 「rate budget 에 연결되지 않아」 로 거부됨. 운영 설정은 읽지 않아 지금 값은 확인하지 않았음(L4 사람 결정).

## 5. 콘솔 route · 게이트 · peer

| 대상 | 자리 | 결론 |
|---|---|---|
| `Console.mutating` | `internal/console/console.go:953` | POST · (원격) same-origin · URL-encoded 폼 · 본문 상한 · CSRF |
| `Console.session0` | `:906` | 모든 route 의 세션 게이트 |
| `remoteRuntime.security` · `peer` · `sameOriginForMutation` | `internal/console/remote.go:248` · `:208` · `:238` | 원격 모드의 HSTS · CSP · 허용 CIDR · Host 검사. peer 는 `r.RemoteAddr` 만(X-Forwarded-For 안 봄) |
| route 등록 | `registerPreTrade`(a241 L1 이 만든 함수, `internal/console/a241_pretrade_http.go`) | L3 두 route 는 `c.registerBuyLimit(mux)` — `Console.routes`(base 함수) 편집 0 |
| route 정적 검사 | `internal/console/static_test.go` `consoleStateChanging` · `routeFindings` · `TestEveryStateChangingRouteAlsoGoesThroughTheCSRFGate` · `consoleCapabilities`, `orders_static_test.go` `TestTheSeamsWithVerbExemptionsAreEnumeratedAndArgued` | 두 경로를 상태 변경 목록에, 「buy」 예외는 `consoleBuyLimitRoutes`(byte 단위 · CSRF 안 · 낱말 하나), 능력 `BuyLimit` 은 메서드 다섯 · 동사 예외 셋 |
| `verifyHold` | `internal/console/holdings.go:271` | 실계좌 검증 중이면 확정 거부(검증 측정을 흔들지 않음 — 지시서 밖 추가 거부, 보고) |

peer: 콘솔은 소켓 주소를 `buyPeer`(같은 파싱 — `remoteRuntime.peer` 와 같은 식)로 읽음. 로컬 모드(원격 없음)도 같은 함수.

## 6. 설정 · audit · census

| 대상 | 자리 | 결론 |
|---|---|---|
| 설정 파일 읽기 관례 | `internal/config/notifications_io.go` `LoadRawNotifications` | 블록 하나를 따로 읽는 관례 — `LoadConsoleBuyOrder` 를 새 파일 `internal/config/a241_console_buy_order.go` 에(기존 `load()` 편집 0). 쓰기 함수 없음(화면 control 없음) |
| 스키마 | `schemas/config.schema.json` | 최상위 `additionalProperties: false` → `console.buy_order` 블록을 더함(스키마 판 5 그대로 — 더하기만, 기본 닫힘) |
| 기존 audit | `cmd/tossctl/operatingsettings.go:89` `openAuditLog`, `internal/audit/audit.go:188` `Record` · `:294` `Entries` | `Entries` 는 못 읽는 줄을 **건너뜀** — 하루 누적을 「다시 읽어 셀」 때 줄을 잃으면 적게 셈(덜 막는 쪽). 그래서 같은 데이터 폴더의 새 append-only 파일 `console-buy-orders.jsonl`(O_APPEND · fsync · 0600)을 쓰고, 한 줄이라도 못 읽으면 거부 |
| a166 census | `internal/accountbudgetruntime/a166_wiring_census_test.go` `wiringImportant`(`Budget` 선택자) | `cmd/tossctl/a241_console_buy.go|consoleBuyBudgetBound|factory.Budget` 를 `sites.json` 에 등록(class `required-or-off-boundary`). `shapes.json` 의 고정 함수는 고치지 않음 |

## 7. 증거 조정(CodeGraph ↔ 현재 HEAD)

- CodeGraph 가 보인 소스와 워크트리 소스의 차이: 없음(주문 경로 · 콘솔 배선 파일은 base 이후 a241 만 고쳤고, 위 줄 번호는 워크트리 값).
- CodeGraph 가 못 보는 것: 운영 budget 모드(환경 변수) — 코드로만 판단, 운영값은 안 봄.
