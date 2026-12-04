# a222 증거 — 청산 관측 경로가 시세 통화를 대조하지 않음

- 기준: worktree `/home/daniel/tossos-work/a222`, 브랜치 `feat/a222-exit-observation-checks-quote-currency`, HEAD = main `412636f8d`(2026-12-04 14:41 KST). `base-commit.txt` = `412636f8d9e27c420986bbccb59b1826baf920cf`.
- 범위: 증거 단계만. 생산 코드 · 기존 시험 변경 0. 임시 시험 · 후보 코드는 스크래치 worktree(`/home/daniel/tossos-work/a222-scratch`, 같은 base, detached)와 이 worktree 의 실행 중에만 있었고 사본을 `experiments/*.txt` 로 둠.
- 값은 전부 합성(US AAPL · 10 주 · 진입 100 · 초기 손절 80 / KR 005930 · 10 주 · 진입 70000 · 초기 손절 68000). 운영 config · 저널 · 콘솔 · .env · 토큰 파일은 읽지 않음. 실 시세 API 호출 0(시험은 전부 가짜 가격 판독기 · httptest).
- 표기: **확인함** = 이 문서의 산출물(AST · 시험 원문 · 집계 스크립트 출력)로 잰 것. **추정** = 코드 읽기 · 논증뿐이고 시험하지 않은 것.
- 분기 번호(Bn)는 `ast-evidence/*.ast.json`(tools/logic-map 산출물)의 열거, 줄 색인은 `ast-evidence/INDEX.md`(같은 폴더 `ast_index.py` 로 생성).

## 0. 결론

| # | 판정 | 상태 |
|---|---|---|
| Q1 | 청산 관측 가격의 생산 출처는 **하나** — 공식 `GET /api/v1/prices` → `official.adaptPrices` → `domain.Quote` → `ExitObserver.observe`. 통화는 `adaptPrices` 까지 실려 오고(L174) `observe` 가 `observedQuote` 를 만들 때(L948) **버려짐**. 그 뒤 어느 단계에도 통화 필드가 없음. 거름은 기호 · 양수 · 유한 · 시각뿐(B4 L937, B7 L944) | 확인함(AST §2) |
| Q2 | 편입 경로(`ReconcileDriver.observeCandidates`)는 같은 `Prices` 응답을 **시장 통화와 대조**함(B11 L341, `adoptionCurrency` 는 kr→KRW · us→USD · 그 밖 거부). 전략 진입 쪽 엄격 판독기(`official.StrictLastPrice`)도 `CURRENCY_MISMATCH` 로 거부(strict_quote_reads.go L399 · L413-421). 청산 관측만 대조가 없음 | 확인함(AST · 코드 인용 §2) |
| Q3 | 잘못된 통화 시세 **한 번**이 만드는 것(엔진 · 저널 수준, 토글 · 정책 무관): **KR** 포지션에 USD 숫자(50.2) → 그 주기 **전량 손절 매도 발의**(10 주, 지정가 50.2). **US** 포지션에 KRW 숫자(140000) → 그 주기 익절 발의(@140000 — 실제로는 안 채워질 지정가) + 고점 140000 영구 기록 + 보호선 상향(RATCHET PROFIT_LOCK 116 · LADDER rung3 103.5) → 그 주문이 체결 없이 끝난 다음 정상 주기(103)에 **전량 보호 매도 발의**. 토글 ON 이고 이미 작업 주문이 걸려 있던 주기면 **추적 하한 137200 이 커밋**되고, 작업 주문이 끝난 뒤 정상가 121 에서 전량 매도(대조군은 매도 0) | 확인함(엔진 탐침 §4) |
| Q4 | 관측 경로가 꼬리표를 **전혀 읽지 않음**을 직접 확인: 같은 숫자를 맞는 통화 / 틀린 통화 꼬리표로 넣은 8 쌍의 결과가 줄 단위로 같음 | 확인함(§4) |
| Q5 | 공식 `PriceResponse` 계약: `currency` 필수 · enum `KRW`/`USD` · 「클라이언트는 unknown enum 값을 허용하도록 구현해야 함」, 원화 환산가 필드 **없음**(속성은 symbol · timestamp · lastPrice · currency 넷). 저장소의 `/prices` 응답 행 24 개 + 조립 틀 2 개(작성자 fixture + 명세 예시 2) 중 통화 빈 값 0 · 키 없음 0 · KRW/USD 밖 0 · 해외 종목에 KRW 1(엄격 판독기의 **의도된 거부 시험**). **실계좌에서 받은 `/prices` 원문 캡처는 저장소에 0 건** | 확인함(§3) |
| Q6 | 「통화 혼동이 실제로 생길 수 있는가」: 공식 계약과 저장소 증거 안에서는 **혼동을 만드는 응답 모양이 발견되지 않음**(계약상 한 행 = 한 통화 · 한 가격, 환산가 필드 없음). 남는 경로는 브로커 결함 · 계약 밖 응답 · 미래 enum 뿐이고, 그 빈도는 저장소 증거로 잴 수 없음. 다만 같은 브로커의 WTS 표면(이 경로 밖)은 해외 종목에 원화 환산가(`currentPrice.krw` · `closeKrw` · `currencyMode: KRW`)를 실어 보내므로 「브로커 생태계에 원화 표기 해외 가격이 존재함」은 확인함 | 확인함(fixture) · 빈도는 미측정 |
| 추천 | 후보 **C1**(알려진 통화가 시장 통화와 다를 때만 그 주기 관측에서 거름 · 빈 값 · 모르는 값은 통과). 거짓 매도 경로 전부를 대조군과 같게 되돌리고(실측), 빈 통화 · enum 밖 통화의 손절은 살림(C3 는 빈 통화, C2 · C3 는 enum 밖에서 손절을 끔 — 실측). 기존 시험 영향은 시험 가짜 꼬리표 결함 1 곳(8 시험) | §5.2 · §6 |

