# a226 census — `internal/app/engine` recover 처리기 · 무보호 로그 쓰기

- 기준: base `c7fec3694`(= origin/main), 생산 코드 무변. 측정 2026-12-05.
- 모집단: `internal/app/engine/*.go` 중 `_test.go` 아닌 파일(하위 디렉터리는 `testdata/` 뿐). `rtk proxy rg -n 'recover\(\)' -g '*.go' -g '!*_test.go'`
  → **21 곳 · 19 파일**. Manager 의 「22」 와 1 차이 — 첫 rg 에 `-g '*.go'` 를 뒤에 붙이면 제외 glob 이 풀려 시험 파일 7 곳이 섞임
  (`a112_*`, `a129_*`, `a225_*_test.go`); 비시험만 다시 세면 21. strategy_* 11 곳 포함.
- 분기 · 반환 · defer · 호출 자리 주장은 `ast-evidence/INDEX.md`(tools/logic-map 열거)만 근거로 씀. AST 를 만들지 않은 함수(strategy_* ·
  attestation · auxiliary 등)의 행은 처리기 본문의 **호출 유무**만 적음(분기 주장 없음) — 원문 줄을 직접 읽음.
- 판정 낱말: **나감** = 처리기 안 쓰기가 패닉하면 그 패닉이 ObserveOnce(청산 관측 루프) 밖으로 나갈 수 있음 · **아님** · **판정 불가(이유)**.

## 0. 패닉이 ObserveOnce 밖으로 나간 뒤

- `ExitObserver.Run`(exitloop.go L472-483): defer 없음(AST `engine--ExitObserver_Run` — defer 없음, 분기 B1 for L473 · B2 if L474 · B3 if L479).
  `o.ObserveOnce` L477 의 패닉은 Run 을 그대로 지나감.
- `Runtime.Run`(runtime.go L304-309, 원문): 감독 루프마다 `go func(loop) { defer wg.Done(); stops <- stop{…, err: loop.Run(loopCtx)} }` —
  recover 없음. goroutine 의 회수되지 않은 패닉은 **프로세스 종료**(Go 런타임 규칙) → 손절 관측 루프도 함께 사라짐(안전 불변식 4).
  보조 실행자만 `runAuxiliaryBody`(auxiliary.go L130-136)의 recover 를 지남.
- ObserveOnce 의 defer 등록(AST `engine--ExitObserver_ObserveOnce` defer L539 · L541 · L544): `recordGivebackMarks`(L539, 맨 먼저 등록 → 맨 마지막 실행) ·
  `endExitOrderCycle`(L541) · `flushStrategyProtectionAlerts`(L544). endExitOrderCycle 에서 패닉이 나도 recordGivebackMarks 는 패닉 중에 돎(Go defer 규칙).

## 1. recover 처리기 전수 (21)

