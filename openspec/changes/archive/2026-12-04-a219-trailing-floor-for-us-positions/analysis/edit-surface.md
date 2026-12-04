# a219 1.3 — 편집 표면 · 전제 검증

- 측정 순간: 2026-12-04, worktree `/home/daniel/tossos-work/a219`, HEAD `c342ea0df`(1.2 커밋 — Go 소스는 base `2a7fa2cad` 와 같은 바이트, 1.1~1.4 는 Go 무수정).
- 판정 기준 design: 커밋 `66bb50a2d` 판과 **r1 처분 개정판 `8a488e848`**(design · proposal · exit-policy spec · common-exit-policy delta 신설 — 이 문서의 1 차 작성 때 미커밋으로 관측, 03:30 KST).
  이 문서는 그 파일들을 고치지 않는다. 두 판이 갈리는 곳은 둘 다 적었다(§(가) · §(다) · §개정판 대조). 「개정판」 = `8a488e848`.
- common-exit-policy delta(`specs/common-exit-policy/spec.md`, 개정판 신설)는 spec 문구(「KR 추적 하한」 → 「KR · US 추적 하한」, 시나리오 「열린 KR 또는 US 포지션」)뿐 — 코드 · 시험 · 번들 영향 0(확인함: 그 요구를 구현하는 Go 편집 없음, 엔진 overlay 는 공통 정책 재해석 경로를 안 탐).
- 분기 근거: `analysis/ast-evidence/*.ast.json` · `ast-evidence/branch-lines.txt`(1.1, 기준 `2a7fa2cad`) 와 1.4 번들의 `function-logic/*/ast.json`(같은 바이트에서 다시 뽑음).
  표기 `함수 Bn Lx` = 그 ast.json 의 n 번째 분기와 그 줄. 손으로 고른 분기 주장 없음.
- 호출 자리 · 문자열 출현은 `rg` 전수(각 절에 명령 모양). CodeGraph: 이번 1.3 에서 질의하지 않음(대상 함수의 생산 호출자가 1~2 개라 `rg` 전수 + AST `calls` 로 충분).
  CodeGraphContext: `not-applicable: CGC 미가동(2026-12-02)`. `make sdd-sync` 미실행.
- 실행 증거: `experiments/doc-comment-range.txt`(gate ⑤ 함수 범위 탐침 — 하네스 `harness/doc_comment_range_probe.py`, 게이트 자신의 `go_functions` · `HUNK` · `intersects` 를 import),
  `harness/btm-coverage.json` · `.log`(1.4 분기별 커버리지).
- 표기: **확인함**(AST · rg · 실행으로 직접 봄) / **반증**(design 문장과 코드가 다름) / **추정**(코드에서 유도, 실행 안 함).

## 요약 — design 전제 판정

