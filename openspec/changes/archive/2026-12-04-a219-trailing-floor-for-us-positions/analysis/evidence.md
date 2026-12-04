# a219 evidence — a218 추적 하한을 US 포지션에도 적용

증거 수집만. proposal · design · spec 은 Manager 가 쓴다. 기준 HEAD `2a7fa2cad`(= base-commit.txt, origin/main, 2026-12-04 03:14 KST).
분기 주장은 `ast-evidence/*.ast.json` 과 그 열거를 소스 줄과 나란히 적은 `ast-evidence/branch-lines.txt` 의 Bn 을 인용한다
(추출 명령 `ast-evidence/commands.txt`, 생성기 `ast-evidence/branch_lines.py` — a218 의 같은 스크립트 사본, 28 번들).
수치 탐침은 `experiments/a219_us_probe_test.go.txt`(저장소에 넣지 않고 `go test -overlay` 로만 붙임 — 명령은 §Q2 끝)와
그 출력 `experiments/a219_us_probe.log`. CodeGraph 는 쓰지 않았다(호출자는 `rg` 전수 + AST). CGC: `not-applicable: CGC 미가동(2026-12-02)`.
운영 저널 집계 **숫자 결과는 커밋하지 않는다**(a218 선례) — 방법만 §Q6.

사용자 결정(2026-12-03/04): 「US 하한도 켜두세요」 + 「네」 — 같은 토글 `engine.exit_trailing_floor`, 같은 T = +1.2% · W = 2.0% ·
하한 = max(비용 포함 본전, watermark × 0.98), 하한 > 현재 보호선 ∧ 하한 < 관측가일 때만, 발의 없는 주기에만 커밋.

## Q1 KR 한정이 사는 자리 — 확인함

생산 코드에서 a218 경로의 시장 거름은 **정확히 두 줄**이다(`rg -n "MarketKR" internal/app/engine -g '!*_test.go'` 전수 —
나머지 hit 은 전략 레인 `StrategyMarketKR` 로 a218 과 무관).

| # | 함수 | 분기 | 원문 | 바뀔 것 |
|---|---|---|---|---|
| 1 | `ExitObserver.raiseTrailingFloor` (a218_trailing_floor.go:68-111) | **B2 L73** | `if market, err := clock.ParseMarket(m.position.Market); err != nil \|\| market != clock.MarketKR { return m }` | `market != clock.MarketKR` 항 제거(또는 KR·US 둘 다 허용) |
| 2 | `givebackMarksFor` (a218_giveback.go:35-57) | **B1 L36** | 같은 모양 | 같은 수리 |

- 나머지 a218 함수에는 시장 분기가 없다: `trailingFloorWatermark` B1-B3(오류 셋뿐), `trailingFloorMustYield` B1-B3(raised · 발의 · 저장 스냅숏),
  `dropBreachedAdmittedFloor` B1-B2(D4 — 이미 토글 · 시장 무관), `ExitObserver.recordGivebackMarks` B1-B13(토글 · 핸들 · 판정 여부 · 거절 래치 · 메모리),
  `ExitObserver.judge` B1-B9(시장 분기 없음 — overlay 호출 L1073 은 무조건). 저널 쪽 `internal/journal/a218_giveback.go` 에도 시장 열 · 거름 없음(`rg "KR|Market"` 0 hit).
- `ParseMarket` 의 `err != nil` 항은 raiseTrailingFloor 에서는 사실상 닿지 않는다: judge 가 overlay 앞에서 `breakEven` 을 부르고(judge B6 L1068),
  `breakEven` B1(L1092)이 같은 `clock.ParseMarket` 실패로 반환 → `alertRefused` → judge 반환. 그래서 시장 문자열이 깨진 포지션은 overlay 에 오지 않는다.
  givebackMarksFor 쪽은 recordGivebackMarks B5(L89)의 `o.refused[...]` 가 같은 포지션을 거르지만(alertRefused 가 래치를 세움 — exitloop.go:1950-1954),
  방어로 `err != nil` 항은 두는 편이 싸다(추정 — 구현 선택).