| # | 자리 | 처리기 안 로거 · 알림 · 외부 호출 | 그 호출의 자기 recover | 처리기 패닉의 도달 사슬 | 생산 로거 | 판정 |
|---|---|---|---|---|---|---|
| 1 | `a197_external_opposite_buy.go:113` runExternalBuyStage | `o.externalBuyLog` L114 → `ExitOrderLog.Warn` L446(AST `externalBuyLog` B2 if L445) | **없음**(`externalBuyLog` defer 없음) | runExternalBuyStage → endExitOrderCycle L239(AST) → ObserveOnce defer L541 → Run L477 → 감독 goroutine → 프로세스 | `logger`(engine.go:220 → :686 ExitOrderLog) | **나감** — 탐침 (a) · (b) FAIL, 스택이 `runExternalBuyStage.func1 → externalBuyLog → Warn` 재패닉을 보임 |
| 2 | `a218_giveback.go:78` recordGivebackMarks | `o.givebackFailed("panic")` L79 → `GivebackLog.Warn` L145 / L151(AST `givebackFailed` B1 if L143 · B2 if L150) | **없음**(`givebackFailed` defer 없음) | recordGivebackMarks → ObserveOnce defer L539 → Run → 프로세스 | `c.Log`(exitwiring.go:369) = `opts.Logger`(engine.go:638) = 같은 `logger` | **나감** — 탐침 (c) 두 갈래 FAIL. 조건: givebackFailed 가 실제로 쓸 때(B1: 종류가 바뀜, 또는 B2: 같은 종류 10 분 경과). 직전 종류가 이미 `panic` 이고 10 분 안이면 쓰기 0 → 재패닉 0 |
| 3 | `a225_sellable_cap.go:146` runSellableStage | `o.sellableLog` L147 — 메모리 append 만(L259) | 해당 없음(쓰기 없음). 실제 쓰기는 defer `flushSellableLines`(L143) → `writeSellableLine` L277 recover | — | `logger`(ExitOrderLog) | 아님 — 탐침 (d) a225 PASS(양성 대조로 줄이 쓰임 확인) |
| 4 | `a225_sellable_cap.go:277` writeSellableLine | 없음(`_ = recover()`) | — | — | — | 아님 |
| 5 | `exit_order_log.go:272` writeExitOrder | 없음(`_ = recover()`) | — | — | — | 아님 — 탐침 (d) a129 PASS |
| 6 | `a198_clear_cancel_log.go:111` writeClearCancelLine | 없음(`written = false`) | — | — | — | 아님(탐침 안 함) |
| 7 | `exit_source_age.go:73` reportSourceAge | `o.sourceAgeRecovered()` L74 → `SourceAgeLog.Warn` L240 | **있음** — sourceAgeRecovered L234 `_ = recover()` | — | `logger`(engine.go:688) | 아님(탐침 안 함 — 원문 근거) |
| 8 | `exit_source_age.go:234` sourceAgeRecovered | 없음(`_ = recover()`) | — | — | — | 아님 |
| 9 | `trade_outcome_refusal_log.go:33` tradeOutcomeRefusalSink 의 goroutine | 없음(`_ = recover()`, 쓰기 `log.Warn` L34 를 감쌈) | — | 별도 goroutine(RecordFill 안에서 띄움) — ObserveOnce 경로 아님 | `opts.Logger` | 아님 |
| 10 | `auxiliary.go:132` runAuxiliaryBody | `fmt.Errorf("%w: %v", …)` 만 — 로거 없음 | fmt 은 값의 Error/String 패닉을 자체 처리(`fmt/print.go:588 catchPanic`, Go 1.26.5) | 보조 실행자 경로 — ObserveOnce 아님 | — | 아님 |
| 11 | `attestation_watch.go:356` prepare | `w.log.Warn` L359 | **없음** | prepare → checkOnce L317 → attestationWatch.Run → runAuxiliaryBody recover(auxiliary.go:132) → 그 보조 실행자만 정지(재시작 없음, 프로세스 유지) | `c.Log`(attestation_watch.go:276) = 같은 `logger` | 아님(청산 관측 루프 밖) — 단 **같은 결함 모양**: 싱크 패닉 시 인증 기한 감시가 조용히 멈춤(탐침 안 함) |
| 12 | `strategy_entry_supervisor.go:1138` invokeStrategyCycle | `fmt.Errorf`, `isCentralStrategyIntegrity`(errors.As/Is, L174-177) — 로거 없음 | — | 전략 주기 goroutine(L1116-1118) | — | 아님 |
| 13 | `strategy_lane_runtime.go:258` evaluate 의 레인 goroutine | 없음(`panics[index] = recover()`) | — | 의도된 재던짐 L265 → 코드 주석(L241-243)상 invokeStrategyCycle 이 받음 — 사슬 전부는 미추적 | — | 아님(ObserveOnce 경로 아님) |
| 14 | `strategy_refresh_wave.go:127` collectStrategyRefreshWave | `c.publishStrategyRefreshWave` L128(잠금 · 필드 대입 · `close(wave.done)` — 로거 없음, L88-102) 뒤 `panic(recovered)` 재던짐 | — | 주석(L118-119)상 invokeStrategyCycle — 사슬 전부는 미추적 | — | 아님(ObserveOnce 경로 아님) |
| 15 | `strategy_proposal_authority.go:275` | 값 대입만 | — | — | — | 아님 |
| 16 | `strategy_route_authority.go:120` | 값 대입만 | — | — | — | 아님 |
| 17 | `strategy_fx_authority.go:178` | 값 대입만 | — | — | — | 아님 |
| 18 | `strategy_risk_authority.go:167` | 값 대입만 | — | — | — | 아님 |
| 19 | `strategy_account_first_leg_authority.go:134` | 값 대입만 | — | — | — | 아님 |
| 20 | `strategy_candidate_authority.go:122` | 값 대입만 | — | — | — | 아님 |
| 21 | `strategy_lane_shadow.go:176` runShadowStep | 값 대입만(`result = …{}`) | — | — | — | 아님 |

**「나감」 판정 자리: #1 a197 L113 처리기(→ L114 · L446) · #2 a218 L78 처리기(→ L79 · L145 / L151).** 같은 모양(처리기 안 무보호 쓰기)이지만
ObserveOnce 밖인 자리: #11 attestation_watch L356(→ L359, 보조 실행자 정지).

## 2. `ExitOrderLog` · `GivebackLog` 의 쓰기 자리 전수