## 1. 기억 회고 (advisory — 현재 코드로 재검증함)

- Hindsight(bank `tossos-dev-episodes`, a219 종결 2026-12-04): 「exit-observation path 는 quote 가 positive 와 finite 인지만 확인하며 currency 를 확인하지 않음」, 「currency filter 는 빈 currency quote 를 제거할 수 있지만 stop-loss observation 을 kill 할 수 있으므로 별도 변경 필요」. 현재 코드 `exitloop.go` L937 · `adoption.go` L341 로 재확인함.
- a219 archive `review.md` 6번 항목(같은 내용, Manager 처분). ai-memory 는 조회하지 않음(Hindsight · a219 review 가 같은 사실을 줌 — 「없음」이 아니라 「그 채널은 안 봤음」).

## 2. 시세 출처와 통화 필드 (CodeGraph + AST)

CodeGraph(primary checkout 색인, HEAD 동일 `412636f8d`)로 `ExitObserver` · `PriceReader` · `observeCandidates` · `Context.ExitObserver` 를 찾고, 함수 내부는 `ast-evidence/` AST 로 열거함. 생산 `observedQuote{…}` 구성 자리는 저장소 전체에서 **1 곳**(exitloop.go L948, `rg` 확인), `.Prices(` 생산 호출 자리는 청산 쪽 1 곳(L921).

배선(확인함 — 코드 인용):
- `Context.ExitObserver`(exitwiring.go L337) `opts.Prices = c.Official`. `Context.Official` 은 `*official.Client`(engine.go L399-404: `official.New` 또는 `BudgetFactory.NewClient` — 둘 다 `*official.Client` 반환, accountbudgetruntime runtime_linux.go L104). 사이에 캐시 · 변환 계층 없음(`internal/official` 의 캐시는 계좌 발견용, client.go L254).
- `NewExitObserver` L379 `Retrier.EnginePollReaderAllowed(opts.Prices)` — 판독기를 폴 바인딩에 묶음(다른 판독기 주입 거부).

| 단계 | 파일:줄 | 통화 필드 | 채워짐 | 비교 |
|---|---|---|---|---|
| 공식 응답 `PriceResponse` | docs/migration/openapi.latest.json(components.schemas.PriceResponse) | `currency`(필수, enum KRW/USD, unknown 허용 지시) | 브로커 | — |
| `apiPrice` 해독 | official/market_reads.go L133-138 | `Currency string` | JSON 그대로(빈 값 · 키 없음 = "") | 없음 |
| `Client.Prices` | market_reads.go L142-150(B1 L146 오류만) | — | — | 없음 |
| `adaptPrices` | market_reads.go L168-183(B1 range L170, 거름 0) | `domain.Quote.Currency` | L174 그대로 복사 | 없음. 가격은 `parseDecimal`(L15-24: 빈 값 · 해독 실패 → 0) |
| `ExitObserver.observe` | exitloop.go L915-986 | 읽지 않음 | — | **없음**. B4 L937: 미요청 기호 · `Last<=0` · NaN · Inf 만 거름. B7 L944: 시각(미래 · 증거 수명 초과) 거름 |
| `observedQuote` | exitloop.go L899-907 | **필드 없음** (Price · FetchedAt · Source · leaseAnchor · SourceTimestamp) | — | — |
| `ObserveOnce` 소비 | exitloop.go L565-589 | 없음 | — | B6 L567 기호로만 찾음(시장 무관, `quotes[symbol]`), B7 L575 `quoteUsable`(시각만, L1265-1274) |
| `judge` → judgeLadder/judgeRatchet | exitloop.go L1034-1081 | 없음 | — | B1 L1036 `quoteUsable` 재확인만 |
| (매도 지정가) `exitLimitPrice` | exit_lower_limit.go L278-299 | 주문의 `CurrencyMode` 는 `currencyFor(시장)`(exitloop.go L1923) — 시세 통화와 무관 | — | KR 보호 매도는 하한가 스냅숏이 관측가 이하일 때만 하한가, 아니면 **관측가 그대로**(L288-290 → L294-296) |