| 항목 | design 전제 | 판정 |
|---|---|---|
| (가) | 커밋 판 D2 「눌림 기록은 판정 진입 자리에서 모으는 `givebackCycle.judged` 항목에 그 판정이 쓴 본전을 함께 담아 같은 무장 판정을 쓴다(새 계산 · 새 브로커 호출 없음)」 | **반증(순서)** — 개정판(r1 P2-1 처분)이 같은 결론으로 아래 (다) 안의 변형(US 에 한해 계산 · 실패면 기록 안 함)을 골랐다. `judged` 를 채우는 자리(ObserveOnce L582)는 `judge` 호출(L584) **앞**이고, 본전은 `judge` 안 L1067 의 지역 변수다 — 그 자리에는 본전이 아직 없다. 「판정이 쓴 값을 담음」 과 「새 계산 없음」 을 둘 다 지키려면 `judge` 를 고쳐야 한다(a163 렌더 핀). 선택지 3 개 — §(가), **Manager 결정** |
| (나) | D2 「무장 판정은 `trailingFloorWatermark` 한 곳, 시그니처에 본전 · 시장을 더함」 | **확인함** — 생산 호출자 정확히 2(raiseTrailingFloor L76 · givebackMarksFor L39), 시험 호출자 0. givebackMarksFor 는 생산 1(recordGivebackMarks L96) + 시험 2(같은 시험 함수) |
| (다) | 깨질 시험 · 구조 핀 | 확정 1(시험 함수 하나 — 뒤집힘 + 컴파일). (가) 선택에 따라 +a163 judge 해시 또는 +시험 3 함수. a166 · a163(선택 (다)) · 눌림 구조 시험 무변 — §(다) |
| (라) | 주석 줄과 gate ⑤ 함수 범위 | **확인함(실측)** — doc 주석 · 파일 머리 · const 블록 · 타입 선언 필드 주석은 함수 범위 밖. **함수 본문 안 주석**(judge L1072 · Context.ExitObserver L362)은 그 함수를 요구함. **함수 `}` 바로 뒤 · 파일 끝에 새 함수를 넣으면 앞 함수가 요구됨**(새 관찰) |
| (마) | 스키마 · 설정 · 저널 변경 없음 | **확인함** — 표에 시장 열 · 거름 없음, 토글 그대로, 설정 schema 의 「For KR positions only」 는 설명문(시험은 `"Defaults off"` 만 봄) |
| D1 | `ParseMarket` 실패는 지금처럼 반환 — 실제로는 judge 의 `breakEven` 이 먼저 반환 | **확인함** — judge B6 L1068(breakEven 오류 → alertRefused → 반환)이 overlay(L1073) 앞, `breakEven` B1 L1092 가 같은 `clock.ParseMarket` |

---

## (가) 본전이 눌림 기록 경로에 닿는 자리

**지금 흐름(확인함 — AST).**
1. `ObserveOnce`(exitloop.go:515-594): L518 `giveback := &givebackCycle{judged: map[string]observedQuote{}}`, L519 `defer o.recordGivebackMarks(ctx, giveback)`(첫 defer — 맨 마지막에 돎),
   B5 L565 포지션 순회 → B6 L567(시세 없음) · B7 L575(만료) 를 지나면 **L582 `giveback.judged[state.position.ID] = quote`** → **L584 `o.judge(…)`**(B8). AST calls: `o.recordGivebackMarks` L519 · `o.judge` L584.
2. `judge`(exitloop.go:1034-1081): B1 L1036 시세 → **B2 L1043 `noteHeldProposal` 참이면 반환** → **B3 L1046 신원 오류 → alertRefused 반환** → B4/B5 재판정 스탬프 →
   L1066 `dropBreachedAdmittedFloor` → **L1067 `breakEven, err := o.breakEven(m)`** → B6 L1068(오류 → alertRefused 반환) → **L1073 `o.raiseTrailingFloor(m, quote, breakEven)`** → B7 switch.
   본전은 judge 의 지역 변수이고 judge 는 `error` 만 돌려준다 — ObserveOnce · givebackCycle 어디에도 남지 않는다.
3. `recordGivebackMarks`(a218_giveback.go:71-118): B4 L85 `g.states` 순회 → B5 L89 `!judged || identityErr || o.refused[id]` 면 건너뜀 → L92-95 관측 시각 → **B7 L96 `givebackMarksFor(m, quote, observedAt)`**.
   여기의 `m` 은 `g.states`(= workingSet 결과, judge 에 넘긴 값의 사본) — judge 안에서 D4 로 바뀐 사본이 아니다.
4. `ExitObserver.breakEven`(exitloop.go:1090-1100, 분기 2)이 읽는 것은 `m.position.Market`(L1091) · `m.position.Quantity`(L1095) · `m.state.EntryPrice`(L1099) 셋뿐이고
   `o.opts.Costs.BreakEvenSellPrice`(costs.Model 값 — 순수 계산, 브로커 호출 0)를 부른다. `dropBreachedAdmittedFloor`(a218_trailing_floor.go:50-64)는 `m.state` 를 `*m.floorExpectedState` 로 바꾸는데,
   그 울타리 사본은 workingSet L765 `previous := state` — L767 `state.Baseline = …` **직전** 사본이라 `EntryPrice` 가 같다(확인함 — 소스 L763-768). 그래서 `g.states` 의 `m` 으로
   `o.breakEven` 을 부르면 judge L1067 과 **같은 입력 → 같은 문자열**(Costs 는 관측자 생성 때 고정).