`rtk proxy rg -n 'ExitOrderLog|GivebackLog' -g '*.go' -g '!*_test.go'` 로 직접 쓰기 자리를 찾고, 그 감싼 함수의 호출 자리를 셈.

### 2.1 recover 없는 직접 쓰기 (4)

| 쓰기 | 감싼 함수 | 호출 자리(→ 처리기 안인가) | 한 쓰기가 패닉하면 |
|---|---|---|---|
| `a197:446` `ExitOrderLog.Warn` · `a197:449` `ExitOrderLog.Event` | `externalBuyLog`(AST: B1 if L441 nil · B2 if L445 warn, defer 없음) | 처리기 안: **L114**. 단계 본문(handleExternalBuy, AST 호출 자리): L141 · L151 · L155 · L163 · L168 · L172 · L214. `recordExternalBuyCritical` L430(AST B1 if L429 = `!NotificationsEnabled`) ← 호출 자리 handleExternalBuy L177(AST) · `parkExternalBuyCancel` L388 · `recordExternalBuyUncleared` L417(이 둘은 rg — AST 미작성; 둘 다 handleExternalBuy 의 L197 · L216 · L220 · L223 에서 불림, AST) | 본문 자리: 단계 recover(L113)가 **거둠** → 처리기가 L114 로 같은 싱크에 다시 씀 → 다시 패닉 → **거두지 못함**(나감). 처리기 자리(L114): 거두지 못함. 즉 싱크가 패닉하는 동안 a197 단계의 어느 줄이든 나감 |
| `a218:145` · `a218:151` `GivebackLog.Warn` | `givebackFailed`(AST: B1 if L143 · B2 if L150, defer 없음) | 처리기 안: **L79**. 본문: L121(AST — `Record` 오류 갈래 B14 if L120) | L121: recover(L77)가 **거둠** → 처리기 L79 `givebackFailed("panic")` — 종류가 `GivebackFailureClass` 의 낱말(canceled · busy · check · io)에서 `panic` 으로 바뀌므로 B1 이 참 → L145 쓰기 → 다시 패닉 → **나감**. L79(Record 자체 패닉): 직전 종류가 `panic` 이고 10 분 안이 아니면 나감 |

### 2.1a a218 GivebackLog 계열 쓰기 · `givebackFailed` 호출 자리 전수 (a226 범위 — 사용자 결정 2026-12-05)

- `givebackFailed` 호출 자리(비시험 rg 전수 = AST `recordGivebackMarks` 호출 자리와 같음): **L79**(recover 처리기 안) · **L121**(본문, `Record` 오류 갈래 B14 if L120). 그 밖 0.
- `GivebackLog` 쓰기: **L145**(B1 — 종류가 바뀜) · **L151**(B2 — 같은 종류 10 분 경과). 둘 다 무보호. 배선 `exitwiring.go:369`(대입, 쓰기 아님).
- 같은 이벤트(`exit.giveback_mark_failed`)를 `c.Log` 로 직접 쓰는 a218 자리: `a218_giveback.go:168` `givebackMarksHandle`(AST: B3 if L167 = `OpenGivebackMarks` 실패,
  호출 자리 `c.Log.Warn` L168). 무보호지만 **관측 루프 밖** — 기동 때 `Context.ExitObserver`(exitwiring.go:368)에서 한 번. 패닉하면 관측자 조립 → engineRuntime 이
  실패하는 쪽(호출 사슬 미추적, 탐침 안 함). 판정: ObserveOnce 밖으로 나감 아님(기동 경로).
- 정리: a218 GivebackLog 계열 무보호 쓰기 **3 자리**(L145 · L151 · L168) — ObserveOnce 경로는 L145 · L151 둘이고 탐침 (c) 두 주기 모양 모두 FAIL.

### 2.2 recover 로 감싼 쓰기 (참고 — 거둠)

- `exit_order_log.go:272` writeExitOrder ← L250(대기열) · L333 · L336(체결 따라가기) · L350(exitFollowFailed).
- `a198_clear_cancel_log.go:111` writeClearCancelLine ← L97(flushClearCancelFailures).
- `a225_sellable_cap.go:277` writeSellableLine ← L267(flushSellableLines, runSellableStage 의 defer L143).

## 3. 범위 밖 · 같은 생산 싱크의 무보호 쓰기 (Manager 범위 판단용 — 「범위 밖」, 개수만)