편입 경로(같은 `Prices` 응답, 대조 있음):
- `ReconcileDriver.observeCandidates` adoption.go L276-347: B8 L324 `Last<=0` 거름 → B9 L331 같은 기호가 두 시장에 있으면 거름(기호만으로 시장을 증명 못 함) → L340 `adoptionCurrency(market)` · B11 L341 `!ok || !EqualFold(trim(q.Currency), expected)` 면 거름. 즉 **빈 통화도 거름**.
- `adoptionCurrency` L354-363: B2 kr→KRW, B3 us→USD, B4 default → ("", false).

전략 진입 엄격 판독기: `official.StrictLastPrice`(strict_quote_reads.go L169-) → `strictQuoteDecodePrices` L399 `strictQuoteCheckCurrency` → L419 `CURRENCY_MISMATCH` 거부(`officialbars/quote.go` L117 이 소비). 청산 관측은 이 판독기를 쓰지 않음.

인접 관찰(이번 질문 밖, 추정): 청산 관측은 기호만으로 시세를 찾음(L566). 편입은 기호가 두 시장에 있으면 거르지만(B9 L331) 청산은 그런 거름이 없음. KR 기호(6 자리, 숫자 포함)와 US 티커가 같을 수 있는지는 재지 않음.

## 3. 공식 응답 fixture 의 통화 모양 집계

도구: `fixture-census/fixture_currency_census.py`(저장소 추적 파일 전수에서 `"lastPrice"` 를 담은 가장 가까운 객체를 잘라 통화 · 기호 모양 · 끝점을 셈; archive 의 리뷰 diff 사본 `.patch` 는 원본 시험과 중복이라 뺌). 출력 원문 `fixture-census/census-lastPrice.txt`.

- 전체 `lastPrice` 객체 52 개(파일 14). 끝점별: `/api/v1/prices` 13 · `/api/v1/prices`(직접 해독) 7 · holdings 11 · market-indicators 8 · rankings 9 · 미분류 4.
- 미분류 4 는 손으로 분류함(문맥 인용 확인): `internal/execgw/a166_engine_poll_integration_test.go:955`(`/prices` 본문, KR · KRW) · `internal/official/strict_quote_reads_test.go:290-292`(`strictQuotePricesBody` 의 `/prices` 행, AAPL · USD ×3). → **`/prices` 행 합계 24 + 조립 틀 2**.

| `/prices` 행(24) | 개수 |
|---|---|
| KR 기호 · KRW | 15 |
| US 기호 · USD | 7 (명세 예시 `usStock` 1 포함) |
| 통화 빈 문자열 · 키 없음 · null | **0** |
| KRW/USD 밖의 값 | **0** |
| US 기호에 KRW · KR 기호에 USD | **0** |

- 조립 틀 2: `tools/a128-jev-shadow-probe/helpers_test.go:169`(통화 `KRW` 고정), `internal/official/strict_quote_reads_test.go:49 strictQuotePriceRow`(통화 인자 — 호출 9 자리 중 `USD` 8, **`AAPL` 에 `KRW` 1** = L297, 엄격 판독기의 통화 불일치 **거부를 고정하는 시험**). 즉 「해외 종목인데 KRW」 모양은 저장소에 **작성자가 일부러 만든 거부 시험 1 건**뿐.
- 통화 키가 없는 `lastPrice` 객체는 전부 `/prices` 밖(holdings 작성자 fixture 4 · market-indicators · rankings 의 중첩 `price` 객체).
- 명세 `PriceResponse`: required `[symbol, lastPrice, currency]`, properties `symbol · timestamp · lastPrice · currency` — **원화 환산가 필드 없음**. `Currency` enum `KRW · USD` + 「클라이언트는 unknown enum 값을 허용하도록 구현해야 합니다」(확인함 — JSON 추출).
- 비교용(이 경로 밖): WTS 기록 fixture `fixtures/responses/auth-sanitized/asset-sections-v2.json` 은 보유 종목 가격을 `currentPrice.krw/usd` 쌍으로, `fixtures/responses/trading-sanitized/tsll-buy-pending-place-summary.json` 은 해외 종목(TSLL) 주문을 `currencyMode: "KRW"` · `price 500`(원) ↔ `orderUsdPrice 0.3395` · `closeKrw 21208` 로 실음. 청산 관측은 WTS 를 읽지 않으므로(배선 §2) 이 모양은 이 경로의 입력이 아님.
- **한계**: 저장소의 `/prices` 행은 전부 작성자 fixture 또는 명세 예시이고, 실계좌 응답 원문 캡처는 0 건. 「실제 브로커가 빈 통화 · 다른 통화를 보낸 적이 있는가」는 저장소 증거로 답할 수 없음(§7 Manager 질의).

## 4. 재현 — 잘못된 통화 시세 한 번 (엔진 · 저널 수준)