**결론: design D2 의 「판정 진입 자리(judged)에서 그 판정이 쓴 본전을 담음 · 새 계산 없음」 은 이 코드 순서로는 둘 다 성립하지 않는다(반증).**

**선택지(1.3 첫 판에서 적은 셋 — 개정판은 (다) 의 변형을 골랐다: `recordGivebackMarks` 가 US 포지션에 한해 `o.breakEven(m)`, 실패하면 그 포지션 기록 안 함, KR 은 계산 · 요구 0):**

| 안 | 편집 함수 | 값 | 구조 핀 · 시험 영향 | 메모 |
|---|---|---|---|---|
| (가) judge 가 남김 | `judge`(B6 L1068 뒤 대입 하나 — 받을 곳이 필요: ExitObserver 의 주기 필드 또는 judge 인자 추가) + `ObserveOnce`(그 값을 giveback 에 옮김) + `recordGivebackMarks` · `givebackMarksFor` | 판정이 쓴 값 그대로, 새 계산 0 | **a163 렌더 해시 `judge` 4 번째 갱신**(a163_judgement_pin_test.go:53 + 이유 주석). judge 인자를 늘리면 **시험 호출 13 자리**(a150_exit_protection_test.go 11 · a218_admitted_floor_breach_test.go:77 · a159_protection_restart_test.go:298 — `rg -n '\.judge\(' internal/app/engine` 중 ExitObserver 것)도 고침 | judge B2(보류 발의 정리)에서 반환한 주기는 본전이 없음 → 그 주기 US 기록 없음(KR 은 본전을 안 읽어 기록됨 — 시장별 비대칭). 관측자에 주기 상태 필드가 하나 늘어남 |
| (나) ObserveOnce 가 담음 | `ObserveOnce`(L582 에서 `o.breakEven(state)` 를 한 번 더 불러 담음) + `recordGivebackMarks` · `givebackMarksFor` (+ givebackCycle 필드) | judge 와 같은 값(위 4), 계산 1 회 추가(순수) | judged 맵의 값 타입을 바꾸면 **시험 3 함수 4 자리** 컴파일(`TestA218GivebackMemoryIsCommittedOnlyAndPruned` L295 · L324, `TestA218GivebackMarksOnlyWhatWasJudged` L400 · L402, `TestA218GivebackFailureLinesAreClassedAndBounded` L440). 별도 맵 필드면 그 시험 무변(KR 은 본전을 안 읽음) | 판정 **앞**에 계산 하나가 생김 — 손절 경로 앞자리 편집. 오류는 무시해야 함(judge 가 같은 오류로 거절) |
| **(다) 기록 쪽이 계산(권고)** | `recordGivebackMarks`(B5 뒤 · B7 앞에서 `o.breakEven(m)`, 오류면 빈 값) + `givebackMarksFor` | judge 와 같은 값(위 4), 계산 1 회 추가(순수, 판정 **뒤** 주기 끝) | **judge · ObserveOnce · givebackCycle 무편집 → a163 핀 무변, 눌림 시험 3 함수 무변**(KR 은 본전을 안 읽고, 시험의 `ExitObserver{opts: …}` 는 Costs 영값 — `costs.Model` 영값은 요율 0 이라 오류 · 패닉 없이 본전 = 진입가, KR 결과에 안 쓰임 — 코드 확인 · 실행 안 함: 요율 getter costs.go:395-440 는 필드 값 반환, `EstimateTradeCost` L485-514 · `BreakEvenSellPriceWithFloor` L552-586 에 설정 여부 검사 없음) | design 문구 「새 계산 없음」 과 다름(값은 같음). 본전 오류 포지션은 judge B6 가 alertRefused → `o.refused` 래치(exitloop.go:1954) → B5 에서 먼저 걸러짐 |