- 두 줄에서 `market` 변수를 지우고 `clock` import 를 안 쓰게 되면 두 파일의 `clock` import 도 같이 정리된다(컴파일 사실).
- 문자열 · 주석의 「KR」(동작 아님, Manager 가 갱신 여부 결정):
  - `schemas/config.schema.json:116` — `"For KR positions only, …"` (config 시험은 `"Defaults off"` 포함만 봄 — internal/config/a218_trailing_floor_test.go:86, 안 깨짐).
  - `internal/config/engine.go:69` · `internal/audit/audit.go:114` · `internal/app/engine/exitloop.go:265`(ExitObserverOptions 필드 주석 — 타입 선언, 함수 아님).
  - **함수 본문 안의 주석** `internal/app/engine/exitloop.go:1072`(judge 안) · `internal/app/engine/exitwiring.go:362`(Context.ExitObserver 안):
    gate ⑤(`check_analysis.py` `_changed_existing_functions`, `--unified=0` 훅 기준 — tools/logic-map/check_analysis.py:598-)는 주석만 바뀐 줄도
    훅으로 세므로 고치면 그 함수마다 FLM 번들이 필요하다. a163 렌더 해시(a163_judgement_pin_test.go:91 `parser.ParseFile(..., 0)` — 주석 미적재)는
    주석에 둔감하다. → judge 안 주석을 고치지 않으면 FLM 대상은 raiseTrailingFloor · givebackMarksFor 둘뿐(추정 — doc 주석 줄이 함수 범위에 드는지는
    도구 실측 안 함; AST start 는 `func` 줄 L68 · L35).

## Q2 US 본전 계산 경로 — 확인함

경로: `judge` L1067 → `ExitObserver.breakEven`(exitloop.go:1090-1100) → `o.opts.Costs.BreakEvenSellPrice(m.state.EntryPrice, quantity, market)` L1099
→ `Model.BreakEvenSellPriceWithFloor(…, "0")`(costs.go:552-586).

- 생산 비용 모형은 `costs.DefaultModel()`(cmd/tossctl/engine.go:677-679 `ExitObserverOptions{Costs: costs.DefaultModel()}`). 설정 덮어쓰기 경로는 exit 관측자에 없다.
- US 요율(costs.go:201-212, 전부 `[미검증 — 2b 실측 대체 대상]` 과대추정): 매수 수수료 0.0050, 매도 수수료 0.0050, 매도 규제 0.0010, FX 0.0050(양쪽).
  - 매수 비용 = notional × (수수료 0.005 + FX 0.005) — `EstimateTradeCost` B4(L499) 매도만 세금, L506-512 합.
  - 매도 측 비율 = 0.005 + 0.001 + 0.005 = 0.011 — `SellSideRate` L460(`SellTaxRate` B3 L422 = 규제, `FXConversionFeeRate` B3 L435 = FX).
  - 식(costs.go:547 · L585): `(p·q + p·q·0.010) / (q·(1 − 0.011))` = p × 1.010/0.989 = **p × 1.02123357 (+2.12%)**. 최소 수수료 · 고정액 없음 → **수량과 무관**(q 가 약분).
  - 실측(탐침 `TestA219ProbeUSBreakEven`, log 1-9 줄): 0.5123 · 1.37 · 23.45 · 187.12 · 512.3 모두 ×1.02123357. 같은 진입가 다른 수량은 float64 끝자리만 다름
    (187.12: q=1 `191.0932254802831`, q=37 `191.09322548028317` — 1e-14 수준 잡음). KR 요율은 ×1.00502008(+0.50%).
- 단위: 포지션별, 진입가와 같은 통화(USD 가격 단위). 환산 없음 — costs 패키지 주석 「The min-profit floor is native-currency here」(costs.go:549-551).
  관측가도 USD: 공식 `/api/v1/prices` `lastPrice` + `currency` "KRW"|"USD"(internal/official/market_reads.go:125-137, 어댑터 L168-183).
  단, 엔진 `observe`(exitloop.go:915-986)는 `q.Currency` 를 **보지 않는다** — B4(L937)는 심볼 · 양수 · NaN · Inf 만. 통화 불일치가 있었다면 기존 US 손절이 이미
  틀렸을 것이므로 a219 가 새로 만드는 위험은 아님(추정 — 운영에서 US 시세 통화가 USD 아닌 사례는 확인 안 함).
- 편입 진입가 = 편입 관측가(`internal/journal/adoption.go:288` `EntryPrice: adoption.ObservedPrice`) — a218 D8 과 같다. US 에서도 「+1.2% · 본전」 은 매수 원가가 아니라
  편입 순간 가격 기준(확인함). 엔진 진입 US 포지션의 진입가 통화는 체결가(USD)로 추정.
