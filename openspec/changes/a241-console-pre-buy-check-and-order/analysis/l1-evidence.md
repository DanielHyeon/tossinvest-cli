# a241 L1 증거 — CodeGraph · 현재 HEAD 대조(task 1.1)

- 기준: 워크트리 `TossOS.worktrees/a241`, 브랜치 `feat/a241-console-pre-buy-check`, 시작 커밋 `7bb567c90`.
- CodeGraph: v1.6.7, 세션 기본 색인(primary checkout `/mnt/D/Axipient/workspace/TossOS`, main `4e3b1a41d`).
  `git diff --stat 4e3b1a41d 7bb567c90` = 7 파일 전부 `openspec/changes/a241-…` 문서 — 코드는 같은 판이라 색인의 file:line 을 그대로 씀.
  아래 줄 번호는 모두 워크트리 파일을 다시 열어 확인한 값(손으로 읽은 곳은 「HEAD 확인」 으로 적음).
- 실 API · 운영 설정 · 운영 콘솔 읽기 0. 이 문서의 「실측」 은 Manager 가 design D3 에 적은 것뿐이고 이 로트에서 새로 잰 실측은 없음.

## 1. 콘솔 공유 공식 클라이언트와 읽기

| 대상 | 자리 | 결론 |
|---|---|---|
| `consoleBroker` | `cmd/tossctl/console.go:777` | 콘솔의 단일 계좌 해석 · 클라이언트 보관(지연 생성) |
| `newConsoleBroker` | `cmd/tossctl/console.go:794` | `runConsole` 이 한 번 만들어 모든 읽기 seam 에 넘김(`reads`) |
| `consoleBroker.resolve` | `cmd/tossctl/console.go:840` | 잠금 아래 한 번만 `verifyBrokerFactory` — 새 클라이언트 · 새 토큰 관리자 없이 이것만 씀 |
| `consoleBroker.TypedMarketCalendar` | `cmd/tossctl/console.go:888` | 달력 읽기 — 기존 그대로 재사용 |
| `consoleBroker.requestContext` | `cmd/tossctl/console.go:802` | 콘솔 수명 ctx 와 묶음 — 새 seam 도 같은 관례(`lazyHoldings.Holdings` `:943`) |
| `verifylive.Broker.Prices` | `internal/verifylive/verifylive.go:583` | 시세는 resolve 가 준 Broker 에 이미 있음 |
| `official.Client.Candles` | `internal/official/candle_reads.go:53` | Broker 인터페이스에 없음 → 달력과 같은 좁은 인터페이스 타입 단언(`console.go:895` 관례) |
| `official.Client.ExchangeRate` | `internal/official/market_reads.go:55` | 같음. `RateRaw` = 매수 기준 환율 원문(`adaptExchangeRate` `:106`) |
| `scheduler.AdaptOfficialCalendar` | `internal/scheduler/calendar.go:56` | KR 은 `Integrated.RegularMarket`, US 는 `RegularMarket`(`:111-117`) — 정규장 창을 이것으로 읽음 |
| 달력 날짜 관례 | `cmd/tossctl/marketschedule.go:92` | 요청 날짜 = 지금을 거래소 시간대로 바꾼 날짜 — 같은 관례 |
| 일봉 날짜 관례 | `tools/a140-breakout-signal-shadow/a203_universe.go:86-89` | 일봉 `Time` 을 `Asia/Seoul` 날짜로 읽음(KR). US 는 `America/New_York` 날짜로 읽기로 함 — **US 일봉 시각 관례는 미측정**(design D3 의 `[확인 필요]` 와 같은 자리) |

## 2. 기존 TTL 캐시 관례

- `holdingsCache` (`internal/console/holdings.go:144`): 뮤텍스를 읽기 동안 잡아 한 번만 읽음, TTL 은 **성공이 아니라 시도**를 묶음(`tried`, `:153-159`),
  실패해도 앞 읽기를 버리지 않음(`refreshLocked` `:241`), 읽기 제한 시간 `holdingsTimeout` 10초(`:85`).
- 검증 중 양보: `Console.verifyHold` (`internal/console/holdings.go:271`) — 실계좌 검증이 돌면 읽지 않음.
- spec 하한: 콘솔 브로커 캐시 TTL 15초 이상(`holdings.go:36` 주석의 operator-console 문장).
- 결론: 새 캐시는 같은 모양(종목별 항목 · 시도 기준 TTL 15초 · 10초 제한 · 검증 중 양보). 서버 폴러 없음.

## 3. 편입 설정 읽기와 처음 손절

- 콘솔은 이미 `AdoptionSettings.Load()` 를 받음(`internal/console/settings.go:29`, 배선 `cmd/tossctl/console.go:637` `consoleSettingsSeam`).
  `config.Adoption.DefaultStopPct` (`internal/config/engine.go:122`).
- 엔진의 편입 손절: `exitpolicy.SyntheticStop(observed, pct)` (`internal/exitpolicy/adoption.go:87`, 호출 `internal/app/engine/adoption.go:374`).
  콘솔도 이 공개 함수를 그대로 부름 — 식을 옮겨 적지 않음.