권고 근거: (다) 는 판정 경로(judge · ObserveOnce)를 한 줄도 바꾸지 않고, High-risk 편집을 a218 의 두 파일 안 네 함수로 가둔다. 값 동등성은 위 4 의 AST 사실(입력 셋 · 사본의 EntryPrice 동일)로 성립한다.
design 의 「새 계산 없음」 이 사용자 · Manager 의 요구라면 (가) 다.
개정판 변형(US 에 한해)은 KR 경로에서 `o.breakEven` 을 아예 안 불러 KR 바이트 동일을 구조로 보장하고, 영값 Costs 시험 픽스처 문제도 KR 에서는 생기지 않는다.
US 에서 「실패면 기록 안 함」 은 judge B6 가 같은 입력으로 이미 alertRefused → `o.refused` 래치를 세운 포지션이라 B5 가 먼저 거른다(정상 경로에서는 그 갈래가 닿지 않음 — 단위 시험에서만, 추정).

## (나) `trailingFloorWatermark` 새 시그니처 · 호출자 전수

- 지금: `func trailingFloorWatermark(m managed, quote observedQuote) (string, bool, error)`(a218_trailing_floor.go:114-128, B1 L116 · B2 L120 · B3 L124 — 셋 다 오류 반환, 시장 분기 없음).
- design D2 에 따른 새 모양: `func trailingFloorWatermark(m managed, quote observedQuote, breakEven string, market clock.Market) (string, bool, error)` — KR 은 지금 식 그대로, US 는 L127 반환 전에
  `watermark ≥ exitpolicy.ScaledPrice(breakEven, trailingFloorUSBreakEvenMargin)`(`riskcalc.CompareDecimal`)를 더 요구. 빈 · 깨진 본전은 ScaledPrice 오류 → 오류 반환 → 두 호출자 모두 「무장 안 됨」(raiseTrailingFloor B3 L77 · givebackMarksFor B2 L40).
- **호출자 전수(확인함).** `rg -n 'trailingFloorWatermark\(' internal cmd` → 정의 L114 + 생산 2:
  - `ExitObserver.raiseTrailingFloor` L76 — AST calls `trailingFloorWatermark` L76. 여기서 `breakEven` 은 함수 인자(judge L1073 이 넘김), `market` 은 B2 L73 의 지역 변수.
  - `givebackMarksFor` L39 — AST calls `trailingFloorWatermark` L39. `market` 은 B1 L36 지역 변수, `breakEven` 은 새 인자.
  - 시험 호출 0(`--glob '*_test.go'` 0 hit).
- **givebackMarksFor 호출자 전수(확인함).** `rg -n 'givebackMarksFor\(' internal` → 생산 1(`recordGivebackMarks` B7 L96) + 시험 2(`a218_trailing_floor_internal_test.go` L125 · L128 — 둘 다 `TestA218OnlyAToggledKRJudgementTakesTheFloor` 안).
- **raiseTrailingFloor 시그니처는 그대로**(이미 `breakEven` 을 받음) → judge L1073 · 시험 호출(L64 · L99 · L104 · L108 · L120) 무변.
- `market` 인자 대신 함수 안에서 `ParseMarket` 을 다시 해도 되지만 두 호출자가 이미 파싱한 값이 있다 — design 문구(「시장을 더한다」)대로.
- 새 상수 `trailingFloorUSBreakEvenMargin = "1.007"` 은 a218_trailing_floor.go const 블록(L18-23)에 넣으면 함수 범위 밖(§(라) 실측 — 「const 블록에 새 상수」 요구 함수 없음).