시험: `experiments/engine_zz_a222_probe_test.go.txt`(실행 때만 `internal/app/engine/zz_a222_probe_test.go`, 실행 뒤 삭제). 실제 저널 · 실제 Guardian · 가짜 가격 판독기(`fakePrices` — `currencies` 맵으로 꼬리표 지정) · 가짜 전송(exitloop_test.go `newExitHarness`), a218 눌림 기록 핸들 켬(`a218GivebackHarness`). 「잘못된 통화」 숫자는 가정 환율 1400 의 단위 착오(US 에 140000, KR 에 50.2).
원문: `experiments/probe-current-HEAD.txt`(두 시험 `TestA222Probe` · `TestA222ProbeLong`, 최종 탐침 파일로 깨끗한 HEAD 에서 다시 돌린 것). 명령: `rtk proxy go test -count=1 ./internal/app/engine/ -run 'TestA222Probe' -v` → rc 0(패키지 18.476s; `TestA222ProbeLong` 7.84s · `TestA222Probe` 10.63s). 시나리오 × 토글 × 정책별 한 줄 요약은 `experiments/probe-summary.md`(같은 폴더 `probe_summary.py` 로 원문에서 생성). 탐침을 만들며 앞서 돌린 판(같은 시나리오, 만료 시나리오 추가 전)도 같은 결과였음.

### 4.1 KR 포지션에 USD 숫자 (K1)

토글 OFF · ON × RATCHET · LADDER 네 조합 모두 같음:

```
cycle 1 quote=70500 currency=KRW | proposed=0 places=[] | baseline=68000 hw=70500
cycle 2 quote=50.2 currency=USD  | proposed=1 places=[sell x10 @50.2 limit] | pending=BASELINE_BREACH_EXIT (LADDER: STOP_LOSS_LADDER)
cycle 3 quote=70400 currency=KRW | proposed=0 (작업 주문 대기)
```

- 거짓 손절: **전량(10 주) 매도 발의가 그 주기에 남**. 지정가 = 관측가 50.2(KR 보호 매도 하한가 대체는 하한가 ≤ 관측가일 때만 — exit_lower_limit.go L288 — 이므로 50.2 에서는 대체 없음, 추정 — 하네스는 하한가 판 nil).
- 브로커가 KR 하한가 아래 · 호가 단위 밖(50.2 원) 지정가를 받는지(거부 / 하한가로 접수)는 **미측정**. 거부되면 매도는 안 나가지만 작업 주문 · 대기 상태의 모양은 재지 않음(§7).
- 긴 시간축(L3, +5 분 · +30 분 · +2 시간): 대기 `BASELINE_BREACH_EXIT`/`STOP_LOSS_LADDER` 유지, 새 발의 0, 취소 0.

### 4.2 US 포지션에 KRW 숫자 (U1 · U2 · L1 · L4)

```
U1 RATCHET (토글 OFF · ON 같음)
cycle 1 quote=102 USD    | proposed=0 | level=NONE baseline=80 hw=102
cycle 2 quote=140000 KRW | proposed=1 places=[sell x4 @140000 limit] | level=PROFIT_LOCK baseline=116 hw=140000 pending=RATCHET_PARTIAL
cycle 3 quote=103 USD    | proposed=0 | baseline=116 hw=140000 (토글 ON: 눌림 기록 4 건 — hw=140000 observed=103 의 50·100·150·200bp)
U1 LADDER: cycle 2 → places=[sell x10 @140000 limit] rung=3 baseline=103.5 hw=140000 pending=LADDER_TAKE_PROFIT
```

- 그 주기: 익절 발의(RATCHET 4 주 · LADDER 10 주 전량) 지정가 140000 USD — 시장가보다 천 배 높아 실제로는 체결되지 않을 주문(추정 — 하네스는 체결을 만들지 않음).
- 영구 흔적: 고점 `hw=140000` 이 저장되고 이후 정상 주기에도 그대로(L1, 20 시간 뒤까지). RATCHET 단계 PROFIT_LOCK · 보호선 116, LADDER rung 3 · 보호선 103.5 로 올라감(정상 고점 103 에서라면 RATCHET 보호선 80 · LADDER rung1 101 — U0 대조).
- 토글 ON 의 a218/a219 추적 하한은 이 시나리오(U1 · L1)에서 **커밋되지 않음**: 잘못된 주기는 발의 주기라 하한 없이 판정(a218 D3 (a)), 이후 주기는 하한(137200) ≥ 관측가라 하한 없음(a218 결정 ②). 대신 **눌림 기록 4 건이 거짓 고점 기준으로 남음**.
- **L4(걸린 주문 만료 뒤)**: 140000 지정가 주문이 체결 없이 끝난(CLOSED_CANCELED · 체결 0 기록) 뒤 다음 정상 주기 103 에서 **전량 매도 발의**(`sell x10 @103`, RATCHET `BASELINE_BREACH_EXIT` · LADDER `STOP_LOSS_LADDER`) — 토글 OFF · ON 네 조합 모두. 원인은 거짓 고점이 올린 보호선(116 · 103.5)이 정상가 103 위에 있는 것. 비교(U0, 거짓 시세 없이 102 → 103 → 101): 토글 OFF RATCHET 은 보호선 80 · 매도 0, 토글 OFF LADDER 는 rung1 부분익절 2 주(@103)뿐 · 보호선 101. (U0 토글 ON RATCHET 의 cycle 3 `sell x10 @101` 은 정상 a219 하한(본전 102.12…) 이탈이라 비교 대상 아님.)