- 소수 가격 산술:
  - 본전 문자열은 `formatAmount = strconv.FormatFloat(v, 'f', -1, 64)`(costs.go:670) — 지수 표기 없음 → `exitpolicy.parseRat` B2(L66 `isPlainDecimal`) 통과.
  - `exitpolicy.ScaledPrice`(a218_scaled_price.go:8-18)는 `big.Rat` 곱 → `formatPrice` B1(decimal.go:139 정확 표기면 그대로, 아니면 12 자리 올림).
    US 0.98 · 1.012 배율은 종결 소수라 정확 표기(탐침: `24.6225×0.98 = 24.13005`, `0.543038×0.98 = 0.53217724`).
  - `riskcalc.CompareDecimal`(riskcalc/decimal.go:71-77) · `parseDecimal`(L151-177)은 자릿수 문자열 비교(float 없음) — 센트 · 1달러 미만 모두 정확.
  - 관측가는 `decimalOf(q.Last)`(exitloop.go:2109, 'f' −1) — 같은 표기 계열.
  - 탐침 `TestA219ProbeFloorOnUSPrices`(시장 라벨만 "kr" 로 두고 US 가격 · US 본전을 넣어 KR 검사 뒤 식만 잼): 1달러 미만(진입 0.5123) · 23.45 · 512.3 전부 오류 없이
    판정됨(log 11-30 줄). 같은 입력에 market "us" 면 현재 HEAD 는 보호선 불변 · 눌림 0 행(탐침 안의 단언).
  - 본전 하한 값은 15~16 유효숫자 문자열(예 `23.947927199191103`)로 저장 보호선이 된다. KR 본전도 같은 모양이라 새 표기는 아니다. 주문가로는 안 쓰인다 —
    `sellIntent` B1(L1901)은 관측가가 비었을 때만 보호선을 쓰고, US 는 `exitLimitPrice` B1(exit_lower_limit.go:281 `"kr"` 아니면 fallback) →
    `exitFallbackLimit` B1(L295 관측가)라 **US 청산 지정가 = 관측가**(확인함).

탐침 실행(작업 트리 무편집): `GOFLAGS=-trimpath GOCACHE=<scratch>/a219-gocache go test -count=1 -tags tossos_testseams -overlay <scratch>/overlay.json -run TestA219Probe -v ./internal/app/engine/`
(overlay 는 `internal/app/engine/a219_us_probe_test.go` → 스크래치 파일). rc 0.

## Q3 US 를 켰을 때의 경우 — 확인함(식) · 추정(세션)

US 본전 BE = 진입 × 1.02123357. 무장(watermark ≥ 진입 × 1.012)은 BE 보다 낮으므로 **실질 시작점은 관측가가 BE 를 넘는 순간**이다
(하한 ≥ BE > 관측가면 raiseTrailingFloor B8 L98 `below >= 0` 으로 반환).

| 구간(진입 대비) | 결과 | 탐침(진입 23.45) |
|---|---|---|
| 관측가 ≤ +2.12%(BE) | 하한 없음 — 무장돼도 하한 = BE ≥ 관측가(B8) | wm·q +1.5% → 22.2775 그대로, raised=false |
| 관측가 > BE, watermark < +4.2075% | 하한 = BE(+2.12%) | wm +2.5% · q +2.3% → 23.947927199191103 · wm +4.0% · q +3.5% → 같은 값 |
| watermark ≥ +4.2075%(교차: BE/0.98 = ×1.04207507, log 9 줄) | 하한 = watermark × 0.98 | wm +5.0% · q +4.5% → 24.13005 |
| 하한 ≥ 관측가(고점 대비 2% 넘게 빠짐) | 하한 없음(결정 ②) | wm +10% · q +7.0% / +7.7% → 그대로 |

- **US 첫 하한은 관측가 바로 아래에 선다**: 관측가가 BE 를 처음 넘는 무발의 주기에 하한 = BE 가 커밋된다. 탐침 「wm +2.13% · q +2.125%」 → 하한 23.947927…, 관측가
  23.948313 — 틈 0.0004 USD(0.002%). 다음 주기 관측가가 BE 아래면 전량 보호 청산(지정가 = 관측가). KR 은 BE +0.50% · T +1.2% 라 보통 트리거 시점 틈이
  ≈0.7% 이다. 즉 US 는 「본전을 한 번 넘으면, 그 아래로 한 틱만 내려와도 본전 부근 전량 매도」 가 된다(사용자 고지 대상 — 아래 「반대 근거」 1).