## (다) 깨지거나 갱신할 시험 · 구조 핀 전수

조사: 대상 이름 문자열(`rg '"(raiseTrailingFloor|givebackMarksFor|trailingFloorWatermark|recordGivebackMarks|breakEven|ObserveOnce|judge)"|a218_trailing_floor\.go|a218_giveback\.go' --glob '*_test.go'`),
`engineProductionFiles` 를 도는 census 6 파일, `TrailingFloor` · US 픽스처(`rg '"us"|MarketUS' a218_*_test.go`), a166 testdata 키, config schema 를 읽는 시험.

**확정(모든 선택지 공통)**

| # | 시험 · 자리 | 깨지는 것 | 갱신 | FLM |
|---|---|---|---|---|
| 1 | `internal/app/engine/a218_trailing_floor_internal_test.go` `TestA218OnlyAToggledKRJudgementTakesTheFloor`(96-131, 태그 `tossos_testseams`) | L112-121 표의 `"us position": {true, us}` 경우 — US 허용 뒤 「판정 입력 불변」 단언이 뒤집힘(입력 wm 72100 · q 72030 · KR 본전 → US 무장 조건을 넘으면 오름). L125 `givebackMarksFor(us, …)` 0 행 단언 뒤집힘. **L125 · L128 호출은 시그니처 변경으로 컴파일 실패** | design 시험 10 — US 경우를 새 동작으로(뒤집힘을 review 에 기록), 두 호출에 본전 인자. 토글 거짓 · 재판정 경우 · 양성 대조군 · 경계(L104 · L108) 단언 유지 | **필요 — 번들 있음** |

**개정판 대조 — 「a218 시험의 호출 인자 6곳(internal_test.go 125 · 128 · 295 · 324 · 400-402 · 440)」(design 개정판 D2): 반증(실측 2 곳).**
`rg -n 'givebackMarksFor\(|trailingFloorWatermark\(' internal/app/engine --glob '*_test.go'` → **L125 · L128 두 자리뿐**(둘 다 시험 1).
L295 · L324 · L400-402 · L440 은 `givebackCycle{… judged: map[string]observedQuote{…}}` 리터럴과 `o.recordGivebackMarks(ctx, g)` 호출이다 — 개정판이 고른 방식(기록 쪽이 계산, judged 타입 무변,
`recordGivebackMarks` 시그니처 무변)에서는 **바뀌지 않는다**. 그 줄들이 바뀌는 것은 judged 값 타입을 바꾸는 (나) 안뿐이다. 그래서 시험 함수 편집은 1 개
(`TestA218OnlyAToggledKRJudgementTakesTheFloor`)이고, 눌림 시험 3 함수(Memory · MarksOnlyWhatWasJudged · FailureLines)는 번들이 필요 없다.

이름의 「KR」 은 의미가 바뀐다. 이름을 바꾸면 gate ⑤ 는 옛 이름 함수를 요구(범위 교차)하고 새 이름은 새 함수가 된다(추정 — 도구 규칙상 `qualified` 이름이 키) — 바꾸지 않는 편이 싸다(Manager 선택).

**선택지별 추가**

| 안 | 추가 갱신 |
|---|---|
| (가) | `a163_judgement_pin_test.go:53` `"judge"` 해시 + 이유 주석(a189 · a217 · a218 선례, 렌더 diff 원문 `analysis/render-hash/`). judge 인자 추가면 시험 호출 13 자리(위 표) — 각 시험 함수 FLM 번들 필요 |
| (나) | judged 값 타입 변경이면 시험 3 함수(위 표) 컴파일 수리 + 각 번들. 별도 필드면 0 |
| (다) · 개정판 변형 | 없음(개정판은 judge L1072 · Context.ExitObserver L362 **주석**을 고치므로 그 두 함수의 번들은 필요 — §(라), 1.4 에 있음) |

**영향 없음(확인함 — 검사 본문 읽음)**