### 4.3 이미 작업 주문이 걸린 주기의 잘못된 시세 (L2 · L5, 토글 ON 이 다름)

```
L5 RATCHET 토글 ON
cycle 2 quote=121 USD    | places=[sell x4 @121 limit] | level=BREAKEVEN baseline=102.123… pending=RATCHET_PARTIAL
cycle 3 quote=140000 KRW | proposed=0 | level=PROFIT_LOCK baseline=137200 hw=140000   ← 추적 하한 커밋
[order O-sell-2 expired unfilled]
cycle 4 quote=121 USD    | places=[sell x10 @121 limit] | baseline=137200 pending=BASELINE_BREACH_EXIT
L5c 대조(잘못된 시세 없음) cycle 4: places=[] baseline=118.58
```

- 토글 ON: 작업 주문 때문에 새 발의가 막힌 주기에서 거짓 고점 × 0.98 = **137200 이 보호선으로 커밋**되고, 작업 주문이 끝난 첫 정상 주기에 **전량 매도**. LADDER 도 같음(baseline 137200 → `STOP_LOSS_LADDER` 10 주). 대조 L5c 매도 0.
- 토글 OFF(L5): 보호선은 116(RATCHET) · 103.5(LADDER) 로 오르지만 관측가 121 이 위라 그 시점 매도 0. 대기 상태는 `RATCHET_PARTIAL`/`LADDER_TAKE_PROFIT` 로 남음(이 하네스에서 만료 기록 뒤에도 — 대기 해제 경로는 재지 않음). 관측가가 116/103.5 아래로 가면 L4 와 같은 매도가 날 것(추정).

### 4.4 꼬리표를 읽지 않음 · 빈 통화 · 모르는 통화 (현재 HEAD)

- 같은 숫자를 맞는 꼬리표로 넣은 변형(U1 tag-same: 140000 을 USD 로, K1 tag-same: 50.2 를 KRW 로)과 결과가 **8/8 쌍 줄 단위로 같음**(`probe-current-HEAD.txt` 에서 통화 문자열만 지우고 주기 · 눌림 기록 줄을 비교한 스크래치 스크립트 출력 「잘못된 꼬리표 vs 맞는 꼬리표 결과 동일 8/8 쌍」).
- U2(잘못된 시세가 **첫 관측**): 그 주기에 익절 발의 @140000 · hw 140000 · 보호선 116/103.5 — U1 과 같은 흔적.
- K2(KR, 통화 빈 값, 70500 → 67000): 4 조합 모두 cycle 2 손절 발의 `sell x10 @67000` — 빈 통화 시세가 **지금은 손절을 정상적으로 일으킴**(후보가 이것을 죽이면 안 됨).
- U3(US, 통화 `EUR`, 102 → 79): 4 조합 모두 손절 발의 `sell x10 @79`.

## 5. 수리 후보와 거부하게 될 정상 입력

공통 모양(`experiments/candidate-common.diff`, 스크래치 적용만): `observedQuote` 에 `Currency` 를 싣고(L948), `ObserveOnce` 의 기호 조회(B6) 뒤 · `quoteUsable`(B7) 앞에서 `a222QuoteCurrencyAccepted(quote.Currency, state.position.Market)` 가 거짓이면 기존 「응답에 없음」과 같은 미관측 원인 `no_quote` 로 넘김(`noteUnobservedCause` → a090 연속 미관측 집계 · 알림 · 강화 경로 — 조용한 건너뛰기 아님). 거름 자리를 `observe` 안이 아니라 소비 쪽에 둔 이유: `observe` 안에서 거르면 유일한 관리 기호가 걸러질 때 B8 L951 `NewEvidenceInvalidError` 로 Retrier 재시도(추가 API 호출)가 날 수 있음 — 소비 쪽 거름은 브로커 호출 수를 바꾸지 않음(추정 — 재시도 규칙은 재지 않음).

| 후보 | 술어 | 잘못된 통화(KR←USD, US←KRW) | 빈 통화 | KRW/USD 밖(EUR) |
|---|---|---|---|---|
| C1 `experiments/candidateC1.go.txt` | 알려진 통화(KRW · USD)가 시장 통화와 다를 때만 거름 | 거름 | 통과(시장 기본 통화로 간주) | 통과 |
| C2 `candidateC2.go.txt` | 비지 않은 통화가 시장 통화와 다르면 거름 | 거름 | 통과 | 거름 |
| C3 `candidateC3.go.txt` | 편입과 같은 엄격 대조 | 거름 | **거름** | 거름 |
| (C4 미측정) | 통화 대신 가격 비율 상식선(예: 직전 관측의 ×5 · ÷5 밖이면 거름) | 단위 착오면 거름 | — | — |

C4 는 측정하지 않음: 꼬리표가 맞아도 단위가 틀린 시세까지 잡지만, US 는 가격 제한폭이 없어 실제 폭락(−80% 이상) 시세를 거르면 그 주기 손절이 사라짐(안전 불변식 4). 비율 문턱의 근거 데이터가 저장소에 없음.

### 5.1 fixture 전수에서 거부하게 될 정상 입력