- RATCHET US: D3 은 시장 무관 — `trailingFloorMustYield` B2(L139 발의) · B3/L147 `SelectRecoverySnapshot` 오류 → 하한 빼고 재평가(judgeRatchet exitloop.go:1142-1143,
  judgeLadder L1212-1213). RATCHET 의 BREAKEVEN 레벨도 같은 `RealBreakeven: breakEven`(exitloop.go:1128)을 쓰므로 US 에서 하한 BE 와 레벨 BE 가 같은 값이다(확인함).
  US 는 BE(+2.12%)가 R 단위로 몇 R 인지가 포지션의 초기 위험에 달려 RATCHET 복구 충돌 구간(0.8R ≤ r < 1.0R)과 겹치는 빈도는 KR 과 다르다(추정 — 측정 안 함).
- a150 admitted floor(D4)는 이미 토글 · 시장 무관(`dropBreachedAdmittedFloor` B1-B2) — 변화 없음.
- 눌림 기록: givebackMarksFor B1 만 바뀌면 US 도 기록된다(탐침: 라벨 "kr" 4 행 / "us" 0 행). 표 · PK 에 시장 열이 없어 스키마 변경 불필요(확인함).
- **세션**:
  - exit 루프는 시간 · 세션 게이트가 없다 — `ExitObserver.Run`(exitloop.go:452-463, B1-B3: ctx · Sleep 만)이 `Interval` 마다 24 시간 `ObserveOnce` 를 돌고,
    `ObserveOnce` B1-B8 · `observe` B1-B15 · `judge` B1-B9 어디에도 세션 · 거래시간 분기가 없다(확인함). `rg -i "session|hour"` 를 exitloop.go 에 돌려 0 hit.
    유일한 세션 분기는 KR 하한가 보드(`inKoreanLimitWindow` exit_lower_limit.go:301-304, `exitLimitPrice` B1)이고 US 는 거기 안 들어감.
  - 시세 신선도는 우리 시계 기준: 공식 어댑터가 `FetchedAt: time.Now().UTC()`(market_reads.go:175)를 찍고 `quoteUsable`(exitloop.go:1265-1274)은 그 시각만 본다 →
    휴장 · 시간외에도 마지막 `lastPrice` 가 「신선한」 관측으로 판정에 들어간다(확인함). 그 값이 정규장 종가인지 데이 · 프리 · 애프터 체결가인지는 미측정(추정).
  - 청산 제출: risk 체인에도 US 시간창 검사가 없다(internal/risk/chain_test.go:36 — 「미국장 진입 시간창 — 미이식」). 정규장 밖 US 세션에서 이 브로커가 매도
    지정가를 받는지 · 체결하는지는 **미측정**: docs/operations.md:347-351 「엔진이 그 세션에서 US 손절을 내는지 미측정」, internal/verifylive/hours.go:133-135 `[미측정]`.
  - 결론: US 하한은 정규장 밖 세션의 얇은 체결가로도 watermark 를 올리고(고점은 관측 한 번으로 정해짐 — a218 D8 gstack P2-1 과 같은 성질) 그 세션에 매도 발의를 낼 수
    있다(코드 확인함). 그 발의가 브로커에서 어떻게 되는지는 미측정(추정). 기존 US 손절도 같은 노출이지만, 하한이 고점 2% 아래에 붙어 노출 빈도가 커진다.

## Q4 뒤집히거나 고칠 시험 — 확인함

- **뒤집힘(1 개)**: `TestA218OnlyAToggledKRJudgementTakesTheFloor`(internal/app/engine/a218_trailing_floor_internal_test.go:96-131, 빌드 태그 `tossos_testseams`)
  - L112-121 표의 `"us position": {true, us}` 경우 — 지금은 「판정 입력 불변」 단언 → US 허용 뒤 실패.
  - L124-126 `givebackMarksFor(us, …)` 가 0 행이어야 한다는 단언 → 실패.
  - 이 시험이 design 「시험 16 — US 포지션 → 하한 · 기록 없음」 이다. 시험 이름의 「KR」 도 의미가 바뀐다.
- **변이 원장**: a218 `analysis/mutation/ledger.md:16` **M07 「KR 조건 제거」 CAUGHT** — 변이 내용(mutants.py:32-33)이 `err != nil || market != clock.MarketKR` →
  `err != nil` 로, **a219 가 하려는 raiseTrailingFloor 수정과 글자 그대로 같다**. 즉 a218 스위트에서 그 수정이 잡히는 시험은 위 하나뿐이다(원장 기준).
  givebackMarksFor 의 KR 줄은 a218 변이 목록에 없다(mutants.py 에 그 줄 대상 항목 없음 — 같은 시험 L124 가 지킴).