| 시험 | 검사 | 이유 |
|---|---|---|
| `a163_judgement_pin_test.go` (a) 렌더 해시 10 함수 | judge · judgeLadder · judgeRatchet · record 등 | (나) · (다) 는 그 함수 무편집. 렌더는 주석 미적재(`parser.ParseFile(…, 0)` L91)라 judge L1072 주석만 고쳐도 해시는 그대로 — 단 gate ⑤ 는 요구함(§(라)) |
| `a163_judgement_pin_test.go` (b) census | `SourceTimestamp` · `SourceAgeReport` 식별자 자리 | 새 코드가 그 이름을 안 씀 |
| `TestA218GivebackRecordingRunsAfterTheCycleSettles`(internal_test 332-379) | 생산 파일의 `recordGivebackMarks` 호출 정확히 1 · ObserveOnce 첫 defer | 세 안 모두 호출 자리 · defer 순서 무변 |
| `TestA218FloorStaysBelowTheQuoteAndNeverFalls` · `…AnUnpricedBreakEvenIsRefusedAsBefore` · `…FitCheck…` · `…Revert…` · `…EngineEntry…` · `…AdmittedOnly…` · `…FloorCycleMeetsTheFence…` | KR 픽스처(`a218Managed("kr", …)`) · raiseTrailingFloor 시그니처 무변 | KR 결과는 D3 로 바이트 동일 |
| 눌림 시험 3 함수(Memory · MarksOnlyWhatWasJudged · FailureLines) | KR 픽스처, `ExitObserver{opts: …}`(Costs 영값) | (다): KR 은 본전을 안 읽음 · 영값 모형은 오류 없음(추정 — 위 (가) 표). (나) 별도 필드도 무변 |
| `a218_trailing_floor_test.go`(e2e 14) · `a218_off_golden_test.go` · `a218_admitted_floor_breach_test.go` | 전부 KR(`"us"` 출현은 internal_test L114 하나뿐) · OFF 는 raiseTrailingFloor B1 L70 이 시장 검사 앞 | 무변 |
| `internal/journal/a218_giveback_test.go` | 시장 무관 표 | 표 · Record 무편집 |
| `internal/config/a218_trailing_floor_test.go:86` | schema 설명문에 `"Defaults off"` 포함만 | 설명문을 고쳐도 그 구절을 남기면 무변 |
| `internal/accountbudgetruntime/a166_wiring_census_test.go` | `shapes.json` 키(engine 쪽은 engine.go `NewContext` · `NewOrderPath`, gateway.go 둘 — 90 키 전수) · `sites.json`(`wiringImportant` 호출: Do · RoundTrip · NewClient · Budget · 생성자) | 편집 함수가 shapes 에 없음, 새 호출(`o.breakEven` · `ScaledPrice` · `CompareDecimal`)은 important 아님 |
| `a111_flat_exit_observation_test.go:1205` · `a087_submit_structure_test.go:61` | ObserveOnce 안 특정 호출 수 · 순서 | (다) 는 ObserveOnce 무편집. (나) 는 `o.breakEven` 한 호출 추가 — 그 두 시험이 세는 이름(`MaxExitObservationCycle` · token/Sleep 순서)과 무관 |
| `a112_*` census · `a146_entry_skip_census_test.go` · `strategy_dispatch_handoff_guard_test.go` | 전략 dispatch 배선 · 범위 거절 식별자 | 청산 하한과 무관한 식별자 |

**변이 원장 메모(a218 archive `analysis/mutation/ledger.md`, 실행되는 시험이 아님).**
- **M07 「KR 조건 제거」(CAUGHT by `TestA218OnlyAToggledKRJudgementTakesTheFloor`)** — 변이 내용(mutants.py:32-33 `err != nil || market != clock.MarketKR` → `err != nil`)이 a219 D1 수정과 같은 방향이다.
  a219 뒤에는 「US 를 다시 KR 로 되돌림」 이 새 변이(design 원장 1 · 2)이고, 그것을 잡는 시험은 3.1 의 US 하한 · 기록 시험이어야 한다(뒤집힌 시험 1 과 design 시험 1~6).