| 집합 | C1 | C2 | C3 |
|---|---|---|---|
| `/prices` fixture 행 24(§3) — 기호 모양 기준 시장 대조 | 0 | 0 | 0 |
| 조립 틀 `strictQuotePriceRow` 의 AAPL·KRW 1(의도된 거부 시험) | 1(의도대로) | 1 | 1 |
| 엔진 시험 가짜 판독기의 `domain.Quote{…}` 리터럴 38 줄 중 `Currency` 없는 34 줄(빈 통화, `rg` 줄 단위 — 여러 줄 리터럴은 근사) | 0 | 0 | 34 줄 전부가 거부 대상 |
| `exitloop_test.go fakePrices` 기본 꼬리표 `"KRW"`(L59) — US 기호에도 KRW 를 붙임 | US 기호 전부 | US 기호 전부 | US 기호 전부 |

(시험 영향 실측은 §5.2.)

### 5.2 스크래치 적용 실측 — 탐침 · 관련 패키지 시험

명령(스크래치 worktree, 후보마다 한 판씩 순서대로 — `experiments/run_all.sh.txt` · `run_candidates.sh.txt`): 탐침 `go test -count=1 ./internal/app/engine/ -run 'TestA222Probe' -v`, 영향 패키지 `go test -count=1 -timeout 60m ./internal/app/engine/ ./internal/position/ ./cmd/tossctl/`. 패키지 선택 근거: `go list` 의 Deps · TestImports · XTestImports 에 `internal/app/engine` 이 있는 패키지는 `cmd/tossctl` 과 engine 자신뿐(`engine-rdeps` 측정), `exitloop.go` 원문을 읽는 census 시험이 engine 밖에서는 `internal/position/eligibility_drift_test.go` 하나(`rg -l exitloop.go`). 태그 시험(`make test-seams`)과 그 밖 패키지는 **돌리지 않음**.

기준(HEAD, 후보 없음, 깨끗한 a222 worktree):
- 첫 판: `internal/app/engine` 이 go test 기본 10 분 제한에 걸림(`panic: test timed out after 10m0s`, 그 순간 `TestA166ExitProposalPriority/stop` 실행 중 — 다른 세션의 시험과 겹쳐 load average 16~20), `internal/position` ok 0.082s, `cmd/tossctl` ok 87.192s, rc 1 → `experiments/regress-baseline-HEAD-timeout10m.txt`.
- 둘째 판(`-timeout 60m`, engine 만): `ok internal/app/engine 998.956s`, rc 0 → `experiments/regress-baseline-HEAD.txt`. 즉 기준 실패 0.

| 후보 | 영향 패키지 결과(원문 `experiments/regress-candidate*.txt`) | 깨진 기존 시험(최상위) | 원인 |
|---|---|---|---|
| C1 | engine FAIL(1194.723s) · position ok · tossctl ok, rc 1 | **8**: `TestA219USBoundaryRaisesToTheBreakEven` · `TestA219USFloorTracksTheHighWater`(하위 3) · `TestA219USRatchetBreakevenStageCommitsWithoutTheFloor` · `TestA219USGivebackMarksStartOnlyAfterArming` · `TestA219USSubDollarBoundaryRaisesToTheBreakEven` · `TestA219OffLeavesUSPositionsAlone` · `TestA219MixedCycleUsesEachPositionsOwnBreakEven` · `TestA219DeploymentMomentPutsTheFloorJustUnderTheQuote` | 시험 가짜 판독기 `fakePrices` 의 기본 꼬리표 `"KRW"`(exitloop_test.go L59)가 US 기호(AAPL)에도 붙어 후보가 US 시세를 거름 → 관측 0 → 보호선 80 그대로(실패 문구 「baseline = 80 … want the break-even 102.12…」) |
| C2 | engine FAIL(1074.827s) · position ok · tossctl ok, rc 1 | C1 과 **같은 8**(실패 목록 diff 0) | 같음 |
| C3 | engine FAIL(815.018s) · position ok · tossctl ok, rc 1 | **19** = C1 의 8 + 11: `TestA111FallbackObservationSourceIsDurableAndRestartMonotone` · `TestA111FlatAndInBandQuotesRefreshProvenanceWithoutHistoryOrOrders` · `TestA111InvalidQuoteNeverRefreshesAnEvaluatedSnapshot` · `TestA111LeaseIsRecheckedAtTheRecordOrRefreshBoundary` · `TestA111PendingSuppressionSemanticChangeUsesFullJudgementPath` · `TestA111QuoteEvidenceUsesOnePostBatchClockAndNeverFallsBackFromBadOfficialTime` · `TestA111QuoteUseLeaseCannotBeExtendedByWallClockRollback` · `TestA111SlowFirstPositionExpiresLaterQuoteWithoutAbandoningStartedProtection` · `TestA111UnchangedFirstRatchetQuoteCreatesOneEvaluatedSnapshotWithoutSideEffects` · `TestA111ValidSiblingIsJudgedWithoutLendingFreshnessToInvalidSymbol` · `TestExitObserverConcurrentSameQuoteArmsAndMutatesOnce` | 위 8 + 빈 통화 `domain.Quote{…}` 를 내는 가짜 판독기(a111 · exit_identity_concurrency)를 C3 가 거름 |