- **안 깨짐(구조 핀)**: `TestA163TheJudgementFunctionsRenderExactlyAsBeforeTheChange`(a163_judgement_pin_test.go:88-) — judge · judgeLadder · judgeRatchet 해시.
  raiseTrailingFloor · givebackMarksFor 는 새 파일 · 핀 밖이고, 렌더는 주석 미적재라 judge 안 주석만 고쳐도 해시 불변.
- **안 깨짐**: `a218_off_golden_test.go`(토글 거짓 — raiseTrailingFloor B1 L70 이 시장 검사보다 먼저 반환), `a218_admitted_floor_breach_test.go`(D4, 시장 무관),
  `a218_trailing_floor_test.go` 의 e2e 들(전부 KR 고정물 — `"kr"` L239 등, US 고정물 없음), `internal/config/a218_trailing_floor_test.go`(설명문은 `"Defaults off"` 만 봄 L86),
  journal `a218_giveback_test.go`(시장 무관 표).
- **새로 필요(제안, Manager 결정)**: US e2e(BE 아래 무변 · BE 바로 위 하한 = BE · 교차 위 ×0.98 · 하한 ≥ 관측가 무변 · US RATCHET 복구 충돌 구간 · US 눌림 기록),
  1달러 미만 진입가 하나, 그리고 시험 16 을 「시장 문자열이 깨진 포지션 → 하한 없음」 으로 바꾸는 것(현재 judge B6 가 먼저 막으므로 단위 수준에서만 닿음).

## Q5 고칠 main spec 원문 — 확인함(openspec/specs/…, HEAD 2a7fa2cad)

`openspec/specs/exit-policy/spec.md`:

- L1194 헤더 `### Requirement: KR 포지션의 보호선은 고점 추적 하한을 따른다` — 헤더에 「KR」. 이름을 바꾸려면 MODIFIED 가 아니라 `## RENAMED Requirements`
  (FROM/TO, 선례 openspec/changes/archive/2026-09-28-a125-the-a063-exception-retires/specs/sdd-workflow/spec.md:461-464) + 새 이름으로 MODIFIED.
- L1195 본문 원문:
  > 추적 하한 토글이 참이면 엔진은 KR 의 모든 관리 포지션(LADDER · RATCHET, 편입 · 엔진 진입 무관)에서 watermark(저장 고점과 이번 관측가 중 큰 값)의 수익률이 +1.2% 이상일 때 하한 = max(비용 포함 본전, watermark × 0.98) 을 계산하고, 하한이 현재 보호선보다 높고 이번 관측가보다 낮으면 판정 입력 보호선을 하한으로 올려야 한다 (SHALL). 정책 identity · 진입가 · 초기 손절 · 고점 · rung · 익절 비율은 바꾸지 않는다 (MUST NOT). US 포지션에는 적용하지 않는다 (MUST NOT). 하한은 「Baseline Ratchet」 식의 이전 기준선 자리로 들어가므로 RATCHET 레벨이 BREAKEVEN 미만이어도 기준선이 본전 이상일 수 있다.
- L1197-1199 `#### Scenario: 트리거 경계` — WHEN 「발의가 없는 주기에 KR 포지션의 watermark 수익률이 정확히 +1.2% 이고 비용 포함 본전이 현재 보호선보다 높고 관측가보다 낮다」.
  US 는 BE(+2.12%) > +1.2% 라 이 시나리오가 성립하지 않는다(무장 경계에서 하한 = BE > 관측가) — KR 한정으로 두거나 US 시나리오를 따로 둬야 한다.
- L1201-1203 `#### Scenario: 고점 추적` — 시장 언급 없음(wm +3.0% · q +2.9%). US 에서는 wm +3.0% 의 ×0.98 = +0.94% < BE → **하한 = BE**(×0.98 아님) — 시장을 안 적은 채
  두면 US 에서 거짓인 시나리오가 된다. 「KR 포지션」 으로 좁히거나 US 판 수치(교차 +4.2075% 위)를 따로 둔다.