- 같은 시험이 잡던 **M03(armed 를 관측가 기준) · M04(floor < quote 제거) · M16(reJudge 생략 제거) · M20(토글 무시)** — 시험 1 을 고칠 때 그 단언(양성 대조군 L99 · 경계 L104 · L108 · 표의 toggle off · re-judgement)을 남겨야 그 kill 이 유지된다.
- givebackMarksFor 의 KR 줄은 a218 변이 목록에 없었다 — design 원장 2(「같은 것(기록)」)가 처음 잰다.

## (라) 주석 줄과 gate ⑤ 함수 범위(실측)

`experiments/doc-comment-range.txt`(`harness/doc_comment_range_probe.py`): 편집 하나씩 임시 사본에 넣고 게이트와 같은 깃발의 `git diff --no-index --unified=0 --inter-hunk-context=0` 훅을
게이트의 `check_analysis.intersects` 로 `check_analysis.go_functions`(tools/logic-map `--list`) 범위와 교차. 양성 대조군 2(본문 한 줄 → 그 함수 요구) 통과 — 계측기가 눈멀지 않음.

| 편집 | 요구 함수 |
|---|---|
| a218_trailing_floor.go 머리 주석(L3) · const 블록 새 상수(L22 뒤 삽입) · `raiseTrailingFloor` doc(L66) · `trailingFloorWatermark` doc(L113) | 없음 |
| a218_giveback.go 머리 주석(L5) · `givebackMarksFor` doc(L34) · `givebackCycle` 필드 주석(L63) · `recordGivebackMarks` doc(L69) | 없음 |
| exitloop.go `ExitObserverOptions.TrailingFloor` 필드 주석(L265 — 타입 선언) | 없음 |
| **exitloop.go judge 본문 안 주석(L1072)** | **`ExitObserver.judge`(1034-1081)** |
| **exitwiring.go Context.ExitObserver 본문 안 주석(L362)** | **`Context.ExitObserver`(319-373)** |
| **raiseTrailingFloor `}`(L111) 다음 빈 줄 · 그 `}` 뒤에 새 함수 삽입** | **`ExitObserver.raiseTrailingFloor`** — `intersects` 의 삽입 훅(`count == 0`)은 `start ≤ line ≤ end + 1` 이라 앞 함수 끝 줄 · 그 다음 줄 삽입이 앞 함수에 걸림 |
| **a218_giveback.go 파일 끝(L164 `}` 뒤)에 새 함수 삽입** | **`Context.givebackMarksHandle`(149-164)** |

→ doc 주석은 고쳐도 된다(함수 시작 = `func` 줄 — raiseTrailingFloor L68 · trailingFloorWatermark L114 · givebackMarksFor L35 · recordGivebackMarks L71).
judge L1072 · exitwiring.go L362 주석을 「KR」 → 「KR · US」 로 고치면 judge · Context.ExitObserver 번들이 필요하다. 개정판은 고치기로 했다(r1 P3-6) → 1.4 에 두 번들을 넣었다(코드 무편집 — a163 렌더 해시 무변).
새 헬퍼 함수 · 시험은 **새 파일**에 둘 것 — 두 파일 안에서는 함수 사이 자리가 「앞 함수 `}` 줄 · 그 다음 빈 줄」 뿐이라 거기 넣는 삽입은 앞 함수를 요구한다(위 두 행). 새 상수는 const 블록 안(요구 없음).

## (마) 스키마 · 설정 · 저널 변경 불필요(확인함)

- 저널: `exit_giveback_marks`(internal/journal/a218_giveback.go:30-39) 열은 position_id · instance_seq · lifecycle_generation · threshold_bp · high_water · observed_price · observed_at — 시장 열 · CHECK 없음.
  `rg -n "KR|Market|market" internal/journal/a218_giveback.go` 0 hit. 가격은 TEXT 라 USD 소수(`0.53217724` 등)도 그대로. 스키마 v38 그대로.