## 4. 본전(비용 포함)과 비용 모형 생성자

- 엔진: `ExitObserver.breakEven` (`internal/app/engine/exitloop.go:1119-1129`) → `o.opts.Costs.BreakEvenSellPrice(진입가, "1", market)`.
- `opts.Costs` 를 채우는 자리: `cmd/tossctl/engine.go:677-679` `ectx.ExitObserver(engine.ExitObserverOptions{ … Costs: costs.DefaultModel(), …})`.
  `Context.ExitObserver` (`internal/app/engine/exitwiring.go:319-376`)는 `Costs` 를 덮지 않음(HEAD 확인).
- 같은 생성자를 쓰는 다른 자리: `internal/app/engine/guardian_wiring.go:105`, `internal/app/engine/gateway.go:210`.
- `costs.DefaultModel` (`internal/costs/costs.go:189`), `Model.BreakEvenSellPrice` (`internal/costs/costs.go:534`).
- 결론: 콘솔은 `costs.DefaultModel().BreakEvenSellPrice(가격, "1", 시장)` 을 부름. 엔진 배선이 다른 생성자로 바뀌면 시험이 깨지도록
  `engine.go` 의 그 리터럴을 AST 로 읽어 고정(task 1.3). 설계와 어긋남 없음 — 멈출 일 없었음.

## 5. 추적 하한 배율과 토글

- 상수: `internal/app/engine/a218_trailing_floor.go:20-29` — `trailingFloorTrigger = "1.012"`, `trailingFloorKeep = "0.98"`, `trailingFloorUSBreakEvenMargin = "1.007"`.
- 쓰임: `raiseTrailingFloor` `:74`, `trailingFloorWatermark` `:124` (US 는 고점 ≥ 본전 × 1.007 도 요구).
- 토글: `config.Engine.ExitTrailingFloor` 하나(`internal/config/engine.go:73`) — KR · US 가 같은 키. 엔진은 기동 때만 읽음(`exitwiring.go:367`).
  콘솔은 지금 이 키를 읽지 않음(`rg ExitTrailingFloor internal/console cmd/tossctl` 0건) → 새 읽기 seam 이 config 파일에서 읽음(다음 기동 값, 엔진 메모리 값 아님 — 화면에 그렇게 적음).

## 6. route 등록과 정적 검사

- 등록: `Console.routes` (`internal/console/console.go:756-887`), 화면별 등록 함수 관례 `registerOrders` (`internal/console/orders_page.go:29`).
- 읽기 전용 감싸개: `Console.readOnly` (`internal/console/console.go:1016`).
- 정적 검사 `internal/console/static_test.go`:
  - `sharedAccountVerbs` (`:716`)에 `"buy"` 가 있음 → `/buy-check` 는 그대로면 「route names "buy"」 로 실패.
  - 예외는 `consoleAccountReads` (`:761`, 지금 `{"/orders"}`) — byte 단위 경로 + `readOnly` + CSRF 밖일 때만(`routeReadsTheAccountRecord` `:771`).
  - 결론: `/buy-check` 를 `session0(readOnly(…))` 로 등록하고 `consoleAccountReads` 에 그 경로 하나를 더함(spec 문장과 같은 커밋).
  - 주입 능력 열거 `consoleCapabilities` (`:949`) — 새 `Options` 필드는 여기 메서드 집합과 함께 열거해야 함. 이름에 계좌 동사(order · buy · place …) 금지.
- `cmd/tossctl/console_test.go:219` — `internal/console` 을 import 하는 파일은 `console.go` 하나뿐 → 읽기 구현은 새 파일, console 타입으로 옮기는 어댑터만 `console.go` 에 새 타입으로.
- `cmd/tossctl/console_test.go:304` — `Options` 필드 이름에 broker · client · order · place · cancel 금지 → 필드 이름 `PreTrade`.

## 7. a166 census

- `internal/accountbudgetruntime/a166_wiring_census_test.go:81-95` `wiringImportant`: `Do` · `RoundTrip` · `NewClient` · `Budget` 셀렉터, `official.New` 등.
  새 코드에 이 이름의 셀렉터를 두지 않음(`sync.Once.Do` 포함 — 뮤텍스만 씀).
- `testdata/a166-wiring/shapes.json` 의 콘솔 키는 `cmd/tossctl/console.go|consoleBroker|resolve` · `cmd/tossctl/instrument_names.go||buildConsoleAccountBroker` 둘 —
  `runConsole` 은 없음. 이 로트는 두 함수를 고치지 않음.

## 8. 고칠 기존 함수(gate ⑤)

- `runConsole` (`cmd/tossctl/console.go:209`) — `console.Options` 리터럴에 `PreTrade:` 한 줄. 분기 · return 은 그대로.
- `Console.routes` (`internal/console/console.go:756`) — `c.registerPreTrade(mux)` 한 줄. 분기 · return 은 그대로.
- 두 함수의 FLM 번들은 `analysis/function-logic/` 에 둠. 그 밖의 새 코드는 전부 새 파일 · 새 함수.