**공용 로거 `c.Log` 를 a218 밖에서 쓰는 자리 — 범위 밖.** `rtk proxy rg -n '\bc\.Log\b' -g '*.go' -g '!*_test.go' internal/app/engine` 18 줄 중 a218(L168 · exitwiring:369) 과
nil 검사 4 줄(exitwiring:436 · 441 조건, a146:116, a137:60)을 뺀 **12 자리**: 직접 쓰기 2(exitwiring.go:437 · 442 `sweepAnalyticsRetention`) + 다른 부품에 넘김 10
(exitwiring:371 ZeroFloorLog · reconcileloop:397 · attestation_watch:276 · in_doubt_settle:106 · auxiliary:178 · 185 · manual_buy_refresh:75 · a146:119 · a137:63 · runtime_wiring:192).
넘겨받은 쪽의 쓰기가 보호되는지는 **안 봤음**(아래 표의 몇 줄만 예외로 읽음). 이 밖에 `c.Log` 와 같은 Logger 를 engine.go 가 직접 넘기는 필드(UnobservedLog · SourceAgeLog ·
RuntimeOptions.Log)도 있음.

생산에서 `UnobservedLog` · `ExitOrderLog` · `SourceAgeLog`(engine.go:684 · 686 · 688) 과 `c.Log`(→ `GivebackLog` · `ZeroFloorLog`, exitwiring.go:369 · 371)는
**모두 같은 `*obs.Logger` 하나**(engine.go:220)임 — 싱크가 패닉하면 아래 자리도 같은 순간에 패닉함. 처리기 안이 아니라 본문의 직접 쓰기라 recover 가 아예 없음.

| 쓰기 | 호출 사슬 | 판정 |
|---|---|---|
| `exit_unobserved.go:318` · `:321` logUnobserved(AST: defer 없음) | settleUnobserved L180 · L195(AST) ← ObserveOnce **본문** L565 · L625(AST, defer 아님); logUnobservedFailure L330(rg) | **나감** — 탐침 (e) FAIL(양성 대조로 줄이 그 주기에 쓰임 확인). 토글 없음 — 시세가 한 종목만 비는 주기면 언제나 쓰임 |
| `exit_quote_currency.go:115` noteQuoteCurrency | ObserveOnce 판정 순회 L609(AST) | 나감(원문 근거 · 탐침 안 함) — **판정 경로 안**: 같은 주기 뒤 포지션 판정 · 제출 앞 |
| `exit_stop_sold_nothing.go:210` logZeroFloor(`ZeroFloorLog.Error`) | L113 · L198(rg) | 나감 추정(원문 근거 · 호출 사슬 미추적 · 탐침 안 함) |
| reconcileloop.go:566 · 571 · 593, reconcile_block_report.go:239 · 262, a192_order_terminal_release_log.go:34 · 59, adoption.go:664, runtime.go:525 · 528 (`opts.Log` = `c.Log`) | 청산 관측 루프 밖(대사 · 편입 · 런타임) | 판정 불가(ObserveOnce 경로 아님, 각 루프의 recover 유무 · 사슬 미추적) — 감독 루프면 #0 과 같이 프로세스 종료로 손절도 사라질 수 있음 |

`o.log` · `o.logErr`(exitloop.go:2104-2120)는 `o.opts.Log` 에 씀 — 생산에서 nil(a129 시험 `TestA129TheEngineAssemblyPassesTheExitOrderLoggerThrough` 가 고정),
obs.Logger 메서드는 nil-safe(log.go:195) → 생산에서 패닉 경로 없음.

## 4. 생산 로거 · 싱크

- `cmd/tossctl/engine.go:220` `logger := obs.NewLogger(obs.LogOptions{Writer: errOut, JSON: true, Clock: clk})`, `errOut = cmd.ErrOrStderr()`(L203).
  engine run 의 RunE 가 `cmd.SetErr(redact.Writer(cmd.ErrOrStderr()))`(L175), 루트는 `root.SetErr(redact.Writer(os.Stderr))`(main.go:20). `redact.Writer` 는
  이미 감싼 것을 다시 감싸지 않음(sinks.go:154-156). → 싱크 = `redact.Writer(os.Stderr)`.
- 같은 `logger` 가 `engineAssemble` → `assembleEngine(…, logger, nil)`(engine.go:582-585, decorate nil) → `engine.Options.Logger`(engine_assembly.go) →
  `Context.Log`(engine.go:638) 로 감. 따라서 `ExitOrderLog`(engine.go:686) 와 `GivebackLog = c.Log`(exitwiring.go:369) 는 **같은 Logger · 같은 싱크**.
- 쓰기 사슬(원문): `obs.(*Logger).emit`(log.go:194-204) → `slog.Logger.Log` → `redact.(*handler).Handle`(sinks.go:40-54) →
  `slog.JSONHandler.Handle`(Go 1.26.5 handler.go — `h.mu.Lock(); defer h.mu.Unlock(); h.w.Write(…)` L320-322) → `redact.(*writer).Write`(sinks.go:162-168) → `*os.File.Write`(stderr).