귀속 확인(C1): 스크래치에서 `fakePrices` 기본 꼬리표만 「숫자 없는 기호 → USD」로 바꾼 diff(`experiments/fixture-fakePrices-usd.diff`, 3 줄) + C1 로 `-run 'TestA219|TestA218|TestA222Probe'` → **rc 0, 최상위 PASS 26**(a218 15 · a219 9 · 탐침 2, `experiments/attrib-candidateC1-fakePricesUSD.txt`). 즉 C1 의 8 실패는 전부 시험 가짜의 꼬리표 결함이고 생산 동작 회귀가 아님(C2 도 같은 8 이므로 같은 결론, 따로 돌리진 않음). C3 의 추가 11 은 빈 통화를 생산 동작으로서 거부한 결과(아래 탐침과 같은 성질).

탐침(원문 `experiments/probe-candidate*.txt`, 요약 `experiments/probe-summary.md`; 셋 다 rc 0):

| 시나리오(토글 2 × 정책 2 = 4 조합) | HEAD | C1 | C2 | C3 |
|---|---|---|---|---|
| K1 KR 에 USD 숫자 50.2 | 4/4 전량 매도 발의 @50.2 | 4/4 그 주기 미판정(judged 0) · 매도 0 · 상태 불변 | = C1 | = C1 |
| U1 US 에 KRW 숫자 140000 | 4/4 익절 발의 @140000 · hw 140000 · 보호선 116/103.5 | 4/4 hw 103 · 거짓 흔적 0 (토글 ON RATCHET 의 `10 @101` 은 U0 대조와 같은 정상 a219 하한 이탈) | = C1 | = C1 |
| U2 첫 관측이 잘못된 시세 | 4/4 같은 흔적 | 4/4 U0 대조와 줄 단위 같음(주기 번호만 밀림) | = C1 | = C1 |
| L4 잘못된 시세 → 주문 만료 → 정상 103 | 4/4 전량 매도 @103 | RATCHET 매도 0 · LADDER rung1 부분익절 2 주(정상 동작) | = C1 | = C1 |
| L5 토글 ON, 작업 주문 중 잘못된 시세 → 만료 → 121 | 하한 137200 커밋 · 전량 매도 @121 | 보호선 118.58 · 매도 0 = L5c 대조 | = C1 | = C1 |
| K2 KR **빈 통화** 정상가 67000(손절선 68000 아래) | 4/4 손절 발의 | 4/4 손절 발의 | 4/4 손절 발의 | **4/4 손절 사라짐**(hw 70000, 매도 0) |
| U3 US **EUR** 꼬리표 정상가 79(손절선 80 아래) | 4/4 손절 발의 | 4/4 손절 발의 | **4/4 손절 사라짐** | **4/4 손절 사라짐** |
| 맞는 꼬리표 · 틀린 단위(tag-same) | 4/4 거짓 매도 | 4/4 거짓 매도(못 잡음) | 같음 | 같음 |

잘못된 통화 시나리오 44 행(L1-L5 · U0 · U1 · U2 · K0 · K1)에서 C1 · C2 · C3 요약 행이 diff 0 — 세 후보는 「알려진 다른 통화」에 대해 같고, 갈리는 것은 빈 값 · 모르는 값뿐.

후보별 거부 정상 입력(정리):
- fixture `/prices` 행 24: C1 0 · C2 0 · C3 0.
- 빈 통화 시세: C1 · C2 통과, C3 거부 — 탐침 K2 에서 **손절이 사라짐**(안전 불변식 4 위반), 기존 시험 11 개가 그 모양.
- 모르는 통화(enum 밖) 시세: C1 통과, C2 · C3 거부 — 탐침 U3 에서 **손절이 사라짐**. 공식 명세가 「unknown enum 허용」을 요구하므로 C2 · C3 는 명세가 예고한 입력에서 손절을 끔.
- 알려진 다른 통화(KRW↔USD): 셋 다 거부 — 이것이 고치려는 입력.

## 6. 추천

**C1**(알려진 통화 KRW · USD 가 포지션 시장 통화와 다를 때만 그 주기 관측에서 거름, 빈 값 · 모르는 값은 통과).

이유:
1. 실측한 거짓 매도 경로 전부(K1 · U1 · U2 · L4 · L5, 토글 · 정책 4 조합)를 대조군과 같은 결과로 되돌림 — C2 · C3 와 같은 효과(44 행 diff 0).
2. 정상 입력 거부가 셋 중 가장 적음: fixture 0, 탐침의 빈 통화 · 모르는 통화 손절이 그대로 남(K2 · U3). C3 는 빈 통화에서, C2 · C3 는 모르는 통화에서 손절을 끄므로 안전 불변식 4(손절 즉시성) 쪽으로 위험. 편입 경로(C3 모양)가 엄격해도 되는 것은 편입 실패가 「아직 보호 안 함」일 뿐이지만, 청산 관측에서 거르면 「있던 손절이 꺼짐」이라 비대칭임.
3. 거른 시세는 기존 「응답에 없음」(`no_quote`) 미관측 경로로 들어가 a090 연속 미관측 집계 · 알림 · 강화가 그대로 작동(조용한 건너뛰기 아님). 소비 쪽 거름이라 브로커 호출 수 불변(추정).
4. 기존 시험 영향은 시험 가짜의 꼬리표 결함 1 곳(`fakePrices` 기본 KRW)뿐이고, 그것을 고치면 a218 · a219 전부 통과(실측).