- 설정: 토글 `engine.exit_trailing_floor` 하나(internal/config/engine.go:72, 병합 L385) — 이름 · 기본값 · 병합 무변. 운영 배선 exitwiring.go:364-366 무변.
- 설명문(동작 아님, Manager 가 갱신 여부 결정): `schemas/config.schema.json:116` 「For KR positions only, …」(시험은 `"Defaults off"` 포함만 — 그 구절을 남기면 무변),
  `internal/config/engine.go:69`(타입 필드 주석), `internal/audit/audit.go:114`(상수 주석), `internal/app/engine/exitloop.go:265`(타입 필드 주석) — 넷 다 함수 범위 밖.
  함수 안 주석 judge L1072 · exitwiring.go L362 는 §(라).
- audit: 토글 값이 안 바뀌므로 기동 audit 행 추가 없음(engine.go:503 의 a218 행 그대로).
- 롤백: 이미지만(a218 핀, schema 38) — 저널 · 설정 무편집이라 백업 복원 불필요(proposal Impact 와 같음).

## 그 밖에 본 것

- D3 「KR 결과 바이트 동일」: (나) 의 새 모양에서 KR 갈래는 B1~B3 와 L127 를 그대로 지나고 본전을 읽지 않으므로 KR 은 본전 값과 무관(추정 — 3.1 시험 8 이 잰다).
- US 무장 경계 산술(spec 「US 무장」 시나리오): watermark = 본전 × 1.007 이면 trail = 본전 × 1.007 × 0.98 = 본전 × 0.98686 < 본전 → 하한 = 본전(raiseTrailingFloor L89 MaxDecimal), 관측가 > 본전이면 B8 통과 → 보호선 = 본전.
  US 본전 > 진입가 × 1.012 이므로(DefaultModel ×1.02123357) 실효 무장은 본전 조건이 결정(design D2 와 같음).
- 3.1 RED 의 시험 1~7 은 새 파일에 두면 기존 시험 함수 범위를 안 건드린다(§(라) 삽입 규칙 — 기존 시험 파일 끝에 붙이면 마지막 함수 `TestA218GivebackFailureLinesAreClassedAndBounded` 가 요구됨, 추정 — 같은 규칙).

## Manager 결정 · 보고 대상(design 무편집)

1. **(가) D2 본전 전달 — 전제 반증.** 판정 진입 자리(ObserveOnce L582)는 judge 앞이라 본전이 없다. (가) judge 가 남김(새 계산 0, a163 judge 해시 갱신) / (나) ObserveOnce 가 판정 앞에서 한 번 더 계산 / (다) 기록 쪽이 판정 뒤에 한 번 더 계산(권고 — 판정 경로 무편집, 값 동일).
   → 개정판(r1 P2-1)이 (다) 변형으로 처분 — 이 문서의 판정과 같다.
2. **개정판 D2 의 「호출 인자 6곳」 은 실측 2 곳**(L125 · L128). 나머지 넷은 개정판 방식에서 안 바뀜 — 개정판 문구 정정 대상(§(다) 개정판 대조).
3. **시험 이름** `TestA218OnlyAToggledKRJudgementTakesTheFloor` 의 「KR」 — 그대로 둘지(권고 — 이름을 바꾸면 gate ⑤ 키가 바뀜) 바꿀지.
4. 정보: 1.4 번들 7 = raiseTrailingFloor · trailingFloorWatermark · givebackMarksFor · recordGivebackMarks · judge(주석) · Context.ExitObserver(주석) · 시험 1 함수.
   첫 판에 만든 ObserveOnce 번들은 개정판이 ObserveOnce 를 안 고치므로 지웠다. 새 시험 · 헬퍼는 새 파일에(§(라) 삽입 규칙).