- L1205-1207 `#### Scenario: US 포지션` — WHEN 「같은 조건의 US 포지션이 판정된다」 THEN 「보호선은 하한 때문에 바뀌지 않는다」 → 삭제 또는 반대로.
- L1209 `### Requirement: 추적 하한은 손절을 늦추거나 일괄 매도를 만들지 않는다` — 본문 · 시나리오에 시장 언급 없음(그대로 US 에도 참).
- L1228 헤더 `### Requirement: 추적 하한 이후의 눌림을 기록한다`, L1229 본문 원문:
  > 토글이 참이면 엔진은 KR 포지션이 트리거를 넘은 뒤 고점 대비 0.5 · 1.0 · 1.5 · 2.0% 눌림을 처음 지날 때 포지션 · lifecycle generation · 임계 · 그때 고점 · 관측가 · 시각을 동반 표에 한 번씩 기록해야 한다 (SHALL). 기록은 판정 트랜잭션 밖 주기 끝에 하고, 그 실패 · 패닉은 판정과 발의에 영향을 주어서는 안 된다 (MUST NOT). 토글이 거짓이면 기록하지 않는다 (MUST NOT).
  시나리오 L1231-1237(「첫 통과만」 · 「기록 실패」)에는 시장 언급 없음.
- L1239 `### Requirement: 추적 하한 토글` — 시장 언급 없음.

`openspec/specs/common-exit-policy/spec.md`:

- L46 본문 끝 「정책을 바꾸지 않고 보호선만 올리는 엔진 하한(admitted floor, KR 추적 하한)은 이 재해석이 아니며, 열린 포지션에 적용될 수 있다 (MAY).」
- L56-58 `#### Scenario: 보호선만 올리는 하한` — WHEN 「추적 하한이 BALANCED snapshot 을 가진 열린 KR 포지션의 보호선을 올린다」.
  둘 다 KR 로 써 있지만 US 를 금지하지 않는다 — 고칠지는 선택(추정: 일관성 수리).

`openspec/specs/risk-management/spec.md`: a218 이 고친 「Admitted protection floor recovery…」 는 토글 · 시장 무관(D4) — 변경 대상 아님(`rg "추적 하한|a218"` 0 hit).

## Q6 운영 열린 포지션 수 — 방법(숫자는 Manager 보고에만)

`~/.config/tossctl/journal.db` · `-wal` · `-shm` 을 스크래치로 복사(2026-12-04 03:14 KST 직전, 원본 mtime wal 03:13) → python3 `sqlite3` 로
`SELECT p.market, p.state, COALESCE(e.policy_kind,'(no exit_state)'), COUNT(*) FROM positions p LEFT JOIN exit_states e ON e.position_id = p.id WHERE p.state NOT IN ('CLOSED','FLAT') GROUP BY 1,2,3`
와 `exit_giveback_marks` 시장별 행 수만 조회 → 복사본 삭제. 가격 · 수량 · 심볼 · ID 는 읽거나 출력하지 않음. 복사본 schema user_version 38.

## 반대 근거(US 를 켜기 전 사용자 · Manager 가 볼 것)

1. **본전 바로 아래 0 틈 손절**(Q3): US 첫 하한은 관측가가 BE 를 넘는 첫 무발의 주기에 BE 로 커밋되고, 그 틈은 사실상 0 일 수 있다. 본전을 한 번 넘은 US 포지션은
   한 틱 되돌림에 전량 매도된다 — KR(첫 틈 ≈0.7%)과 다른 성질. 사용자가 원한 「본전 위면 하한이 걸린다」 의 직접 결과이지만, 노이즈 청산 빈도는 KR 보다 크다(추정, 미측정).
2. **본전이 과대추정 요율 값**: US BE +2.12% 는 `[미검증 — 2b 실측 대체 대상]` 요율(costs.go:201-212)에서 나온다. a218 proposal.md:35 의 US 제외 사유에
   「비용 모형 실측 수리 뒤 별도 결정」 이 붙어 있었고 그 실측은 아직 없다. 과대추정이면 하한 = BE 가 실제 본전보다 높아 보수 방향(조금 더 일찍 · 약간 이익에 팔림)이라
   §0.9 위반은 아니다.
3. **정규장 밖 세션**(Q3): exit 루프는 세션 게이트가 없고, US 데이 · 프리 · 애프터 체결가가 watermark 를 올릴 수 있으며, 그 세션의 매도 제출 · 체결은 미측정.
4. **영향 범위가 작다**(Q6 결과는 Manager 보고): a219 를 켜는 순간 영향받는 열린 포지션 수는 보고 참조.