C1 이 남기는 것(제안만 — Manager 결정):
- 꼬리표는 맞고 단위가 틀린 시세(tag-same)는 못 잡음. 이 모양은 저장소 증거에 없음.
- 브로커가 **계속** 다른 통화를 보내면 그 종목은 매 주기 미관측 → 손절도 꺼짐(알림은 남). 거짓 전량 매도와 「알림이 붙은 미관측」 중 어느 쪽이 덜 나쁜지는 사람 판단.
- 이미 운영 저널에 거짓 고점이 남아 있다면 C1 은 그것을 지우지 않음(앞으로의 시세만 거름). 운영 저널 확인은 §7 질의.

구현 단계 참고: C1 은 기존 함수 `ExitObserver.observe` · `ExitObserver.ObserveOnce`(High-risk, 손절 관측)와 시험 가짜 `fakePrices.Prices` 본문을 고치므로 gate ⑤ 가 세 함수 모두 FLM 번들을 요구함. 두 생산 함수의 현재 AST 는 `ast-evidence/` 에 있음(구현 전 번들은 `tools/logic-map/scaffold_analysis.py` 로 새로 만들 것). 시험 가짜 수리 없이 C1 만 넣으면 a219 시험 8 개가 깨짐(§5.2).

## 7. 남은 불확실성 · Manager 질의

남은 불확실성:
1. **발생 빈도**: 실계좌 `/prices` 응답 원문이 저장소에 0 건이라, 브로커가 실제로 다른 통화 · 빈 통화 · enum 밖 값을 보낸 적이 있는지 모름. 계약상(한 행 = 한 통화, 환산가 필드 없음)으로는 혼동 모양이 없음.
2. **브로커 동작**: KR 매도 지정가 50.2 원(하한가 아래 · 호가 단위 밖), US 매도 지정가 140000 달러를 브로커가 거부하는지 · 접수하는지 미측정. 하네스의 가짜 전송은 항상 접수함. 접수되면 L4 · L5 의 「작업 주문 만료 뒤 전량 매도」 경로가 열리고, 거부되면 그 주기 발의 · 대기 상태가 어떻게 정리되는지는 재지 않음.
3. **L5 토글 OFF 의 대기 해제**: 하네스의 만료 기록(CLOSED_CANCELED · 체결 0) 뒤에도 토글 OFF L5 · 토글 OFF/ON L5c 에서 대기 상태가 남았음(토글 ON L5 · L4 에서는 해제되어 매도 발의). 이 차이의 원인은 추적하지 않음 — 이번 질문(통화) 밖.
4. **기호 충돌**: 청산 관측은 시장 없이 기호로만 시세를 찾음(L566). KR · US 에 같은 기호가 있으면 서로의 시세를 쓸 수 있으나 재지 않음(편입은 B9 L331 로 거름).
5. **시험 범위**: 태그 시험(`make test-seams`) · engine · position · tossctl 밖 패키지는 후보로 돌리지 않음. 무거운 기계 부하(load 10~20, 다른 세션 시험과 동시) 아래의 측정이라 시간 민감 시험의 실패 여부는 부하에 따라 다를 수 있음(이번 판들에서는 후보 실패가 전부 위 원인으로 설명됨).
6. **CodeGraph**: 색인은 primary checkout(HEAD 동일 `412636f8d`) 것을 씀. 분기 근거는 전부 이 worktree 에서 만든 AST(`ast-evidence/`)로 다시 셈.

Manager 질의(운영 접근 금지라 재지 않음 — 사람 승인 뒤에만):
- Q-ops-1: 운영 저널의 열린 US 포지션 exit 상태에서 `high_water` 가 그 종목의 진입가 · 최근 체결가 대비 비정상(예: 수십 배)인 행이 있는가. 있으면 거짓 고점이 이미 들어온 것.
- Q-ops-2: 운영 엔진 로그 · 알림에 `exit.position_unobserved`(a090) 류 `no_quote` 원인 외에, 같은 종목의 관측가가 한 주기만 다른 자릿수로 튄 흔적이 있는가(익절 발의 지정가가 시세의 수십~천 배인 주문 행 등).
- Q-ops-3: 운영 토글 `engine.exit_trailing_floor` 실제 값(과제 지시는 「운영 켜짐」 — 이 문서는 코드 · 시험만 봤고 운영 값은 확인하지 않음).
- Q-ops-4: 실계좌 `/prices` 응답 원문 캡처(마스킹)를 fixture 로 들일 수 있는가 — Q5 · Q6 의 빈도 질문을 닫는 유일한 증거.
